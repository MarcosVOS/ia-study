package http

import (
	"context"
	"errors"
	"uuid"

	openapi_types "github.com/oapi-codegen/runtime/types"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"

	"github.com/MarcosVOS/ia-study/api/internal/app"
	appquiz "github.com/MarcosVOS/ia-study/api/internal/app/quiz"
	"github.com/MarcosVOS/ia-study/api/internal/domain/quiz"
	"github.com/MarcosVOS/ia-study/api/internal/domain/subject"
)

// ReportMetric is the early signal of the PRD on the panel: how many questions are
// reported, by motive (ADR-0015). The proportion itself is read from the database, by
// scripts/early-signal.sql.
const ReportMetric = "quiz.question.report"

// ListQuizzes answers one page of the subject's sessions, which is the history of T-11
// (US-19, ADR-0014).
func (s *server) ListQuizzes(ctx context.Context, req ListQuizzesRequestObject) (ListQuizzesResponseObject, error) {
	// Absent is the default page size; only here can an absent limit be told from zero.
	limit := appquiz.DefaultLimit
	if req.Params.Limit != nil {
		limit = *req.Params.Limit
	}
	page, err := s.quizzes.History(ctx, currentUserID(ctx), uuid.UUID(req.SubjectId),
		derefCursor(req.Params.Cursor), limit)
	switch {
	case errors.Is(err, appquiz.ErrInvalidCursor):
		return ListQuizzes400ApplicationProblemPlusJSONResponse{
			ProblemApplicationProblemPlusJSONResponse(newProblem(ctx, InvalidCursor, "", nil)),
		}, nil
	case errors.Is(err, subject.ErrNotFound):
		return ListQuizzes404ApplicationProblemPlusJSONResponse(newProblem(ctx, NotFound, "", nil)), nil
	case err != nil:
		return nil, err
	}
	items := make([]QuizSummary, len(page.Items))
	for i, row := range page.Items {
		items[i] = QuizSummary{
			Id:            openapi_types.UUID(row.Quiz.ID),
			Kind:          QuizSummaryKind(row.Quiz.Kind),
			Status:        QuizSummaryStatus(row.Quiz.Status),
			CreatedAt:     row.Quiz.CreatedAt,
			AnsweredCount: row.AnsweredCount,
			CorrectCount:  row.CorrectCount,
		}
	}
	body := QuizList{Items: items}
	if page.NextCursor != "" {
		body.NextCursor = &page.NextCursor
	}
	return ListQuizzes200JSONResponse(body), nil
}

// GetQuiz answers the session with its questions, which T-09 opens on and T-10 and T-12
// read. The key and the explanation of a question with no answer never leave here, so a
// student reading the API before answering does not learn the key (door 4).
func (s *server) GetQuiz(ctx context.Context, req GetQuizRequestObject) (GetQuizResponseObject, error) {
	row, err := s.quizzes.Quiz(ctx, currentUserID(ctx), uuid.UUID(req.QuizId))
	if errors.Is(err, quiz.ErrQuizNotFound) {
		return GetQuiz404ApplicationProblemPlusJSONResponse(newProblem(ctx, NotFound, "", nil)), nil
	}
	if err != nil {
		return nil, err
	}
	return GetQuiz200JSONResponse(toQuiz(row)), nil
}

// UpdateQuiz ends a session in progress, which is what "Encerrar sessão" of M-05 calls
// (RF-32). The only status a student sends is completed: the contract's enum holds one
// value, and a body carrying anything else is refused here, because this API validates
// the body in the handler that owns it.
func (s *server) UpdateQuiz(ctx context.Context, req UpdateQuizRequestObject) (UpdateQuizResponseObject, error) {
	if req.Body == nil || !req.Body.Status.Valid() {
		return UpdateQuiz422ApplicationProblemPlusJSONResponse(newProblem(ctx, ValidationFailed, "",
			[]FieldError{{Field: "status", Code: InvalidFormat}})), nil
	}
	err := s.quizzes.End(ctx, currentUserID(ctx), uuid.UUID(req.QuizId))
	if errors.Is(err, quiz.ErrQuizNotInProgress) {
		return UpdateQuiz409ApplicationProblemPlusJSONResponse(newProblem(ctx, QuizNotInProgress, "", nil)), nil
	}
	if errors.Is(err, quiz.ErrQuizNotFound) {
		return UpdateQuiz404ApplicationProblemPlusJSONResponse(newProblem(ctx, NotFound, "", nil)), nil
	}
	if err != nil {
		return nil, err
	}
	return UpdateQuiz204Response{}, nil
}

// AnswerQuizQuestion writes the answer of one question and corrects it against the key
// (RF-28). A wrong answer carries the explanation and the citation; a correct one does
// not, because the student who got it right is not reading an explanation (RF-29).
func (s *server) AnswerQuizQuestion(ctx context.Context, req AnswerQuizQuestionRequestObject) (AnswerQuizQuestionResponseObject, error) {
	if req.Body == nil {
		return AnswerQuizQuestion400ApplicationProblemPlusJSONResponse{
			ProblemApplicationProblemPlusJSONResponse(newProblem(ctx, MalformedRequest, "The request has no body.", nil)),
		}, nil
	}
	out, err := s.quizzes.Answer(ctx, currentUserID(ctx),
		uuid.UUID(req.QuizQuestionId), uuid.UUID(req.Body.OptionId))
	if code, conflict := answerConflict(err); conflict {
		return AnswerQuizQuestion409ApplicationProblemPlusJSONResponse(newProblem(ctx, code, "", nil)), nil
	}
	if errors.Is(err, quiz.ErrInvalidOption) {
		return AnswerQuizQuestion422ApplicationProblemPlusJSONResponse(newProblem(ctx, ValidationFailed, "",
			[]FieldError{{Field: "option_id", Code: InvalidOption}})), nil
	}
	if errors.Is(err, quiz.ErrQuizQuestionNotFound) {
		return AnswerQuizQuestion404ApplicationProblemPlusJSONResponse(newProblem(ctx, NotFound, "", nil)), nil
	}
	if err != nil {
		return nil, err
	}

	result := AnswerResult{
		OptionId:          openapi_types.UUID(out.Answer.OptionID),
		IsCorrect:         out.Answer.IsCorrect,
		AnswerKeyOptionId: openapi_types.UUID(out.Correction.AnswerKeyOptionID),
		QuizStatus:        AnswerResultQuizStatus(out.QuizStatus),
	}
	// RF-29: only the student who got it wrong reads why the key is the key.
	if !out.Answer.IsCorrect {
		result.Explanation = &out.Correction.Explanation
		result.Citation = &Citation{
			DocumentName: out.Correction.DocumentName,
			PageNumber:   out.Correction.PageNumber,
		}
	}
	return AnswerQuizQuestion201JSONResponse(result), nil
}

// ReportQuizQuestion writes the report of one question, with the question answered or
// not (US-18). From here on the question never appears again and the answer to it counts
// for nothing (RF-33, RF-36); the answer says how the session was left, because a report
// can be what finishes it (RF-30).
func (s *server) ReportQuizQuestion(ctx context.Context, req ReportQuizQuestionRequestObject) (ReportQuizQuestionResponseObject, error) {
	if req.Body == nil {
		return ReportQuizQuestion400ApplicationProblemPlusJSONResponse{
			ProblemApplicationProblemPlusJSONResponse(newProblem(ctx, MalformedRequest, "The request has no body.", nil)),
		}, nil
	}
	status, err := s.quizzes.Report(ctx, currentUserID(ctx),
		uuid.UUID(req.QuizQuestionId), quiz.Reason(req.Body.Reason))
	if code, conflict := reportConflict(err); conflict {
		return ReportQuizQuestion409ApplicationProblemPlusJSONResponse(newProblem(ctx, code, "", nil)), nil
	}
	if errors.Is(err, quiz.ErrInvalidReason) {
		return ReportQuizQuestion422ApplicationProblemPlusJSONResponse(newProblem(ctx, ValidationFailed, "",
			[]FieldError{{Field: "reason", Code: InvalidFormat}})), nil
	}
	if errors.Is(err, quiz.ErrQuizQuestionNotFound) {
		return ReportQuizQuestion404ApplicationProblemPlusJSONResponse(newProblem(ctx, NotFound, "", nil)), nil
	}
	if err != nil {
		return nil, err
	}
	// Counted only once the report is written, so a refused request is not a report on
	// the panel (ADR-0015).
	s.reportsByReason.Add(ctx, 1, metric.WithAttributes(attribute.String("reason", string(req.Body.Reason))))
	return ReportQuizQuestion201JSONResponse{QuizStatus: ReportResultQuizStatus(status)}, nil
}

// reportConflict turns the two refusals about when the report arrived into the contract's
// 409 codes.
func reportConflict(err error) (ErrorCode, bool) {
	switch {
	case errors.Is(err, quiz.ErrQuizNotInProgress):
		return QuizNotInProgress, true
	case errors.Is(err, quiz.ErrReportExists):
		return ReportExists, true
	}
	return "", false
}

// answerConflict turns the three refusals about when the answer arrived into the
// contract's 409 codes, which is what tells T-09 whether to re-read the session or to
// leave the answer it already has on the screen.
func answerConflict(err error) (ErrorCode, bool) {
	switch {
	case errors.Is(err, quiz.ErrQuizNotInProgress):
		return QuizNotInProgress, true
	case errors.Is(err, quiz.ErrAnswerExists):
		return AnswerExists, true
	case errors.Is(err, quiz.ErrQuestionOutOfOrder):
		return QuestionOutOfOrder, true
	}
	return "", false
}

// toQuiz answers the session as the contract declares it. The counts are read from the
// questions rather than stored, and a reported question counts for neither, with an
// answer or without one (RF-36).
func toQuiz(row app.QuizDetailRow) Quiz {
	out := Quiz{
		Id:             openapi_types.UUID(row.Quiz.ID),
		Kind:           QuizKind(row.Quiz.Kind),
		Status:         QuizStatus(row.Quiz.Status),
		CreatedAt:      row.Quiz.CreatedAt,
		RequestedCount: QuizRequestedCount(row.Quiz.RequestedCount),
		Questions:      make([]QuizQuestion, 0, len(row.Questions)),
	}
	out.Subject.Id = openapi_types.UUID(row.Quiz.SubjectID)
	out.Subject.Name = row.SubjectName

	for _, q := range row.Questions {
		question := QuizQuestion{
			Id:        openapi_types.UUID(q.ID),
			Position:  q.Position,
			Statement: q.Question.Statement,
			Reported:  q.Reported,
			Options:   make([]QuizOption, 0, len(q.Question.Options)),
		}
		for _, o := range q.Question.Options {
			question.Options = append(question.Options, QuizOption{
				Id:    openapi_types.UUID(o.ID),
				Label: QuizOptionLabel(o.Label),
				Text:  o.Text,
			})
		}
		if q.Answer != nil {
			// Inside the session the explanation comes on every answered question,
			// right or wrong, because T-12 shows it for a correct one too (door 5).
			explanation := q.Correction.Explanation
			question.Answer = &Answer{
				OptionId:          openapi_types.UUID(q.Answer.OptionID),
				IsCorrect:         q.Answer.IsCorrect,
				AnswerKeyOptionId: openapi_types.UUID(q.Correction.AnswerKeyOptionID),
				Explanation:       &explanation,
				Citation: &Citation{
					DocumentName: q.Correction.DocumentName,
					PageNumber:   q.Correction.PageNumber,
				},
			}
			// RF-36: neither the reported question nor the answer to it counts, in
			// the denominator or in the score.
			if !q.Reported {
				out.AnsweredCount++
				if q.Answer.IsCorrect {
					out.CorrectCount++
				}
			}
		}
		out.Questions = append(out.Questions, question)
	}
	return out
}
