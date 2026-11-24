package subject_test

import (
	"context"
	"errors"
	"testing"
	"uuid"

	"github.com/MarcosVOS/ia-study/api/internal/domain/subject"
)

// TestDelete is the use case of US-09 at its own layer: the subject goes with everything
// under it and one object removal per PDF is queued, and every way there is no row to
// take answers subject.ErrNotFound (item 0014, C2, C7, C8).
func TestDelete(t *testing.T) {
	ctx := context.Background()

	// documents writes two ready PDFs with a page each into the subject, which the
	// deletion has to take with it and enqueue a removal for.
	documents := func(t *testing.T, e env, subjectID uuid.UUID) []uuid.UUID {
		t.Helper()
		ids := []uuid.UUID{uuid.NewV7(), uuid.NewV7()}
		for i, id := range ids {
			if _, err := e.pool.Exec(ctx, `INSERT INTO documents (id, subject_id, name, status, page_count)
				VALUES ($1::uuid, $2::uuid, $3, 'ready', 1)`,
				id.String(), subjectID.String(), []string{"aula-01.pdf", "aula-02.pdf"}[i]); err != nil {
				t.Fatal(err)
			}
			if _, err := e.pool.Exec(ctx, `INSERT INTO pages (id, document_id, number, text)
				VALUES (gen_random_uuid(), $1::uuid, 1, 'qualidade')`, id.String()); err != nil {
				t.Fatal(err)
			}
		}
		return ids
	}

	t.Run("deletes", func(t *testing.T) {
		e := newEnv(t)
		ana := e.student(t, "ana@x.com")
		created, err := e.svc.Create(ctx, ana, "Gestão e Qualidade de Software")
		if err != nil {
			t.Fatal(err)
		}
		pdfs := documents(t, e, created.Subject.ID)

		if err := e.svc.Delete(ctx, ana, created.Subject.ID); err != nil {
			t.Fatal(err)
		}
		if n := e.count(t, `SELECT count(*) FROM subjects WHERE id = $1::uuid`, created.Subject.ID.String()); n != 0 {
			t.Errorf("subjects rows: %d, want 0", n)
		}
		if n := e.count(t, `SELECT count(*) FROM documents`); n != 0 {
			t.Errorf("documents rows: %d, want 0, through the cascade", n)
		}
		if n := e.count(t, `SELECT count(*) FROM pages`); n != 0 {
			t.Errorf("pages rows: %d, want 0, through the cascade", n)
		}
		for _, pdf := range pdfs {
			if n := e.count(t, `SELECT count(*) FROM river_job WHERE kind = 'document.delete_object'
				AND queue = 'documents' AND args->>'document_id' = $1`, pdf.String()); n != 1 {
				t.Errorf("%d removal jobs for %s, want 1", n, pdf)
			}
		}
	})

	t.Run("another_student", func(t *testing.T) {
		e := newEnv(t)
		ana := e.student(t, "ana@x.com")
		bob := e.student(t, "bob@x.com")
		his, err := e.svc.Create(ctx, bob, "Banco de Dados")
		if err != nil {
			t.Fatal(err)
		}
		documents(t, e, his.Subject.ID)

		if err := e.svc.Delete(ctx, ana, his.Subject.ID); !errors.Is(err, subject.ErrNotFound) {
			t.Errorf("another student's id = %v, want subject.ErrNotFound", err)
		}
		// The same answer as an id nobody has, which is what RF-39 requires.
		if err := e.svc.Delete(ctx, ana, uuid.NewV7()); !errors.Is(err, subject.ErrNotFound) {
			t.Errorf("an unknown id = %v, want subject.ErrNotFound", err)
		}
		if n := e.count(t, `SELECT count(*) FROM subjects WHERE id = $1::uuid`, his.Subject.ID.String()); n != 1 {
			t.Error("his subject went away on her request")
		}
		if n := e.count(t, `SELECT count(*) FROM documents`); n != 2 {
			t.Errorf("documents rows: %d, want his 2 untouched", n)
		}
		// Nothing is queued while the rows are still there (ADR-0007).
		if n := e.count(t, `SELECT count(*) FROM river_job WHERE kind = 'document.delete_object'`); n != 0 {
			t.Errorf("%d removal jobs after a refused delete, want 0", n)
		}
	})

	t.Run("already_deleted", func(t *testing.T) {
		e := newEnv(t)
		ana := e.student(t, "ana@x.com")
		created, err := e.svc.Create(ctx, ana, "Gestão e Qualidade de Software")
		if err != nil {
			t.Fatal(err)
		}
		documents(t, e, created.Subject.ID)

		if err := e.svc.Delete(ctx, ana, created.Subject.ID); err != nil {
			t.Fatal(err)
		}
		if err := e.svc.Delete(ctx, ana, created.Subject.ID); !errors.Is(err, subject.ErrNotFound) {
			t.Errorf("the second delete = %v, want subject.ErrNotFound", err)
		}
		if n := e.count(t, `SELECT count(*) FROM river_job WHERE kind = 'document.delete_object'`); n != 2 {
			t.Errorf("%d removal jobs after deleting twice, want the 2 of the first delete", n)
		}
	})
}
