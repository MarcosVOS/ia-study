// Package quiz holds the use cases of a session of questions: prepare one over the
// chosen PDFs and close the notice a preparation that ended without a session left
// (US-13).
package quiz

import (
	"context"
	"uuid"

	"github.com/MarcosVOS/ia-study/api/internal/app"
	domain "github.com/MarcosVOS/ia-study/api/internal/domain/quiz"
	"github.com/MarcosVOS/ia-study/api/internal/domain/subject"
)

// Prepare asks the worker of questions to generate the questions of one preparation. It
// is the only job of the quiz_preparation queue (ADR-0008).
type Prepare struct {
	QuizPreparationID uuid.UUID `json:"quiz_preparation_id"`
}

func (Prepare) Kind() string  { return "quiz.prepare" }
func (Prepare) Queue() string { return "quiz_preparation" }

// Service runs the session use cases.
type Service struct {
	uow app.UnitOfWork
	// generator is the provider behind the port of ADR-0024, needed only by the worker:
	// the two routes of this service never call it, so the api is built without one.
	generator app.QuestionGenerator
}

// New builds the service for the routes, which generate nothing.
func New(uow app.UnitOfWork) *Service {
	return &Service{uow: uow}
}

// NewWorker builds the service of the worker of questions, which also generates.
func NewWorker(uow app.UnitOfWork, generator app.QuestionGenerator) *Service {
	return &Service{uow: uow, generator: generator}
}

// Prepare starts the preparation of a session of kind new and queues its generation, in
// one transaction, so there is never a preparation running with no job to finish it
// (ADR-0008 rule 1). The answer is the preparation as running: the questions arrive in
// the background, and the event of ADR-0018 says when they did.
//
// Invariant 8 is the "or" between a session in progress and a preparation running, and
// it crosses two tables, so the subject's row is locked before both are read: two
// requests of the same subject are serialised by that lock, and the one that loses finds
// what the other wrote. The two unique indexes answer the same errors for a write that
// somehow arrives without the lock.
func (s *Service) Prepare(ctx context.Context, userID, subjectID uuid.UUID, documentIDs []uuid.UUID, requestedCount int) (domain.Preparation, error) {
	if err := domain.ValidateRequestedCount(requestedCount); err != nil {
		return domain.Preparation{}, err
	}
	// The same PDF chosen twice is one choice: the student picked it, and the pair of
	// the preparation and the PDF exists once.
	chosen := distinct(documentIDs)
	if len(chosen) == 0 {
		return domain.Preparation{}, domain.ErrNoDocuments
	}

	prep := domain.Preparation{
		ID:             uuid.NewV7(),
		SubjectID:      subjectID,
		Status:         domain.Running,
		RequestedCount: requestedCount,
		DocumentIDs:    chosen,
	}
	err := s.uow.Do(ctx, func(ctx context.Context, tx app.Tx) error {
		quizzes := tx.Quizzes()
		found, err := quizzes.LockSubject(ctx, userID, subjectID)
		if err != nil {
			return err
		}
		if !found {
			return subject.ErrNotFound
		}
		if _, found, err := quizzes.QuizInProgress(ctx, subjectID); err != nil {
			return err
		} else if found {
			return domain.ErrQuizInProgress
		}
		current, found, err := quizzes.FindPreparation(ctx, subjectID)
		if err != nil {
			return err
		}
		if found && current.Status == domain.Running {
			return domain.ErrPreparationRunning
		}
		usable, err := quizzes.UsableDocumentIDs(ctx, subjectID, chosen)
		if err != nil {
			return err
		}
		// One answer for every way a chosen PDF cannot be used - processing, refused, of
		// another subject, of nobody - because the student is told to choose again in
		// all four cases (invariant 2).
		if len(usable) != len(chosen) {
			return domain.ErrDocumentNotUsable
		}
		// The notice of a preparation that already ended is replaced by this one, which
		// is what "Tentar de novo" does and what keeps invariant 8's single row free.
		if found {
			if _, err := quizzes.DeleteFinishedPreparations(ctx, subjectID); err != nil {
				return err
			}
		}
		if err := quizzes.CreatePreparation(ctx, prep); err != nil {
			return err
		}
		// Last, and inside this transaction: a preparation running with no job would
		// block the subject for good (ADR-0008 rule 1, invariant 8).
		return tx.Jobs().Enqueue(ctx, Prepare{QuizPreparationID: prep.ID})
	})
	if err != nil {
		return domain.Preparation{}, err
	}
	return prep, nil
}

// ClosePreparation removes the notice a preparation left on the subject, which is what
// "Fechar" of T-08 and of T-06 calls (RF-22, RF-23). A preparation still running is
// domain.ErrPreparationRunning: the generation is already paid for, and US-13 offers no
// way to cancel it. Another student's id, an id nobody has and one already closed are
// all domain.ErrPreparationNotFound (RF-39).
func (s *Service) ClosePreparation(ctx context.Context, userID, id uuid.UUID) error {
	return s.uow.Do(ctx, func(ctx context.Context, tx app.Tx) error {
		quizzes := tx.Quizzes()
		prep, found, err := quizzes.LockPreparationByID(ctx, userID, id)
		if err != nil {
			return err
		}
		if !found {
			return domain.ErrPreparationNotFound
		}
		if prep.Status == domain.Running {
			return domain.ErrPreparationRunning
		}
		deleted, err := quizzes.DeletePreparation(ctx, id)
		if err != nil {
			return err
		}
		if !deleted {
			return domain.ErrPreparationNotFound
		}
		return nil
	})
}

// distinct keeps the first appearance of each id, in the order the student sent them.
func distinct(ids []uuid.UUID) []uuid.UUID {
	seen := make(map[uuid.UUID]bool, len(ids))
	out := make([]uuid.UUID, 0, len(ids))
	for _, id := range ids {
		if seen[id] {
			continue
		}
		seen[id] = true
		out = append(out, id)
	}
	return out
}
