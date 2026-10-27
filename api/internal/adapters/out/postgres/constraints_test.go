package postgres_test

import (
	"context"
	"errors"
	"testing"
	"uuid"

	"github.com/MarcosVOS/ia-study/api/internal/adapters/out/postgres"
	"github.com/MarcosVOS/ia-study/api/internal/app"
	"github.com/MarcosVOS/ia-study/api/internal/domain/user"
	"github.com/MarcosVOS/ia-study/api/internal/testsupport"
)

func TestConstraints(t *testing.T) {
	t.Run("users_email_key", func(t *testing.T) {
		if got := postgres.Constraints["users_email_key"]; got != user.ErrEmailTaken {
			t.Fatalf("Constraints[users_email_key] = %v, want user.ErrEmailTaken", got)
		}
		pool := testsupport.Postgres(t)
		uow := newUnitOfWork(t, pool, postgres.Constraints)
		create := func() error {
			return uow.Do(context.Background(), func(ctx context.Context, tx app.Tx) error {
				return tx.Users().Create(ctx, user.User{ID: uuid.NewV7(), Email: "dup@x.com"}, "hash")
			})
		}
		if err := create(); err != nil {
			t.Fatal(err)
		}
		if err := create(); !errors.Is(err, user.ErrEmailTaken) {
			t.Fatalf("second account with the same email: %v, want user.ErrEmailTaken", err)
		}
	})
}
