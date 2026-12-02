package postgres_test

import (
	"context"
	"errors"
	"testing"
	"uuid"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/MarcosVOS/ia-study/api/internal/adapters/out/postgres"
	"github.com/MarcosVOS/ia-study/api/internal/adapters/out/s3"
	"github.com/MarcosVOS/ia-study/api/internal/app"
	appdocument "github.com/MarcosVOS/ia-study/api/internal/app/document"
	"github.com/MarcosVOS/ia-study/api/internal/testsupport"
)

// What apagar PDF asks of the Quiz repository (item 0021): the renumbering that only
// works because the position index is deferred, and the whole adjustment being one
// transaction with the delete and the job.

// deletionFixture writes a student with a subject, two ready PDFs and a session in
// progress whose questions alternate between them, at the positions given.
type deletionFixture struct {
	pool              *pgxpool.Pool
	userID, subjectID uuid.UUID
	kept, gone        uuid.UUID
	quizID            uuid.UUID
	preparationID     uuid.UUID
}

func newDeletionFixture(t *testing.T) *deletionFixture {
	t.Helper()
	f := &deletionFixture{
		pool:   testsupport.Postgres(t),
		userID: uuid.NewV7(), subjectID: uuid.NewV7(),
		kept: uuid.NewV7(), gone: uuid.NewV7(),
		quizID: uuid.NewV7(), preparationID: uuid.NewV7(),
	}
	f.exec(t, `INSERT INTO users (id, email, password_hash) VALUES ($1, 'ana@x.com', 'h')`, f.userID)
	f.exec(t, `INSERT INTO subjects (id, user_id, name) VALUES ($1, $2, 'Gestão')`, f.subjectID, f.userID)
	for i, id := range []uuid.UUID{f.kept, f.gone} {
		f.exec(t, `INSERT INTO documents (id, subject_id, name, status, page_count)
			VALUES ($1, $2, $3, 'ready', 1)`, id, f.subjectID, []string{"aula-01.pdf", "aula-02.pdf"}[i])
		f.exec(t, `INSERT INTO pages (id, document_id, number, text)
			VALUES (gen_random_uuid(), $1, 1, 'qualidade')`, id)
	}
	f.exec(t, `INSERT INTO quizzes (id, subject_id, kind, status, requested_count)
		VALUES ($1, $2, 'new', 'in_progress', 10)`, f.quizID, f.subjectID)
	return f
}

func (f *deletionFixture) exec(t *testing.T, sql string, args ...any) {
	t.Helper()
	if _, err := f.pool.Exec(t.Context(), sql, args...); err != nil {
		t.Fatalf("%s: %v", sql, err)
	}
}

func (f *deletionFixture) count(t *testing.T, sql string, args ...any) int {
	t.Helper()
	var n int
	if err := f.pool.QueryRow(t.Context(), sql, args...).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// question adds one question of docID to the session, at position, answered or not.
func (f *deletionFixture) question(t *testing.T, docID uuid.UUID, position int, answered bool) {
	t.Helper()
	questionID, quizQuestionID := uuid.NewV7(), uuid.NewV7()
	f.exec(t, `INSERT INTO questions (id, document_id, statement, explanation, cited_page_number)
		VALUES ($1, $2, 'Pergunta?', 'Porque sim.', 1)`, questionID, docID)
	f.exec(t, `INSERT INTO options (id, question_id, label, text, is_answer_key)
		VALUES (gen_random_uuid(), $1, 'A', 'alternativa', true)`, questionID)
	f.exec(t, `INSERT INTO quiz_questions (id, quiz_id, question_id, position)
		VALUES ($1, $2, $3, $4)`, quizQuestionID, f.quizID, questionID, position)
	if answered {
		f.exec(t, `INSERT INTO answers (id, quiz_question_id, question_id, option_id, is_correct, answered_at)
			SELECT gen_random_uuid(), $1, $2, o.id, true, now()
			FROM options o WHERE o.question_id = $2`, quizQuestionID, questionID)
	}
}

func (f *deletionFixture) positions(t *testing.T) []int {
	t.Helper()
	rows, err := f.pool.Query(t.Context(),
		`SELECT position FROM quiz_questions WHERE quiz_id = $1 ORDER BY position`, f.quizID)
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

// TestRenumberQuizQuestions is C9 at the query's own layer: the statement answers the
// positions of invariant 11 whatever gaps it is given, and it moves rows through a
// position another row still holds, which only the deferred index allows (door 3).
func TestRenumberQuizQuestions(t *testing.T) {
	for _, c := range []struct {
		name  string
		given []int
		want  []int
		moved int64
	}{
		{"a gap in the middle", []int{1, 3, 7}, []int{1, 2, 3}, 2},
		{"through an occupied position", []int{2, 3, 4}, []int{1, 2, 3}, 3},
		{"nothing to move", []int{1, 2, 3}, []int{1, 2, 3}, 0},
		{"one question left", []int{9}, []int{1}, 1},
	} {
		t.Run(c.name, func(t *testing.T) {
			f := newDeletionFixture(t)
			for _, p := range c.given {
				f.question(t, f.kept, p, false)
			}
			uow, err := postgres.NewUnitOfWork(f.pool, postgres.Constraints)
			if err != nil {
				t.Fatal(err)
			}
			var moved int64
			if err := uow.Do(t.Context(), func(ctx context.Context, tx app.Tx) error {
				moved, err = tx.Quizzes().RenumberQuizQuestions(ctx, f.quizID)
				return err
			}); err != nil {
				t.Fatalf("renumber: %v", err)
			}
			if moved != c.moved {
				t.Errorf("moved %d rows, want %d", moved, c.moved)
			}
			got := f.positions(t)
			if len(got) != len(c.want) {
				t.Fatalf("positions %v, want %v", got, c.want)
			}
			for i, p := range got {
				if p != c.want[i] {
					t.Fatalf("positions %v, want %v (invariant 11)", got, c.want)
				}
			}
		})
	}
}

// TestDocumentDeleteAndSessionAdjustmentAreOneTransaction is C3: the rows, the session's
// new state, the preparation's new state and the job all land together or not at all.
// The enqueue is the last step of the use case, so refusing it is what reaches the
// moment everything else has already been written.
func TestDocumentDeleteAndSessionAdjustmentAreOneTransaction(t *testing.T) {
	f := newDeletionFixture(t)
	f.question(t, f.kept, 1, true)
	f.question(t, f.gone, 2, false)
	f.exec(t, `INSERT INTO quiz_preparations (id, subject_id, status, requested_count)
		VALUES ($1, $2, 'running', 5)`, f.preparationID, f.subjectID)
	f.exec(t, `INSERT INTO quiz_preparation_documents (quiz_preparation_id, document_id)
		VALUES ($1, $2)`, f.preparationID, f.gone)

	real, err := postgres.NewUnitOfWork(f.pool, postgres.Constraints)
	if err != nil {
		t.Fatal(err)
	}
	cfg := testsupport.Storage(t)
	svc := appdocument.New(refusingQueue{real}, s3.NewStore(s3.NewClient(cfg), cfg.Bucket), nil)

	if err := svc.Delete(t.Context(), f.userID, f.gone); !errors.Is(err, errQueueRefused) {
		t.Fatalf("delete answered %v, want the refusal that rolls the transaction back", err)
	}

	if n := f.count(t, `SELECT count(*)::int FROM documents WHERE id = $1`, f.gone); n != 1 {
		t.Error("the PDF was deleted by a transaction that rolled back")
	}
	if n := f.count(t, `SELECT count(*)::int FROM questions WHERE document_id = $1`, f.gone); n != 1 {
		t.Error("the questions of the PDF went with a transaction that rolled back")
	}
	if got := f.positions(t); len(got) != 2 || got[0] != 1 || got[1] != 2 {
		t.Errorf("positions %v, want the [1 2] that were there before the rollback", got)
	}
	if n := f.count(t, `SELECT count(*)::int FROM quizzes WHERE id = $1 AND status = 'in_progress'`, f.quizID); n != 1 {
		t.Error("the session was concluded by a transaction that rolled back")
	}
	if n := f.count(t, `SELECT count(*)::int FROM quiz_preparations
		WHERE id = $1 AND status = 'running'`, f.preparationID); n != 1 {
		t.Error("the preparation failed by a transaction that rolled back")
	}
	if n := f.count(t, `SELECT count(*)::int FROM river_job WHERE kind = 'document.delete_object'`); n != 0 {
		t.Errorf("%d removal jobs after the rollback, want 0", n)
	}
}

// refusingQueue is the real transaction with an enqueue that refuses, which is how the
// test reaches the one failure that happens after every row of the deletion is written.
type refusingQueue struct{ app.UnitOfWork }

type refusingTx struct{ app.Tx }

type refusingJobs struct{}

var errQueueRefused = errors.New("the queue refused the job")

func (refusingJobs) Enqueue(context.Context, app.Job) error { return errQueueRefused }

func (t refusingTx) Jobs() app.Jobs { return refusingJobs{} }

func (u refusingQueue) Do(ctx context.Context, fn func(context.Context, app.Tx) error) error {
	return u.UnitOfWork.Do(ctx, func(ctx context.Context, tx app.Tx) error {
		return fn(ctx, refusingTx{tx})
	})
}
