package quiz

import (
	"context"
	"time"
	"uuid"

	"github.com/MarcosVOS/ia-study/api/internal/app"
	"github.com/MarcosVOS/ia-study/api/internal/app/listing"
	"github.com/MarcosVOS/ia-study/api/internal/domain/subject"
)

// The history of a subject (US-19): the sessions T-11 lists, newest first.

// Page sizes of the history, the same of every list of the API (ADR-0014).
const (
	DefaultLimit = listing.DefaultLimit
	MaxLimit     = listing.MaxLimit
)

// ErrInvalidCursor is listing's, re-exported so a caller of this service handles one
// error and not the package the cursor happens to be encoded by.
var ErrInvalidCursor = listing.ErrInvalidCursor

// HistoryPage is one page of the history, with the cursor of the next one or the empty
// string on the last.
type HistoryPage struct {
	Items      []app.QuizSummaryRow
	NextCursor string
}

// History answers one page of the subject's sessions, from the most recent to the
// oldest (RF-19, RF-34). The ordering key of the cursor is the instant the session was
// created, with the id as the tie-breaker, so two sessions created in the same instant
// have one order and a page never repeats or skips one (door 1).
//
// A subject of another student is subject.ErrNotFound, which is also the answer for one
// nobody has (RF-39). A subject with no session is an empty page, never a refusal.
func (s *Service) History(ctx context.Context, userID, subjectID uuid.UUID, cursor string, limit int) (HistoryPage, error) {
	page := app.QuizPage{UserID: userID, SubjectID: subjectID, Limit: listing.Clamp(limit)}
	if cursor != "" {
		after, err := listing.Decode(cursor, nil)
		if err != nil {
			return HistoryPage{}, err
		}
		createdAt, err := time.Parse(time.RFC3339Nano, after.Key)
		if err != nil {
			// The cursor decoded but its key is not an instant, so it was not issued
			// by this list.
			return HistoryPage{}, ErrInvalidCursor
		}
		page.AfterCreatedAt, page.AfterID = createdAt, after.ID
	}
	// One row more than the page, so the next cursor exists exactly when a session
	// follows.
	page.Limit++
	var rows []app.QuizSummaryRow
	if err := s.uow.Do(ctx, func(ctx context.Context, tx app.Tx) error {
		if _, found, err := tx.Subjects().FindByID(ctx, userID, subjectID); err != nil {
			return err
		} else if !found {
			return subject.ErrNotFound
		}
		var err error
		rows, err = tx.Quizzes().ListQuizzes(ctx, page)
		return err
	}); err != nil {
		return HistoryPage{}, err
	}
	out := HistoryPage{Items: make([]app.QuizSummaryRow, 0, len(rows))}
	if len(rows) == page.Limit {
		last := rows[len(rows)-2]
		out.NextCursor = listing.Encode(last.Quiz.CreatedAt.Format(time.RFC3339Nano), last.Quiz.ID, nil)
		rows = rows[:len(rows)-1]
	}
	out.Items = append(out.Items, rows...)
	return out, nil
}
