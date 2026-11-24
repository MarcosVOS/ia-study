package http

import (
	"context"
	"os"
	"slices"
	"strings"
	"sync"
	"testing"
)

// DELETE /api/subjects/{subject_id} (US-09): what the rows, the queue and the answer do,
// against a real PostgreSQL. The objects themselves leave in the jobs, which the jobs
// adapter proves against the real storage (item 0013).

// deletableSubject signs a student up with one subject holding two ready PDFs with pages.
func (h accountHarness) deletableSubject(t *testing.T, email string) (token, subjectID string, documents []string) {
	t.Helper()
	_, token = h.signUp(t, email, subjectPassword)
	subjectID = h.createSubject(t, token, "Gestão e Qualidade de Software")
	for _, name := range []string{"aula-01.pdf", "aula-02.pdf"} {
		doc := checkDocumentBody(t, name, h.upload(t, token, subjectID, name, pdf(2)))
		h.readyWithPages(t, doc.ID)
		documents = append(documents, doc.ID)
	}
	return token, subjectID, documents
}

func TestDeleteSubject(t *testing.T) {
	t.Run("deleted", func(t *testing.T) {
		h := newAccountHarness(t, false)
		token, id, documents := h.deletableSubject(t, "ana@x.com")

		r := h.send(t, "DELETE", "/api/subjects/"+id, "", token, nil)
		if r.code != 204 {
			t.Fatalf("status %d body %s, want 204", r.code, r.body)
		}
		if len(r.body) != 0 {
			t.Errorf("the answer carries a body: %s", r.body)
		}
		if n := h.count(t, `SELECT count(*) FROM subjects WHERE id = $1`, id); n != 0 {
			t.Errorf("subjects rows %d, want 0", n)
		}
		// The PDFs and their pages go with it, through the cascades and not through
		// statements of their own.
		if n := h.count(t, `SELECT count(*) FROM documents WHERE subject_id = $1`, id); n != 0 {
			t.Errorf("documents rows %d, want 0", n)
		}
		for _, document := range documents {
			if n := h.count(t, `SELECT count(*) FROM pages WHERE document_id = $1`, document); n != 0 {
				t.Errorf("pages rows of %s: %d, want 0", document, n)
			}
		}
	})

	t.Run("enqueues_one_removal_per_document", func(t *testing.T) {
		h := newAccountHarness(t, false)
		token, id, documents := h.deletableSubject(t, "ana@x.com")

		if r := h.send(t, "DELETE", "/api/subjects/"+id, "", token, nil); r.code != 204 {
			t.Fatalf("status %d body %s", r.code, r.body)
		}
		for _, document := range documents {
			if n := h.removals(t, document); n != 1 {
				t.Errorf("%d document.delete_object jobs for %s, want 1", n, document)
			}
		}
		if n := h.count(t, `SELECT count(*) FROM river_job WHERE kind = 'document.delete_object'`); n != len(documents) {
			t.Errorf("%d removal jobs in all, want one per PDF (%d)", n, len(documents))
		}
		// The jobs carry the ids and not the keys: how a key is built stays in one place.
		var args string
		if err := h.pool.QueryRow(context.Background(),
			`SELECT string_agg(args::text, ' ') FROM river_job WHERE kind = 'document.delete_object'`).Scan(&args); err != nil {
			t.Fatal(err)
		}
		if strings.Contains(args, "documents/") || strings.Contains(args, ".pdf") {
			t.Errorf("the job args %s carry a storage key, want only the ids", args)
		}
		// The objects are still there: they leave in the jobs, not in the request.
		want := make([]string, len(documents))
		for i, document := range documents {
			want[i] = "documents/" + document + ".pdf"
		}
		slices.Sort(want)
		if keys := h.store.keys(); !slices.Equal(keys, want) {
			t.Errorf("objects %v, want the two of the deleted subject still there (%v)", keys, want)
		}
	})

	t.Run("leaves_the_other_subject", func(t *testing.T) {
		h := newAccountHarness(t, false)
		token, id, _ := h.deletableSubject(t, "ana@x.com")
		other := h.createSubject(t, token, "Banco de Dados")
		kept := checkDocumentBody(t, "the PDF of the other subject", h.upload(t, token, other, "aula-01.pdf", pdf(2)))
		h.readyWithPages(t, kept.ID)

		if r := h.send(t, "DELETE", "/api/subjects/"+id, "", token, nil); r.code != 204 {
			t.Fatalf("status %d body %s", r.code, r.body)
		}
		if n := h.count(t, `SELECT count(*) FROM subjects WHERE id = $1`, other); n != 1 {
			t.Error("the other subject went with it")
		}
		if n := h.count(t, `SELECT count(*) FROM documents WHERE subject_id = $1`, other); n != 1 {
			t.Errorf("the other subject's PDFs %d, want the 1 that was there", n)
		}
		if n := h.count(t, `SELECT count(*) FROM pages WHERE document_id = $1`, kept.ID); n != 2 {
			t.Errorf("the other subject's pages %d, want the 2 that were there", n)
		}
		if n := h.removals(t, kept.ID); n != 0 {
			t.Errorf("%d removal jobs for the other subject's PDF, want 0", n)
		}
	})

	t.Run("no_documents", func(t *testing.T) {
		h := newAccountHarness(t, false)
		_, token := h.signUp(t, "ana@x.com", subjectPassword)
		id := h.createSubject(t, token, "Redes de Computadores")

		if r := h.send(t, "DELETE", "/api/subjects/"+id, "", token, nil); r.code != 204 {
			t.Fatalf("status %d body %s, want 204", r.code, r.body)
		}
		if n := h.count(t, `SELECT count(*) FROM subjects WHERE id = $1`, id); n != 0 {
			t.Errorf("subjects rows %d, want 0", n)
		}
		if n := h.count(t, `SELECT count(*) FROM river_job WHERE kind = 'document.delete_object'`); n != 0 {
			t.Errorf("%d removal jobs for a subject with no PDF, want 0", n)
		}
	})

	t.Run("other_student", func(t *testing.T) {
		h := newAccountHarness(t, false)
		_, hers, documents := h.deletableSubject(t, "ana@x.com")
		_, his := h.signUp(t, "bob@x.com", subjectPassword)

		checkProblem(t, "another student's subject", h.send(t, "DELETE", "/api/subjects/"+hers, "", his, nil), 404, NotFound)
		if n := h.count(t, `SELECT count(*) FROM subjects WHERE id = $1`, hers); n != 1 {
			t.Error("her subject is gone after his request")
		}
		if n := h.count(t, `SELECT count(*) FROM documents WHERE subject_id = $1`, hers); n != len(documents) {
			t.Errorf("documents rows %d, want her %d untouched", n, len(documents))
		}
		if n := h.count(t, `SELECT count(*) FROM river_job WHERE kind = 'document.delete_object'`); n != 0 {
			t.Errorf("%d removal jobs after another student's request, want 0", n)
		}
	})

	t.Run("already_deleted", func(t *testing.T) {
		h := newAccountHarness(t, false)
		token, id, documents := h.deletableSubject(t, "ana@x.com")

		if r := h.send(t, "DELETE", "/api/subjects/"+id, "", token, nil); r.code != 204 {
			t.Fatalf("the first delete answered %d", r.code)
		}
		checkProblem(t, "a subject already deleted", h.send(t, "DELETE", "/api/subjects/"+id, "", token, nil), 404, NotFound)
		if n := h.count(t, `SELECT count(*) FROM river_job WHERE kind = 'document.delete_object'`); n != len(documents) {
			t.Errorf("%d removal jobs after deleting twice, want the %d of the first delete", n, len(documents))
		}
	})

	t.Run("malformed_id", func(t *testing.T) {
		h := newAccountHarness(t, false)
		_, token := h.signUp(t, "ana@x.com", subjectPassword)

		checkProblem(t, "an id that is not a uuid",
			h.send(t, "DELETE", "/api/subjects/not-a-uuid", "", token, nil), 400, MalformedRequest)
	})

	// Two deletes of the same subject at once: the row lock decides, so exactly one of
	// them removes it and the others find nothing, and only one set of object removals
	// is queued.
	t.Run("race", func(t *testing.T) {
		h := newAccountHarness(t, false)
		token, id, documents := h.deletableSubject(t, "ana@x.com")

		const n = 8
		codes := make([]int, n)
		start := make(chan struct{})
		var wg sync.WaitGroup
		for i := range codes {
			wg.Add(1)
			go func() {
				defer wg.Done()
				<-start
				codes[i] = h.send(t, "DELETE", "/api/subjects/"+id, "", token, nil).code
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
		if jobs := h.count(t, `SELECT count(*) FROM river_job WHERE kind = 'document.delete_object'`); jobs != len(documents) {
			t.Errorf("%d removal jobs, want one per PDF (%d)", jobs, len(documents))
		}
	})

	// Every state a PDF can be in when its subject goes.
	t.Run("every_document_status", func(t *testing.T) {
		h := newAccountHarness(t, false)
		_, token := h.signUp(t, "ana@x.com", subjectPassword)
		subjectID := h.createSubject(t, token, "Gestão e Qualidade de Software")

		ids := map[string]string{}
		for _, c := range []struct {
			status string
			set    string
		}{
			{status: "processing", set: ""},
			{status: "ready", set: `UPDATE documents SET status = 'ready', page_count = 2 WHERE id = $1`},
			{status: "rejected", set: `UPDATE documents SET status = 'rejected', rejection_reason = 'scanned' WHERE id = $1`},
		} {
			doc := checkDocumentBody(t, c.status, h.upload(t, token, subjectID, c.status+".pdf", pdf(2)))
			if c.set != "" {
				if _, err := h.pool.Exec(context.Background(), c.set, doc.ID); err != nil {
					t.Fatal(err)
				}
			}
			ids[c.status] = doc.ID
		}

		if r := h.send(t, "DELETE", "/api/subjects/"+subjectID, "", token, nil); r.code != 204 {
			t.Fatalf("status %d body %s, want 204", r.code, r.body)
		}
		for status, id := range ids {
			if n := h.count(t, `SELECT count(*) FROM documents WHERE id = $1`, id); n != 0 {
				t.Errorf("the %s PDF is still there", status)
			}
			if n := h.removals(t, id); n != 1 {
				t.Errorf("%d removal jobs for the %s PDF, want 1", n, status)
			}
		}
	})

	// Invariant 3: the unique index holds (user_id, name_key) while the subject exists,
	// so deleting one hands its name back (US-06).
	t.Run("frees_the_name", func(t *testing.T) {
		h := newAccountHarness(t, false)
		token, id, _ := h.deletableSubject(t, "ana@x.com")

		if r := h.send(t, "POST", "/api/subjects", subjectBody("Gestão e Qualidade de Software"), token, nil); r.code != 409 {
			t.Fatalf("the second subject with the same name answered %d, want 409", r.code)
		}
		if r := h.send(t, "DELETE", "/api/subjects/"+id, "", token, nil); r.code != 204 {
			t.Fatalf("the delete answered %d", r.code)
		}
		r := h.send(t, "POST", "/api/subjects", subjectBody("Gestão e Qualidade de Software"), token, nil)
		if r.code != 201 {
			t.Fatalf("the subject after the delete answered %d body %s, want 201", r.code, r.body)
		}
	})

	// The upload reads who owns the subject, stores the object and only then writes the
	// row. A delete landing inside that window leaves the insert with no subject to hang
	// off: the foreign key catches it and the student hears the same not-found as for a
	// subject that never existed (RF-39), with no row written.
	t.Run("upload_racing_the_delete", func(t *testing.T) {
		h := newAccountHarness(t, false)
		_, token := h.signUp(t, "ana@x.com", subjectPassword)
		subjectID := h.createSubject(t, token, "Gestão e Qualidade de Software")

		h.store.beforePut = func() {
			h.store.beforePut = nil
			if _, err := h.pool.Exec(context.Background(), `DELETE FROM subjects WHERE id = $1`, subjectID); err != nil {
				t.Error(err)
			}
		}
		checkProblem(t, "an upload into a subject deleted meanwhile",
			h.upload(t, token, subjectID, "aula-01.pdf", pdf(2)), 404, NotFound)
		if n := h.count(t, `SELECT count(*) FROM documents`); n != 0 {
			t.Errorf("documents rows %d, want 0: the row has no subject to hang off", n)
		}
	})
}

func TestContractDeleteSubject(t *testing.T) {
	data, err := os.ReadFile(contractPath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "operationId: deleteSubject") {
		t.Error("openapi.yaml does not declare deleteSubject")
	}

	spec, err := GetSwagger()
	if err != nil {
		t.Fatal(err)
	}
	item := spec.Paths.Find("/subjects/{subject_id}")
	if item == nil {
		t.Fatal("the contract has no /subjects/{subject_id}")
	}
	op := item.Operations()["DELETE"]
	if op == nil {
		t.Fatal("the contract has no DELETE /subjects/{subject_id}")
	}
	var got []string
	for code := range op.Responses.Map() {
		got = append(got, code)
	}
	slices.Sort(got)
	if want := []string{"204", "400", "401", "404"}; !slices.Equal(got, want) {
		t.Errorf("DELETE /subjects/{subject_id} answers %v, want exactly %v", got, want)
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
