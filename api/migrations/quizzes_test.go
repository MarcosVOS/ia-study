package migrations_test

import (
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
)

// The quizzes migration (item 0017, doors 1, 2 and 4): the six tables of
// docs/data-model.md, the two unique indexes that carry invariant 8 across two tables,
// the deferred position index of invariant 11, and the AI usage columns that move
// together.

const (
	quizzesOwner    = "01999999-0000-7000-8000-000000000017"
	quizzesSubject  = "01999999-0000-7000-8000-000000000018"
	quizzesDocument = "01999999-0000-7000-8000-000000000019"
)

// quizzesFixture leaves one user, one subject, one ready PDF of 3 pages and one question
// of that PDF with its four options, and answers the connection and the question's id.
func quizzesFixture(t *testing.T, url string) (*pgx.Conn, string) {
	t.Helper()
	conn, err := pgx.Connect(context.Background(), url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close(context.Background()) })

	mustExec(t, conn, `INSERT INTO users (id, email, password_hash) VALUES ($1, 'owner@x.com', 'h')`, quizzesOwner)
	mustExec(t, conn, `INSERT INTO subjects (id, user_id, name) VALUES ($1, $2, 'Gestão e Qualidade de Software')`,
		quizzesSubject, quizzesOwner)
	mustExec(t, conn, `INSERT INTO documents (id, subject_id, name, status, page_count)
		VALUES ($1, $2, 'aula-01.pdf', 'ready', 3)`, quizzesDocument, quizzesSubject)
	for n := 1; n <= 3; n++ {
		mustExec(t, conn, `INSERT INTO pages (id, document_id, number, text)
			VALUES (gen_random_uuid(), $1, $2, 'texto')`, quizzesDocument, n)
	}
	return conn, newQuestion(t, conn, 1)
}

func mustExec(t *testing.T, conn *pgx.Conn, sql string, args ...any) {
	t.Helper()
	if _, err := conn.Exec(context.Background(), sql, args...); err != nil {
		t.Fatalf("%s: %v", sql, err)
	}
}

// try runs one statement and answers only its error, which is what a refusal asserts.
func try(conn *pgx.Conn, sql string, args ...any) error {
	_, err := conn.Exec(context.Background(), sql, args...)
	return err
}

// newQuestion inserts one question of the fixture's PDF citing page, with its four
// options and one answer key, and answers its id.
func newQuestion(t *testing.T, conn *pgx.Conn, page int) string {
	t.Helper()
	var id string
	err := conn.QueryRow(context.Background(), `INSERT INTO questions
		(id, document_id, statement, explanation, cited_page_number)
		VALUES (gen_random_uuid(), $1, 'O que é qualidade?', 'Porque sim.', $2) RETURNING id::text`,
		quizzesDocument, page).Scan(&id)
	if err != nil {
		t.Fatalf("insert question: %v", err)
	}
	for i, label := range []string{"A", "B", "C", "D"} {
		mustExec(t, conn, `INSERT INTO options (id, question_id, label, text, is_answer_key)
			VALUES (gen_random_uuid(), $1, $2, 'alternativa', $3)`, id, label, i == 0)
	}
	return id
}

// refusedBy fails unless err names the constraint that should have refused the statement.
func refusedBy(t *testing.T, what string, err error, constraint string) {
	t.Helper()
	if err == nil {
		t.Fatalf("%s was accepted, want %s to refuse it", what, constraint)
	}
	if !strings.Contains(err.Error(), constraint) {
		t.Fatalf("%s: %v, want %s", what, err, constraint)
	}
}

func TestQuizzesMigrationSchema(t *testing.T) {
	url := upAll(t)

	// table.column type nullable, as in docs/data-model.md.
	want := []string{
		"options.id uuid NO",
		"options.is_answer_key boolean NO",
		"options.label text NO",
		"options.question_id uuid NO",
		"options.text text NO",
		"questions.cited_page_number integer NO",
		"questions.created_at timestamp with time zone NO",
		"questions.document_id uuid NO",
		"questions.explanation text NO",
		"questions.id uuid NO",
		"questions.statement text NO",
		"quiz_preparation_documents.document_id uuid NO",
		"quiz_preparation_documents.quiz_preparation_id uuid NO",
		"quiz_preparations.created_at timestamp with time zone NO",
		"quiz_preparations.id uuid NO",
		"quiz_preparations.requested_count smallint NO",
		"quiz_preparations.status text NO",
		"quiz_preparations.subject_id uuid NO",
		"quiz_questions.id uuid NO",
		"quiz_questions.position smallint NO",
		"quiz_questions.question_id uuid NO",
		"quiz_questions.quiz_id uuid NO",
		"quizzes.ai_cost_usd numeric YES",
		"quizzes.ai_input_tokens integer YES",
		"quizzes.ai_model text YES",
		"quizzes.ai_output_tokens integer YES",
		"quizzes.completed_at timestamp with time zone YES",
		"quizzes.created_at timestamp with time zone NO",
		"quizzes.id uuid NO",
		"quizzes.kind text NO",
		"quizzes.requested_count smallint NO",
		"quizzes.status text NO",
		"quizzes.subject_id uuid NO",
	}
	got := query[string](t, url, `SELECT table_name || '.' || column_name || ' ' || data_type || ' ' || is_nullable
		FROM information_schema.columns WHERE table_schema = 'public' AND table_name IN
		('questions', 'options', 'quiz_preparations', 'quiz_preparation_documents', 'quizzes', 'quiz_questions')
		ORDER BY 1`)
	if !slices.Equal(got, want) {
		t.Errorf("columns:\n got %v\nwant %v", got, want)
	}

	// The cost of a preparation is kept to the sixth decimal (ADR-0015).
	scale := query[string](t, url, `SELECT numeric_precision || ',' || numeric_scale
		FROM information_schema.columns WHERE table_name = 'quizzes' AND column_name = 'ai_cost_usd'`)
	if !slices.Equal(scale, []string{"10,6"}) {
		t.Errorf("ai_cost_usd precision: %v, want 10,6", scale)
	}

	// Invariant 6: the citation is a page of the PDF the question came from, which only a
	// composite foreign key reaches.
	fks := strings.Join(query[string](t, url, `SELECT conname || ' ' || pg_get_constraintdef(oid)
		FROM pg_constraint WHERE conrelid = 'questions'::regclass AND contype = 'f' ORDER BY 1`), "\n")
	if !strings.Contains(fks, "FOREIGN KEY (document_id, cited_page_number) REFERENCES pages(document_id, number) ON DELETE CASCADE") {
		t.Errorf("questions foreign keys:\n%s\nwant the composite citation key", fks)
	}
}

func TestQuizzesMigrationIndexes(t *testing.T) {
	url := upAll(t)

	t.Run("invariant_8", func(t *testing.T) {
		// One preparation per subject in any state, and one session in progress per
		// subject: two indexes in two tables, which is why the "or" between them is the
		// transaction's job and not an index's (door 1).
		want := []string{
			"quiz_preparations (subject_id) unique",
			"quizzes (subject_id) unique WHERE ((status = 'in_progress'::text))",
		}
		got := query[string](t, url, `SELECT i.indrelid::regclass::text || ' (' ||
				(SELECT string_agg(a.attname, ', ' ORDER BY k.ord) FROM unnest(i.indkey) WITH ORDINALITY k(attnum, ord)
				 JOIN pg_attribute a ON a.attrelid = i.indrelid AND a.attnum = k.attnum) || ')'
				|| CASE WHEN i.indisunique THEN ' unique' ELSE '' END
				|| CASE WHEN i.indpred IS NULL THEN '' ELSE ' WHERE (' || pg_get_expr(i.indpred, i.indrelid) || ')' END
			FROM pg_index i WHERE i.indrelid IN ('quiz_preparations'::regclass, 'quizzes'::regclass)
				AND i.indisunique AND NOT i.indisprimary
			ORDER BY 1`)
		if !slices.Equal(got, want) {
			t.Errorf("unique indexes:\n got %v\nwant %v", got, want)
		}
	})

	t.Run("positions_are_deferred", func(t *testing.T) {
		// Invariant 11, door 2: the position index is checked only at the end of the
		// transaction, so the session can be renumbered by moving a row through a
		// position another row still holds (item 0021). The companion index on
		// (quiz_id, question_id) is immediate, so no transaction repeats a question.
		want := []string{
			"quiz_questions_id_question_id_key immediate",
			"quiz_questions_quiz_id_position_key deferrable initially-deferred",
			"quiz_questions_quiz_id_question_id_key immediate",
		}
		got := query[string](t, url, `SELECT conname
			|| CASE WHEN condeferrable THEN ' deferrable' ELSE ' immediate' END
			|| CASE WHEN condeferred THEN ' initially-deferred' ELSE '' END
			FROM pg_constraint WHERE conrelid = 'quiz_questions'::regclass AND contype = 'u' ORDER BY conname`)
		if !slices.Equal(got, want) {
			t.Errorf("unique constraints of quiz_questions:\n got %v\nwant %v", got, want)
		}

		conn, question := quizzesFixture(t, url)
		ctx := context.Background()
		second := newQuestion(t, conn, 2)
		var quiz string
		if err := conn.QueryRow(ctx, `INSERT INTO quizzes (id, subject_id, kind, requested_count)
			VALUES (gen_random_uuid(), $1, 'new', 5) RETURNING id::text`, quizzesSubject).Scan(&quiz); err != nil {
			t.Fatal(err)
		}
		mustExec(t, conn, `INSERT INTO quiz_questions (id, quiz_id, question_id, position)
			VALUES (gen_random_uuid(), $1, $2, 1), (gen_random_uuid(), $1, $3, 2)`, quiz, question, second)

		// The renumbering apagar PDF needs: the first question goes and the second takes
		// its position, inside one transaction.
		tx, err := conn.Begin(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := tx.Exec(ctx, `DELETE FROM quiz_questions WHERE quiz_id = $1 AND position = 1`, quiz); err != nil {
			t.Fatalf("delete the first question: %v", err)
		}
		if _, err := tx.Exec(ctx, `UPDATE quiz_questions SET position = 1 WHERE quiz_id = $1 AND position = 2`, quiz); err != nil {
			t.Fatalf("renumber inside the transaction: %v", err)
		}
		if err := tx.Commit(ctx); err != nil {
			t.Fatalf("commit the renumbering: %v", err)
		}

		// A repetition that survives to the commit is still refused - at the commit, which
		// is what being deferred means.
		tx, err = conn.Begin(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := tx.Exec(ctx, `INSERT INTO quiz_questions (id, quiz_id, question_id, position)
			VALUES (gen_random_uuid(), $1, $2, 1)`, quiz, question); err != nil {
			t.Fatalf("the repeated position was refused by the statement, want the commit to refuse it: %v", err)
		}
		refusedBy(t, "two questions at position 1 at the commit", tx.Commit(ctx), "quiz_questions_quiz_id_position_key")
		_ = tx.Rollback(ctx)
	})
}

func TestQuizzesMigrationConstraints(t *testing.T) {
	url := upAll(t)
	conn, question := quizzesFixture(t, url)
	ctx := context.Background()

	t.Run("preparation", func(t *testing.T) {
		prep := func(status string, count int) error {
			return try(conn, `INSERT INTO quiz_preparations (id, subject_id, status, requested_count)
				VALUES (gen_random_uuid(), $1, $2, $3)`, quizzesSubject, status, count)
		}
		refusedBy(t, "an unknown status", prep("done", 10), "quiz_preparations_status")
		refusedBy(t, "a count of 7", prep("running", 7), "quiz_preparations_requested_count")
		refusedBy(t, "a count of 0", prep("running", 0), "quiz_preparations_requested_count")
		if err := prep("running", 10); err != nil {
			t.Fatalf("a running preparation of 10: %v, want accepted", err)
		}
		// Invariant 8: the subject holds one preparation, in any state.
		refusedBy(t, "a second preparation of the same subject", prep("failed", 5), "quiz_preparations_subject_id_key")
		mustExec(t, conn, `DELETE FROM quiz_preparations WHERE subject_id = $1`, quizzesSubject)
	})

	t.Run("question_and_options", func(t *testing.T) {
		question := func(statement, explanation string, page int) error {
			return try(conn, `INSERT INTO questions (id, document_id, statement, explanation, cited_page_number)
				VALUES (gen_random_uuid(), $1, $2, $3, $4)`, quizzesDocument, statement, explanation, page)
		}
		refusedBy(t, "a question citing a page the PDF does not have", question("enunciado", "explicação", 4),
			"questions_citation_in_the_same_document")
		refusedBy(t, "a question with a blank statement", question("   ", "explicação", 1),
			"questions_statement_not_blank")
		refusedBy(t, "a question with a blank explanation", question("enunciado", "", 1),
			"questions_explanation_not_blank")
		refusedBy(t, "a question citing page 0", question("enunciado", "explicação", 0),
			"questions_cited_page_number")
	})

	t.Run("options", func(t *testing.T) {
		option := func(label string) error {
			return try(conn, `INSERT INTO options (id, question_id, label, text, is_answer_key)
				VALUES (gen_random_uuid(), $1, $2, 'alternativa', false)`, question, label)
		}
		// Invariant 5: four labels, each once, so a question holds no fifth option.
		refusedBy(t, "a label E", option("E"), "options_label")
		refusedBy(t, "a repeated label", option("A"), "options_question_id_label_key")
		refusedBy(t, "a blank option text",
			try(conn, `INSERT INTO options (id, question_id, label, text) VALUES (gen_random_uuid(), $1, 'A', ' ')`, question),
			"options_text_not_blank")
		// And one answer key at most.
		refusedBy(t, "a second answer key",
			try(conn, `UPDATE options SET is_answer_key = true WHERE question_id = $1 AND label = 'B'`, question),
			"options_question_id_answer_key_key")
	})

	t.Run("ai_usage", func(t *testing.T) {
		// Door 4: the four columns move together, and only a new session carries them. A
		// new session born of reused questions alone called no provider and holds none of
		// the four (AC 10).
		quiz := func(kind string, model, in, out, cost any) error {
			return try(conn, `INSERT INTO quizzes
				(id, subject_id, kind, status, requested_count, completed_at, ai_model, ai_input_tokens, ai_output_tokens, ai_cost_usd)
				VALUES (gen_random_uuid(), $1, $2, 'completed', 5, now(), $3, $4, $5, $6)`,
				quizzesSubject, kind, model, in, out, cost)
		}
		refusedBy(t, "a new session with only the model", quiz("new", "claude-haiku-5-5", nil, nil, nil),
			"quizzes_ai_usage_moves_together")
		refusedBy(t, "a new session missing the cost", quiz("new", "claude-haiku-5-5", 100, 200, nil),
			"quizzes_ai_usage_moves_together")
		refusedBy(t, "a retry session with the four filled", quiz("retry", "claude-haiku-5-5", 100, 200, 0.01),
			"quizzes_ai_usage_only_on_new")
		refusedBy(t, "a negative token count", quiz("new", "claude-haiku-5-5", -1, 200, 0.01),
			"quizzes_ai_tokens")
		if err := quiz("new", "claude-haiku-5-5", 100, 200, 0.012345); err != nil {
			t.Fatalf("a new session with the four filled: %v, want accepted", err)
		}
		if err := quiz("new", nil, nil, nil, nil); err != nil {
			t.Fatalf("a new session that called no provider: %v, want accepted", err)
		}
		if err := quiz("retry", nil, nil, nil, nil); err != nil {
			t.Fatalf("a retry session: %v, want accepted", err)
		}
	})

	t.Run("session", func(t *testing.T) {
		mustExec(t, conn, `DELETE FROM quizzes WHERE subject_id = $1`, quizzesSubject)
		quiz := func(kind, status string, completedAt any, count int) error {
			return try(conn, `INSERT INTO quizzes (id, subject_id, kind, status, requested_count, completed_at)
				VALUES (gen_random_uuid(), $1, $2, $3, $4, $5)`, quizzesSubject, kind, status, count, completedAt)
		}
		refusedBy(t, "an unknown kind", quiz("review", "in_progress", nil, 5), "quizzes_kind")
		refusedBy(t, "an unknown status", quiz("new", "paused", nil, 5), "quizzes_status")
		refusedBy(t, "a count of 15", quiz("new", "in_progress", nil, 15), "quizzes_requested_count")
		refusedBy(t, "a completed session with no instant", quiz("new", "completed", nil, 5),
			"quizzes_completed_at_with_status")
		refusedBy(t, "a session in progress carrying an instant", quiz("new", "in_progress", "2026-11-26T12:00:00Z", 5),
			"quizzes_completed_at_with_status")
		if err := quiz("new", "in_progress", nil, 20); err != nil {
			t.Fatalf("a session in progress: %v, want accepted", err)
		}
		// Invariant 8: one session in progress per subject; a completed one frees it.
		refusedBy(t, "a second session in progress", quiz("retry", "in_progress", nil, 5),
			"quizzes_subject_id_in_progress_key")
		if err := quiz("retry", "completed", "2026-11-26T12:00:00Z", 5); err != nil {
			t.Fatalf("a completed session beside one in progress: %v, want accepted", err)
		}
	})

	t.Run("position", func(t *testing.T) {
		var quiz string
		if err := conn.QueryRow(ctx, `SELECT id::text FROM quizzes
			WHERE subject_id = $1 AND status = 'in_progress'`, quizzesSubject).Scan(&quiz); err != nil {
			t.Fatal(err)
		}
		at := func(position int) error {
			return try(conn, `INSERT INTO quiz_questions (id, quiz_id, question_id, position)
				VALUES (gen_random_uuid(), $1, $2, $3)`, quiz, question, position)
		}
		// Invariant 10: a session holds 1 to 20 questions.
		refusedBy(t, "position 0", at(0), "quiz_questions_position")
		refusedBy(t, "position 21", at(21), "quiz_questions_position")
		if err := at(1); err != nil {
			t.Fatalf("position 1: %v, want accepted", err)
		}
		refusedBy(t, "the same question twice in one session", at(2), "quiz_questions_quiz_id_question_id_key")
	})

	t.Run("cascades", func(t *testing.T) {
		// Deleting the PDF takes its pages, its questions, their options and the rows of
		// the session that presented them, and takes it out of a preparation's choice,
		// while the preparation and the sessions themselves stay, because they belong to
		// the subject (docs/data-model.md).
		mustExec(t, conn, `INSERT INTO quiz_preparations (id, subject_id, requested_count)
			VALUES (gen_random_uuid(), $1, 5)`, quizzesSubject)
		mustExec(t, conn, `INSERT INTO quiz_preparation_documents (quiz_preparation_id, document_id)
			SELECT id, $1 FROM quiz_preparations WHERE subject_id = $2`, quizzesDocument, quizzesSubject)
		before := query[int](t, url, `SELECT (SELECT count(*)::int FROM quiz_questions)`)
		if len(before) != 1 || before[0] == 0 {
			t.Fatalf("quiz_questions before the deletion: %v, want at least one to be taken by the cascade", before)
		}
		mustExec(t, conn, `DELETE FROM documents WHERE id = $1`, quizzesDocument)
		left := query[int](t, url, `SELECT (SELECT count(*)::int FROM pages)
			+ (SELECT count(*)::int FROM questions) + (SELECT count(*)::int FROM options)
			+ (SELECT count(*)::int FROM quiz_questions) + (SELECT count(*)::int FROM quiz_preparation_documents)`)
		if !slices.Equal(left, []int{0}) {
			t.Errorf("rows left after the PDF was deleted: %v, want none of pages, questions, options, quiz_questions and quiz_preparation_documents", left)
		}
		kept := query[int](t, url, `SELECT (SELECT count(*)::int FROM quiz_preparations)
			+ (SELECT count(*)::int FROM quizzes)`)
		if len(kept) != 1 || kept[0] == 0 {
			t.Errorf("preparation and sessions after the PDF was deleted: %v, want them kept", kept)
		}
	})
}
