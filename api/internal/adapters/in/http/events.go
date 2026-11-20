package http

import (
	"context"
	"fmt"
	"io"
	nethttp "net/http"
	"time"
	"uuid"

	"github.com/MarcosVOS/ia-study/api/internal/app/events"
)

// KeepaliveInterval is how often an idle connection receives a comment line, so a proxy
// between the browser and the api does not close a connection with nothing on it
// (ADR-0018).
const KeepaliveInterval = 25 * time.Second

// ReconnectAfter is the `retry` the stream opens with: how long a browser waits before
// opening the channel again after losing it.
const ReconnectAfter = 3 * time.Second

// GetEvents holds one connection of the student open and writes the events of their
// background state changes to it (ADR-0018). The events are notices: the screen reads
// the state from the GET route it already uses.
func (s *server) GetEvents(ctx context.Context, _ GetEventsRequestObject) (GetEventsResponseObject, error) {
	userID := currentUserID(ctx)
	if userID == uuid.Nil() {
		return GetEvents401ApplicationProblemPlusJSONResponse{
			ProblemApplicationProblemPlusJSONResponse(newProblem(ctx, Unauthenticated, "", nil)),
		}, nil
	}
	frames, release := s.events.Subscribe(userID)
	return eventStream{ctx: ctx, frames: frames, release: release, keepalive: s.keepalive}, nil
}

// eventStream is the open channel as a response. The generated
// GetEvents200TexteventStreamResponse is not used for it: that one flushes only when the
// ResponseWriter it is handed is itself a http.Flusher, and the access-log wrapper of
// ADR-0015 is not - it embeds the interface and implements Unwrap. Every frame goes
// through a ResponseController, which does traverse it (item 0012 door 3).
type eventStream struct {
	// ctx is the request's: it ends when the browser closes the connection.
	ctx       context.Context
	frames    <-chan events.Event
	release   func()
	keepalive time.Duration
}

func (s eventStream) VisitGetEventsResponse(w nethttp.ResponseWriter) error {
	defer s.release()
	header := w.Header()
	header.Set("Content-Type", "text/event-stream")
	header.Set("Cache-Control", "no-store")
	// A proxy that buffers the response would hold every frame until the connection
	// ends, which is the one thing the hosting of ADR-0018 may not do.
	header.Set("X-Accel-Buffering", "no")
	w.WriteHeader(nethttp.StatusOK)

	rc := nethttp.NewResponseController(w)
	// Written before any event, so a browser that loses the connection knows when to
	// come back (door 2).
	if err := writeFrame(w, rc, fmt.Sprintf("retry: %d\n\n", ReconnectAfter.Milliseconds())); err != nil {
		return nil
	}

	idle := time.NewTicker(s.keepalive)
	defer idle.Stop()
	for {
		select {
		case <-s.ctx.Done():
			return nil
		case <-idle.C:
			if err := writeFrame(w, rc, ": keepalive\n\n"); err != nil {
				return nil
			}
		case event, open := <-s.frames:
			if !open {
				// The hub let this connection go: either the listener lost the database
				// or the browser stopped reading. It reconnects and reads its state.
				return nil
			}
			if err := writeFrame(w, rc, fmt.Sprintf("event: %s\ndata: %s\n\n", event.Name, event.Data)); err != nil {
				return nil
			}
		}
	}
}

// writeFrame writes one frame and pushes it out. A write that fails is a browser that
// went away, and there is nothing left to answer it with.
func writeFrame(w io.Writer, rc *nethttp.ResponseController, frame string) error {
	if _, err := io.WriteString(w, frame); err != nil {
		return err
	}
	return rc.Flush()
}
