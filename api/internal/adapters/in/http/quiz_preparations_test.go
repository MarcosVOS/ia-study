package http

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"
)

// The two routes of item 0017: starting a preparation over the chosen PDFs (US-13) and
// closing the notice one that ended left on the subject (RF-22, RF-23).

// markReady leaves an uploaded PDF as a ready PDF of pageCount pages, which is what the
// worker does in the real environment. The routes of this package never extract text
// (ADR-0017), so the state a session needs is written here.
func (h accountHarness) markReady(t *testing.T, documentID string, pageCount int) {
	t.Helper()
	if _, err := h.pool.Exec(context.Background(),
		`UPDATE documents SET status = 'ready', page_count = $2 WHERE id = $1`, documentID, pageCount); err != nil {
		t.Fatal(err)
	}
	for n := 1; n <= pageCount; n++ {
		if _, err := h.pool.Exec(context.Background(),
			`INSERT INTO pages (id, document_id, number, text) VALUES (gen_random_uuid(), $1, $2, 'texto da página')`,
			documentID, n); err != nil {
			t.Fatal(err)
		}
	}
}

// readySubject leaves one subject of the student with one ready PDF, and answers both
// ids. Each case of these tests takes its own, because a subject holds one preparation.
func (h accountHarness) readySubject(t *testing.T, token, name string) (subjectID, documentID string) {
	t.Helper()
	subjectID = h.createSubject(t, token, name)
	doc := checkDocumentBody(t, name+" PDF", h.upload(t, token, subjectID, "aula-01.pdf", pdf(3)))
	h.markReady(t, doc.ID, 3)
	return subjectID, doc.ID
}

// insertQuizPreparation writes a preparation of a subject directly, for the states the
// worker reaches and these tests have to start from.
func (h accountHarness) insertQuizPreparation(t *testing.T, subjectID, status string, requestedCount int) string {
	t.Helper()
	var id string
	err := h.pool.QueryRow(context.Background(),
		`INSERT INTO quiz_preparations (id, subject_id, status, requested_count)
		 VALUES (gen_random_uuid(), $1, $2, $3) RETURNING id::text`,
		subjectID, status, requestedCount).Scan(&id)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

// insertQuizInProgress writes a session in progress of a subject, which only the worker
// creates in the real environment (item 0017 S2).
func (h accountHarness) insertQuizInProgress(t *testing.T, subjectID string) string {
	t.Helper()
	var id string
	err := h.pool.QueryRow(context.Background(),
		`INSERT INTO quizzes (id, subject_id, kind, requested_count) VALUES (gen_random_uuid(), $1, 'new', 10)
		 RETURNING id::text`, subjectID).Scan(&id)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func preparationBody(requestedCount int, documentIDs ...string) string {
	quoted := make([]string, len(documentIDs))
	for i, id := range documentIDs {
		quoted[i] = `"` + id + `"`
	}
	return fmt.Sprintf(`{"document_ids":[%s],"requested_count":%d}`,
		strings.Join(quoted, ","), requestedCount)
}

// checkPreparationBody reads the preparation the route answered and fails unless it
// carries what the contract declares.
func checkPreparationBody(t *testing.T, label string, r response, status string, requestedCount int, documentIDs ...string) QuizPreparation {
	t.Helper()
	var got QuizPreparation
	if err := json.Unmarshal(r.body, &got); err != nil {
		t.Fatalf("%s: body %s: %v", label, r.body, err)
	}
	if string(got.Status) != status {
		t.Errorf("%s: status %q, want %q", label, got.Status, status)
	}
	if int(got.RequestedCount) != requestedCount {
		t.Errorf("%s: requested_count %d, want %d", label, got.RequestedCount, requestedCount)
	}
	if got.Id.String() == "" {
		t.Errorf("%s: no id", label)
	}
	want := make(map[string]bool, len(documentIDs))
	for _, id := range documentIDs {
		want[id] = true
	}
	if len(got.DocumentIds) != len(want) {
		t.Fatalf("%s: document_ids %v, want the %d chosen", label, got.DocumentIds, len(want))
	}
	for _, id := range got.DocumentIds {
		if !want[id.String()] {
			t.Errorf("%s: document_ids carries %s, which was not chosen", label, id)
		}
	}
	return got
}

// checkPreparationFields fails unless the 422 reports exactly the fields wanted, which is
// what tells T-07 which control to point at.
func checkPreparationFields(t *testing.T, label string, r response, want ...FieldError) {
	t.Helper()
	if r.problem.Errors == nil || !slices.Equal(*r.problem.Errors, want) {
		t.Errorf("%s: errors %v, want %v", label, r.problem.Errors, want)
	}
}

func TestCreateQuizPreparation(t *testing.T) {
	h := newAccountHarness(t, false)
	_, ana := h.signUp(t, "ana@x.com", subjectPassword)
	_, bob := h.signUp(t, "bob@x.com", subjectPassword)

	t.Run("accepted", func(t *testing.T) {
		subjectID, first := h.readySubject(t, ana, "Gestão e Qualidade de Software")
		second := checkDocumentBody(t, "second PDF", h.upload(t, ana, subjectID, "aula-02.pdf", pdf(2)))
		h.markReady(t, second.ID, 2)

		r := h.send(t, "POST", "/api/subjects/"+subjectID+"/quiz_preparations",
			preparationBody(10, first, second.ID), ana, nil)
		if r.code != 202 {
			t.Fatalf("status %d body %s, want 202", r.code, r.body)
		}
		got := checkPreparationBody(t, "accepted", r, "running", 10, first, second.ID)

		// The row, its two chosen PDFs and the job are written by the same transaction
		// (ADR-0008 rule 1): a preparation running with no job would block the subject.
		if n := h.count(t, `SELECT count(*) FROM quiz_preparations WHERE subject_id = $1 AND status = 'running'`,
			subjectID); n != 1 {
			t.Errorf("running preparations of the subject: %d, want 1", n)
		}
		if n := h.count(t, `SELECT count(*) FROM quiz_preparation_documents WHERE quiz_preparation_id = $1`,
			got.Id.String()); n != 2 {
			t.Errorf("chosen PDFs: %d, want 2", n)
		}
		if n := h.count(t, `SELECT count(*) FROM river_job WHERE kind = 'quiz.prepare'
			AND args->>'quiz_preparation_id' = $1 AND queue = 'quiz_preparation'`, got.Id.String()); n != 1 {
			t.Errorf("jobs of the preparation on the quiz_preparation queue: %d, want 1", n)
		}
	})

	t.Run("preparation_running", func(t *testing.T) {
		subjectID, doc := h.readySubject(t, ana, "Engenharia de Software")
		h.insertQuizPreparation(t, subjectID, "running", 10)
		before := h.count(t, `SELECT count(*) FROM quiz_preparations WHERE subject_id = $1`, subjectID)

		r := h.send(t, "POST", "/api/subjects/"+subjectID+"/quiz_preparations",
			preparationBody(5, doc), ana, nil)
		checkProblem(t, "a second preparation", r, 409, QuizPreparationRunning)
		if n := h.count(t, `SELECT count(*) FROM quiz_preparations WHERE subject_id = $1`, subjectID); n != before {
			t.Errorf("preparations of the subject: %d, want the %d that were there", n, before)
		}
		if n := h.count(t, `SELECT count(*) FROM river_job WHERE kind = 'quiz.prepare'
			AND args->>'quiz_preparation_id' IN (SELECT id::text FROM quiz_preparations WHERE subject_id = $1)`,
			subjectID); n != 0 {
			t.Errorf("jobs created by the refused request: %d, want 0", n)
		}
	})

	t.Run("quiz_in_progress", func(t *testing.T) {
		subjectID, doc := h.readySubject(t, ana, "Banco de Dados")
		h.insertQuizInProgress(t, subjectID)

		r := h.send(t, "POST", "/api/subjects/"+subjectID+"/quiz_preparations",
			preparationBody(10, doc), ana, nil)
		checkProblem(t, "a preparation beside a session in progress", r, 409, QuizInProgress)
		if n := h.count(t, `SELECT count(*) FROM quiz_preparations WHERE subject_id = $1`, subjectID); n != 0 {
			t.Errorf("preparations of the subject: %d, want 0", n)
		}
	})

	t.Run("document_ids_refused", func(t *testing.T) {
		subjectID, ready := h.readySubject(t, ana, "Redes de Computadores")
		processing := checkDocumentBody(t, "processing PDF", h.upload(t, ana, subjectID, "aula-09.pdf", pdf(1)))
		rejected := checkDocumentBody(t, "rejected PDF", h.upload(t, ana, subjectID, "aula-08.pdf", pdf(1)))
		if _, err := h.pool.Exec(context.Background(),
			`UPDATE documents SET status = 'rejected', rejection_reason = 'scanned' WHERE id = $1`,
			rejected.ID); err != nil {
			t.Fatal(err)
		}
		_, otherDoc := h.readySubject(t, ana, "Sistemas Operacionais")

		// Every way a chosen PDF cannot be used, each one its own case (invariant 2).
		for _, c := range []struct {
			name string
			ids  []string
		}{
			{"processing", []string{processing.ID}},
			{"rejected", []string{rejected.ID}},
			{"of another subject", []string{otherDoc}},
			{"of nobody", []string{"01999999-0000-7000-8000-00000000ffff"}},
			{"one usable and one not", []string{ready, processing.ID}},
		} {
			t.Run(c.name, func(t *testing.T) {
				r := h.send(t, "POST", "/api/subjects/"+subjectID+"/quiz_preparations",
					preparationBody(10, c.ids...), ana, nil)
				checkProblem(t, c.name, r, 422, ValidationFailed)
				checkPreparationFields(t, c.name, r, FieldError{Field: "document_ids", Code: Required})
				if n := h.count(t, `SELECT count(*) FROM quiz_preparations WHERE subject_id = $1`, subjectID); n != 0 {
					t.Errorf("%s: preparations of the subject: %d, want 0", c.name, n)
				}
			})
		}
	})

	t.Run("no_document", func(t *testing.T) {
		subjectID, _ := h.readySubject(t, ana, "Compiladores")
		r := h.send(t, "POST", "/api/subjects/"+subjectID+"/quiz_preparations",
			preparationBody(10), ana, nil)
		checkProblem(t, "no PDF chosen", r, 422, ValidationFailed)
		checkPreparationFields(t, "no PDF chosen", r, FieldError{Field: "document_ids", Code: Required})
	})

	t.Run("requested_count", func(t *testing.T) {
		subjectID, doc := h.readySubject(t, ana, "Estrutura de Dados")
		for _, count := range []int{0, 1, 7, 15, 21} {
			t.Run(fmt.Sprint(count), func(t *testing.T) {
				r := h.send(t, "POST", "/api/subjects/"+subjectID+"/quiz_preparations",
					preparationBody(count, doc), ana, nil)
				checkProblem(t, fmt.Sprintf("%d questions", count), r, 422, ValidationFailed)
				checkPreparationFields(t, fmt.Sprintf("%d questions", count), r,
					FieldError{Field: "requested_count", Code: InvalidFormat})
			})
		}
		// The three RF-20 allows, each on a subject of its own, because one subject holds
		// one preparation (invariant 8).
		for _, count := range []int{5, 10, 20} {
			t.Run(fmt.Sprint(count), func(t *testing.T) {
				accepted, acceptedDoc := h.readySubject(t, ana, fmt.Sprintf("Tópicos %d", count))
				r := h.send(t, "POST", "/api/subjects/"+accepted+"/quiz_preparations",
					preparationBody(count, acceptedDoc), ana, nil)
				if r.code != 202 {
					t.Fatalf("%d questions: status %d body %s, want 202", count, r.code, r.body)
				}
				checkPreparationBody(t, fmt.Sprintf("%d questions", count), r, "running", count, acceptedDoc)
			})
		}
	})

	t.Run("not_found", func(t *testing.T) {
		hisSubject, hisDoc := h.readySubject(t, bob, "Cálculo")
		for _, c := range []struct {
			name      string
			subjectID string
		}{
			{"another student's subject", hisSubject},
			{"a subject nobody has", "01999999-0000-7000-8000-00000000eeee"},
		} {
			t.Run(c.name, func(t *testing.T) {
				r := h.send(t, "POST", "/api/subjects/"+c.subjectID+"/quiz_preparations",
					preparationBody(10, hisDoc), ana, nil)
				checkProblem(t, c.name, r, 404, NotFound)
			})
		}
		if n := h.count(t, `SELECT count(*) FROM quiz_preparations WHERE subject_id = $1`, hisSubject); n != 0 {
			t.Errorf("preparations of the other student's subject: %d, want 0", n)
		}
	})
}

func TestDeleteQuizPreparation(t *testing.T) {
	h := newAccountHarness(t, false)
	_, ana := h.signUp(t, "ana@x.com", subjectPassword)
	_, bob := h.signUp(t, "bob@x.com", subjectPassword)

	t.Run("closes_the_notice", func(t *testing.T) {
		// Both states that leave a notice on the subject (RF-22, RF-23).
		for _, status := range []string{"failed", "exhausted"} {
			t.Run(status, func(t *testing.T) {
				subjectID, _ := h.readySubject(t, ana, "Física "+status)
				id := h.insertQuizPreparation(t, subjectID, status, 10)

				r := h.send(t, "DELETE", "/api/quiz_preparations/"+id, "", ana, nil)
				if r.code != 204 {
					t.Fatalf("status %d body %s, want 204", r.code, r.body)
				}
				if n := h.count(t, `SELECT count(*) FROM quiz_preparations WHERE id = $1`, id); n != 0 {
					t.Errorf("rows left: %d, want 0", n)
				}
				// A second close has no row to take, which is the same answer as an id
				// nobody has (RF-39).
				checkProblem(t, "closing it twice", h.send(t, "DELETE", "/api/quiz_preparations/"+id, "", ana, nil),
					404, NotFound)
			})
		}
	})

	t.Run("running", func(t *testing.T) {
		subjectID, _ := h.readySubject(t, ana, "Química")
		id := h.insertQuizPreparation(t, subjectID, "running", 10)

		r := h.send(t, "DELETE", "/api/quiz_preparations/"+id, "", ana, nil)
		checkProblem(t, "closing a running preparation", r, 409, QuizPreparationRunning)
		if n := h.count(t, `SELECT count(*) FROM quiz_preparations WHERE id = $1`, id); n != 1 {
			t.Errorf("rows left: %d, want the preparation kept", n)
		}
	})

	t.Run("not_found", func(t *testing.T) {
		hisSubject, _ := h.readySubject(t, bob, "Geografia")
		his := h.insertQuizPreparation(t, hisSubject, "failed", 10)
		for _, c := range []struct{ name, id string }{
			{"another student's preparation", his},
			{"a preparation nobody has", "01999999-0000-7000-8000-00000000dddd"},
		} {
			t.Run(c.name, func(t *testing.T) {
				checkProblem(t, c.name, h.send(t, "DELETE", "/api/quiz_preparations/"+c.id, "", ana, nil),
					404, NotFound)
			})
		}
		if n := h.count(t, `SELECT count(*) FROM quiz_preparations WHERE id = $1`, his); n != 1 {
			t.Errorf("the other student's preparation: %d rows, want it kept", n)
		}
	})
}
