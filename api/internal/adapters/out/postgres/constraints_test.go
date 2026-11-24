package postgres_test

import (
	"context"
	"errors"
	"testing"
	"uuid"

	"github.com/MarcosVOS/ia-study/api/internal/adapters/out/postgres"
	"github.com/MarcosVOS/ia-study/api/internal/app"
	"github.com/MarcosVOS/ia-study/api/internal/domain/document"
	"github.com/MarcosVOS/ia-study/api/internal/domain/subject"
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

	// C11: the unique index of invariant 3 is what decides a repeated name, so the
	// constraint it raises has to reach the use case as subject.ErrNameTaken.
	t.Run("subjects_user_id_name_key_key", func(t *testing.T) {
		if got := postgres.Constraints["subjects_user_id_name_key_key"]; got != subject.ErrNameTaken {
			t.Fatalf("Constraints[subjects_user_id_name_key_key] = %v, want subject.ErrNameTaken", got)
		}
		pool := testsupport.Postgres(t)
		uow := newUnitOfWork(t, pool, postgres.Constraints)
		owner := uuid.NewV7()
		if err := uow.Do(context.Background(), func(ctx context.Context, tx app.Tx) error {
			return tx.Users().Create(ctx, user.User{ID: owner, Email: "owner@x.com"}, "hash")
		}); err != nil {
			t.Fatal(err)
		}
		// The same (user_id, name_key) twice: the second name differs only by case and
		// accents, which the generated column folds away.
		create := func(name string) error {
			return uow.Do(context.Background(), func(ctx context.Context, tx app.Tx) error {
				return tx.Subjects().Create(ctx, subject.Subject{ID: uuid.NewV7(), UserID: owner, Name: name})
			})
		}
		if err := create("Gestão e Qualidade de Software"); err != nil {
			t.Fatal(err)
		}
		if err := create("GESTAO E QUALIDADE DE SOFTWARE"); !errors.Is(err, subject.ErrNameTaken) {
			t.Fatalf("second subject with the same name_key: %v, want subject.ErrNameTaken", err)
		}
		if n := count(t, pool, `SELECT count(*) FROM subjects`); n != 1 {
			t.Errorf("subjects rows: %d, want 1", n)
		}
	})

	// C14: an upload whose subject was deleted between its ownership read and the row
	// it writes (US-09). The foreign key is what catches it, so its name has to reach
	// the use case as subject.ErrNotFound - the same answer as a subject that never
	// existed (RF-39).
	t.Run("documents_subject_id_fkey", func(t *testing.T) {
		if got := postgres.Constraints["documents_subject_id_fkey"]; got != subject.ErrNotFound {
			t.Fatalf("Constraints[documents_subject_id_fkey] = %v, want subject.ErrNotFound", got)
		}
		pool := testsupport.Postgres(t)
		uow := newUnitOfWork(t, pool, postgres.Constraints)
		// A subject id nobody has: the insert the upload makes is the same one, and
		// what the database raises is the name the map has to carry.
		err := uow.Do(context.Background(), func(ctx context.Context, tx app.Tx) error {
			return tx.Documents().Create(ctx, document.Document{
				ID: uuid.NewV7(), SubjectID: uuid.NewV7(), Name: "aula-01.pdf", Status: document.Processing,
			})
		})
		if !errors.Is(err, subject.ErrNotFound) {
			t.Fatalf("a PDF under a subject that is gone: %v, want subject.ErrNotFound", err)
		}
		if n := count(t, pool, `SELECT count(*) FROM documents`); n != 0 {
			t.Errorf("documents rows: %d, want 0", n)
		}
	})
}
