// Package jobs runs the job queues of the worker on River (ADR-0008): the workers of each
// job kind, the queues and their slots, the retention of finished jobs, and the trace that
// crosses from the request that enqueued a job to its run (ADR-0015).
package jobs

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"
	"github.com/riverqueue/river/rivertype"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/trace"

	"github.com/MarcosVOS/ia-study/api/internal/app/account"
	"github.com/MarcosVOS/ia-study/api/internal/app/document"
	"github.com/MarcosVOS/ia-study/api/internal/app/maintenance"
	"github.com/MarcosVOS/ia-study/api/internal/app/quiz"
	"github.com/MarcosVOS/ia-study/api/internal/config"
)

// Retention keeps completed, cancelled and discarded jobs (ADR-0008, rule 6).
const Retention = 7 * 24 * time.Hour

// Options is what the worker runs with.
type Options struct {
	// Queues maps each queue to its slots (WORKER_QUEUES).
	Queues    map[string]int
	Resets    *account.Resets
	Documents *document.Service
	// Maintenance runs the periodic cleanup (item 0015). Without it the task is not
	// scheduled at all, rather than scheduled onto a worker with nothing behind it:
	// a process that cannot run the cleanup must not be the one that queues it.
	Maintenance *maintenance.Service
	// Quizzes generates the questions of a preparation (item 0017). A worker that serves
	// the quiz_preparation queue without it would take the job and leave the preparation
	// running for ever, so Config refuses that assembly.
	Quizzes *quiz.Service
	Logger  *slog.Logger
}

// Config is the River configuration of the worker. It fails when a worker of a queue it
// serves cannot be built, so a worker process never starts with a queue nobody works.
func Config(o Options) (*river.Config, error) {
	queues := make(map[string]river.QueueConfig, len(o.Queues))
	for name, slots := range o.Queues {
		queues[name] = river.QueueConfig{MaxWorkers: slots}
	}
	workers := river.NewWorkers()
	river.AddWorker(workers, &passwordResetRequest{resets: o.Resets})
	river.AddWorker(workers, &passwordResetEmail{resets: o.Resets})
	docs, err := newProcessDocument(o.Documents)
	if err != nil {
		return nil, err
	}
	river.AddWorker(workers, docs)
	river.AddWorker(workers, &deleteObject{documents: o.Documents})
	river.AddWorker(workers, &cleanup{maintenance: o.Maintenance, logger: o.Logger})
	if _, serves := o.Queues[config.QuizPreparationQueue]; serves {
		if o.Quizzes == nil {
			return nil, fmt.Errorf("the worker serves the %s queue and carries no quiz service",
				config.QuizPreparationQueue)
		}
		prepare, err := newPrepareQuiz(o.Quizzes)
		if err != nil {
			return nil, err
		}
		river.AddWorker(workers, prepare)
	}
	var periodic []*river.PeriodicJob
	if o.Maintenance != nil {
		periodic = append(periodic, cleanupPeriodicJob())
	}
	return &river.Config{
		Queues:                      queues,
		Workers:                     workers,
		CompletedJobRetentionPeriod: Retention,
		CancelledJobRetentionPeriod: Retention,
		DiscardedJobRetentionPeriod: Retention,
		PeriodicJobs:                periodic,
		Middleware:                  []rivertype.Middleware{river.WorkerMiddlewareFunc(traced)},
		Logger:                      o.Logger,
	}, nil
}

// NewClient builds the worker's River client on pool; Start runs it.
func NewClient(pool *pgxpool.Pool, o Options) (*river.Client[pgx.Tx], error) {
	cfg, err := Config(o)
	if err != nil {
		return nil, err
	}
	return river.NewClient(riverpgxv5.New(pool), cfg)
}

// traced runs a job inside a span named after its kind, whose parent is the span that
// enqueued it, read from the traceparent in the job's metadata.
func traced(ctx context.Context, job *rivertype.JobRow, doInner func(context.Context) error) error {
	carrier := propagation.MapCarrier{}
	_ = json.Unmarshal(job.Metadata, &carrier)
	ctx = otel.GetTextMapPropagator().Extract(ctx, carrier)
	ctx, span := otel.Tracer("jobs").Start(ctx, job.Kind, trace.WithSpanKind(trace.SpanKindConsumer),
		trace.WithAttributes(
			attribute.String("job.kind", job.Kind),
			attribute.String("job.queue", job.Queue),
			attribute.String("job.id", strconv.FormatInt(job.ID, 10)),
			attribute.Int("job.attempt", job.Attempt),
		))
	defer span.End()
	err := doInner(ctx)
	if err != nil {
		span.SetStatus(codes.Error, "job failed")
	}
	return err
}

type passwordResetRequest struct {
	river.WorkerDefaults[account.PasswordResetRequest]
	resets *account.Resets
}

func (w *passwordResetRequest) Work(ctx context.Context, job *river.Job[account.PasswordResetRequest]) error {
	// Masked on export by the redact package, like every "email" attribute.
	trace.SpanFromContext(ctx).SetAttributes(attribute.String("email", job.Args.Email))
	return w.resets.RunRequest(ctx, job.Args.Email)
}

type passwordResetEmail struct {
	river.WorkerDefaults[account.PasswordResetEmail]
	resets *account.Resets
}

func (w *passwordResetEmail) Work(ctx context.Context, job *river.Job[account.PasswordResetEmail]) error {
	return w.resets.SendEmail(ctx, job.Args.PasswordResetID)
}
