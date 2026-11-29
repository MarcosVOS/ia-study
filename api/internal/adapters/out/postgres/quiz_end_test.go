package postgres_test

import (
	"context"
	"testing"
	"uuid"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/MarcosVOS/ia-study/api/internal/adapters/out/postgres/db"
)

func countRows(t *testing.T, pool *pgxpool.Pool, sql string, args ...any) int {
	t.Helper()
	var n int
	if err := pool.QueryRow(context.Background(), sql, args...).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// TestDeleteUnansweredQuizQuestions is door 2 at the layer that decides it (item 0019):
// the NOT EXISTS is what keeps the answered questions in the session the student ended,
// and it belongs to the session being ended and to no other.
func TestDeleteUnansweredQuizQuestions(t *testing.T) {
	ctx := context.Background()
	pool, _, subjectID, _, doc := quizCountsFixture(t)
	questions := addQuestions(t, pool, doc, 4)
	q := db.New(pool)

	// The session being ended: three questions, the first answered. The fourth question
	// is in a second session, which the end must not touch.
	quizID, otherQuizID := uuid.NewV7(), uuid.NewV7()
	for _, id := range []uuid.UUID{quizID, otherQuizID} {
		if _, err := pool.Exec(ctx, `INSERT INTO quizzes (id, subject_id, kind, status, requested_count, completed_at)
			VALUES ($1, $2, 'new', 'completed', 10, now())`, id, subjectID); err != nil {
			t.Fatal(err)
		}
	}
	quizQuestions := make([]uuid.UUID, 0, 3)
	for i, questionID := range questions[:3] {
		id := uuid.NewV7()
		if _, err := pool.Exec(ctx, `INSERT INTO quiz_questions (id, quiz_id, question_id, position)
			VALUES ($1, $2, $3, $4)`, id, quizID, questionID, i+1); err != nil {
			t.Fatal(err)
		}
		quizQuestions = append(quizQuestions, id)
	}
	otherQuizQuestion := uuid.NewV7()
	if _, err := pool.Exec(ctx, `INSERT INTO quiz_questions (id, quiz_id, question_id, position)
		VALUES ($1, $2, $3, 1)`, otherQuizQuestion, otherQuizID, questions[3]); err != nil {
		t.Fatal(err)
	}

	var optionID uuid.UUID
	err := pool.QueryRow(ctx, `INSERT INTO options (id, question_id, label, text, is_answer_key)
		VALUES (gen_random_uuid(), $1, 'A', 'alternativa', true) RETURNING id`, questions[0]).Scan(&optionID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO answers
		(id, quiz_question_id, question_id, option_id, is_correct, answered_at)
		VALUES (gen_random_uuid(), $1, $2, $3, true, now())`,
		quizQuestions[0], questions[0], optionID); err != nil {
		t.Fatal(err)
	}

	removed, err := q.DeleteUnansweredQuizQuestions(ctx, pgID(quizID))
	if err != nil {
		t.Fatal(err)
	}
	if removed != 2 {
		t.Errorf("questions removed: %d, want the 2 with no answer", removed)
	}

	left := countRows(t, pool, `SELECT count(*) FROM quiz_questions WHERE quiz_id = $1`, quizID)
	if left != 1 {
		t.Errorf("questions left in the ended session: %d, want the answered one", left)
	}
	if n := countRows(t, pool, `SELECT count(*) FROM quiz_questions WHERE id = $1`, quizQuestions[0]); n != 1 {
		t.Error("the answered question was taken out of the session")
	}
	if n := countRows(t, pool, `SELECT count(*) FROM answers WHERE quiz_question_id = $1`, quizQuestions[0]); n != 1 {
		t.Error("the answer of the question that stayed was lost")
	}
	if n := countRows(t, pool, `SELECT count(*) FROM quiz_questions WHERE quiz_id = $1`, otherQuizID); n != 1 {
		t.Error("the question of another session was removed")
	}
}
