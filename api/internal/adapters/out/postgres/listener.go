package postgres

import (
	"context"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/MarcosVOS/ia-study/api/internal/app/events"
)

// ListenRetry is how long the listener waits before reaching for the database again
// after losing its connection.
const ListenRetry = time.Second

// Listener hands the notifications of the events channel to the hub. It holds one
// connection of its own and never one of the request pool: a connection that waits for
// hours would be one the requests cannot have (ADR-0018).
type Listener struct {
	url    string
	hub    *events.Hub
	logger *slog.Logger
	retry  time.Duration
}

// NewListener answers the listener of the events channel at url.
func NewListener(url string, hub *events.Hub, logger *slog.Logger) *Listener {
	return &Listener{url: url, hub: hub, logger: logger, retry: ListenRetry}
}

// Run listens until ctx ends, reaching for the database again whenever it loses it. It
// never returns an error: the api serves every other route while the channel is down,
// and the browsers reconnect on their own.
func (l *Listener) Run(ctx context.Context) {
	for ctx.Err() == nil {
		err := l.listen(ctx)
		if ctx.Err() != nil {
			return
		}
		// Every open connection is closed, because a browser still holding one would be
		// waiting on a channel that no longer hears the database. Closed, it reconnects
		// and reads the state of its screen again.
		l.hub.CloseAll()
		l.logger.ErrorContext(ctx, "the events listener lost its connection", "error", err)
		select {
		case <-ctx.Done():
		case <-time.After(l.retry):
		}
	}
}

// listen holds one connection until it fails or ctx ends.
func (l *Listener) listen(ctx context.Context) error {
	conn, err := pgx.Connect(ctx, l.url)
	if err != nil {
		return err
	}
	defer func() {
		closing, cancel := context.WithTimeout(context.WithoutCancel(ctx), time.Second)
		defer cancel()
		_ = conn.Close(closing)
	}()
	if _, err := conn.Exec(ctx, "listen "+events.Channel); err != nil {
		return err
	}
	for {
		n, err := conn.WaitForNotification(ctx)
		if err != nil {
			return err
		}
		// A payload this API did not write is dropped with a line in the log: the next
		// notification is somebody's screen, and it still arrives.
		if err := l.hub.Notify(n.Payload); err != nil {
			l.logger.WarnContext(ctx, "the events listener dropped a notification", "error", err)
		}
	}
}
