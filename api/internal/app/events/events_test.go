package events_test

import (
	"encoding/json"
	"fmt"
	"sync"
	"testing"
	"uuid"

	"github.com/MarcosVOS/ia-study/api/internal/app/events"
)

// payload writes the notification the worker emits, for the owner given.
func payload(t *testing.T, owner uuid.UUID, status string) string {
	t.Helper()
	b, err := json.Marshal(map[string]any{
		"event":   events.DocumentUpdated,
		"user_id": owner,
		"data":    map[string]string{"id": uuid.NewV7().String(), "subject_id": uuid.NewV7().String(), "status": status},
	})
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// TestHubDeliversToEveryConnectionOfTheOwner covers the filter by owner at the hub's own
// layer: both tabs of the student get the frame, and another student's tab gets nothing.
func TestHubDeliversToEveryConnectionOfTheOwner(t *testing.T) {
	hub := events.NewHub()
	ana, bob := uuid.NewV7(), uuid.NewV7()
	first, _ := hub.Subscribe(ana)
	second, _ := hub.Subscribe(ana)
	his, _ := hub.Subscribe(bob)

	if err := hub.Notify(payload(t, ana, "ready")); err != nil {
		t.Fatal(err)
	}
	for i, frames := range []<-chan events.Event{first, second} {
		select {
		case e := <-frames:
			if e.Name != events.DocumentUpdated {
				t.Errorf("connection %d received the event %q, want %q", i, e.Name, events.DocumentUpdated)
			}
		default:
			t.Errorf("connection %d of the owner received no frame", i)
		}
	}
	select {
	case e := <-his:
		t.Fatalf("another student's connection received %+v", e)
	default:
	}
}

func TestHubIgnoresUnknownPayload(t *testing.T) {
	ana := uuid.NewV7()
	cases := map[string]string{
		"not json":             "{",
		"a name nobody writes": fmt.Sprintf(`{"event":"subject.renamed","user_id":%q,"data":{}}`, ana),
		"no event":             fmt.Sprintf(`{"user_id":%q,"data":{}}`, ana),
		"no owner":             fmt.Sprintf(`{"event":%q,"data":{}}`, events.DocumentUpdated),
		"no data":              fmt.Sprintf(`{"event":%q,"user_id":%q}`, events.DocumentUpdated, ana),
		"owner is empty":       fmt.Sprintf(`{"event":%q,"user_id":%q,"data":{}}`, events.DocumentUpdated, uuid.Nil()),
	}
	for name, bad := range cases {
		t.Run(name, func(t *testing.T) {
			hub := events.NewHub()
			frames, _ := hub.Subscribe(ana)
			if err := hub.Notify(bad); err == nil {
				t.Fatalf("Notify(%s) answered no error", bad)
			}
			select {
			case e := <-frames:
				t.Fatalf("the connection received %+v from a payload the API did not write", e)
			default:
			}
			// The next notification still arrives: a payload nobody can read takes
			// nothing down with it.
			if err := hub.Notify(payload(t, ana, "ready")); err != nil {
				t.Fatal(err)
			}
			select {
			case <-frames:
			default:
				t.Fatal("the notification after the bad one was not delivered")
			}
		})
	}
}

// TestNotify is door 5 at the hub's own layer: the channel carries both event names, so
// the first one still arrives after the second was added, and a name outside the set
// still arrives nowhere.
func TestNotify(t *testing.T) {
	ana := uuid.NewV7()

	t.Run("document updated", func(t *testing.T) {
		hub := events.NewHub()
		frames, _ := hub.Subscribe(ana)
		if err := hub.Notify(payload(t, ana, "ready")); err != nil {
			t.Fatal(err)
		}
		select {
		case e := <-frames:
			if e.Name != events.DocumentUpdated {
				t.Errorf("the connection received %q, want %q", e.Name, events.DocumentUpdated)
			}
		default:
			t.Fatal("the connection received no frame")
		}
	})

	t.Run("unknown event", func(t *testing.T) {
		hub := events.NewHub()
		frames, _ := hub.Subscribe(ana)
		unknown := fmt.Sprintf(`{"event":"subject.renamed","user_id":%q,"data":{}}`, ana)
		if err := hub.Notify(unknown); err == nil {
			t.Fatal("Notify answered no error for an event name the API does not write")
		}
		select {
		case e := <-frames:
			t.Fatalf("the connection received %+v from an event name the API does not write", e)
		default:
		}
		// And the next one still arrives: an unknown name takes nothing down with it.
		if err := hub.Notify(payload(t, ana, "ready")); err != nil {
			t.Fatal(err)
		}
		select {
		case <-frames:
		default:
			t.Fatal("the notification after the unknown one was not delivered")
		}
	})
}

// TestNotifyQuizPreparationUpdated is the delivery half of AC 25: the event the
// preparation emits reaches the student's open connections, with its data intact.
func TestNotifyQuizPreparationUpdated(t *testing.T) {
	hub := events.NewHub()
	ana, bob := uuid.NewV7(), uuid.NewV7()
	hers, _ := hub.Subscribe(ana)
	his, _ := hub.Subscribe(bob)

	subject := uuid.NewV7()
	sent := fmt.Sprintf(
		`{"event":%q,"user_id":%q,"data":{"subject_id":%q}}`,
		events.QuizPreparationUpdated, ana, subject,
	)
	if err := hub.Notify(sent); err != nil {
		t.Fatal(err)
	}

	select {
	case e := <-hers:
		if e.Name != events.QuizPreparationUpdated {
			t.Errorf("the connection received %q, want %q", e.Name, events.QuizPreparationUpdated)
		}
		var data struct {
			SubjectID string `json:"subject_id"`
		}
		if err := json.Unmarshal(e.Data, &data); err != nil {
			t.Fatal(err)
		}
		if data.SubjectID != subject.String() {
			t.Errorf("the frame carries the subject %q, want %q", data.SubjectID, subject)
		}
	default:
		t.Fatal("the owner's connection received no frame")
	}
	select {
	case e := <-his:
		t.Fatalf("another student's connection received %+v", e)
	default:
	}
}

func TestHubBufferSize(t *testing.T) {
	if events.Buffer != 8 {
		t.Fatalf("the buffer of a connection is %d frames, want 8 (the plan's assumption)", events.Buffer)
	}
}

func TestHubClosesASlowSubscriber(t *testing.T) {
	hub := events.NewHub()
	ana := uuid.NewV7()
	slow, _ := hub.Subscribe(ana)
	reading, _ := hub.Subscribe(ana)

	// One more than the buffer: the first Buffer frames fit, and the next one has
	// nowhere to go on the connection nobody reads.
	for i := 0; i <= events.Buffer; i++ {
		if err := hub.Notify(payload(t, ana, "ready")); err != nil {
			t.Fatal(err)
		}
		// The other connection keeps up, so only one of them falls behind.
		select {
		case <-reading:
		default:
			t.Fatalf("the connection that reads received no frame on event %d", i)
		}
	}

	if open := hub.Open(ana); open != 1 {
		t.Fatalf("the student holds %d connections, want only the one that reads", open)
	}
	// Draining what it had buffered reaches the close: a closed channel is how the
	// handler learns to stop writing.
	for i := 0; i < events.Buffer; i++ {
		if _, ok := <-slow; !ok {
			t.Fatalf("the slow connection was closed after %d of its %d buffered frames", i, events.Buffer)
		}
	}
	if _, ok := <-slow; ok {
		t.Fatal("the slow connection is still open after its buffer was drained")
	}
}

func TestHubReleasesOnUnsubscribe(t *testing.T) {
	hub := events.NewHub()
	ana := uuid.NewV7()
	frames, release := hub.Subscribe(ana)
	if open := hub.Open(ana); open != 1 {
		t.Fatalf("the student holds %d connections after subscribing, want 1", open)
	}

	release()
	if open := hub.Open(ana); open != 0 {
		t.Fatalf("the student holds %d connections after the release, want 0", open)
	}
	if _, ok := <-frames; ok {
		t.Fatal("the released connection is still open")
	}
	// Releasing twice is what a handler does when it returns after the hub already
	// closed the connection.
	release()
	// An event for a student with no connection left reaches nobody and panics on no
	// closed channel.
	if err := hub.Notify(payload(t, ana, "ready")); err != nil {
		t.Fatal(err)
	}
}

func TestHubCloseAllClosesEveryConnection(t *testing.T) {
	hub := events.NewHub()
	ana, bob := uuid.NewV7(), uuid.NewV7()
	hers, _ := hub.Subscribe(ana)
	his, _ := hub.Subscribe(bob)

	hub.CloseAll()
	for name, frames := range map[string]<-chan events.Event{"ana": hers, "bob": his} {
		if _, ok := <-frames; ok {
			t.Errorf("the connection of %s is still open after CloseAll", name)
		}
	}
	if open := hub.Open(ana) + hub.Open(bob); open != 0 {
		t.Fatalf("the hub still holds %d connections after CloseAll", open)
	}
}

// TestHubConcurrent runs under -race: subscribing, publishing, releasing and closing
// everything at once is what a notification arriving while a tab closes looks like.
func TestHubConcurrent(t *testing.T) {
	hub := events.NewHub()
	owners := []uuid.UUID{uuid.NewV7(), uuid.NewV7(), uuid.NewV7()}
	var wg sync.WaitGroup
	for _, owner := range owners {
		// Written before the goroutines start: the helper reports through t, which only
		// the test's own goroutine may use.
		notice := payload(t, owner, "ready")
		for i := 0; i < 20; i++ {
			wg.Add(3)
			go func() {
				defer wg.Done()
				frames, release := hub.Subscribe(owner)
				go func() {
					defer wg.Done()
					for range frames {
					}
				}()
				release()
			}()
			go func() {
				defer wg.Done()
				_ = hub.Notify(notice)
			}()
		}
	}
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 0; i < 20; i++ {
			hub.CloseAll()
		}
	}()
	wg.Wait()
	hub.CloseAll()
	for _, owner := range owners {
		if open := hub.Open(owner); open != 0 {
			t.Fatalf("the hub holds %d connections of one student after everything closed", open)
		}
	}
}
