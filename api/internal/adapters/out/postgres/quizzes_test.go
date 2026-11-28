package postgres_test

import (
	"context"
	"testing"
	"uuid"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/MarcosVOS/ia-study/api/internal/adapters/out/postgres/db"
	"github.com/MarcosVOS/ia-study/api/internal/testsupport"
)

// The counts of docs/api-map.md#recursos that the statements of item 0017 read: how many
// sessions a subject has, for the sentence of M-02, and how many questions the session in
// progress holds, for T-06, M-04 and M-05. Both are read from the rows and never stored,
// so what they must not do is count a row of the neighbour.

// pgID is a uuid as the generated queries take it.
func pgID(id uuid.UUID) pgtype.UUID { return pgtype.UUID{Bytes: id, Valid: true} }

// quizCountsFixture leaves one student with two subjects, the first holding one ready PDF
// of two pages, and answers the pool and the two subject ids.
func quizCountsFixture(t *testing.T) (pool *pgxpool.Pool, owner, first, second, doc uuid.UUID) {
	t.Helper()
	ctx := context.Background()
	pool = testsupport.Postgres(t)
	owner, first, second, doc = uuid.NewV7(), uuid.NewV7(), uuid.NewV7(), uuid.NewV7()
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := pool.Exec(ctx, sql, args...); err != nil {
			t.Fatalf("%s: %v", sql, err)
		}
	}
	exec(`INSERT INTO users (id, email, password_hash) VALUES ($1, 'counts@x.com', 'h')`, owner)
	exec(`INSERT INTO subjects (id, user_id, name) VALUES ($1, $2, 'Gestão e Qualidade de Software')`, first, owner)
	exec(`INSERT INTO subjects (id, user_id, name) VALUES ($1, $2, 'Redes de Computadores')`, second, owner)
	exec(`INSERT INTO documents (id, subject_id, name, status, page_count)
		VALUES ($1, $2, 'aula-01.pdf', 'ready', 2)`, doc, first)
	exec(`INSERT INTO pages (id, document_id, number, text)
		VALUES (gen_random_uuid(), $1, 1, 'texto'), (gen_random_uuid(), $1, 2, 'texto')`, doc)
	return pool, owner, first, second, doc
}

// addQuestions writes n questions of the PDF and answers their ids.
func addQuestions(t *testing.T, pool *pgxpool.Pool, doc uuid.UUID, n int) []uuid.UUID {
	t.Helper()
	ctx := context.Background()
	out := make([]uuid.UUID, 0, n)
	for i := 0; i < n; i++ {
		var id uuid.UUID
		err := pool.QueryRow(ctx, `INSERT INTO questions (id, document_id, statement, explanation, cited_page_number)
			VALUES (gen_random_uuid(), $1, 'enunciado', 'explicação', 1) RETURNING id`, doc).Scan(&id)
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, id)
	}
	return out
}

func TestSubjectQuizCounts(t *testing.T) {
	t.Run("counts_every_status", func(t *testing.T) {
		pool, owner, first, second, _ := quizCountsFixture(t)
		ctx := context.Background()
		q := db.New(pool)
		// Two sessions of the first subject, one in each status, and one of the second,
		// which the count of the first must not reach.
		if _, err := pool.Exec(ctx, `INSERT INTO quizzes (id, subject_id, kind, status, requested_count, completed_at)
			VALUES (gen_random_uuid(), $1, 'new', 'in_progress', 10, NULL),
			       (gen_random_uuid(), $1, 'retry', 'completed', 5, now()),
			       (gen_random_uuid(), $2, 'new', 'in_progress', 20, NULL)`, first, second); err != nil {
			t.Fatal(err)
		}
		row, err := q.FindSubject(ctx, db.FindSubjectParams{
			UserID: pgID(owner), ID: pgID(first),
		})
		if err != nil {
			t.Fatal(err)
		}
		if row.QuizCount != 2 {
			t.Errorf("quiz_count of the first subject = %d, want 2 - one in progress and one completed", row.QuizCount)
		}
	})

	t.Run("counts_the_session_not_the_subject", func(t *testing.T) {
		pool, _, first, _, doc := quizCountsFixture(t)
		ctx := context.Background()
		q := db.New(pool)
		questions := addQuestions(t, pool, doc, 5)
		// Two sessions of the same subject: the completed one holds 3 of the questions
		// and the one in progress holds 2. A count that reached the subject's questions,
		// or the other session's, would answer 5 or 3 instead of 2.
		var completed, inProgress uuid.UUID
		if err := pool.QueryRow(ctx, `INSERT INTO quizzes (id, subject_id, kind, status, requested_count, completed_at)
			VALUES (gen_random_uuid(), $1, 'retry', 'completed', 5, now()) RETURNING id`, first).Scan(&completed); err != nil {
			t.Fatal(err)
		}
		if err := pool.QueryRow(ctx, `INSERT INTO quizzes (id, subject_id, kind, requested_count)
			VALUES (gen_random_uuid(), $1, 'new', 10) RETURNING id`, first).Scan(&inProgress); err != nil {
			t.Fatal(err)
		}
		for i, question := range questions[:3] {
			if _, err := pool.Exec(ctx, `INSERT INTO quiz_questions (id, quiz_id, question_id, position)
				VALUES (gen_random_uuid(), $1, $2, $3)`, completed, question, i+1); err != nil {
				t.Fatal(err)
			}
		}
		for i, question := range questions[3:] {
			if _, err := pool.Exec(ctx, `INSERT INTO quiz_questions (id, quiz_id, question_id, position)
				VALUES (gen_random_uuid(), $1, $2, $3)`, inProgress, question, i+1); err != nil {
				t.Fatal(err)
			}
		}

		row, err := q.FindSubjectQuizInProgress(ctx, pgID(first))
		if err != nil {
			t.Fatal(err)
		}
		if row.ID.Bytes != inProgress {
			t.Fatalf("the session answered is not the one in progress")
		}
		if row.QuestionCount != 2 {
			t.Errorf("question_count = %d, want 2 - the session's own questions, not the subject's 5 nor the other session's 3",
				row.QuestionCount)
		}
	})
}
