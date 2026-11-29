package quiz

import (
	"context"
	"time"
	"uuid"

	"github.com/MarcosVOS/ia-study/api/internal/app"
	domain "github.com/MarcosVOS/ia-study/api/internal/domain/quiz"
)

// AnswerResult is what the student is told about the answer just written: the correction
// and the state the session was left in (RF-29, RF-30).
type AnswerResult struct {
	Answer domain.Answer
	// Correction is the key, and with a wrong answer also the explanation and the
	// citation. The caller gives the student only what RF-29 allows.
	Correction domain.Correction
	QuizStatus domain.Status
}

// Quiz answers the student's session with its questions, which is what T-09 opens on and
// what T-10 and T-12 read. The key and the explanation of a question with no answer never
// come out of here (door 4).
func (s *Service) Quiz(ctx context.Context, userID, quizID uuid.UUID) (app.QuizDetailRow, error) {
	var out app.QuizDetailRow
	err := s.uow.Do(ctx, func(ctx context.Context, tx app.Tx) error {
		row, found, err := tx.Quizzes().QuizDetail(ctx, userID, quizID)
		if err != nil {
			return err
		}
		if !found {
			return domain.ErrQuizNotFound
		}
		out = row
		return nil
	})
	return out, err
}

// Answer writes the answer of one question of a session and corrects it against the key,
// with no AI (RF-28), in one transaction with the conclusion of the session (RF-30).
//
// The session's row is locked before anything is read, which is invariant 16: the state
// the answer is refused or accepted against is the one that holds until the write lands.
// The order of the two refusals that follow is what tells them apart for the student: a
// question that already has an answer is answer_exists whether or not it is the current
// one, and only a question with no answer can be out of order (RF-26, RF-27).
func (s *Service) Answer(ctx context.Context, userID, quizQuestionID, optionID uuid.UUID) (AnswerResult, error) {
	var out AnswerResult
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

		// An answer does not change, so a question that has one is refused before the
		// order is looked at: the student who confirms twice reads answer_exists, not a
		// complaint about the order (RF-27).
		answered, err := quizzes.AnswerExists(ctx, quizQuestionID)
		if err != nil {
			return err
		}
		if answered {
			return domain.ErrAnswerExists
		}
		// Of the questions that have none, only the first may be answered (RF-26).
		first, _, err := quizzes.FirstUnansweredQuizQuestion(ctx, target.QuizID)
		if err != nil {
			return err
		}
		if first != quizQuestionID {
			return domain.ErrQuestionOutOfOrder
		}

		isKey, ofQuestion, err := quizzes.FindOption(ctx, target.QuestionID, optionID)
		if err != nil {
			return err
		}
		if !ofQuestion {
			return domain.ErrInvalidOption
		}

		answer := domain.Answer{
			ID:             uuid.NewV7(),
			QuizQuestionID: quizQuestionID,
			QuestionID:     target.QuestionID,
			OptionID:       optionID,
			IsCorrect:      isKey,
			AnsweredAt:     time.Now().UTC(),
		}
		if err := quizzes.CreateAnswer(ctx, answer); err != nil {
			return err
		}

		// RF-30: the answer that leaves no question without one concludes the session,
		// in this same transaction.
		completed, err := quizzes.CompleteQuizIfAnswered(ctx, target.QuizID)
		if err != nil {
			return err
		}
		correction, err := quizzes.Correction(ctx, target.QuestionID)
		if err != nil {
			return err
		}

		out = AnswerResult{Answer: answer, Correction: correction, QuizStatus: domain.InProgress}
		if completed {
			out.QuizStatus = domain.Completed
		}
		return nil
	})
	if err != nil {
		return AnswerResult{}, err
	}
	return out, nil
}
