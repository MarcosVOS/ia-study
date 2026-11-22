package postgres_test

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"uuid"

	"github.com/MarcosVOS/ia-study/api/internal/adapters/out/postgres"
	"github.com/MarcosVOS/ia-study/api/internal/adapters/out/postgres/db"
	"github.com/MarcosVOS/ia-study/api/internal/app"
	appdocument "github.com/MarcosVOS/ia-study/api/internal/app/document"
	"github.com/MarcosVOS/ia-study/api/internal/domain/document"
	"github.com/MarcosVOS/ia-study/api/internal/testsupport"
)

// The documents repository against a real PostgreSQL: the index that decides a repeated
// name under concurrency (invariant 4), and the plan of the list of T-06.

// TestDocumentNameRace is invariant 4 under two uploads at once: the partial unique
// index decides, so exactly one of them wins and the other sees the domain error.
func TestDocumentNameRace(t *testing.T) {
	ctx := context.Background()
	pool := testsupport.Postgres(t)
	uow, err := postgres.NewUnitOfWork(pool, postgres.Constraints)
	if err != nil {
		t.Fatal(err)
	}
	userID, subjectID := uuid.NewV7(), uuid.NewV7()
	if _, err := pool.Exec(ctx, `INSERT INTO users (id, email, password_hash) VALUES ($1, 'race@x.com', 'h')`, userID); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO subjects (id, user_id, name) VALUES ($1, $2, 'Gestão')`, subjectID, userID); err != nil {
		t.Fatal(err)
	}

	// Twenty inserts of the same name, released together: one row, nineteen refusals.
	const n = 20
	start := make(chan struct{})
	errs := make([]error, n)
	var wg sync.WaitGroup
	for i := range errs {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			errs[i] = uow.Do(ctx, func(ctx context.Context, tx app.Tx) error {
				return tx.Documents().Create(ctx, document.Document{
					ID: uuid.NewV7(), SubjectID: subjectID, Name: "aula-01.pdf", Status: document.Processing,
				})
			})
		}()
	}
	close(start)
	wg.Wait()

	taken, other := 0, 0
	for _, err := range errs {
		switch {
		case err == nil:
		case strings.Contains(err.Error(), document.ErrNameTaken.Error()):
			taken++
		default:
			other++
			t.Errorf("unexpected error: %v", err)
		}
	}
	if taken != n-1 || other != 0 {
		t.Errorf("%d refusals as a taken name of %d inserts, want %d", taken, n, n-1)
	}
	var rows int
	if err := pool.QueryRow(ctx, `SELECT count(*)::int FROM documents WHERE subject_id = $1`, subjectID).Scan(&rows); err != nil {
		t.Fatal(err)
	}
	if rows != 1 {
		t.Errorf("%d documents rows, want exactly 1", rows)
	}

	// A rejected PDF frees the name, which is what makes the index partial.
	if _, err := pool.Exec(ctx,
		`UPDATE documents SET status = 'rejected', rejection_reason = 'scanned' WHERE subject_id = $1`, subjectID); err != nil {
		t.Fatal(err)
	}
	if err := uow.Do(ctx, func(ctx context.Context, tx app.Tx) error {
		return tx.Documents().Create(ctx, document.Document{
			ID: uuid.NewV7(), SubjectID: subjectID, Name: "AULA-01.pdf", Status: document.Processing,
		})
	}); err != nil {
		t.Errorf("the name of a rejected PDF: %v, want accepted", err)
	}
}

// TestDocumentListUsesIndex is the plan of the list of T-06, asserted the way the list
// of T-05 is: EXPLAIN over the statement sqlc generated, with the sequential-scan
// fallback disabled, so a statement no index can serve shows up as a scan.
func TestDocumentListUsesIndex(t *testing.T) {
	ctx := context.Background()
	pool := testsupport.Postgres(t)

	userID, subjectID := uuid.NewV7(), uuid.NewV7()
	if _, err := pool.Exec(ctx, `INSERT INTO users (id, email, password_hash) VALUES ($1, 'plan@x.com', 'h')`, userID); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO subjects (id, user_id, name) VALUES ($1, $2, 'Gestão')`, subjectID, userID); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx,
		`INSERT INTO documents (id, subject_id, name)
		 SELECT uuidv7(), $1, 'aula-' || g || '.pdf' FROM generate_series(1, 500) AS g`, subjectID); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `ANALYZE documents`); err != nil {
		t.Fatal(err)
	}

	indexes := []string{"documents_subject_id_name_key_id_idx", "documents_subject_id_name_key_key"}
	for _, c := range []struct {
		name  string
		terms []string
	}{
		{"the list", []string{}},
		{"the search", []string{"aula"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			conn, err := pool.Acquire(ctx)
			if err != nil {
				t.Fatal(err)
			}
			defer conn.Release()
			if _, err := conn.Exec(ctx, `SET enable_seqscan = off`); err != nil {
				t.Fatal(err)
			}
			rows, err := conn.Query(ctx, "EXPLAIN "+db.ListDocumentsSQL,
				userID.String(), subjectID.String(), "", uuid.UUID{}.String(), c.terms, 51)
			if err != nil {
				t.Fatal(err)
			}
			defer rows.Close()
			var lines []string
			for rows.Next() {
				var line string
				if err := rows.Scan(&line); err != nil {
					t.Fatal(err)
				}
				lines = append(lines, line)
			}
			if err := rows.Err(); err != nil {
				t.Fatal(err)
			}
			plan := strings.Join(lines, "\n")
			if strings.Contains(plan, "Seq Scan on documents") {
				t.Errorf("%s falls back to a sequential scan of documents:\n%s", c.name, plan)
			}
			used := false
			for _, idx := range indexes {
				if strings.Contains(plan, idx) {
					used = true
				}
			}
			if !used {
				t.Errorf("%s uses none of %v:\n%s", c.name, indexes, plan)
			}
		})
	}
}

// TestDocumentDeleteAndJobAreOneTransaction is item 0013 door 2: the rows and the job
// that removes the object belong to the same transaction, so a transaction that does not
// commit leaves the PDF where it was and queues nothing - an object is never removed
// while its rows are still there (ADR-0007).
func TestDocumentDeleteAndJobAreOneTransaction(t *testing.T) {
	ctx := context.Background()
	pool := testsupport.Postgres(t)
	uow, err := postgres.NewUnitOfWork(pool, postgres.Constraints)
	if err != nil {
		t.Fatal(err)
	}
	userID, subjectID, documentID := uuid.NewV7(), uuid.NewV7(), uuid.NewV7()
	if _, err := pool.Exec(ctx, `INSERT INTO users (id, email, password_hash) VALUES ($1, 'ana@x.com', 'h')`, userID); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO subjects (id, user_id, name) VALUES ($1, $2, 'Gestão')`, subjectID, userID); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO documents (id, subject_id, name, status, page_count)
		VALUES ($1, $2, 'aula-01.pdf', 'ready', 2)`, documentID, subjectID); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO pages (id, document_id, number, text)
		VALUES (gen_random_uuid(), $1, 1, 'qualidade')`, documentID); err != nil {
		t.Fatal(err)
	}

	count := func(t *testing.T, sql string, args ...any) int {
		t.Helper()
		var n int
		if err := pool.QueryRow(ctx, sql, args...).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}

	refused := errors.New("the rest of the request failed")
	err = uow.Do(ctx, func(ctx context.Context, tx app.Tx) error {
		deleted, err := tx.Documents().Delete(ctx, documentID)
		if err != nil {
			return err
		}
		if !deleted {
			t.Error("Delete reported no row to delete")
		}
		if err := tx.Jobs().Enqueue(ctx, appdocument.DeleteObject{DocumentID: documentID}); err != nil {
			return err
		}
		return refused
	})
	if !errors.Is(err, refused) {
		t.Fatalf("the transaction answered %v, want the refusal that rolls it back", err)
	}

	if n := count(t, `SELECT count(*)::int FROM documents WHERE id = $1`, documentID); n != 1 {
		t.Errorf("documents rows %d after the rollback, want the 1 that was there", n)
	}
	if n := count(t, `SELECT count(*)::int FROM pages WHERE document_id = $1`, documentID); n != 1 {
		t.Errorf("pages rows %d after the rollback, want the 1 that was there", n)
	}
	if n := count(t, `SELECT count(*)::int FROM river_job WHERE kind = 'document.delete_object'`); n != 0 {
		t.Errorf("%d removal jobs after the rollback, want 0", n)
	}

	// The same two writes, committed: the rows go, the pages follow through the cascade
	// and exactly one removal is queued.
	if err := uow.Do(ctx, func(ctx context.Context, tx app.Tx) error {
		if _, err := tx.Documents().Delete(ctx, documentID); err != nil {
			return err
		}
		return tx.Jobs().Enqueue(ctx, appdocument.DeleteObject{DocumentID: documentID})
	}); err != nil {
		t.Fatal(err)
	}
	if n := count(t, `SELECT count(*)::int FROM documents WHERE id = $1`, documentID); n != 0 {
		t.Errorf("documents rows %d after the commit, want 0", n)
	}
	if n := count(t, `SELECT count(*)::int FROM pages WHERE document_id = $1`, documentID); n != 0 {
		t.Errorf("pages rows %d after the commit, want 0", n)
	}
	if n := count(t, `SELECT count(*)::int FROM river_job WHERE kind = 'document.delete_object'
		AND args->>'document_id' = $1`, documentID.String()); n != 1 {
		t.Errorf("%d removal jobs after the commit, want 1", n)
	}
}
