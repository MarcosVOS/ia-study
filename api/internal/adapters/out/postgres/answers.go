package postgres

import (
	"context"
	"errors"
	"strings"
	"uuid"

	"github.com/jackc/pgx/v5"

	"github.com/MarcosVOS/ia-study/api/internal/adapters/out/postgres/db"
	"github.com/MarcosVOS/ia-study/api/internal/app"
	"github.com/MarcosVOS/ia-study/api/internal/domain/quiz"
)

// The reads and writes of answering (item 0018), on the same transaction as the rest of
// the Quiz aggregate.

func (r quizzes) QuizDetail(ctx context.Context, userID, quizID uuid.UUID) (app.QuizDetailRow, bool, error) {
	head, err := r.q.QuizDetail(ctx, db.QuizDetailParams{ID: pgUUID(quizID), UserID: pgUUID(userID)})
	if errors.Is(err, pgx.ErrNoRows) {
		return app.QuizDetailRow{}, false, nil
	}
	if err != nil {
		return app.QuizDetailRow{}, false, err
	}

	rows, err := r.q.QuizQuestionsOfQuiz(ctx, pgUUID(quizID))
	if err != nil {
		return app.QuizDetailRow{}, false, err
	}
	options, err := r.q.QuizQuestionOptions(ctx, pgUUID(quizID))
	if err != nil {
		return app.QuizDetailRow{}, false, err
	}
	byQuestion := map[uuid.UUID][]quiz.Option{}
	for _, o := range options {
		byQuestion[o.QuizQuestionID.Bytes] = append(byQuestion[o.QuizQuestionID.Bytes], quiz.Option{
			ID: o.ID.Bytes, Label: o.Label, Text: o.Text,
		})
	}

	out := app.QuizDetailRow{
		Quiz: quiz.Quiz{
			ID:             head.ID.Bytes,
			SubjectID:      head.SubjectID.Bytes,
			Kind:           quiz.Kind(head.Kind),
			Status:         quiz.Status(head.Status),
			RequestedCount: int(head.RequestedCount),
			CreatedAt:      head.CreatedAt.Time,
		},
		SubjectName: head.SubjectName,
	}
	for _, row := range rows {
		q := app.QuizQuestionRow{
			ID:       row.ID.Bytes,
			Position: int(row.Position),
			Question: quiz.Question{
				ID:        row.QuestionID.Bytes,
				Statement: row.Statement,
				Options:   byQuestion[row.ID.Bytes],
			},
			Reported: row.Reported,
		}
		// The explanation and the citation come with the answer and never without it:
		// the query leaves them null while the question has none (door 4).
		if row.IsCorrect.Valid {
			q.Answer = &quiz.Answer{
				QuizQuestionID: row.ID.Bytes,
				QuestionID:     row.QuestionID.Bytes,
				OptionID:       row.OptionID.Bytes,
				IsCorrect:      row.IsCorrect.Bool,
				AnsweredAt:     row.AnsweredAt.Time,
			}
			q.Correction = quiz.Correction{
				AnswerKeyOptionID: row.AnswerKeyOptionID.Bytes,
				Explanation:       row.Explanation,
				DocumentName:      row.DocumentName,
				PageNumber:        int(row.PageNumber),
			}
		}
		out.Questions = append(out.Questions, q)
	}
	return out, true, nil
}

func (r quizzes) LockQuizOfQuestion(ctx context.Context, userID, quizQuestionID uuid.UUID) (app.AnswerTargetRow, bool, error) {
	row, err := r.q.LockQuizOfQuizQuestion(ctx, db.LockQuizOfQuizQuestionParams{
		ID: pgUUID(quizQuestionID), UserID: pgUUID(userID),
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return app.AnswerTargetRow{}, false, nil
	}
	if err != nil {
		return app.AnswerTargetRow{}, false, err
	}
	return app.AnswerTargetRow{
		QuizID:     row.QuizID.Bytes,
		QuestionID: row.QuestionID.Bytes,
		QuizStatus: quiz.Status(row.Status),
	}, true, nil
}

func (r quizzes) AnswerExists(ctx context.Context, quizQuestionID uuid.UUID) (bool, error) {
	return r.q.AnswerExists(ctx, pgUUID(quizQuestionID))
}

func (r quizzes) FirstUnansweredQuizQuestion(ctx context.Context, quizID uuid.UUID) (uuid.UUID, bool, error) {
	id, err := r.q.FirstUnansweredQuizQuestion(ctx, pgUUID(quizID))
	if errors.Is(err, pgx.ErrNoRows) {
		return uuid.UUID{}, false, nil
	}
	if err != nil {
		return uuid.UUID{}, false, err
	}
	return id.Bytes, true, nil
}

func (r quizzes) FindOption(ctx context.Context, questionID, optionID uuid.UUID) (bool, bool, error) {
	isKey, err := r.q.FindQuestionOption(ctx, db.FindQuestionOptionParams{
		QuestionID: pgUUID(questionID), ID: pgUUID(optionID),
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return false, false, nil
	}
	if err != nil {
		return false, false, err
	}
	return isKey, true, nil
}

func (r quizzes) CreateAnswer(ctx context.Context, a quiz.Answer) error {
	err := r.q.CreateAnswer(ctx, db.CreateAnswerParams{
		ID:             pgUUID(a.ID),
		QuizQuestionID: pgUUID(a.QuizQuestionID),
		QuestionID:     pgUUID(a.QuestionID),
		OptionID:       pgUUID(a.OptionID),
		IsCorrect:      a.IsCorrect,
		AnsweredAt:     pgTime(a.AnsweredAt),
	})
	// Invariant 14 from the database: two confirmations racing each other both pass the
	// read above, and the second one lands here (door 1).
	if err != nil && strings.Contains(err.Error(), "answers_quiz_question_id_key") {
		return quiz.ErrAnswerExists
	}
	return err
}

func (r quizzes) CompleteQuizIfAnswered(ctx context.Context, quizID uuid.UUID) (bool, error) {
	rows, err := r.q.CompleteQuizIfAnswered(ctx, pgUUID(quizID))
	return rows > 0, err
}

func (r quizzes) Correction(ctx context.Context, questionID uuid.UUID) (quiz.Correction, error) {
	row, err := r.q.QuestionCorrection(ctx, pgUUID(questionID))
	if err != nil {
		return quiz.Correction{}, err
	}
	return quiz.Correction{
		AnswerKeyOptionID: row.AnswerKeyOptionID.Bytes,
		Explanation:       row.Explanation,
		DocumentName:      row.DocumentName,
		PageNumber:        int(row.CitedPageNumber),
	}, nil
}
