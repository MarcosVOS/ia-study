package quiz

import (
	"context"
	"uuid"

	"github.com/MarcosVOS/ia-study/api/internal/app"
	domain "github.com/MarcosVOS/ia-study/api/internal/domain/quiz"
)

// End closes a session the student gives up on (RF-32), in one transaction with what it
// takes out of it.
//
// The session's row is locked before anything is read, which is invariant 16 seen from
// this side: an answer arriving at the same time waits and then reads the state this
// left, and a second end reads it too and is refused.
//
// What the end does depends on one thing - whether anybody answered. With at least one
// answer the session becomes completed and the questions still without one are taken out
// of it; with none, the session is deleted whole (door 2). Either way the questions that
// leave are unseen again, because nothing holds them and they carry no answer, and
// neither case has a field to update on the question itself.
func (s *Service) End(ctx context.Context, userID, quizID uuid.UUID) error {
	return s.uow.Do(ctx, func(ctx context.Context, tx app.Tx) error {
		quizzes := tx.Quizzes()

		status, found, err := quizzes.LockQuiz(ctx, userID, quizID)
		if err != nil {
			return err
		}
		if !found {
			return domain.ErrQuizNotFound
		}
		if status != domain.InProgress {
			return domain.ErrQuizNotInProgress
		}

		answered, err := quizzes.QuizHasAnswers(ctx, quizID)
		if err != nil {
			return err
		}
		if !answered {
			return quizzes.DeleteQuiz(ctx, quizID)
		}
		if _, err := quizzes.DeleteUnansweredQuizQuestions(ctx, quizID); err != nil {
			return err
		}
		return quizzes.CompleteQuiz(ctx, quizID)
	})
}
