package quiz_test

import (
	"context"
	"errors"
	"testing"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/MarcosVOS/ia-study/api/internal/adapters/out/postgres"
	"github.com/MarcosVOS/ia-study/api/internal/app"
	appdocument "github.com/MarcosVOS/ia-study/api/internal/app/document"
	appquiz "github.com/MarcosVOS/ia-study/api/internal/app/quiz"
	domain "github.com/MarcosVOS/ia-study/api/internal/domain/quiz"
	"github.com/MarcosVOS/ia-study/api/internal/testsupport"
)

// Preparing a session against a real PostgreSQL (ADR-0017). What the routes already
// assert at the boundary is not repeated here; what is asserted here is what only this
// layer decides: the transaction that writes the preparation and its job together, the
// notice it replaces, and the lock that serialises two requests of the same subject.

type env struct {
	svc       *appquiz.Service
	uow       app.UnitOfWork
	pool      *pgxpool.Pool
	userID    uuid.UUID
	subjectID uuid.UUID
	docID     uuid.UUID
}

func newEnv(t *testing.T) *env {
	t.Helper()
	pool := testsupport.Postgres(t)
	uow, err := postgres.NewUnitOfWork(pool, postgres.Constraints)
	if err != nil {
		t.Fatal(err)
	}
	e := &env{uow: uow, pool: pool, userID: uuid.NewV7(), subjectID: uuid.NewV7(), docID: uuid.NewV7()}
	e.svc = appquiz.New(uow)
	e.exec(t, `INSERT INTO users (id, email, password_hash) VALUES ($1, 'ana@x.com', 'h')`, e.userID)
	e.exec(t, `INSERT INTO subjects (id, user_id, name) VALUES ($1, $2, 'Gestão e Qualidade de Software')`,
		e.subjectID, e.userID)
	e.exec(t, `INSERT INTO documents (id, subject_id, name, status, page_count)
		VALUES ($1, $2, 'aula-01.pdf', 'ready', 2)`, e.docID, e.subjectID)
	for n := 1; n <= 2; n++ {
		e.exec(t, `INSERT INTO pages (id, document_id, number, text)
			VALUES (gen_random_uuid(), $1, $2, 'texto')`, e.docID, n)
	}
	return e
}

func (e *env) exec(t *testing.T, sql string, args ...any) {
	t.Helper()
	if _, err := e.pool.Exec(context.Background(), sql, args...); err != nil {
		t.Fatalf("%s: %v", sql, err)
	}
}

func (e *env) count(t *testing.T, sql string, args ...any) int {
	t.Helper()
	var n int
	if err := e.pool.QueryRow(context.Background(), sql, args...).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// query answers one integer column, for the assertions over a set of rows.
func (e *env) query(t *testing.T, sql string, args ...any) []int {
	t.Helper()
	rows, err := e.pool.Query(context.Background(), sql, args...)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var out []int
	for rows.Next() {
		var n int
		if err := rows.Scan(&n); err != nil {
			t.Fatal(err)
		}
		out = append(out, n)
	}
	return out
}

// bigDocument writes a ready PDF whose pages carry perPage characters each, for the
// assertions about the budget of the material sent to a provider.
func (e *env) bigDocument(t *testing.T, name string, pages, perPage int) uuid.UUID {
	t.Helper()
	id := uuid.NewV7()
	e.exec(t, `INSERT INTO documents (id, subject_id, name, status, page_count) VALUES ($1, $2, $3, 'ready', $4)`,
		id, e.subjectID, name, pages)
	for n := 1; n <= pages; n++ {
		e.exec(t, `INSERT INTO pages (id, document_id, number, text)
			VALUES (gen_random_uuid(), $1, $2, repeat('x', $3))`, id, n, perPage)
	}
	return id
}

// brokenQueue is the real transaction with an enqueue that refuses, which is how the
// test reaches the one failure that happens after every row of the preparation is
// written.
type brokenQueue struct{ app.UnitOfWork }

type brokenTx struct{ app.Tx }

type brokenJobs struct{}

var errQueueRefused = errors.New("the queue refused the job")

func (brokenJobs) Enqueue(context.Context, app.Job) error { return errQueueRefused }

func (t brokenTx) Jobs() app.Jobs { return brokenJobs{} }

func (u brokenQueue) Do(ctx context.Context, fn func(context.Context, app.Tx) error) error {
	return u.UnitOfWork.Do(ctx, func(ctx context.Context, tx app.Tx) error {
		return fn(ctx, brokenTx{tx})
	})
}

func TestPrepare(t *testing.T) {
	t.Run("writes_the_row_and_the_job", func(t *testing.T) {
		e := newEnv(t)
		prep, err := e.svc.Prepare(context.Background(), e.userID, e.subjectID, []uuid.UUID{e.docID}, 10)
		if err != nil {
			t.Fatalf("prepare: %v", err)
		}
		if prep.Status != domain.Running || prep.RequestedCount != 10 || len(prep.DocumentIDs) != 1 {
			t.Errorf("preparation %+v, want running, 10 questions and one chosen PDF", prep)
		}
		if n := e.count(t, `SELECT count(*) FROM quiz_preparations WHERE id = $1 AND subject_id = $2
			AND status = 'running' AND requested_count = 10`, prep.ID, e.subjectID); n != 1 {
			t.Errorf("rows of the preparation: %d, want 1", n)
		}
		if n := e.count(t, `SELECT count(*) FROM quiz_preparation_documents
			WHERE quiz_preparation_id = $1 AND document_id = $2`, prep.ID, e.docID); n != 1 {
			t.Errorf("chosen PDFs: %d, want 1", n)
		}
		if n := e.count(t, `SELECT count(*) FROM river_job WHERE kind = 'quiz.prepare'
			AND queue = 'quiz_preparation' AND args->>'quiz_preparation_id' = $1::text`, prep.ID); n != 1 {
			t.Errorf("jobs on the quiz_preparation queue: %d, want 1", n)
		}
	})

	t.Run("a_failed_transaction_leaves_nothing", func(t *testing.T) {
		e := newEnv(t)
		// The enqueue is the last write of the transaction, so its refusal is the case
		// where every row of the preparation is already there (ADR-0008 rule 1).
		svc := appquiz.New(brokenQueue{e.uow})
		_, err := svc.Prepare(context.Background(), e.userID, e.subjectID, []uuid.UUID{e.docID}, 10)
		if !errors.Is(err, errQueueRefused) {
			t.Fatalf("prepare with a queue that refuses: %v, want the queue's error", err)
		}
		if n := e.count(t, `SELECT count(*) FROM quiz_preparations WHERE subject_id = $1`, e.subjectID); n != 0 {
			t.Errorf("preparations left: %d, want 0 - a preparation with no job blocks the subject for good", n)
		}
		if n := e.count(t, `SELECT count(*) FROM quiz_preparation_documents`); n != 0 {
			t.Errorf("chosen PDFs left: %d, want 0", n)
		}
		if n := e.count(t, `SELECT count(*) FROM river_job WHERE kind = 'quiz.prepare'`); n != 0 {
			t.Errorf("jobs left: %d, want 0", n)
		}
		// And the subject is free: the next preparation is accepted.
		if _, err := e.svc.Prepare(context.Background(), e.userID, e.subjectID, []uuid.UUID{e.docID}, 5); err != nil {
			t.Errorf("prepare after the rollback: %v, want accepted", err)
		}
	})

	t.Run("replaces_the_old_notice", func(t *testing.T) {
		// A preparation that ended does not block the next one: it is replaced by it,
		// which is what "Tentar de novo" does (invariant 8, RF-22).
		for _, status := range []string{"failed", "exhausted"} {
			t.Run(status, func(t *testing.T) {
				e := newEnv(t)
				var old uuid.UUID
				err := e.pool.QueryRow(context.Background(),
					`INSERT INTO quiz_preparations (id, subject_id, status, requested_count)
					 VALUES (gen_random_uuid(), $1, $2, 20) RETURNING id`, e.subjectID, status).Scan(&old)
				if err != nil {
					t.Fatal(err)
				}
				prep, err := e.svc.Prepare(context.Background(), e.userID, e.subjectID, []uuid.UUID{e.docID}, 5)
				if err != nil {
					t.Fatalf("prepare over a %s notice: %v", status, err)
				}
				if prep.ID == old {
					t.Fatal("the new preparation reused the old row's id")
				}
				if n := e.count(t, `SELECT count(*) FROM quiz_preparations WHERE id = $1`, old); n != 0 {
					t.Errorf("the %s notice: %d rows, want it replaced", status, n)
				}
				if n := e.count(t, `SELECT count(*) FROM quiz_preparations WHERE subject_id = $1
					AND status = 'running' AND requested_count = 5`, e.subjectID); n != 1 {
					t.Errorf("running preparations of the subject: %d, want the new one", n)
				}
			})
		}
	})
}

// TestPrepareRaces proves the lock, not the luck: a preparation waits on the subject's
// row, and it reads the two tables of invariant 8 only after taking it. Goroutines
// started together can still run in sequence, which would leave the branch the lock
// exists for asserted by nothing (L-020), so the interleaving is forced here - the test
// holds the row itself, writes the preparation under it, and only then commits.
func TestPrepareRaces(t *testing.T) {
	t.Run("forced_interleaving", testPrepareForcedInterleaving)
	t.Run("two_requests_together", testPrepareTwoRequestsTogether)
}

// testPrepareTwoRequestsTogether is the case the student can produce: two clicks at the
// same time. Exactly one preparation is created and the other request is refused, which
// is the outcome whichever of the lock and the unique index gets there first.
func testPrepareTwoRequestsTogether(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	start := make(chan struct{})
	errs := make(chan error, 2)
	for i := 0; i < 2; i++ {
		go func() {
			<-start
			_, err := e.svc.Prepare(ctx, e.userID, e.subjectID, []uuid.UUID{e.docID}, 10)
			errs <- err
		}()
	}
	close(start)

	accepted, refused := 0, 0
	for i := 0; i < 2; i++ {
		switch err := <-errs; {
		case err == nil:
			accepted++
		case errors.Is(err, domain.ErrPreparationRunning):
			refused++
		default:
			t.Fatalf("prepare: %v, want nil or ErrPreparationRunning", err)
		}
	}
	if accepted != 1 || refused != 1 {
		t.Errorf("%d accepted and %d refused, want exactly one of each", accepted, refused)
	}
	if n := e.count(t, `SELECT count(*) FROM quiz_preparations WHERE subject_id = $1`, e.subjectID); n != 1 {
		t.Errorf("preparations of the subject: %d, want 1", n)
	}
	if n := e.count(t, `SELECT count(*) FROM river_job WHERE kind = 'quiz.prepare'`); n != 1 {
		t.Errorf("jobs created: %d, want the one of the preparation that was accepted", n)
	}
}

func testPrepareForcedInterleaving(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()

	tx, err := e.pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	var locked uuid.UUID
	if err := tx.QueryRow(ctx, `SELECT id FROM subjects WHERE id = $1 FOR UPDATE`, e.subjectID).Scan(&locked); err != nil {
		t.Fatal(err)
	}

	done := make(chan error, 1)
	go func() {
		_, err := e.svc.Prepare(ctx, e.userID, e.subjectID, []uuid.UUID{e.docID}, 10)
		done <- err
	}()

	// It cannot have read the two tables yet: the row it needs is held here.
	select {
	case err := <-done:
		t.Fatalf("prepare answered %v without waiting for the subject's row", err)
	case <-time.After(300 * time.Millisecond):
	}

	// Under that same lock, the preparation this one will find is written.
	if _, err := tx.Exec(ctx, `INSERT INTO quiz_preparations (id, subject_id, status, requested_count)
		VALUES (gen_random_uuid(), $1, 'running', 20)`, e.subjectID); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}

	// Having waited, it reads what the other transaction wrote and refuses.
	if err := <-done; !errors.Is(err, domain.ErrPreparationRunning) {
		t.Fatalf("prepare after the other transaction committed: %v, want ErrPreparationRunning", err)
	}
	if n := e.count(t, `SELECT count(*) FROM quiz_preparations WHERE subject_id = $1`, e.subjectID); n != 1 {
		t.Errorf("preparations of the subject: %d, want exactly the one that was written", n)
	}
	if n := e.count(t, `SELECT count(*) FROM river_job WHERE kind = 'quiz.prepare'`); n != 0 {
		t.Errorf("jobs of the refused preparation: %d, want 0", n)
	}
}

// TestPrepareRacesADocumentDeletion is C24 of item 0021, which is door 2 of that item
// seen from this side: both transactions lock the subject's row before they read, so one
// of them finishes first and the other finds what it left. Whichever order the two take,
// the student gets an answer of the product's own - never the foreign-key violation that
// inserting a choice over a row being deleted would be.
func TestPrepareRacesADocumentDeletion(t *testing.T) {
	e := newEnv(t)
	documents := appdocument.New(e.uow, nil, nil)
	ctx := context.Background()

	start := make(chan struct{})
	prepared := make(chan error, 1)
	deleted := make(chan error, 1)
	go func() {
		<-start
		_, err := e.svc.Prepare(ctx, e.userID, e.subjectID, []uuid.UUID{e.docID}, 5)
		prepared <- err
	}()
	go func() {
		<-start
		deleted <- documents.Delete(ctx, e.userID, e.docID)
	}()
	close(start)

	if err := <-deleted; err != nil {
		t.Fatalf("delete: %v", err)
	}
	switch err := <-prepared; {
	case err == nil:
		// The preparation got there first. The deletion then took its only chosen PDF,
		// so it is the notice of a generation that cannot happen.
		if n := e.count(t, `SELECT count(*) FROM quiz_preparations
			WHERE subject_id = $1 AND status = 'failed'`, e.subjectID); n != 1 {
			t.Error("the preparation that won the race was not left failed by the deletion")
		}
		if n := e.count(t, `SELECT count(*) FROM quiz_preparation_documents`); n != 0 {
			t.Error("the deleted PDF is still among the chosen ones")
		}
	case errors.Is(err, domain.ErrDocumentNotUsable):
		// The deletion got there first, and the PDF is one that cannot be used - the
		// same answer as one that is processing, refused or of another subject.
		if n := e.count(t, `SELECT count(*) FROM quiz_preparations WHERE subject_id = $1`,
			e.subjectID); n != 0 {
			t.Error("a preparation was written over a PDF that was already gone")
		}
	default:
		t.Fatalf("prepare: %v, want nil or ErrDocumentNotUsable, never a constraint violation", err)
	}
	if n := e.count(t, `SELECT count(*) FROM documents WHERE id = $1`, e.docID); n != 0 {
		t.Error("the PDF survived its own deletion")
	}
}
