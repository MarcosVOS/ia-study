package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"

	"github.com/MarcosVOS/ia-study/api/internal/app"
	"github.com/MarcosVOS/ia-study/api/internal/domain/user"
)

// Constraints maps each domain constraint's name to the domain error its violation
// means (ADR-0021, rule 4). Each item that adds a constraint adds its entry.
var Constraints = map[string]error{
	"users_email_key": user.ErrEmailTaken,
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

func (s *txScope) Enqueue(ctx context.Context, job app.Job) error {
	_, err := s.river.InsertTx(ctx, s.tx, job, nil)
	return err
}
