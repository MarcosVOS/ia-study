package document_test

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/MarcosVOS/ia-study/api/internal/adapters/out/postgres"
	"github.com/MarcosVOS/ia-study/api/internal/adapters/out/s3"
	appdocument "github.com/MarcosVOS/ia-study/api/internal/app/document"
	"github.com/MarcosVOS/ia-study/api/internal/app/events"
	"github.com/MarcosVOS/ia-study/api/internal/testsupport"
)

// The notice of ADR-0018: the transaction that ends a PDF tells the tabs of its owner,
// and carries the owner so the API filters the event without a read of its own.

// notified is the payload of one notification on the events channel.
type notified struct {
	Event  string    `json:"event"`
	UserID uuid.UUID `json:"user_id"`
	Data   struct {
		ID        uuid.UUID `json:"id"`
		SubjectID uuid.UUID `json:"subject_id"`
		Status    string    `json:"status"`
	} `json:"data"`
}

// listen holds a connection that listens on the events channel, as the api's listener
// does, and answers the next payload or nothing within the wait given.
func listen(t *testing.T, pool *pgxpool.Pool) func(t *testing.T, wait time.Duration) (notified, bool) {
	t.Helper()
	ctx := context.Background()
	conn, err := pool.Acquire(ctx)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(conn.Release)
	if _, err := conn.Exec(ctx, "listen "+events.Channel); err != nil {
		t.Fatal(err)
	}
	return func(t *testing.T, wait time.Duration) (notified, bool) {
		t.Helper()
		waiting, cancel := context.WithTimeout(ctx, wait)
		defer cancel()
		n, err := conn.Conn().WaitForNotification(waiting)
		if err != nil {
			return notified{}, false
		}
		var payload notified
		if err := json.Unmarshal([]byte(n.Payload), &payload); err != nil {
			t.Fatalf("the payload %q is not the JSON the API reads: %v", n.Payload, err)
		}
		return payload, true
	}
}

func TestProcessNotifies(t *testing.T) {
	ctx := context.Background()
	pool := testsupport.Postgres(t)
	cfg := testsupport.Storage(t)
	store := s3.NewStore(s3.NewClient(cfg), cfg.Bucket)
	uow, err := postgres.NewUnitOfWork(pool, postgres.Constraints)
	if err != nil {
		t.Fatal(err)
	}
	userID, subjectID := uuid.NewV7(), uuid.NewV7()
	if _, err := pool.Exec(ctx, `INSERT INTO users (id, email, password_hash) VALUES ($1, 'ana@x.com', 'h')`, userID); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO subjects (id, user_id, name) VALUES ($1, $2, 'Gestão')`, subjectID, userID); err != nil {
		t.Fatal(err)
	}
	next := listen(t, pool)

	upload := func(t *testing.T, svc *appdocument.Service, name string) uuid.UUID {
		t.Helper()
		data := testsupport.PDF("Qualidade de Software")
		doc, err := svc.Upload(ctx, userID, subjectID, name, strings.NewReader(string(data)), int64(len(data)))
		if err != nil {
			t.Fatal(err)
		}
		// The upload itself notifies nobody: the tab that sent the PDF already has the
		// answer, and the row is born processing.
		if payload, ok := next(t, 500*time.Millisecond); ok {
			t.Fatalf("the upload notified %+v", payload)
		}
		return doc.ID
	}

	t.Run("ready", func(t *testing.T) {
		svc := appdocument.New(uow, store, &fakeExtractor{count: 2, texts: []string{
			strings.Repeat("qualidade ", 20), strings.Repeat("software ", 20),
		}})
		id := upload(t, svc, "ready.pdf")
		if _, err := svc.Process(ctx, id, false); err != nil {
			t.Fatal(err)
		}
		payload, ok := next(t, 5*time.Second)
		if !ok {
			t.Fatal("the transaction that left the PDF ready notified nobody")
		}
		if payload.Event != events.DocumentUpdated {
			t.Errorf("the payload carries the event %q, want %q", payload.Event, events.DocumentUpdated)
		}
		if payload.UserID != userID {
			t.Errorf("the payload carries the owner %s, want %s", payload.UserID, userID)
		}
		if payload.Data.ID != id {
			t.Errorf("the payload carries the PDF %s, want %s", payload.Data.ID, id)
		}
		if payload.Data.SubjectID != subjectID {
			t.Errorf("the payload carries the subject %s, want %s", payload.Data.SubjectID, subjectID)
		}
		if payload.Data.Status != "ready" {
			t.Errorf("the payload carries the status %q, want ready", payload.Data.Status)
		}
	})

	t.Run("rejected", func(t *testing.T) {
		svc := appdocument.New(uow, store, &fakeExtractor{count: 0})
		id := upload(t, svc, "rejected.pdf")
		if _, err := svc.Process(ctx, id, false); err != nil {
			t.Fatal(err)
		}
		payload, ok := next(t, 5*time.Second)
		if !ok {
			t.Fatal("the transaction that refused the PDF notified nobody")
		}
		if payload.Data.ID != id || payload.Data.Status != "rejected" {
			t.Errorf("the payload carries %s/%q, want %s/rejected", payload.Data.ID, payload.Data.Status, id)
		}
		if payload.UserID != userID {
			t.Errorf("the payload carries the owner %s, want %s", payload.UserID, userID)
		}
	})

	t.Run("document_gone", func(t *testing.T) {
		svc := appdocument.New(uow, store, &fakeExtractor{count: 2, texts: []string{
			strings.Repeat("qualidade ", 20), strings.Repeat("software ", 20),
		}})
		id := upload(t, svc, "gone.pdf")
		if _, err := pool.Exec(ctx, `DELETE FROM documents WHERE id = $1`, id); err != nil {
			t.Fatal(err)
		}
		out, err := svc.Process(ctx, id, false)
		if err != nil {
			t.Fatal(err)
		}
		if out.Status != "" {
			t.Fatalf("Process answered the status %q for a PDF that no longer exists", out.Status)
		}
		if payload, ok := next(t, time.Second); ok {
			t.Fatalf("a PDF that no longer exists notified %+v", payload)
		}
	})
}
