// Package subject holds the use cases of a subject: create, list and search, read,
// rename and delete (US-06 to US-09).
package subject

import (
	"context"
	"strings"
	"uuid"

	"github.com/MarcosVOS/ia-study/api/internal/app"
	"github.com/MarcosVOS/ia-study/api/internal/app/document"
	"github.com/MarcosVOS/ia-study/api/internal/app/listing"
	"github.com/MarcosVOS/ia-study/api/internal/domain/quiz"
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
	// QuizCount is the subject's sessions in every status, for the sentence of M-02.
	QuizCount int
	// QuizInProgress and Preparation are nil when the subject has neither, which is what
	// T-06 reads to know whether it draws the session block at all (RF-25, RF-22).
	QuizInProgress *QuizProgress
	Preparation    *quiz.Preparation
}

// QuizProgress is the session in progress of a subject with the counts T-06, M-04 and
// M-05 show (docs/api-map.md#recursos).
type QuizProgress struct {
	ID            uuid.UUID
	Kind          quiz.Kind
	QuestionCount int
	// AnsweredCount and RemainingCount are how far the student is. Both leave out the
	// reported questions, which never come back (invariant 18) and whose answers count
	// for nothing (RF-36), so the two do not add up to QuestionCount once one is
	// reported: a reported question is neither answered nor left.
	AnsweredCount  int
	RemainingCount int
}

// session reads the subject's session in progress and its preparation, which every
// answer carrying a Detail needs (RF-22, RF-25).
func session(ctx context.Context, tx app.Tx, subjectID uuid.UUID) (*QuizProgress, *quiz.Preparation, error) {
	quizzes := tx.Quizzes()
	var progress *QuizProgress
	row, found, err := quizzes.QuizInProgress(ctx, subjectID)
	if err != nil {
		return nil, nil, err
	}
	if found {
		progress = &QuizProgress{
			ID: row.Quiz.ID, Kind: row.Quiz.Kind, QuestionCount: row.QuestionCount,
			AnsweredCount:  row.AnsweredCount,
			RemainingCount: row.RemainingCount,
		}
	}
	prep, found, err := quizzes.FindPreparation(ctx, subjectID)
	if err != nil {
		return nil, nil, err
	}
	if !found {
		return progress, nil, nil
	}
	// The chosen PDFs are what "Tentar de novo" sends again, so they travel with the
	// preparation (RF-22).
	prep.DocumentIDs, err = quizzes.PreparationDocumentIDs(ctx, prep.ID)
	if err != nil {
		return nil, nil, err
	}
	return progress, &prep, nil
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
		progress, prep, err := session(ctx, tx, id)
		if err != nil {
			return err
		}
		out = Detail{
			Subject: row.Subject, DocumentCount: row.DocumentCount, QuizCount: row.QuizCount,
			QuizInProgress: progress, Preparation: prep,
		}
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
		progress, prep, err := session(ctx, tx, id)
		if err != nil {
			return err
		}
		out = Detail{
			Subject: row.Subject, DocumentCount: row.DocumentCount, QuizCount: row.QuizCount,
			QuizInProgress: progress, Preparation: prep,
		}
		return nil
	})
	return out, err
}

// Delete removes the student's subject and, through the cascades, its PDFs and their
// pages, and enqueues the removal of each PDF's object in the same transaction (US-09,
// RNF-23, ADR-0007). Another student's id is ErrNotFound, the same as an id nobody has,
// and so is one already deleted (RF-39).
func (s *Service) Delete(ctx context.Context, userID, id uuid.UUID) error {
	return s.uow.Do(ctx, func(ctx context.Context, tx app.Tx) error {
		// Read before the delete: after it the rows are gone and there is nothing left
		// to derive the keys from.
		pdfs, err := tx.Documents().IDsOfSubject(ctx, userID, id)
		if err != nil {
			return err
		}
		// The delete decides, with no read in front of it to disagree with: whoever
		// removes the row is the one that succeeds, and every way there is no row to
		// remove - another student's, nobody's, or one a request that got there first
		// already took - is the same answer.
		deleted, err := tx.Subjects().Delete(ctx, userID, id)
		if err != nil {
			return err
		}
		if !deleted {
			return domain.ErrNotFound
		}
		// Last, and inside this transaction: an object is only ever removed when its
		// rows are gone for good, which is the order ADR-0007 fixed.
		for _, pdf := range pdfs {
			if err := tx.Jobs().Enqueue(ctx, document.DeleteObject{DocumentID: pdf}); err != nil {
				return err
			}
		}
		return nil
	})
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
	// HasQuizInProgress is true for both states that make "Nova sessão" open M-04: a
	// session to finish and a session being prepared (RF-25).
	HasQuizInProgress bool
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
		out.Items = append(out.Items, Summary{
			Subject: row.Subject, ReadyDocumentCount: row.ReadyDocumentCount,
			HasQuizInProgress: row.HasQuizInProgress,
		})
	}
	return out, nil
}
