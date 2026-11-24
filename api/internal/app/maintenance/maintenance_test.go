package maintenance_test

import (
	"context"
	"errors"
	"io"
	"strings"
	"testing"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/MarcosVOS/ia-study/api/internal/adapters/out/postgres"
	"github.com/MarcosVOS/ia-study/api/internal/adapters/out/s3"
	"github.com/MarcosVOS/ia-study/api/internal/app"
	"github.com/MarcosVOS/ia-study/api/internal/app/document"
	"github.com/MarcosVOS/ia-study/api/internal/app/maintenance"
	"github.com/MarcosVOS/ia-study/api/internal/domain/user"
	"github.com/MarcosVOS/ia-study/api/internal/testsupport"
)

// The periodic cleanup against a real PostgreSQL and a real object storage (ADR-0017).
// What a sweep must not take is asserted beside what it takes, which is what the
// backlog's "Pronto quando" asks for: a stale row that goes and a valid one that stays.
//
// Age is produced by moving the service's clock forward, never by waiting: an object
// stored now is older than ObjectMinAge to a cleanup that believes it is two days from
// now, and that keeps the storage real.

type env struct {
	svc   *maintenance.Service
	pool  *pgxpool.Pool
	store app.ObjectStore
	now   time.Time
}

// newEnv builds the service over the real services, with a clock the test moves.
func newEnv(t *testing.T) *env {
	t.Helper()
	pool := testsupport.Postgres(t)
	uow, err := postgres.NewUnitOfWork(pool, postgres.Constraints)
	if err != nil {
		t.Fatal(err)
	}
	cfg := testsupport.Storage(t)
	e := &env{pool: pool, store: s3.NewStore(s3.NewClient(cfg), cfg.Bucket), now: time.Now()}
	e.svc = maintenance.New(uow, e.store, func() time.Time { return e.now })
	return e
}

func (e *env) exec(t *testing.T, sql string, args ...any) {
	t.Helper()
	if _, err := e.pool.Exec(context.Background(), sql, args...); err != nil {
		t.Fatal(err)
	}
}

func (e *env) count(t *testing.T, sql string, args ...any) int {
	t.Helper()
	var n int
	if err := e.pool.QueryRow(context.Background(), sql, args...).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// student writes one account and answers its id.
func (e *env) student(t *testing.T, email string) uuid.UUID {
	t.Helper()
	id := uuid.NewV7()
	e.exec(t, `INSERT INTO users (id, email, password_hash) VALUES ($1, $2, 'hash')`, id, email)
	return id
}

// session writes a login session whose last use is idle ago.
func (e *env) session(t *testing.T, userID uuid.UUID, idle time.Duration) uuid.UUID {
	t.Helper()
	id := uuid.NewV7()
	e.exec(t, `INSERT INTO sessions (id, user_id, token_hash, last_used_at) VALUES ($1, $2, $3, $4)`,
		id, userID, []byte(id.String()), e.now.Add(-idle))
	return id
}

// object stores one object under key, through the real storage.
func (e *env) object(t *testing.T, key string) {
	t.Helper()
	const body = "%PDF-1.7 a page of text"
	if err := e.store.Put(context.Background(), key, strings.NewReader(body), int64(len(body))); err != nil {
		t.Fatal(err)
	}
}

func (e *env) stored(t *testing.T, key string) bool {
	t.Helper()
	body, err := e.store.Get(context.Background(), key)
	if err != nil {
		return false
	}
	_ = body.Close()
	return true
}

// run moves the clock forward by ahead and runs the cleanup.
func (e *env) run(t *testing.T, ahead time.Duration) maintenance.Counts {
	t.Helper()
	e.now = e.now.Add(ahead)
	counts, err := e.svc.Run(context.Background())
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	return counts
}

func TestCleanup(t *testing.T) {
	t.Run("sessions", func(t *testing.T) {
		e := newEnv(t)
		ana := e.student(t, "ana@x.com")
		// Either side of the boundary of RNF-22, by a minute.
		idle := e.session(t, ana, user.SessionMaxIdle+time.Minute)
		fresh := e.session(t, ana, user.SessionMaxIdle-time.Minute)

		counts := e.run(t, 0)

		if n := e.count(t, `SELECT count(*) FROM sessions WHERE id = $1`, idle); n != 0 {
			t.Error("the session idle past RNF-22 is still there")
		}
		if n := e.count(t, `SELECT count(*) FROM sessions WHERE id = $1`, fresh); n != 1 {
			t.Error("a session inside the window was deleted")
		}
		if counts.Sessions != 1 {
			t.Errorf("Counts.Sessions = %d, want 1", counts.Sessions)
		}
	})

	t.Run("password_resets", func(t *testing.T) {
		e := newEnv(t)
		ana := e.student(t, "ana@x.com")
		used := uuid.NewV7()
		expired := uuid.NewV7()
		valid := uuid.NewV7()
		// Used: its token is spent, and the row still holds the unique index entry.
		e.exec(t, `INSERT INTO password_resets (id, user_id, token_hash, expires_at, used_at)
			VALUES ($1, $2, $3, $4, $5)`, used, ana, []byte("used"), e.now.Add(time.Hour), e.now)
		// Expired and never used: nobody can redeem it either (RNF-21).
		e.exec(t, `INSERT INTO password_resets (id, user_id, token_hash, expires_at)
			VALUES ($1, $2, $3, $4)`, expired, ana, []byte("expired"), e.now.Add(-time.Minute))
		e.exec(t, `INSERT INTO password_resets (id, user_id, token_hash, expires_at)
			VALUES ($1, $2, $3, $4)`, valid, ana, []byte("valid"), e.now.Add(time.Hour))

		counts := e.run(t, 0)

		for _, c := range []struct {
			id   uuid.UUID
			name string
			want int
		}{
			{used, "the used link", 0},
			{expired, "the expired link", 0},
			{valid, "the link that is still valid", 1},
		} {
			if n := e.count(t, `SELECT count(*) FROM password_resets WHERE id = $1`, c.id); n != c.want {
				t.Errorf("%s: %d rows, want %d", c.name, n, c.want)
			}
		}
		if counts.PasswordResets != 2 {
			t.Errorf("Counts.PasswordResets = %d, want 2", counts.PasswordResets)
		}
	})

	t.Run("login_attempts", func(t *testing.T) {
		e := newEnv(t)
		// Either side of the window of RNF-19, by a minute.
		e.exec(t, `INSERT INTO login_attempts (email, attempted_at) VALUES ('old@x.com', $1)`,
			e.now.Add(-user.FailureWindow-time.Minute))
		e.exec(t, `INSERT INTO login_attempts (email, attempted_at) VALUES ('new@x.com', $1)`,
			e.now.Add(-user.FailureWindow+time.Minute))

		counts := e.run(t, 0)

		if n := e.count(t, `SELECT count(*) FROM login_attempts WHERE email = 'old@x.com'`); n != 0 {
			t.Error("the attempt outside the window is still there")
		}
		if n := e.count(t, `SELECT count(*) FROM login_attempts WHERE email = 'new@x.com'`); n != 1 {
			t.Error("an attempt inside the window was deleted")
		}
		if counts.LoginAttempts != 1 {
			t.Errorf("Counts.LoginAttempts = %d, want 1", counts.LoginAttempts)
		}
	})

	t.Run("touches_nothing_else", func(t *testing.T) {
		e := newEnv(t)
		ana := e.student(t, "ana@x.com")
		e.session(t, ana, time.Hour)
		subjectID, documentID := uuid.NewV7(), uuid.NewV7()
		e.exec(t, `INSERT INTO subjects (id, user_id, name) VALUES ($1, $2, 'Gestão')`, subjectID, ana)
		e.exec(t, `INSERT INTO documents (id, subject_id, name, status, page_count)
			VALUES ($1, $2, 'aula-01.pdf', 'ready', 1)`, documentID, subjectID)
		e.exec(t, `INSERT INTO pages (id, document_id, number, text)
			VALUES (gen_random_uuid(), $1, 1, 'qualidade')`, documentID)

		counts := e.run(t, 0)

		for _, c := range []struct{ table, sql string }{
			{"users", `SELECT count(*) FROM users`},
			{"sessions", `SELECT count(*) FROM sessions`},
			{"subjects", `SELECT count(*) FROM subjects`},
			{"documents", `SELECT count(*) FROM documents`},
			{"pages", `SELECT count(*) FROM pages`},
		} {
			if n := e.count(t, c.sql); n != 1 {
				t.Errorf("%s rows: %d, want the 1 that was there", c.table, n)
			}
		}
		if counts != (maintenance.Counts{}) {
			t.Errorf("Counts = %+v, want every sweep to have taken nothing", counts)
		}
	})

	t.Run("runs_twice", func(t *testing.T) {
		e := newEnv(t)
		ana := e.student(t, "ana@x.com")
		e.session(t, ana, user.SessionMaxIdle+time.Minute)
		e.exec(t, `INSERT INTO login_attempts (email, attempted_at) VALUES ('old@x.com', $1)`,
			e.now.Add(-user.FailureWindow-time.Minute))
		orphan := document.ObjectKey(uuid.NewV7())
		e.object(t, orphan)

		first := e.run(t, 48*time.Hour)
		second := e.run(t, 0)

		if first.Sessions != 1 || first.LoginAttempts != 1 || first.Objects != 1 {
			t.Fatalf("the first run = %+v, want one of each", first)
		}
		// The second run is what River's retry does, and it has to be a no-op.
		if second != (maintenance.Counts{}) {
			t.Errorf("the second run = %+v, want nothing left to take", second)
		}
	})

	t.Run("orphan_object", func(t *testing.T) {
		e := newEnv(t)
		key := document.ObjectKey(uuid.NewV7())
		e.object(t, key)

		counts := e.run(t, maintenance.ObjectMinAge+time.Hour)

		if e.stored(t, key) {
			t.Error("the object with no PDF is still in the bucket")
		}
		if counts.Objects != 1 {
			t.Errorf("Counts.Objects = %d, want 1", counts.Objects)
		}
	})

	t.Run("object_with_a_row", func(t *testing.T) {
		e := newEnv(t)
		ana := e.student(t, "ana@x.com")
		subjectID := uuid.NewV7()
		e.exec(t, `INSERT INTO subjects (id, user_id, name) VALUES ($1, $2, 'Gestão')`, subjectID, ana)

		// Every status a PDF can hold while its object must be kept (RF-14).
		kept := map[string]string{}
		for _, status := range []string{"processing", "ready", "rejected"} {
			id := uuid.NewV7()
			switch status {
			case "ready":
				e.exec(t, `INSERT INTO documents (id, subject_id, name, status, page_count)
					VALUES ($1, $2, $3, 'ready', 1)`, id, subjectID, status+".pdf")
			case "rejected":
				e.exec(t, `INSERT INTO documents (id, subject_id, name, status, rejection_reason)
					VALUES ($1, $2, $3, 'rejected', 'scanned')`, id, subjectID, status+".pdf")
			default:
				e.exec(t, `INSERT INTO documents (id, subject_id, name, status)
					VALUES ($1, $2, $3, 'processing')`, id, subjectID, status+".pdf")
			}
			key := document.ObjectKey(id)
			e.object(t, key)
			kept[status] = key
		}

		counts := e.run(t, maintenance.ObjectMinAge+time.Hour)

		for status, key := range kept {
			if !e.stored(t, key) {
				t.Errorf("the object of the %s PDF was deleted", status)
			}
		}
		if counts.Objects != 0 {
			t.Errorf("Counts.Objects = %d, want 0: every object still has its PDF", counts.Objects)
		}
	})

	t.Run("object_too_young", func(t *testing.T) {
		e := newEnv(t)
		key := document.ObjectKey(uuid.NewV7())
		e.object(t, key)

		// An upload is between its object and its row for seconds, and this is the
		// window ADR-0007 puts a day of distance around.
		counts := e.run(t, maintenance.ObjectMinAge-time.Hour)

		if !e.stored(t, key) {
			t.Error("an object younger than 24 h was deleted")
		}
		if counts.Objects != 0 {
			t.Errorf("Counts.Objects = %d, want 0", counts.Objects)
		}
	})

	t.Run("foreign_keys", func(t *testing.T) {
		e := newEnv(t)
		keys := []string{
			// Another prefix: a backup, or whatever else shares the bucket one day.
			"backups/2026-11-24.tar",
			// No prefix at all.
			"README.txt",
			// This product's prefix, but not a key it writes.
			"documents/not-a-uuid.pdf",
			"documents/" + uuid.NewV7().String() + ".txt",
			// These two parse as a uuid and are not what ObjectKey writes: uuid.Parse
			// accepts the bare 32 hex digits and the uppercase spelling, so a sweep
			// that only parsed would map them onto a real id and take a key this
			// product never wrote (item 0015 door 2).
			"documents/0192f0c46b1e7c3a9a552b8f1d0e4c21.pdf",
			"documents/0192F0C4-6B1E-7C3A-9A55-2B8F1D0E4C21.pdf",
		}
		for _, key := range keys {
			e.object(t, key)
		}

		counts := e.run(t, 72*time.Hour)

		for _, key := range keys {
			if !e.stored(t, key) {
				t.Errorf("%q was deleted, and it is not this product's to delete", key)
			}
		}
		if counts.Objects != 0 {
			t.Errorf("Counts.Objects = %d, want 0", counts.Objects)
		}
	})

	t.Run("storage_refuses", func(t *testing.T) {
		e := newEnv(t)
		ana := e.student(t, "ana@x.com")
		idle := e.session(t, ana, user.SessionMaxIdle+time.Minute)
		key := document.ObjectKey(uuid.NewV7())
		e.object(t, key)

		refused := errors.New("the storage is unreachable")
		uow, err := postgres.NewUnitOfWork(e.pool, postgres.Constraints)
		if err != nil {
			t.Fatal(err)
		}
		svc := maintenance.New(uow, refusingStore{store: e.store, err: refused},
			func() time.Time { return e.now.Add(maintenance.ObjectMinAge + time.Hour) })

		_, err = svc.Run(context.Background())

		// The error goes up, so River fails the job and retries the whole task.
		if !errors.Is(err, refused) {
			t.Fatalf("Run = %v, want the storage's error", err)
		}
		// And what the earlier sweeps deleted stays deleted: the retry repeats them
		// over an empty set, which costs a scan and nothing else.
		if n := e.count(t, `SELECT count(*) FROM sessions WHERE id = $1`, idle); n != 0 {
			t.Error("the idle session came back after the storage refused")
		}
		if !e.stored(t, key) {
			t.Error("the object went away although the storage refused the delete")
		}
	})
}

// refusingStore lists what the real storage holds and refuses every delete, which is a
// storage that went away between the listing and the removal.
type refusingStore struct {
	store app.ObjectStore
	err   error
}

func (r refusingStore) Put(ctx context.Context, key string, body io.Reader, size int64) error {
	return r.store.Put(ctx, key, body, size)
}
func (r refusingStore) Get(ctx context.Context, key string) (io.ReadCloser, error) {
	return r.store.Get(ctx, key)
}
func (r refusingStore) Delete(context.Context, string) error { return r.err }
func (r refusingStore) List(ctx context.Context, prefix string) ([]app.Object, error) {
	return r.store.List(ctx, prefix)
}

// TestCleanupWindowsComeFromTheDomain: the cutoffs are the domain's constants and never
// a second literal, because two copies of a window drift and only one of them is the
// one the counter and the login read (RNF-19, RNF-22).
func TestCleanupWindowsComeFromTheDomain(t *testing.T) {
	e := newEnv(t)
	ana := e.student(t, "ana@x.com")

	// A session exactly one minute inside each constant stays; one minute outside goes.
	// A cleanup written against a different window would take the wrong one of each pair.
	inside := e.session(t, ana, user.SessionMaxIdle-time.Minute)
	outside := e.session(t, ana, user.SessionMaxIdle+time.Minute)
	e.exec(t, `INSERT INTO login_attempts (email, attempted_at) VALUES ('inside@x.com', $1)`,
		e.now.Add(-user.FailureWindow+time.Minute))
	e.exec(t, `INSERT INTO login_attempts (email, attempted_at) VALUES ('outside@x.com', $1)`,
		e.now.Add(-user.FailureWindow-time.Minute))

	e.run(t, 0)

	if n := e.count(t, `SELECT count(*) FROM sessions WHERE id = $1`, inside); n != 1 {
		t.Errorf("a session %v idle was deleted, and SessionMaxIdle is %v",
			user.SessionMaxIdle-time.Minute, user.SessionMaxIdle)
	}
	if n := e.count(t, `SELECT count(*) FROM sessions WHERE id = $1`, outside); n != 0 {
		t.Errorf("a session %v idle stayed, and SessionMaxIdle is %v",
			user.SessionMaxIdle+time.Minute, user.SessionMaxIdle)
	}
	if n := e.count(t, `SELECT count(*) FROM login_attempts WHERE email = 'inside@x.com'`); n != 1 {
		t.Errorf("an attempt inside FailureWindow (%v) was deleted", user.FailureWindow)
	}
	if n := e.count(t, `SELECT count(*) FROM login_attempts WHERE email = 'outside@x.com'`); n != 0 {
		t.Errorf("an attempt outside FailureWindow (%v) stayed", user.FailureWindow)
	}
}
