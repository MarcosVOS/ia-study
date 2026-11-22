package document_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"uuid"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/MarcosVOS/ia-study/api/internal/adapters/out/postgres"
	"github.com/MarcosVOS/ia-study/api/internal/adapters/out/s3"
	appdocument "github.com/MarcosVOS/ia-study/api/internal/app/document"
	"github.com/MarcosVOS/ia-study/api/internal/domain/document"
	"github.com/MarcosVOS/ia-study/api/internal/testsupport"
)

// The delete at its own layer (US-12): who may delete, what goes with the row, and what
// the service does for a PDF that is not the student's or is not there any more. The
// route's answers are the http adapter's; these are the decisions behind them.

func newDeleteEnv(t *testing.T) (*appdocument.Service, *pgxpool.Pool, uuid.UUID, uuid.UUID) {
	t.Helper()
	ctx := context.Background()
	pool := testsupport.Postgres(t)
	cfg := testsupport.Storage(t)
	store := s3.NewStore(s3.NewClient(cfg), cfg.Bucket)
	uow, err := postgres.NewUnitOfWork(pool, postgres.Constraints)
	if err != nil {
		t.Fatal(err)
	}
	userID, subjectID := uuid.NewV7(), uuid.NewV7()
	if _, err := pool.Exec(ctx, `INSERT INTO users (id, email, password_hash) VALUES ($1, 'ana@x.com', 'h')`, userID); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO subjects (id, user_id, name) VALUES ($1, $2, 'Gestão')`, subjectID, userID); err != nil {
		t.Fatal(err)
	}
	return appdocument.New(uow, store, nil), pool, userID, subjectID
}

func count(t *testing.T, pool *pgxpool.Pool, sql string, args ...any) int {
	t.Helper()
	var n int
	if err := pool.QueryRow(context.Background(), sql, args...).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func TestDeleteDocumentService(t *testing.T) {
	ctx := context.Background()

	upload := func(t *testing.T, svc *appdocument.Service, userID, subjectID uuid.UUID, name string) document.Document {
		t.Helper()
		data := testsupport.PDF("Qualidade de Software")
		doc, err := svc.Upload(ctx, userID, subjectID, name, strings.NewReader(string(data)), int64(len(data)))
		if err != nil {
			t.Fatal(err)
		}
		return doc
	}

	t.Run("deletes the student's PDF and enqueues the object removal", func(t *testing.T) {
		svc, pool, userID, subjectID := newDeleteEnv(t)
		doc := upload(t, svc, userID, subjectID, "aula-01.pdf")

		if err := svc.Delete(ctx, userID, doc.ID); err != nil {
			t.Fatalf("Delete: %v", err)
		}

		if n := count(t, pool, `SELECT count(*)::int FROM documents WHERE id = $1`, doc.ID); n != 0 {
			t.Errorf("documents rows %d, want 0", n)
		}
		if n := count(t, pool, `SELECT count(*)::int FROM river_job WHERE kind = 'document.delete_object'
			AND args->>'document_id' = $1`, doc.ID.String()); n != 1 {
			t.Errorf("%d removal jobs, want 1", n)
		}
	})

	t.Run("another student's PDF is not found and nothing happens to it", func(t *testing.T) {
		svc, pool, userID, subjectID := newDeleteEnv(t)
		doc := upload(t, svc, userID, subjectID, "aula-01.pdf")
		bob := uuid.NewV7()

		err := svc.Delete(ctx, bob, doc.ID)

		if !errors.Is(err, document.ErrNotFound) {
			t.Fatalf("Delete for another student answered %v, want ErrNotFound", err)
		}
		if n := count(t, pool, `SELECT count(*)::int FROM documents WHERE id = $1`, doc.ID); n != 1 {
			t.Errorf("her PDF is gone after his delete")
		}
		if n := count(t, pool, `SELECT count(*)::int FROM river_job WHERE kind = 'document.delete_object'`); n != 0 {
			t.Errorf("%d removal jobs after another student's delete, want 0", n)
		}
	})

	t.Run("a PDF already deleted is not found and enqueues nothing more", func(t *testing.T) {
		svc, pool, userID, subjectID := newDeleteEnv(t)
		doc := upload(t, svc, userID, subjectID, "aula-01.pdf")
		if err := svc.Delete(ctx, userID, doc.ID); err != nil {
			t.Fatal(err)
		}

		err := svc.Delete(ctx, userID, doc.ID)

		if !errors.Is(err, document.ErrNotFound) {
			t.Fatalf("the second Delete answered %v, want ErrNotFound", err)
		}
		if n := count(t, pool, `SELECT count(*)::int FROM river_job WHERE kind = 'document.delete_object'`); n != 1 {
			t.Errorf("%d removal jobs after deleting twice, want the 1 of the first", n)
		}
	})

	t.Run("an id nobody has is not found", func(t *testing.T) {
		svc, pool, userID, _ := newDeleteEnv(t)

		err := svc.Delete(ctx, userID, uuid.NewV7())

		if !errors.Is(err, document.ErrNotFound) {
			t.Fatalf("Delete of an id nobody has answered %v, want ErrNotFound", err)
		}
		if n := count(t, pool, `SELECT count(*)::int FROM river_job WHERE kind = 'document.delete_object'`); n != 0 {
			t.Errorf("%d removal jobs, want 0", n)
		}
	})
}
