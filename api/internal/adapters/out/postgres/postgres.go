// Package postgres connects to PostgreSQL through pgx (ADR-0009).
package postgres

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

// NewPool creates a connection pool without connecting, so a process starts even
// while PostgreSQL is down.
func NewPool(url string) (*pgxpool.Pool, error) {
	return pgxpool.New(context.Background(), url)
}
