package migrations_test

import (
	"context"
	"slices"
	"testing"

	"github.com/jackc/pgx/v5"

	"github.com/MarcosVOS/ia-study/api/internal/testsupport"
)

// The accounts migration (item 0006): the tables of docs/data-model.md, door 1.
func query[T any](t *testing.T, url, sql string, args ...any) []T {
	t.Helper()
	ctx := context.Background()
	conn, err := pgx.Connect(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close(ctx)
	rows, err := conn.Query(ctx, sql, args...)
	if err != nil {
		t.Fatal(err)
	}
	out, err := pgx.CollectRows(rows, pgx.RowTo[T])
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func upAll(t *testing.T) string {
	t.Helper()
	url := testsupport.EmptyPostgres(t)
	if _, err := testsupport.Migrations(t, url).Up(context.Background()); err != nil {
		t.Fatalf("up: %v", err)
	}
	return url
}

func TestAccountsMigrationSchema(t *testing.T) {
	url := upAll(t)

	// table.column type nullable, as in docs/data-model.md.
	want := []string{
		"login_attempts.attempted_at timestamp with time zone NO",
		"login_attempts.email text NO",
		"login_attempts.id bigint NO",
		"sessions.created_at timestamp with time zone NO",
		"sessions.id uuid NO",
		"sessions.last_used_at timestamp with time zone NO",
		"sessions.token_hash bytea NO",
		"sessions.user_id uuid NO",
		"users.created_at timestamp with time zone NO",
		"users.email text NO",
		"users.id uuid NO",
		"users.password_hash text NO",
	}
	got := query[string](t, url, `SELECT table_name || '.' || column_name || ' ' || data_type || ' ' || is_nullable
		FROM information_schema.columns WHERE table_schema = 'public' AND table_name IN ('users', 'sessions', 'login_attempts')
		ORDER BY 1`)
	if !slices.Equal(got, want) {
		t.Errorf("columns:\n got %v\nwant %v", got, want)
	}
	if id := query[string](t, url, `SELECT is_identity || ' ' || identity_generation FROM information_schema.columns
		WHERE table_name = 'login_attempts' AND column_name = 'id'`); !slices.Equal(id, []string{"YES ALWAYS"}) {
		t.Errorf("login_attempts.id identity: %v, want GENERATED ALWAYS", id)
	}

	// Constraints: name, table, type and definition.
	wantCons := []string{
		"sessions.sessions_pkey p PRIMARY KEY (id)",
		"sessions.sessions_token_hash_key u UNIQUE (token_hash)",
		"sessions.sessions_user_id_fkey f FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE",
		"users.users_email_key u UNIQUE (email)",
		"users.users_pkey p PRIMARY KEY (id)",
		"login_attempts.login_attempts_pkey p PRIMARY KEY (id)",
	}
	gotCons := query[string](t, url, `SELECT conrelid::regclass::text || '.' || conname || ' ' || contype::text || ' ' || pg_get_constraintdef(oid)
		FROM pg_constraint WHERE conrelid::regclass::text IN ('users', 'sessions', 'login_attempts') AND contype IN ('p', 'u', 'f')`)
	slices.Sort(wantCons)
	slices.Sort(gotCons)
	if !slices.Equal(gotCons, wantCons) {
		t.Errorf("constraints:\n got %v\nwant %v", gotCons, wantCons)
	}

	// Plain indexes besides the ones the constraints create.
	wantIdx := []string{
		"login_attempts (email, attempted_at)",
		"sessions (last_used_at)",
		"sessions (user_id)",
	}
	gotIdx := query[string](t, url, `SELECT i.indrelid::regclass::text || ' (' ||
			(SELECT string_agg(a.attname, ', ' ORDER BY k.ord) FROM unnest(i.indkey) WITH ORDINALITY k(attnum, ord)
			 JOIN pg_attribute a ON a.attrelid = i.indrelid AND a.attnum = k.attnum) || ')'
		FROM pg_index i
		WHERE i.indrelid::regclass::text IN ('users', 'sessions', 'login_attempts')
		AND NOT EXISTS (SELECT 1 FROM pg_constraint c WHERE c.conindid = i.indexrelid)
		ORDER BY 1`)
	if !slices.Equal(gotIdx, wantIdx) {
		t.Errorf("indexes:\n got %v\nwant %v", gotIdx, wantIdx)
	}
}

func TestAccountsMigrationDown(t *testing.T) {
	url := upAll(t)
	// Down to the version before 00003, past the migrations that came after it.
	if _, err := testsupport.Migrations(t, url).DownTo(context.Background(), 2); err != nil {
		t.Fatalf("down: %v", err)
	}
	if left := query[string](t, url, `SELECT tablename::text FROM pg_tables WHERE schemaname = 'public'
		AND tablename IN ('users', 'sessions', 'login_attempts')`); len(left) != 0 {
		t.Fatalf("after down: %v still exist", left)
	}
}
