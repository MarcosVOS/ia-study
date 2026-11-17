// Package subject holds the use cases of a subject: create, list and search, read and
// rename (US-06 to US-08).
package subject

import (
	"context"
	"strings"
	"uuid"

	"github.com/MarcosVOS/ia-study/api/internal/app"
	"github.com/MarcosVOS/ia-study/api/internal/app/listing"
	domain "github.com/MarcosVOS/ia-study/api/internal/domain/subject"
)

// The page size and the cursor are the ones every list shares (ADR-0014).
const (
	DefaultLimit = listing.DefaultLimit
	MaxLimit     = listing.MaxLimit
)

// ErrInvalidCursor is listing's, re-exported so a caller of this service handles one
// error value (ADR-0014).
var ErrInvalidCursor = listing.ErrInvalidCursor

// Service runs the subject use cases.
type Service struct{ uow app.UnitOfWork }

// New builds the service.
func New(uow app.UnitOfWork) *Service { return &Service{uow: uow} }

// Create creates the student's subject. The unique index decides a repeated name, so a
// concurrent pair of requests cannot both win (invariant 3).
func (s *Service) Create(ctx context.Context, userID uuid.UUID, name string) (Detail, error) {
	name = domain.NormalizeName(name)
	if err := domain.ValidateName(name); err != nil {
		return Detail{}, err
	}
	sub := domain.Subject{ID: uuid.NewV7(), UserID: userID, Name: name}
	if err := s.uow.Do(ctx, func(ctx context.Context, tx app.Tx) error {
		return tx.Subjects().Create(ctx, sub)
	}); err != nil {
		return Detail{}, err
	}
	// A subject that has just been created holds no PDF yet.
	return Detail{Subject: sub}, nil
}

// Detail is a subject with the counts its screen shows (docs/api-map.md#recursos). The
// counts are read, never stored, and grow with the items that create their data.
type Detail struct {
	Subject       domain.Subject
	DocumentCount int
}

// Get reads one subject of the student with its counts; another student's id is
// ErrNotFound, the same as an id nobody has (RF-39).
func (s *Service) Get(ctx context.Context, userID, id uuid.UUID) (Detail, error) {
	var out Detail
	err := s.uow.Do(ctx, func(ctx context.Context, tx app.Tx) error {
		row, found, err := tx.Subjects().FindByID(ctx, userID, id)
		if err != nil {
			return err
		}
		if !found {
			return domain.ErrNotFound
		}
		out = Detail{Subject: row.Subject, DocumentCount: row.DocumentCount}
		return nil
	})
	return out, err
}

// Rename changes the name of the student's subject and nothing else (US-08). Ownership
// is decided before the name rules, so another student's id answers not-found whatever
// the body carries.
func (s *Service) Rename(ctx context.Context, userID, id uuid.UUID, name string) (Detail, error) {
	name = domain.NormalizeName(name)
	var out Detail
	err := s.uow.Do(ctx, func(ctx context.Context, tx app.Tx) error {
		if _, found, err := tx.Subjects().FindByID(ctx, userID, id); err != nil {
			return err
		} else if !found {
			return domain.ErrNotFound
		}
		if err := domain.ValidateName(name); err != nil {
			return err
		}
		row, found, err := tx.Subjects().Rename(ctx, userID, id, name)
		if err != nil {
			return err
		}
		if !found {
			return domain.ErrNotFound
		}
		out = Detail{Subject: row.Subject, DocumentCount: row.DocumentCount}
		return nil
	})
	return out, err
}

// Page is one page of the list, with the cursor of the next one (ADR-0014). NextCursor
// is empty on the last page.
type Page struct {
	Items      []Summary
	NextCursor string
}

// Summary is one subject in the list, with the count T-05 shows.
type Summary struct {
	Subject            domain.Subject
	ReadyDocumentCount int
}

// List answers one page of the student's subjects, filtered by the search term (RF-18)
// and ordered by the name without case and accents, with the id as the tie-breaker
// (RF-19). An out-of-range limit is clamped; a cursor that does not belong to this
// search is ErrInvalidCursor.
func (s *Service) List(ctx context.Context, userID uuid.UUID, q, cursor string, limit int) (Page, error) {
	terms := strings.Fields(q)
	page := app.SubjectPage{UserID: userID, Terms: terms, Limit: listing.Clamp(limit)}
	if cursor != "" {
		after, err := listing.Decode(cursor, terms)
		if err != nil {
			return Page{}, err
		}
		page.AfterNameKey, page.AfterID = after.Key, after.ID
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
	out := Page{Items: make([]Summary, 0, len(rows))}
	if len(rows) == page.Limit {
		last := rows[len(rows)-2]
		out.NextCursor = listing.Encode(last.NameKey, last.Subject.ID, terms)
		rows = rows[:len(rows)-1]
	}
	for _, row := range rows {
		out.Items = append(out.Items, Summary{Subject: row.Subject, ReadyDocumentCount: row.ReadyDocumentCount})
	}
	return out, nil
}
