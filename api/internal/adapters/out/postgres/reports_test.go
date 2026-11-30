package postgres_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"uuid"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/MarcosVOS/ia-study/api/internal/adapters/out/postgres/db"
)

// What a report changes in the reads (item 0020): the counts T-06, M-04 and M-05 show,
// and the questions a preparation may reuse. Neither is a write - the question stays
// where it is and the report joins every read of it (invariant 18, RF-36).

// TestQuizInProgressLeavesOutTheReported is the count once a report exists: a reported
// question is neither answered nor left to answer, so it is out of both, and the two no
// longer add up to the session's questions.
func TestQuizInProgressLeavesOutTheReported(t *testing.T) {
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
	// The first is answered and then reported: its answer stops counting (RF-36). The
	// second is reported with no answer: it stops being one of the questions left.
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

	q := db.New(pool)
	row, err := q.FindSubjectQuizInProgress(ctx, pgID(subjectID))
	if err != nil {
		t.Fatal(err)
	}
	if row.QuestionCount != 3 || row.AnsweredCount != 1 || row.RemainingCount != 2 {
		t.Fatalf("questions %d answered %d remaining %d before any report, want 3, 1 and 2",
			row.QuestionCount, row.AnsweredCount, row.RemainingCount)
	}

	for _, questionID := range questions[:2] {
		if _, err := pool.Exec(ctx, `INSERT INTO reports (id, question_id, reason)
			VALUES (gen_random_uuid(), $1, 'confusing')`, questionID); err != nil {
			t.Fatal(err)
		}
	}

	row, err = q.FindSubjectQuizInProgress(ctx, pgID(subjectID))
	if err != nil {
		t.Fatal(err)
	}
	// The questions of the session still count the reported ones (docs/api-map.md), and
	// the other two counts do not: 0 answered and 1 left, of 3.
	if row.QuestionCount != 3 {
		t.Errorf("question_count = %d, want 3: a reported question stays a question of the session",
			row.QuestionCount)
	}
	if row.AnsweredCount != 0 {
		t.Errorf("answered_count = %d, want 0: the answer to a reported question does not count (RF-36)",
			row.AnsweredCount)
	}
	if row.RemainingCount != 1 {
		t.Errorf("remaining_count = %d, want 1: a reported question is not left to answer (invariant 18)",
			row.RemainingCount)
	}
}

// TestUnseenQuestionsLeavesOutTheReported is invariant 18 where it is enforced: a
// reported question never comes back, so no later preparation reuses it, even with the
// session that presented it already over and nobody having answered it.
func TestUnseenQuestionsLeavesOutTheReported(t *testing.T) {
	ctx := context.Background()
	pool, _, _, _, doc := quizCountsFixture(t)
	questions := addQuestions(t, pool, doc, 2)
	q := db.New(pool)

	before, err := q.UnseenQuestions(ctx, db.UnseenQuestionsParams{
		DocumentIds: []pgtype.UUID{pgID(doc)}, QuestionLimit: 10,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(before) != 2 {
		t.Fatalf("unseen questions before any report: %d, want both", len(before))
	}

	if _, err := pool.Exec(ctx, `INSERT INTO reports (id, question_id, reason)
		VALUES (gen_random_uuid(), $1, 'out_of_material')`, questions[0]); err != nil {
		t.Fatal(err)
	}

	after, err := q.UnseenQuestions(ctx, db.UnseenQuestionsParams{
		DocumentIds: []pgtype.UUID{pgID(doc)}, QuestionLimit: 10,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(after) != 1 {
		t.Fatalf("unseen questions after one report: %d, want the one nobody reported", len(after))
	}
	if after[0].ID.Bytes != questions[1] {
		t.Errorf("the unseen question is %v, want the one with no report", after[0].ID)
	}
}

// TestEarlySignalQuery is the query the pilot review reads (docs/prd.md#sucesso), kept in
// the repository so the number is always the same one. It is run here exactly as it is
// stored: a query that only works when somebody retypes it is not a kept query.
func TestEarlySignalQuery(t *testing.T) {
	ctx := context.Background()
	pool, _, subjectID, _, doc := quizCountsFixture(t)
	// From this package to the repository root: postgres, out, adapters, internal, api.
	sql, err := os.ReadFile(filepath.Join("..", "..", "..", "..", "..", "scripts", "early-signal.sql"))
	if err != nil {
		t.Fatal(err)
	}
	read := func(t *testing.T) (quizzes, questions, reported int, percent *float64) {
		t.Helper()
		var p pgtype.Numeric
		if err := pool.QueryRow(ctx, string(sql)).Scan(&quizzes, &questions, &reported, &p); err != nil {
			t.Fatalf("the stored query: %v", err)
		}
		if !p.Valid {
			return quizzes, questions, reported, nil
		}
		f, err := p.Float64Value()
		if err != nil {
			t.Fatal(err)
		}
		return quizzes, questions, reported, &f.Float64
	}

	// With no session at all it still answers one row, with nothing to read.
	quizzes, questions, reported, percent := read(t)
	if quizzes != 0 || questions != 0 || reported != 0 || percent != nil {
		t.Errorf("with no session: quizzes %d questions %d reported %d percent %v, want 0, 0, 0 and null",
			quizzes, questions, reported, percent)
	}

	// One session of four questions, one of them reported: a quarter.
	questionIDs := addQuestions(t, pool, doc, 4)
	quizID := uuid.NewV7()
	if _, err := pool.Exec(ctx, `INSERT INTO quizzes (id, subject_id, kind, status, requested_count)
		VALUES ($1, $2, 'new', 'in_progress', 5)`, quizID, subjectID); err != nil {
		t.Fatal(err)
	}
	for i, questionID := range questionIDs {
		if _, err := pool.Exec(ctx, `INSERT INTO quiz_questions (id, quiz_id, question_id, position)
			VALUES (gen_random_uuid(), $1, $2, $3)`, quizID, questionID, i+1); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := pool.Exec(ctx, `INSERT INTO reports (id, question_id, reason)
		VALUES (gen_random_uuid(), $1, 'wrong_answer_key')`, questionIDs[0]); err != nil {
		t.Fatal(err)
	}

	quizzes, questions, reported, percent = read(t)
	if quizzes != 1 || questions != 4 || reported != 1 {
		t.Fatalf("quizzes %d questions %d reported %d, want 1, 4 and 1", quizzes, questions, reported)
	}
	if percent == nil || *percent != 25.0 {
		t.Errorf("reported_percent %v, want 25.0", percent)
	}

	// A question nobody presented in a session is not part of the signal, reported or
	// not: the proportion is of what the student was shown.
	loose := addQuestions(t, pool, doc, 1)[0]
	if _, err := pool.Exec(ctx, `INSERT INTO reports (id, question_id, reason)
		VALUES (gen_random_uuid(), $1, 'confusing')`, loose); err != nil {
		t.Fatal(err)
	}
	if _, questions, reported, percent = read(t); questions != 4 || reported != 1 || *percent != 25.0 {
		t.Errorf("questions %d reported %d percent %v after a report outside every session, want 4, 1 and 25.0",
			questions, reported, percent)
	}
}
