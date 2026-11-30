package quiz_test

import (
	"context"
	"errors"
	"testing"
	"time"
	"uuid"

	"github.com/MarcosVOS/ia-study/api/internal/app"
	domain "github.com/MarcosVOS/ia-study/api/internal/domain/quiz"
)

// Ending a session against a real PostgreSQL (ADR-0017). What the route asserts at the
// boundary is not repeated here; what is asserted here is what only this layer decides:
// the lock that serialises two ends, the refusals it answers without writing anything,
// and the questions that go back to being unseen because nothing holds them any more.

// unseen answers the ids of the questions of the env's PDF that no session in progress
// holds and nobody answered, which is what the next preparation may reuse.
func (e *env) unseen(t *testing.T) []uuid.UUID {
	t.Helper()
	var ids []uuid.UUID
	err := e.uow.Do(context.Background(), func(ctx context.Context, tx app.Tx) error {
		questions, err := tx.Quizzes().UnseenQuestions(ctx, []uuid.UUID{e.docID}, 100)
		if err != nil {
			return err
		}
		for _, q := range questions {
			ids = append(ids, q.ID)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return ids
}

func TestEndQuiz(t *testing.T) {
	ctx := context.Background()

	t.Run("refuses a session that is not in progress", func(t *testing.T) {
		e := newEnv(t)
		quizID, questions := e.session(t, 2)
		if _, err := e.svc.Answer(ctx, e.userID, questions[0], e.option(t, questions[0], "A")); err != nil {
			t.Fatal(err)
		}
		if err := e.svc.End(ctx, e.userID, quizID); err != nil {
			t.Fatalf("first end: %v", err)
		}

		if err := e.svc.End(ctx, e.userID, quizID); !errors.Is(err, domain.ErrQuizNotInProgress) {
			t.Fatalf("second end: %v, want ErrQuizNotInProgress", err)
		}
		// Refused means nothing else was taken: the answered question is still there.
		if n := e.count(t, `SELECT count(*) FROM quiz_questions WHERE quiz_id = $1`, quizID); n != 1 {
			t.Errorf("questions of the session: %d, want the answered one still there", n)
		}
	})

	t.Run("refuses a session of another student", func(t *testing.T) {
		e := newEnv(t)
		quizID, _ := e.session(t, 2)

		if err := e.svc.End(ctx, uuid.NewV7(), quizID); !errors.Is(err, domain.ErrQuizNotFound) {
			t.Fatalf("end: %v, want ErrQuizNotFound", err)
		}
		// RF-39: another student's session is not told apart from one that does not
		// exist, and nothing of it was touched.
		if n := e.count(t, `SELECT count(*) FROM quizzes WHERE id = $1 AND status = 'in_progress'`, quizID); n != 1 {
			t.Error("the session of the other student was changed")
		}
		if n := e.count(t, `SELECT count(*) FROM quiz_questions WHERE quiz_id = $1`, quizID); n != 2 {
			t.Errorf("questions of the session: %d, want both kept", n)
		}
	})

	t.Run("deletes a session nobody answered", func(t *testing.T) {
		e := newEnv(t)
		quizID, questions := e.session(t, 3)

		if err := e.svc.End(ctx, e.userID, quizID); err != nil {
			t.Fatal(err)
		}

		// RF-32: with no answer there is nothing to keep in the history, so the session
		// goes whole instead of being completed with nothing in it (door 2).
		if n := e.count(t, `SELECT count(*) FROM quizzes WHERE id = $1`, quizID); n != 0 {
			t.Error("the session nobody answered was kept, want it deleted")
		}
		if n := e.count(t, `SELECT count(*) FROM quiz_questions WHERE quiz_id = $1`, quizID); n != 0 {
			t.Error("the questions of the deleted session were kept")
		}
		// And all three questions are unseen again, not only the ones a completed
		// session would have given back.
		if ids := e.unseen(t); len(ids) != len(questions) {
			t.Errorf("unseen questions after ending: %d, want all %d", len(ids), len(questions))
		}
	})

	t.Run("unanswered questions become unseen again", func(t *testing.T) {
		e := newEnv(t)
		quizID, questions := e.session(t, 3)
		if _, err := e.svc.Answer(ctx, e.userID, questions[0], e.option(t, questions[0], "A")); err != nil {
			t.Fatal(err)
		}
		// While the session is in progress it holds all three, so none is unseen.
		if ids := e.unseen(t); len(ids) != 0 {
			t.Fatalf("unseen questions while the session runs: %d, want none", len(ids))
		}

		if err := e.svc.End(ctx, e.userID, quizID); err != nil {
			t.Fatal(err)
		}

		// RF-32: the two nobody answered are free again; the answered one is not,
		// because an answered question is never unseen.
		ids := e.unseen(t)
		if len(ids) != 2 {
			t.Fatalf("unseen questions after ending: %d, want the 2 with no answer", len(ids))
		}
		var answered uuid.UUID
		if err := e.pool.QueryRow(ctx,
			`SELECT question_id FROM quiz_questions WHERE id = $1`, questions[0]).Scan(&answered); err != nil {
			t.Fatal(err)
		}
		for _, id := range ids {
			if id == answered {
				t.Error("the answered question came back as unseen")
			}
		}
	})

	t.Run("locks the quiz before reading", func(t *testing.T) {
		e := newEnv(t)
		quizID, questions := e.session(t, 2)
		if _, err := e.svc.Answer(ctx, e.userID, questions[0], e.option(t, questions[0], "A")); err != nil {
			t.Fatal(err)
		}

		// Hold the session's row, then let the end run: it cannot read the status until
		// this transaction ends, and what it reads is what this wrote.
		tx, err := e.pool.Begin(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := tx.Exec(ctx, `SELECT 1 FROM quizzes WHERE id = $1 FOR UPDATE`, quizID); err != nil {
			t.Fatal(err)
		}
		done := make(chan error, 1)
		go func() { done <- e.svc.End(ctx, e.userID, quizID) }()

		// While the row is held, nothing has been taken out of the session.
		time.Sleep(300 * time.Millisecond)
		if n := e.count(t, `SELECT count(*) FROM quiz_questions WHERE quiz_id = $1`, quizID); n != 2 {
			t.Fatalf("questions of the session: %d while the row was held, want both still there", n)
		}
		if _, err := tx.Exec(ctx,
			`UPDATE quizzes SET status = 'completed', completed_at = now() WHERE id = $1`, quizID); err != nil {
			t.Fatal(err)
		}
		if err := tx.Commit(ctx); err != nil {
			t.Fatal(err)
		}

		// Released, the end reads the status this transaction left and refuses.
		if err := <-done; !errors.Is(err, domain.ErrQuizNotInProgress) {
			t.Fatalf("end: %v, want ErrQuizNotInProgress", err)
		}
		if n := e.count(t, `SELECT count(*) FROM quiz_questions WHERE quiz_id = $1`, quizID); n != 2 {
			t.Errorf("questions taken out of a session no longer in progress: %d left, want 2", n)
		}
	})
}

// TestEndQuizRaces is invariant 16 from this side: the lock decides, so two ends arriving
// together conclude the session once, whichever of them gets there first.
func TestEndQuizRaces(t *testing.T) {
	t.Run("same quiz twice", func(t *testing.T) {
		e := newEnv(t)
		ctx := context.Background()
		quizID, questions := e.session(t, 3)
		if _, err := e.svc.Answer(ctx, e.userID, questions[0], e.option(t, questions[0], "A")); err != nil {
			t.Fatal(err)
		}

		start := make(chan struct{})
		errs := make(chan error, 2)
		for i := 0; i < 2; i++ {
			go func() {
				<-start
				errs <- e.svc.End(ctx, e.userID, quizID)
			}()
		}
		close(start)

		accepted, refused := 0, 0
		for i := 0; i < 2; i++ {
			switch err := <-errs; {
			case err == nil:
				accepted++
			case errors.Is(err, domain.ErrQuizNotInProgress):
				refused++
			default:
				t.Fatalf("end: %v, want nil or ErrQuizNotInProgress", err)
			}
		}
		if accepted != 1 || refused != 1 {
			t.Errorf("%d accepted and %d refused, want exactly one of each", accepted, refused)
		}
		if n := e.count(t, `SELECT count(*) FROM quiz_questions WHERE quiz_id = $1`, quizID); n != 1 {
			t.Errorf("questions left in the session: %d, want the answered one (RF-32)", n)
		}
	})
}
