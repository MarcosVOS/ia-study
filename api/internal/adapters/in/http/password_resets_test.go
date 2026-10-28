package http

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"maps"
	"regexp"
	"strings"
	"sync"
	"testing"

	"github.com/MarcosVOS/ia-study/api/internal/adapters/out/argon2"
)

// The password reset routes (item 0007).

// phcHash is an Argon2id hash with 0006's parameters (door 7).
var phcHash = regexp.MustCompile(`^\$argon2id\$v=19\$m=19456,t=2,p=1\$[A-Za-z0-9+/]{22}\$[A-Za-z0-9+/]{43}$`)

func emailBody(email string) string {
	b, _ := json.Marshal(map[string]string{"email": email})
	return string(b)
}

func tokenBody(token string) string {
	b, _ := json.Marshal(map[string]string{"token": token})
	return string(b)
}

func redemptionBody(token, password string) string {
	b, _ := json.Marshal(map[string]string{"token": token, "password": password})
	return string(b)
}

// resetLink writes a sent link of the user of email, expiring after expiresIn (an SQL
// interval, negative for an expired one), and returns its token.
func (h accountHarness) resetLink(t *testing.T, email, expiresIn string) string {
	t.Helper()
	b := make([]byte, 32)
	_, _ = rand.Read(b)
	token := base64.RawURLEncoding.EncodeToString(b)
	sum := sha256.Sum256([]byte(token))
	h.exec(t, `INSERT INTO password_resets (id, user_id, token_hash, expires_at)
		SELECT uuidv7(), id, $2, now() + $3::interval FROM users WHERE email = $1`, email, sum[:], expiresIn)
	return token
}

// sameProblem requires bodies equal in every field but request_id, which is each request's
// own trace id: the answer does not tell the cases apart.
func sameProblem(t *testing.T, label string, rs ...response) {
	t.Helper()
	var first map[string]any
	for i, r := range rs {
		var body map[string]any
		if err := json.Unmarshal(r.body, &body); err != nil {
			t.Fatalf("%s: body %q: %v", label, r.body, err)
		}
		delete(body, "request_id")
		if i == 0 {
			first = body
			continue
		}
		if !maps.Equal(body, first) {
			t.Errorf("%s: body %d %v differs from %v", label, i, body, first)
		}
	}
}

func (h accountHarness) passwordHash(t *testing.T, email string) string {
	t.Helper()
	var hash string
	if err := h.pool.QueryRow(t.Context(), `SELECT password_hash FROM users WHERE email = $1`, email).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	return hash
}

func TestCreatePasswordReset(t *testing.T) {
	t.Run("accepted", func(t *testing.T) {
		h := newAccountHarness(t, false)
		h.signUp(t, "ana@x.com", "12345678")
		for _, email := range []string{" Ana@X.com ", "nobody@x.com"} {
			r := h.send(t, "POST", "/api/password_resets", emailBody(email), "", nil)
			if r.code != 202 || len(r.body) != 0 {
				t.Errorf("%q: status %d body %q, want 202 and no body", email, r.code, r.body)
			}
		}
		rows, err := h.pool.Query(t.Context(), `SELECT kind, queue, max_attempts, args FROM river_job ORDER BY id`)
		if err != nil {
			t.Fatal(err)
		}
		type job struct {
			kind, queue string
			attempts    int16
			args        map[string]any
		}
		var jobs []job
		for rows.Next() {
			var j job
			if err := rows.Scan(&j.kind, &j.queue, &j.attempts, &j.args); err != nil {
				t.Fatal(err)
			}
			jobs = append(jobs, j)
		}
		if err := rows.Err(); err != nil {
			t.Fatal(err)
		}
		wantEmails := []string{"ana@x.com", "nobody@x.com"}
		if len(jobs) != 2 {
			t.Fatalf("river_job rows %+v, want 2", jobs)
		}
		for i, j := range jobs {
			if j.kind != "password_reset_request" || j.queue != "email" || j.attempts != 3 ||
				!maps.Equal(j.args, map[string]any{"email": wantEmails[i]}) {
				t.Errorf("job %d: %+v, want password_reset_request on email, 3 attempts, args {email: %s}", i, j, wantEmails[i])
			}
		}
		if n := h.count(t, `SELECT count(*) FROM password_resets`); n != 0 {
			t.Errorf("password_resets rows %d, want 0", n)
		}
	})

	t.Run("validation_failed", func(t *testing.T) {
		h := newAccountHarness(t, false)
		cases := []struct {
			label, body string
			code        FieldErrorCode
		}{
			{"missing", `{}`, Required},
			{"malformed", emailBody("a@b"), InvalidFormat},
			{"255 characters", emailBody(strings.Repeat("a", 249) + "@x.com"), TooLong},
		}
		for _, c := range cases {
			r := h.send(t, "POST", "/api/password_resets", c.body, "", nil)
			checkProblem(t, c.label, r, 422, ValidationFailed)
			if errs := r.problem.Errors; errs == nil || len(*errs) != 1 || (*errs)[0].Field != "email" || (*errs)[0].Code != c.code {
				t.Errorf("%s: errors %v, want [{email %s}]", c.label, r.problem.Errors, c.code)
			}
		}
		if n := h.count(t, `SELECT count(*) FROM river_job`); n != 0 {
			t.Errorf("river_job rows %d, want 0", n)
		}
	})
}

func TestPasswordResetRoutes(t *testing.T) {
	t.Run("malformed", func(t *testing.T) {
		h := newAccountHarness(t, false)
		h.signUp(t, "ana@x.com", "12345678")
		h.resetLink(t, "ana@x.com", "1 hour")
		before := h.passwordHash(t, "ana@x.com")
		for _, path := range []string{"/api/password_resets", "/api/password_resets/verification", "/api/password_resets/redemption"} {
			r := h.send(t, "POST", path, "{not json", "", nil)
			checkProblem(t, path, r, 400, MalformedRequest)
		}
		if n := h.count(t, `SELECT count(*) FROM river_job`); n != 0 {
			t.Errorf("river_job rows %d, want 0", n)
		}
		if h.passwordHash(t, "ana@x.com") != before || h.count(t, `SELECT count(*) FROM password_resets WHERE used_at IS NOT NULL`) != 0 {
			t.Error("a malformed request changed the password or used the link")
		}
	})
}

func TestVerifyPasswordReset(t *testing.T) {
	h := newAccountHarness(t, false)
	h.signUp(t, "ana@x.com", "12345678")
	fresh := h.resetLink(t, "ana@x.com", "1 hour")
	expired := h.resetLink(t, "ana@x.com", "-1 second")
	used := h.resetLink(t, "ana@x.com", "1 hour")
	h.exec(t, `UPDATE password_resets SET used_at = now() WHERE token_hash = $1`, func() []byte { s := sha256.Sum256([]byte(used)); return s[:] }())

	r := h.send(t, "POST", "/api/password_resets/verification", tokenBody(fresh), "", nil)
	if r.code != 204 || len(r.body) != 0 {
		t.Errorf("fresh: status %d body %q, want 204 and no body", r.code, r.body)
	}
	var invalid []response
	for label, token := range map[string]string{"empty": "", "random": rand.Text(), "expired": expired, "used": used} {
		r := h.send(t, "POST", "/api/password_resets/verification", tokenBody(token), "", nil)
		checkProblem(t, label, r, 404, PasswordResetInvalid)
		invalid = append(invalid, r)
	}
	sameProblem(t, "invalid links", invalid...)
}

func TestRedeemPasswordReset(t *testing.T) {
	const oldPassword, newPassword = "12345678", "nova-senha"

	t.Run("created", func(t *testing.T) {
		h := newAccountHarness(t, false)
		id, _ := h.signUp(t, "ana@x.com", oldPassword)
		token := h.resetLink(t, "ana@x.com", "1 hour")
		r := h.send(t, "POST", "/api/password_resets/redemption", redemptionBody(token, newPassword), "", nil)
		if r.code != 201 {
			t.Fatalf("status %d body %s, want 201", r.code, r.body)
		}
		if got := checkUserBody(t, "redemption", r, "ana@x.com"); got != id {
			t.Errorf("id %s, want the link's user %s", got, id)
		}
		checkSessionCookie(t, "redemption", r, true)
		hash := h.passwordHash(t, "ana@x.com")
		if ok, err := (argon2.Passwords{}).Verify(hash, newPassword); !ok || err != nil || !phcHash.MatchString(hash) {
			t.Errorf("password_hash %q does not verify the new password (%v)", hash, err)
		}
		if n := h.count(t, `SELECT count(*) FROM password_resets WHERE used_at IS NOT NULL`); n != 1 {
			t.Errorf("used links %d, want 1", n)
		}
	})

	t.Run("ends_other_sessions", func(t *testing.T) {
		h := newAccountHarness(t, false)
		_, first := h.signUp(t, "ana@x.com", oldPassword)
		second := sessionCookies(t, h.send(t, "POST", "/api/sessions", credentials("ana@x.com", oldPassword), "", nil))[0].Value
		_, other := h.signUp(t, "bia@x.com", oldPassword)
		token := h.resetLink(t, "ana@x.com", "1 hour")
		r := h.send(t, "POST", "/api/password_resets/redemption", redemptionBody(token, newPassword), "", nil)
		if r.code != 201 {
			t.Fatalf("status %d body %s, want 201", r.code, r.body)
		}
		for label, cookie := range map[string]string{"first": first, "second": second} {
			checkProblem(t, label+" old session", h.send(t, "GET", "/api/users/me", "", cookie, nil), 401, Unauthenticated)
		}
		if got := h.send(t, "GET", "/api/users/me", "", sessionCookies(t, r)[0].Value, nil); got.code != 200 {
			t.Errorf("new session: status %d, want 200", got.code)
		}
		if got := h.send(t, "GET", "/api/users/me", "", other, nil); got.code != 200 {
			t.Errorf("another user's session: status %d, want 200", got.code)
		}
	})

	t.Run("login_after", func(t *testing.T) {
		h := newAccountHarness(t, false)
		h.signUp(t, "ana@x.com", oldPassword)
		token := h.resetLink(t, "ana@x.com", "1 hour")
		if r := h.send(t, "POST", "/api/password_resets/redemption", redemptionBody(token, newPassword), "", nil); r.code != 201 {
			t.Fatalf("redemption: status %d body %s", r.code, r.body)
		}
		if r := h.send(t, "POST", "/api/sessions", credentials("ana@x.com", newPassword), "", nil); r.code != 201 {
			t.Errorf("new password: status %d, want 201", r.code)
		}
		checkProblem(t, "old password", h.send(t, "POST", "/api/sessions", credentials("ana@x.com", oldPassword), "", nil), 401, InvalidCredentials)
	})

	t.Run("invalid_link", func(t *testing.T) {
		h := newAccountHarness(t, false)
		_, cookie := h.signUp(t, "ana@x.com", oldPassword)
		expired := h.resetLink(t, "ana@x.com", "-1 second")
		used := h.resetLink(t, "ana@x.com", "1 hour")
		h.exec(t, `UPDATE password_resets SET used_at = now() WHERE token_hash = $1`, func() []byte { s := sha256.Sum256([]byte(used)); return s[:] }())
		before := h.passwordHash(t, "ana@x.com")
		sessions := h.count(t, `SELECT count(*) FROM sessions`)
		var invalid []response
		for label, token := range map[string]string{"empty": "", "unknown": rand.Text(), "expired": expired, "used": used} {
			r := h.send(t, "POST", "/api/password_resets/redemption", redemptionBody(token, newPassword), "", nil)
			checkProblem(t, label, r, 404, PasswordResetInvalid)
			invalid = append(invalid, r)
		}
		sameProblem(t, "invalid links", invalid...)
		if h.passwordHash(t, "ana@x.com") != before {
			t.Error("password changed")
		}
		if n := h.count(t, `SELECT count(*) FROM sessions`); n != sessions {
			t.Errorf("sessions %d, want %d", n, sessions)
		}
		if r := h.send(t, "GET", "/api/users/me", "", cookie, nil); r.code != 200 {
			t.Errorf("existing session: status %d, want 200", r.code)
		}
	})

	t.Run("validation_failed", func(t *testing.T) {
		h := newAccountHarness(t, false)
		h.signUp(t, "ana@x.com", oldPassword)
		token := h.resetLink(t, "ana@x.com", "1 hour")
		before := h.passwordHash(t, "ana@x.com")
		cases := []struct {
			label, body string
			code        FieldErrorCode
		}{
			{"missing", tokenBody(token), Required},
			{"7 code points", redemptionBody(token, "1234567"), TooShort},
			{"129 code points", redemptionBody(token, strings.Repeat("a", 129)), TooLong},
			{"unknown token, short password", redemptionBody(rand.Text(), "1234567"), TooShort},
		}
		for _, c := range cases {
			r := h.send(t, "POST", "/api/password_resets/redemption", c.body, "", nil)
			checkProblem(t, c.label, r, 422, ValidationFailed)
			if errs := r.problem.Errors; errs == nil || len(*errs) != 1 || (*errs)[0].Field != "password" || (*errs)[0].Code != c.code {
				t.Errorf("%s: errors %v, want [{password %s}]", c.label, r.problem.Errors, c.code)
			}
		}
		if h.passwordHash(t, "ana@x.com") != before || h.count(t, `SELECT count(*) FROM password_resets WHERE used_at IS NOT NULL`) != 0 {
			t.Error("a rejected redemption changed the password or used the link")
		}
	})

	t.Run("concurrent", func(t *testing.T) {
		h := newAccountHarness(t, false)
		h.signUp(t, "ana@x.com", oldPassword)
		token := h.resetLink(t, "ana@x.com", "1 hour")
		passwords := []string{"primeira-senha", "segunda-senha"}
		codes := make([]int, 2)
		var wg sync.WaitGroup
		for i, p := range passwords {
			wg.Go(func() {
				codes[i] = h.send(t, "POST", "/api/password_resets/redemption", redemptionBody(token, p), "", nil).code
			})
		}
		wg.Wait()
		winner := -1
		for i, c := range codes {
			if c == 201 {
				winner = i
			}
		}
		if winner < 0 || codes[1-winner] != 404 {
			t.Fatalf("statuses %v, want one 201 and one 404", codes)
		}
		if ok, _ := (argon2.Passwords{}).Verify(h.passwordHash(t, "ana@x.com"), passwords[winner]); !ok {
			t.Errorf("stored hash does not verify the password of the 201")
		}
	})
}
