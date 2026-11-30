package account_test

import (
	"context"
	"errors"
	"sync"
	"testing"
	"uuid"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/MarcosVOS/ia-study/api/internal/adapters/out/argon2"
	"github.com/MarcosVOS/ia-study/api/internal/adapters/out/postgres"
	"github.com/MarcosVOS/ia-study/api/internal/app"
	"github.com/MarcosVOS/ia-study/api/internal/app/account"
	"github.com/MarcosVOS/ia-study/api/internal/domain/user"
	"github.com/MarcosVOS/ia-study/api/internal/testsupport"
)

// recording counts the transactions a use case opens and how many are open right now, so
// a test can require that the password hashing happens between them and not inside one.
type recording struct {
	inner app.UnitOfWork
	mu    sync.Mutex
	calls int
	open  int
}

func (r *recording) Do(ctx context.Context, fn func(ctx context.Context, tx app.Tx) error) error {
	r.mu.Lock()
	r.calls, r.open = r.calls+1, r.open+1
	r.mu.Unlock()
	defer func() {
		r.mu.Lock()
		r.open--
		r.mu.Unlock()
	}()
	return r.inner.Do(ctx, fn)
}

func (r *recording) state() (calls, open int) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.calls, r.open
}

// watching wraps the real hasher and records how many transactions were open each time
// Verify ran, and with which stored hash.
type watching struct {
	argon2.Passwords
	uow      *recording
	mu       sync.Mutex
	openAt   []int
	verified []string
}

func (w *watching) Verify(hash, password string) (bool, error) {
	_, open := w.uow.state()
	w.mu.Lock()
	w.openAt = append(w.openAt, open)
	w.verified = append(w.verified, hash)
	w.mu.Unlock()
	return w.Passwords.Verify(hash, password)
}

func (w *watching) calls() ([]int, []string) {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.openAt, w.verified
}

// TestDeleteAccount covers the use case of US-05 at its own layer.
func TestDeleteAccount(t *testing.T) {
	ctx := context.Background()

	t.Run("records_no_attempt", func(t *testing.T) {
		e := newEnv(t)
		u, _ := e.signUp(t, "ana@x.com", "password1")
		if err := e.svc.DeleteAccount(ctx, u.ID, "wrong-password"); !fieldError(err, "password", user.ErrInvalidPassword) {
			t.Fatalf("DeleteAccount with a wrong password = %v, want a field error on password", err)
		}
		if n := e.count(t, `SELECT count(*) FROM login_attempts WHERE email = 'ana@x.com'`); n != 0 {
			t.Errorf("attempts after a wrong confirmation: %d, want 0", n)
		}
		if err := e.svc.DeleteAccount(ctx, u.ID, "password1"); err != nil {
			t.Fatal(err)
		}
		if n := e.count(t, `SELECT count(*) FROM login_attempts WHERE email = 'ana@x.com'`); n != 0 {
			t.Errorf("attempts after the deletion: %d, want 0", n)
		}
	})

	t.Run("blocked_email", func(t *testing.T) {
		e := newEnv(t)
		u, _ := e.signUp(t, "blocked@x.com", "password1")
		// Through real failed logins, so attempted_at and the window come from the same
		// clock. An SQL-relative fixture compares the database's clock with Go's.
		for range user.MaxFailures {
			if _, _, err := e.svc.LogIn(ctx, "blocked@x.com", "wrong-password"); !errors.Is(err, account.ErrInvalidCredentials) {
				t.Fatalf("failed login = %v, want ErrInvalidCredentials", err)
			}
		}
		var blocked *account.BlockedError
		if _, _, err := e.svc.LogIn(ctx, "blocked@x.com", "password1"); !errors.As(err, &blocked) {
			t.Fatalf("LogIn of a blocked email = %v, want BlockedError: the check would prove nothing", err)
		}
		if err := e.svc.DeleteAccount(ctx, u.ID, "password1"); err != nil {
			t.Fatalf("DeleteAccount of a blocked email: %v", err)
		}
		if n := e.count(t, `SELECT count(*) FROM users WHERE id = $1::uuid`, u.ID.String()); n != 0 {
			t.Errorf("users rows: %d, want 0", n)
		}
		if n := e.count(t, `SELECT count(*) FROM login_attempts WHERE email = 'blocked@x.com'`); n != 0 {
			t.Errorf("attempts after the deletion: %d, want 0", n)
		}
	})

	t.Run("already_gone", func(t *testing.T) {
		e := newEnv(t)
		u, _ := e.signUp(t, "gone@x.com", "password1")
		e.exec(t, `DELETE FROM users WHERE id = $1::uuid`, u.ID.String())
		if err := e.svc.DeleteAccount(ctx, u.ID, "password1"); err != nil {
			t.Errorf("DeleteAccount of an account already gone = %v, want nil", err)
		}
		if err := e.svc.DeleteAccount(ctx, uuid.NewV7(), "password1"); err != nil {
			t.Errorf("DeleteAccount of an id that never existed = %v, want nil", err)
		}
	})

	t.Run("concurrent", func(t *testing.T) {
		e := newEnv(t)
		u, _ := e.signUp(t, "race@x.com", "password1")
		// A row in every table the deletion must empty, so the counts below are not
		// assertions about tables that were empty all along.
		e.exec(t, `INSERT INTO password_resets (id, user_id) VALUES (uuidv7(), $1::uuid)`, u.ID.String())
		e.exec(t, `INSERT INTO subjects (id, user_id, name) VALUES (uuidv7(), $1::uuid, 'Gestão e Qualidade de Software')`, u.ID.String())
		e.exec(t, `INSERT INTO documents (id, subject_id, name, status, page_count)
			SELECT uuidv7(), id, 'aula-01.pdf', 'ready', 2 FROM subjects WHERE user_id = $1::uuid`, u.ID.String())
		e.exec(t, `INSERT INTO pages (id, document_id, number, text)
			SELECT uuidv7(), d.id, 1, 'texto da página' FROM documents d
			JOIN subjects s ON s.id = d.subject_id WHERE s.user_id = $1::uuid`, u.ID.String())
		// The six tables of item 0017: a question of that PDF with its four options, a
		// session presenting it, and a preparation over the same PDF.
		e.exec(t, `INSERT INTO questions (id, document_id, statement, explanation, cited_page_number)
			SELECT uuidv7(), d.id, 'O que é qualidade?', 'Porque sim.', 1 FROM documents d
			JOIN subjects s ON s.id = d.subject_id WHERE s.user_id = $1::uuid`, u.ID.String())
		e.exec(t, `INSERT INTO options (id, question_id, label, text, is_answer_key)
			SELECT uuidv7(), q.id, l.label, 'alternativa', l.label = 'A'
			FROM questions q JOIN documents d ON d.id = q.document_id
			JOIN subjects s ON s.id = d.subject_id, (VALUES ('A'), ('B'), ('C'), ('D')) AS l(label)
			WHERE s.user_id = $1::uuid`, u.ID.String())
		e.exec(t, `INSERT INTO quizzes (id, subject_id, kind, requested_count)
			SELECT uuidv7(), id, 'new', 5 FROM subjects WHERE user_id = $1::uuid`, u.ID.String())
		e.exec(t, `INSERT INTO quiz_questions (id, quiz_id, question_id, position)
			SELECT uuidv7(), z.id, q.id, 1 FROM quizzes z JOIN subjects s ON s.id = z.subject_id
			JOIN documents d ON d.subject_id = s.id JOIN questions q ON q.document_id = d.id
			WHERE s.user_id = $1::uuid`, u.ID.String())
		e.exec(t, `INSERT INTO quiz_preparations (id, subject_id, status, requested_count)
			SELECT uuidv7(), id, 'failed', 10 FROM subjects WHERE user_id = $1::uuid`, u.ID.String())
		e.exec(t, `INSERT INTO quiz_preparation_documents (quiz_preparation_id, document_id)
			SELECT p.id, d.id FROM quiz_preparations p JOIN subjects s ON s.id = p.subject_id
			JOIN documents d ON d.subject_id = s.id WHERE s.user_id = $1::uuid`, u.ID.String())
		e.exec(t, `INSERT INTO answers (id, quiz_question_id, question_id, option_id, is_correct, answered_at)
			SELECT uuidv7(), qq.id, qq.question_id, o.id, true, now()
			FROM quiz_questions qq
			  JOIN quizzes z ON z.id = qq.quiz_id
			  JOIN subjects s ON s.id = z.subject_id
			  JOIN options o ON o.question_id = qq.question_id AND o.is_answer_key
			WHERE s.user_id = $1::uuid`, u.ID.String())
		e.exec(t, `INSERT INTO reports (id, question_id, reason)
			SELECT uuidv7(), q.id, 'wrong_answer_key'
			FROM questions q
			  JOIN documents d ON d.id = q.document_id
			  JOIN subjects s ON s.id = d.subject_id
			WHERE s.user_id = $1::uuid`, u.ID.String())
		e.failures(t, "race@x.com", 1)
		filled := map[string]int{"login_attempts": e.count(t, `SELECT count(*) FROM login_attempts WHERE email = $1`, "race@x.com")}
		for _, table := range testsupport.OwnedTables(t, e.pool) {
			filled[table] = testsupport.CountOwned(t, e.pool, table, u.ID.String())
		}

		start := make(chan struct{})
		errs := make([]error, 2)
		var wg sync.WaitGroup
		for i := range errs {
			wg.Add(1)
			go func() {
				defer wg.Done()
				<-start
				errs[i] = e.svc.DeleteAccount(ctx, u.ID, "password1")
			}()
		}
		close(start)
		wg.Wait()
		for i, err := range errs {
			if err != nil {
				t.Errorf("deletion %d = %v, want nil", i, err)
			}
		}
		// Every table that reaches users, walked from the catalogue rather than listed
		// here, plus login_attempts, which has no foreign key to be found by.
		if n := e.count(t, `SELECT count(*) FROM users WHERE id = $1::uuid`, u.ID.String()); n != 0 {
			t.Errorf("users rows: %d, want 0", n)
		}
		tables := testsupport.OwnedTables(t, e.pool)
		if len(tables) < 2 {
			t.Fatalf("the walk from users found %v, want at least sessions and password_resets", tables)
		}
		for _, table := range tables {
			if n := testsupport.CountOwned(t, e.pool, table, u.ID.String()); n != 0 {
				t.Errorf("%s rows of the student: %d, want 0", table, n)
			}
		}
		if n := e.count(t, `SELECT count(*) FROM login_attempts WHERE email = $1`, "race@x.com"); n != 0 {
			t.Errorf("login_attempts rows of the email: %d, want 0", n)
		}
		// filled above and asserted empty here, so none of those counts is 0 either way.
		for table, before := range filled {
			if before == 0 {
				t.Errorf("%s had no row of the student before the deletion: its count proves nothing", table)
			}
		}
	})

	t.Run("verifies_outside_the_transaction", func(t *testing.T) {
		pool := testsupport.Postgres(t)
		base, err := postgres.NewUnitOfWork(pool, postgres.Constraints)
		if err != nil {
			t.Fatal(err)
		}
		uow := &recording{inner: base}
		passwords := &watching{uow: uow}
		svc, err := account.New(uow, passwords)
		if err != nil {
			t.Fatal(err)
		}
		u, _, err := svc.SignUp(ctx, "watch@x.com", "password1")
		if err != nil {
			t.Fatal(err)
		}
		hash := storedHash(t, pool, "watch@x.com")

		before, _ := uow.state()
		if err := svc.DeleteAccount(ctx, u.ID, "wrong-password"); !fieldError(err, "password", user.ErrInvalidPassword) {
			t.Fatalf("DeleteAccount with a wrong password = %v, want a field error on password", err)
		}
		after, _ := uow.state()
		if n := after - before; n != 1 {
			t.Errorf("a refused deletion opened %d transactions, want 1, the lookup", n)
		}
		openAt, verified := passwords.calls()
		if len(openAt) != 1 {
			t.Fatalf("Verify called %d times, want 1", len(openAt))
		}
		if openAt[0] != 0 {
			t.Errorf("%d transactions were open while Verify ran, want 0", openAt[0])
		}
		if verified[0] != hash {
			t.Errorf("Verify got the hash %q, want the account's %q", verified[0], hash)
		}

		if err := svc.DeleteAccount(ctx, u.ID, "password1"); err != nil {
			t.Fatal(err)
		}
		openAt, _ = passwords.calls()
		if len(openAt) != 2 {
			t.Fatalf("Verify called %d times in all, want 2", len(openAt))
		}
		if openAt[1] != 0 {
			t.Errorf("%d transactions were open while Verify ran for the deletion, want 0", openAt[1])
		}
	})
}

// storedHash is the password hash of the account of email.
func storedHash(t *testing.T, pool *pgxpool.Pool, email string) string {
	t.Helper()
	var hash string
	if err := pool.QueryRow(t.Context(), `SELECT password_hash FROM users WHERE email = $1`, email).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	return hash
}

// fieldError reports whether err is a validation error of exactly one field with rule.
func fieldError(err error, field string, rule error) bool {
	var ve *user.ValidationError
	if !errors.As(err, &ve) || len(ve.Fields) != 1 {
		return false
	}
	return ve.Fields[0].Field == field && errors.Is(ve.Fields[0].Err, rule)
}
