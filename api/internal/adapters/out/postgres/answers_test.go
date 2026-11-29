package postgres_test

import (
	"context"
	"testing"
	"uuid"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/MarcosVOS/ia-study/api/internal/adapters/out/postgres/db"
)

// TestQuizInProgressCountsTheAnswers is the count T-06, M-04 and M-05 read once answers
// exist (item 0018): until this item nothing could be answered, so the statement
// answered zero by construction and no test could tell that from a working count.
func TestQuizInProgressCountsTheAnswers(t *testing.T) {
	ctx := context.Background()
	pool, _, subjectID, _, doc := quizCountsFixture(t)
	questions := addQuestions(t, pool, doc, 3)

	quizID := uuid.NewV7()
	if _, err := pool.Exec(ctx, `INSERT INTO quizzes (id, subject_id, kind, status, requested_count)
		VALUES ($1, $2, 'new', 'in_progress', 10)`, quizID, subjectID); err != nil {
		t.Fatal(err)
	}
	quizQuestions := make([]uuid.UUID, 0, len(questions))
	for i, questionID := range questions {
		id := uuid.NewV7()
		if _, err := pool.Exec(ctx, `INSERT INTO quiz_questions (id, quiz_id, question_id, position)
			VALUES ($1, $2, $3, $4)`, id, quizID, questionID, i+1); err != nil {
			t.Fatal(err)
		}
		quizQuestions = append(quizQuestions, id)
	}

	q := db.New(pool)
	row, err := q.FindSubjectQuizInProgress(ctx, pgID(subjectID))
	if err != nil {
		t.Fatal(err)
	}
	if row.QuestionCount != 3 || row.AnsweredCount != 0 {
		t.Errorf("questions %d answered %d with nothing answered, want 3 and 0",
			row.QuestionCount, row.AnsweredCount)
	}

	// Two of the three answered: the count is read from the rows, so it follows them.
	for _, quizQuestionID := range quizQuestions[:2] {
		var optionID uuid.UUID
		err := pool.QueryRow(ctx, `INSERT INTO options (id, question_id, label, text, is_answer_key)
			SELECT gen_random_uuid(), qq.question_id, 'A', 'alternativa', true
			FROM quiz_questions qq WHERE qq.id = $1 RETURNING id`, quizQuestionID).Scan(&optionID)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := pool.Exec(ctx, `INSERT INTO answers
			(id, quiz_question_id, question_id, option_id, is_correct, answered_at)
			SELECT gen_random_uuid(), qq.id, qq.question_id, $2, true, now()
			FROM quiz_questions qq WHERE qq.id = $1`, quizQuestionID, optionID); err != nil {
			t.Fatal(err)
		}
	}

	row, err = q.FindSubjectQuizInProgress(ctx, pgID(subjectID))
	if err != nil {
		t.Fatal(err)
	}
	if row.QuestionCount != 3 || row.AnsweredCount != 2 {
		t.Errorf("questions %d answered %d, want 3 and 2", row.QuestionCount, row.AnsweredCount)
	}
}

// TestUnseenQuestionsLeavesOutTheAnswered is the half of "questão inédita" item 0017
// wrote would join it here: a question the student has answered has been seen, so the
// next preparation does not hand it back (RF-21).
func TestUnseenQuestionsLeavesOutTheAnswered(t *testing.T) {
	ctx := context.Background()
	pool, _, subjectID, _, doc := quizCountsFixture(t)
	questions := addQuestions(t, pool, doc, 2)
	q := db.New(pool)

	// The session that held them is over, so neither is held by one in progress: what
	// keeps the answered one out is the answer alone.
	quizID := uuid.NewV7()
	if _, err := pool.Exec(ctx, `INSERT INTO quizzes (id, subject_id, kind, status, requested_count, completed_at)
		VALUES ($1, $2, 'new', 'completed', 10, now())`, quizID, subjectID); err != nil {
		t.Fatal(err)
	}
	quizQuestionID := uuid.NewV7()
	if _, err := pool.Exec(ctx, `INSERT INTO quiz_questions (id, quiz_id, question_id, position)
		VALUES ($1, $2, $3, 1)`, quizQuestionID, quizID, questions[0]); err != nil {
		t.Fatal(err)
	}

	before, err := q.UnseenQuestions(ctx, db.UnseenQuestionsParams{
		DocumentIds: []pgtype.UUID{pgID(doc)}, QuestionLimit: 10,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(before) != 2 {
		t.Fatalf("unseen questions before any answer: %d, want both", len(before))
	}

	var optionID uuid.UUID
	err = pool.QueryRow(ctx, `INSERT INTO options (id, question_id, label, text, is_answer_key)
		VALUES (gen_random_uuid(), $1, 'A', 'alternativa', true) RETURNING id`, questions[0]).Scan(&optionID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO answers
		(id, quiz_question_id, question_id, option_id, is_correct, answered_at)
		VALUES (gen_random_uuid(), $1, $2, $3, true, now())`,
		quizQuestionID, questions[0], optionID); err != nil {
		t.Fatal(err)
	}

	after, err := q.UnseenQuestions(ctx, db.UnseenQuestionsParams{
		DocumentIds: []pgtype.UUID{pgID(doc)}, QuestionLimit: 10,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(after) != 1 {
		t.Fatalf("unseen questions after one answer: %d, want the one still unanswered", len(after))
	}
	if after[0].ID.Bytes != questions[1] {
		t.Errorf("the unseen question is %v, want the one with no answer", after[0].ID)
	}
}
