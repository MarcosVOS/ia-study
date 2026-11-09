// Package subject holds the use cases of a subject: create, list and search, read and
// rename (US-06 to US-08).
package subject

import (
	"context"
	"strings"
	"uuid"

	"github.com/MarcosVOS/ia-study/api/internal/app"
	domain "github.com/MarcosVOS/ia-study/api/internal/domain/subject"
)

// Page sizes of the list (ADR-0014): a limit outside the range is clamped, because the
// contract has no field-error code for a range.
const (
	DefaultLimit = 50
	MaxLimit     = 100
)

// Service runs the subject use cases.
type Service struct{ uow app.UnitOfWork }

// New builds the service.
func New(uow app.UnitOfWork) *Service { return &Service{uow: uow} }

// Create creates the student's subject. The unique index decides a repeated name, so a
// concurrent pair of requests cannot both win (invariant 3).
func (s *Service) Create(ctx context.Context, userID uuid.UUID, name string) (domain.Subject, error) {
	name = domain.NormalizeName(name)
	if err := domain.ValidateName(name); err != nil {
		return domain.Subject{}, err
	}
	sub := domain.Subject{ID: uuid.NewV7(), UserID: userID, Name: name}
	if err := s.uow.Do(ctx, func(ctx context.Context, tx app.Tx) error {
		return tx.Subjects().Create(ctx, sub)
	}); err != nil {
		return domain.Subject{}, err
	}
	return sub, nil
}

// Get reads one subject of the student; another student's id is ErrNotFound, the same as
// an id nobody has (RF-39).
func (s *Service) Get(ctx context.Context, userID, id uuid.UUID) (domain.Subject, error) {
	var out domain.Subject
	err := s.uow.Do(ctx, func(ctx context.Context, tx app.Tx) error {
		sub, found, err := tx.Subjects().FindByID(ctx, userID, id)
		if err != nil {
			return err
		}
		if !found {
			return domain.ErrNotFound
		}
		out = sub
		return nil
	})
	return out, err
}

// Rename changes the name of the student's subject and nothing else (US-08). Ownership
// is decided before the name rules, so another student's id answers not-found whatever
// the body carries.
func (s *Service) Rename(ctx context.Context, userID, id uuid.UUID, name string) (domain.Subject, error) {
	name = domain.NormalizeName(name)
	var out domain.Subject
	err := s.uow.Do(ctx, func(ctx context.Context, tx app.Tx) error {
		if _, found, err := tx.Subjects().FindByID(ctx, userID, id); err != nil {
			return err
		} else if !found {
			return domain.ErrNotFound
		}
		if err := domain.ValidateName(name); err != nil {
			return err
		}
		sub, found, err := tx.Subjects().Rename(ctx, userID, id, name)
		if err != nil {
			return err
		}
		if !found {
			return domain.ErrNotFound
		}
		out = sub
		return nil
	})
	return out, err
}

// Page is one page of the list, with the cursor of the next one (ADR-0014). NextCursor
// is empty on the last page.
type Page struct {
	Items      []domain.Subject
	NextCursor string
}

// List answers one page of the student's subjects, filtered by the search term (RF-18)
// and ordered by the name without case and accents, with the id as the tie-breaker
// (RF-19). An out-of-range limit is clamped; a cursor that does not belong to this
// search is ErrInvalidCursor.
func (s *Service) List(ctx context.Context, userID uuid.UUID, q, cursor string, limit int) (Page, error) {
	terms := strings.Fields(q)
	page := app.SubjectPage{UserID: userID, Terms: terms, Limit: clamp(limit)}
	if cursor != "" {
		after, err := decodeCursor(cursor, terms)
		if err != nil {
			return Page{}, err
		}
		page.AfterNameKey, page.AfterID = after.nameKey, after.id
	}
	// One row more than the page, so the next cursor exists exactly when an item follows.
	page.Limit++
	var rows []app.SubjectRow
	if err := s.uow.Do(ctx, func(ctx context.Context, tx app.Tx) error {
		var err error
		rows, err = tx.Subjects().List(ctx, page)
		return err
	}); err != nil {
		return Page{}, err
	}
	out := Page{Items: make([]domain.Subject, 0, len(rows))}
	if len(rows) == page.Limit {
		last := rows[len(rows)-2]
		out.NextCursor = encodeCursor(last.NameKey, last.Subject.ID, terms)
		rows = rows[:len(rows)-1]
	}
	for _, row := range rows {
		out.Items = append(out.Items, row.Subject)
	}
	return out, nil
}

// clamp holds the limit inside 1..100. An absent limit is DefaultLimit, resolved by the
// caller, because only it can tell an absent parameter from a limit of zero.
func clamp(limit int) int {
	switch {
	case limit < 1:
		return 1
	case limit > MaxLimit:
		return MaxLimit
	}
	return limit
}
