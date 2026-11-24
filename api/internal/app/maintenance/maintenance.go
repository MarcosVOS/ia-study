// Package maintenance holds the periodic cleanup: what no request removes is removed
// here, once an hour (item 0015, ADR-0008 rule 7). Four sweeps, in the order of
// docs/sequence-diagrams.md#tarefas-periódicas, each safe to run twice, because River
// retries the whole task when one of them fails.
package maintenance

import (
	"context"
	"fmt"
	"strings"
	"time"
	"uuid"

	"github.com/MarcosVOS/ia-study/api/internal/app"
	"github.com/MarcosVOS/ia-study/api/internal/app/document"
	"github.com/MarcosVOS/ia-study/api/internal/domain/user"
)

// Cleanup is the periodic task, scheduled by River on the elected leader and run by the
// worker of the documents queue (ADR-0008, rule 7, item 0015 door 1). It carries no
// argument: what it removes is decided by the clock and by the tables themselves.
type Cleanup struct{}

func (Cleanup) Kind() string  { return "maintenance.cleanup" }
func (Cleanup) Queue() string { return "documents" }

// ObjectMinAge is how long an object with no PDF is left alone before the sweep takes
// it. The window is ADR-0007's: the upload stores the object and only then writes the
// row, and those two are seconds apart, so a day of distance cannot catch one in
// flight.
const ObjectMinAge = 24 * time.Hour

// Counts is what one run removed, which the job reports (ADR-0015).
type Counts struct {
	Sessions       int64
	PasswordResets int64
	LoginAttempts  int64
	Objects        int64
}

// Service runs the cleanup.
type Service struct {
	uow   app.UnitOfWork
	store app.ObjectStore
	now   func() time.Time
}

// New builds the service. now is the clock, which the tests replace.
func New(uow app.UnitOfWork, store app.ObjectStore, now func() time.Time) *Service {
	if now == nil {
		now = time.Now
	}
	return &Service{uow: uow, store: store, now: now}
}

// Run executes the four sweeps in order and answers what each removed. The first error
// stops the run and is returned: River retries the whole task, and no sweep undoes what
// an earlier one deleted, which is why repeating them is safe.
func (s *Service) Run(ctx context.Context) (Counts, error) {
	var counts Counts
	now := s.now()

	if err := s.uow.Do(ctx, func(ctx context.Context, tx app.Tx) (err error) {
		counts.Sessions, err = tx.Users().DeleteIdleSessions(ctx, now.Add(-user.SessionMaxIdle))
		return err
	}); err != nil {
		return counts, fmt.Errorf("sweep the idle sessions: %w", err)
	}

	if err := s.uow.Do(ctx, func(ctx context.Context, tx app.Tx) (err error) {
		counts.PasswordResets, err = tx.Users().DeleteFinishedPasswordResets(ctx, now)
		return err
	}); err != nil {
		return counts, fmt.Errorf("sweep the finished password resets: %w", err)
	}

	if err := s.uow.Do(ctx, func(ctx context.Context, tx app.Tx) (err error) {
		counts.LoginAttempts, err = tx.Users().DeleteOldLoginAttempts(ctx, now.Add(-user.FailureWindow))
		return err
	}); err != nil {
		return counts, fmt.Errorf("sweep the old login attempts: %w", err)
	}

	objects, err := s.sweepObjects(ctx, now)
	counts.Objects = objects
	if err != nil {
		return counts, fmt.Errorf("sweep the objects with no PDF: %w", err)
	}
	return counts, nil
}

// sweepObjects removes every object this product owns that no PDF can reach any more
// (ADR-0007). Three conditions decide it and all are required: the key is one this
// product writes, the object has been sitting there for longer than ObjectMinAge, and
// no documents row carries its id (item 0015 door 2). Anything else in the bucket is
// left alone - it is not this sweep's to delete.
func (s *Service) sweepObjects(ctx context.Context, now time.Time) (int64, error) {
	objects, err := s.store.List(ctx, objectPrefix)
	if err != nil {
		return 0, err
	}

	// The candidates, by the two conditions a listing alone settles.
	candidates := make(map[uuid.UUID]string, len(objects))
	ids := make([]uuid.UUID, 0, len(objects))
	for _, object := range objects {
		id, ok := documentID(object.Key)
		if !ok || now.Sub(object.ModifiedAt) <= ObjectMinAge {
			continue
		}
		candidates[id] = object.Key
		ids = append(ids, id)
	}
	if len(ids) == 0 {
		return 0, nil
	}

	// The third condition, which only the database settles.
	var owned []uuid.UUID
	if err := s.uow.Do(ctx, func(ctx context.Context, tx app.Tx) (err error) {
		owned, err = tx.Documents().ExistingIDs(ctx, ids)
		return err
	}); err != nil {
		return 0, err
	}
	for _, id := range owned {
		delete(candidates, id)
	}

	var removed int64
	for _, key := range candidates {
		// A key that is already gone answers no error (item 0013 door 3), so a run
		// that overlaps another one removes it once and reports it once.
		if err := s.store.Delete(ctx, key); err != nil {
			return removed, err
		}
		removed++
	}
	return removed, nil
}

// objectPrefix is where this product writes, and the only place this sweep reads.
const objectPrefix = "documents/"

// documentID answers the PDF id a key carries, and false for any key this product does
// not write. The shape is ObjectKey's, read backwards (item 0011 door 3): a bucket may
// hold other things, and a sweep that cannot name what it owns would take them.
func documentID(key string) (uuid.UUID, bool) {
	rest, ok := strings.CutPrefix(key, objectPrefix)
	if !ok {
		return uuid.UUID{}, false
	}
	rest, ok = strings.CutSuffix(rest, ".pdf")
	if !ok {
		return uuid.UUID{}, false
	}
	id, err := uuid.Parse(rest)
	if err != nil {
		return uuid.UUID{}, false
	}
	// Written back and compared: a key the product did not write can still parse, and
	// only the canonical spelling is one of ours.
	if document.ObjectKey(id) != key {
		return uuid.UUID{}, false
	}
	return id, true
}
