package http

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
)

func deletionBody(password string) string {
	b, _ := json.Marshal(map[string]string{"password": password})
	return string(b)
}

// checkClearedCookie requires exactly one session cookie clearing the login session.
func checkClearedCookie(t *testing.T, label string, r response) {
	t.Helper()
	cs := sessionCookies(t, r)
	if len(cs) != 1 {
		t.Fatalf("%s: %d session cookies, want 1: %v", label, len(cs), r.header.Values("Set-Cookie"))
	}
	c := cs[0]
	if c.Value != "" || c.MaxAge != -1 || c.Path != "/api" || !c.HttpOnly {
		t.Errorf("%s: cookie %q, want an empty value with Max-Age=0, Path=/api and HttpOnly", label, c.Raw)
	}
	if !strings.Contains(r.header.Get("Set-Cookie"), "Max-Age=0") {
		t.Errorf("%s: Set-Cookie %q lacks Max-Age=0", label, r.header.Get("Set-Cookie"))
	}
}

// checkPasswordError requires a 422 whose errors are exactly one entry on password.
func checkPasswordError(t *testing.T, label string, r response, code FieldErrorCode) {
	t.Helper()
	checkProblem(t, label, r, 422, ValidationFailed)
	want := []FieldError{{Field: "password", Code: code}}
	if r.problem.Errors == nil || !slices.Equal(*r.problem.Errors, want) {
		t.Errorf("%s: errors %v, want %v", label, r.problem.Errors, want)
	}
}

// TestDeleteAccount covers POST /api/users/me/deletion at the boundary (US-05).
func TestDeleteAccount(t *testing.T) {
	const password = "12345678"

	t.Run("deleted", func(t *testing.T) {
		h := newAccountHarness(t, false)
		_, token := h.signUp(t, "ana@x.com", password)
		r := h.send(t, "POST", "/api/users/me/deletion", deletionBody(password), token, nil)
		if r.code != 204 {
			t.Fatalf("status %d body %s", r.code, r.body)
		}
		if len(r.body) != 0 {
			t.Errorf("body %q, want it empty", r.body)
		}
		checkClearedCookie(t, "deleted", r)
	})

	t.Run("sessions_gone", func(t *testing.T) {
		h := newAccountHarness(t, false)
		h.signUp(t, "ana@x.com", password)
		first := h.logIn(t, "ana@x.com", password)
		second := h.logIn(t, "ana@x.com", password)
		if r := h.send(t, "POST", "/api/users/me/deletion", deletionBody(password), first, nil); r.code != 204 {
			t.Fatalf("delete: status %d body %s", r.code, r.body)
		}
		for label, token := range map[string]string{"the cookie that deleted": first, "another session": second} {
			checkProblem(t, label, h.send(t, "GET", "/api/users/me", "", token, nil), 401, Unauthenticated)
		}
	})

	t.Run("email_free", func(t *testing.T) {
		h := newAccountHarness(t, false)
		before, token := h.signUp(t, "ana@x.com", password)
		if r := h.send(t, "POST", "/api/users/me/deletion", deletionBody(password), token, nil); r.code != 204 {
			t.Fatalf("delete: status %d body %s", r.code, r.body)
		}
		after, _ := h.signUp(t, "ana@x.com", "another-one")
		if after == before {
			t.Errorf("the new account kept the id %s of the deleted one", after)
		}
	})

	t.Run("login_refused", func(t *testing.T) {
		h := newAccountHarness(t, false)
		_, token := h.signUp(t, "ana@x.com", password)
		if r := h.send(t, "POST", "/api/users/me/deletion", deletionBody(password), token, nil); r.code != 204 {
			t.Fatalf("delete: status %d body %s", r.code, r.body)
		}
		r := h.send(t, "POST", "/api/sessions", credentials("ana@x.com", password), "", nil)
		checkProblem(t, "login after the deletion", r, 401, InvalidCredentials)
	})

	t.Run("wrong_password", func(t *testing.T) {
		h := newAccountHarness(t, false)
		_, token := h.signUp(t, "ana@x.com", password)
		h.resetLink(t, "ana@x.com", "1 hour")
		users, sessions, resets := h.counts(t)
		r := h.send(t, "POST", "/api/users/me/deletion", deletionBody(password+"x"), token, nil)
		checkPasswordError(t, "wrong password", r, InvalidPassword)
		if u, s, p := h.counts(t); u != users || s != sessions || p != resets {
			t.Errorf("rows %d/%d/%d, want %d/%d/%d unchanged", u, s, p, users, sessions, resets)
		}
		if r := h.send(t, "GET", "/api/users/me", "", token, nil); r.code != 200 {
			t.Errorf("after a wrong password, GET /api/users/me: %d, want 200", r.code)
		}
	})

	t.Run("password_required", func(t *testing.T) {
		h := newAccountHarness(t, false)
		_, token := h.signUp(t, "ana@x.com", password)
		users, sessions, resets := h.counts(t)
		for _, body := range []string{"{}", `{"password":""}`} {
			checkPasswordError(t, body, h.send(t, "POST", "/api/users/me/deletion", body, token, nil), Required)
		}
		if u, s, p := h.counts(t); u != users || s != sessions || p != resets {
			t.Errorf("rows %d/%d/%d, want %d/%d/%d unchanged", u, s, p, users, sessions, resets)
		}
	})

	t.Run("unauthenticated", func(t *testing.T) {
		h := newAccountHarness(t, false)
		h.signUp(t, "ana@x.com", password)
		users, sessions, resets := h.counts(t)
		for label, token := range map[string]string{"no cookie": "", "unknown cookie": "not-a-session"} {
			checkProblem(t, label, h.send(t, "POST", "/api/users/me/deletion", deletionBody(password), token, nil), 401, Unauthenticated)
		}
		if u, s, p := h.counts(t); u != users || s != sessions || p != resets {
			t.Errorf("rows %d/%d/%d, want %d/%d/%d unchanged", u, s, p, users, sessions, resets)
		}
	})

	t.Run("malformed", func(t *testing.T) {
		h := newAccountHarness(t, false)
		_, token := h.signUp(t, "ana@x.com", password)
		users, sessions, resets := h.counts(t)
		r := h.send(t, "POST", "/api/users/me/deletion", "{not json", token, nil)
		checkProblem(t, "malformed", r, 400, MalformedRequest)
		if u, s, p := h.counts(t); u != users || s != sessions || p != resets {
			t.Errorf("rows %d/%d/%d, want %d/%d/%d unchanged", u, s, p, users, sessions, resets)
		}
	})
}

// TestAccountDeletionLeavesNoRow is the cascade test of docs/backlog/README.md ("Valem
// para todos os itens"): every item that adds a table the student owns adds it to
// fillAccount below, and the walk requires it to be empty after the deletion.
//
// The list of tables is not hand-kept. It is walked from users over the foreign keys in
// information_schema, so a table added with its ON DELETE CASCADE enters this test by
// itself, and one added without a cascade fails it.
func TestAccountDeletionLeavesNoRow(t *testing.T) {
	const password = "12345678"
	h := newAccountHarness(t, false)
	id, token := h.signUp(t, "ana@x.com", password)
	other, _ := h.signUp(t, "bob@x.com", password)
	h.fillAccount(t, "ana@x.com", password)
	h.fillAccount(t, "bob@x.com", password)

	owned := h.ownedTables(t)
	if len(owned) < 2 {
		t.Fatalf("the walk from users found %v, want at least sessions and password_resets", owned)
	}
	for _, table := range owned {
		if n := h.countOwned(t, table, id); n == 0 {
			t.Fatalf("%s has no row of the student before the deletion: the check would pass vacuously", table)
		}
	}
	if n := h.count(t, `SELECT count(*) FROM login_attempts WHERE email = $1`, "ana@x.com"); n == 0 {
		t.Fatal("login_attempts has no row of the email before the deletion")
	}

	if r := h.send(t, "POST", "/api/users/me/deletion", deletionBody(password), token, nil); r.code != 204 {
		t.Fatalf("delete: status %d body %s", r.code, r.body)
	}

	if n := h.count(t, `SELECT count(*) FROM users WHERE id = $1::uuid`, id); n != 0 {
		t.Errorf("users rows of the student: %d, want 0", n)
	}
	for _, table := range owned {
		if n := h.countOwned(t, table, id); n != 0 {
			t.Errorf("%s rows of the student after the deletion: %d, want 0", table, n)
		}
		if n := h.countOwned(t, table, other); n == 0 {
			t.Errorf("%s lost the rows of the other student", table)
		}
	}
	if n := h.count(t, `SELECT count(*) FROM login_attempts WHERE email = $1`, "ana@x.com"); n != 0 {
		t.Errorf("login_attempts rows of the email: %d, want 0", n)
	}
	if n := h.count(t, `SELECT count(*) FROM login_attempts WHERE email = $1`, "bob@x.com"); n == 0 {
		t.Error("login_attempts lost the rows of the other student's email")
	}
	if n := h.count(t, `SELECT count(*) FROM users WHERE id = $1::uuid`, other); n != 1 {
		t.Errorf("users rows of the other student: %d, want 1", n)
	}
}

// logIn logs in and returns the session token of the new login session.
func (h accountHarness) logIn(t *testing.T, email, password string) string {
	t.Helper()
	r := h.send(t, "POST", "/api/sessions", credentials(email, password), "", nil)
	if r.code != 201 {
		t.Fatalf("log in %s: status %d body %s", email, r.code, r.body)
	}
	return sessionCookies(t, r)[0].Value
}

// fillAccount writes one row of everything the student owns, so the deletion has
// something to delete in every table ownedTables finds. Items 0009 onwards extend it.
func (h accountHarness) fillAccount(t *testing.T, email, password string) {
	t.Helper()
	h.logIn(t, email, password)                                          // a second sessions row
	h.resetLink(t, email, "1 hour")                                      // a password_resets row
	h.send(t, "POST", "/api/sessions", credentials(email, "x"), "", nil) // a login_attempts row
}

// ownedTables walks the foreign keys from users and returns every table that reaches it,
// in a stable order. A table with no foreign key to this chain (login_attempts, and
// River's own tables) is not here and is named explicitly by the test.
func (h accountHarness) ownedTables(t *testing.T) []string {
	t.Helper()
	rows, err := h.pool.Query(t.Context(), `
		WITH RECURSIVE fk AS (
			SELECT tc.table_name AS child, ccu.table_name AS parent
			FROM information_schema.table_constraints tc
			JOIN information_schema.key_column_usage kcu
				ON kcu.constraint_name = tc.constraint_name AND kcu.table_schema = tc.table_schema
			JOIN information_schema.constraint_column_usage ccu
				ON ccu.constraint_name = tc.constraint_name AND ccu.table_schema = tc.table_schema
			WHERE tc.constraint_type = 'FOREIGN KEY' AND tc.table_schema = 'public'
		), owned AS (
			SELECT child FROM fk WHERE parent = 'users'
			UNION
			SELECT fk.child FROM fk JOIN owned ON fk.parent = owned.child
		)
		SELECT child FROM owned ORDER BY child`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			t.Fatal(err)
		}
		out = append(out, name)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return out
}

// countOwned counts the rows of table that belong to the student, following the chain of
// user_id columns. A table whose path to users this cannot express fails the test, which
// is the item's cue to extend this helper along with fillAccount.
func (h accountHarness) countOwned(t *testing.T, table, userID string) int {
	t.Helper()
	path, ok := ownershipPath[table]
	if !ok {
		t.Fatalf("table %q reaches users but %s does not know how to count its rows of one student: add it to ownershipPath and to fillAccount", table, t.Name())
	}
	return h.count(t, `SELECT count(*) FROM `+table+` WHERE `+path, userID)
}

// ownershipPath is how a row of each owned table names its student. A new table joins
// here and in fillAccount, in the item that creates it.
var ownershipPath = map[string]string{
	"sessions":        "user_id = $1::uuid",
	"password_resets": "user_id = $1::uuid",
}

// counts is the number of rows in the three tables of the account today, for the checks
// that require a refused deletion to change nothing.
func (h accountHarness) counts(t *testing.T) (users, sessions, resets int) {
	t.Helper()
	return h.count(t, `SELECT count(*) FROM users`),
		h.count(t, `SELECT count(*) FROM sessions`),
		h.count(t, `SELECT count(*) FROM password_resets`)
}
