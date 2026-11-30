package postgres

import (
	"context"
	"errors"
	"uuid"

	"github.com/jackc/pgx/v5"

	"github.com/MarcosVOS/ia-study/api/internal/adapters/out/postgres/db"
	"github.com/MarcosVOS/ia-study/api/internal/domain/quiz"
)

// The reads and writes of ending a session (item 0019), on the same transaction as the
// rest of the Quiz aggregate.

func (r quizzes) LockQuiz(ctx context.Context, userID, quizID uuid.UUID) (quiz.Status, bool, error) {
	status, err := r.q.LockQuiz(ctx, db.LockQuizParams{ID: pgUUID(quizID), UserID: pgUUID(userID)})
	if errors.Is(err, pgx.ErrNoRows) {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	return quiz.Status(status), true, nil
}

func (r quizzes) QuizHasAnswers(ctx context.Context, quizID uuid.UUID) (bool, error) {
	return r.q.QuizHasAnswers(ctx, pgUUID(quizID))
}

func (r quizzes) DeleteUnansweredQuizQuestions(ctx context.Context, quizID uuid.UUID) (int64, error) {
	return r.q.DeleteUnansweredQuizQuestions(ctx, pgUUID(quizID))
}

func (r quizzes) CompleteQuiz(ctx context.Context, quizID uuid.UUID) error {
	return r.q.CompleteQuiz(ctx, pgUUID(quizID))
}

func (r quizzes) DeleteQuiz(ctx context.Context, quizID uuid.UUID) error {
	return r.q.DeleteQuiz(ctx, pgUUID(quizID))
}
