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
	"github.com/MarcosVOS/ia-study/api/internal/telemetry"
)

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
	public, internal := handlers(tel, httpin.Options{}, health.Checks{"postgres": ok, "storage": ok})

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
	public, _ := handlers(tel, httpin.Options{}, health.Checks{})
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
