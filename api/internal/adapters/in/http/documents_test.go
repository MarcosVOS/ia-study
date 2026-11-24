package http

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	nethttp "net/http"
	"net/http/httptest"
	"os"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
	"uuid"

	"github.com/MarcosVOS/ia-study/api/internal/app"
	"github.com/MarcosVOS/ia-study/api/internal/testsupport"
)

// The three document routes of item 0011: what the upload answers, what it refuses, and
// the list, the search and the counts of US-11. The extraction is the worker's and is
// tested there; here the storage is in memory, because what these routes decide is the
// answer and not the file.

// memoryStore is an app.ObjectStore that keeps the objects in a map, so a test can say
// which keys exist without reaching a container.
type memoryStore struct {
	mu      sync.Mutex
	objects map[string][]byte
	// storedAt is when each object was written, which a listing answers.
	storedAt map[string]time.Time
	fail     error
	// beforePut runs at the start of Put, so a test can change the database inside the
	// window the upload leaves open between reading who owns the subject and writing
	// the row (item 0014, C13).
	beforePut func()
}

func (m *memoryStore) Put(_ context.Context, key string, body io.Reader, _ int64) error {
	if m.beforePut != nil {
		m.beforePut()
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.fail != nil {
		return m.fail
	}
	data, err := io.ReadAll(body)
	if err != nil {
		return err
	}
	if m.objects == nil {
		m.objects = map[string][]byte{}
		m.storedAt = map[string]time.Time{}
	}
	m.objects[key] = data
	m.storedAt[key] = time.Now()
	return nil
}

// Delete removes what key holds, and answers no error for a key it does not have, the
// way the real storage does (item 0013 door 3).
func (m *memoryStore) Delete(_ context.Context, key string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.fail != nil {
		return m.fail
	}
	delete(m.objects, key)
	return nil
}

func (m *memoryStore) Get(_ context.Context, key string) (io.ReadCloser, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	data, ok := m.objects[key]
	if !ok {
		return nil, fmt.Errorf("no object under %q", key)
	}
	return io.NopCloser(bytes.NewReader(data)), nil
}

// List answers what the store holds under prefix, with the instant each object was
// written, which is the shape the periodic cleanup of item 0015 reads.
func (m *memoryStore) List(_ context.Context, prefix string) ([]app.Object, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []app.Object
	for key := range m.objects {
		if strings.HasPrefix(key, prefix) {
			out = append(out, app.Object{Key: key, ModifiedAt: m.storedAt[key]})
		}
	}
	slices.SortFunc(out, func(a, b app.Object) int { return strings.Compare(a.Key, b.Key) })
	return out, nil
}

func (m *memoryStore) keys() []string {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]string, 0, len(m.objects))
	for k := range m.objects {
		out = append(out, k)
	}
	slices.Sort(out)
	return out
}

// documentBody is the answer of the document routes, as openapi.yaml declares it.
type documentBody struct {
	ID              string  `json:"id"`
	Name            string  `json:"name"`
	Status          string  `json:"status"`
	RejectionReason *string `json:"rejection_reason"`
	PageCount       *int    `json:"page_count"`
	CreatedAt       string  `json:"created_at"`
}

// upload sends one PDF to a subject and answers the response as it came.
func (h accountHarness) upload(t *testing.T, token, subjectID, name string, data []byte) response {
	t.Helper()
	body, contentType := testsupport.Multipart(t, "file", name, data)
	return h.sendRaw(t, "POST", "/api/subjects/"+subjectID+"/documents", body, contentType, token)
}

// sendRaw runs a request whose body is not JSON, which send cannot build.
func (h accountHarness) sendRaw(t *testing.T, method, path string, body []byte, contentType, token string) response {
	t.Helper()
	req := httptest.NewRequest(method, path, bytes.NewReader(body))
	req.Header.Set("Content-Type", contentType)
	if token != "" {
		req.AddCookie(&nethttp.Cookie{Name: "session", Value: token})
	}
	rec := httptest.NewRecorder()
	h.h.ServeHTTP(rec, req)
	r := response{code: rec.Code, header: rec.Header(), body: rec.Body.Bytes()}
	if strings.HasPrefix(rec.Header().Get("Content-Type"), "application/problem+json") {
		if err := json.Unmarshal(r.body, &r.problem); err != nil {
			t.Fatalf("%s %s: problem body %q: %v", method, path, r.body, err)
		}
	}
	return r
}

// checkDocumentBody requires exactly the six keys of Document and returns it.
func checkDocumentBody(t *testing.T, label string, r response) documentBody {
	t.Helper()
	var keys map[string]json.RawMessage
	if err := json.Unmarshal(r.body, &keys); err != nil {
		t.Fatalf("%s: body %q: %v", label, r.body, err)
	}
	got := make([]string, 0, len(keys))
	for k := range keys {
		got = append(got, k)
	}
	slices.Sort(got)
	want := []string{"created_at", "id", "name", "page_count", "rejection_reason", "status"}
	if !slices.Equal(got, want) {
		t.Fatalf("%s: body keys %v, want exactly %v", label, got, want)
	}
	var out documentBody
	if err := json.Unmarshal(r.body, &out); err != nil {
		t.Fatal(err)
	}
	if id, err := uuid.Parse(out.ID); err != nil || id[6]>>4 != 7 {
		t.Fatalf("%s: id %q is not a UUIDv7 (%v)", label, out.ID, err)
	}
	return out
}

// pdf is a PDF of n pages with text, which the upload accepts.
func pdf(n int) []byte {
	texts := make([]string, n)
	for i := range texts {
		texts[i] = fmt.Sprintf("Pagina %d de qualidade de software", i+1)
	}
	return testsupport.PDF(texts...)
}

func (h accountHarness) documentRows(t *testing.T) int {
	t.Helper()
	return h.count(t, `SELECT count(*) FROM documents`)
}

func TestCreateDocument(t *testing.T) {
	t.Run("accepted", func(t *testing.T) {
		h := newAccountHarness(t, false)
		_, token := h.signUp(t, "ana@x.com", subjectPassword)
		id := h.createSubject(t, token, "Gestão e Qualidade de Software")

		r := h.upload(t, token, id, "  aula-01.pdf  ", pdf(2))
		if r.code != 201 {
			t.Fatalf("upload: status %d body %s", r.code, r.body)
		}
		got := checkDocumentBody(t, "upload", r)
		if got.Status != "processing" {
			t.Errorf("status %q, want processing", got.Status)
		}
		if got.Name != "aula-01.pdf" {
			t.Errorf("name %q, want the filename trimmed at both ends", got.Name)
		}
		if got.PageCount != nil || got.RejectionReason != nil {
			t.Errorf("page_count %v and rejection_reason %v on a processing PDF, want both null",
				got.PageCount, got.RejectionReason)
		}
		if got.CreatedAt == "" {
			t.Error("created_at is empty")
		}
		// The object is stored under the key derived from the id (door 3).
		if keys := h.store.keys(); !slices.Equal(keys, []string{"documents/" + got.ID + ".pdf"}) {
			t.Errorf("objects %v, want one under documents/<id>.pdf", keys)
		}
		// The job of the extraction was queued with the row (ADR-0008, rule 1).
		if n := h.count(t, `SELECT count(*) FROM river_job WHERE kind = 'document.process'
			AND queue = 'documents' AND args->>'document_id' = $1`, got.ID); n != 1 {
			t.Errorf("%d document.process jobs for the PDF, want 1", n)
		}
	})

	t.Run("not_a_pdf", func(t *testing.T) {
		h := newAccountHarness(t, false)
		_, token := h.signUp(t, "ana@x.com", subjectPassword)
		id := h.createSubject(t, token, "Gestão e Qualidade de Software")

		r := h.upload(t, token, id, "aula.txt", []byte("Isto não é um PDF, é um texto qualquer."))
		if r.code != 415 || r.problem.Code != NotAPdf {
			t.Fatalf("status %d code %q, want 415 not_a_pdf", r.code, r.problem.Code)
		}
		if n := h.documentRows(t); n != 0 {
			t.Errorf("%d documents rows after a refused upload, want 0", n)
		}
		if keys := h.store.keys(); len(keys) != 0 {
			t.Errorf("objects %v after a refused upload, want none", keys)
		}
	})

	t.Run("file_too_large", func(t *testing.T) {
		h := newAccountHarness(t, false)
		_, token := h.signUp(t, "ana@x.com", subjectPassword)
		id := h.createSubject(t, token, "Gestão e Qualidade de Software")

		// A PDF one byte over the limit of RNF-07.
		big := append(pdf(1), bytes.Repeat([]byte("a"), 20<<20)...)
		r := h.upload(t, token, id, "apostila.pdf", big)
		if r.code != 413 || r.problem.Code != FileTooLarge {
			t.Fatalf("status %d code %q, want 413 file_too_large", r.code, r.problem.Code)
		}
		if n := h.documentRows(t); n != 0 {
			t.Errorf("%d documents rows after a refused upload, want 0", n)
		}
		if keys := h.store.keys(); len(keys) != 0 {
			t.Errorf("objects %v after a refused upload, want none", keys)
		}
	})

	t.Run("name_taken", func(t *testing.T) {
		h := newAccountHarness(t, false)
		_, token := h.signUp(t, "ana@x.com", subjectPassword)
		id := h.createSubject(t, token, "Gestão e Qualidade de Software")
		if r := h.upload(t, token, id, "aula-01.pdf", pdf(1)); r.code != 201 {
			t.Fatalf("first upload: status %d body %s", r.code, r.body)
		}

		// Ignoring case and accents, as invariant 4 compares them.
		r := h.upload(t, token, id, "AULA-01.PDF", pdf(1))
		if r.code != 409 || r.problem.Code != DocumentNameTaken {
			t.Fatalf("status %d code %q, want 409 document_name_taken", r.code, r.problem.Code)
		}
		if n := h.documentRows(t); n != 1 {
			t.Errorf("%d documents rows, want only the first", n)
		}
		if keys := h.store.keys(); len(keys) != 1 {
			t.Errorf("objects %v, want only the first upload's", keys)
		}
		// Another subject of the same student takes the same name.
		other := h.createSubject(t, token, "Redes de Computadores")
		if r := h.upload(t, token, other, "aula-01.pdf", pdf(1)); r.code != 201 {
			t.Errorf("the same name in another subject: status %d body %s", r.code, r.body)
		}
	})

	t.Run("rejected_name_is_free", func(t *testing.T) {
		h := newAccountHarness(t, false)
		_, token := h.signUp(t, "ana@x.com", subjectPassword)
		id := h.createSubject(t, token, "Gestão e Qualidade de Software")
		r := h.upload(t, token, id, "aula-01.pdf", pdf(1))
		first := checkDocumentBody(t, "first upload", r)
		// What the worker does to a PDF it cannot use (RF-14).
		h.exec(t, `UPDATE documents SET status = 'rejected', rejection_reason = 'scanned' WHERE id = $1::uuid`, first.ID)

		if r := h.upload(t, token, id, "aula-01.pdf", pdf(1)); r.code != 201 {
			t.Fatalf("the name of a rejected PDF: status %d body %s", r.code, r.body)
		}
		if n := h.documentRows(t); n != 2 {
			t.Errorf("%d documents rows, want the rejected one and the new one", n)
		}
	})

	t.Run("body_cut_short", func(t *testing.T) {
		h := newAccountHarness(t, false)
		_, token := h.signUp(t, "ana@x.com", subjectPassword)
		id := h.createSubject(t, token, "Gestão e Qualidade de Software")

		// The body stops in the middle of the part, as a connection that dropped does.
		body, contentType := testsupport.Multipart(t, "file", "aula-01.pdf", pdf(3))
		r := h.sendRaw(t, "POST", "/api/subjects/"+id+"/documents", body[:len(body)/2], contentType, token)
		if r.code == 201 {
			t.Fatalf("an upload cut in the middle answered 201: %s", r.body)
		}
		if n := h.documentRows(t); n != 0 {
			t.Errorf("%d documents rows after an upload cut short, want 0 (RF-15)", n)
		}
		if keys := h.store.keys(); len(keys) != 0 {
			t.Errorf("objects %v after an upload cut short, want none (RF-15)", keys)
		}
	})

	t.Run("other_student", func(t *testing.T) {
		h := newAccountHarness(t, false)
		_, ana := h.signUp(t, "ana@x.com", subjectPassword)
		_, bob := h.signUp(t, "bob@x.com", subjectPassword)
		his := h.createSubject(t, bob, "Redes de Computadores")

		r := h.upload(t, ana, his, "aula-01.pdf", pdf(1))
		if r.code != 404 || r.problem.Code != NotFound {
			t.Fatalf("status %d code %q, want 404 not_found", r.code, r.problem.Code)
		}
		if n := h.documentRows(t); n != 0 {
			t.Errorf("%d documents rows, want 0", n)
		}
		if keys := h.store.keys(); len(keys) != 0 {
			t.Errorf("objects %v, want none", keys)
		}
		// An id nobody has answers the same.
		if r := h.upload(t, ana, uuid.NewV7().String(), "aula-01.pdf", pdf(1)); r.code != 404 {
			t.Errorf("an id that never existed: status %d, want 404", r.code)
		}
	})

	t.Run("storage_unreachable", func(t *testing.T) {
		h := newAccountHarness(t, false)
		_, token := h.signUp(t, "ana@x.com", subjectPassword)
		id := h.createSubject(t, token, "Gestão e Qualidade de Software")
		// The object is written before the row (ADR-0007), so a storage that refuses it
		// leaves no PDF in the database and no job in the queue.
		h.store.fail = errors.New("the bucket is unreachable")

		r := h.upload(t, token, id, "aula-01.pdf", pdf(1))
		if r.code != 500 {
			t.Fatalf("status %d body %s, want 500", r.code, r.body)
		}
		if n := h.documentRows(t); n != 0 {
			t.Errorf("%d documents rows after the storage failed, want 0", n)
		}
		if n := h.count(t, `SELECT count(*) FROM river_job WHERE kind = 'document.process'`); n != 0 {
			t.Errorf("%d jobs after the storage failed, want 0", n)
		}
	})

	t.Run("no_file_part", func(t *testing.T) {
		h := newAccountHarness(t, false)
		_, token := h.signUp(t, "ana@x.com", subjectPassword)
		id := h.createSubject(t, token, "Gestão e Qualidade de Software")

		body, contentType := testsupport.Multipart(t, "arquivo", "aula-01.pdf", pdf(1))
		r := h.sendRaw(t, "POST", "/api/subjects/"+id+"/documents", body, contentType, token)
		if r.code != 400 || r.problem.Code != MalformedRequest {
			t.Fatalf("a body with no file part: status %d code %q, want 400 malformed_request", r.code, r.problem.Code)
		}
	})

	t.Run("name_too_long", func(t *testing.T) {
		h := newAccountHarness(t, false)
		_, token := h.signUp(t, "ana@x.com", subjectPassword)
		id := h.createSubject(t, token, "Gestão e Qualidade de Software")

		r := h.upload(t, token, id, strings.Repeat("a", 256)+".pdf", pdf(1))
		if r.code != 400 || r.problem.Code != MalformedRequest {
			t.Fatalf("a filename of 260 characters: status %d code %q, want 400 malformed_request",
				r.code, r.problem.Code)
		}
		if n := h.documentRows(t); n != 0 {
			t.Errorf("%d documents rows, want 0", n)
		}
	})
}

func TestGetDocument(t *testing.T) {
	t.Run("found", func(t *testing.T) {
		h := newAccountHarness(t, false)
		_, token := h.signUp(t, "ana@x.com", subjectPassword)
		id := h.createSubject(t, token, "Gestão e Qualidade de Software")
		created := checkDocumentBody(t, "upload", h.upload(t, token, id, "aula-01.pdf", pdf(2)))

		r := h.send(t, "GET", "/api/documents/"+created.ID, "", token, nil)
		if r.code != 200 {
			t.Fatalf("read: status %d body %s", r.code, r.body)
		}
		got := checkDocumentBody(t, "read", r)
		if got.ID != created.ID || got.Name != "aula-01.pdf" || got.Status != "processing" {
			t.Errorf("read %+v, want the PDF the upload created", got)
		}

		// Ready and rejected fill one field each, and null the other.
		h.exec(t, `UPDATE documents SET status = 'ready', page_count = 2 WHERE id = $1::uuid`, created.ID)
		ready := checkDocumentBody(t, "ready", h.send(t, "GET", "/api/documents/"+created.ID, "", token, nil))
		if ready.PageCount == nil || *ready.PageCount != 2 || ready.RejectionReason != nil {
			t.Errorf("ready: page_count %v reason %v, want 2 and null", ready.PageCount, ready.RejectionReason)
		}
		h.exec(t, `UPDATE documents SET status = 'rejected', page_count = NULL, rejection_reason = 'scanned'
			WHERE id = $1::uuid`, created.ID)
		rejected := checkDocumentBody(t, "rejected", h.send(t, "GET", "/api/documents/"+created.ID, "", token, nil))
		if rejected.RejectionReason == nil || *rejected.RejectionReason != "scanned" || rejected.PageCount != nil {
			t.Errorf("rejected: reason %v page_count %v, want scanned and null",
				rejected.RejectionReason, rejected.PageCount)
		}
	})

	t.Run("other_student", func(t *testing.T) {
		h := newAccountHarness(t, false)
		_, ana := h.signUp(t, "ana@x.com", subjectPassword)
		_, bob := h.signUp(t, "bob@x.com", subjectPassword)
		his := h.createSubject(t, bob, "Redes de Computadores")
		hisDoc := checkDocumentBody(t, "upload", h.upload(t, bob, his, "aula-01.pdf", pdf(1)))

		r := h.send(t, "GET", "/api/documents/"+hisDoc.ID, "", ana, nil)
		if r.code != 404 || r.problem.Code != NotFound {
			t.Fatalf("another student's PDF: status %d code %q, want 404 not_found", r.code, r.problem.Code)
		}
		unknown := h.send(t, "GET", "/api/documents/"+uuid.NewV7().String(), "", ana, nil)
		if unknown.code != r.code || unknown.problem.Code != r.problem.Code {
			t.Errorf("an id that never existed answered %d %q, want the same as another student's (%d %q)",
				unknown.code, unknown.problem.Code, r.code, r.problem.Code)
		}
	})
}

// documentList is the answer of the collection, with the exact keys of DocumentList.
type documentList struct {
	Items      []documentBody `json:"items"`
	NextCursor *string        `json:"next_cursor"`
}

func (h accountHarness) listDocuments(t *testing.T, token, subjectID, query string) documentList {
	t.Helper()
	r := h.send(t, "GET", "/api/subjects/"+subjectID+"/documents"+query, "", token, nil)
	if r.code != 200 {
		t.Fatalf("list %q: status %d body %s", query, r.code, r.body)
	}
	var top map[string]json.RawMessage
	if err := json.Unmarshal(r.body, &top); err != nil {
		t.Fatal(err)
	}
	keys := make([]string, 0, len(top))
	for k := range top {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	if !slices.Equal(keys, []string{"items", "next_cursor"}) {
		t.Fatalf("list %q: body keys %v, want exactly items and next_cursor", query, keys)
	}
	var out documentList
	if err := json.Unmarshal(r.body, &out); err != nil {
		t.Fatal(err)
	}
	return out
}

func (l documentList) names() []string {
	out := make([]string, len(l.Items))
	for i, it := range l.Items {
		out[i] = it.Name
	}
	return out
}

func TestListDocuments(t *testing.T) {
	t.Run("order_and_pagination", func(t *testing.T) {
		h := newAccountHarness(t, false)
		_, token := h.signUp(t, "ana@x.com", subjectPassword)
		id := h.createSubject(t, token, "Gestão e Qualidade de Software")
		// Sent out of order, and with a status each: the list carries every status.
		for _, name := range []string{"Zebra.pdf", "ácido.pdf", "Banco.pdf"} {
			if r := h.upload(t, token, id, name, pdf(1)); r.code != 201 {
				t.Fatalf("upload %s: status %d body %s", name, r.code, r.body)
			}
		}
		h.exec(t, `UPDATE documents SET status = 'ready', page_count = 1 WHERE name = 'Banco.pdf'`)
		h.exec(t, `UPDATE documents SET status = 'rejected', rejection_reason = 'scanned' WHERE name = 'Zebra.pdf'`)

		// Alphabetical by the name without case and accents (RF-19).
		all := h.listDocuments(t, token, id, "")
		if want := []string{"ácido.pdf", "Banco.pdf", "Zebra.pdf"}; !slices.Equal(all.names(), want) {
			t.Errorf("order %v, want %v", all.names(), want)
		}
		if all.NextCursor != nil {
			t.Errorf("next_cursor %v on the only page, want null", *all.NextCursor)
		}
		statuses := map[string]string{}
		for _, it := range all.Items {
			statuses[it.Name] = it.Status
		}
		if statuses["Banco.pdf"] != "ready" || statuses["Zebra.pdf"] != "rejected" || statuses["ácido.pdf"] != "processing" {
			t.Errorf("statuses %v, want the three of them", statuses)
		}

		// The cursor exists exactly while an item follows.
		first := h.listDocuments(t, token, id, "?limit=2")
		if len(first.Items) != 2 || first.NextCursor == nil {
			t.Fatalf("limit=2: %d items, next_cursor %v, want 2 and a cursor", len(first.Items), first.NextCursor)
		}
		second := h.listDocuments(t, token, id, "?limit=2&cursor="+*first.NextCursor)
		if !slices.Equal(second.names(), []string{"Zebra.pdf"}) || second.NextCursor != nil {
			t.Errorf("second page %v cursor %v, want [Zebra.pdf] and null", second.names(), second.NextCursor)
		}

		// A subject with no PDF answers an empty list, never a 404.
		empty := h.createSubject(t, token, "Redes de Computadores")
		if page := h.listDocuments(t, token, empty, ""); len(page.Items) != 0 {
			t.Errorf("a subject with no PDF answered %v, want no items", page.names())
		}
	})

	t.Run("search", func(t *testing.T) {
		h := newAccountHarness(t, false)
		_, token := h.signUp(t, "ana@x.com", subjectPassword)
		id := h.createSubject(t, token, "Gestão e Qualidade de Software")
		for _, name := range []string{"aula-01-gestão de qualidade.pdf", "aula-02-métricas.pdf", "prova-final.pdf"} {
			if r := h.upload(t, token, id, name, pdf(1)); r.code != 201 {
				t.Fatalf("upload %s: status %d body %s", name, r.code, r.body)
			}
		}
		for _, c := range []struct {
			query string
			want  []string
		}{
			{"?q=aula", []string{"aula-01-gestão de qualidade.pdf", "aula-02-métricas.pdf"}},
			{"?q=GESTAO", []string{"aula-01-gestão de qualidade.pdf"}},
			{"?q=qualidade%20gestao", []string{"aula-01-gestão de qualidade.pdf"}},
			{"?q=gestao%20qualidade", []string{"aula-01-gestão de qualidade.pdf"}},
			{"?q=metricas", []string{"aula-02-métricas.pdf"}},
			{"?q=nada", nil},
		} {
			got := h.listDocuments(t, token, id, c.query).names()
			if len(got) == 0 && len(c.want) == 0 {
				continue
			}
			if !slices.Equal(got, c.want) {
				t.Errorf("%s: %v, want %v", c.query, got, c.want)
			}
		}
	})

	t.Run("invalid_cursor", func(t *testing.T) {
		h := newAccountHarness(t, false)
		_, token := h.signUp(t, "ana@x.com", subjectPassword)
		id := h.createSubject(t, token, "Gestão e Qualidade de Software")
		for _, name := range []string{"a.pdf", "b.pdf"} {
			h.upload(t, token, id, name, pdf(1))
		}
		page := h.listDocuments(t, token, id, "?limit=1")
		if page.NextCursor == nil {
			t.Fatal("limit=1 answered no cursor")
		}
		for _, c := range []struct{ name, query string }{
			{"not base64", "?cursor=não-é-cursor"},
			{"another search", "?q=a&cursor=" + *page.NextCursor},
		} {
			r := h.send(t, "GET", "/api/subjects/"+id+"/documents"+c.query, "", token, nil)
			if r.code != 400 || r.problem.Code != InvalidCursor {
				t.Errorf("%s: status %d code %q, want 400 invalid_cursor", c.name, r.code, r.problem.Code)
			}
		}
	})

	t.Run("other_student", func(t *testing.T) {
		h := newAccountHarness(t, false)
		_, ana := h.signUp(t, "ana@x.com", subjectPassword)
		_, bob := h.signUp(t, "bob@x.com", subjectPassword)
		his := h.createSubject(t, bob, "Redes de Computadores")

		r := h.send(t, "GET", "/api/subjects/"+his+"/documents", "", ana, nil)
		if r.code != 404 || r.problem.Code != NotFound {
			t.Fatalf("another student's subject: status %d code %q, want 404 not_found", r.code, r.problem.Code)
		}
	})
}

func documentCount(t *testing.T, r response) int {
	t.Helper()
	var body struct {
		DocumentCount *int `json:"document_count"`
	}
	if err := json.Unmarshal(r.body, &body); err != nil {
		t.Fatalf("body %q: %v", r.body, err)
	}
	if body.DocumentCount == nil {
		t.Fatalf("body %s carries no document_count", r.body)
	}
	return *body.DocumentCount
}

func readyCount(t *testing.T, h accountHarness, token, subjectID string) int {
	t.Helper()
	r := h.send(t, "GET", "/api/subjects", "", token, nil)
	if r.code != 200 {
		t.Fatalf("list subjects: status %d body %s", r.code, r.body)
	}
	var body struct {
		Items []struct {
			ID                 string `json:"id"`
			ReadyDocumentCount *int   `json:"ready_document_count"`
		} `json:"items"`
	}
	if err := json.Unmarshal(r.body, &body); err != nil {
		t.Fatal(err)
	}
	for _, item := range body.Items {
		if item.ID != subjectID {
			continue
		}
		if item.ReadyDocumentCount == nil {
			t.Fatalf("the subject in the list carries no ready_document_count: %s", r.body)
		}
		return *item.ReadyDocumentCount
	}
	t.Fatalf("subject %s is not in the list: %s", subjectID, r.body)
	return 0
}

// TestContractDocuments is what openapi.yaml declares about the three routes, read from
// the file: the generated code cannot disagree with it, and the statuses are the set the
// handlers owe an answer for.
func TestContractDocuments(t *testing.T) {
	data, err := os.ReadFile(contractPath)
	if err != nil {
		t.Fatal(err)
	}
	contract := string(data)
	for _, want := range []string{
		"operationId: listDocuments",
		"operationId: createDocument",
		"operationId: getDocument",
		"multipart/form-data:",
		"format: binary",
	} {
		if !strings.Contains(contract, want) {
			t.Errorf("openapi.yaml does not declare %q", want)
		}
	}

	spec, err := GetSwagger()
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		path, method string
		statuses     []string
	}{
		{"/subjects/{subject_id}/documents", "GET", []string{"200", "400", "401", "404"}},
		{"/subjects/{subject_id}/documents", "POST", []string{"201", "400", "401", "403", "404", "409", "413", "415"}},
		{"/documents/{document_id}", "GET", []string{"200", "401", "404"}},
	} {
		item := spec.Paths.Find(c.path)
		if item == nil {
			t.Fatalf("the contract has no %s", c.path)
		}
		op := item.Operations()[c.method]
		if op == nil {
			t.Fatalf("the contract has no %s %s", c.method, c.path)
		}
		var got []string
		for code := range op.Responses.Map() {
			got = append(got, code)
		}
		slices.Sort(got)
		slices.Sort(c.statuses)
		if !slices.Equal(got, c.statuses) {
			t.Errorf("%s %s answers %v, want exactly %v", c.method, c.path, got, c.statuses)
		}
		if op.Security != nil {
			t.Errorf("%s %s overrides the global security, want the session of every route", c.method, c.path)
		}
	}

	// Document requires every field, so a client never has to guess whether one is
	// absent or null.
	doc := spec.Components.Schemas["Document"].Value
	want := []string{"created_at", "id", "name", "page_count", "rejection_reason", "status"}
	got := append([]string(nil), doc.Required...)
	slices.Sort(got)
	if !slices.Equal(got, want) {
		t.Errorf("Document requires %v, want %v", got, want)
	}
}
