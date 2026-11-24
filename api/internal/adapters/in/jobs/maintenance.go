package jobs

import (
	"context"
	"log/slog"
	"time"

	"github.com/riverqueue/river"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"

	"github.com/MarcosVOS/ia-study/api/internal/app/maintenance"
)

// CleanupInterval is how often the periodic cleanup runs (ADR-0008, rule 7, item 0015
// door 1).
const CleanupInterval = time.Hour

// cleanupPeriodicJob is the registration of door 1: the kind, the queue it is inserted
// into and the schedule, in one place. RunOnStart hedges a worker that restarts more
// often than the interval - every sweep is safe to run twice - and the ID is what makes
// River refuse a second registration of the same task.
func cleanupPeriodicJob() *river.PeriodicJob {
	args := maintenance.Cleanup{}
	return river.NewPeriodicJob(
		river.PeriodicInterval(CleanupInterval),
		func() (river.JobArgs, *river.InsertOpts) {
			return args, &river.InsertOpts{Queue: args.Queue(), MaxAttempts: maxCleanupAttempts}
		},
		&river.PeriodicJobOpts{ID: args.Kind(), RunOnStart: true},
	)
}

// maxCleanupAttempts bounds the runs of one scheduled cleanup (ADR-0008, rule 5). A run
// that keeps failing is picked up by the next hour's schedule anyway, so there is
// nothing to recover by trying for longer.
const maxCleanupAttempts = 3

type cleanup struct {
	river.WorkerDefaults[maintenance.Cleanup]
	maintenance *maintenance.Service
	logger      *slog.Logger
}

// Work runs the four sweeps and reports what each removed. The counts are the only
// output of this task, so they are logged by name: a cleanup that silently stopped
// deleting anything looks exactly like one that had nothing to delete (ADR-0015).
func (w *cleanup) Work(ctx context.Context, job *river.Job[maintenance.Cleanup]) error {
	counts, err := w.maintenance.Run(ctx)
	// On the span as well as in the log: the traced middleware gives every job a span
	// by kind (ADR-0015), and what this one did is four numbers that belong on it.
	trace.SpanFromContext(ctx).SetAttributes(
		attribute.Int64("cleanup.sessions", counts.Sessions),
		attribute.Int64("cleanup.password_resets", counts.PasswordResets),
		attribute.Int64("cleanup.login_attempts", counts.LoginAttempts),
		attribute.Int64("cleanup.objects", counts.Objects),
	)
	log := w.logger
	if log == nil {
		log = slog.Default()
	}
	log.InfoContext(ctx, "periodic cleanup",
		"sessions", counts.Sessions,
		"password_resets", counts.PasswordResets,
		"login_attempts", counts.LoginAttempts,
		"objects", counts.Objects,
	)
	return err
}
