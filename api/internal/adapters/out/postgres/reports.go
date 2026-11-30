package postgres

import (
	"context"
	"strings"
	"uuid"

	"github.com/MarcosVOS/ia-study/api/internal/adapters/out/postgres/db"
	"github.com/MarcosVOS/ia-study/api/internal/domain/quiz"
)

// The reads and writes of reporting a question (item 0020), on the same transaction as
// the rest of the Quiz aggregate.

func (r quizzes) ReportExists(ctx context.Context, questionID uuid.UUID) (bool, error) {
	return r.q.ReportExists(ctx, pgUUID(questionID))
}

func (r quizzes) CreateReport(ctx context.Context, report quiz.Report) error {
	err := r.q.CreateReport(ctx, db.CreateReportParams{
		ID:         pgUUID(report.ID),
		QuestionID: pgUUID(report.QuestionID),
		Reason:     string(report.Reason),
	})
	// Invariant 17 from the database: two reports racing each other both pass the read
	// above, and the second one lands here (door 1).
	if err != nil && strings.Contains(err.Error(), "reports_question_id_key") {
		return quiz.ErrReportExists
	}
	return err
}
