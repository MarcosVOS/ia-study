package telemetry

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
	collogs "go.opentelemetry.io/proto/otlp/collector/logs/v1"
	coltrace "go.opentelemetry.io/proto/otlp/collector/trace/v1"
	"google.golang.org/protobuf/proto"
)

var sensitiveValues = map[string]string{
	"password": "p-secret", "session_id": "s-secret", "reset_link": "https://x/reset/r-secret",
	"pdf_text": "t-secret", "ai_prompt": "q-secret", "ai_response": "a-secret", "email": "ana@example.com",
}

func wantValue(key string) string {
	if key == "email" {
		return "a***@example.com"
	}
	return "[REDACTED]"
}

// The logger the executables use (Telemetry.Logger) applies the rule, not only a
// handler built by hand.
func TestProcessLoggerRedacts(t *testing.T) {
	h := newHarness(t)
	args := []any{}
	for k, v := range sensitiveValues {
		args = append(args, k, v)
	}
	h.tel.Logger().Info("process logger", args...)
	line := h.stdout.String()
	for k, v := range sensitiveValues {
		if strings.Contains(line, v) {
			t.Errorf("%s leaks %q: %s", k, v, line)
		}
		if !strings.Contains(line, `"`+k+`":"`+wantValue(k)+`"`) {
			t.Errorf("%s is not %q: %s", k, wantValue(k), line)
		}
	}
}

// The real OTLP path (the exporters the executables create) carries redacted span
// and log attributes.
func TestOTLPExportRedacts(t *testing.T) {
	var mu sync.Mutex
	bodies := map[string][][]byte{}
	collector := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		mu.Lock()
		bodies[r.URL.Path] = append(bodies[r.URL.Path], b)
		mu.Unlock()
		w.Header().Set("Content-Type", "application/x-protobuf")
	}))
	defer collector.Close()

	tel, err := New(context.Background(), Options{Service: "api", Endpoint: collector.URL, Stdout: &bytes.Buffer{}})
	if err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /things/{id}", func(w http.ResponseWriter, r *http.Request) {
		span := trace.SpanFromContext(r.Context())
		args := []any{}
		for k, v := range sensitiveValues {
			span.SetAttributes(attribute.String(k, v))
			args = append(args, k, v)
		}
		tel.Logger().InfoContext(r.Context(), "inside", args...)
	})
	serve(tel.Middleware(mux), "/things/1")
	if err := tel.Shutdown(); err != nil {
		t.Fatalf("shutdown: %v", err)
	}

	mu.Lock()
	defer mu.Unlock()
	spanAttrs := map[string]string{}
	for _, b := range bodies["/v1/traces"] {
		var req coltrace.ExportTraceServiceRequest
		if err := proto.Unmarshal(b, &req); err != nil {
			t.Fatal(err)
		}
		for _, rs := range req.ResourceSpans {
			for _, ss := range rs.ScopeSpans {
				for _, s := range ss.Spans {
					for _, kv := range s.Attributes {
						spanAttrs[kv.Key] = kv.Value.GetStringValue()
					}
				}
			}
		}
	}
	logAttrs := map[string]string{}
	for _, b := range bodies["/v1/logs"] {
		var req collogs.ExportLogsServiceRequest
		if err := proto.Unmarshal(b, &req); err != nil {
			t.Fatal(err)
		}
		for _, rl := range req.ResourceLogs {
			for _, sl := range rl.ScopeLogs {
				for _, rec := range sl.LogRecords {
					if rec.Body.GetStringValue() != "inside" {
						continue
					}
					for _, kv := range rec.Attributes {
						logAttrs[kv.Key] = kv.Value.GetStringValue()
					}
				}
			}
		}
	}
	for name, got := range map[string]map[string]string{"span": spanAttrs, "log": logAttrs} {
		for k := range sensitiveValues {
			if got[k] != wantValue(k) {
				t.Errorf("OTLP %s attribute %s = %q, want %q", name, k, got[k], wantValue(k))
			}
		}
	}
}
