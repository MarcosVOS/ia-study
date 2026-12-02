package document_test

import (
	"context"
	"testing"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/MarcosVOS/ia-study/api/internal/adapters/out/postgres"
	"github.com/MarcosVOS/ia-study/api/internal/adapters/out/s3"
	appdocument "github.com/MarcosVOS/ia-study/api/internal/app/document"
	"github.com/MarcosVOS/ia-study/api/internal/testsupport"
)

// What apagar PDF does to the sessions and to the preparation that used it (US-12,
// item 0021), against a real PostgreSQL (ADR-0017). The route's answers are the http
// adapter's; these are the decisions behind them: which rows the cascade takes, what
// each session becomes, and the positions that are left.
//
// The sessions are written with SQL rather than through a preparation, because what is
// under test is the deletion and not how a session is born: SQL puts each starting
// position - answered, reported, untouched - in the test that needs it.

type sessionEnv struct {
	svc       *appdocument.Service
	pool      *pgxpool.Pool
	userID    uuid.UUID
	subjectID uuid.UUID
}

func newSessionEnv(t *testing.T) *sessionEnv {
	t.Helper()
	pool := testsupport.Postgres(t)
	cfg := testsupport.Storage(t)
	uow, err := postgres.NewUnitOfWork(pool, postgres.Constraints)
	if err != nil {
		t.Fatal(err)
	}
	e := &sessionEnv{
		svc:    appdocument.New(uow, s3.NewStore(s3.NewClient(cfg), cfg.Bucket), nil),
		pool:   pool,
		userID: uuid.NewV7(), subjectID: uuid.NewV7(),
	}
	e.exec(t, `INSERT INTO users (id, email, password_hash) VALUES ($1, 'ana@x.com', 'h')`, e.userID)
	e.exec(t, `INSERT INTO subjects (id, user_id, name) VALUES ($1, $2, 'Gestão e Qualidade de Software')`,
		e.subjectID, e.userID)
	return e
}

func (e *sessionEnv) exec(t *testing.T, sql string, args ...any) {
	t.Helper()
	if _, err := e.pool.Exec(t.Context(), sql, args...); err != nil {
		t.Fatalf("%s: %v", sql, err)
	}
}

func (e *sessionEnv) count(t *testing.T, sql string, args ...any) int {
	t.Helper()
	var n int
	if err := e.pool.QueryRow(t.Context(), sql, args...).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// document writes a ready PDF of the subject with one page, which is all a question
// needs to cite.
func (e *sessionEnv) document(t *testing.T, name string) uuid.UUID {
	t.Helper()
	id := uuid.NewV7()
	e.exec(t, `INSERT INTO documents (id, subject_id, name, status, page_count)
		VALUES ($1, $2, $3, 'ready', 1)`, id, e.subjectID, name)
	e.exec(t, `INSERT INTO pages (id, document_id, number, text)
		VALUES (gen_random_uuid(), $1, 1, 'texto')`, id)
	return id
}

// quiz writes a session of the subject in status, with no question yet.
func (e *sessionEnv) quiz(t *testing.T, status string) uuid.UUID {
	t.Helper()
	id := uuid.NewV7()
	completedAt := "NULL"
	if status == "completed" {
		completedAt = "now()"
	}
	e.exec(t, `INSERT INTO quizzes (id, subject_id, kind, status, requested_count, completed_at)
		VALUES ($1, $2, 'new', $3, 10, `+completedAt+`)`, id, e.subjectID, status)
	return id
}

// question writes one question of a PDF at a position of a session, and answers the id
// of the row of the session. state is what the student did with it: "answered",
// "reported" or "" for one still to answer.
func (e *sessionEnv) question(t *testing.T, docID, quizID uuid.UUID, position int, state string) uuid.UUID {
	t.Helper()
	questionID, quizQuestionID := uuid.NewV7(), uuid.NewV7()
	e.exec(t, `INSERT INTO questions (id, document_id, statement, explanation, cited_page_number)
		VALUES ($1, $2, 'Pergunta?', 'Porque sim.', 1)`, questionID, docID)
	for i, label := range []string{"A", "B", "C", "D"} {
		e.exec(t, `INSERT INTO options (id, question_id, label, text, is_answer_key)
			VALUES (gen_random_uuid(), $1, $2, 'alternativa', $3)`, questionID, label, i == 0)
	}
	e.exec(t, `INSERT INTO quiz_questions (id, quiz_id, question_id, position)
		VALUES ($1, $2, $3, $4)`, quizQuestionID, quizID, questionID, position)
	switch state {
	case "answered":
		e.exec(t, `INSERT INTO answers (id, quiz_question_id, question_id, option_id, is_correct, answered_at)
			SELECT gen_random_uuid(), $1, $2, o.id, o.is_answer_key, now()
			FROM options o WHERE o.question_id = $2 AND o.label = 'A'`, quizQuestionID, questionID)
	case "reported":
		e.exec(t, `INSERT INTO reports (id, question_id, reason)
			VALUES (gen_random_uuid(), $1, 'confusing')`, questionID)
	}
	return quizQuestionID
}

// status answers the status of a session, or "" when the row is gone.
func (e *sessionEnv) status(t *testing.T, quizID uuid.UUID) string {
	t.Helper()
	var status string
	err := e.pool.QueryRow(t.Context(),
		`SELECT status FROM quizzes WHERE id = $1`, quizID).Scan(&status)
	if err != nil {
		return ""
	}
	return status
}

// positions answers the positions of a session, in order.
func (e *sessionEnv) positions(t *testing.T, quizID uuid.UUID) []int {
	t.Helper()
	rows, err := e.pool.Query(t.Context(),
		`SELECT position FROM quiz_questions WHERE quiz_id = $1 ORDER BY position`, quizID)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var out []int
	for rows.Next() {
		var p int
		if err := rows.Scan(&p); err != nil {
			t.Fatal(err)
		}
		out = append(out, p)
	}
	return out
}

func samePositions(got []int, want ...int) bool {
	if len(got) != len(want) {
		return false
	}
	for i, p := range got {
		if p != want[i] {
			return false
		}
	}
	return true
}

func TestDeleteDocumentWithSession(t *testing.T) {
	// C2: the cascade takes the five tables of US-12's first criterion, and the
	// questions of the PDF stop being anywhere.
	t.Run("takes_the_questions_the_answers_and_the_reports", func(t *testing.T) {
		e := newSessionEnv(t)
		docID := e.document(t, "aula-01.pdf")
		quizID := e.quiz(t, "in_progress")
		e.question(t, docID, quizID, 1, "answered")
		e.question(t, docID, quizID, 2, "reported")
		e.question(t, docID, quizID, 3, "")

		if err := e.svc.Delete(t.Context(), e.userID, docID); err != nil {
			t.Fatalf("delete: %v", err)
		}
		for _, c := range []struct{ table, sql string }{
			{"questions", `SELECT count(*) FROM questions WHERE document_id = $1`},
			{"options", `SELECT count(*) FROM options o
				WHERE NOT EXISTS (SELECT 1 FROM questions q WHERE q.id = o.question_id)`},
			{"reports", `SELECT count(*) FROM reports r
				WHERE NOT EXISTS (SELECT 1 FROM questions q WHERE q.id = r.question_id)`},
			{"quiz_questions", `SELECT count(*) FROM quiz_questions`},
			{"answers", `SELECT count(*) FROM answers`},
			{"pages", `SELECT count(*) FROM pages WHERE document_id = $1`},
		} {
			args := []any{docID}
			if c.table != "questions" && c.table != "pages" {
				args = nil
			}
			if n := e.count(t, c.sql, args...); n != 0 {
				t.Errorf("%s left behind: %d, want none", c.table, n)
			}
		}
	})

	// C5: a PDF with no question - processing or refused - adjusts nothing.
	t.Run("no_question_adjusts_no_session", func(t *testing.T) {
		e := newSessionEnv(t)
		kept := e.document(t, "aula-01.pdf")
		quizID := e.quiz(t, "in_progress")
		e.question(t, kept, quizID, 1, "answered")
		e.question(t, kept, quizID, 2, "")
		refused := uuid.NewV7()
		e.exec(t, `INSERT INTO documents (id, subject_id, name, status, rejection_reason)
			VALUES ($1, $2, 'escaneado.pdf', 'rejected', 'scanned')`, refused, e.subjectID)

		if err := e.svc.Delete(t.Context(), e.userID, refused); err != nil {
			t.Fatalf("delete: %v", err)
		}
		if got := e.status(t, quizID); got != "in_progress" {
			t.Errorf("session status %q, want in_progress", got)
		}
		if got := e.positions(t, quizID); !samePositions(got, 1, 2) {
			t.Errorf("positions %v, want [1 2]", got)
		}
	})

	// C8, C9: something is still to answer, so the session carries on - renumbered,
	// because the question that left was in the middle of it (invariant 11).
	t.Run("session_carries_on_and_renumbers", func(t *testing.T) {
		e := newSessionEnv(t)
		kept, gone := e.document(t, "aula-01.pdf"), e.document(t, "aula-02.pdf")
		quizID := e.quiz(t, "in_progress")
		e.question(t, kept, quizID, 1, "answered")
		e.question(t, gone, quizID, 2, "")
		e.question(t, kept, quizID, 3, "")
		e.question(t, gone, quizID, 4, "")
		e.question(t, kept, quizID, 5, "")

		if err := e.svc.Delete(t.Context(), e.userID, gone); err != nil {
			t.Fatalf("delete: %v", err)
		}
		if got := e.status(t, quizID); got != "in_progress" {
			t.Errorf("session status %q, want in_progress", got)
		}
		if n := e.count(t, `SELECT count(*) FROM quizzes WHERE id = $1 AND completed_at IS NULL`, quizID); n != 1 {
			t.Error("the session that carries on has a completed_at, want none")
		}
		if got := e.positions(t, quizID); !samePositions(got, 1, 2, 3) {
			t.Errorf("positions %v, want [1 2 3] with no gap (invariant 11)", got)
		}
	})

	// C9: the renumbering keeps the order the positions had, which is the order the
	// student answers in (RF-26).
	t.Run("renumbers_in_the_order_the_positions_had", func(t *testing.T) {
		e := newSessionEnv(t)
		kept, gone := e.document(t, "aula-01.pdf"), e.document(t, "aula-02.pdf")
		quizID := e.quiz(t, "in_progress")
		first := e.question(t, kept, quizID, 1, "answered")
		e.question(t, gone, quizID, 2, "")
		third := e.question(t, kept, quizID, 3, "")

		if err := e.svc.Delete(t.Context(), e.userID, gone); err != nil {
			t.Fatalf("delete: %v", err)
		}
		for _, c := range []struct {
			id   uuid.UUID
			want int
		}{{first, 1}, {third, 2}} {
			if n := e.count(t, `SELECT position FROM quiz_questions WHERE id = $1`, c.id); n != c.want {
				t.Errorf("position %d, want %d: the order the positions had is not kept", n, c.want)
			}
		}
	})

	// C11: nothing left to answer and something answered - the session concludes.
	t.Run("completes_when_nothing_is_left_to_answer", func(t *testing.T) {
		e := newSessionEnv(t)
		kept, gone := e.document(t, "aula-01.pdf"), e.document(t, "aula-02.pdf")
		quizID := e.quiz(t, "in_progress")
		e.question(t, kept, quizID, 1, "answered")
		e.question(t, gone, quizID, 2, "")

		if err := e.svc.Delete(t.Context(), e.userID, gone); err != nil {
			t.Fatalf("delete: %v", err)
		}
		if got := e.status(t, quizID); got != "completed" {
			t.Errorf("session status %q, want completed", got)
		}
		if n := e.count(t, `SELECT count(*) FROM quizzes WHERE id = $1 AND completed_at IS NOT NULL`, quizID); n != 1 {
			t.Error("the concluded session has no completed_at")
		}
		if got := e.positions(t, quizID); !samePositions(got, 1) {
			t.Errorf("positions %v, want [1]", got)
		}
	})

	// C12: no question left at all - the session is deleted.
	t.Run("deletes_the_empty_session", func(t *testing.T) {
		e := newSessionEnv(t)
		docID := e.document(t, "aula-01.pdf")
		quizID := e.quiz(t, "in_progress")
		e.question(t, docID, quizID, 1, "answered")
		e.question(t, docID, quizID, 2, "")

		if err := e.svc.Delete(t.Context(), e.userID, docID); err != nil {
			t.Fatalf("delete: %v", err)
		}
		if got := e.status(t, quizID); got != "" {
			t.Errorf("the session is still there as %q, want it deleted", got)
		}
	})

	// C13, door 1: nothing answered left and nothing left to answer - the session is
	// deleted, from either side.
	t.Run("deletes_the_session_with_nothing_answered", func(t *testing.T) {
		e := newSessionEnv(t)
		kept, gone := e.document(t, "aula-01.pdf"), e.document(t, "aula-02.pdf")
		quizID := e.quiz(t, "in_progress")
		e.question(t, gone, quizID, 1, "answered")
		e.question(t, kept, quizID, 2, "reported")

		if err := e.svc.Delete(t.Context(), e.userID, gone); err != nil {
			t.Fatalf("delete: %v", err)
		}
		if got := e.status(t, quizID); got != "" {
			t.Errorf("the session is still there as %q, want it deleted: nothing answered is left", got)
		}
	})

	t.Run("deletes_the_completed_session_that_leaves_the_history", func(t *testing.T) {
		e := newSessionEnv(t)
		kept, gone := e.document(t, "aula-01.pdf"), e.document(t, "aula-02.pdf")
		quizID := e.quiz(t, "completed")
		e.question(t, gone, quizID, 1, "answered")
		e.question(t, kept, quizID, 2, "reported")

		if err := e.svc.Delete(t.Context(), e.userID, gone); err != nil {
			t.Fatalf("delete: %v", err)
		}
		if got := e.status(t, quizID); got != "" {
			t.Errorf("the completed session is still there as %q, want it out of the history", got)
		}
	})

	// C14: a session that was already completed and survives keeps the instant it ended.
	t.Run("keeps_completed_at", func(t *testing.T) {
		e := newSessionEnv(t)
		kept, gone := e.document(t, "aula-01.pdf"), e.document(t, "aula-02.pdf")
		quizID := e.quiz(t, "completed")
		e.question(t, kept, quizID, 1, "answered")
		e.question(t, gone, quizID, 2, "answered")
		var before string
		if err := e.pool.QueryRow(t.Context(),
			`SELECT completed_at::text FROM quizzes WHERE id = $1`, quizID).Scan(&before); err != nil {
			t.Fatal(err)
		}

		if err := e.svc.Delete(t.Context(), e.userID, gone); err != nil {
			t.Fatalf("delete: %v", err)
		}
		var after string
		if err := e.pool.QueryRow(t.Context(),
			`SELECT completed_at::text FROM quizzes WHERE id = $1`, quizID).Scan(&after); err != nil {
			t.Fatal(err)
		}
		if after != before {
			t.Errorf("completed_at moved from %s to %s, want the instant the session ended", before, after)
		}
		if got := e.status(t, quizID); got != "completed" {
			t.Errorf("session status %q, want completed", got)
		}
	})

	// C15, invariant 8: the subject is free again, which is what the partial unique
	// index on quizzes decides.
	t.Run("frees_the_subject_for_another_session", func(t *testing.T) {
		e := newSessionEnv(t)
		kept, gone := e.document(t, "aula-01.pdf"), e.document(t, "aula-02.pdf")
		quizID := e.quiz(t, "in_progress")
		e.question(t, kept, quizID, 1, "answered")
		e.question(t, gone, quizID, 2, "")

		if err := e.svc.Delete(t.Context(), e.userID, gone); err != nil {
			t.Fatalf("delete: %v", err)
		}
		if n := e.count(t,
			`SELECT count(*) FROM quizzes WHERE subject_id = $1 AND status = 'in_progress'`,
			e.subjectID); n != 0 {
			t.Errorf("sessions in progress: %d, want none holding the subject (invariant 8)", n)
		}
		// The index accepts a new one, which is what the student can now start.
		e.exec(t, `INSERT INTO quizzes (id, subject_id, kind, status, requested_count)
			VALUES (gen_random_uuid(), $1, 'new', 'in_progress', 5)`, e.subjectID)
	})

	// C18: only the deleted PDF's questions leave.
	t.Run("keeps_the_other_pdf_in_the_session", func(t *testing.T) {
		e := newSessionEnv(t)
		kept, gone := e.document(t, "aula-01.pdf"), e.document(t, "aula-02.pdf")
		quizID := e.quiz(t, "in_progress")
		e.question(t, kept, quizID, 1, "answered")
		e.question(t, kept, quizID, 2, "reported")
		e.question(t, gone, quizID, 3, "answered")
		e.question(t, kept, quizID, 4, "")

		if err := e.svc.Delete(t.Context(), e.userID, gone); err != nil {
			t.Fatalf("delete: %v", err)
		}
		if n := e.count(t, `SELECT count(*) FROM questions WHERE document_id = $1`, kept); n != 3 {
			t.Errorf("questions of the PDF that stays: %d, want 3", n)
		}
		if n := e.count(t, `SELECT count(*) FROM answers`); n != 1 {
			t.Errorf("answers left: %d, want the one of the PDF that stays", n)
		}
		if n := e.count(t, `SELECT count(*) FROM reports`); n != 1 {
			t.Errorf("reports left: %d, want the one of the PDF that stays", n)
		}
		if got := e.positions(t, quizID); !samePositions(got, 1, 2, 3) {
			t.Errorf("positions %v, want [1 2 3]", got)
		}
	})
}

// preparation writes a preparation of the subject in status, over the PDFs given.
func (e *sessionEnv) preparation(t *testing.T, status string, docIDs ...uuid.UUID) uuid.UUID {
	t.Helper()
	id := uuid.NewV7()
	e.exec(t, `INSERT INTO quiz_preparations (id, subject_id, status, requested_count)
		VALUES ($1, $2, $3, 5)`, id, e.subjectID, status)
	for _, docID := range docIDs {
		e.exec(t, `INSERT INTO quiz_preparation_documents (quiz_preparation_id, document_id)
			VALUES ($1, $2)`, id, docID)
	}
	return id
}

// preparationStatus answers the status of a preparation, or "" when the row is gone.
func (e *sessionEnv) preparationStatus(t *testing.T, id uuid.UUID) string {
	t.Helper()
	var status string
	if err := e.pool.QueryRow(t.Context(),
		`SELECT status FROM quiz_preparations WHERE id = $1`, id).Scan(&status); err != nil {
		return ""
	}
	return status
}

func TestDeleteDocumentWithPreparation(t *testing.T) {
	// C19: the PDF leaves the choice, whatever state the preparation is in. The cascade
	// of quiz_preparation_documents is what does it (migration 00007).
	t.Run("leaves_the_choice", func(t *testing.T) {
		for _, status := range []string{"running", "failed", "exhausted"} {
			t.Run(status, func(t *testing.T) {
				e := newSessionEnv(t)
				kept, gone := e.document(t, "aula-01.pdf"), e.document(t, "aula-02.pdf")
				prepID := e.preparation(t, status, kept, gone)

				if err := e.svc.Delete(t.Context(), e.userID, gone); err != nil {
					t.Fatalf("delete: %v", err)
				}
				if n := e.count(t, `SELECT count(*) FROM quiz_preparation_documents
					WHERE quiz_preparation_id = $1 AND document_id = $2`, prepID, gone); n != 0 {
					t.Error("the deleted PDF is still among the chosen ones")
				}
				if n := e.count(t, `SELECT count(*) FROM quiz_preparation_documents
					WHERE quiz_preparation_id = $1`, prepID); n != 1 {
					t.Error("the PDF that stays left the choice too")
				}
			})
		}
	})

	// C20: a running preparation with nothing left to generate from fails, so the
	// student is told instead of waiting (RF-22, RF-24).
	t.Run("fails_the_preparation_left_without_a_pdf", func(t *testing.T) {
		e := newSessionEnv(t)
		docID := e.document(t, "aula-01.pdf")
		prepID := e.preparation(t, "running", docID)

		if err := e.svc.Delete(t.Context(), e.userID, docID); err != nil {
			t.Fatalf("delete: %v", err)
		}
		if got := e.preparationStatus(t, prepID); got != "failed" {
			t.Errorf("preparation status %q, want failed", got)
		}
	})

	// C20: and the open tabs hear it, in the transaction that wrote it (ADR-0018).
	t.Run("notifies_the_open_tabs", func(t *testing.T) {
		e := newSessionEnv(t)
		docID := e.document(t, "aula-01.pdf")
		e.preparation(t, "running", docID)
		next := listen(t, e.pool)

		if err := e.svc.Delete(t.Context(), e.userID, docID); err != nil {
			t.Fatalf("delete: %v", err)
		}
		payload, ok := next(t, 2*time.Second)
		if !ok {
			t.Fatal("no notification on the events channel, want quiz_preparation.updated")
		}
		if payload.Event != "quiz_preparation.updated" {
			t.Errorf("event %q, want quiz_preparation.updated", payload.Event)
		}
		if payload.UserID != e.userID {
			t.Errorf("user_id %v, want the owner %v", payload.UserID, e.userID)
		}
		if payload.Data.SubjectID != e.subjectID {
			t.Errorf("subject_id %v, want %v", payload.Data.SubjectID, e.subjectID)
		}
	})

	// C21: with a PDF still chosen the generation goes on, and nothing is published.
	t.Run("keeps_the_preparation_running", func(t *testing.T) {
		e := newSessionEnv(t)
		kept, gone := e.document(t, "aula-01.pdf"), e.document(t, "aula-02.pdf")
		prepID := e.preparation(t, "running", kept, gone)
		next := listen(t, e.pool)

		if err := e.svc.Delete(t.Context(), e.userID, gone); err != nil {
			t.Fatalf("delete: %v", err)
		}
		if got := e.preparationStatus(t, prepID); got != "running" {
			t.Errorf("preparation status %q, want running", got)
		}
		if _, ok := next(t, 500*time.Millisecond); ok {
			t.Error("the channel carried an event for a preparation that did not change")
		}
	})
}

// TestDeleteDocumentLocksTheSession is C17: the session's row is held before the counts
// the outcome is decided on are read, which is invariant 16 seen from apagar PDF. An
// answer landing at the same time is either inside the decision or refused after it,
// never half way through it.
func TestDeleteDocumentLocksTheSession(t *testing.T) {
	e := newSessionEnv(t)
	kept, gone := e.document(t, "aula-01.pdf"), e.document(t, "aula-02.pdf")
	quizID := e.quiz(t, "in_progress")
	first := e.question(t, kept, quizID, 1, "")
	leaving := e.question(t, gone, quizID, 2, "")
	// A preparation over the PDF that stays, so the sixth pair of the lock order has
	// something to probe. It keeps a chosen PDF, so this deletion leaves it running.
	prepID := e.preparation(t, "running", kept)

	tx, err := e.pool.Begin(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	// Rolled back whatever happens: an assertion below that fails leaves this
	// transaction holding a connection, and the pool's own cleanup then waits for it
	// until the package times out, where the message that failed is lost.
	defer func() { _ = tx.Rollback(context.Background()) }()
	if _, err := tx.Exec(t.Context(), `SELECT 1 FROM quizzes WHERE id = $1 FOR UPDATE`, quizID); err != nil {
		t.Fatal(err)
	}
	// A deadline so a deletion that does not wait for the row - which is the mutation
	// this proof exists to kill - fails with the assertion below instead of hanging
	// until the package's own timeout, where the message is lost.
	waiting, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()
	done := make(chan error, 1)
	go func() {
		done <- e.svc.Delete(waiting, e.userID, gone)
	}()

	// While the row is held the deletion has not landed: the PDF is still there.
	time.Sleep(300 * time.Millisecond)
	if n := e.count(t, `SELECT count(*) FROM documents WHERE id = $1`, gone); n != 1 {
		t.Fatal("the PDF was deleted while the session's row was held by another transaction")
	}
	// And it is waiting on the session's row *before* it touches the PDF, which is the
	// order door 2 writes: the sessions, then the delete. NOWAIT answers on a row the
	// deletion has not reached and fails with 55P03 on one it already took, so a
	// deletion that deleted first and locked after is caught here. Without this the
	// proof passes with those two steps swapped.
	if _, err := tx.Exec(t.Context(),
		`SELECT 1 FROM documents WHERE id = $1 FOR UPDATE NOWAIT`, gone); err != nil {
		t.Fatalf("the PDF's row is already locked while the deletion waits for the session, so it deleted before locking: %v", err)
	}
	// And before the preparation's row, which is the one pair of the six that nothing
	// else reaches: the deletion takes the sessions and only then the preparation.
	if _, err := tx.Exec(t.Context(),
		`SELECT 1 FROM quiz_preparations WHERE id = $1 FOR UPDATE NOWAIT`, prepID); err != nil {
		t.Fatalf("the preparation's row is already locked while the deletion waits for the session, so it took that lock first: %v", err)
	}
	// Two answers, and the second is the one the race of AC 13 is about: a question of
	// the PDF being deleted, answered under this lock. Swapping the two steps above
	// makes this insert and the deletion wait on each other, which PostgreSQL ends as
	// `deadlock detected` - a 500 for a student who did nothing wrong.
	for _, quizQuestionID := range []uuid.UUID{first, leaving} {
		if _, err := tx.Exec(t.Context(),
			`INSERT INTO answers (id, quiz_question_id, question_id, option_id, is_correct, answered_at)
			SELECT gen_random_uuid(), qq.id, qq.question_id, o.id, o.is_answer_key, now()
			FROM quiz_questions qq JOIN options o ON o.question_id = qq.question_id
			WHERE qq.id = $1 AND o.label = 'A'`, quizQuestionID); err != nil {
			t.Fatal(err)
		}
	}
	if err := tx.Commit(t.Context()); err != nil {
		t.Fatal(err)
	}

	if err := <-done; err != nil {
		t.Fatalf("delete: %v", err)
	}
	// Released, the deletion counts that answer: nothing is left to answer, so the
	// session concludes instead of carrying on with a question nobody can reach.
	if got := e.status(t, quizID); got != "completed" {
		t.Errorf("session status %q, want completed: the counts were read before the answer landed", got)
	}
}

// TestDeleteDocumentLocksTheSubject is door 2, pinned by holding the lock rather than by
// racing two goroutines: the window the lock closes is microseconds wide, so a race can
// pass with no lock at all. The deletion takes the subject's row before it reads
// anything, which is the row quiz.Service.Prepare holds while it inserts its chosen
// PDFs - without it that insert would point at a row being deleted and fail on the
// foreign key, answering 500 to a student who did nothing wrong.
func TestDeleteDocumentLocksTheSubject(t *testing.T) {
	e := newSessionEnv(t)
	docID := e.document(t, "aula-01.pdf")
	quizID := e.quiz(t, "in_progress")
	e.question(t, docID, quizID, 1, "")

	tx, err := e.pool.Begin(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	// Rolled back whatever happens, for the reason the session's proof gives above.
	defer func() { _ = tx.Rollback(context.Background()) }()
	if _, err := tx.Exec(t.Context(),
		`SELECT 1 FROM subjects WHERE id = $1 FOR UPDATE`, e.subjectID); err != nil {
		t.Fatal(err)
	}
	waiting, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()
	done := make(chan error, 1)
	go func() {
		done <- e.svc.Delete(waiting, e.userID, docID)
	}()

	// While the subject's row is held nothing of the deletion has landed.
	time.Sleep(300 * time.Millisecond)
	if n := e.count(t, `SELECT count(*) FROM documents WHERE id = $1`, docID); n != 1 {
		t.Fatal("the PDF was deleted while the subject's row was held by another transaction")
	}

	// And it is waiting on the subject's row *before* any other lock, which is the order
	// door 2 is about and not merely that a lock exists somewhere. Probed from the
	// transaction that holds the subject: NOWAIT fails with 55P03 on a row the deletion
	// has already taken, so each of these succeeding says the deletion has not reached
	// that row yet. Without them the proof passes with the lock moved anywhere later,
	// and two of those orders reintroduce the deadlock with Prepare that door 2 exists
	// to prevent.
	for _, probe := range []struct {
		what, sql string
		arg       uuid.UUID
	}{
		{"the PDF's own row", `SELECT 1 FROM documents WHERE id = $1 FOR UPDATE NOWAIT`, docID},
		{"the session it holds", `SELECT 1 FROM quizzes WHERE id = $1 FOR UPDATE NOWAIT`, quizID},
	} {
		if _, err := tx.Exec(t.Context(), probe.sql, probe.arg); err != nil {
			t.Fatalf("%s is already locked while the deletion waits for the subject, so it took that lock first: %v",
				probe.what, err)
		}
	}

	if err := tx.Commit(t.Context()); err != nil {
		t.Fatal(err)
	}

	// Released, the deletion goes through.
	if err := <-done; err != nil {
		t.Fatalf("delete: %v", err)
	}
	if n := e.count(t, `SELECT count(*) FROM documents WHERE id = $1`, docID); n != 0 {
		t.Error("the PDF survived a deletion that answered no error")
	}
}

// TestDeleteDocumentDoesNotDeadlockWithTheWorker is the race of AC 18 and AC 19 with the
// two transactions overlapping instead of following one another, which C22 and C23 only
// exercise in sequence.
//
// The worker of questions locks the preparation's row and then writes the session, whose
// quiz_questions point at questions of the chosen PDFs - and that insert takes a key
// share of each of those question rows. This deletion walks the two in the opposite
// order: it deletes the PDF first, which takes those same question rows down the cascade,
// and only then reaches the preparation. Overlapped, each holds what the other is waiting
// for, and PostgreSQL ends it as `deadlock detected`, which is a 500 for a student who
// did nothing wrong.
func TestDeleteDocumentDoesNotDeadlockWithTheWorker(t *testing.T) {
	e := newSessionEnv(t)
	docID := e.document(t, "aula-01.pdf")
	quizID := e.quiz(t, "in_progress")
	questionRow := e.question(t, docID, quizID, 1, "")
	prepID := e.preparation(t, "running", docID)
	var questionID uuid.UUID
	if err := e.pool.QueryRow(t.Context(),
		`SELECT question_id FROM quiz_questions WHERE id = $1`, questionRow).Scan(&questionID); err != nil {
		t.Fatal(err)
	}

	// The worker's transaction, as generation.go writes it: the preparation's row first.
	worker, err := e.pool.Begin(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = worker.Rollback(context.Background()) }()
	if _, err := worker.Exec(t.Context(),
		`SELECT 1 FROM quiz_preparations WHERE id = $1 FOR UPDATE`, prepID); err != nil {
		t.Fatal(err)
	}

	waiting, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()
	done := make(chan error, 1)
	go func() {
		done <- e.svc.Delete(waiting, e.userID, docID)
	}()

	// Then it writes the session. The key share this takes is what inserting a
	// quiz_questions row pointing at that question takes, which is the step of
	// CreateQuiz that meets the deletion.
	time.Sleep(300 * time.Millisecond)
	if _, err := worker.Exec(t.Context(),
		`SELECT 1 FROM questions WHERE id = $1 FOR KEY SHARE`, questionID); err != nil {
		t.Fatalf("the worker's write of the session failed against the deletion: %v", err)
	}
	if err := worker.Rollback(t.Context()); err != nil {
		t.Fatal(err)
	}

	if err := <-done; err != nil {
		t.Fatalf("delete: %v, want no error: the two transactions have to serialise, not deadlock", err)
	}
	if n := e.count(t, `SELECT count(*) FROM documents WHERE id = $1`, docID); n != 0 {
		t.Error("the PDF survived a deletion that answered no error")
	}
}

// TestDeleteDocumentReadsTheSessionsUnderTheSubjectLock is the other half of why the
// subject's row is taken first: not only before the other locks, but before the read
// that decides which sessions get adjusted.
//
// A session is born under that same lock - the worker of questions writes it in the
// transaction that holds the subject through quiz.Service.Prepare's invariant - so a
// deletion that read the sessions before taking the lock would never see it, and would
// leave it behind with every question gone: a session `in_progress` holding the subject
// with nothing in it, which is invariant 8 broken and the disciplina blocked for good.
func TestDeleteDocumentReadsTheSessionsUnderTheSubjectLock(t *testing.T) {
	e := newSessionEnv(t)
	docID := e.document(t, "aula-01.pdf")

	tx, err := e.pool.Begin(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(context.Background()) }()
	if _, err := tx.Exec(t.Context(),
		`SELECT 1 FROM subjects WHERE id = $1 FOR UPDATE`, e.subjectID); err != nil {
		t.Fatal(err)
	}

	waiting, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()
	done := make(chan error, 1)
	go func() {
		done <- e.svc.Delete(waiting, e.userID, docID)
	}()

	// Under the lock the deletion is waiting for, a session of this PDF is written whole,
	// the way the worker of questions writes one (invariant 9).
	time.Sleep(300 * time.Millisecond)
	quizID := uuid.NewV7()
	if _, err := tx.Exec(t.Context(), `INSERT INTO quizzes (id, subject_id, kind, status, requested_count)
		VALUES ($1, $2, 'new', 'in_progress', 5)`, quizID, e.subjectID); err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec(t.Context(), `WITH q AS (
		INSERT INTO questions (id, document_id, statement, explanation, cited_page_number)
		VALUES (gen_random_uuid(), $1, 'Pergunta?', 'Porque sim.', 1) RETURNING id)
		INSERT INTO quiz_questions (id, quiz_id, question_id, position)
		SELECT gen_random_uuid(), $2, q.id, 1 FROM q`, docID, quizID); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(t.Context()); err != nil {
		t.Fatal(err)
	}

	if err := <-done; err != nil {
		t.Fatalf("delete: %v", err)
	}
	// The deletion read the sessions after it had the lock, so this one was adjusted:
	// nothing of it is left, and the subject is free for the next one.
	if n := e.count(t, `SELECT count(*) FROM quizzes WHERE id = $1`, quizID); n != 0 {
		t.Errorf("the session born under the lock was left behind with %d question(s): the sessions were read before the lock",
			e.count(t, `SELECT count(*) FROM quiz_questions WHERE quiz_id = $1`, quizID))
	}
	if n := e.count(t,
		`SELECT count(*) FROM quizzes WHERE subject_id = $1 AND status = 'in_progress'`,
		e.subjectID); n != 0 {
		t.Errorf("%d session(s) in progress still hold the subject (invariant 8)", n)
	}
}
