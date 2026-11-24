package jobs_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	sdktrace "go.opentelemetry.io/otel/sdk/trace"

	"github.com/MarcosVOS/ia-study/api/internal/adapters/in/jobs"
	"github.com/MarcosVOS/ia-study/api/internal/adapters/out/postgres"
	"github.com/MarcosVOS/ia-study/api/internal/app/maintenance"
	"github.com/MarcosVOS/ia-study/api/internal/testsupport"
)

// The periodic cleanup as the worker runs it (item 0015): the registration of door 1,
// the kind being worked, what the run logs, and what a failing sweep does.

// TestConfigRegistersTheCleanup is door 1: the identity, the queue and the schedule, in
// the one configuration both the worker executable and these tests build.
func TestConfigRegistersTheCleanup(t *testing.T) {
	args := maintenance.Cleanup{}
	if kind := args.Kind(); kind != "maintenance.cleanup" {
		t.Errorf("the cleanup's kind is %q, want maintenance.cleanup", kind)
	}
	if q := args.Queue(); q != "documents" {
		t.Errorf("the cleanup runs in the queue %q, want documents (ADR-0008, rule 7)", q)
	}
	if jobs.CleanupInterval != time.Hour {
		t.Errorf("CleanupInterval is %v, want one hour (ADR-0008, rule 7)", jobs.CleanupInterval)
	}

	// Without a service behind it the task is not scheduled at all: a process that
	// cannot run the cleanup must not be the one that queues it.
	bare, err := jobs.Config(jobs.Options{Queues: map[string]int{"documents": 4}})
	if err != nil {
		t.Fatal(err)
	}
	if len(bare.PeriodicJobs) != 0 {
		t.Errorf("a config with no maintenance service registers %d periodic jobs, want 0", len(bare.PeriodicJobs))
	}

	c, err := jobs.Config(jobs.Options{
		Queues:      map[string]int{"documents": 4},
		Maintenance: maintenance.New(nil, nil, nil),
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(c.PeriodicJobs) != 1 {
		t.Fatalf("the config registers %d periodic jobs, want exactly the cleanup", len(c.PeriodicJobs))
	}
	if _, ok := c.Queues["documents"]; !ok {
		t.Errorf("queues %v, want the documents queue the cleanup is inserted into", c.Queues)
	}

	// The queue a worker process serves comes from the environment (ADR-0005): the
	// cleanup is worked only where WORKER_QUEUES names the queue it is scheduled into.
	data, err := os.ReadFile(filepath.Join("..", "..", "..", "..", "..", ".env.example"))
	if err != nil {
		t.Fatal(err)
	}
	var queues string
	for line := range strings.Lines(string(data)) {
		if rest, ok := strings.CutPrefix(strings.TrimSpace(line), "WORKER_QUEUES="); ok {
			queues = rest
		}
	}
	if !strings.Contains(queues, "documents=") {
		t.Errorf("WORKER_QUEUES in .env.example is %q, want the documents queue in it", queues)
	}
}

// TestCleanupJob runs the task through a real River client on the real services, which
// is the only thing that proves the kind has a worker behind it and that the schedule
// reaches it with nobody enqueuing anything.
func TestCleanupJob(t *testing.T) {
	t.Run("runs", func(t *testing.T) {
		s := newStack(t)

		// Nobody enqueues: RunOnStart is what puts this job in the queue, and the
		// client was started by newStack.
		s.waitForCleanup(t)

		if n := s.count(t, `SELECT count(*) FROM river_job WHERE kind = 'maintenance.cleanup'
			AND queue = 'documents'`); n < 1 {
			t.Errorf("%d maintenance.cleanup jobs in the documents queue, want at least the scheduled one", n)
		}
	})

	t.Run("logs_the_counts", func(t *testing.T) {
		s := newStack(t)
		s.waitForCleanup(t)

		// The four counts are the only output this task has, so each is logged by
		// name: a cleanup that stopped deleting anything has to be readable as such
		// (ADR-0015).
		line := s.stdout.String()
		if !strings.Contains(line, "periodic cleanup") {
			t.Fatalf("the worker logged no cleanup line; log was %s", line)
		}
		for _, field := range []string{"sessions", "password_resets", "login_attempts", "objects"} {
			if !strings.Contains(line, `"`+field+`"`) {
				t.Errorf("the cleanup line carries no %q count; log was %s", field, line)
			}
		}

		// And the same four on the job's span, which is where ADR-0015 puts what a job
		// did: a log line alone sits beside the trace instead of inside it.
		var span sdktrace.ReadOnlySpan
		for _, sp := range s.spans.GetSpans().Snapshots() {
			if sp.Name() == "maintenance.cleanup" {
				span = sp
			}
		}
		if span == nil {
			t.Fatal("no span named maintenance.cleanup")
		}
		on := map[string]bool{}
		for _, attr := range span.Attributes() {
			on[string(attr.Key)] = true
		}
		for _, key := range []string{
			"cleanup.sessions", "cleanup.password_resets", "cleanup.login_attempts", "cleanup.objects",
		} {
			if !on[key] {
				t.Errorf("the cleanup span carries no %s attribute", key)
			}
		}
	})

	t.Run("registered_under_its_id", func(t *testing.T) {
		// The ID of door 1, asserted where River exposes it: a periodic job can be
		// removed by its id only if it was registered under that id, and the ID is
		// what makes River refuse a second registration of the same task.
		pool := testsupport.Postgres(t)
		uow, err := postgres.NewUnitOfWork(pool, postgres.Constraints)
		if err != nil {
			t.Fatal(err)
		}
		client, err := jobs.NewClient(pool, jobs.Options{
			Queues:      map[string]int{"documents": 1},
			Maintenance: maintenance.New(uow, nil, nil),
		})
		if err != nil {
			t.Fatal(err)
		}
		if client.PeriodicJobs().RemoveByID("maintenance.sweep") {
			t.Error("a periodic job was registered under an id this product does not use")
		}
		if !client.PeriodicJobs().RemoveByID(maintenance.Cleanup{}.Kind()) {
			t.Error("no periodic job is registered under maintenance.cleanup")
		}
	})

	t.Run("reports_a_failure", func(t *testing.T) {
		// A storage that refuses makes the last sweep fail. The worker returns that
		// error, so River leaves the job retryable by the policy of ADR-0008 instead
		// of completing a cleanup that did nothing.
		pool := testsupport.Postgres(t)
		uow, err := postgres.NewUnitOfWork(pool, postgres.Constraints)
		if err != nil {
			t.Fatal(err)
		}
		refused := errors.New("the storage is unreachable")
		client, err := jobs.NewClient(pool, jobs.Options{
			Queues:      map[string]int{"documents": 1},
			Maintenance: maintenance.New(uow, refusingStore{err: refused}, nil),
		})
		if err != nil {
			t.Fatal(err)
		}
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		if err := client.Start(ctx); err != nil {
			t.Fatal(err)
		}
		defer func() {
			stop, done := context.WithTimeout(context.Background(), 10*time.Second)
			defer done()
			_ = client.Stop(stop)
		}()

		// RunOnStart queues it; what is asserted is where River leaves it afterwards.
		deadline := time.After(20 * time.Second)
		for {
			var state string
			err := pool.QueryRow(ctx, `SELECT state FROM river_job WHERE kind = 'maintenance.cleanup'
				ORDER BY id DESC LIMIT 1`).Scan(&state)
			if err == nil && (state == "retryable" || state == "discarded") {
				return
			}
			if err == nil && state == "completed" {
				t.Fatal("the cleanup completed although its sweep failed")
			}
			select {
			case <-deadline:
				t.Fatal("the cleanup did not fail within 20 s")
			case <-time.After(200 * time.Millisecond):
			}
		}
	})
}

// waitForCleanup waits for River to report a maintenance.cleanup job completed.
func (s stack) waitForCleanup(t *testing.T) {
	t.Helper()
	timeout := time.After(20 * time.Second)
	for {
		select {
		case ev := <-s.completed:
			if ev.Job.Kind == "maintenance.cleanup" {
				return
			}
		case <-timeout:
			t.Fatal("no maintenance.cleanup job completed after 20 s, so nothing scheduled it")
		}
	}
}

func (s stack) count(t *testing.T, sql string, args ...any) int {
	t.Helper()
	var n int
	if err := s.pool.QueryRow(context.Background(), sql, args...).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}
