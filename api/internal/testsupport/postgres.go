package testsupport

import (
	"context"
	"database/sql"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	_ "github.com/jackc/pgx/v5/stdlib" // database/sql driver "pgx", for goose
	"github.com/pressly/goose/v3"
	"github.com/testcontainers/testcontainers-go"
	tcpostgres "github.com/testcontainers/testcontainers-go/modules/postgres"

	"github.com/MarcosVOS/ia-study/api/internal/adapters/out/postgres"
	"github.com/MarcosVOS/ia-study/api/migrations"
)

// EmptyPostgres starts PostgreSQL from the image of compose.yaml, with no migration
// applied, and returns its connection URL. The container is removed when t ends.
func EmptyPostgres(t *testing.T) string {
	t.Helper()
	ctx := context.Background()
	ctr, err := tcpostgres.Run(ctx, ComposeImage(t, "postgres"),
		tcpostgres.WithDatabase("iastudy"), tcpostgres.WithUsername("iastudy"), tcpostgres.WithPassword("iastudy"),
		tcpostgres.BasicWaitStrategies())
	testcontainers.CleanupContainer(t, ctr)
	if err != nil {
		t.Fatal(err)
	}
	url, err := ctr.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		t.Fatal(err)
	}
	return url
}

// Postgres starts PostgreSQL from the image of compose.yaml with every migration
// applied (ADR-0017) and returns a pool built by postgres.NewPool. The container is
// removed when t ends.
func Postgres(t *testing.T) *pgxpool.Pool {
	t.Helper()
	url := EmptyPostgres(t)
	if _, err := Migrations(t, url).Up(context.Background()); err != nil {
		t.Fatalf("apply migrations: %v", err)
	}
	pool, err := postgres.NewPool(url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	return pool
}

// Migrations returns a goose provider over migrations.FS for the database at url.
func Migrations(t *testing.T, url string) *goose.Provider {
	t.Helper()
	db, err := sql.Open("pgx", url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	p, err := goose.NewProvider(goose.DialectPostgres, db, migrations.FS)
	if err != nil {
		t.Fatal(err)
	}
	return p
}
