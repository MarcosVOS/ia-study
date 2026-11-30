package http

import (
	"context"
	"os"
	"slices"
	"strings"
	"sync"
	"testing"
)

// DELETE /api/documents/{document_id} (US-12): what the rows, the queue and the answer do,
// against a real PostgreSQL. The object itself leaves in the job, which the jobs adapter
// proves against the real storage.

// readyWithPages leaves the PDF ready with one page row, so a delete has pages to cascade
// into. The worker does not run in this package (item 0011).
func (h accountHarness) readyWithPages(t *testing.T, documentID string) {
	t.Helper()
	ctx := context.Background()
	if _, err := h.pool.Exec(ctx, `UPDATE documents SET status = 'ready', page_count = 2 WHERE id = $1`, documentID); err != nil {
		t.Fatal(err)
	}
	for _, number := range []int{1, 2} {
		if _, err := h.pool.Exec(ctx,
			`INSERT INTO pages (id, document_id, number, text) VALUES (gen_random_uuid(), $1, $2, 'qualidade de software')`,
			documentID, number); err != nil {
			t.Fatal(err)
		}
	}
}

// deletable signs a student up with one subject holding one ready PDF with pages.
func (h accountHarness) deletable(t *testing.T, email, name string) (token, subjectID, documentID string) {
	t.Helper()
	_, token = h.signUp(t, email, subjectPassword)
	subjectID = h.createSubject(t, token, "Gestão e Qualidade de Software")
	doc := checkDocumentBody(t, "the PDF to delete", h.upload(t, token, subjectID, name, pdf(2)))
	h.readyWithPages(t, doc.ID)
	return token, subjectID, doc.ID
}

func (h accountHarness) removals(t *testing.T, documentID string) int {
	t.Helper()
	return h.count(t, `SELECT count(*) FROM river_job WHERE kind = 'document.delete_object'
		AND queue = 'documents' AND args->>'document_id' = $1`, documentID)
}

func TestDeleteDocument(t *testing.T) {
	t.Run("deleted", func(t *testing.T) {
		h := newAccountHarness(t, false)
		token, _, id := h.deletable(t, "ana@x.com", "aula-01.pdf")

		r := h.send(t, "DELETE", "/api/documents/"+id, "", token, nil)
		if r.code != 204 {
			t.Fatalf("status %d body %s, want 204", r.code, r.body)
		}
		if len(r.body) != 0 {
			t.Errorf("the answer carries a body: %s", r.body)
		}
		if n := h.count(t, `SELECT count(*) FROM documents WHERE id = $1`, id); n != 0 {
			t.Errorf("documents rows %d, want 0", n)
		}
		// The pages go with it, through the cascade and not through a second statement.
		if n := h.count(t, `SELECT count(*) FROM pages WHERE document_id = $1`, id); n != 0 {
			t.Errorf("pages rows %d, want 0", n)
		}
	})

	// RF-17: the questions generated from the PDF go with it, and so do the answers and
	// the reports of those questions, through the cascade and not a second statement.
	t.Run("deletes_the_reports", func(t *testing.T) {
		h := newAccountHarness(t, false)
		token, subjectID, id := h.deletable(t, "ana@x.com", "aula-01.pdf")
		_, questions := h.insertQuizWithQuestions(t, subjectID, id, 1)
		if r := h.send(t, "POST", "/api/quiz_questions/"+questions[0]+"/report",
			reportBody("wrong_answer_key"), token, nil); r.code != 201 {
			t.Fatalf("reporting: status %d body %s, want 201", r.code, r.body)
		}
		if n := h.count(t, `SELECT count(*) FROM reports`); n != 1 {
			t.Fatalf("reports before the deletion: %d, want 1", n)
		}

		if r := h.send(t, "DELETE", "/api/documents/"+id, "", token, nil); r.code != 204 {
			t.Fatalf("status %d body %s, want 204", r.code, r.body)
		}
		if n := h.count(t, `SELECT count(*) FROM reports`); n != 0 {
			t.Errorf("reports left after the PDF was deleted: %d, want none", n)
		}
		if n := h.count(t, `SELECT count(*) FROM questions WHERE document_id = $1`, id); n != 0 {
			t.Errorf("questions rows %d, want 0", n)
		}
	})

	t.Run("enqueues_the_object_removal", func(t *testing.T) {
		h := newAccountHarness(t, false)
		token, _, id := h.deletable(t, "ana@x.com", "aula-01.pdf")

		if r := h.send(t, "DELETE", "/api/documents/"+id, "", token, nil); r.code != 204 {
			t.Fatalf("status %d body %s", r.code, r.body)
		}
		if n := h.removals(t, id); n != 1 {
			t.Fatalf("%d document.delete_object jobs for the PDF, want 1", n)
		}
		// The job carries the id and not the key: how a key is built stays in one place.
		var args string
		if err := h.pool.QueryRow(context.Background(),
			`SELECT args::text FROM river_job WHERE kind = 'document.delete_object'`).Scan(&args); err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(args, id) {
			t.Errorf("the job args %s do not carry the PDF %s", args, id)
		}
		if strings.Contains(args, "documents/") || strings.Contains(args, ".pdf") {
			t.Errorf("the job args %s carry a storage key, want only the id", args)
		}
		// The object is still there: it leaves in the job, not in the request.
		if keys := h.store.keys(); !slices.Equal(keys, []string{"documents/" + id + ".pdf"}) {
			t.Errorf("objects %v, want the one of the deleted PDF still there", keys)
		}
	})

	t.Run("other_student", func(t *testing.T) {
		h := newAccountHarness(t, false)
		_, _, hers := h.deletable(t, "ana@x.com", "aula-01.pdf")
		_, his := h.signUp(t, "bob@x.com", subjectPassword)

		checkProblem(t, "another student's PDF", h.send(t, "DELETE", "/api/documents/"+hers, "", his, nil), 404, NotFound)
		if n := h.count(t, `SELECT count(*) FROM documents WHERE id = $1`, hers); n != 1 {
			t.Errorf("her PDF is gone after his request")
		}
		if n := h.count(t, `SELECT count(*) FROM pages WHERE document_id = $1`, hers); n != 2 {
			t.Errorf("pages rows %d, want her 2 untouched", n)
		}
		if n := h.removals(t, hers); n != 0 {
			t.Errorf("%d removal jobs after another student's request, want 0", n)
		}
	})

	t.Run("already_deleted", func(t *testing.T) {
		h := newAccountHarness(t, false)
		token, _, id := h.deletable(t, "ana@x.com", "aula-01.pdf")

		if r := h.send(t, "DELETE", "/api/documents/"+id, "", token, nil); r.code != 204 {
			t.Fatalf("the first delete answered %d", r.code)
		}
		checkProblem(t, "a PDF already deleted", h.send(t, "DELETE", "/api/documents/"+id, "", token, nil), 404, NotFound)
		if n := h.removals(t, id); n != 1 {
			t.Errorf("%d removal jobs after deleting twice, want the 1 of the first delete", n)
		}
	})

	t.Run("malformed_id", func(t *testing.T) {
		h := newAccountHarness(t, false)
		_, token := h.signUp(t, "ana@x.com", subjectPassword)

		checkProblem(t, "an id that is not a uuid",
			h.send(t, "DELETE", "/api/documents/not-a-uuid", "", token, nil), 400, MalformedRequest)
	})

	// Two deletes of the same PDF at once: the row lock decides, so exactly one of them
	// removes it and the other finds nothing, and only one object removal is queued.
	t.Run("race", func(t *testing.T) {
		h := newAccountHarness(t, false)
		token, _, id := h.deletable(t, "ana@x.com", "aula-01.pdf")

		const n = 8
		codes := make([]int, n)
		start := make(chan struct{})
		var wg sync.WaitGroup
		for i := range codes {
			wg.Add(1)
			go func() {
				defer wg.Done()
				<-start
				codes[i] = h.send(t, "DELETE", "/api/documents/"+id, "", token, nil).code
			}()
		}
		close(start)
		wg.Wait()

		deleted, missing := 0, 0
		for _, code := range codes {
			switch code {
			case 204:
				deleted++
			case 404:
				missing++
			default:
				t.Errorf("one request answered %d, want 204 or 404", code)
			}
		}
		if deleted != 1 || missing != n-1 {
			t.Errorf("%d answered 204 and %d answered 404, want 1 and %d", deleted, missing, n-1)
		}
		if jobs := h.removals(t, id); jobs != 1 {
			t.Errorf("%d removal jobs, want 1", jobs)
		}
	})

	// Every state a PDF can be deleted from, including the one the worker may be holding.
	t.Run("every_status", func(t *testing.T) {
		h := newAccountHarness(t, false)
		_, token := h.signUp(t, "ana@x.com", subjectPassword)
		subjectID := h.createSubject(t, token, "Gestão e Qualidade de Software")

		for _, c := range []struct {
			status string
			set    string
		}{
			{status: "processing", set: ""},
			{status: "ready", set: `UPDATE documents SET status = 'ready', page_count = 2 WHERE id = $1`},
			{status: "rejected", set: `UPDATE documents SET status = 'rejected', rejection_reason = 'scanned' WHERE id = $1`},
		} {
			t.Run(c.status, func(t *testing.T) {
				doc := checkDocumentBody(t, c.status, h.upload(t, token, subjectID, c.status+".pdf", pdf(2)))
				if c.set != "" {
					if _, err := h.pool.Exec(context.Background(), c.set, doc.ID); err != nil {
						t.Fatal(err)
					}
				}
				if r := h.send(t, "DELETE", "/api/documents/"+doc.ID, "", token, nil); r.code != 204 {
					t.Fatalf("status %d body %s, want 204", r.code, r.body)
				}
				if n := h.count(t, `SELECT count(*) FROM documents WHERE id = $1`, doc.ID); n != 0 {
					t.Errorf("the %s PDF is still there", c.status)
				}
				if n := h.removals(t, doc.ID); n != 1 {
					t.Errorf("%d removal jobs for the %s PDF, want 1", n, c.status)
				}
			})
		}
	})

	// Invariant 4: the partial unique index only holds the name while a PDF is
	// processing or ready, so deleting one hands its name back (US-10).
	t.Run("frees_the_name", func(t *testing.T) {
		h := newAccountHarness(t, false)
		token, subjectID, id := h.deletable(t, "ana@x.com", "aula-01.pdf")

		if r := h.upload(t, token, subjectID, "aula-01.pdf", pdf(2)); r.code != 409 {
			t.Fatalf("the second upload of the same name answered %d, want 409", r.code)
		}
		if r := h.send(t, "DELETE", "/api/documents/"+id, "", token, nil); r.code != 204 {
			t.Fatalf("the delete answered %d", r.code)
		}
		if r := h.upload(t, token, subjectID, "aula-01.pdf", pdf(2)); r.code != 201 {
			t.Fatalf("the upload after the delete answered %d body %s, want 201", r.code, r.body)
		}
	})
}

func TestContractDeleteDocument(t *testing.T) {
	data, err := os.ReadFile(contractPath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "operationId: deleteDocument") {
		t.Error("openapi.yaml does not declare deleteDocument")
	}

	spec, err := GetSwagger()
	if err != nil {
		t.Fatal(err)
	}
	item := spec.Paths.Find("/documents/{document_id}")
	if item == nil {
		t.Fatal("the contract has no /documents/{document_id}")
	}
	op := item.Operations()["DELETE"]
	if op == nil {
		t.Fatal("the contract has no DELETE /documents/{document_id}")
	}
	var got []string
	for code := range op.Responses.Map() {
		got = append(got, code)
	}
	slices.Sort(got)
	if want := []string{"204", "400", "401", "404"}; !slices.Equal(got, want) {
		t.Errorf("DELETE /documents/{document_id} answers %v, want exactly %v", got, want)
	}
	if op.RequestBody != nil {
		t.Error("the delete declares a request body")
	}
	if op.Security != nil {
		t.Error("the delete overrides the global security, want the session of every route")
	}
	if r := op.Responses.Status(204); r == nil || len(r.Value.Content) != 0 {
		t.Error("the 204 of the delete declares content, want none")
	}
}

// RNF-23 for US-05: the rows of an account go at once, and its objects go in jobs
// enqueued by the same transaction.
func TestAccountDeletionEnqueuesObjectRemovals(t *testing.T) {
	t.Run("with_documents", func(t *testing.T) {
		h := newAccountHarness(t, false)
		_, token := h.signUp(t, "ana@x.com", subjectPassword)
		subjectID := h.createSubject(t, token, "Gestão e Qualidade de Software")
		first := checkDocumentBody(t, "first", h.upload(t, token, subjectID, "aula-01.pdf", pdf(2)))
		second := checkDocumentBody(t, "second", h.upload(t, token, subjectID, "aula-02.pdf", pdf(2)))

		if r := h.send(t, "POST", "/api/users/me/deletion", deletionBody(subjectPassword), token, nil); r.code != 204 {
			t.Fatalf("delete the account: status %d body %s", r.code, r.body)
		}

		for _, id := range []string{first.ID, second.ID} {
			if n := h.removals(t, id); n != 1 {
				t.Errorf("%d removal jobs for %s, want 1", n, id)
			}
		}
		if n := h.count(t, `SELECT count(*) FROM river_job WHERE kind = 'document.delete_object'`); n != 2 {
			t.Errorf("%d removal jobs in all, want one per PDF", n)
		}
		if n := h.count(t, `SELECT count(*) FROM documents`); n != 0 {
			t.Errorf("documents rows %d after the account went, want 0", n)
		}
	})

	t.Run("no_documents", func(t *testing.T) {
		h := newAccountHarness(t, false)
		_, token := h.signUp(t, "ana@x.com", subjectPassword)
		h.createSubject(t, token, "Gestão e Qualidade de Software")

		if r := h.send(t, "POST", "/api/users/me/deletion", deletionBody(subjectPassword), token, nil); r.code != 204 {
			t.Fatalf("delete the account: status %d body %s", r.code, r.body)
		}
		if n := h.count(t, `SELECT count(*) FROM river_job WHERE kind = 'document.delete_object'`); n != 0 {
			t.Errorf("%d removal jobs for an account with no PDF, want 0", n)
		}
	})
}
