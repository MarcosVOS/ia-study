package http

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	nethttp "net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
	"uuid"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/jackc/pgx/v5/pgxpool"

	sdkmetric "go.opentelemetry.io/otel/sdk/metric"

	"github.com/MarcosVOS/ia-study/api/internal/adapters/out/argon2"
	"github.com/MarcosVOS/ia-study/api/internal/adapters/out/postgres"
	"github.com/MarcosVOS/ia-study/api/internal/app/account"
	"github.com/MarcosVOS/ia-study/api/internal/app/document"
	"github.com/MarcosVOS/ia-study/api/internal/app/events"
	"github.com/MarcosVOS/ia-study/api/internal/app/quiz"
	"github.com/MarcosVOS/ia-study/api/internal/app/subject"
	"github.com/MarcosVOS/ia-study/api/internal/telemetry"
	"github.com/MarcosVOS/ia-study/api/internal/testsupport"
)

var base64url43 = regexp.MustCompile(`^[A-Za-z0-9_-]{43}$`)

type accountHarness struct {
	harness
	pool  *pgxpool.Pool
	store *memoryStore
	// hub is the events hub the handler serves GET /api/events from (ADR-0018), so a
	// test can publish what the worker's NOTIFY would have published.
	hub *events.Hub
}

// testKeepalive is the keepalive of the event connections in these tests. The 25 s of
// ADR-0018 is a constant of the package, asserted by TestEventsKeepaliveInterval; a test
// that waited for it would take 25 s.
const testKeepalive = 50 * time.Millisecond

// newAccountHarness builds the handler as the api serves it, through NewPublicHandler,
// with the real account use cases on a test database.
func newAccountHarness(t *testing.T, insecureCookie bool) accountHarness {
	t.Helper()
	pool := testsupport.Postgres(t)
	uow, err := postgres.NewUnitOfWork(pool, postgres.Constraints)
	if err != nil {
		t.Fatal(err)
	}
	accounts, err := account.New(uow, argon2.Passwords{})
	if err != nil {
		t.Fatal(err)
	}
	h := newHarness(t, false, nil)
	// This harness builds a second telemetry over the first one's buffers, and a reader
	// belongs to one provider only: registering the first one's again leaves it reading
	// nothing. So this telemetry gets its own, and it is the one the tests collect from.
	h.metrics = sdkmetric.NewManualReader()
	tel, err := telemetry.New(context.Background(), telemetry.Options{
		Service: "api", Stdout: h.stdout, SpanExporter: h.spans, MetricReader: h.metrics,
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = tel.Shutdown() })
	store := &memoryStore{}
	hub := events.NewHub()
	// The routes of this package never extract text: the worker does, and its own tests
	// run the real pdftotext over the real storage (ADR-0017).
	h.h = tel.Middleware(NewPublicHandler(Options{
		Logger: tel.Logger(), Meters: tel.Meters(), Accounts: accounts, Subjects: subject.New(uow),
		Documents: document.New(uow, store, nil), Quizzes: quiz.New(uow),
		Events: hub, InsecureCookie: insecureCookie,
		Keepalive: testKeepalive,
	}))
	return accountHarness{harness: h, pool: pool, store: store, hub: hub}
}

// send runs one request with optional session cookie and extra headers.
func (h accountHarness) send(t *testing.T, method, path, body, cookie string, header map[string]string) response {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	if cookie != "" {
		req.AddCookie(&nethttp.Cookie{Name: "session", Value: cookie})
	}
	for k, v := range header {
		req.Header.Set(k, v)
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

func (h accountHarness) count(t *testing.T, sql string, args ...any) int {
	t.Helper()
	var n int
	if err := h.pool.QueryRow(context.Background(), sql, args...).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func (h accountHarness) exec(t *testing.T, sql string, args ...any) {
	t.Helper()
	if _, err := h.pool.Exec(context.Background(), sql, args...); err != nil {
		t.Fatal(err)
	}
}

func credentials(email, password string) string {
	b, _ := json.Marshal(map[string]string{"email": email, "password": password})
	return string(b)
}

// sessionCookies parses every Set-Cookie of r named session.
func sessionCookies(t *testing.T, r response) []*nethttp.Cookie {
	t.Helper()
	var out []*nethttp.Cookie
	for _, line := range r.header.Values("Set-Cookie") {
		c, err := nethttp.ParseSetCookie(line)
		if err != nil {
			t.Fatalf("Set-Cookie %q: %v", line, err)
		}
		if c.Name == "session" {
			out = append(out, c)
		}
	}
	return out
}

// checkSessionCookie requires exactly one session cookie with the door 3 attributes.
func checkSessionCookie(t *testing.T, label string, r response, secure bool) string {
	t.Helper()
	cs := sessionCookies(t, r)
	if len(cs) != 1 {
		t.Fatalf("%s: %d session cookies, want 1: %v", label, len(cs), r.header.Values("Set-Cookie"))
	}
	c := cs[0]
	if c.Path != "/api" || !c.HttpOnly || c.SameSite != nethttp.SameSiteLaxMode || c.MaxAge != 2592000 || c.Secure != secure {
		t.Errorf("%s: cookie %q, want Path=/api HttpOnly SameSite=Lax Max-Age=2592000 Secure=%v", label, c.Raw, secure)
	}
	if !strings.Contains(r.header.Get("Set-Cookie"), "Max-Age=2592000") {
		t.Errorf("%s: Set-Cookie %q lacks Max-Age=2592000", label, r.header.Get("Set-Cookie"))
	}
	if !base64url43.MatchString(c.Value) {
		t.Errorf("%s: cookie value %q is not 43 base64url characters", label, c.Value)
	}
	return c.Value
}

// checkUserBody requires exactly the keys id (a UUIDv7) and email.
func checkUserBody(t *testing.T, label string, r response, email string) string {
	t.Helper()
	var body map[string]any
	if err := json.Unmarshal(r.body, &body); err != nil {
		t.Fatalf("%s: body %q: %v", label, r.body, err)
	}
	keys := make([]string, 0, len(body))
	for k := range body {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	if !slices.Equal(keys, []string{"email", "id"}) || body["email"] != email {
		t.Fatalf("%s: body %v, want exactly id and email %q", label, body, email)
	}
	id, err := uuid.Parse(body["id"].(string))
	if err != nil || id[6]>>4 != 7 {
		t.Fatalf("%s: id %v is not a UUIDv7 (%v)", label, body["id"], err)
	}
	return id.String()
}

func (h accountHarness) signUp(t *testing.T, email, password string) (id, token string) {
	t.Helper()
	r := h.send(t, "POST", "/api/users", credentials(email, password), "", nil)
	if r.code != 201 {
		t.Fatalf("sign up %s: status %d body %s", email, r.code, r.body)
	}
	return checkUserBody(t, "sign up", r, email), sessionCookies(t, r)[0].Value
}

func TestCreateUser(t *testing.T) {
	h := newAccountHarness(t, false)

	t.Run("created", func(t *testing.T) {
		r := h.send(t, "POST", "/api/users", credentials("new@x.com", "12345678"), "", nil)
		if r.code != 201 {
			t.Fatalf("status %d body %s", r.code, r.body)
		}
		checkUserBody(t, "created", r, "new@x.com")
		checkSessionCookie(t, "created", r, true)
		if n := h.count(t, `SELECT count(*) FROM users WHERE email = 'new@x.com'`); n != 1 {
			t.Errorf("users: %d, want 1", n)
		}
		if n := h.count(t, `SELECT count(*) FROM sessions s JOIN users u ON u.id = s.user_id WHERE u.email = 'new@x.com'`); n != 1 {
			t.Errorf("sessions: %d, want 1", n)
		}
	})

	t.Run("normalized_email", func(t *testing.T) {
		r := h.send(t, "POST", "/api/users", credentials(" Ana@X.COM ", "12345678"), "", nil)
		if r.code != 201 {
			t.Fatalf("status %d body %s", r.code, r.body)
		}
		checkUserBody(t, "normalized", r, "ana@x.com")
		if n := h.count(t, `SELECT count(*) FROM users WHERE email = 'ana@x.com'`); n != 1 {
			t.Errorf("users stored as ana@x.com: %d, want 1", n)
		}
	})

	t.Run("email_taken", func(t *testing.T) {
		h.signUp(t, "taken@x.com", "12345678")
		r := h.send(t, "POST", "/api/users", credentials("TAKEN@x.com ", "12345678"), "", nil)
		checkProblem(t, "taken", r, 409, EmailTaken)
		if n := h.count(t, `SELECT count(*) FROM users WHERE email = 'taken@x.com'`); n != 1 {
			t.Errorf("users: %d, want 1", n)
		}
		if n := h.count(t, `SELECT count(*) FROM sessions s JOIN users u ON u.id = s.user_id WHERE u.email = 'taken@x.com'`); n != 1 {
			t.Errorf("sessions: %d, want 1", n)
		}
		if len(sessionCookies(t, r)) != 0 {
			t.Errorf("409 sets a session cookie")
		}
	})

	t.Run("concurrent_same_email", func(t *testing.T) {
		codes := make([]int, 2)
		var wg sync.WaitGroup
		for i := range codes {
			wg.Go(func() {
				req := httptest.NewRequest("POST", "/api/users", strings.NewReader(credentials("race@x.com", "12345678")))
				req.Header.Set("Content-Type", "application/json")
				rec := httptest.NewRecorder()
				h.h.ServeHTTP(rec, req)
				codes[i] = rec.Code
				if rec.Code == 409 && !strings.Contains(rec.Body.String(), `"code":"email_taken"`) {
					codes[i] = -1
				}
			})
		}
		wg.Wait()
		slices.Sort(codes)
		if !slices.Equal(codes, []int{201, 409}) {
			t.Fatalf("statuses %v, want one 201 and one 409 email_taken", codes)
		}
		if n := h.count(t, `SELECT count(*) FROM users WHERE email = 'race@x.com'`); n != 1 {
			t.Errorf("users: %d, want 1", n)
		}
		if n := h.count(t, `SELECT count(*) FROM sessions s JOIN users u ON u.id = s.user_id WHERE u.email = 'race@x.com'`); n != 1 {
			t.Errorf("sessions: %d, want 1", n)
		}
	})

	t.Run("validation_failed", func(t *testing.T) {
		before := h.count(t, `SELECT count(*) FROM users`)
		r := h.send(t, "POST", "/api/users", credentials("not-an-email", "short"), "", nil)
		checkProblem(t, "invalid", r, 422, ValidationFailed)
		want := []FieldError{{Field: "email", Code: InvalidFormat}, {Field: "password", Code: TooShort}}
		if r.problem.Errors == nil || !slices.Equal(*r.problem.Errors, want) {
			t.Errorf("errors %v, want %v", r.problem.Errors, want)
		}
		if after := h.count(t, `SELECT count(*) FROM users`); after != before {
			t.Errorf("users went from %d to %d", before, after)
		}
	})

	t.Run("malformed", func(t *testing.T) {
		checkProblem(t, "not JSON", h.send(t, "POST", "/api/users", "not json", "", nil), 400, MalformedRequest)
	})
}

func TestSessionCookie(t *testing.T) {
	t.Run("insecure", func(t *testing.T) {
		h := newAccountHarness(t, true)
		r := h.send(t, "POST", "/api/users", credentials("dev@x.com", "12345678"), "", nil)
		if r.code != 201 {
			t.Fatalf("status %d body %s", r.code, r.body)
		}
		checkSessionCookie(t, "insecure", r, false)
		if strings.Contains(r.header.Get("Set-Cookie"), "Secure") {
			t.Errorf("Set-Cookie %q carries Secure", r.header.Get("Set-Cookie"))
		}
	})
}

func TestCreateSession(t *testing.T) {
	h := newAccountHarness(t, false)
	failures := func(email string) int {
		return h.count(t, `SELECT count(*) FROM login_attempts WHERE email = $1`, email)
	}

	t.Run("created", func(t *testing.T) {
		id, _ := h.signUp(t, "login@x.com", "12345678")
		r := h.send(t, "POST", "/api/sessions", credentials("login@x.com", "12345678"), "", nil)
		if r.code != 201 {
			t.Fatalf("status %d body %s", r.code, r.body)
		}
		if got := checkUserBody(t, "login", r, "login@x.com"); got != id {
			t.Errorf("id %s, want the account's %s", got, id)
		}
		checkSessionCookie(t, "login", r, true)
		if n := h.count(t, `SELECT count(*) FROM sessions WHERE user_id = $1`, id); n != 2 {
			t.Errorf("sessions of the user: %d, want 2 (sign up and login)", n)
		}
	})

	t.Run("invalid_credentials", func(t *testing.T) {
		h.signUp(t, "wrong@x.com", "12345678")
		wrong := h.send(t, "POST", "/api/sessions", credentials("wrong@x.com", "87654321"), "", nil)
		unknown := h.send(t, "POST", "/api/sessions", credentials(" Nobody@X.com", "87654321"), "", nil)
		checkProblem(t, "wrong password", wrong, 401, InvalidCredentials)
		checkProblem(t, "unknown email", unknown, 401, InvalidCredentials)
		a, b := wrong.problem, unknown.problem
		a.RequestId, b.RequestId = "", ""
		if (a.Detail == nil) != (b.Detail == nil) || (a.Detail != nil && *a.Detail != *b.Detail) ||
			a.Type != b.Type || a.Title != b.Title || a.Status != b.Status || a.Code != b.Code {
			t.Errorf("answers differ: %+v vs %+v", a, b)
		}
		if len(sessionCookies(t, wrong))+len(sessionCookies(t, unknown)) != 0 {
			t.Errorf("a 401 sets a session cookie")
		}
		if failures("wrong@x.com") != 1 || failures("nobody@x.com") != 1 {
			t.Errorf("failures recorded: %d and %d, want 1 each", failures("wrong@x.com"), failures("nobody@x.com"))
		}
	})

	t.Run("too_many_attempts", func(t *testing.T) {
		h.signUp(t, "block@x.com", "12345678")
		for i := 1; i <= 5; i++ {
			checkProblem(t, "failure "+strconv.Itoa(i), h.send(t, "POST", "/api/sessions", credentials("block@x.com", "wrong-pass"), "", nil), 401, InvalidCredentials)
		}
		r := h.send(t, "POST", "/api/sessions", credentials("block@x.com", "12345678"), "", nil)
		checkProblem(t, "sixth", r, 429, TooManyAttempts)
		if s, err := strconv.Atoi(r.header.Get("Retry-After")); err != nil || s < 1 || s > 900 {
			t.Errorf("Retry-After %q, want whole seconds in 1-900", r.header.Get("Retry-After"))
		}
		if n := failures("block@x.com"); n != 5 {
			t.Errorf("failures: %d, want 5 (none recorded while blocked)", n)
		}

		// The exact value, rounded up: the oldest of five failures leaves the window in
		// 299.9 s minus the request's own time, so the header is 300 (299 if rounded
		// down). Timestamps come from the clock the api reads, not the database's.
		start := time.Now()
		for _, ago := range []time.Duration{10 * time.Minute, 9 * time.Minute, 8 * time.Minute, 7 * time.Minute, 6 * time.Minute} {
			h.exec(t, `INSERT INTO login_attempts (email, attempted_at) VALUES ('exact@x.com', $1)`, start.Add(-ago-100*time.Millisecond))
		}
		r = h.send(t, "POST", "/api/sessions", credentials("exact@x.com", "12345678"), "", nil)
		checkProblem(t, "aged failures", r, 429, TooManyAttempts)
		if r.header.Get("Retry-After") != "300" {
			t.Errorf("Retry-After %q, want 300 (about 299.9 s rounded up)", r.header.Get("Retry-After"))
		}
	})

	t.Run("validation_failed", func(t *testing.T) {
		cases := []struct {
			body string
			want []FieldError
		}{
			{`{}`, []FieldError{{Field: "email", Code: Required}, {Field: "password", Code: Required}}},
			{`{"email":"v@x.com"}`, []FieldError{{Field: "password", Code: Required}}},
			{`{"password":"12345678"}`, []FieldError{{Field: "email", Code: Required}}},
		}
		for _, c := range cases {
			r := h.send(t, "POST", "/api/sessions", c.body, "", nil)
			checkProblem(t, c.body, r, 422, ValidationFailed)
			if r.problem.Errors == nil || !slices.Equal(*r.problem.Errors, c.want) {
				t.Errorf("%s: errors %v, want %v", c.body, r.problem.Errors, c.want)
			}
		}
		if n := failures("v@x.com"); n != 0 {
			t.Errorf("failures recorded for a 422: %d", n)
		}
	})

	t.Run("malformed", func(t *testing.T) {
		checkProblem(t, "not JSON", h.send(t, "POST", "/api/sessions", "not json", "", nil), 400, MalformedRequest)
	})
}

func tokenHash(token string) []byte {
	s := sha256.Sum256([]byte(token))
	return s[:]
}

func TestAuthentication(t *testing.T) {
	h := newAccountHarness(t, false)
	age := func(token, interval string) {
		h.exec(t, `UPDATE sessions SET last_used_at = now() - $2::interval WHERE token_hash = $1`, tokenHash(token), interval)
	}
	checkProblem(t, "no cookie", h.send(t, "GET", "/api/users/me", "", "", nil), 401, Unauthenticated)
	checkProblem(t, "forged cookie", h.send(t, "GET", "/api/users/me", "", strings.Repeat("A", 43), nil), 401, Unauthenticated)

	_, expired := h.signUp(t, "expired@x.com", "12345678")
	age(expired, "30 days 1 minute")
	checkProblem(t, "expired session", h.send(t, "GET", "/api/users/me", "", expired, nil), 401, Unauthenticated)

	_, stale := h.signUp(t, "stale@x.com", "12345678")
	age(stale, "61 minutes")
	r := h.send(t, "GET", "/api/users/me", "", stale, nil)
	if r.code != 200 {
		t.Fatalf("stale session: status %d", r.code)
	}
	if got := checkSessionCookie(t, "stale session", r, true); got != stale {
		t.Errorf("re-sent cookie carries %q, want the same token", got)
	}

	_, fresh := h.signUp(t, "fresh@x.com", "12345678")
	r = h.send(t, "GET", "/api/users/me", "", fresh, nil)
	if r.code != 200 || len(r.header.Values("Set-Cookie")) != 0 {
		t.Errorf("fresh session: status %d Set-Cookie %v, want 200 and none", r.code, r.header.Values("Set-Cookie"))
	}
}

func TestGetMe(t *testing.T) {
	h := newAccountHarness(t, false)
	idA, tokenA := h.signUp(t, "a@x.com", "12345678")
	h.signUp(t, "b@x.com", "12345678")
	r := h.send(t, "GET", "/api/users/me", "", tokenA, nil)
	if r.code != 200 {
		t.Fatalf("status %d", r.code)
	}
	if got := checkUserBody(t, "me", r, "a@x.com"); got != idA {
		t.Errorf("id %s, want %s", got, idA)
	}
}

// operations lists every operation of the embedded contract with its effective
// security: the operation's own, or the global one.
func operations(t *testing.T) (ops []struct {
	method, path string
	public       bool
}) {
	t.Helper()
	spec, err := GetSwagger()
	if err != nil {
		t.Fatal(err)
	}
	for path, item := range spec.Paths.Map() {
		for method, op := range item.Operations() {
			sec := spec.Security
			if op.Security != nil {
				sec = *op.Security
			}
			ops = append(ops, struct {
				method, path string
				public       bool
			}{method, path, len(sec) == 0})
		}
	}
	if len(ops) == 0 {
		t.Fatal("the contract has no operations")
	}
	return ops
}

// contractPath is openapi.yaml from this package's directory: the contract itself,
// for the claims that are about what it declares rather than about what was generated.
const contractPath = "../../../../../openapi.yaml"

var pathParam = regexp.MustCompile(`\{[^}]+\}`)

func TestContractSecurity(t *testing.T) {
	h := newAccountHarness(t, false)
	for _, op := range operations(t) {
		path := "/api" + pathParam.ReplaceAllString(op.path, uuid.NewV7().String())
		body := ""
		if op.method == "POST" || op.method == "PATCH" {
			body = "{}"
		}
		r := h.send(t, op.method, path, body, "", nil)
		unauthenticated := r.code == 401 && r.problem.Code == Unauthenticated
		if op.public && unauthenticated {
			t.Errorf("%s %s is public but answered 401 unauthenticated", op.method, op.path)
		}
		if !op.public && !unauthenticated {
			t.Errorf("%s %s needs a session but answered %d %q without one", op.method, op.path, r.code, r.problem.Code)
		}
	}
}

func TestPublicOperations(t *testing.T) {
	spec, err := GetSwagger()
	if err != nil {
		t.Fatal(err)
	}
	if len(spec.Security) != 1 {
		t.Fatalf("global security %v, want the session scheme", spec.Security)
	}
	if _, ok := spec.Security[0]["session"]; !ok {
		t.Fatalf("global security %v, want the session scheme", spec.Security)
	}
	if s := spec.Components.SecuritySchemes["session"]; s == nil || s.Value.Type != "apiKey" || s.Value.In != "cookie" || s.Value.Name != "session" {
		t.Fatalf("security scheme session: %+v", s)
	}
	var public []string
	for _, op := range operations(t) {
		if op.public {
			public = append(public, op.method+" "+op.path)
		}
	}
	slices.Sort(public)
	want := []string{
		"DELETE /sessions/current", "POST /client_errors",
		"POST /password_resets", "POST /password_resets/redemption", "POST /password_resets/verification",
		"POST /sessions", "POST /users",
	}
	if !slices.Equal(public, want) {
		t.Fatalf("public operations %v, want %v", public, want)
	}

	// The statuses of the routes items 0007 and 0008 added, as their plans' Surface lists them.
	statuses := map[string][]string{
		"/password_resets":              {"202", "400", "403", "422"},
		"/password_resets/verification": {"204", "400", "403", "404"},
		"/password_resets/redemption":   {"201", "400", "403", "404", "422"},
		"/users/me/deletion":            {"204", "400", "401", "403", "422"},
	}
	for path, wantCodes := range statuses {
		item := spec.Paths.Find(path)
		if item == nil || item.Post == nil {
			t.Errorf("POST %s missing from the contract", path)
			continue
		}
		var got []string
		for code := range item.Post.Responses.Map() {
			got = append(got, code)
		}
		slices.Sort(got)
		if !slices.Equal(got, wantCodes) {
			t.Errorf("POST %s statuses %v, want %v", path, got, wantCodes)
		}
	}

	// The four operations item 0009 added, as its plan's Surface lists them: the
	// operationId the generated server and client are named after, the statuses, and
	// the body of each writer, which is exactly { name } and requires it.
	//
	// Read from openapi.yaml and not from GetSwagger(): oapi-codegen rewrites every
	// operationId to its exported Go name in the spec it embeds, so the embedded copy
	// answers "ListSubjects" for the "listSubjects" the contract declares and the
	// TypeScript client is generated from.
	source, err := openapi3.NewLoader().LoadFromFile(contractPath)
	if err != nil {
		t.Fatalf("read %s: %v", contractPath, err)
	}
	subjects := []struct {
		method, path, id string
		codes            []string
		body             bool
	}{
		{"GET", "/subjects", "listSubjects", []string{"200", "400", "401"}, false},
		{"POST", "/subjects", "createSubject", []string{"201", "400", "401", "403", "409", "422"}, true},
		{"GET", "/subjects/{subject_id}", "getSubject", []string{"200", "401", "404"}, false},
		{"PATCH", "/subjects/{subject_id}", "updateSubject", []string{"200", "400", "401", "403", "404", "409", "422"}, true},
	}
	for _, want := range subjects {
		item := source.Paths.Find(want.path)
		if item == nil {
			t.Errorf("%s is not in the contract", want.path)
			continue
		}
		op := item.Operations()[want.method]
		if op == nil {
			t.Errorf("%s %s is not in the contract", want.method, want.path)
			continue
		}
		if op.OperationID != want.id {
			t.Errorf("%s %s: operationId %q, want %q", want.method, want.path, op.OperationID, want.id)
		}
		var codes []string
		for code := range op.Responses.Map() {
			codes = append(codes, code)
		}
		slices.Sort(codes)
		if !slices.Equal(codes, want.codes) {
			t.Errorf("%s %s: statuses %v, want %v", want.method, want.path, codes, want.codes)
		}
		if !want.body {
			if op.RequestBody != nil {
				t.Errorf("%s %s declares a request body", want.method, want.path)
			}
			continue
		}
		if op.RequestBody == nil || op.RequestBody.Value == nil {
			t.Errorf("%s %s declares no request body", want.method, want.path)
			continue
		}
		media := op.RequestBody.Value.Content.Get("application/json")
		if media == nil || media.Schema == nil || media.Schema.Value == nil {
			t.Errorf("%s %s declares no application/json body schema", want.method, want.path)
			continue
		}
		var props []string
		for name := range media.Schema.Value.Properties {
			props = append(props, name)
		}
		slices.Sort(props)
		if !slices.Equal(props, []string{"name"}) {
			t.Errorf("%s %s: body properties %v, want [name]", want.method, want.path, props)
		}
		if !slices.Equal(media.Schema.Value.Required, []string{"name"}) {
			t.Errorf("%s %s: body required %v, want [name]", want.method, want.path, media.Schema.Value.Required)
		}
	}
}

func TestCrossOrigin(t *testing.T) {
	h := newAccountHarness(t, false)
	crossSite := map[string]string{"Sec-Fetch-Site": "cross-site"}
	foreign := map[string]string{"Origin": "http://evil.example"}
	refused := []struct {
		label, method, path, body string
		header                    map[string]string
	}{
		{"POST cross-site", "POST", "/api/users", credentials("cross@x.com", "12345678"), crossSite},
		{"POST foreign Origin", "POST", "/api/users", credentials("cross@x.com", "12345678"), foreign},
		{"POST login cross-site", "POST", "/api/sessions", credentials("cross@x.com", "12345678"), crossSite},
		{"DELETE cross-site", "DELETE", "/api/sessions/current", "", crossSite},
		{"DELETE foreign Origin", "DELETE", "/api/sessions/current", "", foreign},
		{"PATCH cross-site", "PATCH", "/api/users/me", "{}", crossSite},
		{"PATCH foreign Origin", "PATCH", "/api/users/me", "{}", foreign},
	}
	for _, c := range refused {
		r := h.send(t, c.method, c.path, c.body, "", c.header)
		checkProblem(t, c.label, r, 403, CrossOriginRequest)
	}
	if n := h.count(t, `SELECT count(*) FROM users`); n != 0 {
		t.Fatalf("users after refused requests: %d, want 0", n)
	}
	// httptest requests have Host example.com.
	if r := h.send(t, "POST", "/api/users", credentials("same@x.com", "12345678"), "", map[string]string{"Origin": "http://example.com"}); r.code != 201 {
		t.Errorf("same-origin Origin: status %d body %s", r.code, r.body)
	}
	if r := h.send(t, "POST", "/api/users", credentials("none@x.com", "12345678"), "", nil); r.code != 201 {
		t.Errorf("no header: status %d body %s", r.code, r.body)
	}
	if r := h.send(t, "GET", "/api/users/me", "", "", crossSite); r.code != 401 {
		t.Errorf("cross-site GET: status %d, want it to pass to the route (401)", r.code)
	}

	// The writers of item 0009: refused before they create or rename.
	t.Run("subjects", func(t *testing.T) {
		h := newAccountHarness(t, false)
		_, token := h.signUp(t, "ana@x.com", "12345678")
		id := h.createSubject(t, token, "Gestão e Qualidade de Software")
		for _, header := range []map[string]string{crossSite, foreign} {
			checkProblem(t, "POST /api/subjects",
				h.send(t, "POST", "/api/subjects", subjectBody("Banco de Dados"), token, header), 403, CrossOriginRequest)
			checkProblem(t, "PATCH /api/subjects/{subject_id}",
				h.send(t, "PATCH", "/api/subjects/"+id, subjectBody("Renomeada"), token, header), 403, CrossOriginRequest)
		}
		if n := h.count(t, `SELECT count(*) FROM subjects`); n != 1 {
			t.Errorf("subjects after the refused requests: %d, want 1", n)
		}
		if n := h.count(t, `SELECT count(*) FROM subjects WHERE name = 'Gestão e Qualidade de Software'`); n != 1 {
			t.Errorf("the refused rename changed the name: %d rows still hold it, want 1", n)
		}
	})

	// The password reset routes (item 0007): refused before they enqueue, verify or redeem.
	t.Run("password_resets", func(t *testing.T) {
		h := newAccountHarness(t, false)
		h.signUp(t, "ana@x.com", "12345678")
		token := h.resetLink(t, "ana@x.com", "1 hour")
		before := h.passwordHash(t, "ana@x.com")
		sessions := h.count(t, `SELECT count(*) FROM sessions`)
		for path, body := range map[string]string{
			"/api/password_resets":              emailBody("ana@x.com"),
			"/api/password_resets/verification": tokenBody(token),
			"/api/password_resets/redemption":   redemptionBody(token, "nova-senha"),
		} {
			checkProblem(t, path, h.send(t, "POST", path, body, "", crossSite), 403, CrossOriginRequest)
		}
		if n := h.count(t, `SELECT count(*) FROM river_job`); n != 0 {
			t.Errorf("river_job rows %d, want 0", n)
		}
		if h.passwordHash(t, "ana@x.com") != before || h.count(t, `SELECT count(*) FROM password_resets WHERE used_at IS NOT NULL`) != 0 {
			t.Error("a refused redemption changed the password or used the link")
		}
		if n := h.count(t, `SELECT count(*) FROM sessions`); n != sessions {
			t.Errorf("sessions %d, want %d", n, sessions)
		}
	})

	// The deletion route (item 0008): refused before the password is verified, so with a
	// valid session and the right password nothing is deleted.
	t.Run("account_deletion", func(t *testing.T) {
		h := newAccountHarness(t, false)
		_, token := h.signUp(t, "ana@x.com", "12345678")
		for label, header := range map[string]map[string]string{"cross-site": crossSite, "foreign Origin": foreign} {
			r := h.send(t, "POST", "/api/users/me/deletion", deletionBody("12345678"), token, header)
			checkProblem(t, label, r, 403, CrossOriginRequest)
		}
		if n := h.count(t, `SELECT count(*) FROM users WHERE email = $1`, "ana@x.com"); n != 1 {
			t.Errorf("users rows after the refused deletions: %d, want 1", n)
		}
		if r := h.send(t, "GET", "/api/users/me", "", token, nil); r.code != 200 {
			t.Errorf("after the refused deletions, GET /api/users/me: %d, want 200", r.code)
		}
	})
}

func TestErrorCodesComplete(t *testing.T) {
	if errorStatus[CrossOriginRequest] != 403 || errorTitle[CrossOriginRequest] != "Cross-origin request refused" {
		t.Errorf("cross_origin_request: status %d title %q", errorStatus[CrossOriginRequest], errorTitle[CrossOriginRequest])
	}
	if !CrossOriginRequest.Valid() || !TooShort.Valid() {
		t.Errorf("contract codes: cross_origin_request %v, too_short %v", CrossOriginRequest.Valid(), TooShort.Valid())
	}
	doc, err := os.ReadFile("../../../../../docs/api-map.md")
	if err != nil {
		t.Fatal(err)
	}
	if !InvalidPassword.Valid() {
		t.Error("contract codes: invalid_password is not a FieldErrorCode of the contract")
	}
	for _, code := range []string{"| `cross_origin_request` | 403 |", "`too_short`", "`invalid_password`"} {
		if !strings.Contains(string(doc), code) {
			t.Errorf("docs/api-map.md lacks %s", code)
		}
	}
}

func TestDeleteSession(t *testing.T) {
	h := newAccountHarness(t, false)
	checkCleared := func(label string, r response) {
		t.Helper()
		if r.code != 204 {
			t.Fatalf("%s: status %d body %s", label, r.code, r.body)
		}
		cs := sessionCookies(t, r)
		if len(cs) != 1 || cs[0].Value != "" || cs[0].Path != "/api" || !strings.Contains(cs[0].Raw, "Max-Age=0") {
			t.Errorf("%s: Set-Cookie %v, want session=; Path=/api; Max-Age=0", label, r.header.Values("Set-Cookie"))
		}
	}
	login := func(email string) string {
		r := h.send(t, "POST", "/api/sessions", credentials(email, "12345678"), "", nil)
		if r.code != 201 {
			t.Fatalf("login: %d", r.code)
		}
		return sessionCookies(t, r)[0].Value
	}

	t.Run("valid", func(t *testing.T) {
		h.signUp(t, "out@x.com", "12345678")
		first, second := login("out@x.com"), login("out@x.com")
		checkCleared("valid", h.send(t, "DELETE", "/api/sessions/current", "", first, nil))
		if n := h.count(t, `SELECT count(*) FROM sessions WHERE token_hash = $1`, tokenHash(first)); n != 0 {
			t.Errorf("logged out session rows: %d, want 0", n)
		}
		if n := h.count(t, `SELECT count(*) FROM sessions WHERE token_hash = $1`, tokenHash(second)); n != 1 {
			t.Errorf("other session rows: %d, want 1", n)
		}
	})

	t.Run("no_session", func(t *testing.T) {
		checkCleared("no cookie", h.send(t, "DELETE", "/api/sessions/current", "", "", nil))
		checkCleared("unknown cookie", h.send(t, "DELETE", "/api/sessions/current", "", strings.Repeat("B", 43), nil))
	})

	t.Run("old_cookie_rejected", func(t *testing.T) {
		h.signUp(t, "gone@x.com", "12345678")
		first, second := login("gone@x.com"), login("gone@x.com")
		h.send(t, "DELETE", "/api/sessions/current", "", first, nil)
		checkProblem(t, "old cookie", h.send(t, "GET", "/api/users/me", "", first, nil), 401, Unauthenticated)
		if r := h.send(t, "GET", "/api/users/me", "", second, nil); r.code != 200 {
			t.Errorf("other session: status %d, want 200", r.code)
		}
	})
}

func TestSecretsNotInTelemetry(t *testing.T) {
	h := newAccountHarness(t, false)
	const password = "secret-pass-4b1d"
	r := h.send(t, "POST", "/api/users", credentials("tel@x.com", password), "", nil)
	if r.code != 201 {
		t.Fatalf("sign up: %d", r.code)
	}
	signUpToken := sessionCookies(t, r)[0].Value
	r = h.send(t, "POST", "/api/sessions", credentials("tel@x.com", password), "", nil)
	if r.code != 201 {
		t.Fatalf("login: %d", r.code)
	}
	token := sessionCookies(t, r)[0].Value
	if r := h.send(t, "POST", "/api/sessions", credentials("tel@x.com", password+"x"), "", nil); r.code != 401 {
		t.Fatalf("wrong login: %d", r.code)
	}
	if r := h.send(t, "GET", "/api/users/me", "", token, nil); r.code != 200 {
		t.Fatalf("me: %d", r.code)
	}

	// The four subject routes of item 0009: the name the student typed and the term they
	// searched for are theirs, and leave in no span and no log line either (C42).
	const typedName = "Telemetria Zyxwv de Software"
	const searchTerm = "zyxwvsearch"
	id := h.createSubject(t, token, typedName)
	if r := h.send(t, "GET", "/api/subjects?q="+searchTerm, "", token, nil); r.code != 200 {
		t.Fatalf("search: %d body %s", r.code, r.body)
	}
	if r := h.send(t, "GET", "/api/subjects/"+id, "", token, nil); r.code != 200 {
		t.Fatalf("get subject: %d", r.code)
	}
	if r := h.send(t, "PATCH", "/api/subjects/"+id, subjectBody(typedName+" II"), token, nil); r.code != 200 {
		t.Fatalf("rename: %d body %s", r.code, r.body)
	}

	if r := h.send(t, "DELETE", "/api/sessions/current", "", token, nil); r.code != 204 {
		t.Fatalf("logout: %d", r.code)
	}
	// The deletion confirms with the password (item 0008): one refused, one that deletes.
	deletionToken := h.logIn(t, "tel@x.com", password)
	if r := h.send(t, "POST", "/api/users/me/deletion", deletionBody(password+"x"), deletionToken, nil); r.code != 422 {
		t.Fatalf("wrong deletion password: %d", r.code)
	}
	if r := h.send(t, "POST", "/api/users/me/deletion", deletionBody(password), deletionToken, nil); r.code != 204 {
		t.Fatalf("deletion: %d", r.code)
	}

	// The email leaves masked, never whole (ADR-0015, redact.Email).
	secrets := []string{password, token, signUpToken, deletionToken, "tel@x.com", typedName, searchTerm}
	logs := h.stdout.String()
	if logs == "" {
		t.Fatal("no log output: the check would pass vacuously")
	}
	spans := h.spans.GetSpans()
	if len(spans) < 5 {
		t.Fatalf("%d spans, want at least one per request", len(spans))
	}
	for _, s := range secrets {
		if strings.Contains(logs, s) {
			t.Errorf("the log contains the secret %q", s)
		}
		for _, sp := range spans {
			if strings.Contains(sp.Name, s) {
				t.Errorf("span name %q contains a secret", sp.Name)
			}
			for _, a := range sp.Attributes {
				if strings.Contains(a.Value.String(), s) {
					t.Errorf("span %q attribute %s contains a secret", sp.Name, a.Key)
				}
			}
			for _, e := range sp.Events {
				for _, a := range e.Attributes {
					if strings.Contains(a.Value.String(), s) {
						t.Errorf("span %q event %q contains a secret", sp.Name, e.Name)
					}
				}
			}
		}
	}
}
