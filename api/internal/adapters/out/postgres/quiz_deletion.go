package postgres

import (
	"context"
	"uuid"

	"github.com/MarcosVOS/ia-study/api/internal/app"
)

// What apagar PDF reads and writes on the sessions that held its questions (item 0021),
// on the same transaction as the rest of the Quiz aggregate.

func (r quizzes) QuizzesOfDocument(ctx context.Context, documentID uuid.UUID) ([]uuid.UUID, error) {
	rows, err := r.q.QuizIDsOfDocument(ctx, pgUUID(documentID))
	if err != nil {
		return nil, err
	}
	return ids(rows), nil
}

func (r quizzes) LockQuizzes(ctx context.Context, quizIDs []uuid.UUID) error {
	_, err := r.q.LockQuizzes(ctx, pgUUIDs(quizIDs))
	return err
}

func (r quizzes) QuizAftermath(ctx context.Context, quizID uuid.UUID) (app.QuizAftermathRow, error) {
	row, err := r.q.QuizAftermath(ctx, pgUUID(quizID))
	if err != nil {
		return app.QuizAftermathRow{}, err
	}
	return app.QuizAftermathRow{
		Remaining: int(row.Remaining),
		Left:      int(row.LeftToAnswer),
		Answered:  int(row.Answered),
	}, nil
}

func (r quizzes) RenumberQuizQuestions(ctx context.Context, quizID uuid.UUID) (int64, error) {
	return r.q.RenumberQuizQuestions(ctx, pgUUID(quizID))
}
