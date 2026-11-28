package migrations_test

import (
	"context"
	"slices"
	"testing"

	"github.com/jackc/pgx/v5"
)

// The answers migration (item 0018, doors 1, 2 and 3): one answer per question of the
// session, the chosen option being one of the answered question's own, and the
// correctness stored rather than derived.

// answersFixture leaves the quizzes fixture plus one session in progress holding its
// question at position 1, and answers the connection, the quiz_questions id, the
// question id and the id of its answer key.
func answersFixture(t *testing.T, url string) (conn *pgx.Conn, quizQuestionID, questionID, keyID string) {
	t.Helper()
	conn, questionID = quizzesFixture(t, url)

	var quizID string
	err := conn.QueryRow(context.Background(), `INSERT INTO quizzes
		(id, subject_id, kind, status, requested_count)
		VALUES (gen_random_uuid(), $1, 'new', 'in_progress', 5) RETURNING id::text`,
		quizzesSubject).Scan(&quizID)
	if err != nil {
		t.Fatalf("insert quiz: %v", err)
	}
	err = conn.QueryRow(context.Background(), `INSERT INTO quiz_questions
		(id, quiz_id, question_id, position) VALUES (gen_random_uuid(), $1, $2, 1)
		RETURNING id::text`, quizID, questionID).Scan(&quizQuestionID)
	if err != nil {
		t.Fatalf("insert quiz_question: %v", err)
	}
	err = conn.QueryRow(context.Background(),
		`SELECT id::text FROM options WHERE question_id = $1 AND is_answer_key`, questionID).Scan(&keyID)
	if err != nil {
		t.Fatalf("read the answer key: %v", err)
	}
	return conn, quizQuestionID, questionID, keyID
}

// answer writes one answer of the fixture's question, with the option given.
func answer(conn *pgx.Conn, quizQuestionID, questionID, optionID string, correct bool) error {
	return try(conn, `INSERT INTO answers
		(id, quiz_question_id, question_id, option_id, is_correct, answered_at)
		VALUES (gen_random_uuid(), $1, $2, $3, $4, now())`,
		quizQuestionID, questionID, optionID, correct)
}

func TestAnswersMigrationSchema(t *testing.T) {
	url := upAll(t)

	// table.column type nullable, as in docs/data-model.md#answers. is_correct and
	// answered_at are NOT NULL because both are read back as the record of what the
	// student was told, and a null would make the record unreadable (door 3).
	want := []string{
		"answers.answered_at timestamp with time zone NO",
		"answers.id uuid NO",
		"answers.is_correct boolean NO",
		"answers.option_id uuid NO",
		"answers.question_id uuid NO",
		"answers.quiz_question_id uuid NO",
	}
	got := query[string](t, url, `SELECT table_name || '.' || column_name || ' ' || data_type || ' ' || is_nullable
		FROM information_schema.columns WHERE table_schema = 'public' AND table_name = 'answers'
		ORDER BY 1`)
	if !slices.Equal(got, want) {
		t.Errorf("columns:\n got %v\nwant %v", got, want)
	}

	// Invariant 15, both halves, which only the composite keys reach: no single column
	// says the option belongs to the question this row of the session presents.
	fks := query[string](t, url, `SELECT pg_get_constraintdef(oid)
		FROM pg_constraint WHERE conrelid = 'answers'::regclass AND contype = 'f' ORDER BY 1`)
	for _, want := range []string{
		"FOREIGN KEY (question_id, option_id) REFERENCES options(question_id, id) ON DELETE CASCADE",
		"FOREIGN KEY (quiz_question_id, question_id) REFERENCES quiz_questions(id, question_id) ON DELETE CASCADE",
	} {
		if !slices.Contains(fks, want) {
			t.Errorf("answers foreign keys:\n %v\nwant %s", fks, want)
		}
	}
}

func TestAnswersMigrationIndexes(t *testing.T) {
	// Invariant 14 and RF-27: the second answer of the same question of the session is
	// refused by the database. A check the service runs before writing is passed by two
	// simultaneous confirmations, and both write (door 1).
	t.Run("one answer per quiz question", func(t *testing.T) {
		url := upAll(t)
		conn, quizQuestionID, questionID, keyID := answersFixture(t, url)

		if err := answer(conn, quizQuestionID, questionID, keyID, true); err != nil {
			t.Fatalf("the first answer was refused: %v", err)
		}
		var otherID string
		err := conn.QueryRow(context.Background(),
			`SELECT id::text FROM options WHERE question_id = $1 AND NOT is_answer_key LIMIT 1`,
			questionID).Scan(&otherID)
		if err != nil {
			t.Fatal(err)
		}
		refusedBy(t, "a second answer to the same question of the session",
			answer(conn, quizQuestionID, questionID, otherID, false), "answers_quiz_question_id_key")
	})

	// RF-37: the questions to redo are read by question and by when they were answered
	// (item 0023), so the index carries both and the most recent comes first.
	t.Run("by question and by when", func(t *testing.T) {
		url := upAll(t)
		got := query[string](t, url, `SELECT indexdef FROM pg_indexes
			WHERE tablename = 'answers' AND indexname = 'answers_question_id_answered_at_idx'`)
		want := "CREATE INDEX answers_question_id_answered_at_idx ON public.answers USING btree (question_id, answered_at DESC)"
		if !slices.Equal(got, []string{want}) {
			t.Errorf("index: %v, want %s", got, want)
		}
	})
}

func TestAnswersMigrationConstraints(t *testing.T) {
	// Invariant 15: an option of another question is not an answer to this one, and the
	// composite key is what sees it - option_id alone references a real row.
	t.Run("option of another question", func(t *testing.T) {
		url := upAll(t)
		conn, quizQuestionID, questionID, _ := answersFixture(t, url)
		other := newQuestion(t, conn, 2)
		var otherOption string
		if err := conn.QueryRow(context.Background(),
			`SELECT id::text FROM options WHERE question_id = $1 LIMIT 1`, other).Scan(&otherOption); err != nil {
			t.Fatal(err)
		}
		refusedBy(t, "an option of another question",
			answer(conn, quizQuestionID, questionID, otherOption, false),
			"answers_question_id_option_id_fkey")
	})

	// The other half: the answer is to the question that this row of the session
	// presents, not to some other question of the same PDF.
	t.Run("question mismatch", func(t *testing.T) {
		url := upAll(t)
		conn, quizQuestionID, _, _ := answersFixture(t, url)
		other := newQuestion(t, conn, 2)
		var otherOption string
		if err := conn.QueryRow(context.Background(),
			`SELECT id::text FROM options WHERE question_id = $1 LIMIT 1`, other).Scan(&otherOption); err != nil {
			t.Fatal(err)
		}
		refusedBy(t, "an answer whose question is not the one the session presents",
			answer(conn, quizQuestionID, other, otherOption, false),
			"answers_quiz_question_id_question_id_fkey")
	})

	// US-12: deleting the PDF takes the question, the session's row and the answer with
	// it, which is why both foreign keys cascade.
	t.Run("cascade", func(t *testing.T) {
		url := upAll(t)
		conn, quizQuestionID, questionID, keyID := answersFixture(t, url)
		if err := answer(conn, quizQuestionID, questionID, keyID, true); err != nil {
			t.Fatal(err)
		}

		mustExec(t, conn, `DELETE FROM documents WHERE id = $1`, quizzesDocument)
		var left int
		if err := conn.QueryRow(context.Background(), `SELECT count(*) FROM answers`).Scan(&left); err != nil {
			t.Fatal(err)
		}
		if left != 0 {
			t.Errorf("%d answer(s) left after the PDF was deleted, want none", left)
		}
	})
}
