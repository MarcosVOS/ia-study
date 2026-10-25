package main

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/metric/metricdata"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"

	"github.com/MarcosVOS/ia-study/api/internal/adapters/in/health"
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
	public, internal := handlers(tel, health.Checks{"postgres": ok, "storage": ok})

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
