// Package events carries to the open tabs of one student the states that change while
// nobody is asking: a PDF leaving processing today, a quiz preparation finishing in item
// 0017 (ADR-0018). The hub holds the open connections and nothing else — an event is a
// notice, so nothing here is stored and an event nobody heard is lost, which is what the
// screen's read on every connection covers.
package events

import (
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"uuid"
)

// Channel is the PostgreSQL channel the workers notify on. One channel carries every
// kind of event, so a kind added later needs no second LISTEN (item 0012 door 1).
const Channel = "events"

// DocumentUpdated says a PDF of the student left processing, and
// QuizPreparationUpdated says one of their quiz preparations ended, whatever it ended
// as (RF-22). Both travel on Channel, which is what one channel for every kind buys.
const (
	DocumentUpdated        = "document.updated"
	QuizPreparationUpdated = "quiz_preparation.updated"
)

// carried is the set of event names the hub delivers. A name outside it is a payload
// this API did not write, and Notify drops it.
var carried = map[string]struct{}{
	DocumentUpdated:        {},
	QuizPreparationUpdated: {},
}

// Buffer is how many frames one connection may fall behind before the hub closes it.
// One event per PDF leaving processing makes a burst of eight a client that is not
// reading at all, and closing it costs that client one reconnection and one re-read.
const Buffer = 8

// Event is one notice: its name, the student whose connections receive it, and the data
// the frame carries, exactly as the notification wrote it.
type Event struct {
	Name   string
	UserID uuid.UUID
	Data   json.RawMessage
}

// notification is the payload of the NOTIFY the worker emits (item 0012 door 1).
type notification struct {
	Event  string          `json:"event"`
	UserID uuid.UUID       `json:"user_id"`
	Data   json.RawMessage `json:"data"`
}

// Hub is the registry of the connections open right now, by student.
type Hub struct {
	mu   sync.Mutex
	next int64
	open map[uuid.UUID]map[int64]chan Event
}

// NewHub answers a hub with no connection open.
func NewHub() *Hub {
	return &Hub{open: make(map[uuid.UUID]map[int64]chan Event)}
}

// Subscribe registers one connection of userID and answers the frames it receives and
// the release that closes it. Release is safe to call more than once.
func (h *Hub) Subscribe(userID uuid.UUID) (<-chan Event, func()) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.next++
	id := h.next
	frames := make(chan Event, Buffer)
	if h.open[userID] == nil {
		h.open[userID] = make(map[int64]chan Event)
	}
	h.open[userID][id] = frames
	return frames, func() {
		h.mu.Lock()
		defer h.mu.Unlock()
		h.remove(userID, id)
	}
}

// Notify decodes the payload of one notification and delivers it. An error says the
// payload is not one this API wrote, and the listener goes on listening: a stray NOTIFY
// must not take the next event down with it.
func (h *Hub) Notify(payload string) error {
	var n notification
	if err := json.Unmarshal([]byte(payload), &n); err != nil {
		return fmt.Errorf("read the notification payload: %w", err)
	}
	if _, ok := carried[n.Event]; !ok {
		return fmt.Errorf("the notification carries the unknown event %q", n.Event)
	}
	if n.UserID == uuid.Nil() || len(n.Data) == 0 {
		return errors.New("the notification carries no owner or no data")
	}
	h.Publish(Event{Name: n.Event, UserID: n.UserID, Data: n.Data})
	return nil
}

// Publish writes e to every open connection of its student. A connection whose buffer is
// full is closed instead of waited on: the listener serves every other tab, and the
// client that stopped reading reconnects and reads the state again.
func (h *Hub) Publish(e Event) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for id, frames := range h.open[e.UserID] {
		select {
		case frames <- e:
		default:
			h.remove(e.UserID, id)
		}
	}
}

// CloseAll closes every open connection. The listener calls it when it loses the
// database: a browser that reconnects reads the state again, and one left holding a
// channel that hears nothing would keep showing a state that is no longer true.
func (h *Hub) CloseAll() {
	h.mu.Lock()
	defer h.mu.Unlock()
	for userID, conns := range h.open {
		for id := range conns {
			h.remove(userID, id)
		}
	}
}

// Open is how many connections userID holds.
func (h *Hub) Open(userID uuid.UUID) int {
	h.mu.Lock()
	defer h.mu.Unlock()
	return len(h.open[userID])
}

// remove closes and forgets one connection. The caller holds the lock, which is what
// keeps a publish from writing to a channel a release is closing.
func (h *Hub) remove(userID uuid.UUID, id int64) {
	conns, ok := h.open[userID]
	if !ok {
		return
	}
	frames, ok := conns[id]
	if !ok {
		return
	}
	close(frames)
	delete(conns, id)
	if len(conns) == 0 {
		delete(h.open, userID)
	}
}
