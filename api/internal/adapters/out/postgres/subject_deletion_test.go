package postgres_test

import (
	"context"
	"errors"
	"sync"
	"testing"
	"uuid"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/MarcosVOS/ia-study/api/internal/adapters/out/postgres"
	"github.com/MarcosVOS/ia-study/api/internal/app"
	appdocument "github.com/MarcosVOS/ia-study/api/internal/app/document"
	"github.com/MarcosVOS/ia-study/api/internal/testsupport"
)

// The delete of US-09 at its own layer: what the statement reports is the only thing the
// route turns into a 204 or a 404, and the rows and the jobs of the removal are one
// transaction (item 0014, C6, C8, C10).

// countWhere is the package's count with arguments, which the rows of one subject need.
func countWhere(t *testing.T, pool *pgxpool.Pool, sql string, args ...any) int {
	t.Helper()
	var n int
	if err := pool.QueryRow(context.Background(), sql, args...).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// deletableSubject gives a student, a subject holding two ready PDFs with a page each,
// and the unit of work to reach them through.
func deletableSubject(t *testing.T) (app.UnitOfWork, *pgxpool.Pool, uuid.UUID, uuid.UUID, []uuid.UUID) {
	t.Helper()
	ctx := context.Background()
	pool := testsupport.Postgres(t)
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
	documents := []uuid.UUID{uuid.NewV7(), uuid.NewV7()}
	for i, id := range documents {
		if _, err := pool.Exec(ctx, `INSERT INTO documents (id, subject_id, name, status, page_count)
			VALUES ($1, $2, $3, 'ready', 1)`, id, subjectID, []string{"aula-01.pdf", "aula-02.pdf"}[i]); err != nil {
			t.Fatal(err)
		}
		if _, err := pool.Exec(ctx, `INSERT INTO pages (id, document_id, number, text)
			VALUES (gen_random_uuid(), $1, 1, 'qualidade')`, id); err != nil {
			t.Fatal(err)
		}
	}
	return uow, pool, userID, subjectID, documents
}

// TestSubjectDeleteReportsWhetherARowWentAway: the delete answers what it did, and that
// answer is the only thing the route turns into a 204 or a 404. A delete that always
// claimed to have removed a row would tell a student a subject went away twice, and would
// hand another student's subject the same success as their own.
func TestSubjectDeleteReportsWhetherARowWentAway(t *testing.T) {
	ctx := context.Background()
	uow, _, userID, subjectID, _ := deletableSubject(t)

	deleted := func(t *testing.T, owner, id uuid.UUID) bool {
		t.Helper()
		var out bool
		if err := uow.Do(ctx, func(ctx context.Context, tx app.Tx) (err error) {
			out, err = tx.Subjects().Delete(ctx, owner, id)
			return err
		}); err != nil {
			t.Fatal(err)
		}
		return out
	}

	// Another student's id, while the row is still there: scoped to the owner in the
	// statement itself, so no read can disagree with it (RF-39).
	if deleted(t, uuid.NewV7(), subjectID) {
		t.Error("another student's delete reported a deletion")
	}
	if !deleted(t, userID, subjectID) {
		t.Error("the delete of the row that was there reported no deletion")
	}
	if deleted(t, userID, subjectID) {
		t.Error("the second delete of the same id reported a deletion, so a 404 would answer 204")
	}
	if deleted(t, userID, uuid.NewV7()) {
		t.Error("the delete of an id nobody has reported a deletion")
	}
}

// TestSubjectDeleteUnderInterleavedTransactions is the race of two tabs of the same
// student, with nothing serialising them before the delete: both transactions reach the
// statement together, and the row lock inside it is what tells them apart. The loser is
// the case the service turns into a 404, and a delete that always reported success would
// give it a 204 and a second set of object removals.
func TestSubjectDeleteUnderInterleavedTransactions(t *testing.T) {
	ctx := context.Background()
	uow, pool, userID, subjectID, _ := deletableSubject(t)

	ready := make(chan struct{}, 2)
	go_ := make(chan struct{})
	results := make([]bool, 2)
	var wg sync.WaitGroup
	for i := range results {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := uow.Do(ctx, func(ctx context.Context, tx app.Tx) error {
				// Both transactions are open and inside the unit of work before either
				// runs the statement, so neither waits on anything the other read.
				ready <- struct{}{}
				<-go_
				deleted, err := tx.Subjects().Delete(ctx, userID, subjectID)
				results[i] = deleted
				return err
			}); err != nil {
				t.Error(err)
			}
		}()
	}
	<-ready
	<-ready
	close(go_)
	wg.Wait()

	if results[0] == results[1] {
		t.Errorf("both transactions answered %v, want exactly one of them to have deleted the row", results[0])
	}
	if n := countWhere(t, pool, `SELECT count(*) FROM subjects WHERE id = $1`, subjectID); n != 0 {
		t.Errorf("subjects rows %d after both transactions, want 0", n)
	}
}

// TestSubjectDeleteAndJobsAreOneTransaction: the rows and the jobs that remove the
// objects belong to the same transaction, so a transaction that does not commit leaves
// the subject, its PDFs and its pages where they were and queues nothing - an object is
// never removed while its rows are still there (ADR-0007).
func TestSubjectDeleteAndJobsAreOneTransaction(t *testing.T) {
	ctx := context.Background()
	uow, pool, userID, subjectID, documents := deletableSubject(t)

	refused := errors.New("the rest of the request failed")
	err := uow.Do(ctx, func(ctx context.Context, tx app.Tx) error {
		deleted, err := tx.Subjects().Delete(ctx, userID, subjectID)
		if err != nil {
			return err
		}
		if !deleted {
			t.Error("Delete reported no row to delete")
		}
		for _, id := range documents {
			if err := tx.Jobs().Enqueue(ctx, appdocument.DeleteObject{DocumentID: id}); err != nil {
				return err
			}
		}
		return refused
	})
	if !errors.Is(err, refused) {
		t.Fatalf("the transaction answered %v, want the refusal that rolls it back", err)
	}

	if n := countWhere(t, pool, `SELECT count(*) FROM subjects WHERE id = $1`, subjectID); n != 1 {
		t.Errorf("subjects rows %d after the rollback, want the 1 that was there", n)
	}
	if n := countWhere(t, pool, `SELECT count(*) FROM documents WHERE subject_id = $1`, subjectID); n != 2 {
		t.Errorf("documents rows %d after the rollback, want the 2 that were there", n)
	}
	if n := count(t, pool, `SELECT count(*) FROM pages`); n != 2 {
		t.Errorf("pages rows %d after the rollback, want the 2 that were there", n)
	}
	if n := count(t, pool, `SELECT count(*) FROM river_job WHERE kind = 'document.delete_object'`); n != 0 {
		t.Errorf("%d removal jobs after the rollback, want 0", n)
	}
}

// TestSubjectDeleteCascades: the PDFs and their pages go with the subject, through the
// cascades of migration 00006 and not through statements of their own, and another
// subject of the same student is left alone (C2, C4).
func TestSubjectDeleteCascades(t *testing.T) {
	ctx := context.Background()
	uow, pool, userID, subjectID, _ := deletableSubject(t)

	other := uuid.NewV7()
	if _, err := pool.Exec(ctx, `INSERT INTO subjects (id, user_id, name) VALUES ($1, $2, 'Banco de Dados')`, other, userID); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO documents (id, subject_id, name, status, page_count)
		VALUES (gen_random_uuid(), $1, 'aula-01.pdf', 'ready', 1)`, other); err != nil {
		t.Fatal(err)
	}

	if err := uow.Do(ctx, func(ctx context.Context, tx app.Tx) error {
		_, err := tx.Subjects().Delete(ctx, userID, subjectID)
		return err
	}); err != nil {
		t.Fatal(err)
	}

	if n := countWhere(t, pool, `SELECT count(*) FROM documents WHERE subject_id = $1`, subjectID); n != 0 {
		t.Errorf("documents rows %d, want 0", n)
	}
	if n := count(t, pool, `SELECT count(*) FROM pages`); n != 0 {
		t.Errorf("pages rows %d, want 0: they cascade through documents", n)
	}
	if n := countWhere(t, pool, `SELECT count(*) FROM documents WHERE subject_id = $1`, other); n != 1 {
		t.Errorf("the other subject's PDFs %d, want the 1 that was there", n)
	}
}
