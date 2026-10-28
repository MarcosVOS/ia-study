package postgres_test

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
	"uuid"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/propagation"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"

	"github.com/MarcosVOS/ia-study/api/internal/adapters/out/postgres"
	"github.com/MarcosVOS/ia-study/api/internal/app"
	"github.com/MarcosVOS/ia-study/api/internal/app/account"
	"github.com/MarcosVOS/ia-study/api/internal/testsupport"
)

type testJob struct {
	N int `json:"n"`
}

func (testJob) Kind() string  { return "test_job" }
func (testJob) Queue() string { return "test" }

func newUnitOfWork(t *testing.T, pool *pgxpool.Pool, constraints map[string]error) *postgres.UnitOfWork {
	t.Helper()
	uow, err := postgres.NewUnitOfWork(pool, constraints)
	if err != nil {
		t.Fatal(err)
	}
	return uow
}

func count(t *testing.T, pool *pgxpool.Pool, sql string) int {
	t.Helper()
	var n int
	if err := pool.QueryRow(context.Background(), sql).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func exec(t *testing.T, pool *pgxpool.Pool, sql string) {
	t.Helper()
	if _, err := pool.Exec(context.Background(), sql); err != nil {
		t.Fatal(err)
	}
}

func TestUnitOfWorkCommitKeepsJob(t *testing.T) {
	pool := testsupport.Postgres(t)
	err := newUnitOfWork(t, pool, nil).Do(context.Background(), func(ctx context.Context, tx app.Tx) error {
		return tx.Jobs().Enqueue(ctx, testJob{N: 1})
	})
	if err != nil {
		t.Fatalf("Do = %v, want nil", err)
	}
	if n := count(t, pool, `SELECT count(*) FROM river_job WHERE kind = 'test_job'`); n != 1 {
		t.Fatalf("river_job rows of kind test_job = %d, want 1", n)
	}
}

func TestUnitOfWorkErrorRollsBack(t *testing.T) {
	pool := testsupport.Postgres(t)
	exec(t, pool, `CREATE TABLE items (name text)`)
	want := errors.New("use case failed")
	err := newUnitOfWork(t, pool, nil).Do(context.Background(), func(ctx context.Context, tx app.Tx) error {
		if err := tx.Jobs().Enqueue(ctx, testJob{N: 2}); err != nil {
			return err
		}
		if err := insertItem(ctx, tx, "a"); err != nil {
			return err
		}
		return want
	})
	if !errors.Is(err, want) {
		t.Fatalf("Do = %v, want the callback's error", err)
	}
	if n := count(t, pool, `SELECT count(*) FROM river_job`); n != 0 {
		t.Fatalf("river_job rows after rollback = %d, want 0", n)
	}
	if n := count(t, pool, `SELECT count(*) FROM items`); n != 0 {
		t.Fatalf("items rows after rollback = %d, want 0", n)
	}
}

func TestUnitOfWorkPanicRollsBack(t *testing.T) {
	pool := testsupport.Postgres(t)
	uow := newUnitOfWork(t, pool, nil)
	got := func() (p any) {
		defer func() { p = recover() }()
		_ = uow.Do(context.Background(), func(ctx context.Context, tx app.Tx) error {
			if err := tx.Jobs().Enqueue(ctx, testJob{N: 3}); err != nil {
				t.Fatal(err)
			}
			panic("boom")
		})
		return nil
	}()
	if got != "boom" {
		t.Fatalf("recovered %v, want the panic value boom", got)
	}
	if n := count(t, pool, `SELECT count(*) FROM river_job`); n != 0 {
		t.Fatalf("river_job rows after panic = %d, want 0", n)
	}
	if n := pool.Stat().AcquiredConns(); n != 0 {
		t.Fatalf("connections still acquired after panic = %d, want 0", n)
	}
}

var errNameTaken = errors.New("name taken")

func TestUnitOfWorkTranslatesConstraint(t *testing.T) {
	pool := testsupport.Postgres(t)
	exec(t, pool, `CREATE TABLE items (name text CONSTRAINT items_name_key UNIQUE)`)
	exec(t, pool, `CREATE TABLE deferred_items (name text CONSTRAINT deferred_items_name_key UNIQUE DEFERRABLE INITIALLY DEFERRED)`)
	uow := newUnitOfWork(t, pool, map[string]error{
		"items_name_key":          errNameTaken,
		"deferred_items_name_key": errNameTaken,
	})
	for _, table := range []string{"items", "deferred_items"} {
		t.Run(table, func(t *testing.T) {
			err := uow.Do(context.Background(), func(ctx context.Context, tx app.Tx) error {
				if err := insertInto(ctx, tx, table, "x"); err != nil {
					return err
				}
				return insertInto(ctx, tx, table, "x")
			})
			if !errors.Is(err, errNameTaken) {
				t.Fatalf("Do = %v, want errors.Is the domain error", err)
			}
			var pgErr *pgconn.PgError
			if !errors.As(err, &pgErr) || pgErr.ConstraintName != table+"_name_key" {
				t.Fatalf("Do = %v, want a *pgconn.PgError for %s_name_key in the chain", err, table)
			}
		})
	}
}

func TestUnitOfWorkUnregisteredConstraint(t *testing.T) {
	pool := testsupport.Postgres(t)
	exec(t, pool, `CREATE TABLE items (name text CONSTRAINT items_name_key UNIQUE)`)
	exec(t, pool, `CREATE TABLE others (name text CONSTRAINT others_name_key UNIQUE)`)
	uow := newUnitOfWork(t, pool, map[string]error{"others_name_key": errNameTaken})
	err := uow.Do(context.Background(), func(ctx context.Context, tx app.Tx) error {
		if err := insertInto(ctx, tx, "items", "x"); err != nil {
			return err
		}
		return insertInto(ctx, tx, "items", "x")
	})
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) || pgErr.ConstraintName != "items_name_key" {
		t.Fatalf("Do = %v, want the *pgconn.PgError for items_name_key", err)
	}
	if errors.Is(err, errNameTaken) {
		t.Fatalf("Do = %v matches a registered domain error, want none", err)
	}
}

func insertItem(ctx context.Context, tx app.Tx, name string) error {
	return insertInto(ctx, tx, "items", name)
}

func insertInto(ctx context.Context, tx app.Tx, table, name string) error {
	return postgres.ExecInTx(ctx, tx, `INSERT INTO `+table+` (name) VALUES ($1)`, name)
}

// spans installs an in-memory tracer provider as the global one, which the pool's
// tracer reads, and returns the exporter.
func spans(t *testing.T) (*tracetest.InMemoryExporter, *sdktrace.TracerProvider) {
	t.Helper()
	exp := tracetest.NewInMemoryExporter()
	tp := sdktrace.NewTracerProvider(sdktrace.WithSyncer(exp))
	prev := otel.GetTracerProvider()
	otel.SetTracerProvider(tp)
	t.Cleanup(func() { otel.SetTracerProvider(prev) })
	return exp, tp
}

func TestQuerySpan(t *testing.T) {
	exp, tp := spans(t)
	pool := testsupport.Postgres(t)
	uow := newUnitOfWork(t, pool, nil)
	exp.Reset()

	ctx, parent := tp.Tracer("test").Start(context.Background(), "parent")
	var n int
	if err := pool.QueryRow(ctx, `SELECT 41 + 1`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if err := uow.Do(ctx, func(ctx context.Context, tx app.Tx) error {
		return tx.Jobs().Enqueue(ctx, testJob{N: 4})
	}); err != nil {
		t.Fatal(err)
	}
	parent.End()

	// Each query's span is a child of the parent; pgx's prepare step nests below it.
	var sawSelect, sawInsert bool
	for _, s := range exp.GetSpans() {
		if s.SpanContext.TraceID() != parent.SpanContext().TraceID() {
			t.Errorf("span %q is in trace %s, want the parent's", s.Name, s.SpanContext.TraceID())
		}
		if s.Parent.SpanID() != parent.SpanContext().SpanID() {
			continue
		}
		for _, a := range s.Attributes {
			if a.Key != "db.query.text" {
				continue
			}
			v := a.Value.AsString()
			if v == "SELECT 41 + 1" {
				sawSelect = true
			}
			if strings.Contains(v, "river_job") && strings.Contains(strings.ToUpper(v), "INSERT") {
				sawInsert = true
			}
		}
	}
	if !sawSelect {
		t.Errorf("no span carries the statement 'SELECT 41 + 1': %v", names(exp))
	}
	if !sawInsert {
		t.Errorf("no span carries the River job insert done inside Do: %v", names(exp))
	}
}

func TestQuerySpanHasNoParameters(t *testing.T) {
	exp, tp := spans(t)
	pool := testsupport.Postgres(t)
	exp.Reset()

	const secret = "secret-param-7f3a"
	ctx, parent := tp.Tracer("test").Start(context.Background(), "parent")
	var got string
	if err := pool.QueryRow(ctx, `SELECT $1::text`, secret).Scan(&got); err != nil {
		t.Fatal(err)
	}
	parent.End()

	if len(exp.GetSpans()) < 2 {
		t.Fatalf("spans = %v, want the query span besides the parent", names(exp))
	}
	for _, s := range exp.GetSpans() {
		if strings.Contains(s.Name, secret) {
			t.Errorf("span name %q contains the parameter", s.Name)
		}
		for _, a := range s.Attributes {
			if strings.Contains(a.Value.String(), secret) {
				t.Errorf("span %q attribute %s contains the parameter", s.Name, a.Key)
			}
		}
		for _, e := range s.Events {
			for _, a := range e.Attributes {
				if strings.Contains(a.Value.String(), secret) {
					t.Errorf("span %q event %q contains the parameter", s.Name, e.Name)
				}
			}
		}
	}
}

func TestPingRecordsNoSpan(t *testing.T) {
	exp, tp := spans(t)
	pool := testsupport.Postgres(t)
	// The probe runs on a long-lived pool: its connection is already open.
	if err := pool.Ping(context.Background()); err != nil {
		t.Fatal(err)
	}
	exp.Reset()

	ctx, parent := tp.Tracer("test").Start(context.Background(), "parent")
	if err := pool.Ping(ctx); err != nil {
		t.Fatal(err)
	}
	parent.End()

	if got := names(exp); len(got) != 1 || got[0] != "parent" {
		t.Fatalf("spans = %v, want only the parent", got)
	}
}

func names(exp *tracetest.InMemoryExporter) []string {
	var out []string
	for _, s := range exp.GetSpans() {
		out = append(out, s.Name)
	}
	return out
}

// Every job is inserted in its kind's queue, with 3 attempts and the trace context of the
// span that enqueued it (item 0007, door 3).
func TestEnqueue(t *testing.T) {
	t.Run("insert_options", func(t *testing.T) {
		pool := testsupport.Postgres(t)
		_, tp := spans(t)
		prev := otel.GetTextMapPropagator()
		otel.SetTextMapPropagator(propagation.TraceContext{})
		t.Cleanup(func() { otel.SetTextMapPropagator(prev) })

		ctx, span := tp.Tracer("test").Start(context.Background(), "request")
		sc := span.SpanContext()
		wantParent := "00-" + sc.TraceID().String() + "-" + sc.SpanID().String() + "-01"
		err := newUnitOfWork(t, pool, nil).Do(ctx, func(ctx context.Context, tx app.Tx) error {
			if err := tx.Jobs().Enqueue(ctx, account.PasswordResetRequest{Email: "ana@x.com"}); err != nil {
				return err
			}
			return tx.Jobs().Enqueue(ctx, account.PasswordResetEmail{PasswordResetID: uuid.NewV7()})
		})
		span.End()
		if err != nil {
			t.Fatal(err)
		}
		rows, err := pool.Query(context.Background(), `SELECT kind, queue, max_attempts, metadata->>'traceparent' FROM river_job ORDER BY kind`)
		if err != nil {
			t.Fatal(err)
		}
		var got []string
		for rows.Next() {
			var kind, queue, parent string
			var attempts int
			if err := rows.Scan(&kind, &queue, &attempts, &parent); err != nil {
				t.Fatal(err)
			}
			got = append(got, fmt.Sprintf("%s %s %d %s", kind, queue, attempts, parent))
		}
		want := []string{
			"password_reset_email email 3 " + wantParent,
			"password_reset_request email 3 " + wantParent,
		}
		if !slices.Equal(got, want) {
			t.Errorf("jobs:\n got %v\nwant %v", got, want)
		}
	})
}
