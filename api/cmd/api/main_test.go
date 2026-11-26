package main

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/metric/metricdata"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"

	"github.com/MarcosVOS/ia-study/api/internal/adapters/in/health"
	httpin "github.com/MarcosVOS/ia-study/api/internal/adapters/in/http"
	"github.com/MarcosVOS/ia-study/api/internal/app/account"
	"github.com/MarcosVOS/ia-study/api/internal/app/document"
	"github.com/MarcosVOS/ia-study/api/internal/app/events"
	"github.com/MarcosVOS/ia-study/api/internal/app/quiz"
	"github.com/MarcosVOS/ia-study/api/internal/app/subject"
	"github.com/MarcosVOS/ia-study/api/internal/telemetry"
)

// served is the Options every assembly has to carry: one service per aggregate. These
// tests are about the telemetry wiring and never reach a service, so the zero value of
// each is enough to get past the startup gate of handlers.
func served() httpin.Options {
	return httpin.Options{
		Accounts: &account.Service{}, Subjects: &subject.Service{}, Documents: &document.Service{},
		Quizzes: &quiz.Service{}, Events: events.NewHub(),
	}
}

func TestHealthNotInstrumented(t *testing.T) {
	spans := tracetest.NewInMemoryExporter()
	reader := sdkmetric.NewManualReader()
	var stdout bytes.Buffer
	tel, err := telemetry.New(context.Background(), telemetry.Options{
		Service: "api", Stdout: &stdout, SpanExporter: spans, MetricReader: reader,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer tel.Shutdown()
	ok := func(context.Context) error { return nil }
	public, internal, err := handlers(tel, served(), health.Checks{"postgres": ok, "storage": ok})
	if err != nil {
		t.Fatal(err)
	}

	signals := func() (nSpans, nPoints, nLines int) {
		var rm metricdata.ResourceMetrics
		if err := reader.Collect(context.Background(), &rm); err != nil {
			t.Fatal(err)
		}
		for _, sm := range rm.ScopeMetrics {
			for _, m := range sm.Metrics {
				if h, ok := m.Data.(metricdata.Histogram[float64]); ok && m.Name == "http.server.request.duration" {
					for _, dp := range h.DataPoints {
						nPoints += int(dp.Count)
					}
				}
			}
		}
		lines := strings.Count(stdout.String(), `"msg":"http request"`)
		return len(spans.GetSpans()), nPoints, lines
	}

	for _, path := range []string{"/healthz", "/readyz"} {
		internal.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, path, nil))
	}
	if s, p, l := signals(); s != 0 || p != 0 || l != 0 {
		t.Fatalf("health probes: %d spans, %d metric points, %d log lines; want 0", s, p, l)
	}
	public.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/anything", nil))
	if s, p, l := signals(); s != 1 || p != 1 || l != 1 {
		t.Fatalf("public request: %d spans, %d metric points, %d log lines; want 1 each", s, p, l)
	}
}

func TestProblemRequestIDMatchesTrace(t *testing.T) {
	spans := tracetest.NewInMemoryExporter()
	var stdout bytes.Buffer
	tel, err := telemetry.New(context.Background(), telemetry.Options{Service: "api", Stdout: &stdout, SpanExporter: spans})
	if err != nil {
		t.Fatal(err)
	}
	defer tel.Shutdown()
	public, _, err := handlers(tel, served(), health.Checks{})
	if err != nil {
		t.Fatal(err)
	}
	rec := httptest.NewRecorder()
	public.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/nope", nil))
	var problem struct {
		Code      string `json:"code"`
		RequestID string `json:"request_id"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &problem); err != nil || problem.Code != "not_found" {
		t.Fatalf("body %q: %v", rec.Body.String(), err)
	}
	if got := spans.GetSpans(); len(got) != 1 || got[0].SpanContext.TraceID().String() != problem.RequestID {
		t.Fatalf("problem request_id %q, spans %v", problem.RequestID, got)
	}
	var access map[string]any
	for _, line := range strings.Split(stdout.String(), "\n") {
		if strings.Contains(line, `"msg":"http request"`) {
			_ = json.Unmarshal([]byte(line), &access)
		}
	}
	if access["request_id"] != problem.RequestID {
		t.Fatalf("access log request_id %v, problem %q", access["request_id"], problem.RequestID)
	}
}

// TestOptionsCarrySubjects is the startup configuration of C17 of item 0009 and C25 of
// item 0011: each service is built once and reached by every assembly. The api cannot
// build a handler without one - handlers refuses the Options - so a route that would
// answer 500 is impossible, and the test harness of internal/adapters/in/http carries
// the same Options, which is what the HTTP checks exercise.
func TestOptionsCarrySubjects(t *testing.T) {
	tel, err := telemetry.New(context.Background(), telemetry.Options{Service: "api", Stdout: &bytes.Buffer{}})
	if err != nil {
		t.Fatal(err)
	}
	defer tel.Shutdown()

	if _, _, err := handlers(tel, served(), health.Checks{}); err != nil {
		t.Fatalf("Options carrying both services: %v, want nil", err)
	}

	for name, o := range map[string]httpin.Options{
		"no subjects":  {Accounts: &account.Service{}, Documents: &document.Service{}, Quizzes: &quiz.Service{}, Events: events.NewHub()},
		"no accounts":  {Subjects: &subject.Service{}, Documents: &document.Service{}, Quizzes: &quiz.Service{}, Events: events.NewHub()},
		"no documents": {Accounts: &account.Service{}, Subjects: &subject.Service{}, Quizzes: &quiz.Service{}, Events: events.NewHub()},
		"no quizzes":   {Accounts: &account.Service{}, Subjects: &subject.Service{}, Documents: &document.Service{}, Events: events.NewHub()},
		"no events":    {Accounts: &account.Service{}, Subjects: &subject.Service{}, Documents: &document.Service{}, Quizzes: &quiz.Service{}},
		"none":         {},
	} {
		public, internal, err := handlers(tel, o, health.Checks{})
		if err == nil {
			t.Errorf("%s: handlers returned no error, so the api would start and serve a route that answers 500", name)
			continue
		}
		if public != nil || internal != nil {
			t.Errorf("%s: handlers returned a handler alongside the error", name)
		}
		if !strings.Contains(err.Error(), "service") {
			t.Errorf("%s: error %q does not name what is missing", name, err)
		}
	}
	if err := (httpin.Options{Accounts: &account.Service{}, Documents: &document.Service{},
		Quizzes: &quiz.Service{}, Events: events.NewHub()}).Validate(); err == nil ||
		!strings.Contains(err.Error(), "subjects") {
		t.Errorf("Validate without the subject service: %v, want an error naming subjects", err)
	}
	if err := (httpin.Options{Accounts: &account.Service{}, Subjects: &subject.Service{},
		Quizzes: &quiz.Service{}, Events: events.NewHub()}).Validate(); err == nil ||
		!strings.Contains(err.Error(), "documents") {
		t.Errorf("Validate without the document service: %v, want an error naming documents", err)
	}
	// The channel of ADR-0018 is a service of the assembly like the others: without the
	// hub, GET /api/events would answer 500 to every tab instead of failing here.
	if err := (httpin.Options{
		Accounts: &account.Service{}, Subjects: &subject.Service{}, Documents: &document.Service{},
		Quizzes: &quiz.Service{},
	}).Validate(); err == nil || !strings.Contains(err.Error(), "events") {
		t.Errorf("Validate without the events hub: %v, want an error naming events", err)
	}
	// The sessions of item 0017 are a service of the assembly like the others.
	if err := (httpin.Options{
		Accounts: &account.Service{}, Subjects: &subject.Service{}, Documents: &document.Service{},
		Events: events.NewHub(),
	}).Validate(); err == nil || !strings.Contains(err.Error(), "quizzes") {
		t.Errorf("Validate without the quiz service: %v, want an error naming quizzes", err)
	}
}
