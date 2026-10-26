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
	"github.com/MarcosVOS/ia-study/api/internal/adapters/out/postgres"
	"github.com/MarcosVOS/ia-study/api/internal/adapters/out/s3"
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

	public, internal := handlers(tel, cfg.DocsEnabled, health.Checks{
		"postgres": pool.Ping,
		"storage":  s3.BucketCheck(storage, cfg.Storage.Bucket),
	})
	tel.Logger().Info("api started", "http_addr", cfg.HTTPAddr, "health_addr", cfg.HealthAddr, "otlp_export", tel.Exporting(), "docs_enabled", cfg.DocsEnabled)
	return serve([]*http.Server{
		{Addr: cfg.HTTPAddr, Handler: public},
		{Addr: cfg.HealthAddr, Handler: internal},
	})
}

// handlers builds the public handler, instrumented, and the health handler, which is
// not: the probes run every few seconds and would bury the real requests.
func handlers(tel *telemetry.Telemetry, docsEnabled bool, checks health.Checks) (public, internal http.Handler) {
	return tel.Middleware(httpin.NewPublicHandler(httpin.Options{Logger: tel.Logger(), DocsEnabled: docsEnabled})),
		health.NewHandler(checks)
}

// serve runs the servers until SIGINT or SIGTERM, or until one of them fails.
func serve(servers []*http.Server) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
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
	return err
}
