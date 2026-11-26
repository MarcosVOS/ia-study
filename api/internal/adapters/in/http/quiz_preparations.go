package http

import (
	"context"
	"errors"
	"uuid"

	openapi_types "github.com/oapi-codegen/runtime/types"

	"github.com/MarcosVOS/ia-study/api/internal/domain/quiz"
)

// quizPreparationConflict turns the two refusals of invariant 8 into the contract's two
// 409 codes, which is what tells T-07 whether M-04 should offer to resume a session or to
// follow a preparation (RF-25).
func quizPreparationConflict(err error) (ErrorCode, bool) {
	switch {
	case errors.Is(err, quiz.ErrQuizInProgress):
		return QuizInProgress, true
	case errors.Is(err, quiz.ErrPreparationRunning):
		return QuizPreparationRunning, true
	}
	return "", false
}

// toQuizPreparation answers the preparation as the contract declares it.
func toQuizPreparation(p quiz.Preparation) QuizPreparation {
	ids := make([]openapi_types.UUID, len(p.DocumentIDs))
	for i, id := range p.DocumentIDs {
		ids[i] = openapi_types.UUID(id)
	}
	return QuizPreparation{
		Id:             openapi_types.UUID(p.ID),
		Status:         QuizPreparationStatus(p.Status),
		RequestedCount: QuizPreparationRequestedCount(p.RequestedCount),
		DocumentIds:    ids,
	}
}

// CreateQuizPreparation starts the preparation of a session over the chosen PDFs and
// queues its generation (US-13). The answer is 202: the questions are generated in the
// background, so leaving T-08 does not interrupt them (RF-22).
func (s *server) CreateQuizPreparation(ctx context.Context, req CreateQuizPreparationRequestObject) (CreateQuizPreparationResponseObject, error) {
	if req.Body == nil {
		return CreateQuizPreparation400ApplicationProblemPlusJSONResponse{
			ProblemApplicationProblemPlusJSONResponse(newProblem(ctx, MalformedRequest, "The request has no body.", nil)),
		}, nil
	}
	ids := make([]uuid.UUID, len(req.Body.DocumentIds))
	for i, id := range req.Body.DocumentIds {
		ids[i] = uuid.UUID(id)
	}
	prep, err := s.quizzes.Prepare(ctx, currentUserID(ctx), uuid.UUID(req.SubjectId), ids, int(req.Body.RequestedCount))
	if code, conflict := quizPreparationConflict(err); conflict {
		return CreateQuizPreparation409ApplicationProblemPlusJSONResponse(newProblem(ctx, code, "", nil)), nil
	}
	if field, invalid := quizPreparationField(err); invalid {
		return CreateQuizPreparation422ApplicationProblemPlusJSONResponse(
			newProblem(ctx, ValidationFailed, "", []FieldError{field})), nil
	}
	if isNotFound(err) {
		return CreateQuizPreparation404ApplicationProblemPlusJSONResponse(newProblem(ctx, NotFound, "", nil)), nil
	}
	if err != nil {
		return nil, err
	}
	return CreateQuizPreparation202JSONResponse(toQuizPreparation(prep)), nil
}

// quizPreparationField turns a rule violation of the request into the field the contract
// reports it on, so T-07 knows which control to point at.
func quizPreparationField(err error) (FieldError, bool) {
	switch {
	case errors.Is(err, quiz.ErrNoDocuments), errors.Is(err, quiz.ErrDocumentNotUsable):
		return FieldError{Field: "document_ids", Code: Required}, true
	case errors.Is(err, quiz.ErrInvalidRequestedCount):
		return FieldError{Field: "requested_count", Code: InvalidFormat}, true
	}
	return FieldError{}, false
}

// DeleteQuizPreparation closes the notice a preparation that ended without a session
// left on the subject, which is what "Fechar" of T-08 and of T-06 calls (RF-22, RF-23).
func (s *server) DeleteQuizPreparation(ctx context.Context, req DeleteQuizPreparationRequestObject) (DeleteQuizPreparationResponseObject, error) {
	err := s.quizzes.ClosePreparation(ctx, currentUserID(ctx), uuid.UUID(req.QuizPreparationId))
	if errors.Is(err, quiz.ErrPreparationRunning) {
		return DeleteQuizPreparation409ApplicationProblemPlusJSONResponse(
			newProblem(ctx, QuizPreparationRunning, "", nil)), nil
	}
	if errors.Is(err, quiz.ErrPreparationNotFound) {
		return DeleteQuizPreparation404ApplicationProblemPlusJSONResponse(newProblem(ctx, NotFound, "", nil)), nil
	}
	if err != nil {
		return nil, err
	}
	return DeleteQuizPreparation204Response{}, nil
}
