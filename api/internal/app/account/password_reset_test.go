package account_test

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"
	"uuid"

	"github.com/MarcosVOS/ia-study/api/internal/adapters/out/postgres"
	"github.com/MarcosVOS/ia-study/api/internal/app"
	"github.com/MarcosVOS/ia-study/api/internal/app/account"
)

// The password reset use cases (item 0007).

// recordingUoW runs fn on a Tx that records which repositories it was asked for.
type recordingUoW struct{ calls []string }

func (u *recordingUoW) Do(ctx context.Context, fn func(context.Context, app.Tx) error) error {
	return fn(ctx, recordingTx{u})
}

type recordingTx struct{ u *recordingUoW }

func (t recordingTx) Jobs() app.Jobs { t.u.calls = append(t.u.calls, "Jobs"); return t }
func (t recordingTx) Users() app.Users {
	t.u.calls = append(t.u.calls, "Users")
	return nil
}
func (t recordingTx) Subjects() app.Subjects {
	t.u.calls = append(t.u.calls, "Subjects")
	return nil
}
func (t recordingTx) Documents() app.Documents {
	t.u.calls = append(t.u.calls, "Documents")
	return nil
}
func (t recordingTx) Quizzes() app.Quizzes {
	t.u.calls = append(t.u.calls, "Quizzes")
	return nil
}
func (t recordingTx) Enqueue(_ context.Context, job app.Job) error {
	t.u.calls = append(t.u.calls, "Enqueue "+job.Kind())
	return nil
}

func TestRequestPasswordReset(t *testing.T) {
	t.Run("same_statements", func(t *testing.T) {
		var calls [][]string
		for _, email := range []string{"ana@x.com", "nobody@x.com"} {
			uow := &recordingUoW{}
			svc, err := account.New(uow, &counting{})
			if err != nil {
				t.Fatal(err)
			}
			if err := svc.RequestPasswordReset(context.Background(), email); err != nil {
				t.Fatalf("%s: %v", email, err)
			}
			calls = append(calls, uow.calls)
		}
		want := []string{"Jobs", "Enqueue password_reset_request"}
		for i, c := range calls {
			if strings.Join(c, ",") != strings.Join(want, ",") {
				t.Errorf("email %d: calls %v, want %v", i, c, want)
			}
		}
	})
}

// mailer records the messages it sends; with fail set, it sends nothing and fails. With
// onSend set, it runs it before recording.
type mailer struct {
	mu     sync.Mutex
	sent   []app.Message
	fail   bool
	onSend func(app.Message)
}

func (m *mailer) Send(_ context.Context, msg app.Message) error {
	if m.onSend != nil {
		m.onSend(msg)
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.fail {
		return errors.New("smtp down")
	}
	m.sent = append(m.sent, msg)
	return nil
}

type resetEnv struct {
	env
	resets *account.Resets
	mail   *mailer
}

func newResetEnv(t *testing.T) resetEnv {
	t.Helper()
	e := newEnv(t)
	uow, err := postgres.NewUnitOfWork(e.pool, postgres.Constraints)
	if err != nil {
		t.Fatal(err)
	}
	m := &mailer{}
	return resetEnv{env: e, resets: account.NewResets(uow, m, "http://localhost:5173"), mail: m}
}

func (e resetEnv) signUp(t *testing.T, email string) uuid.UUID {
	t.Helper()
	u, _, err := e.svc.SignUp(context.Background(), email, "12345678")
	if err != nil {
		t.Fatal(err)
	}
	return u.ID
}

// links writes n links of the user created minutesAgo minutes ago.
func (e resetEnv) links(t *testing.T, userID uuid.UUID, n, minutesAgo int) {
	t.Helper()
	for range n {
		e.exec(t, `INSERT INTO password_resets (id, user_id, created_at) VALUES (uuidv7(), $1, now() - make_interval(mins => $2))`, userID, minutesAgo)
	}
}

func (e resetEnv) emailJobs(t *testing.T) int {
	return e.count(t, `SELECT count(*) FROM river_job WHERE kind = 'password_reset_email'`)
}

func TestRunPasswordResetRequest(t *testing.T) {
	ctx := context.Background()
	cases := []struct {
		label        string
		account      bool
		recent, old  int
		email        string
		wantInserted int
	}{
		{"0 links", true, 0, 0, "ana@x.com", 1},
		{"2 links", true, 2, 0, "ana@x.com", 1},
		{"3 links", true, 3, 0, "ana@x.com", 0},
		{"3 links, 1 older than an hour", true, 2, 1, "ana@x.com", 1},
		{"no account", false, 0, 0, "nobody@x.com", 0},
		{"normalised email", true, 0, 0, " Ana@X.com ", 1},
	}
	for _, c := range cases {
		t.Run(c.label, func(t *testing.T) {
			e := newResetEnv(t)
			id := e.signUp(t, "ana@x.com")
			e.links(t, id, c.recent, 0)
			e.links(t, id, c.old, 61)
			before := e.count(t, `SELECT count(*) FROM password_resets`)
			if err := e.resets.RunRequest(ctx, c.email); err != nil {
				t.Fatalf("RunRequest = %v, want nil", err)
			}
			if got := e.count(t, `SELECT count(*) FROM password_resets`) - before; got != c.wantInserted {
				t.Errorf("inserted %d links, want %d", got, c.wantInserted)
			}
			if got := e.emailJobs(t); got != c.wantInserted {
				t.Errorf("password_reset_email jobs %d, want %d", got, c.wantInserted)
			}
			if c.wantInserted == 1 {
				if n := e.count(t, `SELECT count(*) FROM password_resets r JOIN river_job j ON j.args->>'password_reset_id' = r.id::text
					WHERE r.token_hash IS NULL AND r.expires_at IS NULL AND j.kind = 'password_reset_email'`); n != 1 {
					t.Errorf("new link with null token and a job naming it: %d, want 1", n)
				}
			}
		})
	}

	t.Run("enqueue_failure_rolls_back", func(t *testing.T) {
		e := newResetEnv(t)
		e.signUp(t, "ana@x.com")
		e.exec(t, `ALTER TABLE river_job ADD CONSTRAINT refuse_email CHECK (kind <> 'password_reset_email')`)
		if err := e.resets.RunRequest(ctx, "ana@x.com"); err == nil {
			t.Fatal("RunRequest = nil, want the enqueue's error")
		}
		if n := e.count(t, `SELECT count(*) FROM password_resets`); n != 0 {
			t.Errorf("password_resets %d, want 0 after the rollback", n)
		}
	})

	t.Run("concurrent", func(t *testing.T) {
		e := newResetEnv(t)
		id := e.signUp(t, "ana@x.com")
		e.links(t, id, 2, 0)
		var wg sync.WaitGroup
		errs := make([]error, 2)
		for i := range 2 {
			wg.Go(func() { errs[i] = e.resets.RunRequest(ctx, "ana@x.com") })
		}
		wg.Wait()
		if err := errors.Join(errs...); err != nil {
			t.Fatal(err)
		}
		if n := e.count(t, `SELECT count(*) FROM password_resets`); n != 3 {
			t.Errorf("password_resets %d, want 3", n)
		}
		if n := e.emailJobs(t); n != 1 {
			t.Errorf("password_reset_email jobs %d, want 1", n)
		}
	})
}

var resetLinkRE = regexp.MustCompile(`http://localhost:5173/nova-senha#token=([A-Za-z0-9_-]{43})`)

// linkToken finds the one link in msg and checks its form.
func linkToken(t *testing.T, msg app.Message) string {
	t.Helper()
	all := resetLinkRE.FindAllStringSubmatch(msg.Text, -1)
	if len(all) != 1 {
		t.Fatalf("links in the text: %d, want 1: %q", len(all), msg.Text)
	}
	for _, line := range strings.Split(msg.Text, "\n") {
		if strings.Contains(line, "nova-senha") && !regexp.MustCompile(`^http://localhost:5173/nova-senha#token=[A-Za-z0-9_-]{43}$`).MatchString(line) {
			t.Errorf("link line %q does not match the door 5 form", line)
		}
	}
	return all[0][1]
}

func sha(token string) []byte {
	s := sha256.Sum256([]byte(token))
	return s[:]
}

func TestSendPasswordResetEmail(t *testing.T) {
	ctx := context.Background()
	at := time.Date(2026, 10, 28, 12, 0, 0, 0, time.UTC)

	newLink := func(t *testing.T, e resetEnv) uuid.UUID {
		t.Helper()
		e.signUp(t, "ana@x.com")
		if err := e.resets.RunRequest(ctx, "ana@x.com"); err != nil {
			t.Fatal(err)
		}
		var id uuid.UUID
		if err := e.pool.QueryRow(ctx, `SELECT id FROM password_resets`).Scan(&id); err != nil {
			t.Fatal(err)
		}
		return id
	}

	t.Run("sent", func(t *testing.T) {
		e := newResetEnv(t)
		e.resets.SetNow(func() time.Time { return at })
		id := newLink(t, e)
		var (
			stored  []byte
			expires time.Time
		)
		e.mail.onSend = func(app.Message) {
			if err := e.pool.QueryRow(ctx, `SELECT token_hash, expires_at FROM password_resets WHERE id = $1`, id).Scan(&stored, &expires); err != nil {
				t.Errorf("reading the link before the send: %v", err)
			}
		}
		if err := e.resets.SendEmail(ctx, id); err != nil {
			t.Fatalf("SendEmail = %v", err)
		}
		if len(e.mail.sent) != 1 {
			t.Fatalf("sent %d messages, want 1", len(e.mail.sent))
		}
		msg := e.mail.sent[0]
		if msg.To != "ana@x.com" || msg.Subject != "Redefinir sua senha do IA Study" ||
			!strings.Contains(msg.Text, "Ele vale por 1 hora e só pode ser usado uma vez.") {
			t.Errorf("message %+v", msg)
		}
		token := linkToken(t, msg)
		if raw, err := base64.RawURLEncoding.DecodeString(token); err != nil || len(raw) != 32 {
			t.Errorf("token %q is not 32 bytes in base64url (%v)", token, err)
		}
		if string(stored) != string(sha(token)) {
			t.Error("token_hash committed before the send is not the SHA-256 of the link's token")
		}
		if !expires.Equal(at.Add(time.Hour)) {
			t.Errorf("expires_at %v, want %v", expires, at.Add(time.Hour))
		}
	})

	t.Run("retry_overwrites", func(t *testing.T) {
		e := newResetEnv(t)
		id := newLink(t, e)
		e.mail.fail = true
		e.resets.SetNow(func() time.Time { return at })
		if err := e.resets.SendEmail(ctx, id); err == nil {
			t.Fatal("SendEmail with a failing mailer = nil, want an error")
		}
		var firstHash []byte
		var firstExpiry time.Time
		if err := e.pool.QueryRow(ctx, `SELECT token_hash, expires_at FROM password_resets WHERE id = $1`, id).Scan(&firstHash, &firstExpiry); err != nil {
			t.Fatal(err)
		}
		e.mail.fail = false
		e.resets.SetNow(func() time.Time { return at.Add(time.Minute) })
		if err := e.resets.SendEmail(ctx, id); err != nil {
			t.Fatalf("second attempt = %v", err)
		}
		var hash []byte
		var expiry time.Time
		if err := e.pool.QueryRow(ctx, `SELECT token_hash, expires_at FROM password_resets WHERE id = $1`, id).Scan(&hash, &expiry); err != nil {
			t.Fatal(err)
		}
		if string(hash) == string(firstHash) || expiry.Equal(firstExpiry) {
			t.Error("the second attempt kept the first token hash or expiry")
		}
		token := linkToken(t, e.mail.sent[0])
		if string(hash) != string(sha(token)) {
			t.Error("the sent link does not hash to the stored token_hash")
		}
		if n := e.count(t, `SELECT count(*) FROM password_resets WHERE token_hash = $1`, firstHash); n != 0 {
			t.Error("the first attempt's token still matches a link")
		}
	})

	t.Run("no_row", func(t *testing.T) {
		e := newResetEnv(t)
		if err := e.resets.SendEmail(ctx, uuid.NewV7()); err != nil {
			t.Fatalf("SendEmail = %v, want nil", err)
		}
		if len(e.mail.sent) != 0 {
			t.Errorf("sent %d messages, want 0", len(e.mail.sent))
		}
	})
}

func TestVerifyPasswordReset(t *testing.T) {
	ctx := context.Background()
	at := time.Date(2026, 10, 28, 12, 0, 0, 0, time.UTC)
	e := newResetEnv(t)
	e.svc.SetNow(func() time.Time { return at })
	id := e.signUp(t, "ana@x.com")
	link := func(expires time.Time, used bool) string {
		b := make([]byte, 32)
		_, _ = rand.Read(b)
		token := base64.RawURLEncoding.EncodeToString(b)
		var usedAt *time.Time
		if used {
			usedAt = &at
		}
		e.exec(t, `INSERT INTO password_resets (id, user_id, token_hash, expires_at, used_at) VALUES (uuidv7(), $1, $2, $3, $4)`, id, sha(token), expires, usedAt)
		return token
	}
	fresh := link(at.Add(time.Second), false)
	cases := map[string]string{
		"empty":      "",
		"unknown":    rand.Text(),
		"expiry now": link(at, false),
		"expired":    link(at.Add(-time.Second), false),
		"used":       link(at.Add(time.Hour), true),
	}
	before := e.count(t, `SELECT count(*) FROM password_resets WHERE used_at IS NOT NULL`)
	if err := e.svc.VerifyPasswordReset(ctx, fresh); err != nil {
		t.Errorf("fresh: %v, want nil", err)
	}
	if n := e.count(t, `SELECT count(*) FROM password_resets WHERE used_at IS NOT NULL`); n != before {
		t.Error("verifying wrote a row")
	}
	for label, token := range cases {
		if err := e.svc.VerifyPasswordReset(ctx, token); !errors.Is(err, account.ErrPasswordResetInvalid) {
			t.Errorf("%s: %v, want ErrPasswordResetInvalid", label, err)
		}
	}
}

func TestRedeemPasswordReset(t *testing.T) {
	ctx := context.Background()

	link := func(t *testing.T, e resetEnv, userID uuid.UUID) string {
		t.Helper()
		b := make([]byte, 32)
		_, _ = rand.Read(b)
		token := base64.RawURLEncoding.EncodeToString(b)
		e.exec(t, `INSERT INTO password_resets (id, user_id, token_hash, expires_at) VALUES (uuidv7(), $1, $2, now() + interval '1 hour')`, userID, sha(token))
		return token
	}

	t.Run("marks_other_links_used", func(t *testing.T) {
		e := newResetEnv(t)
		ana := e.signUp(t, "ana@x.com")
		bia := e.signUp(t, "bia@x.com")
		token := link(t, e, ana)
		link(t, e, ana)
		e.links(t, ana, 1, 0)
		link(t, e, bia)
		if _, _, err := e.svc.RedeemPasswordReset(ctx, token, "nova-senha"); err != nil {
			t.Fatal(err)
		}
		if n := e.count(t, `SELECT count(*) FROM password_resets WHERE user_id = $1 AND used_at IS NULL`, ana); n != 0 {
			t.Errorf("unused links of the user %d, want 0", n)
		}
		if n := e.count(t, `SELECT count(*) FROM password_resets WHERE user_id = $1 AND used_at IS NULL`, bia); n != 1 {
			t.Errorf("unused links of another user %d, want 1", n)
		}
	})

	t.Run("concurrent", func(t *testing.T) {
		e := newResetEnv(t)
		token := link(t, e, e.signUp(t, "ana@x.com"))
		passwords := []string{"primeira-senha", "segunda-senha"}
		errs := make([]error, 2)
		var wg sync.WaitGroup
		for i, p := range passwords {
			wg.Go(func() { _, _, errs[i] = e.svc.RedeemPasswordReset(ctx, token, p) })
		}
		wg.Wait()
		winner := -1
		for i, err := range errs {
			if err == nil {
				winner = i
			}
		}
		if winner < 0 || !errors.Is(errs[1-winner], account.ErrPasswordResetInvalid) {
			t.Fatalf("errors %v, want one nil and one ErrPasswordResetInvalid", errs)
		}
		var hash string
		if err := e.pool.QueryRow(ctx, `SELECT password_hash FROM users`).Scan(&hash); err != nil {
			t.Fatal(err)
		}
		if ok, _ := e.passwords.Verify(hash, passwords[winner]); !ok {
			t.Error("the stored hash does not verify the winner's password")
		}
	})
}
