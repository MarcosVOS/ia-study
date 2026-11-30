// Command api serves the public REST API and, on an internal address, the health probes.
package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/MarcosVOS/ia-study/api/internal/adapters/in/health"
	httpin "github.com/MarcosVOS/ia-study/api/internal/adapters/in/http"
	"github.com/MarcosVOS/ia-study/api/internal/adapters/out/argon2"
	"github.com/MarcosVOS/ia-study/api/internal/adapters/out/pdftotext"
	"github.com/MarcosVOS/ia-study/api/internal/adapters/out/postgres"
	"github.com/MarcosVOS/ia-study/api/internal/adapters/out/s3"
	"github.com/MarcosVOS/ia-study/api/internal/app/account"
	"github.com/MarcosVOS/ia-study/api/internal/app/document"
	"github.com/MarcosVOS/ia-study/api/internal/app/events"
	"github.com/MarcosVOS/ia-study/api/internal/app/quiz"
	"github.com/MarcosVOS/ia-study/api/internal/app/subject"
	"github.com/MarcosVOS/ia-study/api/internal/config"
	"github.com/MarcosVOS/ia-study/api/internal/telemetry"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "api:", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.LoadAPI(os.Getenv)
	if err != nil {
		return err
	}
	tel, err := telemetry.New(context.Background(), telemetry.Options{
		Service: "api", Endpoint: cfg.OTLPEndpoint, Stdout: os.Stdout,
	})
	if err != nil {
		return err
	}
	defer tel.Shutdown()

	pool, err := postgres.NewPool(cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()
	storage := s3.NewClient(cfg.Storage)
	uow, err := postgres.NewUnitOfWork(pool, postgres.Constraints)
	if err != nil {
		return err
	}
	accounts, err := account.New(uow, argon2.Passwords{})
	if err != nil {
		return err
	}
	subjects := subject.New(uow)
	documents := document.New(uow, s3.NewStore(storage, cfg.Storage.Bucket), pdftotext.Extractor{})
	quizzes := quiz.New(uow)

	hub := events.NewHub()

	public, internal, err := handlers(tel, httpin.Options{
		DocsEnabled: cfg.DocsEnabled, Accounts: accounts, Subjects: subjects, Documents: documents, Quizzes: quizzes,
		Events: hub, InsecureCookie: cfg.InsecureCookie,
	}, health.Checks{
		"postgres": pool.Ping,
		"storage":  s3.BucketCheck(storage, cfg.Storage.Bucket),
	})
	if err != nil {
		return err
	}
	tel.Logger().Info("api started", "http_addr", cfg.HTTPAddr, "health_addr", cfg.HealthAddr, "otlp_export", tel.Exporting(), "docs_enabled", cfg.DocsEnabled)
	server := &http.Server{Addr: cfg.HTTPAddr, Handler: public}
	// An event connection ends when its browser goes away and not before, so a shutdown
	// that waited for the requests in flight would wait the whole grace period, every
	// time, with the port still taken. Closed, each browser reconnects to whoever
	// answers next (ADR-0018).
	server.RegisterOnShutdown(hub.CloseAll)
	return serve([]*http.Server{
		server,
		{Addr: cfg.HealthAddr, Handler: internal},
	}, postgres.NewListener(cfg.DatabaseURL, hub, tel.Logger()).Run)
}

// handlers builds the public handler, instrumented, and the health handler, which is
// not: the probes run every few seconds and would bury the real requests. Options that
// carry no service fail here, so the api exits at startup rather than serving a route
// that answers 500.
func handlers(tel *telemetry.Telemetry, o httpin.Options, checks health.Checks) (public, internal http.Handler, err error) {
	if err := o.Validate(); err != nil {
		return nil, nil, err
	}
	o.Logger = tel.Logger()
	o.Meters = tel.Meters()
	return tel.Middleware(httpin.NewPublicHandler(o)), health.NewHandler(checks), nil
}

// serve runs the servers until SIGINT or SIGTERM, or until one of them fails. listen is
// the events listener (ADR-0018): it runs alongside them and returns when they stop, and
// a channel that cannot reach the database never stops the api from serving the rest.
func serve(servers []*http.Server, listen func(context.Context)) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	listening := make(chan struct{})
	go func() {
		defer close(listening)
		listen(ctx)
	}()
	errs := make(chan error, len(servers))
	for _, s := range servers {
		go func() {
			if err := s.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
				errs <- fmt.Errorf("listen on %s: %w", s.Addr, err)
			}
		}()
	}
	var err error
	select {
	case <-ctx.Done():
	case err = <-errs:
	}
	shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	for _, s := range servers {
		_ = s.Shutdown(shutdown)
	}
	stop()
	<-listening
	return err
}
