package postgres

import (
	"context"
	"errors"
	"strconv"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/MarcosVOS/ia-study/api/internal/adapters/out/postgres/db"
	"github.com/MarcosVOS/ia-study/api/internal/app"
	"github.com/MarcosVOS/ia-study/api/internal/domain/document"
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
		QuestionCount:  int(row.QuestionCount),
		AnsweredCount:  int(row.AnsweredCount),
		RemainingCount: int(row.RemainingCount),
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

func (r quizzes) LockPreparation(ctx context.Context, id uuid.UUID) (quiz.Preparation, bool, error) {
	row, err := r.q.LockQuizPreparation(ctx, pgUUID(id))
	if errors.Is(err, pgx.ErrNoRows) {
		return quiz.Preparation{}, false, nil
	}
	if err != nil {
		return quiz.Preparation{}, false, err
	}
	return preparation(row), true, nil
}

func (r quizzes) SetPreparationStatus(ctx context.Context, id uuid.UUID, status quiz.PreparationStatus) error {
	return r.q.SetQuizPreparationStatus(ctx, db.SetQuizPreparationStatusParams{
		ID: pgUUID(id), Status: string(status),
	})
}

func (r quizzes) UnseenQuestions(ctx context.Context, documentIDs []uuid.UUID, limit int) ([]quiz.Question, error) {
	rows, err := r.q.UnseenQuestions(ctx, db.UnseenQuestionsParams{
		DocumentIds: pgUUIDs(documentIDs), QuestionLimit: int32(limit),
	})
	if err != nil {
		return nil, err
	}
	out := make([]quiz.Question, len(rows))
	for i, row := range rows {
		out[i] = quiz.Question{
			ID:              row.ID.Bytes,
			DocumentID:      row.DocumentID.Bytes,
			Statement:       row.Statement,
			Explanation:     row.Explanation,
			CitedPageNumber: int(row.CitedPageNumber),
			CreatedAt:       row.CreatedAt.Time,
		}
	}
	return out, nil
}

func (r quizzes) ExistingStatements(ctx context.Context, documentIDs []uuid.UUID) ([]string, error) {
	return r.q.QuestionStatements(ctx, pgUUIDs(documentIDs))
}

func (r quizzes) Material(ctx context.Context, documentIDs []uuid.UUID) ([]app.DocumentMaterial, error) {
	rows, err := r.q.DocumentMaterial(ctx, pgUUIDs(documentIDs))
	if err != nil {
		return nil, err
	}
	// The rows arrive grouped by PDF and ordered by page, so one pass builds the
	// material of each call without a second read.
	var out []app.DocumentMaterial
	for _, row := range rows {
		id := row.DocumentID.Bytes
		if len(out) == 0 || out[len(out)-1].DocumentID != id {
			out = append(out, app.DocumentMaterial{DocumentID: id, Name: row.Name})
		}
		last := &out[len(out)-1]
		last.Pages = append(last.Pages, document.Page{Number: int(row.Number), Text: row.Text})
	}
	return out, nil
}

func (r quizzes) CreateQuiz(ctx context.Context, q quiz.Quiz, generated []quiz.Question, order []uuid.UUID) error {
	for _, question := range generated {
		if err := r.q.CreateQuestion(ctx, db.CreateQuestionParams{
			ID:              pgUUID(question.ID),
			DocumentID:      pgUUID(question.DocumentID),
			Statement:       question.Statement,
			Explanation:     question.Explanation,
			CitedPageNumber: int32(question.CitedPageNumber),
		}); err != nil {
			return err
		}
		for _, option := range question.Options {
			if err := r.q.CreateOption(ctx, db.CreateOptionParams{
				ID:          pgUUID(option.ID),
				QuestionID:  pgUUID(question.ID),
				Label:       option.Label,
				Text:        option.Text,
				IsAnswerKey: option.IsAnswerKey,
			}); err != nil {
				return err
			}
		}
	}
	if err := r.q.CreateQuiz(ctx, db.CreateQuizParams{
		ID:             pgUUID(q.ID),
		SubjectID:      pgUUID(q.SubjectID),
		Kind:           string(q.Kind),
		RequestedCount: int16(q.RequestedCount),
		AiModel:        text(q.Usage.Model, q.Usage.Spent()),
		AiInputTokens:  integer(q.Usage.InputTokens, q.Usage.Spent()),
		AiOutputTokens: integer(q.Usage.OutputTokens, q.Usage.Spent()),
		AiCostUsd:      cost(q.Usage.CostUSD, q.Usage.Spent()),
	}); err != nil {
		return err
	}
	return r.q.CreateQuizQuestions(ctx, db.CreateQuizQuestionsParams{
		QuizID: pgUUID(q.ID), QuestionIds: pgUUIDs(order),
	})
}

func (r quizzes) NotifyPreparationUpdated(ctx context.Context, subjectID uuid.UUID) error {
	return r.q.NotifyQuizPreparationUpdated(ctx, pgUUID(subjectID))
}

func (r quizzes) ListQuizzes(ctx context.Context, p app.QuizPage) ([]app.QuizSummaryRow, error) {
	// The first page has no position, and the statement compares against one: infinity
	// sits after every row, so the same statement serves the first page and the rest.
	after := pgtype.Timestamptz{Time: p.AfterCreatedAt, Valid: true}
	if p.AfterCreatedAt.IsZero() {
		after = pgtype.Timestamptz{InfinityModifier: pgtype.Infinity, Valid: true}
	}
	rows, err := r.q.ListQuizzes(ctx, db.ListQuizzesParams{
		UserID:         pgUUID(p.UserID),
		SubjectID:      pgUUID(p.SubjectID),
		AfterCreatedAt: after,
		AfterID:        pgUUID(p.AfterID),
		PageLimit:      int32(p.Limit),
	})
	if err != nil {
		return nil, err
	}
	out := make([]app.QuizSummaryRow, len(rows))
	for i, row := range rows {
		out[i] = app.QuizSummaryRow{
			Quiz: quiz.Quiz{
				ID:        row.ID.Bytes,
				SubjectID: p.SubjectID,
				Kind:      quiz.Kind(row.Kind),
				Status:    quiz.Status(row.Status),
				CreatedAt: row.CreatedAt.Time,
			},
			AnsweredCount: int(row.AnsweredCount),
			CorrectCount:  int(row.CorrectCount),
		}
	}
	return out, nil
}

// The four AI columns move together and only a new session carries them (door 4), so
// each is written as null unless the generation called a provider.
func text(v string, spent bool) pgtype.Text {
	return pgtype.Text{String: v, Valid: spent}
}

func integer(v int, spent bool) pgtype.Int4 {
	return pgtype.Int4{Int32: int32(v), Valid: spent}
}

func cost(v float64, spent bool) pgtype.Numeric {
	var n pgtype.Numeric
	if !spent {
		return n
	}
	// The column keeps six decimals; scanning the dollars through the text form is what
	// keeps the rounding the database's and not the float's.
	if err := n.Scan(strconv.FormatFloat(v, 'f', 6, 64)); err != nil {
		return pgtype.Numeric{}
	}
	return n
}

func pgUUIDs(ids []uuid.UUID) []pgtype.UUID {
	out := make([]pgtype.UUID, len(ids))
	for i, id := range ids {
		out[i] = pgUUID(id)
	}
	return out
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
