// Command worker consumes the job queues of WORKER_QUEUES (ADR-0008) and serves the health
// probes on its internal address.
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
	"github.com/MarcosVOS/ia-study/api/internal/adapters/in/jobs"
	"github.com/MarcosVOS/ia-study/api/internal/adapters/out/ai"
	"github.com/MarcosVOS/ia-study/api/internal/adapters/out/pdftotext"
	"github.com/MarcosVOS/ia-study/api/internal/adapters/out/postgres"
	"github.com/MarcosVOS/ia-study/api/internal/adapters/out/s3"
	"github.com/MarcosVOS/ia-study/api/internal/adapters/out/smtp"
	"github.com/MarcosVOS/ia-study/api/internal/app/account"
	"github.com/MarcosVOS/ia-study/api/internal/app/document"
	"github.com/MarcosVOS/ia-study/api/internal/app/maintenance"
	"github.com/MarcosVOS/ia-study/api/internal/app/quiz"
	"github.com/MarcosVOS/ia-study/api/internal/config"
	"github.com/MarcosVOS/ia-study/api/internal/telemetry"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "worker:", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.LoadWorker(os.Getenv)
	if err != nil {
		return err
	}
	tel, err := telemetry.New(context.Background(), telemetry.Options{
		Service: "worker", Endpoint: cfg.OTLPEndpoint, Stdout: os.Stdout,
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
	mailer, err := smtp.New(cfg.SMTPAddr, cfg.SMTPFrom)
	if err != nil {
		return err
	}
	store := s3.NewStore(storage, cfg.Storage.Bucket)
	quizzes, err := questionService(uow, cfg)
	if err != nil {
		return err
	}
	queue, err := jobs.NewClient(pool, jobs.Options{
		Queues:      cfg.Queues,
		Resets:      account.NewResets(uow, mailer, cfg.WebBaseURL),
		Documents:   document.New(uow, store, pdftotext.Extractor{}),
		Maintenance: maintenance.New(uow, store, nil),
		Quizzes:     quizzes,
		Logger:      tel.Logger(),
	})
	if err != nil {
		return err
	}

	srv := &http.Server{Addr: cfg.HealthAddr, Handler: health.NewHandler(health.Checks{
		"postgres": pool.Ping,
		"storage":  s3.BucketCheck(storage, cfg.Storage.Bucket),
	})}

	tel.Logger().Info("worker started", "health_addr", cfg.HealthAddr, "otlp_export", tel.Exporting())

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	errs := make(chan error, 1)
	go func() {
		if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
			errs <- fmt.Errorf("listen on %s: %w", srv.Addr, err)
		}
	}()
	// The worker starts without the database, like the api (readyz reports it); the queues
	// start once it answers.
	go func() {
		for {
			err := queue.Start(ctx)
			if err == nil {
				tel.Logger().Info("queues started", "queues", fmt.Sprint(cfg.Queues))
				return
			}
			tel.Logger().Warn("queues not started, retrying", "error", err.Error())
			select {
			case <-ctx.Done():
				return
			case <-time.After(2 * time.Second):
			}
		}
	}()
	select {
	case <-ctx.Done():
	case err = <-errs:
	}
	shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = queue.Stop(shutdown)
	_ = srv.Shutdown(shutdown)
	return err
}

// questionService builds the service of the worker of questions, with the two providers
// of ADR-0024 behind the composite that fails over. A worker that does not serve the
// quiz_preparation queue gets none: it generates nothing and its configuration carries
// no key (ADR-0008).
func questionService(uow *postgres.UnitOfWork, cfg config.Worker) (*quiz.Service, error) {
	if _, serves := cfg.Queues[config.QuizPreparationQueue]; !serves {
		return nil, nil
	}
	primary, err := ai.NewAnthropic(cfg.AI.PrimaryAPIKey, cfg.AI.PrimaryModel, ai.Prices{
		InputPerMillion:  cfg.AI.PrimaryPrices.InputPerMillion,
		OutputPerMillion: cfg.AI.PrimaryPrices.OutputPerMillion,
	})
	if err != nil {
		return nil, err
	}
	fallback, err := ai.NewOpenAI(cfg.AI.FallbackAPIKey, cfg.AI.FallbackModel, ai.Prices{
		InputPerMillion:  cfg.AI.FallbackPrices.InputPerMillion,
		OutputPerMillion: cfg.AI.FallbackPrices.OutputPerMillion,
	})
	if err != nil {
		return nil, err
	}
	generator, err := ai.NewFailover(primary, fallback)
	if err != nil {
		return nil, err
	}
	return quiz.NewWorker(uow, generator), nil
}
