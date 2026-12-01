package quiz_test

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
	"uuid"

	"github.com/MarcosVOS/ia-study/api/internal/adapters/out/postgres"
	"github.com/MarcosVOS/ia-study/api/internal/app"
	appdocument "github.com/MarcosVOS/ia-study/api/internal/app/document"
	appquiz "github.com/MarcosVOS/ia-study/api/internal/app/quiz"
	domain "github.com/MarcosVOS/ia-study/api/internal/domain/quiz"
)

// Generating the questions of a preparation against a real PostgreSQL, with the fake
// generator ADR-0017 requires: the AI is never called in a test, and the fake answers
// fixed questions, invalid ones and failures, which is how the validation, the retries
// and the `failed` state are reached.

// fake is the QuestionGenerator of the tests. Each call appends its request, so what the
// worker asked for is asserted and not assumed.
type fake struct {
	mu sync.Mutex
	// calls is every request the worker made, in the order they completed.
	calls []app.GenerationRequest
	// answer builds the questions of one call; nil answers Count well-formed ones.
	answer func(req app.GenerationRequest) ([]domain.Question, domain.Usage, error)
	model  string
}

func (f *fake) Model() string {
	if f.model == "" {
		return "fake-model"
	}
	return f.model
}

func (f *fake) Generate(_ context.Context, req app.GenerationRequest) (app.GenerationResult, error) {
	f.mu.Lock()
	f.calls = append(f.calls, req)
	answer := f.answer
	f.mu.Unlock()
	if answer == nil {
		answer = wellFormed
	}
	questions, usage, err := answer(req)
	if err != nil {
		return app.GenerationResult{}, err
	}
	if !usage.Spent() {
		usage = domain.Usage{Model: f.Model(), InputTokens: 100, OutputTokens: 200, CostUSD: 0.0012}
	}
	return app.GenerationResult{Questions: questions, Usage: usage}, nil
}

func (f *fake) requests(t *testing.T) []app.GenerationRequest {
	t.Helper()
	f.mu.Lock()
	defer f.mu.Unlock()
	return slices.Clone(f.calls)
}

// wellFormed answers Count questions that pass validation, each citing page 1.
func wellFormed(req app.GenerationRequest) ([]domain.Question, domain.Usage, error) {
	out := make([]domain.Question, 0, req.Count)
	for i := 0; i < req.Count; i++ {
		out = append(out, question(fmt.Sprintf("gerada %s %d", req.Material.Name, i), 1))
	}
	return out, domain.Usage{}, nil
}

// question is one well-formed generated question: four labelled options and one key.
func question(statement string, page int) domain.Question {
	q := domain.Question{
		Statement: statement, Explanation: "porque sim.", CitedPageNumber: page,
	}
	for i, label := range domain.OptionLabels {
		q.Options = append(q.Options, domain.Option{Label: label, Text: "alternativa " + label, IsAnswerKey: i == 0})
	}
	return q
}

// brokenDelete is the real transaction with a removal of the preparation that refuses,
// which is how the test reaches the failure that happens after the session's rows are
// already written.
type brokenDelete struct{ app.UnitOfWork }

type brokenDeleteTx struct{ app.Tx }

type brokenDeleteQuizzes struct{ app.Quizzes }

var errDeleteRefused = errors.New("the removal of the preparation refused")

func (brokenDeleteQuizzes) DeletePreparation(context.Context, uuid.UUID) (bool, error) {
	return false, errDeleteRefused
}

func (t brokenDeleteTx) Quizzes() app.Quizzes { return brokenDeleteQuizzes{t.Tx.Quizzes()} }

func (u brokenDelete) Do(ctx context.Context, fn func(context.Context, app.Tx) error) error {
	return u.UnitOfWork.Do(ctx, func(ctx context.Context, tx app.Tx) error {
		return fn(ctx, brokenDeleteTx{tx})
	})
}

// worker is the env with a service that also generates, through the fake.
func (e *env) worker(t *testing.T, f *fake) *appquiz.Service {
	t.Helper()
	uow, err := postgres.NewUnitOfWork(e.pool, postgres.Constraints)
	if err != nil {
		t.Fatal(err)
	}
	return appquiz.NewWorker(uow, f)
}

// prepare writes a running preparation over the given PDFs and answers its id.
func (e *env) prepare(t *testing.T, requested int, documentIDs ...uuid.UUID) uuid.UUID {
	t.Helper()
	id := uuid.NewV7()
	e.exec(t, `INSERT INTO quiz_preparations (id, subject_id, requested_count) VALUES ($1, $2, $3)`,
		id, e.subjectID, requested)
	for _, doc := range documentIDs {
		e.exec(t, `INSERT INTO quiz_preparation_documents (quiz_preparation_id, document_id) VALUES ($1, $2)`,
			id, doc)
	}
	return id
}

// addDocument writes one more ready PDF of the subject with pages of text, and answers
// its id.
func (e *env) addDocument(t *testing.T, name string, pages int) uuid.UUID {
	t.Helper()
	id := uuid.NewV7()
	e.exec(t, `INSERT INTO documents (id, subject_id, name, status, page_count) VALUES ($1, $2, $3, 'ready', $4)`,
		id, e.subjectID, name, pages)
	for n := 1; n <= pages; n++ {
		e.exec(t, `INSERT INTO pages (id, document_id, number, text) VALUES (gen_random_uuid(), $1, $2, $3)`,
			id, n, fmt.Sprintf("texto da página %d de %s", n, name))
	}
	return id
}

// seedUnseen writes n questions of a PDF that no session holds, which a preparation may
// reuse, and answers their ids in the order they were written.
func (e *env) seedUnseen(t *testing.T, doc uuid.UUID, n int) []uuid.UUID {
	t.Helper()
	out := make([]uuid.UUID, 0, n)
	for i := 0; i < n; i++ {
		id := uuid.NewV7()
		e.exec(t, `INSERT INTO questions (id, document_id, statement, explanation, cited_page_number, created_at)
			VALUES ($1, $2, $3, 'explicação', 1, now() + make_interval(secs => $4))`,
			id, doc, fmt.Sprintf("inédita %d", i), i)
		for j, label := range domain.OptionLabels {
			e.exec(t, `INSERT INTO options (id, question_id, label, text, is_answer_key)
				VALUES (gen_random_uuid(), $1, $2, 'alternativa', $3)`, id, label, j == 0)
		}
		out = append(out, id)
	}
	return out
}

// sessionQuestions answers the question ids of the subject's session in progress, by
// position.
func (e *env) sessionQuestions(t *testing.T) []uuid.UUID {
	t.Helper()
	rows, err := e.pool.Query(context.Background(), `SELECT qq.question_id FROM quiz_questions qq
		JOIN quizzes z ON z.id = qq.quiz_id
		WHERE z.subject_id = $1 AND z.status = 'in_progress' ORDER BY qq.position`, e.subjectID)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var out []uuid.UUID
	for rows.Next() {
		var id uuid.UUID
		if err := rows.Scan(&id); err != nil {
			t.Fatal(err)
		}
		out = append(out, id)
	}
	return out
}

func (e *env) preparationStatus(t *testing.T, id uuid.UUID) string {
	t.Helper()
	var status string
	err := e.pool.QueryRow(context.Background(),
		`SELECT status FROM quiz_preparations WHERE id = $1`, id).Scan(&status)
	if err != nil {
		return "gone"
	}
	return status
}

func TestRun(t *testing.T) {
	t.Run("reuses_without_generating", func(t *testing.T) {
		e := newEnv(t)
		// Twelve unseen questions and ten asked for: the provider is not called at all.
		reusable := e.seedUnseen(t, e.docID, 12)
		f := &fake{}
		prep := e.prepare(t, 10, e.docID)

		out, err := e.worker(t, f).Run(context.Background(), prep, false)
		if err != nil {
			t.Fatalf("run: %v", err)
		}
		if out.Result != appquiz.Created {
			t.Errorf("result %q, want created", out.Result)
		}
		if calls := f.requests(t); len(calls) != 0 {
			t.Errorf("%d provider calls, want none: the PDFs already had enough questions", len(calls))
		}
		got := e.sessionQuestions(t)
		if len(got) != 10 {
			t.Fatalf("session questions: %d, want 10", len(got))
		}
		// The oldest first, which is what makes the reuse the same on every run.
		if !slices.Equal(got, reusable[:10]) {
			t.Errorf("the session reused %v, want the ten oldest %v", got, reusable[:10])
		}
		// A session made of reused questions alone called no provider and so carries no
		// usage (door 4).
		if n := e.count(t, `SELECT count(*) FROM quizzes WHERE subject_id = $1 AND ai_model IS NULL`,
			e.subjectID); n != 1 {
			t.Errorf("sessions with no AI usage: %d, want the one that reused everything", n)
		}
		if s := e.preparationStatus(t, prep); s != "gone" {
			t.Errorf("the preparation is %q, want it deleted with the session it produced", s)
		}
	})

	t.Run("reuses_the_oldest_first", func(t *testing.T) {
		e := newEnv(t)
		reusable := e.seedUnseen(t, e.docID, 8)
		f := &fake{}
		prep := e.prepare(t, 5, e.docID)
		if _, err := e.worker(t, f).Run(context.Background(), prep, false); err != nil {
			t.Fatalf("run: %v", err)
		}
		if got := e.sessionQuestions(t); !slices.Equal(got, reusable[:5]) {
			t.Errorf("the session holds %v, want the five oldest %v", got, reusable[:5])
		}
	})

	t.Run("asks_only_for_the_difference", func(t *testing.T) {
		e := newEnv(t)
		e.seedUnseen(t, e.docID, 4)
		f := &fake{}
		prep := e.prepare(t, 10, e.docID)

		if _, err := e.worker(t, f).Run(context.Background(), prep, false); err != nil {
			t.Fatalf("run: %v", err)
		}
		calls := f.requests(t)
		if len(calls) != 1 {
			t.Fatalf("%d provider calls, want 1 for the one chosen PDF", len(calls))
		}
		if calls[0].Count != 6 {
			t.Errorf("asked for %d questions, want the 6 that were missing", calls[0].Count)
		}
		// The statements the PDF already has travel with the call, so the provider does
		// not write a question the student has seen (RF-21).
		if len(calls[0].ExistingStatements) != 4 {
			t.Errorf("sent %d existing statements, want the 4 the PDF has", len(calls[0].ExistingStatements))
		}
		if !slices.Contains(calls[0].ExistingStatements, "inédita 0") {
			t.Errorf("existing statements %v, want the ones already written", calls[0].ExistingStatements)
		}
		if n := len(e.sessionQuestions(t)); n != 10 {
			t.Errorf("session questions: %d, want 4 reused and 6 generated", n)
		}
	})

	t.Run("fewer_than_asked", func(t *testing.T) {
		e := newEnv(t)
		f := &fake{answer: func(req app.GenerationRequest) ([]domain.Question, domain.Usage, error) {
			// The material yields four and no more, whatever was asked for.
			return []domain.Question{
				question("a", 1), question("b", 1), question("c", 1), question("d", 1),
			}, domain.Usage{}, nil
		}}
		prep := e.prepare(t, 10, e.docID)

		out, err := e.worker(t, f).Run(context.Background(), prep, false)
		if err != nil {
			t.Fatalf("run: %v", err)
		}
		if out.Result != appquiz.Created {
			t.Errorf("result %q, want created", out.Result)
		}
		if n := len(e.sessionQuestions(t)); n != 4 {
			t.Errorf("session questions: %d, want the 4 the material yielded", n)
		}
		// The count the student asked for is kept, which is what T-08 compares against
		// to say the session has fewer (RF-23).
		if n := e.count(t, `SELECT count(*) FROM quizzes WHERE subject_id = $1 AND requested_count = 10`,
			e.subjectID); n != 1 {
			t.Errorf("sessions with requested_count 10: %d, want 1", n)
		}
	})

	t.Run("exhausted", func(t *testing.T) {
		e := newEnv(t)
		f := &fake{answer: func(app.GenerationRequest) ([]domain.Question, domain.Usage, error) {
			return nil, domain.Usage{}, nil
		}}
		prep := e.prepare(t, 5, e.docID)

		out, err := e.worker(t, f).Run(context.Background(), prep, false)
		if err != nil {
			t.Fatalf("run: %v", err)
		}
		if out.Result != appquiz.Exhausted {
			t.Errorf("result %q, want exhausted", out.Result)
		}
		if s := e.preparationStatus(t, prep); s != "exhausted" {
			t.Errorf("the preparation is %q, want exhausted", s)
		}
		if n := e.count(t, `SELECT count(*) FROM quizzes WHERE subject_id = $1`, e.subjectID); n != 0 {
			t.Errorf("sessions created: %d, want 0", n)
		}
	})

	t.Run("positions_are_dense", func(t *testing.T) {
		e := newEnv(t)
		e.seedUnseen(t, e.docID, 2)
		f := &fake{}
		prep := e.prepare(t, 5, e.docID)
		if _, err := e.worker(t, f).Run(context.Background(), prep, false); err != nil {
			t.Fatalf("run: %v", err)
		}
		positions := e.query(t, `SELECT qq.position FROM quiz_questions qq JOIN quizzes z ON z.id = qq.quiz_id
			WHERE z.subject_id = $1 ORDER BY qq.position`, e.subjectID)
		if !slices.Equal(positions, []int{1, 2, 3, 4, 5}) {
			t.Errorf("positions %v, want 1 to 5 with no gap and no repetition", positions)
		}
	})

	t.Run("records_the_ai_usage", func(t *testing.T) {
		e := newEnv(t)
		f := &fake{model: "claude-haiku-5-5"}
		prep := e.prepare(t, 5, e.docID)
		if _, err := e.worker(t, f).Run(context.Background(), prep, false); err != nil {
			t.Fatalf("run: %v", err)
		}
		var model string
		var in, out int
		var cost float64
		err := e.pool.QueryRow(context.Background(),
			`SELECT ai_model, ai_input_tokens, ai_output_tokens, ai_cost_usd FROM quizzes WHERE subject_id = $1`,
			e.subjectID).Scan(&model, &in, &out, &cost)
		if err != nil {
			t.Fatal(err)
		}
		if model != "claude-haiku-5-5" || in != 100 || out != 200 || cost != 0.0012 {
			t.Errorf("usage %s %d/%d $%v, want the model that answered and what it spent", model, in, out, cost)
		}
	})

	t.Run("records_the_fallback_model", func(t *testing.T) {
		e := newEnv(t)
		// The composite answers with the fallback's model when the primary could not.
		f := &fake{answer: func(req app.GenerationRequest) ([]domain.Question, domain.Usage, error) {
			q, _, _ := wellFormed(req)
			return q, domain.Usage{Model: "gpt-6.2-sol", InputTokens: 7, OutputTokens: 9, CostUSD: 0.5}, nil
		}}
		prep := e.prepare(t, 5, e.docID)
		if _, err := e.worker(t, f).Run(context.Background(), prep, false); err != nil {
			t.Fatalf("run: %v", err)
		}
		var model string
		if err := e.pool.QueryRow(context.Background(),
			`SELECT ai_model FROM quizzes WHERE subject_id = $1`, e.subjectID).Scan(&model); err != nil {
			t.Fatal(err)
		}
		if model != "gpt-6.2-sol" {
			t.Errorf("ai_model = %q, want the fallback that answered", model)
		}
	})

	t.Run("both_providers_fail", func(t *testing.T) {
		e := newEnv(t)
		refused := errors.New("the provider refused")
		f := &fake{answer: func(app.GenerationRequest) ([]domain.Question, domain.Usage, error) {
			return nil, domain.Usage{}, refused
		}}
		prep := e.prepare(t, 5, e.docID)
		svc := e.worker(t, f)

		// The attempts of ADR-0008 are not spent yet: the job fails and River retries.
		if _, err := svc.Run(context.Background(), prep, false); err == nil {
			t.Fatal("run answered no error, want the failure to go back to the queue")
		}
		if s := e.preparationStatus(t, prep); s != "running" {
			t.Errorf("the preparation is %q after an attempt that is not the last, want running", s)
		}
		// The last attempt: the student reads the failure instead of waiting for ever.
		out, err := svc.Run(context.Background(), prep, true)
		if err != nil {
			t.Fatalf("run on the last attempt: %v", err)
		}
		if out.Result != appquiz.Failed {
			t.Errorf("result %q, want failed", out.Result)
		}
		if s := e.preparationStatus(t, prep); s != "failed" {
			t.Errorf("the preparation is %q, want failed", s)
		}
		if n := e.count(t, `SELECT count(*) FROM quizzes WHERE subject_id = $1`, e.subjectID); n != 0 {
			t.Errorf("sessions created: %d, want 0 (RF-24)", n)
		}
	})

	t.Run("creates_the_session_in_one_transaction", func(t *testing.T) {
		e := newEnv(t)
		e.seedUnseen(t, e.docID, 2)
		f := &fake{}
		prep := e.prepare(t, 5, e.docID)
		if _, err := e.worker(t, f).Run(context.Background(), prep, false); err != nil {
			t.Fatalf("run: %v", err)
		}
		// One commit left all of it: the session, its five questions, the three that were
		// generated with their options, and no preparation (invariant 9).
		if n := e.count(t, `SELECT count(*) FROM quizzes WHERE subject_id = $1 AND kind = 'new'`,
			e.subjectID); n != 1 {
			t.Errorf("sessions: %d, want 1", n)
		}
		if n := len(e.sessionQuestions(t)); n != 5 {
			t.Errorf("session questions: %d, want 5", n)
		}
		if n := e.count(t, `SELECT count(*) FROM options o JOIN questions q ON q.id = o.question_id
			WHERE q.document_id = $1`, e.docID); n != 5*len(domain.OptionLabels) {
			t.Errorf("options: %d, want four per question", n)
		}
		if s := e.preparationStatus(t, prep); s != "gone" {
			t.Errorf("the preparation is %q, want it deleted by the same transaction", s)
		}
	})

	t.Run("a_failed_write_leaves_the_preparation_running", func(t *testing.T) {
		e := newEnv(t)
		f := &fake{}
		prep := e.prepare(t, 5, e.docID)
		// The removal of the preparation is the last write of the transaction, so its
		// refusal is the case where the session and its questions are already there.
		svc := appquiz.NewWorker(brokenDelete{e.uow}, f)

		if _, err := svc.Run(context.Background(), prep, false); !errors.Is(err, errDeleteRefused) {
			t.Fatalf("run with a delete that refuses: %v, want the refusal", err)
		}
		if n := e.count(t, `SELECT count(*) FROM quizzes WHERE subject_id = $1`, e.subjectID); n != 0 {
			t.Errorf("sessions left: %d, want 0 - a session never exists half-written", n)
		}
		if n := e.count(t, `SELECT count(*) FROM questions WHERE document_id = $1`, e.docID); n != 0 {
			t.Errorf("questions left: %d, want 0", n)
		}
		if s := e.preparationStatus(t, prep); s != "running" {
			t.Errorf("the preparation is %q, want it still running so the job can be retried", s)
		}
	})

	t.Run("preparation_gone", func(t *testing.T) {
		e := newEnv(t)
		f := &fake{}
		prep := e.prepare(t, 5, e.docID)
		e.exec(t, `DELETE FROM quiz_preparations WHERE id = $1`, prep)

		out, err := e.worker(t, f).Run(context.Background(), prep, false)
		if err != nil {
			t.Fatalf("run: %v", err)
		}
		if out.Result != "" {
			t.Errorf("result %q, want none: there was nothing to do", out.Result)
		}
		if len(f.requests(t)) != 0 {
			t.Error("the provider was called for a preparation that no longer exists")
		}
		if n := e.count(t, `SELECT count(*) FROM quizzes WHERE subject_id = $1`, e.subjectID); n != 0 {
			t.Errorf("sessions created: %d, want 0", n)
		}
	})

	t.Run("preparation_not_running", func(t *testing.T) {
		e := newEnv(t)
		f := &fake{}
		prep := e.prepare(t, 5, e.docID)
		e.exec(t, `UPDATE quiz_preparations SET status = 'failed' WHERE id = $1`, prep)

		out, err := e.worker(t, f).Run(context.Background(), prep, false)
		if err != nil {
			t.Fatalf("run: %v", err)
		}
		if out.Result != "" {
			t.Errorf("result %q, want none", out.Result)
		}
		if len(f.requests(t)) != 0 {
			t.Error("the provider was called for a preparation that had already ended")
		}
	})

	t.Run("a_chosen_pdf_was_deleted", func(t *testing.T) {
		e := newEnv(t)
		second := e.addDocument(t, "aula-02.pdf", 2)
		f := &fake{}
		prep := e.prepare(t, 10, e.docID, second)
		// The second PDF goes while the provider is answering: its questions go with it,
		// and the session is made of what the PDFs that remain yielded (US-12).
		f.answer = func(req app.GenerationRequest) ([]domain.Question, domain.Usage, error) {
			if req.Material.DocumentID == second {
				e.exec(t, `DELETE FROM documents WHERE id = $1`, second)
			}
			return wellFormed(req)
		}

		out, err := e.worker(t, f).Run(context.Background(), prep, false)
		if err != nil {
			t.Fatalf("run: %v", err)
		}
		if out.Result != appquiz.Created {
			t.Fatalf("result %q, want created", out.Result)
		}
		left := e.count(t, `SELECT count(*) FROM questions WHERE document_id = $1`, second)
		if left != 0 {
			t.Errorf("questions of the deleted PDF: %d, want none", left)
		}
		// Every question of the session belongs to the PDF that is still chosen.
		if n := e.count(t, `SELECT count(*) FROM quiz_questions qq JOIN questions q ON q.id = qq.question_id
			WHERE q.document_id <> $1`, e.docID); n != 0 {
			t.Errorf("session questions of another PDF: %d, want 0", n)
		}
		if n := len(e.sessionQuestions(t)); n == 0 {
			t.Error("the session was created with no question")
		}
	})

	// C23 of item 0021: the last chosen PDF goes while the provider is answering, this
	// time through the use case that deletes a PDF and not with SQL. That transaction
	// leaves the preparation failed, so the one that writes the result finds nothing
	// running and writes no session (US-12, invariant 9).
	t.Run("the_only_chosen_pdf_was_deleted", func(t *testing.T) {
		e := newEnv(t)
		f := &fake{}
		prep := e.prepare(t, 5, e.docID)
		// Delete never reads the object store: the object leaves in the job the same
		// transaction enqueues (item 0013 door 2), so this service needs none.
		documents := appdocument.New(e.uow, nil, nil)
		f.answer = func(req app.GenerationRequest) ([]domain.Question, domain.Usage, error) {
			if err := documents.Delete(context.Background(), e.userID, e.docID); err != nil {
				t.Errorf("deleting the PDF while the provider answers: %v", err)
			}
			return wellFormed(req)
		}

		if _, err := e.worker(t, f).Run(context.Background(), prep, false); err != nil {
			t.Fatalf("run: %v", err)
		}
		// The metric label this path reports is item 0017's and is not asserted here:
		// what C23 claims is that no session is written and the preparation stays as
		// the deletion left it.
		if n := e.count(t, `SELECT count(*) FROM quizzes WHERE subject_id = $1`, e.subjectID); n != 0 {
			t.Errorf("sessions written: %d, want none - there was no material left", n)
		}
		if n := e.count(t, `SELECT count(*) FROM quiz_preparations
			WHERE id = $1 AND status = 'failed'`, prep); n != 1 {
			t.Error("the preparation is not failed, which is what tells the student the generation ended")
		}
		if n := e.count(t, `SELECT count(*) FROM quiz_preparation_documents
			WHERE quiz_preparation_id = $1`, prep); n != 0 {
			t.Error("the deleted PDF is still among the chosen ones")
		}
	})

	t.Run("holds_no_transaction_while_generating", func(t *testing.T) {
		e := newEnv(t)
		f := &fake{}
		prep := e.prepare(t, 5, e.docID)
		// While the provider answers, a second connection reads and writes the subject's
		// rows. A transaction left open around the call would block both (ADR-0008
		// rule 2).
		f.answer = func(req app.GenerationRequest) ([]domain.Question, domain.Usage, error) {
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()
			if _, err := e.pool.Exec(ctx,
				`UPDATE subjects SET name = 'renomeada durante a geração' WHERE id = $1`, e.subjectID); err != nil {
				return nil, domain.Usage{}, fmt.Errorf("the subject's row was held during the call: %w", err)
			}
			var status string
			if err := e.pool.QueryRow(ctx,
				`SELECT status FROM quiz_preparations WHERE id = $1`, prep).Scan(&status); err != nil {
				return nil, domain.Usage{}, fmt.Errorf("the preparation's row was held during the call: %w", err)
			}
			return wellFormed(req)
		}

		if _, err := e.worker(t, f).Run(context.Background(), prep, false); err != nil {
			t.Fatalf("run: %v", err)
		}
	})

	t.Run("notifies_each_ending", func(t *testing.T) {
		// Every ending reaches the channel of ADR-0018, and the payload names the
		// subject whose screens have to read again.
		for _, c := range []struct {
			name   string
			answer func(app.GenerationRequest) ([]domain.Question, domain.Usage, error)
			last   bool
		}{
			{"created", nil, false},
			{"exhausted", func(app.GenerationRequest) ([]domain.Question, domain.Usage, error) {
				return nil, domain.Usage{}, nil
			}, false},
			{"failed", func(app.GenerationRequest) ([]domain.Question, domain.Usage, error) {
				return nil, domain.Usage{}, errors.New("refused")
			}, true},
		} {
			t.Run(c.name, func(t *testing.T) {
				e := newEnv(t)
				conn, err := e.pool.Acquire(context.Background())
				if err != nil {
					t.Fatal(err)
				}
				defer conn.Release()
				if _, err := conn.Exec(context.Background(), `LISTEN events`); err != nil {
					t.Fatal(err)
				}
				prep := e.prepare(t, 5, e.docID)

				if _, err := e.worker(t, &fake{answer: c.answer}).Run(context.Background(), prep, c.last); err != nil {
					t.Fatalf("run: %v", err)
				}

				ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
				defer cancel()
				n, err := conn.Conn().WaitForNotification(ctx)
				if err != nil {
					t.Fatalf("no notification after the preparation ended as %s: %v", c.name, err)
				}
				if !strings.Contains(n.Payload, "quiz_preparation.updated") ||
					!strings.Contains(n.Payload, e.subjectID.String()) {
					t.Errorf("payload %s, want the event name and the subject", n.Payload)
				}
			})
		}
	})
}

func TestValidate(t *testing.T) {
	// The six rejections of invariants 5 and 6, each reachable only by the guard it
	// names, plus the well-formed question that is kept.
	for _, c := range []struct {
		name string
		q    domain.Question
		want bool
	}{
		{"well formed", question("boa", 1), true},
		{"the last page", question("boa", 3), true},
		{"three options", drop(question("tres", 1), 3), false},
		{"five options", add(question("cinco", 1)), false},
		{"no answer key", keys(question("sem gabarito", 1), 0), false},
		{"two answer keys", keys(question("dois gabaritos", 1), 2), false},
		{"a blank explanation", blank(question("sem explicação", 1)), false},
		{"a blank statement", (domain.Question{
			Statement: "  ", Explanation: "e", CitedPageNumber: 1,
			Options: question("x", 1).Options,
		}), false},
		{"a page the PDF does not have", question("página 4", 4), false},
		{"page zero", question("página 0", 0), false},
		{"a repeated label", relabel(question("rotulo repetido", 1)), false},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := domain.Usable(c.q, 3); got != c.want {
				t.Errorf("Usable = %v, want %v", got, c.want)
			}
		})
	}
}

func drop(q domain.Question, n int) domain.Question {
	q.Options = q.Options[:n]
	return q
}

func add(q domain.Question) domain.Question {
	q.Options = append(slices.Clone(q.Options), domain.Option{Label: "A", Text: "quinta"})
	return q
}

// keys leaves exactly n options marked as the answer key.
func keys(q domain.Question, n int) domain.Question {
	q.Options = slices.Clone(q.Options)
	for i := range q.Options {
		q.Options[i].IsAnswerKey = i < n
	}
	return q
}

func blank(q domain.Question) domain.Question {
	q.Explanation = "   "
	return q
}

// relabel repeats a label, which is the case only the label check can refuse: the count
// is still four and the key is still one.
func relabel(q domain.Question) domain.Question {
	q.Options = slices.Clone(q.Options)
	q.Options[3].Label = q.Options[0].Label
	return q
}

func TestDeadlines(t *testing.T) {
	// Door 6: the ceiling RNF-03 gives each requested count, and a count with no entry
	// is refused instead of falling back to a default nobody arbitrated.
	for _, c := range []struct {
		count int
		want  time.Duration
	}{
		{5, 30 * time.Second},
		{10, 60 * time.Second},
		{20, 120 * time.Second},
	} {
		got, err := appquiz.Deadline(c.count)
		if err != nil || got != c.want {
			t.Errorf("Deadline(%d) = %v, %v, want %v", c.count, got, err, c.want)
		}
	}
	for _, count := range []int{0, 1, 7, 15, 21} {
		if _, err := appquiz.Deadline(count); err == nil {
			t.Errorf("Deadline(%d) answered no error, want the refusal", count)
		}
	}
}

func TestGenerationInput(t *testing.T) {
	t.Run("one_call_per_document", func(t *testing.T) {
		e := newEnv(t)
		second := e.addDocument(t, "aula-02.pdf", 2)
		third := e.addDocument(t, "aula-03.pdf", 2)
		f := &fake{}
		prep := e.prepare(t, 10, e.docID, second, third)

		if _, err := e.worker(t, f).Run(context.Background(), prep, false); err != nil {
			t.Fatalf("run: %v", err)
		}
		calls := f.requests(t)
		if len(calls) != 3 {
			t.Fatalf("%d provider calls, want one per chosen PDF (door 7)", len(calls))
		}
		// Each call carries exactly one PDF, so the page a question cites belongs to a
		// known PDF, and the ten missing questions are split between them.
		seen := map[uuid.UUID]bool{}
		asked := 0
		for _, call := range calls {
			if call.Material.DocumentID == uuid.Nil() {
				t.Error("a call carries no PDF")
			}
			if seen[call.Material.DocumentID] {
				t.Errorf("the PDF %s was asked for twice", call.Material.DocumentID)
			}
			seen[call.Material.DocumentID] = true
			asked += call.Count
			if call.Deadline != 60*time.Second {
				t.Errorf("deadline %v, want the 60 s of 10 questions", call.Deadline)
			}
		}
		if asked != 10 {
			t.Errorf("the calls asked for %d questions in total, want the 10 that were missing", asked)
		}
	})

	t.Run("every_document_contributes", func(t *testing.T) {
		e := newEnv(t)
		second := e.addDocument(t, "aula-02.pdf", 2)
		third := e.addDocument(t, "aula-03.pdf", 2)
		f := &fake{}
		prep := e.prepare(t, 10, e.docID, second, third)

		if _, err := e.worker(t, f).Run(context.Background(), prep, false); err != nil {
			t.Fatalf("run: %v", err)
		}
		for _, call := range f.requests(t) {
			if len(call.Material.Pages) == 0 {
				t.Errorf("the call for %s carries no page", call.Material.Name)
			}
			for _, page := range call.Material.Pages {
				if page.Text == "" {
					t.Errorf("the call for %s carries a page with no text", call.Material.Name)
				}
			}
		}
	})

	t.Run("cuts_at_the_budget", func(t *testing.T) {
		e := newEnv(t)
		// Two PDFs whose pages together are far past the budget: what is sent is cut,
		// and both still contribute, because the pages are taken in turn (AC 12).
		big := e.bigDocument(t, "apostila-01.pdf", 6, appquiz.MaterialBudget/4)
		other := e.bigDocument(t, "apostila-02.pdf", 6, appquiz.MaterialBudget/4)
		f := &fake{}
		prep := e.prepare(t, 10, big, other)

		if _, err := e.worker(t, f).Run(context.Background(), prep, false); err != nil {
			t.Fatalf("run: %v", err)
		}
		calls := f.requests(t)
		sent, perDocument := 0, map[uuid.UUID]int{}
		for _, call := range calls {
			for _, page := range call.Material.Pages {
				sent += len(page.Text)
				perDocument[call.Material.DocumentID] += len(page.Text)
			}
		}
		if sent > appquiz.MaterialBudget {
			t.Errorf("sent %d characters, want at most the budget of %d", sent, appquiz.MaterialBudget)
		}
		if sent == 0 {
			t.Fatal("nothing was sent")
		}
		if len(perDocument) != 2 {
			t.Errorf("%d PDFs contributed, want both", len(perDocument))
		}
	})
}
