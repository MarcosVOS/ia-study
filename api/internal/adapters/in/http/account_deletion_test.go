package http

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/MarcosVOS/ia-study/api/internal/testsupport"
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

	owned := testsupport.OwnedTables(t, h.pool)
	if len(owned) < 2 {
		t.Fatalf("the walk from users found %v, want at least sessions and password_resets", owned)
	}
	for _, table := range owned {
		if n := testsupport.CountOwned(t, h.pool, table, id); n == 0 {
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
		if n := testsupport.CountOwned(t, h.pool, table, id); n != 0 {
			t.Errorf("%s rows of the student after the deletion: %d, want 0", table, n)
		}
		if n := testsupport.CountOwned(t, h.pool, table, other); n == 0 {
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
	token := h.logIn(t, email, password)                                     // a second sessions row
	h.resetLink(t, email, "1 hour")                                          // a password_resets row
	subjectID := h.createSubject(t, token, "Gestão e Qualidade de Software") // a subjects row
	doc := checkDocumentBody(t, "fill documents for "+email,
		h.upload(t, token, subjectID, "aula-01.pdf", pdf(2))) // a documents row
	// A pages row, which only the worker writes: here the fixture stands in for it.
	h.exec(t, `UPDATE documents SET status = 'ready', page_count = 2 WHERE id = $1::uuid`, doc.ID)
	h.exec(t, `INSERT INTO pages (id, document_id, number, text)
		VALUES (uuidv7(), $1::uuid, 1, 'texto da página 1'), (uuidv7(), $1::uuid, 2, 'texto da página 2')`, doc.ID)
	// The six tables of item 0017, which only the worker writes: a session of one
	// question generated from that PDF, and a preparation over the same PDF. Both of the
	// student, so the walk from users finds a row of each to require gone.
	h.exec(t, `INSERT INTO questions (id, document_id, statement, explanation, cited_page_number)
		VALUES (uuidv7(), $1::uuid, 'O que é qualidade?', 'Porque sim.', 1)`, doc.ID)
	h.exec(t, `INSERT INTO options (id, question_id, label, text, is_answer_key)
		SELECT uuidv7(), q.id, l.label, 'alternativa', l.label = 'A'
		FROM questions q, (VALUES ('A'), ('B'), ('C'), ('D')) AS l(label)
		WHERE q.document_id = $1::uuid`, doc.ID)
	h.exec(t, `INSERT INTO quizzes (id, subject_id, kind, requested_count)
		VALUES (uuidv7(), $1::uuid, 'new', 5)`, subjectID)
	h.exec(t, `INSERT INTO quiz_questions (id, quiz_id, question_id, position)
		SELECT uuidv7(), z.id, q.id, 1 FROM quizzes z, questions q
		WHERE z.subject_id = $1::uuid AND q.document_id = $2::uuid`, subjectID, doc.ID)
	h.exec(t, `INSERT INTO quiz_preparations (id, subject_id, status, requested_count)
		VALUES (uuidv7(), $1::uuid, 'failed', 10)`, subjectID)
	h.exec(t, `INSERT INTO quiz_preparation_documents (quiz_preparation_id, document_id)
		SELECT p.id, $2::uuid FROM quiz_preparations p WHERE p.subject_id = $1::uuid`, subjectID, doc.ID)
	// The answers row of item 0018: the question of that session, answered with its key.
	h.exec(t, `INSERT INTO answers (id, quiz_question_id, question_id, option_id, is_correct, answered_at)
		SELECT uuidv7(), qq.id, qq.question_id, o.id, true, now()
		FROM quiz_questions qq
		  JOIN quizzes z ON z.id = qq.quiz_id
		  JOIN options o ON o.question_id = qq.question_id AND o.is_answer_key
		WHERE z.subject_id = $1::uuid`, subjectID)
	// The reports row of item 0020: the question of that session, reported.
	h.exec(t, `INSERT INTO reports (id, question_id, reason)
		SELECT uuidv7(), q.id, 'wrong_answer_key' FROM questions q WHERE q.document_id = $1::uuid`, doc.ID)
	// Last: a login succeeded clears the attempts of the email, so the refused one has
	// to come after every login this fixture makes.
	h.send(t, "POST", "/api/sessions", credentials(email, "x"), "", nil) // a login_attempts row
}

// counts is the number of rows in the three tables of the account today, for the checks
// that require a refused deletion to change nothing.
func (h accountHarness) counts(t *testing.T) (users, sessions, resets int) {
	t.Helper()
	return h.count(t, `SELECT count(*) FROM users`),
		h.count(t, `SELECT count(*) FROM sessions`),
		h.count(t, `SELECT count(*) FROM password_resets`)
}
