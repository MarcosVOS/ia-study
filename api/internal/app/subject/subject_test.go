package subject_test

import (
	"context"
	"errors"
	"sync"
	"testing"
	"uuid"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/MarcosVOS/ia-study/api/internal/adapters/out/postgres"
	appsubject "github.com/MarcosVOS/ia-study/api/internal/app/subject"
	"github.com/MarcosVOS/ia-study/api/internal/domain/subject"
	"github.com/MarcosVOS/ia-study/api/internal/testsupport"
)

// The subject use cases against PostgreSQL 18, one case per outcome of the Test policy
// row "Decides, against the database": ADR-0017 forbids a simulated database, and the
// unique index is what decides a repeated name, so a double is not an option here.

type env struct {
	svc  *appsubject.Service
	pool *pgxpool.Pool
}

func newEnv(t *testing.T) env {
	t.Helper()
	pool := testsupport.Postgres(t)
	uow, err := postgres.NewUnitOfWork(pool, postgres.Constraints)
	if err != nil {
		t.Fatal(err)
	}
	return env{svc: appsubject.New(uow), pool: pool}
}

// student writes one users row and returns its id, so the subjects of each case belong
// to someone the foreign key accepts.
func (e env) student(t *testing.T, email string) uuid.UUID {
	t.Helper()
	id := uuid.NewV7()
	if _, err := e.pool.Exec(context.Background(),
		`INSERT INTO users (id, email, password_hash) VALUES ($1::uuid, $2, 'hash')`,
		id.String(), email); err != nil {
		t.Fatal(err)
	}
	return id
}

func (e env) count(t *testing.T, sql string, args ...any) int {
	t.Helper()
	var n int
	if err := e.pool.QueryRow(context.Background(), sql, args...).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// names is the Name of each item of a page, in the order the page holds them.
func names(p appsubject.Page) []string {
	out := make([]string, len(p.Items))
	for i, s := range p.Items {
		out[i] = s.Subject.Name
	}
	return out
}

func equal(got, want []string) bool {
	if len(got) != len(want) {
		return false
	}
	for i := range got {
		if got[i] != want[i] {
			return false
		}
	}
	return true
}

func TestCreate(t *testing.T) {
	ctx := context.Background()

	t.Run("free_name", func(t *testing.T) {
		e := newEnv(t)
		ana := e.student(t, "ana@x.com")
		got, err := e.svc.Create(ctx, ana, "  Gestão e Qualidade de Software  ")
		if err != nil {
			t.Fatal(err)
		}
		if got.Subject.Name != "Gestão e Qualidade de Software" {
			t.Errorf("Name = %q, want the name trimmed at both ends", got.Subject.Name)
		}
		if got.Subject.UserID != ana || got.Subject.ID == (uuid.UUID{}) {
			t.Errorf("Subject = %+v, want the student's id and a new id", got)
		}
		if n := e.count(t, `SELECT count(*) FROM subjects WHERE user_id = $1::uuid`, ana.String()); n != 1 {
			t.Errorf("rows: %d, want 1", n)
		}
	})

	t.Run("duplicate", func(t *testing.T) {
		e := newEnv(t)
		ana := e.student(t, "ana@x.com")
		if _, err := e.svc.Create(ctx, ana, "Gestão e Qualidade de Software"); err != nil {
			t.Fatal(err)
		}
		// Same name_key: different case and no accents.
		if _, err := e.svc.Create(ctx, ana, "gestao e qualidade de software"); !errors.Is(err, subject.ErrNameTaken) {
			t.Errorf("second create = %v, want subject.ErrNameTaken", err)
		}
		if n := e.count(t, `SELECT count(*) FROM subjects WHERE user_id = $1::uuid`, ana.String()); n != 1 {
			t.Errorf("rows: %d, want 1", n)
		}
	})

	// C12: the unique index decides the race, not a read the application did first.
	t.Run("concurrent", func(t *testing.T) {
		e := newEnv(t)
		ana := e.student(t, "ana@x.com")

		const tries = 20
		start := make(chan struct{})
		errs := make([]error, tries)
		var wg sync.WaitGroup
		for i := range errs {
			wg.Add(1)
			go func() {
				defer wg.Done()
				<-start
				_, errs[i] = e.svc.Create(ctx, ana, "Gestão e Qualidade de Software")
			}()
		}
		close(start) // released together, never by sleeping
		wg.Wait()

		won, taken := 0, 0
		for i, err := range errs {
			switch {
			case err == nil:
				won++
			case errors.Is(err, subject.ErrNameTaken):
				taken++
			default:
				t.Errorf("create %d = %v, want nil or subject.ErrNameTaken", i, err)
			}
		}
		if won != 1 || taken != tries-1 {
			t.Errorf("%d created and %d refused, want 1 and %d", won, taken, tries-1)
		}
		if n := e.count(t, `SELECT count(*) FROM subjects WHERE user_id = $1::uuid`, ana.String()); n != 1 {
			t.Errorf("rows: %d, want 1", n)
		}
	})
}

func TestList(t *testing.T) {
	ctx := context.Background()

	// fill creates the names in the order given, so the order of the pages is the
	// statement's and never the order of creation.
	fill := func(t *testing.T, e env, owner uuid.UUID, names ...string) {
		t.Helper()
		for _, n := range names {
			if _, err := e.svc.Create(ctx, owner, n); err != nil {
				t.Fatalf("create %q: %v", n, err)
			}
		}
	}

	t.Run("first_page", func(t *testing.T) {
		e := newEnv(t)
		ana := e.student(t, "ana@x.com")
		fill(t, e, ana, "Redes de Computadores", "Banco de Dados", "Álgebra Linear")
		page, err := e.svc.List(ctx, ana, "", "", 2)
		if err != nil {
			t.Fatal(err)
		}
		if want := []string{"Álgebra Linear", "Banco de Dados"}; !equal(names(page), want) {
			t.Errorf("items = %v, want %v", names(page), want)
		}
		if page.NextCursor == "" {
			t.Error("NextCursor is empty, want one: a third subject follows")
		}
	})

	t.Run("with_a_cursor", func(t *testing.T) {
		e := newEnv(t)
		ana := e.student(t, "ana@x.com")
		fill(t, e, ana, "Redes de Computadores", "Banco de Dados", "Álgebra Linear")
		first, err := e.svc.List(ctx, ana, "", "", 2)
		if err != nil {
			t.Fatal(err)
		}
		second, err := e.svc.List(ctx, ana, "", first.NextCursor, 2)
		if err != nil {
			t.Fatal(err)
		}
		if want := []string{"Redes de Computadores"}; !equal(names(second), want) {
			t.Errorf("second page = %v, want %v", names(second), want)
		}
		if second.NextCursor != "" {
			t.Errorf("NextCursor = %q on the last page, want empty", second.NextCursor)
		}
	})

	t.Run("with_a_search", func(t *testing.T) {
		e := newEnv(t)
		ana := e.student(t, "ana@x.com")
		fill(t, e, ana, "Gestão e Qualidade de Software", "Banco de Dados", "Redes de Computadores")
		page, err := e.svc.List(ctx, ana, "QUALIDADE gestao", "", 50)
		if err != nil {
			t.Fatal(err)
		}
		if want := []string{"Gestão e Qualidade de Software"}; !equal(names(page), want) {
			t.Errorf("items = %v, want %v: every term matches, in any order and without accents", names(page), want)
		}
	})

	t.Run("a_cursor_of_another_search", func(t *testing.T) {
		e := newEnv(t)
		ana := e.student(t, "ana@x.com")
		fill(t, e, ana, "Gestão e Qualidade de Software", "Gestão de Projetos", "Banco de Dados")
		page, err := e.svc.List(ctx, ana, "gestao", "", 1)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := e.svc.List(ctx, ana, "", page.NextCursor, 1); !errors.Is(err, appsubject.ErrInvalidCursor) {
			t.Errorf("replayed without the search = %v, want ErrInvalidCursor", err)
		}
		if _, err := e.svc.List(ctx, ana, "gestao", page.NextCursor, 1); err != nil {
			t.Errorf("replayed with the same search = %v, want nil", err)
		}
	})

	t.Run("per_student", func(t *testing.T) {
		e := newEnv(t)
		ana := e.student(t, "ana@x.com")
		bob := e.student(t, "bob@x.com")
		fill(t, e, ana, "Banco de Dados")
		fill(t, e, bob, "Banco de Dados", "Redes de Computadores")
		page, err := e.svc.List(ctx, ana, "", "", 50)
		if err != nil {
			t.Fatal(err)
		}
		if want := []string{"Banco de Dados"}; !equal(names(page), want) {
			t.Errorf("Ana's list = %v, want %v while the table holds 3 rows", names(page), want)
		}
	})
}

func TestGet(t *testing.T) {
	ctx := context.Background()

	t.Run("own", func(t *testing.T) {
		e := newEnv(t)
		ana := e.student(t, "ana@x.com")
		created, err := e.svc.Create(ctx, ana, "Banco de Dados")
		if err != nil {
			t.Fatal(err)
		}
		got, err := e.svc.Get(ctx, ana, created.Subject.ID)
		if err != nil {
			t.Fatal(err)
		}
		if got != created {
			t.Errorf("Get = %+v, want %+v", got, created)
		}
	})

	t.Run("another_students", func(t *testing.T) {
		e := newEnv(t)
		ana := e.student(t, "ana@x.com")
		bob := e.student(t, "bob@x.com")
		his, err := e.svc.Create(ctx, bob, "Banco de Dados")
		if err != nil {
			t.Fatal(err)
		}
		if _, err := e.svc.Get(ctx, ana, his.Subject.ID); !errors.Is(err, subject.ErrNotFound) {
			t.Errorf("another student's id = %v, want subject.ErrNotFound", err)
		}
		// The same answer as an id nobody has, which is what RF-39 requires.
		if _, err := e.svc.Get(ctx, ana, uuid.NewV7()); !errors.Is(err, subject.ErrNotFound) {
			t.Errorf("an unknown id = %v, want subject.ErrNotFound", err)
		}
	})
}

func TestRename(t *testing.T) {
	ctx := context.Background()

	t.Run("free_name", func(t *testing.T) {
		e := newEnv(t)
		ana := e.student(t, "ana@x.com")
		created, err := e.svc.Create(ctx, ana, "Banco de Dados")
		if err != nil {
			t.Fatal(err)
		}
		got, err := e.svc.Rename(ctx, ana, created.Subject.ID, "  Banco de Dados II  ")
		if err != nil {
			t.Fatal(err)
		}
		if got.Subject.Name != "Banco de Dados II" || got.Subject.ID != created.Subject.ID {
			t.Errorf("Rename = %+v, want the same id with the trimmed new name", got)
		}
	})

	t.Run("its_own_name_key", func(t *testing.T) {
		e := newEnv(t)
		ana := e.student(t, "ana@x.com")
		created, err := e.svc.Create(ctx, ana, "gestao")
		if err != nil {
			t.Fatal(err)
		}
		got, err := e.svc.Rename(ctx, ana, created.Subject.ID, "Gestão")
		if err != nil {
			t.Fatalf("renaming to its own name_key: %v, want nil", err)
		}
		if got.Subject.Name != "Gestão" {
			t.Errorf("Name = %q, want Gestão", got.Subject.Name)
		}
	})

	t.Run("another_subjects_name_key", func(t *testing.T) {
		e := newEnv(t)
		ana := e.student(t, "ana@x.com")
		one, err := e.svc.Create(ctx, ana, "Banco de Dados")
		if err != nil {
			t.Fatal(err)
		}
		if _, err := e.svc.Create(ctx, ana, "Redes de Computadores"); err != nil {
			t.Fatal(err)
		}
		if _, err := e.svc.Rename(ctx, ana, one.Subject.ID, "REDES DE COMPUTADORES"); !errors.Is(err, subject.ErrNameTaken) {
			t.Errorf("rename onto another subject's name_key = %v, want subject.ErrNameTaken", err)
		}
		if n := e.count(t, `SELECT count(*) FROM subjects WHERE user_id = $1::uuid AND name = 'Banco de Dados'`, ana.String()); n != 1 {
			t.Error("the refused rename changed the name anyway")
		}
	})

	t.Run("an_invalid_name", func(t *testing.T) {
		e := newEnv(t)
		ana := e.student(t, "ana@x.com")
		created, err := e.svc.Create(ctx, ana, "Banco de Dados")
		if err != nil {
			t.Fatal(err)
		}
		if _, err := e.svc.Rename(ctx, ana, created.Subject.ID, "   "); !errors.Is(err, subject.ErrRequired) {
			t.Errorf("rename to whitespace = %v, want subject.ErrRequired", err)
		}
	})

	t.Run("another_students_id", func(t *testing.T) {
		e := newEnv(t)
		ana := e.student(t, "ana@x.com")
		bob := e.student(t, "bob@x.com")
		his, err := e.svc.Create(ctx, bob, "Banco de Dados")
		if err != nil {
			t.Fatal(err)
		}
		// Ownership is decided before the name rules, so an invalid body is still a
		// not-found and never tells Ana the subject exists.
		for _, name := range []string{"Qualquer Nome", "   "} {
			if _, err := e.svc.Rename(ctx, ana, his.Subject.ID, name); !errors.Is(err, subject.ErrNotFound) {
				t.Errorf("rename of another student's subject to %q = %v, want subject.ErrNotFound", name, err)
			}
		}
		if n := e.count(t, `SELECT count(*) FROM subjects WHERE id = $1::uuid AND name = 'Banco de Dados'`, his.Subject.ID.String()); n != 1 {
			t.Error("Bob's subject was renamed by Ana")
		}
	})
}
