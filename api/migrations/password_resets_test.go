package migrations_test

import (
	"context"
	"slices"
	"testing"

	"github.com/jackc/pgx/v5"

	"github.com/MarcosVOS/ia-study/api/internal/testsupport"
)

// The password reset migration (item 0007): the table of docs/data-model.md, door 1.
func TestPasswordResetsMigrationSchema(t *testing.T) {
	url := upAll(t)

	want := []string{
		"password_resets.created_at timestamp with time zone NO",
		"password_resets.expires_at timestamp with time zone YES",
		"password_resets.id uuid NO",
		"password_resets.token_hash bytea YES",
		"password_resets.used_at timestamp with time zone YES",
		"password_resets.user_id uuid NO",
	}
	got := query[string](t, url, `SELECT table_name || '.' || column_name || ' ' || data_type || ' ' || is_nullable
		FROM information_schema.columns WHERE table_schema = 'public' AND table_name = 'password_resets'
		ORDER BY 1`)
	if !slices.Equal(got, want) {
		t.Errorf("columns:\n got %v\nwant %v", got, want)
	}

	wantCons := []string{
		"password_resets_pkey p PRIMARY KEY (id)",
		"password_resets_token_expiry_check c CHECK (((token_hash IS NULL) = (expires_at IS NULL)))",
		"password_resets_token_hash_key u UNIQUE (token_hash)",
		"password_resets_user_id_fkey f FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE",
	}
	gotCons := query[string](t, url, `SELECT conname || ' ' || contype::text || ' ' || pg_get_constraintdef(oid)
		FROM pg_constraint WHERE conrelid = 'password_resets'::regclass AND contype IN ('p', 'u', 'f', 'c') ORDER BY 1`)
	if !slices.Equal(gotCons, wantCons) {
		t.Errorf("constraints:\n got %v\nwant %v", gotCons, wantCons)
	}

	gotIdx := query[string](t, url, `SELECT '(' ||
			(SELECT string_agg(a.attname, ', ' ORDER BY k.ord) FROM unnest(i.indkey) WITH ORDINALITY k(attnum, ord)
			 JOIN pg_attribute a ON a.attrelid = i.indrelid AND a.attnum = k.attnum) || ')'
		FROM pg_index i
		WHERE i.indrelid = 'password_resets'::regclass
		AND NOT EXISTS (SELECT 1 FROM pg_constraint c WHERE c.conindid = i.indexrelid)`)
	if !slices.Equal(gotIdx, []string{"(user_id, created_at)"}) {
		t.Errorf("indexes: got %v, want [(user_id, created_at)]", gotIdx)
	}

	// The constraints at work.
	ctx := context.Background()
	conn, err := pgx.Connect(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close(ctx)
	exec := func(sql string) error { _, err := conn.Exec(ctx, sql); return err }
	must := func(sql string) {
		t.Helper()
		if err := exec(sql); err != nil {
			t.Fatalf("%s: %v", sql, err)
		}
	}
	must(`INSERT INTO users (id, email, password_hash) VALUES ('00000000-0000-7000-8000-000000000001', 'a@x.com', 'h')`)
	must(`INSERT INTO password_resets (id, user_id) VALUES
		('00000000-0000-7000-8000-000000000011', '00000000-0000-7000-8000-000000000001'),
		('00000000-0000-7000-8000-000000000012', '00000000-0000-7000-8000-000000000001')`)
	must(`INSERT INTO password_resets (id, user_id, token_hash, expires_at) VALUES
		('00000000-0000-7000-8000-000000000013', '00000000-0000-7000-8000-000000000001', '\x01', now())`)
	refused := map[string]string{
		"same token_hash": `INSERT INTO password_resets (id, user_id, token_hash, expires_at) VALUES
			('00000000-0000-7000-8000-000000000014', '00000000-0000-7000-8000-000000000001', '\x01', now())`,
		"token without expiry": `INSERT INTO password_resets (id, user_id, token_hash) VALUES
			('00000000-0000-7000-8000-000000000015', '00000000-0000-7000-8000-000000000001', '\x02')`,
		"expiry without token": `INSERT INTO password_resets (id, user_id, expires_at) VALUES
			('00000000-0000-7000-8000-000000000016', '00000000-0000-7000-8000-000000000001', now())`,
	}
	for name, sql := range refused {
		if exec(sql) == nil {
			t.Errorf("%s: accepted, want refused", name)
		}
	}
	must(`DELETE FROM users`)
	if n := query[int64](t, url, `SELECT count(*) FROM password_resets`); n[0] != 0 {
		t.Errorf("after deleting the user: %d password_resets rows, want 0", n[0])
	}
}

func TestPasswordResetsMigrationDown(t *testing.T) {
	url := upAll(t)
	// Down to the accounts migration, so this one's down runs whatever came after it.
	if _, err := testsupport.Migrations(t, url).DownTo(context.Background(), 3); err != nil {
		t.Fatalf("down: %v", err)
	}
	if left := query[string](t, url, `SELECT tablename::text FROM pg_tables WHERE schemaname = 'public'
		AND tablename IN ('password_resets', 'users')`); !slices.Equal(left, []string{"users"}) {
		t.Fatalf("after down: %v, want only users left", left)
	}
}
