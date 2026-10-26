package testsupport_test

import (
	"context"
	"io/fs"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/MarcosVOS/ia-study/api/internal/testsupport"
	"github.com/MarcosVOS/ia-study/api/migrations"
)

func TestPostgresHelper(t *testing.T) {
	pool := testsupport.Postgres(t)
	ctx := context.Background()

	image := testsupport.ComposeImage(t, "postgres") // postgres:18.6-alpine
	want := strings.SplitN(strings.SplitN(image, ":", 2)[1], "-", 2)[0]
	var got string
	if err := pool.QueryRow(ctx, `SHOW server_version`).Scan(&got); err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Fatalf("server_version = %q, want %q from the compose.yaml image %s", got, want, image)
	}

	files, err := fs.Glob(migrations.FS, "*.sql")
	if err != nil || len(files) == 0 {
		t.Fatalf("migration files: %v %v", files, err)
	}
	var version int64
	if err := pool.QueryRow(ctx, `SELECT max(version_id) FROM goose_db_version WHERE is_applied`).Scan(&version); err != nil {
		t.Fatal(err)
	}
	if version != int64(len(files)) {
		t.Fatalf("goose version = %d, want %d (one per file)", version, len(files))
	}
}

func TestPostgresHelperRemovedAtCleanup(t *testing.T) {
	var cfg *pgxpool.Config
	t.Run("uses the helper", func(t *testing.T) {
		pool := testsupport.Postgres(t)
		if err := pool.Ping(context.Background()); err != nil {
			t.Fatal(err)
		}
		cfg = pool.Config()
	})

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	conn, err := pgx.ConnectConfig(ctx, cfg.ConnConfig)
	if err == nil {
		conn.Close(ctx)
		t.Fatalf("connected to %s:%d after the test ended, want the container gone", cfg.ConnConfig.Host, cfg.ConnConfig.Port)
	}
}
