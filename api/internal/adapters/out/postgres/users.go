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
