package migrations_test

import (
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"

	"github.com/MarcosVOS/ia-study/api/internal/testsupport"
)

// The subjects migration (item 0009, door 1): the table of docs/data-model.md, its
// generated name_key and the index of the T-05 list.

func TestSubjectsMigrationSchema(t *testing.T) {
	url := upAll(t)

	want := []string{
		"subjects.created_at timestamp with time zone NO",
		"subjects.id uuid NO",
		"subjects.name text NO",
		"subjects.name_key text NO",
		"subjects.user_id uuid NO",
	}
	got := query[string](t, url, `SELECT table_name || '.' || column_name || ' ' || data_type || ' ' || is_nullable
		FROM information_schema.columns WHERE table_schema = 'public' AND table_name = 'subjects'
		ORDER BY 1`)
	if !slices.Equal(got, want) {
		t.Errorf("columns:\n got %v\nwant %v", got, want)
	}

	// name_key is computed by the database and never written by the application.
	gen := query[string](t, url, `SELECT is_generated || ' ' || generation_expression
		FROM information_schema.columns WHERE table_name = 'subjects' AND column_name = 'name_key'`)
	if len(gen) != 1 || !strings.HasPrefix(gen[0], "ALWAYS ") ||
		!strings.Contains(gen[0], "immutable_unaccent(lower(name))") {
		t.Errorf("name_key generation: %v, want ALWAYS immutable_unaccent(lower(name))", gen)
	}
	if stored := query[bool](t, url, `SELECT attgenerated = 's' FROM pg_attribute
		WHERE attrelid = 'subjects'::regclass AND attname = 'name_key'`); !slices.Equal(stored, []bool{true}) {
		t.Errorf("name_key is not STORED: %v", stored)
	}

	// The wrapper exists and is immutable, which is what lets it generate and be indexed.
	if vol := query[string](t, url, `SELECT provolatile::text FROM pg_proc
		WHERE proname = 'immutable_unaccent'`); !slices.Equal(vol, []string{"i"}) {
		t.Errorf("immutable_unaccent volatility %v, want i (immutable)", vol)
	}

	wantCons := []string{
		"subjects.subjects_name_length c CHECK (((char_length(name) >= 1) AND (char_length(name) <= 100)))",
		"subjects.subjects_name_trimmed c CHECK ((name = btrim(name)))",
		"subjects.subjects_pkey p PRIMARY KEY (id)",
		"subjects.subjects_user_id_fkey f FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE",
		"subjects.subjects_user_id_name_key_key u UNIQUE (user_id, name_key)",
	}
	gotCons := query[string](t, url, `SELECT conrelid::regclass::text || '.' || conname || ' ' || contype::text || ' ' || pg_get_constraintdef(oid)
		FROM pg_constraint WHERE conrelid::regclass::text = 'subjects' AND contype IN ('p', 'u', 'f', 'c')`)
	slices.Sort(wantCons)
	slices.Sort(gotCons)
	if !slices.Equal(gotCons, wantCons) {
		t.Errorf("constraints:\n got %v\nwant %v", gotCons, wantCons)
	}

	wantIdx := []string{"subjects (user_id, name_key, id)"}
	gotIdx := query[string](t, url, `SELECT i.indrelid::regclass::text || ' (' ||
			(SELECT string_agg(a.attname, ', ' ORDER BY k.ord) FROM unnest(i.indkey) WITH ORDINALITY k(attnum, ord)
			 JOIN pg_attribute a ON a.attrelid = i.indrelid AND a.attnum = k.attnum) || ')'
		FROM pg_index i
		WHERE i.indrelid::regclass::text = 'subjects'
		AND NOT EXISTS (SELECT 1 FROM pg_constraint c WHERE c.conindid = i.indexrelid)
		ORDER BY 1`)
	if !slices.Equal(gotIdx, wantIdx) {
		t.Errorf("indexes:\n got %v\nwant %v", gotIdx, wantIdx)
	}
}

func TestSubjectsMigrationDown(t *testing.T) {
	url := upAll(t)
	ctx := context.Background()
	if _, err := testsupport.Migrations(t, url).DownTo(ctx, 4); err != nil {
		t.Fatalf("down: %v", err)
	}
	if left := query[string](t, url, `SELECT tablename::text FROM pg_tables
		WHERE schemaname = 'public' AND tablename = 'subjects'`); len(left) != 0 {
		t.Fatalf("after down: subjects still exists")
	}
	if left := query[string](t, url, `SELECT proname::text FROM pg_proc WHERE proname = 'immutable_unaccent'`); len(left) != 0 {
		t.Fatalf("after down: immutable_unaccent still exists")
	}
	// The account tables are untouched by this migration's down.
	if tables := query[string](t, url, `SELECT tablename::text FROM pg_tables WHERE schemaname = 'public'
		AND tablename IN ('users', 'sessions', 'login_attempts', 'password_resets') ORDER BY 1`); len(tables) != 4 {
		t.Fatalf("account tables after down: %v, want all four", tables)
	}
	if _, err := testsupport.Migrations(t, url).Up(ctx); err != nil {
		t.Fatalf("up again: %v", err)
	}
	if n := query[int](t, url, `SELECT count(*)::int FROM pg_tables WHERE schemaname = 'public' AND tablename = 'subjects'`); !slices.Equal(n, []int{1}) {
		t.Fatalf("after up again: subjects missing")
	}
}

func TestSubjectsMigrationConstraints(t *testing.T) {
	url := upAll(t)
	ctx := context.Background()
	conn, err := pgx.Connect(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close(ctx)

	if _, err := conn.Exec(ctx, `INSERT INTO users (id, email, password_hash)
		VALUES ('01999999-0000-7000-8000-000000000001', 'owner@x.com', 'h')`); err != nil {
		t.Fatal(err)
	}
	insert := func(name string) error {
		_, err := conn.Exec(ctx, `INSERT INTO subjects (id, user_id, name)
			VALUES (gen_random_uuid(), '01999999-0000-7000-8000-000000000001', $1)`, name)
		return err
	}
	refused := func(t *testing.T, name, constraint string) {
		t.Helper()
		err := insert(name)
		if err == nil {
			t.Fatalf("name %q was accepted, want %s to refuse it", name, constraint)
		}
		if !strings.Contains(err.Error(), constraint) {
			t.Fatalf("name %q: %v, want %s", name, err, constraint)
		}
	}
	refused(t, "  Gestão  ", "subjects_name_trimmed")
	refused(t, "", "subjects_name_length")
	refused(t, strings.Repeat("a", 101), "subjects_name_length")
	if err := insert(strings.Repeat("a", 100)); err != nil {
		t.Fatalf("100 characters: %v, want accepted", err)
	}
	// 100 accented characters are 100 characters, not 200 bytes.
	if err := insert(strings.Repeat("ç", 100)); err != nil {
		t.Fatalf("100 accented characters: %v, want accepted", err)
	}

	// name_key is the database's, in every form of writing.
	if _, err := conn.Exec(ctx, `INSERT INTO subjects (id, user_id, name, name_key)
		VALUES (gen_random_uuid(), '01999999-0000-7000-8000-000000000001', 'Redes', 'redes')`); err == nil {
		t.Fatal("an INSERT writing name_key was accepted")
	}
	if _, err := conn.Exec(ctx, `UPDATE subjects SET name_key = 'x' WHERE name = 'Redes'`); err == nil {
		t.Fatal("an UPDATE writing name_key was accepted")
	}
}
