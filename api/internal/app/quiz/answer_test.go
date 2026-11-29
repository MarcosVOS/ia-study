package quiz_test

import (
	"context"
	"errors"
	"testing"
	"time"
	"uuid"

	domain "github.com/MarcosVOS/ia-study/api/internal/domain/quiz"
)

// Answering against a real PostgreSQL (ADR-0017). What the route already asserts at the
// boundary is not repeated here; what is asserted here is what only this layer decides:
// the lock that serialises two confirmations of the same question, and the conclusion
// written in the transaction that wrote the last answer.

// session leaves a session in progress of the env's subject with n questions of its PDF,
// the key of each being its option A, and answers the session's id and its questions in
// position order.
func (e *env) session(t *testing.T, n int) (quizID uuid.UUID, questions []uuid.UUID) {
	t.Helper()
	quizID = uuid.NewV7()
	e.exec(t, `INSERT INTO quizzes (id, subject_id, kind, status, requested_count)
		VALUES ($1, $2, 'new', 'in_progress', 10)`, quizID, e.subjectID)
	for i := 1; i <= n; i++ {
		questionID := uuid.NewV7()
		e.exec(t, `INSERT INTO questions (id, document_id, statement, explanation, cited_page_number)
			VALUES ($1, $2, 'Pergunta?', 'Porque sim.', 1)`, questionID, e.docID)
		for j, label := range []string{"A", "B", "C", "D"} {
			e.exec(t, `INSERT INTO options (id, question_id, label, text, is_answer_key)
				VALUES ($1, $2, $3, 'alternativa', $4)`, uuid.NewV7(), questionID, label, j == 0)
		}
		quizQuestionID := uuid.NewV7()
		e.exec(t, `INSERT INTO quiz_questions (id, quiz_id, question_id, position)
			VALUES ($1, $2, $3, $4)`, quizQuestionID, quizID, questionID, i)
		questions = append(questions, quizQuestionID)
	}
	return quizID, questions
}

// option answers one option of the question that quiz_question presents.
func (e *env) option(t *testing.T, quizQuestionID uuid.UUID, label string) uuid.UUID {
	t.Helper()
	var id uuid.UUID
	err := e.pool.QueryRow(context.Background(), `SELECT o.id FROM options o
		JOIN quiz_questions qq ON qq.question_id = o.question_id
		WHERE qq.id = $1 AND o.label = $2`, quizQuestionID, label).Scan(&id)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func TestAnswer(t *testing.T) {
	// RF-30: the answer that leaves no question of the session without one concludes it,
	// and the one before it leaves the session as it was. Both are decided here, in the
	// transaction that wrote the answer.
	t.Run("completes the quiz", func(t *testing.T) {
		e := newEnv(t)
		quizID, questions := e.session(t, 2)
		ctx := context.Background()

		if _, err := e.svc.Answer(ctx, e.userID, questions[0], e.option(t, questions[0], "A")); err != nil {
			t.Fatalf("the first answer: %v", err)
		}
		out, err := e.svc.Answer(ctx, e.userID, questions[1], e.option(t, questions[1], "C"))
		if err != nil {
			t.Fatalf("the last answer: %v", err)
		}
		if out.QuizStatus != domain.Completed {
			t.Errorf("quiz_status %q after the last answer, want %q", out.QuizStatus, domain.Completed)
		}
		if n := e.count(t, `SELECT count(*) FROM quizzes WHERE id = $1 AND status = 'completed'
			AND completed_at IS NOT NULL`, quizID); n != 1 {
			t.Error("the session was not left completed with the moment it ended")
		}
	})

	t.Run("keeps the quiz in progress", func(t *testing.T) {
		e := newEnv(t)
		quizID, questions := e.session(t, 3)

		out, err := e.svc.Answer(context.Background(), e.userID, questions[0], e.option(t, questions[0], "A"))
		if err != nil {
			t.Fatalf("answer: %v", err)
		}
		if out.QuizStatus != domain.InProgress {
			t.Errorf("quiz_status %q with two questions still open, want %q", out.QuizStatus, domain.InProgress)
		}
		if n := e.count(t, `SELECT count(*) FROM quizzes WHERE id = $1 AND status = 'in_progress'
			AND completed_at IS NULL`, quizID); n != 1 {
			t.Error("the session was concluded with questions still open")
		}
	})

	// RF-26 at its own layer: of the questions with no answer, only the first may be
	// answered, and the refusal is told apart from the one for a question that has one.
	t.Run("refuses a question out of order", func(t *testing.T) {
		e := newEnv(t)
		_, questions := e.session(t, 3)
		ctx := context.Background()

		_, err := e.svc.Answer(ctx, e.userID, questions[2], e.option(t, questions[2], "A"))
		if !errors.Is(err, domain.ErrQuestionOutOfOrder) {
			t.Fatalf("answering the third of three: %v, want ErrQuestionOutOfOrder", err)
		}
		if n := e.count(t, `SELECT count(*) FROM answers`); n != 0 {
			t.Errorf("%d answer(s) written out of order, want none", n)
		}

		// E a primeira é aceita, o que prova que a recusa é da ordem e não da questão.
		if _, err := e.svc.Answer(ctx, e.userID, questions[0], e.option(t, questions[0], "A")); err != nil {
			t.Fatalf("answering the first of three: %v", err)
		}
	})

	// Invariant 15 at its own layer: an option of another question is refused before
	// anything is written, which is the 422 the student reads.
	t.Run("refuses an option of another question", func(t *testing.T) {
		e := newEnv(t)
		_, questions := e.session(t, 2)

		other := e.option(t, questions[1], "A")
		_, err := e.svc.Answer(context.Background(), e.userID, questions[0], other)
		if !errors.Is(err, domain.ErrInvalidOption) {
			t.Fatalf("answering with an option of another question: %v, want ErrInvalidOption", err)
		}
		if n := e.count(t, `SELECT count(*) FROM answers`); n != 0 {
			t.Errorf("%d answer(s) written with an option of another question, want none", n)
		}
	})

	// Invariant 16: the status the write is refused against is the one the lock holds.
	// A session completed by somebody else between the read and the write would
	// otherwise take an answer.
	t.Run("locks the quiz before checking", func(t *testing.T) {
		e := newEnv(t)
		quizID, questions := e.session(t, 2)
		ctx := context.Background()

		// Hold the session's row, then let the answer run: it cannot read the status
		// until this transaction ends, and what it reads is what this wrote.
		tx, err := e.pool.Begin(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := tx.Exec(ctx, `SELECT 1 FROM quizzes WHERE id = $1 FOR UPDATE`, quizID); err != nil {
			t.Fatal(err)
		}
		done := make(chan error, 1)
		go func() {
			_, err := e.svc.Answer(ctx, e.userID, questions[0], e.option(t, questions[0], "A"))
			done <- err
		}()

		// While the row is held the answer has not landed.
		time.Sleep(300 * time.Millisecond)
		if n := e.count(t, `SELECT count(*) FROM answers WHERE quiz_question_id = $1`, questions[0]); n != 0 {
			t.Fatalf("%d answer(s) written while the session's row was held, want none", n)
		}
		if _, err := tx.Exec(ctx, `UPDATE quizzes SET status = 'completed', completed_at = now() WHERE id = $1`, quizID); err != nil {
			t.Fatal(err)
		}
		if err := tx.Commit(ctx); err != nil {
			t.Fatal(err)
		}

		// Released, the answer reads the status this transaction left and refuses.
		if err := <-done; !errors.Is(err, domain.ErrQuizNotInProgress) {
			t.Fatalf("answer: %v, want ErrQuizNotInProgress", err)
		}
		if n := e.count(t, `SELECT count(*) FROM answers WHERE quiz_question_id = $1`, questions[0]); n != 0 {
			t.Errorf("answers written into a session no longer in progress: %d, want none", n)
		}
	})
}

// TestAnswerRaces is door 1 from the use case: the unique column is what decides, so two
// confirmations arriving together leave one answer whichever of them gets there first.
func TestAnswerRaces(t *testing.T) {
	t.Run("same question twice", func(t *testing.T) {
		e := newEnv(t)
		_, questions := e.session(t, 2)
		ctx := context.Background()
		key := e.option(t, questions[0], "A")
		other := e.option(t, questions[0], "B")

		start := make(chan struct{})
		errs := make(chan error, 2)
		for _, optionID := range []uuid.UUID{key, other} {
			go func() {
				<-start
				_, err := e.svc.Answer(ctx, e.userID, questions[0], optionID)
				errs <- err
			}()
		}
		close(start)

		accepted, refused := 0, 0
		for i := 0; i < 2; i++ {
			switch err := <-errs; {
			case err == nil:
				accepted++
			case errors.Is(err, domain.ErrAnswerExists):
				refused++
			default:
				t.Fatalf("answer: %v, want nil or ErrAnswerExists", err)
			}
		}
		if accepted != 1 || refused != 1 {
			t.Errorf("%d accepted and %d refused, want exactly one of each", accepted, refused)
		}
		if n := e.count(t, `SELECT count(*) FROM answers WHERE quiz_question_id = $1`, questions[0]); n != 1 {
			t.Errorf("answers of the question: %d, want 1 (RF-27)", n)
		}
	})
}
