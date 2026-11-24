package jobs_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
	"uuid"

	"github.com/MarcosVOS/ia-study/api/internal/adapters/in/jobs"
	"github.com/MarcosVOS/ia-study/api/internal/app"
	"github.com/MarcosVOS/ia-study/api/internal/app/document"
	"github.com/MarcosVOS/ia-study/api/internal/testsupport"
)

// The object removal of US-12 against the real storage: what the job takes out of the
// bucket, and what it does when there is nothing left to take.

// enqueueRemoval inserts a document.delete_object job straight into River's table, the
// way the transaction of the delete does.
func (s stack) enqueueRemoval(t *testing.T, id uuid.UUID) {
	t.Helper()
	args, err := json.Marshal(document.DeleteObject{DocumentID: id})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.pool.Exec(context.Background(),
		`INSERT INTO river_job (state, queue, kind, args, max_attempts, scheduled_at)
		 VALUES ('available', 'documents', $1, $2, 3, now())`,
		(document.DeleteObject{}).Kind(), args); err != nil {
		t.Fatal(err)
	}
}

// waitForRemoval waits until River reports one document.delete_object job completed.
func (s stack) waitForRemoval(t *testing.T) {
	t.Helper()
	timeout := time.After(20 * time.Second)
	for {
		select {
		case ev := <-s.completed:
			if ev.Job.Kind == (document.DeleteObject{}).Kind() {
				return
			}
		case <-timeout:
			t.Fatal("no document.delete_object job completed within 20 s")
		}
	}
}

// stored reports whether the bucket still holds the object of a PDF.
func (s stack) stored(t *testing.T, id uuid.UUID) bool {
	t.Helper()
	body, err := s.store.Get(context.Background(), document.ObjectKey(id))
	if err != nil {
		return false
	}
	t.Cleanup(func() { _ = body.Close() })
	return true
}

func TestDeleteObject(t *testing.T) {
	t.Run("removes_the_object", func(t *testing.T) {
		s := newStack(t)
		cookie := s.signUp(t, "ana@x.com")
		subjectID := s.subject(t, cookie, "Gestão e Qualidade de Software")
		sent := s.upload(t, cookie, subjectID, "aula-01.pdf", testsupport.PDF(texts(2)...))
		id := uuid.MustParse(sent.ID)
		// The upload stored it: without this the removal would have nothing to prove.
		if !s.stored(t, id) {
			t.Fatal("the upload stored no object")
		}

		s.enqueueRemoval(t, id)
		s.waitForRemoval(t)

		if s.stored(t, id) {
			t.Errorf("the object %s is still in the bucket", document.ObjectKey(id))
		}
	})

	// A job that removed the object and failed before reporting itself done runs again:
	// the second run has nothing to delete and must still finish (door 3).
	t.Run("object_already_gone", func(t *testing.T) {
		s := newStack(t)
		cookie := s.signUp(t, "ana@x.com")
		subjectID := s.subject(t, cookie, "Gestão e Qualidade de Software")
		sent := s.upload(t, cookie, subjectID, "aula-01.pdf", testsupport.PDF(texts(2)...))
		id := uuid.MustParse(sent.ID)
		if err := s.store.Delete(context.Background(), document.ObjectKey(id)); err != nil {
			t.Fatal(err)
		}

		s.enqueueRemoval(t, id)
		s.waitForRemoval(t)

		var state string
		if err := s.pool.QueryRow(context.Background(),
			`SELECT state FROM river_job WHERE kind = $1`, (document.DeleteObject{}).Kind()).Scan(&state); err != nil {
			t.Fatal(err)
		}
		if state != "completed" {
			t.Errorf("the job is %q, want completed", state)
		}
	})
}

// refusingStore is a storage that is down: every delete comes back as an error.
type refusingStore struct{ err error }

func (r refusingStore) Put(context.Context, string, io.Reader, int64) error { return r.err }
func (r refusingStore) Get(context.Context, string) (io.ReadCloser, error)  { return nil, r.err }
func (r refusingStore) Delete(context.Context, string) error                { return r.err }
func (r refusingStore) List(context.Context, string) ([]app.Object, error)  { return nil, r.err }

func TestRemoveObject(t *testing.T) {
	t.Run("storage_refuses", func(t *testing.T) {
		refused := errors.New("the storage is unreachable")
		svc := document.New(nil, refusingStore{err: refused}, nil)

		err := svc.RemoveObject(context.Background(), uuid.NewV7())

		// The error goes up, so River fails the job and retries it by the policy of
		// ADR-0008; nothing here swallows it into a completed job.
		if !errors.Is(err, refused) {
			t.Fatalf("RemoveObject answered %v, want the storage's error", err)
		}
	})
}

func TestConfigRegistersDeleteObjectWorker(t *testing.T) {
	c, err := jobs.Config(jobs.Options{Queues: map[string]int{"documents": 4, "email": 4}})
	if err != nil {
		t.Fatal(err)
	}
	if c.Workers == nil {
		t.Fatal("the config registers no workers")
	}
	// River exposes no way to ask whether a kind has a worker, so that half is proven
	// by behaviour: TestDeleteObject enqueues one of these jobs and requires River to
	// complete it, which a kind with no worker never does. What is asserted here is the
	// identity of door 1 and the queue the config serves.
	if kind := (document.DeleteObject{}).Kind(); kind != "document.delete_object" {
		t.Errorf("the removal job's kind is %q, want document.delete_object", kind)
	}
	if q := (document.DeleteObject{}).Queue(); q != "documents" {
		t.Errorf("the removal runs in the queue %q, want documents", q)
	}
	if _, ok := c.Queues["documents"]; !ok {
		t.Errorf("queues %v, want the documents queue", c.Queues)
	}

	// The queue a worker process serves comes from the environment (ADR-0005): the kind
	// is served only where WORKER_QUEUES names the queue it runs in.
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
