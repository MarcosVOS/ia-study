package migrations_test

import (
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"

	"github.com/MarcosVOS/ia-study/api/internal/testsupport"
)

// The documents migration (item 0011, doors 1, 2 and 6): the two tables of
// docs/data-model.md, the partial unique index of invariant 4 and the equivalences
// between the status and the fields only one status fills.

const documentsOwner = "01999999-0000-7000-8000-000000000011"

func TestDocumentsMigrationSchema(t *testing.T) {
	url := upAll(t)

	wantDocs := []string{
		"documents.created_at timestamp with time zone NO",
		"documents.id uuid NO",
		"documents.name text NO",
		"documents.name_key text NO",
		"documents.page_count integer YES",
		"documents.rejection_reason text YES",
		"documents.status text NO",
		"documents.subject_id uuid NO",
	}
	got := query[string](t, url, `SELECT table_name || '.' || column_name || ' ' || data_type || ' ' || is_nullable
		FROM information_schema.columns WHERE table_schema = 'public' AND table_name = 'documents'
		ORDER BY 1`)
	if !slices.Equal(got, wantDocs) {
		t.Errorf("documents columns:\n got %v\nwant %v", got, wantDocs)
	}

	wantPages := []string{
		"pages.document_id uuid NO",
		"pages.id uuid NO",
		"pages.number integer NO",
		"pages.text text NO",
	}
	got = query[string](t, url, `SELECT table_name || '.' || column_name || ' ' || data_type || ' ' || is_nullable
		FROM information_schema.columns WHERE table_schema = 'public' AND table_name = 'pages'
		ORDER BY 1`)
	if !slices.Equal(got, wantPages) {
		t.Errorf("pages columns:\n got %v\nwant %v", got, wantPages)
	}

	// name_key is computed by the database, with the wrapper of migration 00005.
	gen := query[string](t, url, `SELECT is_generated || ' ' || generation_expression
		FROM information_schema.columns WHERE table_name = 'documents' AND column_name = 'name_key'`)
	if len(gen) != 1 || !strings.HasPrefix(gen[0], "ALWAYS ") ||
		!strings.Contains(gen[0], "immutable_unaccent(lower(name))") {
		t.Errorf("name_key generation: %v, want ALWAYS immutable_unaccent(lower(name))", gen)
	}

	// The name is taken only among processing and ready, which is invariant 4.
	wantIdx := []string{
		"documents (subject_id, name_key) unique WHERE ((status = ANY (ARRAY['processing'::text, 'ready'::text])))",
		"documents (subject_id, name_key, id)",
	}
	gotIdx := query[string](t, url, `SELECT i.indrelid::regclass::text || ' (' ||
			(SELECT string_agg(a.attname, ', ' ORDER BY k.ord) FROM unnest(i.indkey) WITH ORDINALITY k(attnum, ord)
			 JOIN pg_attribute a ON a.attrelid = i.indrelid AND a.attnum = k.attnum) || ')'
			|| CASE WHEN i.indisunique THEN ' unique' ELSE '' END
			|| CASE WHEN i.indpred IS NULL THEN '' ELSE ' WHERE (' || pg_get_expr(i.indpred, i.indrelid) || ')' END
		FROM pg_index i
		WHERE i.indrelid::regclass::text = 'documents'
		AND NOT EXISTS (SELECT 1 FROM pg_constraint c WHERE c.conindid = i.indexrelid)
		ORDER BY 1`)
	if !slices.Equal(gotIdx, wantIdx) {
		t.Errorf("documents indexes:\n got %v\nwant %v", gotIdx, wantIdx)
	}

	wantCons := []string{
		"documents.documents_name_length c CHECK (((char_length(name) >= 1) AND (char_length(name) <= 255)))",
		"documents.documents_name_trimmed c CHECK ((name = btrim(name)))",
		"documents.documents_page_count c CHECK (((page_count >= 1) AND (page_count <= 300)))",
		"documents.documents_page_count_with_status c CHECK (((status = 'ready'::text) = (page_count IS NOT NULL)))",
		"documents.documents_pkey p PRIMARY KEY (id)",
		"documents.documents_rejection_reason c CHECK ((rejection_reason = ANY (ARRAY['scanned'::text, 'corrupted'::text, 'password_protected'::text, 'too_many_pages'::text, 'processing_failed'::text])))",
		"documents.documents_rejection_reason_with_status c CHECK (((status = 'rejected'::text) = (rejection_reason IS NOT NULL)))",
		"documents.documents_status c CHECK ((status = ANY (ARRAY['processing'::text, 'ready'::text, 'rejected'::text])))",
		"documents.documents_subject_id_fkey f FOREIGN KEY (subject_id) REFERENCES subjects(id) ON DELETE CASCADE",
		"pages.pages_document_id_fkey f FOREIGN KEY (document_id) REFERENCES documents(id) ON DELETE CASCADE",
		"pages.pages_document_id_number_key u UNIQUE (document_id, number)",
		"pages.pages_number c CHECK ((number >= 1))",
		"pages.pages_pkey p PRIMARY KEY (id)",
	}
	gotCons := query[string](t, url, `SELECT conrelid::regclass::text || '.' || conname || ' ' || contype::text || ' ' || pg_get_constraintdef(oid)
		FROM pg_constraint WHERE conrelid::regclass::text IN ('documents', 'pages') AND contype IN ('p', 'u', 'f', 'c')`)
	slices.Sort(wantCons)
	slices.Sort(gotCons)
	if !slices.Equal(gotCons, wantCons) {
		t.Errorf("constraints:\n got %v\nwant %v", gotCons, wantCons)
	}
}

func TestDocumentsMigrationDown(t *testing.T) {
	url := upAll(t)
	ctx := context.Background()
	if _, err := testsupport.Migrations(t, url).DownTo(ctx, 5); err != nil {
		t.Fatalf("down: %v", err)
	}
	if left := query[string](t, url, `SELECT tablename::text FROM pg_tables
		WHERE schemaname = 'public' AND tablename IN ('documents', 'pages') ORDER BY 1`); len(left) != 0 {
		t.Fatalf("after down: %v still exist", left)
	}
	// subjects and the account tables are untouched by this migration's down.
	if tables := query[string](t, url, `SELECT tablename::text FROM pg_tables WHERE schemaname = 'public'
		AND tablename IN ('users', 'sessions', 'login_attempts', 'password_resets', 'subjects') ORDER BY 1`); len(tables) != 5 {
		t.Fatalf("tables after down: %v, want all five", tables)
	}
	if _, err := testsupport.Migrations(t, url).Up(ctx); err != nil {
		t.Fatalf("up again: %v", err)
	}
	if n := query[int](t, url, `SELECT count(*)::int FROM pg_tables
		WHERE schemaname = 'public' AND tablename IN ('documents', 'pages')`); !slices.Equal(n, []int{2}) {
		t.Fatalf("after up again: %v of the two tables", n)
	}
}

func TestDocumentsMigrationConstraints(t *testing.T) {
	url := upAll(t)
	ctx := context.Background()
	conn, err := pgx.Connect(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close(ctx)

	if _, err := conn.Exec(ctx, `INSERT INTO users (id, email, password_hash)
		VALUES ($1, 'owner@x.com', 'h')`, documentsOwner); err != nil {
		t.Fatal(err)
	}
	if _, err := conn.Exec(ctx, `INSERT INTO subjects (id, user_id, name)
		VALUES ($1, $1, 'Gestão e Qualidade de Software')`, documentsOwner); err != nil {
		t.Fatal(err)
	}
	insert := func(name, status string, reason, pages any) error {
		_, err := conn.Exec(ctx, `INSERT INTO documents (id, subject_id, name, status, rejection_reason, page_count)
			VALUES (gen_random_uuid(), $1, $2, $3, $4, $5)`, documentsOwner, name, status, reason, pages)
		return err
	}
	refused := func(t *testing.T, what string, err error, constraint string) {
		t.Helper()
		if err == nil {
			t.Fatalf("%s was accepted, want %s to refuse it", what, constraint)
		}
		if !strings.Contains(err.Error(), constraint) {
			t.Fatalf("%s: %v, want %s", what, err, constraint)
		}
	}

	refused(t, "a name with spaces at the ends", insert("  aula.pdf  ", "processing", nil, nil), "documents_name_trimmed")
	refused(t, "an empty name", insert("", "processing", nil, nil), "documents_name_length")
	refused(t, "a name of 256 characters", insert(strings.Repeat("a", 256), "processing", nil, nil), "documents_name_length")
	refused(t, "an unknown status", insert("x.pdf", "done", nil, nil), "documents_status")
	refused(t, "an unknown reason", insert("x.pdf", "rejected", "unreadable", nil), "documents_rejection_reason")
	refused(t, "a rejected PDF with no reason", insert("x.pdf", "rejected", nil, nil), "documents_rejection_reason_with_status")
	refused(t, "a processing PDF with a reason", insert("x.pdf", "processing", "scanned", nil), "documents_rejection_reason_with_status")
	refused(t, "a ready PDF with no page count", insert("x.pdf", "ready", nil, nil), "documents_page_count_with_status")
	refused(t, "a processing PDF with a page count", insert("x.pdf", "processing", nil, 10), "documents_page_count_with_status")
	refused(t, "a ready PDF of 301 pages", insert("x.pdf", "ready", nil, 301), "documents_page_count")
	refused(t, "a ready PDF of 0 pages", insert("x.pdf", "ready", nil, 0), "documents_page_count")

	if err := insert("aula-01.pdf", "ready", nil, 300); err != nil {
		t.Fatalf("a ready PDF of 300 pages: %v, want accepted", err)
	}
	if err := insert("aula-02.pdf", "rejected", "scanned", nil); err != nil {
		t.Fatalf("a rejected PDF with a reason: %v, want accepted", err)
	}
	if err := insert(strings.Repeat("ç", 255)+".pdf", "processing", nil, nil); err == nil {
		t.Fatal("a name of 259 characters was accepted, want documents_name_length to refuse it")
	}

	// Invariant 4: the name is taken by a processing or a ready PDF, ignoring case and
	// accents, and freed by a rejected one.
	if err := insert("AULA-01.PDF", "processing", nil, nil); err == nil {
		t.Fatal("a second processing PDF named AULA-01.PDF was accepted, want the partial unique index to refuse it")
	}
	if err := insert("AULA-02.PDF", "processing", nil, nil); err != nil {
		t.Fatalf("a PDF with the name of a rejected one: %v, want accepted", err)
	}

	// name_key is the database's, in every form of writing.
	if _, err := conn.Exec(ctx, `INSERT INTO documents (id, subject_id, name, name_key)
		VALUES (gen_random_uuid(), $1, 'aula-03.pdf', 'aula-03.pdf')`, documentsOwner); err == nil {
		t.Fatal("an INSERT writing name_key was accepted")
	}

	// Invariant 19: a page number starts at 1 and appears once in a PDF.
	doc := query[string](t, url, `SELECT id::text FROM documents WHERE name = 'aula-01.pdf'`)
	if len(doc) != 1 {
		t.Fatalf("documents rows for aula-01.pdf: %v", doc)
	}
	page := func(number int) error {
		_, err := conn.Exec(ctx, `INSERT INTO pages (id, document_id, number, text)
			VALUES (gen_random_uuid(), $1, $2, 'texto')`, doc[0], number)
		return err
	}
	refused(t, "page number 0", page(0), "pages_number")
	if err := page(1); err != nil {
		t.Fatalf("page number 1: %v, want accepted", err)
	}
	refused(t, "page number 1 twice", page(1), "pages_document_id_number_key")
}
