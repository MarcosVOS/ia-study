package quiz

import (
	"context"
	"time"
	"uuid"

	"github.com/MarcosVOS/ia-study/api/internal/app"
	domain "github.com/MarcosVOS/ia-study/api/internal/domain/quiz"
)

// Report writes the report of one question of a session, with the motive the student
// chose, and concludes the session when nothing is left to answer, in one transaction
// (RF-33, RF-30).
//
// From here on the question is gone for the student: it leaves this session, the answer
// to it stops counting, and no later session reuses it (invariant 18, RF-36). None of
// that is a write - every read of a question joins the report - so reporting touches one
// table and the session's status.
//
// The session's row is locked before anything is read, which is invariant 16, and the
// motive is checked before the lock: a motive outside the three is about what the request
// carried, not about when it arrived.
func (s *Service) Report(ctx context.Context, userID, quizQuestionID uuid.UUID, reason domain.Reason) (domain.Status, error) {
	if err := domain.ValidateReason(reason); err != nil {
		return "", err
	}
	var status domain.Status
	err := s.uow.Do(ctx, func(ctx context.Context, tx app.Tx) error {
		quizzes := tx.Quizzes()

		target, found, err := quizzes.LockQuizOfQuestion(ctx, userID, quizQuestionID)
		if err != nil {
			return err
		}
		if !found {
			return domain.ErrQuizQuestionNotFound
		}
		if target.QuizStatus != domain.InProgress {
			return domain.ErrQuizNotInProgress
		}

		// A report does not come undone, so a question that has one is refused rather
		// than reported again with another motive (invariant 17, RF-33).
		reported, err := quizzes.ReportExists(ctx, target.QuestionID)
		if err != nil {
			return err
		}
		if reported {
			return domain.ErrReportExists
		}

		if err := quizzes.CreateReport(ctx, domain.Report{
			ID:         uuid.NewV7(),
			QuestionID: target.QuestionID,
			Reason:     reason,
			CreatedAt:  time.Now().UTC(),
		}); err != nil {
			return err
		}

		// RF-30: the report that leaves no question to answer concludes the session, in
		// this same transaction. The reported one is not one of them (invariant 18).
		completed, err := quizzes.CompleteQuizIfAnswered(ctx, target.QuizID)
		if err != nil {
			return err
		}
		status = domain.InProgress
		if completed {
			status = domain.Completed
		}
		return nil
	})
	if err != nil {
		return "", err
	}
	// The report is counted by the caller, after this returns: measuring is the
	// adapter's (ADR-0015, ADR-0021), and a report that was rolled back answers an
	// error here and is never counted.
	return status, nil
}
