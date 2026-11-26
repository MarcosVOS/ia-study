package postgres

import (
	"context"
	"errors"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/MarcosVOS/ia-study/api/internal/adapters/out/postgres/db"
	"github.com/MarcosVOS/ia-study/api/internal/app"
	"github.com/MarcosVOS/ia-study/api/internal/domain/quiz"
)

// quizzes implements app.Quizzes on the transaction.
type quizzes struct{ q *db.Queries }

var _ app.Quizzes = quizzes{}

func (s *txScope) Quizzes() app.Quizzes { return quizzes{q: db.New(s.tx)} }

func (r quizzes) LockSubject(ctx context.Context, userID, subjectID uuid.UUID) (bool, error) {
	_, err := r.q.LockUserSubject(ctx, db.LockUserSubjectParams{
		UserID: pgUUID(userID), ID: pgUUID(subjectID),
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	return err == nil, err
}

func (r quizzes) QuizInProgress(ctx context.Context, subjectID uuid.UUID) (app.QuizInProgressRow, bool, error) {
	row, err := r.q.FindSubjectQuizInProgress(ctx, pgUUID(subjectID))
	if errors.Is(err, pgx.ErrNoRows) {
		return app.QuizInProgressRow{}, false, nil
	}
	if err != nil {
		return app.QuizInProgressRow{}, false, err
	}
	return app.QuizInProgressRow{
		Quiz: quiz.Quiz{
			ID:             row.ID.Bytes,
			SubjectID:      subjectID,
			Kind:           quiz.Kind(row.Kind),
			Status:         quiz.InProgress,
			RequestedCount: int(row.RequestedCount),
			CreatedAt:      row.CreatedAt.Time,
		},
		QuestionCount: int(row.QuestionCount),
	}, true, nil
}

func (r quizzes) FindPreparation(ctx context.Context, subjectID uuid.UUID) (quiz.Preparation, bool, error) {
	row, err := r.q.FindSubjectQuizPreparation(ctx, pgUUID(subjectID))
	if errors.Is(err, pgx.ErrNoRows) {
		return quiz.Preparation{}, false, nil
	}
	if err != nil {
		return quiz.Preparation{}, false, err
	}
	return preparation(row), true, nil
}

func (r quizzes) PreparationDocumentIDs(ctx context.Context, preparationID uuid.UUID) ([]uuid.UUID, error) {
	rows, err := r.q.QuizPreparationDocumentIDs(ctx, pgUUID(preparationID))
	if err != nil {
		return nil, err
	}
	return ids(rows), nil
}

func (r quizzes) DeleteFinishedPreparations(ctx context.Context, subjectID uuid.UUID) (int64, error) {
	return r.q.DeleteFinishedQuizPreparations(ctx, pgUUID(subjectID))
}

func (r quizzes) CreatePreparation(ctx context.Context, p quiz.Preparation) error {
	if err := r.q.CreateQuizPreparation(ctx, db.CreateQuizPreparationParams{
		ID: pgUUID(p.ID), SubjectID: pgUUID(p.SubjectID), RequestedCount: int16(p.RequestedCount),
	}); err != nil {
		return err
	}
	chosen := make([]pgtype.UUID, 0, len(p.DocumentIDs))
	for _, id := range p.DocumentIDs {
		chosen = append(chosen, pgUUID(id))
	}
	return r.q.AddQuizPreparationDocuments(ctx, db.AddQuizPreparationDocumentsParams{
		QuizPreparationID: pgUUID(p.ID), DocumentIds: chosen,
	})
}

func (r quizzes) UsableDocumentIDs(ctx context.Context, subjectID uuid.UUID, want []uuid.UUID) ([]uuid.UUID, error) {
	chosen := make([]pgtype.UUID, 0, len(want))
	for _, id := range want {
		chosen = append(chosen, pgUUID(id))
	}
	rows, err := r.q.UsableDocumentIDs(ctx, db.UsableDocumentIDsParams{
		SubjectID: pgUUID(subjectID), DocumentIds: chosen,
	})
	if err != nil {
		return nil, err
	}
	return ids(rows), nil
}

func (r quizzes) LockPreparationByID(ctx context.Context, userID, id uuid.UUID) (quiz.Preparation, bool, error) {
	row, err := r.q.LockUserQuizPreparation(ctx, db.LockUserQuizPreparationParams{
		UserID: pgUUID(userID), ID: pgUUID(id),
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return quiz.Preparation{}, false, nil
	}
	if err != nil {
		return quiz.Preparation{}, false, err
	}
	return preparation(row), true, nil
}

func (r quizzes) DeletePreparation(ctx context.Context, id uuid.UUID) (bool, error) {
	rows, err := r.q.DeleteQuizPreparation(ctx, pgUUID(id))
	return rows > 0, err
}

// preparation maps the row both reads answer onto the domain's preparation, without the
// chosen PDFs, which PreparationDocumentIDs answers.
func preparation(row db.QuizPreparation) quiz.Preparation {
	return quiz.Preparation{
		ID:             row.ID.Bytes,
		SubjectID:      row.SubjectID.Bytes,
		Status:         quiz.PreparationStatus(row.Status),
		RequestedCount: int(row.RequestedCount),
		CreatedAt:      row.CreatedAt.Time,
	}
}

// ids unwraps what a query answers as database uuids.
func ids(rows []pgtype.UUID) []uuid.UUID {
	out := make([]uuid.UUID, len(rows))
	for i, row := range rows {
		out[i] = row.Bytes
	}
	return out
}
