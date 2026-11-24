package jobs_test

import (
	"bytes"
	"context"
	"encoding/json"
	"maps"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"

	httpin "github.com/MarcosVOS/ia-study/api/internal/adapters/in/http"
	"github.com/MarcosVOS/ia-study/api/internal/adapters/in/jobs"
	"github.com/MarcosVOS/ia-study/api/internal/adapters/out/argon2"
	"github.com/MarcosVOS/ia-study/api/internal/adapters/out/pdftotext"
	"github.com/MarcosVOS/ia-study/api/internal/adapters/out/postgres"
	"github.com/MarcosVOS/ia-study/api/internal/adapters/out/s3"
	"github.com/MarcosVOS/ia-study/api/internal/app"
	"github.com/MarcosVOS/ia-study/api/internal/app/account"
	"github.com/MarcosVOS/ia-study/api/internal/app/document"
	"github.com/MarcosVOS/ia-study/api/internal/app/maintenance"
	"github.com/MarcosVOS/ia-study/api/internal/app/subject"
	"github.com/MarcosVOS/ia-study/api/internal/redact"
	"github.com/MarcosVOS/ia-study/api/internal/telemetry"
	"github.com/MarcosVOS/ia-study/api/internal/testsupport"
)

// The worker's River client (item 0007): queues, retention, workers, trace and secrets.

type mailer struct {
	mu   sync.Mutex
	sent []app.Message
}

func (m *mailer) Send(_ context.Context, msg app.Message) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.sent = append(m.sent, msg)
	return nil
}

func (m *mailer) messages() []app.Message {
	m.mu.Lock()
	defer m.mu.Unlock()
	return append([]app.Message(nil), m.sent...)
}

// stack is the api handler and the worker's River client on one test database, with
// in-memory logs and spans, as cmd/api and cmd/worker assemble them.
type stack struct {
	h         http.Handler
	pool      *pgxpool.Pool
	mail      *mailer
	store     app.ObjectStore
	stdout    *bytes.Buffer
	spans     *tracetest.InMemoryExporter
	metrics   *sdkmetric.ManualReader
	completed <-chan *river.Event
	// client is the worker's River client, for a test that needs a second run of a job
	// the scheduler only queues once.
	client *river.Client[pgx.Tx]
}

func newStack(t *testing.T) stack {
	t.Helper()
	s := stack{
		pool: testsupport.Postgres(t), mail: &mailer{}, stdout: &bytes.Buffer{},
		spans: tracetest.NewInMemoryExporter(), metrics: sdkmetric.NewManualReader(),
	}
	storage := testsupport.Storage(t)
	s.store = s3.NewStore(s3.NewClient(storage), storage.Bucket)
	tel, err := telemetry.New(context.Background(), telemetry.Options{
		Service: "api", Stdout: s.stdout, SpanExporter: s.spans, MetricReader: s.metrics,
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = tel.Shutdown() })
	uow, err := postgres.NewUnitOfWork(s.pool, postgres.Constraints)
	if err != nil {
		t.Fatal(err)
	}
	accounts, err := account.New(uow, argon2.Passwords{})
	if err != nil {
		t.Fatal(err)
	}
	documents := document.New(uow, s.store, pdftotext.Extractor{})
	s.h = tel.Middleware(httpin.NewPublicHandler(httpin.Options{
		Logger: tel.Logger(), Accounts: accounts, Subjects: subject.New(uow),
		Documents: documents, InsecureCookie: true,
	}))

	client, err := jobs.NewClient(s.pool, jobs.Options{
		Queues:      map[string]int{"email": 4, "documents": 4},
		Resets:      account.NewResets(uow, s.mail, "http://localhost:5173"),
		Documents:   documents,
		Maintenance: maintenance.New(uow, s.store, nil),
		Logger:      tel.Logger(),
	})
	if err != nil {
		t.Fatal(err)
	}
	s.client = client
	completed, unsubscribe := client.Subscribe(river.EventKindJobCompleted)
	t.Cleanup(unsubscribe)
	s.completed = completed
	ctx, cancel := context.WithCancel(context.Background())
	if err := client.Start(ctx); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		stop, done := context.WithTimeout(context.Background(), 10*time.Second)
		defer done()
		_ = client.Stop(stop)
		cancel()
	})
	return s
}

func (s stack) post(t *testing.T, path string, body any) *httptest.ResponseRecorder {
	t.Helper()
	b, _ := json.Marshal(body)
	req := httptest.NewRequest("POST", path, bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	s.h.ServeHTTP(rec, req)
	return rec
}

// waitForMail waits for River to report n password_reset_email jobs completed, then
// returns the messages sent; it fails if that takes 15 seconds.
func (s stack) waitForMail(t *testing.T, n int) []app.Message {
	t.Helper()
	timeout := time.After(15 * time.Second)
	for done := 0; done < n; {
		select {
		case ev := <-s.completed:
			if ev.Job.Kind == "password_reset_email" {
				done++
			}
		case <-timeout:
			t.Fatalf("%d password_reset_email jobs completed after 15 s, want %d", done, n)
		}
	}
	return s.mail.messages()
}

var linkRE = regexp.MustCompile(`http://localhost:5173/nova-senha#token=([A-Za-z0-9_-]{43})`)

func TestClientConfig(t *testing.T) {
	c, err := jobs.Config(jobs.Options{Queues: map[string]int{"email": 4, "documents": 2}})
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]int{}
	for name, q := range c.Queues {
		got[name] = q.MaxWorkers
	}
	if !maps.Equal(got, map[string]int{"email": 4, "documents": 2}) {
		t.Errorf("queues %v, want email=4 documents=2", got)
	}
	week := 7 * 24 * time.Hour
	if c.CompletedJobRetentionPeriod != week || c.CancelledJobRetentionPeriod != week || c.DiscardedJobRetentionPeriod != week {
		t.Errorf("retention completed %v cancelled %v discarded %v, want 7 days each",
			c.CompletedJobRetentionPeriod, c.CancelledJobRetentionPeriod, c.DiscardedJobRetentionPeriod)
	}

	// Both kinds have a worker: a request for an account ends in one email.
	s := newStack(t)
	if r := s.post(t, "/api/users", map[string]string{"email": "ana@x.com", "password": "12345678"}); r.Code != 201 {
		t.Fatalf("sign up: %d", r.Code)
	}
	if r := s.post(t, "/api/password_resets", map[string]string{"email": "ana@x.com"}); r.Code != 202 {
		t.Fatalf("ask for a link: %d", r.Code)
	}
	if msgs := s.waitForMail(t, 1); msgs[0].To != "ana@x.com" {
		t.Errorf("email to %q, want ana@x.com", msgs[0].To)
	}
}

func TestTracePropagation(t *testing.T) {
	s := newStack(t)
	if r := s.post(t, "/api/users", map[string]string{"email": "ana@x.com", "password": "12345678"}); r.Code != 201 {
		t.Fatalf("sign up: %d", r.Code)
	}
	s.spans.Reset()
	if r := s.post(t, "/api/password_resets", map[string]string{"email": "ana@x.com"}); r.Code != 202 {
		t.Fatalf("ask for a link: %d", r.Code)
	}
	s.waitForMail(t, 1)

	// Both job spans ended before River reported the jobs completed.
	var request, first, second sdktrace.ReadOnlySpan
	for _, sp := range s.spans.GetSpans().Snapshots() {
		switch {
		case sp.Name() == "password_reset_request":
			first = sp
		case sp.Name() == "password_reset_email":
			second = sp
		case !sp.Parent().SpanID().IsValid() && strings.Contains(sp.Name(), "password_resets"):
			request = sp
		}
	}
	if request == nil || first == nil || second == nil {
		var names []string
		for _, sp := range s.spans.GetSpans().Snapshots() {
			names = append(names, sp.Name())
		}
		t.Fatalf("spans %v: want the request's and both jobs'", names)
	}
	trace := request.SpanContext().TraceID()
	if first.SpanContext().TraceID() != trace || second.SpanContext().TraceID() != trace {
		t.Errorf("trace ids: request %s, request job %s, email job %s; want one trace",
			trace, first.SpanContext().TraceID(), second.SpanContext().TraceID())
	}
	if first.Parent().SpanID() != request.SpanContext().SpanID() {
		t.Errorf("request job's parent %s, want the request's span %s", first.Parent().SpanID(), request.SpanContext().SpanID())
	}
}

func TestSecretsNotInTelemetry(t *testing.T) {
	s := newStack(t)
	const email = "ana@x.com"
	if r := s.post(t, "/api/users", map[string]string{"email": email, "password": "12345678"}); r.Code != 201 {
		t.Fatalf("sign up: %d", r.Code)
	}
	s.stdout.Reset()
	s.spans.Reset()

	if r := s.post(t, "/api/password_resets", map[string]string{"email": email}); r.Code != 202 {
		t.Fatalf("ask for a link: %d", r.Code)
	}
	msg := s.waitForMail(t, 1)[0]
	m := linkRE.FindStringSubmatch(msg.Text)
	if m == nil {
		t.Fatalf("no link in %q", msg.Text)
	}
	link, token := m[0], m[1]
	if r := s.post(t, "/api/password_resets/verification", map[string]string{"token": token}); r.Code != 204 {
		t.Fatalf("verify: %d", r.Code)
	}
	if r := s.post(t, "/api/password_resets/redemption", map[string]string{"token": token, "password": "nova-senha"}); r.Code != 201 {
		t.Fatalf("redeem: %d", r.Code)
	}

	var out strings.Builder
	out.WriteString(s.stdout.String())
	spans := s.spans.GetSpans().Snapshots()
	if len(spans) < 5 {
		t.Fatalf("%d spans, want at least the 4 requests' and the 2 jobs'", len(spans))
	}
	for _, sp := range spans {
		out.WriteString(sp.Name() + "\n")
		for _, kv := range sp.Attributes() {
			out.WriteString(string(kv.Key) + "=" + kv.Value.String() + "\n")
		}
		for _, ev := range sp.Events() {
			out.WriteString(ev.Name + "\n")
			for _, kv := range ev.Attributes {
				out.WriteString(string(kv.Key) + "=" + kv.Value.String() + "\n")
			}
		}
	}
	all := out.String()
	if s.stdout.Len() == 0 {
		t.Fatal("no log record written: the search below would prove nothing")
	}
	for label, secret := range map[string]string{"token": token, "link": link, "clear email": email} {
		if strings.Contains(all, secret) {
			t.Errorf("the %s appears in the logs or spans", label)
		}
	}
	if !strings.Contains(all, redact.Email(email)) {
		t.Errorf("the masked email %q appears nowhere: want it at least once", redact.Email(email))
	}
}
