package postgres_test

import (
	"context"
	"testing"
	"time"
	"uuid"

	"github.com/MarcosVOS/ia-study/api/internal/adapters/out/postgres"
	"github.com/MarcosVOS/ia-study/api/internal/app"
	"github.com/MarcosVOS/ia-study/api/internal/testsupport"
)

// TestCleanupStatementsDeleteOnlyWhatIsStale is the boundary of each sweep of item 0015
// at its own layer: the WHERE decides, with nothing read before it to disagree, and the
// row count it answers is what the job reports. A statement whose comparison slipped by
// one side would take a session a student is still using, or leave the rows this task
// exists to remove.
func TestCleanupStatementsDeleteOnlyWhatIsStale(t *testing.T) {
	ctx := context.Background()
	pool := testsupport.Postgres(t)
	uow, err := postgres.NewUnitOfWork(pool, postgres.Constraints)
	if err != nil {
		t.Fatal(err)
	}

	userID := uuid.NewV7()
	if _, err := pool.Exec(ctx, `INSERT INTO users (id, email, password_hash) VALUES ($1, 'ana@x.com', 'h')`, userID); err != nil {
		t.Fatal(err)
	}
	cutoff := time.Now().Truncate(time.Microsecond)

	// One row on each side of every cutoff, a minute away from it.
	stale, fresh := cutoff.Add(-time.Minute), cutoff.Add(time.Minute)
	staleSession, freshSession := uuid.NewV7(), uuid.NewV7()
	for _, s := range []struct {
		id uuid.UUID
		at time.Time
	}{{staleSession, stale}, {freshSession, fresh}} {
		if _, err := pool.Exec(ctx, `INSERT INTO sessions (id, user_id, token_hash, last_used_at)
			VALUES ($1, $2, $3, $4)`, s.id, userID, []byte(s.id.String()), s.at); err != nil {
			t.Fatal(err)
		}
	}
	expired, valid := uuid.NewV7(), uuid.NewV7()
	if _, err := pool.Exec(ctx, `INSERT INTO password_resets (id, user_id, token_hash, expires_at)
		VALUES ($1, $2, $3, $4), ($5, $2, $6, $7)`,
		expired, userID, []byte("expired"), stale, valid, []byte("valid"), fresh); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO login_attempts (email, attempted_at)
		VALUES ('stale@x.com', $1), ('fresh@x.com', $2)`, stale, fresh); err != nil {
		t.Fatal(err)
	}

	var sessions, resets, attempts int64
	if err := uow.Do(ctx, func(ctx context.Context, tx app.Tx) (err error) {
		if sessions, err = tx.Users().DeleteIdleSessions(ctx, cutoff); err != nil {
			return err
		}
		if resets, err = tx.Users().DeleteFinishedPasswordResets(ctx, cutoff); err != nil {
			return err
		}
		attempts, err = tx.Users().DeleteOldLoginAttempts(ctx, cutoff)
		return err
	}); err != nil {
		t.Fatal(err)
	}

	// What each statement answered is the count the job logs: one row each, never the
	// pair and never zero.
	for _, c := range []struct {
		name string
		got  int64
	}{{"DeleteIdleSessions", sessions}, {"DeleteFinishedPasswordResets", resets}, {"DeleteOldLoginAttempts", attempts}} {
		if c.got != 1 {
			t.Errorf("%s answered %d rows, want the 1 stale row", c.name, c.got)
		}
	}

	// And the fresh side of every boundary is still there.
	for _, c := range []struct {
		name string
		sql  string
		args []any
		want int
	}{
		{"the stale session", `SELECT count(*)::int FROM sessions WHERE id = $1`, []any{staleSession}, 0},
		{"the fresh session", `SELECT count(*)::int FROM sessions WHERE id = $1`, []any{freshSession}, 1},
		{"the expired link", `SELECT count(*)::int FROM password_resets WHERE id = $1`, []any{expired}, 0},
		{"the valid link", `SELECT count(*)::int FROM password_resets WHERE id = $1`, []any{valid}, 1},
		{"the stale attempt", `SELECT count(*)::int FROM login_attempts WHERE email = 'stale@x.com'`, nil, 0},
		{"the fresh attempt", `SELECT count(*)::int FROM login_attempts WHERE email = 'fresh@x.com'`, nil, 1},
	} {
		var n int
		if err := pool.QueryRow(ctx, c.sql, c.args...).Scan(&n); err != nil {
			t.Fatal(err)
		}
		if n != c.want {
			t.Errorf("%s: %d rows, want %d", c.name, n, c.want)
		}
	}

	// A used link goes whatever its expiry says, which is the other half of that WHERE.
	used := uuid.NewV7()
	if _, err := pool.Exec(ctx, `INSERT INTO password_resets (id, user_id, token_hash, expires_at, used_at)
		VALUES ($1, $2, $3, $4, $5)`, used, userID, []byte("used"), fresh, cutoff); err != nil {
		t.Fatal(err)
	}
	var removed int64
	if err := uow.Do(ctx, func(ctx context.Context, tx app.Tx) (err error) {
		removed, err = tx.Users().DeleteFinishedPasswordResets(ctx, cutoff)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if removed != 1 {
		t.Errorf("a used link that has not expired: %d rows deleted, want 1", removed)
	}
}
