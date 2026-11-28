package http

import (
	"context"
	"errors"
	"uuid"

	openapi_types "github.com/oapi-codegen/runtime/types"

	appsubject "github.com/MarcosVOS/ia-study/api/internal/app/subject"
	"github.com/MarcosVOS/ia-study/api/internal/domain/subject"
)

// nameCodes turns the name's rule violations into the contract's field codes.
var nameCodes = map[error]FieldErrorCode{
	subject.ErrRequired: Required,
	subject.ErrTooLong:  TooLong,
}

// nameProblem turns a violation of the name rules into a 422 on the name field, or
// reports false.
func nameProblem(ctx context.Context, err error) (Problem, bool) {
	for ruleErr, code := range nameCodes {
		if errors.Is(err, ruleErr) {
			return newProblem(ctx, ValidationFailed, "", []FieldError{{Field: "name", Code: code}}), true
		}
	}
	return Problem{}, false
}

func toSubject(d appsubject.Detail) Subject {
	out := Subject{
		Id:            openapi_types.UUID(d.Subject.ID),
		Name:          d.Subject.Name,
		DocumentCount: d.DocumentCount,
		QuizCount:     d.QuizCount,
	}
	// Both stay null when the subject has neither, which is how T-06 knows it draws no
	// session block (docs/api-map.md#estados-das-telas).
	if p := d.QuizInProgress; p != nil {
		out.QuizInProgress = &QuizProgress{
			Id:             openapi_types.UUID(p.ID),
			Kind:           QuizProgressKind(p.Kind),
			QuestionCount:  p.QuestionCount,
			AnsweredCount:  p.AnsweredCount,
			RemainingCount: p.RemainingCount,
		}
	}
	if p := d.Preparation; p != nil {
		prep := toQuizPreparation(*p)
		out.QuizPreparation = &prep
	}
	return out
}

// ListSubjects answers one page of the student's subjects (US-07, ADR-0014).
func (s *server) ListSubjects(ctx context.Context, req ListSubjectsRequestObject) (ListSubjectsResponseObject, error) {
	// Absent is the default page size; only here can an absent limit be told from zero.
	limit := appsubject.DefaultLimit
	if req.Params.Limit != nil {
		limit = *req.Params.Limit
	}
	page, err := s.subjects.List(ctx, currentUserID(ctx), deref(req.Params.Q), derefCursor(req.Params.Cursor), limit)
	if errors.Is(err, appsubject.ErrInvalidCursor) {
		return ListSubjects400ApplicationProblemPlusJSONResponse{
			ProblemApplicationProblemPlusJSONResponse(newProblem(ctx, InvalidCursor, "", nil)),
		}, nil
	}
	if err != nil {
		return nil, err
	}
	items := make([]SubjectSummary, len(page.Items))
	for i, sub := range page.Items {
		items[i] = SubjectSummary{
			Id:                 openapi_types.UUID(sub.Subject.ID),
			Name:               sub.Subject.Name,
			ReadyDocumentCount: sub.ReadyDocumentCount,
			HasQuizInProgress:  sub.HasQuizInProgress,
		}
	}
	body := SubjectList{Items: items}
	if page.NextCursor != "" {
		body.NextCursor = &page.NextCursor
	}
	return ListSubjects200JSONResponse(body), nil
}

// CreateSubject creates a subject of the student (US-06).
func (s *server) CreateSubject(ctx context.Context, req CreateSubjectRequestObject) (CreateSubjectResponseObject, error) {
	sub, err := s.subjects.Create(ctx, currentUserID(ctx), req.Body.Name)
	if p, ok := nameProblem(ctx, err); ok {
		return CreateSubject422ApplicationProblemPlusJSONResponse(p), nil
	}
	if errors.Is(err, subject.ErrNameTaken) {
		return CreateSubject409ApplicationProblemPlusJSONResponse(newProblem(ctx, SubjectNameTaken, "", nil)), nil
	}
	if err != nil {
		return nil, err
	}
	return CreateSubject201JSONResponse(toSubject(sub)), nil
}

// GetSubject answers one subject; another student's id is a 404, like an unknown one.
func (s *server) GetSubject(ctx context.Context, req GetSubjectRequestObject) (GetSubjectResponseObject, error) {
	sub, err := s.subjects.Get(ctx, currentUserID(ctx), uuid.UUID(req.SubjectId))
	if errors.Is(err, subject.ErrNotFound) {
		return GetSubject404ApplicationProblemPlusJSONResponse(newProblem(ctx, NotFound, "", nil)), nil
	}
	if err != nil {
		return nil, err
	}
	return GetSubject200JSONResponse(toSubject(sub)), nil
}

// UpdateSubject renames a subject (US-08).
func (s *server) UpdateSubject(ctx context.Context, req UpdateSubjectRequestObject) (UpdateSubjectResponseObject, error) {
	sub, err := s.subjects.Rename(ctx, currentUserID(ctx), uuid.UUID(req.SubjectId), req.Body.Name)
	if errors.Is(err, subject.ErrNotFound) {
		return UpdateSubject404ApplicationProblemPlusJSONResponse(newProblem(ctx, NotFound, "", nil)), nil
	}
	if p, ok := nameProblem(ctx, err); ok {
		return UpdateSubject422ApplicationProblemPlusJSONResponse(p), nil
	}
	if errors.Is(err, subject.ErrNameTaken) {
		return UpdateSubject409ApplicationProblemPlusJSONResponse(newProblem(ctx, SubjectNameTaken, "", nil)), nil
	}
	if err != nil {
		return nil, err
	}
	return UpdateSubject200JSONResponse(toSubject(sub)), nil
}

// DeleteSubject deletes a subject and everything under it (US-09).
func (s *server) DeleteSubject(ctx context.Context, req DeleteSubjectRequestObject) (DeleteSubjectResponseObject, error) {
	err := s.subjects.Delete(ctx, currentUserID(ctx), uuid.UUID(req.SubjectId))
	if errors.Is(err, subject.ErrNotFound) {
		return DeleteSubject404ApplicationProblemPlusJSONResponse(newProblem(ctx, NotFound, "", nil)), nil
	}
	if err != nil {
		return nil, err
	}
	return DeleteSubject204Response{}, nil
}

func derefCursor(c *Cursor) string {
	if c == nil {
		return ""
	}
	return string(*c)
}
