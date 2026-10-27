package account_test

import (
	"context"
	"crypto/sha256"
	"errors"
	"math"
	"regexp"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/MarcosVOS/ia-study/api/internal/adapters/out/argon2"
	"github.com/MarcosVOS/ia-study/api/internal/adapters/out/postgres"
	"github.com/MarcosVOS/ia-study/api/internal/app/account"
	"github.com/MarcosVOS/ia-study/api/internal/domain/user"
	"github.com/MarcosVOS/ia-study/api/internal/testsupport"
)

var phc = regexp.MustCompile(`^\$argon2id\$v=19\$m=19456,t=2,p=1\$[A-Za-z0-9+/]{22}\$[A-Za-z0-9+/]{43}$`)

// counting wraps the real hasher and records every hash Verify receives.
type counting struct {
	argon2.Passwords
	mu       sync.Mutex
	verified []string
}

func (c *counting) Verify(hash, password string) (bool, error) {
	c.mu.Lock()
	c.verified = append(c.verified, hash)
	c.mu.Unlock()
	return c.Passwords.Verify(hash, password)
}

func (c *counting) reset() []string {
	c.mu.Lock()
	defer c.mu.Unlock()
	v := c.verified
	c.verified = nil
	return v
}

type env struct {
	svc       *account.Service
	pool      *pgxpool.Pool
	passwords *counting
}

func newEnv(t *testing.T) env {
	t.Helper()
	pool := testsupport.Postgres(t)
	uow, err := postgres.NewUnitOfWork(pool, postgres.Constraints)
	if err != nil {
		t.Fatal(err)
	}
	p := &counting{}
	svc, err := account.New(uow, p)
	if err != nil {
		t.Fatal(err)
	}
	return env{svc: svc, pool: pool, passwords: p}
}

func (e env) count(t *testing.T, sql string, args ...any) int {
	t.Helper()
	var n int
	if err := e.pool.QueryRow(context.Background(), sql, args...).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func (e env) exec(t *testing.T, sql string, args ...any) {
	t.Helper()
	if _, err := e.pool.Exec(context.Background(), sql, args...); err != nil {
		t.Fatal(err)
	}
}

func (e env) signUp(t *testing.T, email, password string) (user.User, string) {
	t.Helper()
	u, token, err := e.svc.SignUp(context.Background(), email, password)
	if err != nil {
		t.Fatalf("SignUp(%q): %v", email, err)
	}
	return u, token
}

// failures records n failed logins of email, aged by the given minutes.
func (e env) failures(t *testing.T, email string, minutesAgo ...int) {
	t.Helper()
	for _, m := range minutesAgo {
		e.exec(t, `INSERT INTO login_attempts (email, attempted_at) VALUES ($1, now() - make_interval(mins => $2))`, email, m)
	}
}

func TestSignUp(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()

	t.Run("stores_token_hash", func(t *testing.T) {
		u, token := e.signUp(t, "token@x.com", "password1")
		sum := sha256.Sum256([]byte(token))
		if n := e.count(t, `SELECT count(*) FROM sessions WHERE user_id = $1 AND token_hash = $2`, u.ID.String(), sum[:]); n != 1 {
			t.Fatalf("sessions with token_hash = sha256(token): %d, want 1", n)
		}
		// No column of sessions holds the token itself, in any representation.
		if n := e.count(t, `SELECT count(*) FROM sessions s WHERE position($1 in s::text) > 0 OR position(convert_to($1, 'UTF8') in s.token_hash) > 0`, token); n != 0 {
			t.Fatalf("sessions rows holding the token: %d, want 0", n)
		}
	})

	t.Run("stores_argon2id_hash", func(t *testing.T) {
		u, _ := e.signUp(t, "hash@x.com", "password1")
		var hash string
		if err := e.pool.QueryRow(ctx, `SELECT password_hash FROM users WHERE id = $1`, u.ID.String()).Scan(&hash); err != nil {
			t.Fatal(err)
		}
		if !phc.MatchString(hash) {
			t.Fatalf("password_hash %q does not match %s", hash, phc)
		}
		var p argon2.Passwords
		if ok, err := p.Verify(hash, "password1"); err != nil || !ok {
			t.Fatalf("stored hash does not verify the password: %v %v", ok, err)
		}
	})

	t.Run("concurrent_same_email", func(t *testing.T) {
		var wg sync.WaitGroup
		errs := make([]error, 2)
		for i := range errs {
			wg.Go(func() { _, _, errs[i] = e.svc.SignUp(ctx, "race@x.com", "password1") })
		}
		wg.Wait()
		var ok, taken int
		for _, err := range errs {
			switch {
			case err == nil:
				ok++
			case errors.Is(err, user.ErrEmailTaken):
				taken++
			default:
				t.Fatalf("SignUp: %v", err)
			}
		}
		if ok != 1 || taken != 1 {
			t.Fatalf("%d created and %d email taken, want 1 and 1", ok, taken)
		}
		if n := e.count(t, `SELECT count(*) FROM users WHERE email = 'race@x.com'`); n != 1 {
			t.Fatalf("users: %d, want 1", n)
		}
		if n := e.count(t, `SELECT count(*) FROM sessions s JOIN users u ON u.id = s.user_id WHERE u.email = 'race@x.com'`); n != 1 {
			t.Fatalf("sessions: %d, want 1", n)
		}
	})
}

func TestLogIn(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()

	t.Run("success_clears_attempts", func(t *testing.T) {
		e.signUp(t, "clear@x.com", "password1")
		e.failures(t, "clear@x.com", 1, 2)
		e.failures(t, "other@x.com", 1)
		if _, _, err := e.svc.LogIn(ctx, "clear@x.com", "password1"); err != nil {
			t.Fatal(err)
		}
		if n := e.count(t, `SELECT count(*) FROM login_attempts WHERE email = 'clear@x.com'`); n != 0 {
			t.Errorf("attempts of the email after success: %d, want 0", n)
		}
		if n := e.count(t, `SELECT count(*) FROM login_attempts WHERE email = 'other@x.com'`); n != 1 {
			t.Errorf("attempts of another email: %d, want 1", n)
		}
	})

	t.Run("failure_recorded", func(t *testing.T) {
		e.signUp(t, "fail@x.com", "password1")
		for _, c := range []struct{ email, normalized string }{{"fail@x.com", "fail@x.com"}, {" Nobody@X.com", "nobody@x.com"}} {
			_, _, err := e.svc.LogIn(ctx, c.email, "wrong-password")
			if !errors.Is(err, account.ErrInvalidCredentials) {
				t.Fatalf("LogIn(%q) = %v, want ErrInvalidCredentials", c.email, err)
			}
			if n := e.count(t, `SELECT count(*) FROM login_attempts WHERE email = $1`, c.normalized); n != 1 {
				t.Errorf("attempts of %q: %d, want 1", c.normalized, n)
			}
		}
	})

	t.Run("unknown_email_verifies_fixed_hash", func(t *testing.T) {
		e.passwords.reset()
		if _, _, err := e.svc.LogIn(ctx, "ghost@x.com", "password1"); !errors.Is(err, account.ErrInvalidCredentials) {
			t.Fatalf("LogIn = %v, want ErrInvalidCredentials", err)
		}
		got := e.passwords.reset()
		if len(got) != 1 {
			t.Fatalf("Verify called %d times, want 1", len(got))
		}
		if !phc.MatchString(got[0]) {
			t.Fatalf("fixed hash %q is not an Argon2id hash of door 7", got[0])
		}
		// It is the fixed hash: a second unknown email verifies the same one.
		_, _, _ = e.svc.LogIn(ctx, "ghost2@x.com", "password1")
		if again := e.passwords.reset(); len(again) != 1 || again[0] != got[0] {
			t.Fatalf("second unknown email verified %v, want [%s]", again, got[0])
		}
	})

	t.Run("attempt_limit", func(t *testing.T) {
		cases := []struct {
			name      string
			account   bool
			ages      []int
			password  string
			blocked   bool
			verifyRun bool
		}{
			{"4 failures, right password", true, []int{1, 2, 3, 4}, "password1", false, true},
			{"5 failures", true, []int{1, 2, 3, 4, 5}, "password1", true, false},
			{"5 failures, 1 older than 15 min", true, []int{1, 2, 3, 4, 16}, "password1", false, true},
			{"blocked, wrong password", true, []int{1, 2, 3, 4, 5}, "wrong-password", true, false},
			{"blocked, no account", false, []int{1, 2, 3, 4, 5}, "password1", true, false},
		}
		for i, c := range cases {
			email := "limit" + string(rune('a'+i)) + "@x.com"
			if c.account {
				e.signUp(t, email, "password1")
			}
			e.failures(t, email, c.ages...)
			e.passwords.reset()
			_, _, err := e.svc.LogIn(ctx, email, c.password)
			var be *account.BlockedError
			if blocked := errors.As(err, &be); blocked != c.blocked {
				t.Errorf("%s: LogIn = %v, blocked %v, want %v", c.name, err, blocked, c.blocked)
			}
			if !c.blocked && err != nil {
				t.Errorf("%s: LogIn = %v, want success", c.name, err)
			}
			if ran := len(e.passwords.reset()) > 0; ran != c.verifyRun {
				t.Errorf("%s: verifier ran %v, want %v", c.name, ran, c.verifyRun)
			}
		}
	})

	t.Run("retry_after", func(t *testing.T) {
		e.failures(t, "wait@x.com", 10, 9, 8, 7, 6)
		before := e.count(t, `SELECT count(*) FROM login_attempts WHERE email = 'wait@x.com'`)
		_, _, err := e.svc.LogIn(ctx, "wait@x.com", "password1")
		var be *account.BlockedError
		if !errors.As(err, &be) {
			t.Fatalf("LogIn = %v, want BlockedError", err)
		}
		if s := int(math.Ceil(be.RetryAfter.Seconds())); s < 300 || s > 301 {
			t.Errorf("Retry-After %d s (%v), want 300 or 301", s, be.RetryAfter)
		}
		if after := e.count(t, `SELECT count(*) FROM login_attempts WHERE email = 'wait@x.com'`); after != before {
			t.Errorf("attempts went from %d to %d while blocked, want no new row", before, after)
		}
	})

	t.Run("normalized_email", func(t *testing.T) {
		want, _ := e.signUp(t, "ana@x.com", "password1")
		got, _, err := e.svc.LogIn(ctx, " Ana@X.com ", "password1")
		if err != nil || got != want {
			t.Fatalf("LogIn(\" Ana@X.com \") = %v, %v; want %v", got, err, want)
		}
		for _, spelling := range []string{"ana@x.com", " ANA@x.com", "Ana@X.com ", "ana@X.COM", " ana@x.com "} {
			if _, _, err := e.svc.LogIn(ctx, spelling, "wrong-password"); !errors.Is(err, account.ErrInvalidCredentials) {
				t.Fatalf("LogIn(%q) = %v", spelling, err)
			}
		}
		var be *account.BlockedError
		if _, _, err := e.svc.LogIn(ctx, "ANA@X.COM", "password1"); !errors.As(err, &be) {
			t.Fatalf("after 5 failures under several spellings, LogIn = %v, want BlockedError", err)
		}
	})
}

func TestAuthenticate(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	lastUsed := func(t *testing.T, token string) time.Time {
		t.Helper()
		sum := sha256.Sum256([]byte(token))
		var at time.Time
		if err := e.pool.QueryRow(ctx, `SELECT last_used_at FROM sessions WHERE token_hash = $1`, sum[:]).Scan(&at); err != nil {
			t.Fatal(err)
		}
		return at
	}
	age := func(t *testing.T, token, interval string) {
		t.Helper()
		sum := sha256.Sum256([]byte(token))
		e.exec(t, `UPDATE sessions SET last_used_at = now() - $2::interval WHERE token_hash = $1`, sum[:], interval)
	}

	if _, _, err := e.svc.Authenticate(ctx, ""); !errors.Is(err, account.ErrUnauthenticated) {
		t.Errorf("no token: %v, want ErrUnauthenticated", err)
	}
	if _, _, err := e.svc.Authenticate(ctx, "forged-token-that-matches-nothing"); !errors.Is(err, account.ErrUnauthenticated) {
		t.Errorf("unknown token: %v, want ErrUnauthenticated", err)
	}

	_, expired := e.signUp(t, "expired@x.com", "password1")
	age(t, expired, "30 days 1 minute")
	if _, _, err := e.svc.Authenticate(ctx, expired); !errors.Is(err, account.ErrUnauthenticated) {
		t.Errorf("expired session: %v, want ErrUnauthenticated", err)
	}
	if n := e.count(t, `SELECT count(*) FROM sessions s JOIN users u ON u.id = s.user_id WHERE u.email = 'expired@x.com'`); n != 0 {
		t.Errorf("expired session rows: %d, want 0", n)
	}

	stale, staleToken := e.signUp(t, "stale@x.com", "password1")
	age(t, staleToken, "61 minutes")
	before := time.Now()
	id, refreshed, err := e.svc.Authenticate(ctx, staleToken)
	if err != nil || id != stale.ID || !refreshed {
		t.Errorf("stale session: %v, %v, %v; want %v, true, nil", id, refreshed, err, stale.ID)
	}
	if at := lastUsed(t, staleToken); at.Before(before.Add(-time.Second)) {
		t.Errorf("stale session last_used_at %v, want about now (%v)", at, before)
	}

	fresh, freshToken := e.signUp(t, "fresh@x.com", "password1")
	age(t, freshToken, "59 minutes")
	beforeFresh := lastUsed(t, freshToken)
	var xminBefore, xminAfter string
	sum := sha256.Sum256([]byte(freshToken))
	if err := e.pool.QueryRow(ctx, `SELECT xmin::text FROM sessions WHERE token_hash = $1`, sum[:]).Scan(&xminBefore); err != nil {
		t.Fatal(err)
	}
	id, refreshed, err = e.svc.Authenticate(ctx, freshToken)
	if err != nil || id != fresh.ID || refreshed {
		t.Errorf("fresh session: %v, %v, %v; want %v, false, nil", id, refreshed, err, fresh.ID)
	}
	if err := e.pool.QueryRow(ctx, `SELECT xmin::text FROM sessions WHERE token_hash = $1`, sum[:]).Scan(&xminAfter); err != nil {
		t.Fatal(err)
	}
	if xminAfter != xminBefore || !lastUsed(t, freshToken).Equal(beforeFresh) {
		t.Errorf("fresh session was written: xmin %s -> %s", xminBefore, xminAfter)
	}
}
