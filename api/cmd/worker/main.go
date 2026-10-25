// Command worker will consume the job queues (ADR-0008, from item 0004). For now it
// serves only the health probes on its internal address.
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
	"github.com/MarcosVOS/ia-study/api/internal/adapters/out/postgres"
	"github.com/MarcosVOS/ia-study/api/internal/adapters/out/s3"
	"github.com/MarcosVOS/ia-study/api/internal/config"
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
	pool, err := postgres.NewPool(cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()
	storage := s3.NewClient(cfg.Storage)

	srv := &http.Server{Addr: cfg.HealthAddr, Handler: health.NewHandler(health.Checks{
		"postgres": pool.Ping,
		"storage":  s3.BucketCheck(storage, cfg.Storage.Bucket),
	})}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	errs := make(chan error, 1)
	go func() {
		if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
			errs <- fmt.Errorf("listen on %s: %w", srv.Addr, err)
		}
	}()
	select {
	case <-ctx.Done():
	case err = <-errs:
	}
	shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = srv.Shutdown(shutdown)
	return err
}
