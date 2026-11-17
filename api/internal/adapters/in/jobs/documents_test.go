package jobs_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
	"uuid"

	"go.opentelemetry.io/otel/sdk/metric/metricdata"

	"github.com/MarcosVOS/ia-study/api/internal/adapters/in/jobs"
	"github.com/MarcosVOS/ia-study/api/internal/app/document"
	"github.com/MarcosVOS/ia-study/api/internal/testsupport"
)

// The documents worker (item 0011): the whole path of US-10, from the upload to the PDF
// being ready or rejected, with the real storage, the real queue and the real pdftotext
// (ADR-0017).

// doc is what the api answers about a PDF, as openapi.yaml declares it.
type doc struct {
	ID              string  `json:"id"`
	Name            string  `json:"name"`
	Status          string  `json:"status"`
	RejectionReason *string `json:"rejection_reason"`
	PageCount       *int    `json:"page_count"`
}

func (s stack) signUp(t *testing.T, email string) (cookie string) {
	t.Helper()
	r := s.post(t, "/api/users", map[string]string{"email": email, "password": "password1"})
	if r.Code != 201 {
		t.Fatalf("sign up: status %d body %s", r.Code, r.Body)
	}
	for _, c := range r.Result().Cookies() {
		if c.Name == "session" {
			return c.Value
		}
	}
	t.Fatal("sign up answered no session cookie")
	return ""
}

func (s stack) subject(t *testing.T, cookie, name string) string {
	t.Helper()
	req := httptest.NewRequest("POST", "/api/subjects", strings.NewReader(fmt.Sprintf(`{"name":%q}`, name)))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Cookie", "session="+cookie)
	rec := httptest.NewRecorder()
	s.h.ServeHTTP(rec, req)
	if rec.Code != 201 {
		t.Fatalf("create subject: status %d body %s", rec.Code, rec.Body)
	}
	var out struct{ ID string }
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	return out.ID
}

// upload sends one PDF and answers the PDF the api created, still processing.
func (s stack) upload(t *testing.T, cookie, subjectID, name string, data []byte) doc {
	t.Helper()
	body, contentType := testsupport.Multipart(t, "file", name, data)
	req := httptest.NewRequest("POST", "/api/subjects/"+subjectID+"/documents", strings.NewReader(string(body)))
	req.Header.Set("Content-Type", contentType)
	req.Header.Set("Cookie", "session="+cookie)
	rec := httptest.NewRecorder()
	s.h.ServeHTTP(rec, req)
	if rec.Code != 201 {
		t.Fatalf("upload %s: status %d body %s", name, rec.Code, rec.Body)
	}
	var out doc
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	if out.Status != "processing" {
		t.Fatalf("upload %s answered status %q, want processing", name, out.Status)
	}
	return out
}

// settled waits until the PDF leaves processing, which is what RNF-05 bounds.
func (s stack) settled(t *testing.T, cookie, id string) doc {
	t.Helper()
	deadline := time.Now().Add(30 * time.Second)
	for {
		req := httptest.NewRequest("GET", "/api/documents/"+id, nil)
		req.Header.Set("Cookie", "session="+cookie)
		rec := httptest.NewRecorder()
		s.h.ServeHTTP(rec, req)
		if rec.Code != 200 {
			t.Fatalf("read %s: status %d body %s", id, rec.Code, rec.Body)
		}
		var out doc
		if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
			t.Fatal(err)
		}
		if out.Status != "processing" {
			return out
		}
		if time.Now().After(deadline) {
			t.Fatalf("%s is still processing after 30 s", id)
		}
		time.Sleep(50 * time.Millisecond)
	}
}

func (s stack) pageCount(t *testing.T, id string) int {
	t.Helper()
	var n int
	if err := s.pool.QueryRow(context.Background(),
		`SELECT count(*)::int FROM pages WHERE document_id = $1::uuid`, id).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func texts(n int) []string {
	out := make([]string, n)
	for i := range out {
		out[i] = fmt.Sprintf("Pagina %d: qualidade de software, metricas e criterios de aceite", i+1)
	}
	return out
}

func TestProcessDocument(t *testing.T) {
	t.Run("ready", func(t *testing.T) {
		s := newStack(t)
		cookie := s.signUp(t, "ready@x.com")
		id := s.subject(t, cookie, "Gestão e Qualidade de Software")
		created := s.upload(t, cookie, id, "aula-01.pdf", testsupport.PDF(texts(3)...))

		got := s.settled(t, cookie, created.ID)
		if got.Status != "ready" || got.PageCount == nil || *got.PageCount != 3 || got.RejectionReason != nil {
			t.Fatalf("after processing: %+v, want ready with 3 pages and no reason", got)
		}
		if n := s.pageCount(t, created.ID); n != 3 {
			t.Errorf("%d pages rows, want 3", n)
		}
		// Invariant 19: numbered 1 to page_count, each with the text of its own page.
		rows, err := s.pool.Query(context.Background(),
			`SELECT number, text FROM pages WHERE document_id = $1::uuid ORDER BY number`, created.ID)
		if err != nil {
			t.Fatal(err)
		}
		defer rows.Close()
		want := 1
		for rows.Next() {
			var number int
			var text string
			if err := rows.Scan(&number, &text); err != nil {
				t.Fatal(err)
			}
			if number != want {
				t.Errorf("page number %d, want %d", number, want)
			}
			if !strings.Contains(text, fmt.Sprintf("Pagina %d:", want)) {
				t.Errorf("page %d holds %q, want the text of page %d", number, text, want)
			}
			want++
		}
	})

	t.Run("scanned", func(t *testing.T) {
		s := newStack(t)
		cookie := s.signUp(t, "scanned@x.com")
		id := s.subject(t, cookie, "Gestão e Qualidade de Software")
		created := s.upload(t, cookie, id, "digitalizado.pdf", testsupport.ScannedPDF(15))

		got := s.settled(t, cookie, created.ID)
		if got.Status != "rejected" || got.RejectionReason == nil || *got.RejectionReason != "scanned" {
			t.Fatalf("after processing: %+v, want rejected as scanned", got)
		}
		if got.PageCount != nil {
			t.Errorf("page_count %v on a rejected PDF, want null", *got.PageCount)
		}
		if n := s.pageCount(t, created.ID); n != 0 {
			t.Errorf("%d pages rows of a scanned PDF, want 0", n)
		}
	})

	t.Run("too_many_pages", func(t *testing.T) {
		s := newStack(t)
		cookie := s.signUp(t, "many@x.com")
		id := s.subject(t, cookie, "Gestão e Qualidade de Software")
		created := s.upload(t, cookie, id, "apostila.pdf", testsupport.PDF(texts(301)...))

		got := s.settled(t, cookie, created.ID)
		if got.Status != "rejected" || got.RejectionReason == nil || *got.RejectionReason != "too_many_pages" {
			t.Fatalf("after processing: %+v, want rejected as too_many_pages", got)
		}
		if n := s.pageCount(t, created.ID); n != 0 {
			t.Errorf("%d pages rows of a PDF over the limit, want 0: its text must not be extracted", n)
		}
	})

	t.Run("at_the_page_limit", func(t *testing.T) {
		s := newStack(t)
		cookie := s.signUp(t, "limit@x.com")
		id := s.subject(t, cookie, "Gestão e Qualidade de Software")
		created := s.upload(t, cookie, id, "apostila.pdf", testsupport.PDF(texts(300)...))

		got := s.settled(t, cookie, created.ID)
		if got.Status != "ready" || got.PageCount == nil || *got.PageCount != 300 {
			t.Fatalf("after processing: %+v, want ready with 300 pages", got)
		}
	})

	t.Run("password_protected", func(t *testing.T) {
		s := newStack(t)
		cookie := s.signUp(t, "password@x.com")
		id := s.subject(t, cookie, "Gestão e Qualidade de Software")
		created := s.upload(t, cookie, id, "protegido.pdf", encrypted(t))

		got := s.settled(t, cookie, created.ID)
		if got.Status != "rejected" || got.RejectionReason == nil || *got.RejectionReason != "password_protected" {
			t.Fatalf("after processing: %+v, want rejected as password_protected", got)
		}
	})

	t.Run("corrupted", func(t *testing.T) {
		s := newStack(t)
		cookie := s.signUp(t, "corrupted@x.com")
		id := s.subject(t, cookie, "Gestão e Qualidade de Software")
		whole := testsupport.PDF(texts(5)...)
		created := s.upload(t, cookie, id, "cortado.pdf", whole[:len(whole)/2])

		got := s.settled(t, cookie, created.ID)
		if got.Status != "rejected" || got.RejectionReason == nil || *got.RejectionReason != "corrupted" {
			t.Fatalf("after processing: %+v, want rejected as corrupted", got)
		}
	})

	t.Run("document_gone", func(t *testing.T) {
		s := newStack(t)
		// A job whose PDF was deleted while it waited: nothing to write, and the job
		// finishes (US-12).
		s.enqueue(t, uuid.NewV7(), 0)
		s.waitForDocumentJobs(t, 1)
	})

	t.Run("rerun_is_idempotent", func(t *testing.T) {
		s := newStack(t)
		cookie := s.signUp(t, "rerun@x.com")
		id := s.subject(t, cookie, "Gestão e Qualidade de Software")
		created := s.upload(t, cookie, id, "aula-01.pdf", testsupport.PDF(texts(4)...))
		if got := s.settled(t, cookie, created.ID); got.Status != "ready" {
			t.Fatalf("first run: %+v, want ready", got)
		}

		docID, err := uuid.Parse(created.ID)
		if err != nil {
			t.Fatal(err)
		}
		s.enqueue(t, docID, 0)
		s.waitForDocumentJobs(t, 2)
		if n := s.pageCount(t, created.ID); n != 4 {
			t.Errorf("%d pages rows after running the job twice, want 4", n)
		}
		if got := s.settled(t, cookie, created.ID); got.PageCount == nil || *got.PageCount != 4 {
			t.Errorf("after the second run: %+v, want 4 pages", got)
		}
	})

	t.Run("processing_failed_on_last_attempt", func(t *testing.T) {
		s := newStack(t)
		cookie := s.signUp(t, "failed@x.com")
		id := s.subject(t, cookie, "Gestão e Qualidade de Software")
		// A row with no object behind it: the storage read fails, which is the
		// extraction failing and not the PDF (ADR-0008, rule 5).
		docID := s.orphan(t, id, "sem-objeto.pdf")

		// With attempts left, the PDF stays processing and the job runs again.
		s.enqueue(t, docID, 0)
		time.Sleep(2 * time.Second)
		if status := s.status(t, docID); status != "processing" {
			t.Fatalf("status %q after a failure with attempts left, want processing", status)
		}

		// On the last attempt, the student sees a PDF that could not be processed.
		s.enqueue(t, docID, 2)
		deadline := time.Now().Add(30 * time.Second)
		for s.status(t, docID) == "processing" {
			if time.Now().After(deadline) {
				t.Fatal("the PDF is still processing 30 s after its last attempt")
			}
			time.Sleep(50 * time.Millisecond)
		}
		var reason string
		if err := s.pool.QueryRow(context.Background(),
			`SELECT coalesce(rejection_reason, '') FROM documents WHERE id = $1`, docID).Scan(&reason); err != nil {
			t.Fatal(err)
		}
		if reason != "processing_failed" {
			t.Errorf("reason %q after the last attempt, want processing_failed", reason)
		}
		_ = cookie
	})
}

// TestProcessDocumentRecordsDuration is the metric of RNF-05: one observation per PDF
// that reached a terminal state, with that state as an attribute (door 5).
func TestProcessDocumentRecordsDuration(t *testing.T) {
	s := newStack(t)
	cookie := s.signUp(t, "metric@x.com")
	id := s.subject(t, cookie, "Gestão e Qualidade de Software")
	ready := s.upload(t, cookie, id, "aula-01.pdf", testsupport.PDF(texts(2)...))
	scanned := s.upload(t, cookie, id, "digitalizado.pdf", testsupport.ScannedPDF(3))
	if got := s.settled(t, cookie, ready.ID); got.Status != "ready" {
		t.Fatalf("%+v, want ready", got)
	}
	if got := s.settled(t, cookie, scanned.ID); got.Status != "rejected" {
		t.Fatalf("%+v, want rejected", got)
	}

	var data metricdata.ResourceMetrics
	if err := s.metrics.Collect(context.Background(), &data); err != nil {
		t.Fatal(err)
	}
	counts := map[string]uint64{}
	var unit string
	for _, scope := range data.ScopeMetrics {
		for _, m := range scope.Metrics {
			if m.Name != jobs.DurationMetric {
				continue
			}
			unit = m.Unit
			hist, ok := m.Data.(metricdata.Histogram[float64])
			if !ok {
				t.Fatalf("%s is %T, want a float histogram: a p95 cannot be read from anything else", m.Name, m.Data)
			}
			for _, point := range hist.DataPoints {
				status, ok := point.Attributes.Value("status")
				if !ok {
					t.Errorf("a data point of %s carries no status attribute", m.Name)
					continue
				}
				counts[status.AsString()] += point.Count
				if point.Sum <= 0 {
					t.Errorf("status %s recorded %v seconds, want a positive duration", status.AsString(), point.Sum)
				}
			}
		}
	}
	if unit != "s" {
		t.Errorf("unit %q, want s: RNF-05 is stated in seconds", unit)
	}
	if counts["ready"] != 1 || counts["rejected"] != 1 {
		t.Errorf("observations %v, want one ready and one rejected", counts)
	}
}

// TestConfigRegistersDocumentWorker is the startup configuration of the queue: the
// worker's River config serves it, and the environment of the DEV worker asks for it.
func TestConfigRegistersDocumentWorker(t *testing.T) {
	c, err := jobs.Config(jobs.Options{Queues: map[string]int{"documents": 4, "email": 4}})
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := c.Queues["documents"]; !ok {
		t.Errorf("queues %v, want the documents queue", c.Queues)
	}
	if c.Workers == nil {
		t.Fatal("the config registers no workers")
	}

	// The queue a worker process serves comes from the environment (ADR-0005), so a
	// config that knows the kind and an environment that does not would leave every
	// upload processing for ever.
	data, err := os.ReadFile(filepath.Join("..", "..", "..", "..", "..", ".env.example"))
	if err != nil {
		t.Fatal(err)
	}
	var queues string
	for line := range strings.Lines(string(data)) {
		if rest, ok := strings.CutPrefix(strings.TrimSpace(line), "WORKER_QUEUES="); ok {
			queues = rest
		}
	}
	if !strings.Contains(queues, "documents=") {
		t.Errorf("WORKER_QUEUES in .env.example is %q, want the documents queue in it", queues)
	}
}

// enqueue inserts a document.process job straight into River's table, with attempt
// already spent, which is how a last attempt is reached without waiting for the backoff
// of the two before it.
func (s stack) enqueue(t *testing.T, id uuid.UUID, attempt int) {
	t.Helper()
	args, err := json.Marshal(document.Process{DocumentID: id})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.pool.Exec(context.Background(),
		`INSERT INTO river_job (state, queue, kind, args, attempt, max_attempts, scheduled_at)
		 VALUES ('available', 'documents', $1, $2, $3, 3, now())`,
		document.Process{}.Kind(), args, attempt); err != nil {
		t.Fatal(err)
	}
}

// orphan inserts a PDF whose object was never stored, to make the extraction fail for a
// reason that is not the PDF.
func (s stack) orphan(t *testing.T, subjectID, name string) uuid.UUID {
	t.Helper()
	id := uuid.NewV7()
	if _, err := s.pool.Exec(context.Background(),
		`INSERT INTO documents (id, subject_id, name) VALUES ($1, $2::uuid, $3)`, id, subjectID, name); err != nil {
		t.Fatal(err)
	}
	return id
}

func (s stack) status(t *testing.T, id uuid.UUID) string {
	t.Helper()
	var status string
	if err := s.pool.QueryRow(context.Background(),
		`SELECT status FROM documents WHERE id = $1`, id).Scan(&status); err != nil {
		t.Fatal(err)
	}
	return status
}

// waitForDocumentJobs waits until n document.process jobs have completed.
func (s stack) waitForDocumentJobs(t *testing.T, n int) {
	t.Helper()
	deadline := time.Now().Add(30 * time.Second)
	for {
		var done int
		if err := s.pool.QueryRow(context.Background(),
			`SELECT count(*)::int FROM river_job WHERE kind = $1 AND state = 'completed'`,
			document.Process{}.Kind()).Scan(&done); err != nil {
			t.Fatal(err)
		}
		if done >= n {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("%d document.process jobs completed after 30 s, want %d", done, n)
		}
		time.Sleep(50 * time.Millisecond)
	}
}

// encrypted is a PDF that needs a password to open, built with qpdf. The tool is not a
// dependency of the project, so the test skips where it is missing instead of claiming a
// refusal nobody checked.
func encrypted(t *testing.T) []byte {
	t.Helper()
	if _, err := exec.LookPath("qpdf"); err != nil {
		t.Skip("qpdf is not installed: the password-protected PDF cannot be built here")
	}
	dir := t.TempDir()
	in, out := filepath.Join(dir, "plain.pdf"), filepath.Join(dir, "protected.pdf")
	if err := os.WriteFile(in, testsupport.PDF(texts(2)...), 0o600); err != nil {
		t.Fatal(err)
	}
	if msg, err := exec.Command("qpdf", "--encrypt", "senha", "senha", "256", "--", in, out).CombinedOutput(); err != nil {
		t.Fatalf("qpdf: %v\n%s", err, msg)
	}
	data, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	return data
}
