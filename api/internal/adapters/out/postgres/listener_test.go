package postgres_test

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"testing"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/MarcosVOS/ia-study/api/internal/adapters/out/postgres"
	"github.com/MarcosVOS/ia-study/api/internal/app"
	"github.com/MarcosVOS/ia-study/api/internal/app/events"
	"github.com/MarcosVOS/ia-study/api/internal/domain/document"
	"github.com/MarcosVOS/ia-study/api/internal/testsupport"
)

// The listener of ADR-0018 against a real PostgreSQL: what the transaction delivers, what
// a rollback does not, and what happens to the open connections when the database goes.

type listenerEnv struct {
	url        string
	pool       *pgxpool.Pool
	uow        app.UnitOfWork
	hub        *events.Hub
	userID     uuid.UUID
	subjectID  uuid.UUID
	documentID uuid.UUID
}

// newListenerEnv gives a database of its own with one student, one subject and one
// processing PDF, and a listener already running over the hub.
func newListenerEnv(t *testing.T) listenerEnv {
	t.Helper()
	ctx := context.Background()
	url := testsupport.EmptyPostgres(t)
	if _, err := testsupport.Migrations(t, url).Up(ctx); err != nil {
		t.Fatalf("apply migrations: %v", err)
	}
	pool, err := postgres.NewPool(url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	uow, err := postgres.NewUnitOfWork(pool, postgres.Constraints)
	if err != nil {
		t.Fatal(err)
	}
	e := listenerEnv{
		url: url, pool: pool, uow: uow, hub: events.NewHub(),
		userID: uuid.NewV7(), subjectID: uuid.NewV7(), documentID: uuid.NewV7(),
	}
	if _, err := pool.Exec(ctx, `INSERT INTO users (id, email, password_hash) VALUES ($1, 'ana@x.com', 'h')`, e.userID); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO subjects (id, user_id, name) VALUES ($1, $2, 'Gestão')`, e.subjectID, e.userID); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO documents (id, subject_id, name, status, page_count)
		VALUES ($1, $2, 'aula-01.pdf', 'ready', 24)`, e.documentID, e.subjectID); err != nil {
		t.Fatal(err)
	}

	running, stop := context.WithCancel(ctx)
	done := make(chan struct{})
	go func() {
		defer close(done)
		postgres.NewListener(url, e.hub, slog.New(slog.NewTextHandler(io.Discard, nil))).Run(running)
	}()
	t.Cleanup(func() {
		stop()
		<-done
	})
	e.waitListening(t)
	return e
}

// waitListening waits until a backend of this database is sitting on `listen events`,
// which is what makes a notification the test emits next reach the listener.
func (e listenerEnv) waitListening(t *testing.T) {
	t.Helper()
	ctx := context.Background()
	for i := 0; i < 100; i++ {
		var n int
		if err := e.pool.QueryRow(ctx, `SELECT count(*)::int FROM pg_stat_activity
			WHERE datname = current_database() AND query ILIKE 'listen events%' AND state = 'idle'`).Scan(&n); err != nil {
			t.Fatal(err)
		}
		if n > 0 {
			return
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatal("no backend is listening on the events channel after 5 s")
}

// terminateListener drops the connection the listener holds, from the database's side,
// which is what a restart of PostgreSQL or an idle-connection reaper does.
func (e listenerEnv) terminateListener(t *testing.T) {
	t.Helper()
	tag, err := e.pool.Exec(context.Background(), `SELECT pg_terminate_backend(pid) FROM pg_stat_activity
		WHERE datname = current_database() AND query ILIKE 'listen events%'`)
	if err != nil {
		t.Fatal(err)
	}
	if tag.RowsAffected() == 0 {
		t.Fatal("no connection of the listener to terminate")
	}
}

// next answers the event the connection receives within wait, whether it is still open.
func next(t *testing.T, frames <-chan events.Event, wait time.Duration) (events.Event, bool) {
	t.Helper()
	select {
	case e, ok := <-frames:
		return e, ok
	case <-time.After(wait):
		return events.Event{}, false
	}
}

// TestNotifyDocumentUpdated is door 1: the notice belongs to the transaction that wrote
// the state, so a rollback notifies nobody and a commit reaches every tab of the owner.
func TestNotifyDocumentUpdated(t *testing.T) {
	t.Run("commit", func(t *testing.T) {
		e := newListenerEnv(t)
		frames, _ := e.hub.Subscribe(e.userID)
		err := e.uow.Do(context.Background(), func(ctx context.Context, tx app.Tx) error {
			return tx.Documents().NotifyUpdated(ctx, e.documentID)
		})
		if err != nil {
			t.Fatal(err)
		}
		event, ok := next(t, frames, 5*time.Second)
		if !ok {
			t.Fatal("the committed transaction delivered no event")
		}
		var data struct {
			ID        uuid.UUID `json:"id"`
			SubjectID uuid.UUID `json:"subject_id"`
			Status    string    `json:"status"`
		}
		if err := json.Unmarshal(event.Data, &data); err != nil {
			t.Fatalf("the data %q is not the JSON the screen reads: %v", event.Data, err)
		}
		if data.ID != e.documentID || data.SubjectID != e.subjectID || data.Status != "ready" {
			t.Errorf("the event carries %s/%s/%q, want %s/%s/ready", data.ID, data.SubjectID, data.Status, e.documentID, e.subjectID)
		}
		if event.UserID != e.userID {
			t.Errorf("the event carries the owner %s, want %s", event.UserID, e.userID)
		}
	})

	t.Run("rollback", func(t *testing.T) {
		e := newListenerEnv(t)
		frames, _ := e.hub.Subscribe(e.userID)
		refused := fmt.Errorf("the rest of the transaction failed")
		err := e.uow.Do(context.Background(), func(ctx context.Context, tx app.Tx) error {
			if err := tx.Documents().SetRejected(ctx, e.documentID, document.Scanned); err != nil {
				return err
			}
			if err := tx.Documents().NotifyUpdated(ctx, e.documentID); err != nil {
				return err
			}
			return refused
		})
		if err == nil {
			t.Fatal("the transaction committed")
		}
		if event, ok := next(t, frames, 2*time.Second); ok {
			t.Fatalf("a transaction that rolled back delivered %+v", event)
		}
		// The write is gone too, which is why the notice had to go with it.
		var status string
		if err := e.pool.QueryRow(context.Background(), `SELECT status FROM documents WHERE id = $1`, e.documentID).Scan(&status); err != nil {
			t.Fatal(err)
		}
		if status != "ready" {
			t.Fatalf("the PDF is %q after the rollback, want the state it had", status)
		}
	})
}

// TestNotifyQuizPreparation is the same door for the second event name: the notice of a
// preparation that ended belongs to the transaction that wrote the ending, so a rollback
// notifies nobody and a commit reaches the student's tabs carrying the subject.
func TestNotifyQuizPreparation(t *testing.T) {
	t.Run("commit", func(t *testing.T) {
		e := newListenerEnv(t)
		frames, _ := e.hub.Subscribe(e.userID)
		if err := e.uow.Do(context.Background(), func(ctx context.Context, tx app.Tx) error {
			return tx.Quizzes().NotifyPreparationUpdated(ctx, e.subjectID)
		}); err != nil {
			t.Fatal(err)
		}

		event, ok := next(t, frames, 5*time.Second)
		if !ok {
			t.Fatal("the committed transaction delivered no event")
		}
		if event.Name != events.QuizPreparationUpdated {
			t.Errorf("the event is %q, want %q", event.Name, events.QuizPreparationUpdated)
		}
		if event.UserID != e.userID {
			t.Errorf("the event carries the owner %s, want %s", event.UserID, e.userID)
		}
		var data struct {
			SubjectID uuid.UUID `json:"subject_id"`
		}
		if err := json.Unmarshal(event.Data, &data); err != nil {
			t.Fatal(err)
		}
		if data.SubjectID != e.subjectID {
			t.Errorf("the event carries the subject %s, want %s", data.SubjectID, e.subjectID)
		}
	})

	t.Run("rollback", func(t *testing.T) {
		e := newListenerEnv(t)
		frames, _ := e.hub.Subscribe(e.userID)
		refused := fmt.Errorf("the rest of the transaction failed")
		err := e.uow.Do(context.Background(), func(ctx context.Context, tx app.Tx) error {
			if err := tx.Quizzes().NotifyPreparationUpdated(ctx, e.subjectID); err != nil {
				return err
			}
			return refused
		})
		if err == nil {
			t.Fatal("the transaction committed")
		}
		// Nothing was written, so nothing may be announced: a tab told the preparation
		// ended would read a subject where it never did.
		if event, ok := next(t, frames, 2*time.Second); ok {
			t.Fatalf("a transaction that rolled back delivered %+v", event)
		}
	})
}

// TestListenerClosesTheOpenConnections: a browser holding a channel the API can no longer
// feed would keep showing a state that is no longer true, so the API lets it go.
func TestListenerClosesTheOpenConnections(t *testing.T) {
	e := newListenerEnv(t)
	frames, _ := e.hub.Subscribe(e.userID)

	e.terminateListener(t)

	if _, ok := next(t, frames, 5*time.Second); ok {
		t.Fatal("the connection is still open after the listener lost the database")
	}
	if open := e.hub.Open(e.userID); open != 0 {
		t.Fatalf("the hub holds %d connections after the listener lost the database", open)
	}
}

// TestListenerRelistens: the api does not exit and does not stay deaf.
func TestListenerRelistens(t *testing.T) {
	e := newListenerEnv(t)
	e.terminateListener(t)
	e.waitListening(t)

	// A connection opened after the loss, like the browser's reconnection, hears the
	// next event.
	frames, _ := e.hub.Subscribe(e.userID)
	if err := e.uow.Do(context.Background(), func(ctx context.Context, tx app.Tx) error {
		return tx.Documents().NotifyUpdated(ctx, e.documentID)
	}); err != nil {
		t.Fatal(err)
	}
	if _, ok := next(t, frames, 5*time.Second); !ok {
		t.Fatal("no event arrived after the listener reconnected")
	}
}

// TestListenerSurvivesABadPayload: a NOTIFY this API did not write must not take the
// next one down with it.
func TestListenerSurvivesABadPayload(t *testing.T) {
	e := newListenerEnv(t)
	frames, _ := e.hub.Subscribe(e.userID)
	ctx := context.Background()

	for _, bad := range []string{"not json at all", `{"event":"something.else","user_id":"x"}`} {
		if _, err := e.pool.Exec(ctx, `SELECT pg_notify($1, $2)`, events.Channel, bad); err != nil {
			t.Fatal(err)
		}
	}
	if event, ok := next(t, frames, 2*time.Second); ok {
		t.Fatalf("a payload the API did not write was delivered as %+v", event)
	}
	if err := e.uow.Do(ctx, func(ctx context.Context, tx app.Tx) error {
		return tx.Documents().NotifyUpdated(ctx, e.documentID)
	}); err != nil {
		t.Fatal(err)
	}
	if _, ok := next(t, frames, 5*time.Second); !ok {
		t.Fatal("the event after the unreadable payloads never arrived")
	}
}

// TestListenerUsesItsOwnConnection is AC 19: a connection that waits for hours is not
// one the requests can have.
func TestListenerUsesItsOwnConnection(t *testing.T) {
	e := newListenerEnv(t)
	frames, _ := e.hub.Subscribe(e.userID)

	if acquired := e.pool.Stat().AcquiredConns(); acquired != 0 {
		t.Fatalf("the request pool has %d connections acquired while only the listener is waiting", acquired)
	}
	// And it is really listening on that connection of its own.
	if err := e.uow.Do(context.Background(), func(ctx context.Context, tx app.Tx) error {
		return tx.Documents().NotifyUpdated(ctx, e.documentID)
	}); err != nil {
		t.Fatal(err)
	}
	if _, ok := next(t, frames, 5*time.Second); !ok {
		t.Fatal("the listener holds no connection that hears the channel")
	}
	if acquired := e.pool.Stat().AcquiredConns(); acquired != 0 {
		t.Fatalf("the request pool kept %d connections acquired after the event", acquired)
	}
}
