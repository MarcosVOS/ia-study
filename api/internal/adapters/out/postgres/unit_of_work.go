package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/propagation"

	"github.com/MarcosVOS/ia-study/api/internal/app"
	"github.com/MarcosVOS/ia-study/api/internal/domain/document"
	"github.com/MarcosVOS/ia-study/api/internal/domain/quiz"
	"github.com/MarcosVOS/ia-study/api/internal/domain/subject"
	"github.com/MarcosVOS/ia-study/api/internal/domain/user"
)

// Constraints maps each domain constraint's name to the domain error its violation
// means (ADR-0021, rule 4). Each item that adds a constraint adds its entry.
var Constraints = map[string]error{
	"users_email_key":                   user.ErrEmailTaken,
	"subjects_user_id_name_key_key":     subject.ErrNameTaken,
	"documents_subject_id_name_key_key": document.ErrNameTaken,
	// The subject was deleted between the upload's ownership read and the row it
	// writes (US-09): the student hears the same not-found as for a subject that never
	// existed, and no object is left owned by nobody (RF-39, ADR-0007).
	"documents_subject_id_fkey": subject.ErrNotFound,
	// Invariant 8, as the two indexes of migration 00007 see it: a second preparation
	// or a second session in progress for the same subject. The use case locks the
	// subject's row first, so a request normally finds what the other wrote; these two
	// are the answer for a write that arrives without that lock (item 0017).
	"quiz_preparations_subject_id_key":   quiz.ErrPreparationRunning,
	"quizzes_subject_id_in_progress_key": quiz.ErrQuizInProgress,
	// The subject was deleted while the preparation was being created, and the chosen
	// PDF was deleted between the read that found it ready and the row that chooses it
	// (US-09, US-12).
	"quiz_preparations_subject_id_fkey":                   subject.ErrNotFound,
	"quiz_preparation_documents_document_id_fkey":         quiz.ErrDocumentNotUsable,
	"quiz_preparation_documents_quiz_preparation_id_fkey": quiz.ErrPreparationNotFound,
}

var _ app.UnitOfWork = (*UnitOfWork)(nil)

// UnitOfWork opens a transaction on the pool and binds the job queue to it.
type UnitOfWork struct {
	pool        *pgxpool.Pool
	river       *river.Client[pgx.Tx]
	constraints map[string]error
}

// NewUnitOfWork builds the unit of work; constraints is normally Constraints.
func NewUnitOfWork(pool *pgxpool.Pool, constraints map[string]error) (*UnitOfWork, error) {
	// Without workers the River client only inserts.
	client, err := river.NewClient(riverpgxv5.New(pool), &river.Config{})
	if err != nil {
		return nil, err
	}
	return &UnitOfWork{pool: pool, river: client, constraints: constraints}, nil
}

// Do implements app.UnitOfWork.
func (u *UnitOfWork) Do(ctx context.Context, fn func(ctx context.Context, tx app.Tx) error) (err error) {
	tx, err := u.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() {
		if p := recover(); p != nil {
			_ = tx.Rollback(context.WithoutCancel(ctx))
			panic(p)
		}
	}()
	if err := fn(ctx, &txScope{tx: tx, river: u.river}); err != nil {
		_ = tx.Rollback(context.WithoutCancel(ctx))
		return u.translate(err)
	}
	return u.translate(tx.Commit(ctx))
}

// translate turns the violation of a registered constraint into its domain error,
// keeping the database error in the chain; any other error is returned as it is.
func (u *UnitOfWork) translate(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		if domainErr, ok := u.constraints[pgErr.ConstraintName]; ok && pgErr.ConstraintName != "" {
			return fmt.Errorf("%w: %w", domainErr, err)
		}
	}
	return err
}

type txScope struct {
	tx    pgx.Tx
	river *river.Client[pgx.Tx]
}

func (s *txScope) Jobs() app.Jobs { return s }

// maxAttempts bounds the runs of every job (ADR-0008, rule 5), with River's default backoff.
const maxAttempts = 3

// Enqueue inserts job in its queue, with the W3C trace context of ctx in its metadata under
// traceparent, so the job's span continues the trace (ADR-0015).
func (s *txScope) Enqueue(ctx context.Context, job app.Job) error {
	carrier := propagation.MapCarrier{}
	otel.GetTextMapPropagator().Inject(ctx, carrier)
	metadata, err := json.Marshal(carrier)
	if err != nil {
		return err
	}
	_, err = s.river.InsertTx(ctx, s.tx, job, &river.InsertOpts{
		Queue: job.Queue(), MaxAttempts: maxAttempts, Metadata: metadata,
	})
	return err
}
