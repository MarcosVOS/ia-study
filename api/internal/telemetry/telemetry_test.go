package telemetry

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
	"time"

	"go.opentelemetry.io/otel/attribute"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/metric/metricdata"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
	"go.opentelemetry.io/otel/trace"
)

type harness struct {
	tel    *Telemetry
	spans  *tracetest.InMemoryExporter
	reader *sdkmetric.ManualReader
	stdout *bytes.Buffer
}

func newHarness(t *testing.T) harness {
	t.Helper()
	h := harness{spans: tracetest.NewInMemoryExporter(), reader: sdkmetric.NewManualReader(), stdout: &bytes.Buffer{}}
	tel, err := New(context.Background(), Options{
		Service: "api", Stdout: h.stdout, SpanExporter: h.spans, MetricReader: h.reader,
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = tel.Shutdown() })
	h.tel = tel
	return h
}

// handler serves GET /things/{id}; every other path is a 404 from the mux.
func (h harness) handler(inner http.HandlerFunc) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /things/{id}", inner)
	return h.tel.Middleware(mux)
}

func serve(h http.Handler, path string) int {
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
	return rec.Code
}

func (h harness) lines(t *testing.T) []map[string]any {
	t.Helper()
	var out []map[string]any
	sc := bufio.NewScanner(bytes.NewReader(h.stdout.Bytes()))
	for sc.Scan() {
		var m map[string]any
		if err := json.Unmarshal(sc.Bytes(), &m); err != nil {
			t.Fatalf("stdout line is not JSON: %q", sc.Text())
		}
		out = append(out, m)
	}
	return out
}

func (h harness) accessLines(t *testing.T) []map[string]any {
	var out []map[string]any
	for _, m := range h.lines(t) {
		if m["msg"] == "http request" {
			out = append(out, m)
		}
	}
	return out
}

func noContent(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusNoContent) }

func TestHTTPRequestSpan(t *testing.T) {
	h := newHarness(t)
	srv := h.handler(noContent)
	serve(srv, "/things/1")
	serve(srv, "/nope")
	spans := h.spans.GetSpans()
	if len(spans) != 2 {
		t.Fatalf("got %d spans, want 2", len(spans))
	}
	if spans[0].Name != "GET /things/{id}" || spans[0].SpanKind != trace.SpanKindServer {
		t.Errorf("matched route: name %q kind %v", spans[0].Name, spans[0].SpanKind)
	}
	if spans[1].Name != "GET" {
		t.Errorf("unmatched route: name %q, want GET", spans[1].Name)
	}
}

func TestHTTPRequestDurationMetric(t *testing.T) {
	h := newHarness(t)
	serve(h.handler(noContent), "/things/1")
	var rm metricdata.ResourceMetrics
	if err := h.reader.Collect(context.Background(), &rm); err != nil {
		t.Fatal(err)
	}
	for _, sm := range rm.ScopeMetrics {
		for _, m := range sm.Metrics {
			if m.Name != "http.server.request.duration" {
				continue
			}
			if m.Unit != "s" {
				t.Errorf("unit %q, want s", m.Unit)
			}
			hist, ok := m.Data.(metricdata.Histogram[float64])
			if !ok || len(hist.DataPoints) != 1 {
				t.Fatalf("want one histogram point, got %#v", m.Data)
			}
			dp := hist.DataPoints[0]
			route, _ := dp.Attributes.Value(attribute.Key("http.route"))
			status, _ := dp.Attributes.Value(attribute.Key("http.response.status_code"))
			if route.AsString() != "/things/{id}" || status.AsInt64() != 204 || dp.Count != 1 {
				t.Fatalf("route %q status %d count %d", route.AsString(), status.AsInt64(), dp.Count)
			}
			return
		}
	}
	t.Fatal("http.server.request.duration not recorded")
}

func TestHTTPAccessLog(t *testing.T) {
	h := newHarness(t)
	serve(h.handler(noContent), "/things/1")
	lines := h.accessLines(t)
	if len(lines) != 1 {
		t.Fatalf("got %d access lines, want 1", len(lines))
	}
	l := lines[0]
	if l["method"] != "GET" || l["route"] != "/things/{id}" || l["status"] != float64(204) {
		t.Errorf("fields: %v", l)
	}
	if _, ok := l["duration_ms"].(float64); !ok {
		t.Errorf("duration_ms missing or not a number: %v", l)
	}
	if _, ok := l["request_id"].(string); !ok {
		t.Errorf("request_id missing: %v", l)
	}
}

func TestRequestIDIsTraceID(t *testing.T) {
	h := newHarness(t)
	serve(h.handler(func(w http.ResponseWriter, r *http.Request) {
		h.tel.Logger().InfoContext(r.Context(), "inside the handler")
	}), "/things/1")
	spans := h.spans.GetSpans()
	if len(spans) != 1 {
		t.Fatalf("got %d spans", len(spans))
	}
	want := spans[0].SpanContext.TraceID().String()
	wantSpan := spans[0].SpanContext.SpanID().String()
	hex32 := regexp.MustCompile(`^[0-9a-f]{32}$`)
	var seen int
	for _, l := range h.lines(t) {
		if l["msg"] != "inside the handler" && l["msg"] != "http request" {
			continue
		}
		seen++
		id, _ := l["request_id"].(string)
		if id != want || !hex32.MatchString(id) {
			t.Errorf("%s: request_id %q, trace id %q", l["msg"], id, want)
		}
		if l["span_id"] != wantSpan {
			t.Errorf("%s: span_id %v, span id %q", l["msg"], l["span_id"], wantSpan)
		}
	}
	if seen != 2 {
		t.Fatalf("saw %d request-scoped lines, want 2", seen)
	}
}

func TestNoExporterWithoutEndpoint(t *testing.T) {
	for _, endpoint := range []string{"", "   "} {
		tel, err := New(context.Background(), Options{Service: "api", Endpoint: endpoint, Stdout: &bytes.Buffer{}})
		if err != nil {
			t.Fatal(err)
		}
		if tel.otlpSpans != nil || tel.otlpMetrics != nil || tel.otlpLogs != nil || tel.logs != nil || tel.Exporting() {
			t.Errorf("endpoint %q: an OTLP exporter was created", endpoint)
		}
		_ = tel.Shutdown()
	}
	tel, err := New(context.Background(), Options{Service: "api", Endpoint: "http://127.0.0.1:1", Stdout: &bytes.Buffer{}})
	if err != nil {
		t.Fatal(err)
	}
	defer tel.Shutdown()
	if tel.otlpSpans == nil || tel.otlpMetrics == nil || tel.otlpLogs == nil || !tel.Exporting() {
		t.Error("endpoint set: the three OTLP exporters were not created")
	}
}

// silentCollector accepts connections and never replies.
func silentCollector(t *testing.T) string {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ln.Close() })
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			defer c.Close()
		}
	}()
	return "http://" + ln.Addr().String()
}

func TestUnreachableEndpointDoesNotChangeResponse(t *testing.T) {
	endpoints := map[string]string{"refused": "http://127.0.0.1:1", "silent": silentCollector(t)}
	for name, endpoint := range endpoints {
		tel, err := New(context.Background(), Options{Service: "api", Endpoint: endpoint, Stdout: &bytes.Buffer{}})
		if err != nil {
			t.Fatal(err)
		}
		mux := http.NewServeMux()
		mux.HandleFunc("GET /things/{id}", func(w http.ResponseWriter, r *http.Request) {
			tel.Logger().InfoContext(r.Context(), "inside")
			w.WriteHeader(http.StatusNoContent)
		})
		start := time.Now()
		code := serve(tel.Middleware(mux), "/things/1")
		elapsed := time.Since(start)
		if code != http.StatusNoContent {
			t.Errorf("%s collector: status %d, want 204", name, code)
		}
		if elapsed >= time.Second {
			t.Errorf("%s collector: request took %v, want < 1s", name, elapsed)
		}
		go tel.Shutdown() // bounded by C10; not waited for here
	}
}

func TestShutdownBounded(t *testing.T) {
	tel, err := New(context.Background(), Options{Service: "api", Endpoint: silentCollector(t), Stdout: &bytes.Buffer{}})
	if err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /things/{id}", noContent)
	serve(tel.Middleware(mux), "/things/1")
	start := time.Now()
	_ = tel.Shutdown()
	if d := time.Since(start); d > 5500*time.Millisecond {
		t.Fatalf("shutdown took %v, want <= 5.5s", d)
	}
}

func TestSpanExportRedacts(t *testing.T) {
	h := newHarness(t)
	values := map[string]string{
		"password": "p-secret", "session_id": "s-secret", "reset_link": "https://x/reset/r-secret",
		"pdf_text": "t-secret", "ai_prompt": "q-secret", "ai_response": "a-secret", "email": "ana@example.com",
	}
	serve(h.handler(func(w http.ResponseWriter, r *http.Request) {
		span := trace.SpanFromContext(r.Context())
		for k, v := range values {
			span.SetAttributes(attribute.String(k, v))
		}
	}), "/things/1")
	spans := h.spans.GetSpans()
	if len(spans) != 1 {
		t.Fatalf("got %d spans", len(spans))
	}
	got := map[string]string{}
	for _, kv := range spans[0].Attributes {
		got[string(kv.Key)] = kv.Value.String()
		for _, v := range values {
			if strings.Contains(kv.Value.String(), v) {
				t.Errorf("attribute %s leaks %q", kv.Key, v)
			}
		}
	}
	for k := range values {
		want := "[REDACTED]"
		if k == "email" {
			want = "a***@example.com"
		}
		if got[k] != want {
			t.Errorf("%s = %q, want %q", k, got[k], want)
		}
	}
}
