package http

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	nethttp "net/http"
	"net/http/httptest"
	"os"
	"slices"
	"strings"
	"testing"
	"time"
	"uuid"

	"github.com/MarcosVOS/ia-study/api/internal/app/events"
)

// GET /api/events against a real connection (ADR-0018): a recorder would accept a
// response nobody ever flushed, and flushing through the access-log wrapper is the one
// thing this route cannot do without (item 0012 door 3).

// channel opens the events channel with the cookie given and answers the response, the
// frames it writes, and the cancel that plays the browser going away.
func (h accountHarness) channel(t *testing.T, srv *httptest.Server, cookie string) (*nethttp.Response, <-chan string, func()) {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	req, err := nethttp.NewRequestWithContext(ctx, "GET", srv.URL+"/api/events", nil)
	if err != nil {
		cancel()
		t.Fatal(err)
	}
	if cookie != "" {
		req.AddCookie(&nethttp.Cookie{Name: sessionCookieName, Value: cookie})
	}
	res, err := srv.Client().Do(req)
	if err != nil {
		cancel()
		t.Fatal(err)
	}
	t.Cleanup(func() {
		cancel()
		_ = res.Body.Close()
	})
	return res, frames(bufio.NewReader(res.Body)), cancel
}

// frames hands over each complete frame of the stream, so a test waits for one with a
// deadline instead of blocking on a read that may never answer.
func frames(r *bufio.Reader) <-chan string {
	out := make(chan string, 32)
	go func() {
		defer close(out)
		var frame strings.Builder
		for {
			line, err := r.ReadString('\n')
			if line == "\n" {
				out <- frame.String()
				frame.Reset()
			} else if line != "" {
				frame.WriteString(line)
			}
			if err != nil {
				return
			}
		}
	}()
	return out
}

// next answers the next frame within wait, and whether the stream is still open.
func next(t *testing.T, stream <-chan string, wait time.Duration) (string, bool) {
	t.Helper()
	select {
	case frame, open := <-stream:
		return frame, open
	case <-time.After(wait):
		t.Fatalf("no frame and no close within %s", wait)
		return "", false
	}
}

// nextEvent answers the next event frame within wait, skipping the comment lines an
// idle connection writes meanwhile.
func nextEvent(t *testing.T, stream <-chan string, wait time.Duration) string {
	t.Helper()
	deadline := time.After(wait)
	for {
		select {
		case frame, open := <-stream:
			if !open {
				t.Fatal("the connection closed instead of carrying the event")
			}
			if !strings.HasPrefix(frame, ":") {
				return frame
			}
		case <-deadline:
			t.Fatalf("no event frame within %s", wait)
		}
	}
}

// quiet requires that no event reaches the connection within wait and that it stays
// open: the comment lines of an idle connection are not events.
func quiet(t *testing.T, stream <-chan string, wait time.Duration) {
	t.Helper()
	deadline := time.After(wait)
	for {
		select {
		case frame, open := <-stream:
			if !open {
				t.Fatal("the connection closed while it should only have stayed quiet")
			}
			if !strings.HasPrefix(frame, ":") {
				t.Fatalf("the connection received %q, want nothing but comment lines", frame)
			}
		case <-deadline:
			return
		}
	}
}

// publish is the notification the worker's transaction would have emitted.
func (h accountHarness) publish(t *testing.T, owner string, status string) (documentID, subjectID uuid.UUID) {
	t.Helper()
	documentID, subjectID = uuid.NewV7(), uuid.NewV7()
	data, err := json.Marshal(map[string]string{
		"id": documentID.String(), "subject_id": subjectID.String(), "status": status,
	})
	if err != nil {
		t.Fatal(err)
	}
	h.hub.Publish(events.Event{Name: events.DocumentUpdated, UserID: uuid.MustParse(owner), Data: data})
	return documentID, subjectID
}

func TestEvents(t *testing.T) {
	h := newAccountHarness(t, false)
	srv := httptest.NewServer(h.h)
	t.Cleanup(srv.Close)
	anaID, ana := h.signUp(t, "ana@x.com", subjectPassword)
	bobID, _ := h.signUp(t, "bob@x.com", subjectPassword)

	t.Run("open", func(t *testing.T) {
		res, stream, _ := h.channel(t, srv, ana)
		if res.StatusCode != 200 {
			t.Fatalf("status %d, want 200", res.StatusCode)
		}
		if got := res.Header.Get("Content-Type"); got != "text/event-stream" {
			t.Errorf("Content-Type %q, want text/event-stream", got)
		}
		if got := res.Header.Get("Cache-Control"); got != "no-store" {
			t.Errorf("Cache-Control %q, want no-store", got)
		}
		// Still open after the first frame: the event published next arrives on the
		// same connection.
		next(t, stream, 5*time.Second)
		id, _ := h.publish(t, anaID, "ready")
		if frame := nextEvent(t, stream, 5*time.Second); !strings.Contains(frame, id.String()) {
			t.Errorf("the frame %q does not carry the PDF %s", frame, id)
		}
	})

	t.Run("retry_hint", func(t *testing.T) {
		_, stream, _ := h.channel(t, srv, ana)
		frame, open := next(t, stream, 5*time.Second)
		if !open {
			t.Fatal("the connection closed with no frame")
		}
		if frame != "retry: 3000\n" {
			t.Errorf("the stream opens with %q, want the retry of 3000 ms before any event", frame)
		}
	})

	t.Run("unauthenticated", func(t *testing.T) {
		for name, cookie := range map[string]string{"no cookie": "", "a session nobody has": "not-a-session"} {
			t.Run(name, func(t *testing.T) {
				res, _, _ := h.channel(t, srv, cookie)
				if res.StatusCode != 401 {
					t.Fatalf("status %d, want 401", res.StatusCode)
				}
				if got := res.Header.Get("Content-Type"); !strings.HasPrefix(got, "application/problem+json") {
					t.Errorf("Content-Type %q, want application/problem+json", got)
				}
				var problem Problem
				if err := json.NewDecoder(res.Body).Decode(&problem); err != nil {
					t.Fatal(err)
				}
				if problem.Code != Unauthenticated {
					t.Errorf("code %q, want %q", problem.Code, Unauthenticated)
				}
			})
		}
	})

	t.Run("delivers_to_every_connection", func(t *testing.T) {
		_, first, _ := h.channel(t, srv, ana)
		_, second, _ := h.channel(t, srv, ana)
		next(t, first, 5*time.Second)
		next(t, second, 5*time.Second)

		id, subjectID := h.publish(t, anaID, "rejected")
		want := fmt.Sprintf("event: %s\ndata: {\"id\":\"%s\",\"status\":\"rejected\",\"subject_id\":\"%s\"}\n",
			events.DocumentUpdated, id, subjectID)
		for i, stream := range []<-chan string{first, second} {
			if frame := nextEvent(t, stream, 5*time.Second); frame != want {
				t.Errorf("connection %d received\n%q\nwant\n%q", i, frame, want)
			}
		}
	})

	// flushes_each_frame is door 3: the frame has to leave while the connection is still
	// open, which a response that only buffers would not do.
	t.Run("flushes_each_frame", func(t *testing.T) {
		_, stream, _ := h.channel(t, srv, ana)
		next(t, stream, 5*time.Second)
		for i := 0; i < 3; i++ {
			id, _ := h.publish(t, anaID, "ready")
			if frame := nextEvent(t, stream, 2*time.Second); !strings.Contains(frame, id.String()) {
				t.Fatalf("event %d arrived as %q, want the PDF %s", i, frame, id)
			}
		}
	})

	t.Run("other_student", func(t *testing.T) {
		_, hers, _ := h.channel(t, srv, ana)
		next(t, hers, 5*time.Second)

		h.publish(t, bobID, "ready")
		quiet(t, hers, time.Second)
		// And the connection is still the one that serves her own events.
		id, _ := h.publish(t, anaID, "ready")
		if frame := nextEvent(t, hers, 5*time.Second); !strings.Contains(frame, id.String()) {
			t.Errorf("her own event arrived as %q, want the PDF %s", frame, id)
		}
	})

	t.Run("keepalive", func(t *testing.T) {
		_, stream, _ := h.channel(t, srv, ana)
		next(t, stream, 5*time.Second)
		// Two of them: one comment per interval, and not one comment and then silence.
		for i := 0; i < 2; i++ {
			frame, open := next(t, stream, 5*time.Second)
			if !open {
				t.Fatalf("the connection closed instead of writing the comment %d", i)
			}
			if frame != ": keepalive\n" {
				t.Errorf("the idle connection wrote %q, want a comment line", frame)
			}
		}
	})

	t.Run("closed_when_the_listener_drops", func(t *testing.T) {
		_, stream, _ := h.channel(t, srv, ana)
		next(t, stream, 5*time.Second)

		// What the listener does when it loses the database: every tab is let go, so it
		// reconnects and reads its state again.
		h.hub.CloseAll()
		for {
			frame, open := next(t, stream, 5*time.Second)
			if !open {
				return
			}
			if frame != ": keepalive\n" {
				t.Fatalf("the connection wrote %q after the listener dropped", frame)
			}
		}
	})

	t.Run("client_gone_releases_the_subscriber", func(t *testing.T) {
		_, stream, cancel := h.channel(t, srv, ana)
		next(t, stream, 5*time.Second)
		owner := uuid.MustParse(anaID)
		if open := h.hub.Open(owner); open == 0 {
			t.Fatal("the hub holds no connection while the stream is open")
		}

		cancel()
		for i := 0; i < 100; i++ {
			if h.hub.Open(owner) == 0 {
				return
			}
			time.Sleep(50 * time.Millisecond)
		}
		t.Fatalf("the hub still holds %d connections of a browser that went away", h.hub.Open(owner))
	})

	t.Run("account_deleted", func(t *testing.T) {
		carlosID, carlos := h.signUp(t, "carlos@x.com", subjectPassword)
		_, stream, cancel := h.channel(t, srv, carlos)
		next(t, stream, 5*time.Second)

		if r := h.send(t, "POST", "/api/users/me/deletion", deletionBody(subjectPassword), carlos, nil); r.code != 204 {
			t.Fatalf("delete the account: status %d body %s", r.code, r.body)
		}
		// The cookie no longer opens a channel.
		res, _, _ := h.channel(t, srv, carlos)
		if res.StatusCode != 401 {
			t.Errorf("the channel of a deleted account answers %d, want 401", res.StatusCode)
		}
		// And the connection the student had leaves no subscriber once it closes.
		cancel()
		owner := uuid.MustParse(carlosID)
		for i := 0; i < 100; i++ {
			if h.hub.Open(owner) == 0 {
				return
			}
			time.Sleep(50 * time.Millisecond)
		}
		t.Fatalf("the hub still holds %d connections of a deleted account", h.hub.Open(owner))
	})
}

// TestEventsKeepaliveInterval is the value ADR-0018 fixed; the behaviour is proven at
// the interval the tests override it with.
func TestEventsKeepaliveInterval(t *testing.T) {
	if KeepaliveInterval != 25*time.Second {
		t.Errorf("the keepalive is %s, want the 25 s of ADR-0018", KeepaliveInterval)
	}
	if ReconnectAfter != 3*time.Second {
		t.Errorf("the retry is %s, want 3 s", ReconnectAfter)
	}
}

func TestContractEvents(t *testing.T) {
	data, err := os.ReadFile(contractPath)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"operationId: getEvents", "text/event-stream:"} {
		if !strings.Contains(string(data), want) {
			t.Errorf("openapi.yaml does not declare %q", want)
		}
	}

	spec, err := GetSwagger()
	if err != nil {
		t.Fatal(err)
	}
	item := spec.Paths.Find("/events")
	if item == nil {
		t.Fatal("the contract has no /events")
	}
	op := item.Operations()["GET"]
	if op == nil {
		t.Fatal("the contract has no GET /events")
	}
	var got []string
	for code := range op.Responses.Map() {
		got = append(got, code)
	}
	slices.Sort(got)
	if want := []string{"200", "401"}; !slices.Equal(got, want) {
		t.Errorf("GET /events answers %v, want exactly %v", got, want)
	}
	if ok := op.Responses.Status(200); ok == nil || ok.Value.Content.Get("text/event-stream") == nil {
		t.Error("the 200 of GET /events is not text/event-stream")
	}
	if len(op.Parameters) != 0 || len(item.Parameters) != 0 {
		t.Errorf("GET /events takes %d parameters, want none", len(op.Parameters)+len(item.Parameters))
	}
	if op.RequestBody != nil {
		t.Error("GET /events declares a request body")
	}
	if op.Security != nil {
		t.Error("GET /events overrides the global security, want the session of every route")
	}
}
