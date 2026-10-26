// Package postgres connects to PostgreSQL through pgx (ADR-0009).
package postgres

import (
	"context"

	"github.com/exaring/otelpgx"
	"github.com/jackc/pgx/v5/pgxpool"
)

// NewPool creates a connection pool without connecting, so a process starts even
// while PostgreSQL is down. Every query is a span (ADR-0015) carrying the statement,
// never its parameters; acquiring a connection is not traced, so the readiness ping
// records nothing.
func NewPool(url string) (*pgxpool.Pool, error) {
	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		return nil, err
	}
	cfg.ConnConfig.Tracer = otelpgx.NewTracer(otelpgx.WithDisableAcquireTracer())
	return pgxpool.NewWithConfig(context.Background(), cfg)
}
