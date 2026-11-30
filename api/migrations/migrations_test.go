package migrations_test

import (
	"context"
	"database/sql"
	"fmt"
	"io/fs"
	"testing"
	"testing/fstest"

	"github.com/jackc/pgx/v5"
	"github.com/pressly/goose/v3"

	"github.com/MarcosVOS/ia-study/api/internal/testsupport"
	"github.com/MarcosVOS/ia-study/api/migrations"
)

func fileCount(t *testing.T) int64 {
	t.Helper()
	files, err := fs.Glob(migrations.FS, "*.sql")
	if err != nil || len(files) == 0 {
		t.Fatalf("migration files: %v %v", files, err)
	}
	return int64(len(files))
}

// objects reports whether the unaccent extension and the river_job table exist, and
// how many river_% tables there are.
func objects(t *testing.T, url string) (unaccent, riverJob bool, riverTables int) {
	t.Helper()
	ctx := context.Background()
	conn, err := pgx.Connect(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close(ctx)
	err = conn.QueryRow(ctx, `SELECT
		EXISTS (SELECT 1 FROM pg_extension WHERE extname = 'unaccent'),
		to_regclass('public.river_job') IS NOT NULL,
		(SELECT count(*) FROM pg_tables WHERE schemaname = 'public' AND tablename LIKE 'river\_%')`).
		Scan(&unaccent, &riverJob, &riverTables)
	if err != nil {
		t.Fatal(err)
	}
	return
}

func tableExists(t *testing.T, url, table string) bool {
	t.Helper()
	ctx := context.Background()
	conn, err := pgx.Connect(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close(ctx)
	var ok bool
	if err := conn.QueryRow(ctx, `SELECT to_regclass('public.' || $1) IS NOT NULL`, table).Scan(&ok); err != nil {
		t.Fatal(err)
	}
	return ok
}

func version(t *testing.T, url string) int64 {
	t.Helper()
	v, err := testsupport.Migrations(t, url).GetDBVersion(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	return v
}

func TestUpFromEmpty(t *testing.T) {
	url := testsupport.EmptyPostgres(t)
	p := testsupport.Migrations(t, url)
	if _, err := p.Up(context.Background()); err != nil {
		t.Fatalf("up: %v", err)
	}
	if got, want := version(t, url), fileCount(t); got != want {
		t.Fatalf("version after up = %d, want %d (one per file)", got, want)
	}
	if unaccent, riverJob, _ := objects(t, url); !unaccent || !riverJob {
		t.Fatalf("after up: unaccent=%v river_job=%v, want both", unaccent, riverJob)
	}
	// Up again applies nothing.
	res, err := p.Up(context.Background())
	if err != nil || len(res) != 0 {
		t.Fatalf("second up: %d applied, err %v; want 0 and nil", len(res), err)
	}
	if got, want := version(t, url), fileCount(t); got != want {
		t.Fatalf("version after second up = %d, want %d", got, want)
	}
}

func TestDownOneThenUp(t *testing.T) {
	url := testsupport.EmptyPostgres(t)
	p := testsupport.Migrations(t, url)
	ctx := context.Background()
	if _, err := p.Up(ctx); err != nil {
		t.Fatalf("up: %v", err)
	}
	latest := fileCount(t)
	if _, err := p.Down(ctx); err != nil {
		t.Fatalf("down: %v", err)
	}
	if got := version(t, url); got != latest-1 {
		t.Fatalf("version after down = %d, want %d", got, latest-1)
	}
	// The last migration is the reports one; the earlier ones' objects stay, the six
	// tables of item 0017 and the answers of item 0018 among them. Each item's own
	// migration test asserts what its down drops (item 0020).
	if tableExists(t, url, "reports") {
		t.Fatal("after down: reports still exists, want the last migration undone")
	}
	for _, table := range []string{"questions", "options", "quiz_preparations",
		"quiz_preparation_documents", "quizzes", "quiz_questions", "answers"} {
		if !tableExists(t, url, table) {
			t.Fatalf("after down: %s is gone, want the earlier migrations kept", table)
		}
	}
	if unaccent, riverJob, _ := objects(t, url); !unaccent || !riverJob || !tableExists(t, url, "users") ||
		!tableExists(t, url, "password_resets") || !tableExists(t, url, "subjects") ||
		!tableExists(t, url, "documents") || !tableExists(t, url, "pages") {
		t.Fatalf("after down: unaccent=%v river_job=%v users=%v password_resets=%v subjects=%v documents=%v pages=%v, want the earlier migrations kept",
			unaccent, riverJob, tableExists(t, url, "users"), tableExists(t, url, "password_resets"),
			tableExists(t, url, "subjects"), tableExists(t, url, "documents"), tableExists(t, url, "pages"))
	}
	if _, err := p.Up(ctx); err != nil {
		t.Fatalf("up after down: %v", err)
	}
	if got := version(t, url); got != latest {
		t.Fatalf("version after up again = %d, want %d", got, latest)
	}
	if unaccent, riverJob, _ := objects(t, url); !unaccent || !riverJob ||
		!tableExists(t, url, "subjects") || !tableExists(t, url, "documents") || !tableExists(t, url, "pages") ||
		!tableExists(t, url, "quizzes") || !tableExists(t, url, "quiz_questions") ||
		!tableExists(t, url, "answers") || !tableExists(t, url, "reports") {
		t.Fatalf("after up again: unaccent=%v river_job=%v subjects=%v documents=%v pages=%v quizzes=%v quiz_questions=%v, want all",
			unaccent, riverJob, tableExists(t, url, "subjects"), tableExists(t, url, "documents"),
			tableExists(t, url, "pages"), tableExists(t, url, "quizzes"), tableExists(t, url, "quiz_questions"))
	}
}

func TestDownToZero(t *testing.T) {
	url := testsupport.EmptyPostgres(t)
	p := testsupport.Migrations(t, url)
	ctx := context.Background()
	if _, err := p.Up(ctx); err != nil {
		t.Fatalf("up: %v", err)
	}
	for v := fileCount(t); v > 0; v-- {
		if _, err := p.Down(ctx); err != nil {
			t.Fatalf("down from %d: %v", v, err)
		}
	}
	if got := version(t, url); got != 0 {
		t.Fatalf("version after every down = %d, want 0", got)
	}
	unaccent, _, riverTables := objects(t, url)
	if unaccent || riverTables != 0 {
		t.Fatalf("after every down: unaccent=%v river tables=%d; want false, 0", unaccent, riverTables)
	}
}

func TestFailingMigrationStopsAtLastGood(t *testing.T) {
	url := testsupport.EmptyPostgres(t)
	// The broken migration comes right after the last real one.
	name := fmt.Sprintf("%05d_broken.sql", fileCount(t)+1)
	broken := fstest.MapFS{name: {Data: []byte("-- +goose Up\nSELECT * FROM no_such_table;\n\n-- +goose Down\nSELECT 1;\n")}}
	files, err := fs.Glob(migrations.FS, "*.sql")
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range files {
		data, err := fs.ReadFile(migrations.FS, f)
		if err != nil {
			t.Fatal(err)
		}
		broken[f] = &fstest.MapFile{Data: data}
	}
	db, err := sql.Open("pgx", url)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	p, err := goose.NewProvider(goose.DialectPostgres, db, broken)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := p.Up(context.Background()); err == nil {
		t.Fatal("up with a failing last migration returned nil, want an error")
	}
	if got, want := version(t, url), fileCount(t); got != want {
		t.Fatalf("version after the failure = %d, want %d (the last good migration)", got, want)
	}
	if unaccent, riverJob, _ := objects(t, url); !unaccent || !riverJob {
		t.Fatalf("after the failure: unaccent=%v river_job=%v, want the earlier migrations kept", unaccent, riverJob)
	}
}
