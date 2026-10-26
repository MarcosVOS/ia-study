package http

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	nethttp "net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"go.opentelemetry.io/otel/sdk/trace/tracetest"

	"github.com/MarcosVOS/ia-study/api/internal/telemetry"
)

var hex32 = regexp.MustCompile(`^[0-9a-f]{32}$`)

type harness struct {
	h      nethttp.Handler
	stdout *bytes.Buffer
	spans  *tracetest.InMemoryExporter
}

// newHarness builds the public handler as the api serves it, inside the telemetry
// middleware, with in-memory spans and the log in a buffer.
func newHarness(t *testing.T, docs bool, ssi StrictServerInterface) harness {
	t.Helper()
	h := harness{stdout: &bytes.Buffer{}, spans: tracetest.NewInMemoryExporter()}
	tel, err := telemetry.New(context.Background(), telemetry.Options{Service: "api", Stdout: h.stdout, SpanExporter: h.spans})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = tel.Shutdown() })
	opts := Options{Logger: tel.Logger(), DocsEnabled: docs}
	if ssi == nil {
		h.h = tel.Middleware(NewPublicHandler(opts))
	} else {
		h.h = tel.Middleware(newPublicHandler(opts, ssi))
	}
	return h
}

type response struct {
	code    int
	header  nethttp.Header
	body    []byte
	problem Problem
}

func (h harness) do(t *testing.T, method, path, body, ip string) response {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	switch {
	case strings.Contains(ip, ":"):
		req.RemoteAddr = ip
	case ip != "":
		req.RemoteAddr = ip + ":40000"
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

func (h harness) logLines(t *testing.T, msg string) []map[string]any {
	t.Helper()
	var out []map[string]any
	for _, line := range strings.Split(strings.TrimSpace(h.stdout.String()), "\n") {
		if line == "" {
			continue
		}
		var m map[string]any
		if err := json.Unmarshal([]byte(line), &m); err != nil {
			t.Fatalf("log line is not JSON: %q", line)
		}
		if m["msg"] == msg {
			out = append(out, m)
		}
	}
	return out
}

const validClientError = `{"message":"boom","url":"http://localhost:5173/disciplinas","stack":"Error: boom\n at x","request_id":"0123456789abcdef0123456789abcdef"}`

func TestClientErrorRouteFromContract(t *testing.T) {
	var _ StrictServerInterface = (*server)(nil) // a route missing from the contract does not compile
	h := newHarness(t, false, nil)
	if r := h.do(t, "POST", "/api/client_errors", validClientError, ""); r.code != 204 {
		t.Fatalf("status %d, body %s", r.code, r.body)
	}
}

func TestOpenAPIJSON(t *testing.T) {
	h := newHarness(t, true, nil)
	r := h.do(t, "GET", "/api/openapi.json", "", "")
	if r.code != 200 {
		t.Fatalf("status %d", r.code)
	}
	var spec struct {
		Paths      map[string]map[string]any `json:"paths"`
		Components struct {
			Schemas map[string]any `json:"schemas"`
		} `json:"components"`
	}
	if err := json.Unmarshal(r.body, &spec); err != nil {
		t.Fatalf("not JSON: %v", err)
	}
	if _, ok := spec.Paths["/client_errors"]["post"]; !ok {
		t.Errorf("paths: %v", spec.Paths)
	}
	if _, ok := spec.Components.Schemas["Problem"]; !ok {
		t.Errorf("schemas lack Problem")
	}
}

func TestDocsPage(t *testing.T) {
	h := newHarness(t, true, nil)
	r := h.do(t, "GET", "/api/docs", "", "")
	body := string(r.body)
	if r.code != 200 || !strings.HasPrefix(r.header.Get("Content-Type"), "text/html") {
		t.Fatalf("status %d content-type %q", r.code, r.header.Get("Content-Type"))
	}
	for _, want := range []string{"https://cdn.jsdelivr.net/npm/@scalar/api-reference@1.76.0/", "url: '/api/openapi.json'"} {
		if !strings.Contains(body, want) {
			t.Errorf("page lacks %q", want)
		}
	}
}

func TestDocsDisabled(t *testing.T) {
	h := newHarness(t, false, nil)
	for _, path := range []string{"/api/openapi.json", "/api/docs"} {
		r := h.do(t, "GET", path, "", "")
		if r.code != 404 || r.problem.Code != NotFound {
			t.Errorf("%s: status %d code %q", path, r.code, r.problem.Code)
		}
	}
}

func checkProblem(t *testing.T, label string, r response, status int, code ErrorCode) {
	t.Helper()
	p := r.problem
	if r.code != status || !strings.HasPrefix(r.header.Get("Content-Type"), "application/problem+json") {
		t.Errorf("%s: status %d content-type %q, want %d problem+json", label, r.code, r.header.Get("Content-Type"), status)
		return
	}
	if p.Type != "/errors/"+string(code) || p.Title == "" || p.Status != status || p.Code != code || !hex32.MatchString(p.RequestId) {
		t.Errorf("%s: problem %+v", label, p)
	}
}

type failing struct{}

func (failing) ReportClientError(context.Context, ReportClientErrorRequestObject) (ReportClientErrorResponseObject, error) {
	return nil, errors.New("database password=hunter2 rejected")
}

type panicking struct{}

func (panicking) ReportClientError(context.Context, ReportClientErrorRequestObject) (ReportClientErrorResponseObject, error) {
	panic("nil map write in secret module")
}

func TestProblemShape(t *testing.T) {
	h := newHarness(t, false, nil)
	checkProblem(t, "400", h.do(t, "POST", "/api/client_errors", "{", ""), 400, MalformedRequest)
	checkProblem(t, "404", h.do(t, "GET", "/api/nope", "", ""), 404, NotFound)
	checkProblem(t, "422", h.do(t, "POST", "/api/client_errors", `{"message":"","url":"x"}`, ""), 422, ValidationFailed)
	for i := 0; i < 20; i++ {
		h.do(t, "POST", "/api/client_errors", validClientError, "10.0.0.9")
	}
	checkProblem(t, "429", h.do(t, "POST", "/api/client_errors", validClientError, "10.0.0.9"), 429, TooManyAttempts)
	failingH := newHarness(t, false, failing{})
	checkProblem(t, "500", failingH.do(t, "POST", "/api/client_errors", validClientError, ""), 500, InternalError)
}

func TestUnknownRouteNotFound(t *testing.T) {
	h := newHarness(t, false, nil)
	for _, req := range [][2]string{{"GET", "/api/client_errors"}, {"POST", "/api/nope"}, {"GET", "/"}} {
		checkProblem(t, req[0]+" "+req[1], h.do(t, req[0], req[1], "", ""), 404, NotFound)
	}
}

func checkInternal(t *testing.T, label string, h harness, r response, secret string) {
	t.Helper()
	checkProblem(t, label, r, 500, InternalError)
	if r.problem.Detail == nil || *r.problem.Detail != "An unexpected error occurred." {
		t.Errorf("%s: detail %v", label, r.problem.Detail)
	}
	if bytes.Contains(r.body, []byte(secret)) {
		t.Errorf("%s: response leaks %q", label, secret)
	}
	var found int
	for _, line := range strings.Split(h.stdout.String(), "\n") {
		if strings.Contains(line, secret) && strings.Contains(line, `"request_id":"`+r.problem.RequestId+`"`) {
			found++
		}
	}
	if found != 1 {
		t.Errorf("%s: %d log records carry the real error with request_id %s", label, found, r.problem.RequestId)
	}
}

func TestPanicIsInternalError(t *testing.T) {
	h := newHarness(t, false, panicking{})
	checkInternal(t, "panic", h, h.do(t, "POST", "/api/client_errors", validClientError, ""), "nil map write in secret module")
}

func TestHandlerErrorIsInternalError(t *testing.T) {
	h := newHarness(t, false, failing{})
	checkInternal(t, "handler error", h, h.do(t, "POST", "/api/client_errors", validClientError, ""), "hunter2")
}

func TestMalformedBody(t *testing.T) {
	h := newHarness(t, false, nil)
	checkProblem(t, "not JSON", h.do(t, "POST", "/api/client_errors", "not json", ""), 400, MalformedRequest)
	checkProblem(t, "message is a number", h.do(t, "POST", "/api/client_errors", `{"message":5,"url":"x"}`, ""), 400, MalformedRequest)
}

func TestRequestIDHeader(t *testing.T) {
	h := newHarness(t, true, nil)
	cases := []struct{ method, path, body string }{
		{"POST", "/api/client_errors", validClientError},
		{"GET", "/api/nope", ""},
		{"POST", "/api/client_errors", `{"message":"","url":"x"}`},
		{"GET", "/api/docs", ""},
	}
	for i, c := range cases {
		r := h.do(t, c.method, c.path, c.body, "")
		spans := h.spans.GetSpans()
		if len(spans) != i+1 {
			t.Fatalf("%d spans after %d requests", len(spans), i+1)
		}
		want := spans[i].SpanContext.TraceID().String()
		if got := r.header.Get("X-Request-Id"); got != want {
			t.Errorf("%s %s (%d): X-Request-Id %q, trace id %q", c.method, c.path, r.code, got, want)
		}
	}
}

func TestClientErrorLogged(t *testing.T) {
	h := newHarness(t, false, nil)
	r := h.do(t, "POST", "/api/client_errors", validClientError, "")
	if r.code != 204 {
		t.Fatalf("status %d", r.code)
	}
	lines := h.logLines(t, "client error")
	if len(lines) != 1 {
		t.Fatalf("%d client error records, want 1", len(lines))
	}
	l := lines[0]
	trace := h.spans.GetSpans()[0].SpanContext.TraceID().String()
	if l["message"] != "boom" || l["url"] != "http://localhost:5173/disciplinas" || l["stack"] != "Error: boom\n at x" ||
		l["client_request_id"] != "0123456789abcdef0123456789abcdef" || l["request_id"] != trace {
		t.Fatalf("record %v (trace %s)", l, trace)
	}
}

func TestClientErrorValidation(t *testing.T) {
	h := newHarness(t, false, nil)
	long := func(n int) string { return strings.Repeat("a", n) }
	body := func(fields map[string]any) string {
		b, _ := json.Marshal(fields)
		return string(b)
	}
	invalid := []struct {
		name   string
		fields map[string]any
		want   FieldError
	}{
		{"message missing", map[string]any{"url": "u"}, FieldError{Field: "message", Code: Required}},
		{"message empty", map[string]any{"message": "", "url": "u"}, FieldError{Field: "message", Code: Required}},
		{"url missing", map[string]any{"message": "m"}, FieldError{Field: "url", Code: Required}},
		{"message too long", map[string]any{"message": long(1001), "url": "u"}, FieldError{Field: "message", Code: TooLong}},
		{"url too long", map[string]any{"message": "m", "url": long(2001)}, FieldError{Field: "url", Code: TooLong}},
		{"stack too long", map[string]any{"message": "m", "url": "u", "stack": long(10001)}, FieldError{Field: "stack", Code: TooLong}},
		{"request_id format", map[string]any{"message": "m", "url": "u", "request_id": "ABC"}, FieldError{Field: "request_id", Code: InvalidFormat}},
		{"request_id uppercase", map[string]any{"message": "m", "url": "u", "request_id": "0123456789ABCDEF0123456789ABCDEF"}, FieldError{Field: "request_id", Code: InvalidFormat}},
		{"request_id 31 chars", map[string]any{"message": "m", "url": "u", "request_id": "0123456789abcdef0123456789abcde"}, FieldError{Field: "request_id", Code: InvalidFormat}},
		{"request_id 33 chars", map[string]any{"message": "m", "url": "u", "request_id": "0123456789abcdef0123456789abcdef0"}, FieldError{Field: "request_id", Code: InvalidFormat}},
	}
	for i, c := range invalid {
		r := h.do(t, "POST", "/api/client_errors", body(c.fields), fmt.Sprintf("10.1.0.%d", i))
		checkProblem(t, c.name, r, 422, ValidationFailed)
		if r.problem.Errors == nil || len(*r.problem.Errors) != 1 || (*r.problem.Errors)[0] != c.want {
			t.Errorf("%s: errors %v, want [%v]", c.name, r.problem.Errors, c.want)
		}
	}
	boundary := map[string]any{"message": long(1000), "url": long(2000), "stack": long(10000)}
	if r := h.do(t, "POST", "/api/client_errors", body(boundary), "10.2.0.1"); r.code != 204 {
		t.Errorf("boundaries 1000/2000/10000: status %d body %s", r.code, r.body)
	}
}

func TestClientErrorRateLimit(t *testing.T) {
	h := newHarness(t, false, nil)
	// Each connection has its own port; the limit is per IP, not per connection.
	for i := 1; i <= 20; i++ {
		if r := h.do(t, "POST", "/api/client_errors", validClientError, fmt.Sprintf("10.3.0.1:%d", 40000+i)); r.code != 204 {
			t.Fatalf("post %d: status %d", i, r.code)
		}
	}
	r := h.do(t, "POST", "/api/client_errors", validClientError, "10.3.0.1:50000")
	checkProblem(t, "21st post", r, 429, TooManyAttempts)
	// RNF-27: one token every 3 s, so the 21st post right after the burst waits 3 s,
	// rounded up to whole seconds.
	if r.header.Get("Retry-After") != "3" {
		t.Errorf("Retry-After %q, want 3", r.header.Get("Retry-After"))
	}
	if r := h.do(t, "POST", "/api/client_errors", validClientError, "10.3.0.2"); r.code != 204 {
		t.Errorf("another IP: status %d", r.code)
	}
}

func TestClientErrorRateLimitCountsMalformedBodies(t *testing.T) {
	h := newHarness(t, false, nil)
	for i := 1; i <= 20; i++ {
		if r := h.do(t, "POST", "/api/client_errors", "{", "10.4.0.1"); r.code != 400 {
			t.Fatalf("malformed post %d: status %d", i, r.code)
		}
	}
	checkProblem(t, "21st malformed post", h.do(t, "POST", "/api/client_errors", "{", "10.4.0.1"), 429, TooManyAttempts)
}

func TestClientErrorBodyTooLarge(t *testing.T) {
	h := newHarness(t, false, nil)
	big := `{"message":"m","url":"u","stack":"` + strings.Repeat("a", 64<<10) + `"}`
	checkProblem(t, "64 KiB body", h.do(t, "POST", "/api/client_errors", big, ""), 400, MalformedRequest)
}

func TestEveryCodeHasStatusAndTitle(t *testing.T) {
	codes := []ErrorCode{Unauthenticated, InvalidCredentials, NotFound, PasswordResetInvalid, EmailTaken,
		SubjectNameTaken, DocumentNameTaken, QuizInProgress, QuizPreparationRunning, NoQuestionsToRetry,
		QuizNotInProgress, AnswerExists, QuestionOutOfOrder, ReportExists, FileTooLarge, NotAPdf,
		ValidationFailed, TooManyAttempts, InvalidCursor, MalformedRequest, InternalError}
	for _, c := range codes {
		if !c.Valid() {
			t.Errorf("%s is not a contract code", c)
		}
		if errorStatus[c] < 400 || errorTitle[c] == "" {
			t.Errorf("%s: status %d title %q", c, errorStatus[c], errorTitle[c])
		}
	}
	if len(errorStatus) != len(codes) || len(errorTitle) != len(codes) {
		t.Errorf("tables have %d statuses and %d titles for %d codes", len(errorStatus), len(errorTitle), len(codes))
	}
}
