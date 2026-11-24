package postgres

import (
	"context"
	"errors"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/MarcosVOS/ia-study/api/internal/adapters/out/postgres/db"
	"github.com/MarcosVOS/ia-study/api/internal/app"
	"github.com/MarcosVOS/ia-study/api/internal/domain/user"
)

// users implements app.Users on the transaction.
type users struct{ q *db.Queries }

var _ app.Users = users{}

func (s *txScope) Users() app.Users { return users{q: db.New(s.tx)} }

func pgUUID(id uuid.UUID) pgtype.UUID { return pgtype.UUID{Bytes: id, Valid: true} }

func pgTime(t time.Time) pgtype.Timestamptz { return pgtype.Timestamptz{Time: t, Valid: true} }

func (r users) Create(ctx context.Context, u user.User, passwordHash string) error {
	return r.q.CreateUser(ctx, db.CreateUserParams{ID: pgUUID(u.ID), Email: u.Email, PasswordHash: passwordHash})
}

func (r users) Get(ctx context.Context, id uuid.UUID) (user.User, error) {
	row, err := r.q.GetUser(ctx, pgUUID(id))
	if err != nil {
		return user.User{}, err
	}
	return user.User{ID: row.ID.Bytes, Email: row.Email}, nil
}

func (r users) FindByEmail(ctx context.Context, email string) (user.User, string, bool, error) {
	row, err := r.q.FindUserByEmail(ctx, email)
	if errors.Is(err, pgx.ErrNoRows) {
		return user.User{}, "", false, nil
	}
	if err != nil {
		return user.User{}, "", false, err
	}
	return user.User{ID: row.ID.Bytes, Email: row.Email}, row.PasswordHash, true, nil
}

func (r users) FindByID(ctx context.Context, id uuid.UUID) (user.User, string, bool, error) {
	row, err := r.q.FindUserByID(ctx, pgUUID(id))
	if errors.Is(err, pgx.ErrNoRows) {
		return user.User{}, "", false, nil
	}
	if err != nil {
		return user.User{}, "", false, err
	}
	return user.User{ID: row.ID.Bytes, Email: row.Email}, row.PasswordHash, true, nil
}

func (r users) Delete(ctx context.Context, id uuid.UUID) error {
	return r.q.DeleteUser(ctx, pgUUID(id))
}

func (r users) CreateSession(ctx context.Context, s user.Session) error {
	return r.q.CreateSession(ctx, db.CreateSessionParams{
		ID: pgUUID(s.ID), UserID: pgUUID(s.UserID), TokenHash: s.TokenHash, LastUsedAt: pgTime(s.LastUsedAt),
	})
}

func (r users) FindSession(ctx context.Context, tokenHash []byte) (user.Session, bool, error) {
	row, err := r.q.FindSession(ctx, tokenHash)
	if errors.Is(err, pgx.ErrNoRows) {
		return user.Session{}, false, nil
	}
	if err != nil {
		return user.Session{}, false, err
	}
	return user.Session{ID: row.ID.Bytes, UserID: row.UserID.Bytes, TokenHash: row.TokenHash, LastUsedAt: row.LastUsedAt.Time}, true, nil
}

func (r users) TouchSession(ctx context.Context, id uuid.UUID, at time.Time) error {
	return r.q.TouchSession(ctx, db.TouchSessionParams{ID: pgUUID(id), LastUsedAt: pgTime(at)})
}

func (r users) DeleteSession(ctx context.Context, id uuid.UUID) error {
	return r.q.DeleteSession(ctx, pgUUID(id))
}

func (r users) RecentFailures(ctx context.Context, email string, since time.Time, limit int) ([]time.Time, error) {
	rows, err := r.q.RecentFailures(ctx, db.RecentFailuresParams{Email: email, AttemptedAt: pgTime(since), Limit: int32(limit)})
	if err != nil {
		return nil, err
	}
	out := make([]time.Time, len(rows))
	for i, t := range rows {
		out[i] = t.Time
	}
	return out, nil
}

func (r users) RecordFailure(ctx context.Context, email string, at time.Time) error {
	return r.q.RecordFailure(ctx, db.RecordFailureParams{Email: email, AttemptedAt: pgTime(at)})
}

func (r users) ClearFailures(ctx context.Context, email string) error {
	return r.q.ClearFailures(ctx, email)
}

func (r users) LockByEmail(ctx context.Context, email string) (user.User, bool, error) {
	row, err := r.q.LockUserByEmail(ctx, email)
	if errors.Is(err, pgx.ErrNoRows) {
		return user.User{}, false, nil
	}
	if err != nil {
		return user.User{}, false, err
	}
	return user.User{ID: row.ID.Bytes, Email: row.Email}, true, nil
}

func (r users) SetPassword(ctx context.Context, id uuid.UUID, passwordHash string) error {
	return r.q.SetPassword(ctx, db.SetPasswordParams{ID: pgUUID(id), PasswordHash: passwordHash})
}

func (r users) DeleteSessions(ctx context.Context, userID uuid.UUID) error {
	return r.q.DeleteUserSessions(ctx, pgUUID(userID))
}

func (r users) CountPasswordResets(ctx context.Context, userID uuid.UUID, since time.Time) (int, error) {
	n, err := r.q.CountPasswordResets(ctx, db.CountPasswordResetsParams{UserID: pgUUID(userID), CreatedAt: pgTime(since)})
	return int(n), err
}

func (r users) CreatePasswordReset(ctx context.Context, p user.PasswordReset) error {
	return r.q.CreatePasswordReset(ctx, db.CreatePasswordResetParams{ID: pgUUID(p.ID), UserID: pgUUID(p.UserID)})
}

func (r users) PasswordResetEmail(ctx context.Context, id uuid.UUID) (string, bool, error) {
	email, err := r.q.PasswordResetEmail(ctx, pgUUID(id))
	if errors.Is(err, pgx.ErrNoRows) {
		return "", false, nil
	}
	return email, err == nil, err
}

func (r users) SetPasswordResetToken(ctx context.Context, id uuid.UUID, tokenHash []byte, expiresAt time.Time) error {
	return r.q.SetPasswordResetToken(ctx, db.SetPasswordResetTokenParams{ID: pgUUID(id), TokenHash: tokenHash, ExpiresAt: pgTime(expiresAt)})
}

func (r users) FindPasswordReset(ctx context.Context, tokenHash []byte, lock bool) (user.PasswordReset, bool, error) {
	var (
		row db.FindPasswordResetRow
		err error
	)
	if lock {
		var locked db.LockPasswordResetRow
		locked, err = r.q.LockPasswordReset(ctx, tokenHash)
		row = db.FindPasswordResetRow(locked)
	} else {
		row, err = r.q.FindPasswordReset(ctx, tokenHash)
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return user.PasswordReset{}, false, nil
	}
	if err != nil {
		return user.PasswordReset{}, false, err
	}
	return user.PasswordReset{ID: row.ID.Bytes, UserID: row.UserID.Bytes, ExpiresAt: row.ExpiresAt.Time, Used: row.UsedAt.Valid}, true, nil
}

func (r users) UsePasswordResets(ctx context.Context, userID uuid.UUID, at time.Time) error {
	return r.q.UsePasswordResets(ctx, db.UsePasswordResetsParams{UserID: pgUUID(userID), UsedAt: pgTime(at)})
}

// The three sweeps of the periodic cleanup (item 0015). Each answers how many rows the
// statement took, which is what the job reports.

func (r users) DeleteIdleSessions(ctx context.Context, before time.Time) (int64, error) {
	return r.q.DeleteIdleSessions(ctx, pgTime(before))
}

func (r users) DeleteFinishedPasswordResets(ctx context.Context, now time.Time) (int64, error) {
	return r.q.DeleteFinishedPasswordResets(ctx, pgTime(now))
}

func (r users) DeleteOldLoginAttempts(ctx context.Context, before time.Time) (int64, error) {
	return r.q.DeleteOldLoginAttempts(ctx, pgTime(before))
}
