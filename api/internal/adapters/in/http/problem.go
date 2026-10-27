package http

import (
	"context"
	"encoding/json"
	nethttp "net/http"

	"go.opentelemetry.io/otel/trace"
)

const internalErrorDetail = "An unexpected error occurred."

// errorStatus and errorTitle are fixed per code (ADR-0013).
var errorStatus = map[ErrorCode]int{
	Unauthenticated: 401, InvalidCredentials: 401, CrossOriginRequest: 403,
	NotFound: 404, PasswordResetInvalid: 404,
	EmailTaken: 409, SubjectNameTaken: 409, DocumentNameTaken: 409, QuizInProgress: 409,
	QuizPreparationRunning: 409, NoQuestionsToRetry: 409, QuizNotInProgress: 409,
	AnswerExists: 409, QuestionOutOfOrder: 409, ReportExists: 409,
	FileTooLarge: 413, NotAPdf: 415, ValidationFailed: 422, TooManyAttempts: 429,
	InvalidCursor: 400, MalformedRequest: 400, InternalError: 500,
}

var errorTitle = map[ErrorCode]string{
	Unauthenticated:        "Authentication required",
	InvalidCredentials:     "Invalid email or password",
	CrossOriginRequest:     "Cross-origin request refused",
	NotFound:               "Not found",
	PasswordResetInvalid:   "Password reset link is invalid or expired",
	EmailTaken:             "Email already in use",
	SubjectNameTaken:       "Subject name already in use",
	DocumentNameTaken:      "Document name already in use in this subject",
	QuizInProgress:         "A quiz is in progress for this subject",
	QuizPreparationRunning: "A quiz is being prepared for this subject",
	NoQuestionsToRetry:     "No questions to retry",
	QuizNotInProgress:      "The quiz is not in progress",
	AnswerExists:           "The question was already answered",
	QuestionOutOfOrder:     "The question is not the current one",
	ReportExists:           "The question was already reported",
	FileTooLarge:           "File too large",
	NotAPdf:                "File is not a PDF",
	ValidationFailed:       "Invalid fields",
	TooManyAttempts:        "Too many attempts",
	InvalidCursor:          "Invalid cursor",
	MalformedRequest:       "Malformed request",
	InternalError:          "Internal error",
}

// newProblem builds the Problem Details body for code; request_id is the trace id.
func newProblem(ctx context.Context, code ErrorCode, detail string, errs []FieldError) Problem {
	p := Problem{
		Type:      "/errors/" + string(code),
		Title:     errorTitle[code],
		Status:    errorStatus[code],
		Code:      code,
		RequestId: trace.SpanContextFromContext(ctx).TraceID().String(),
	}
	if detail != "" {
		p.Detail = &detail
	}
	if len(errs) > 0 {
		p.Errors = &errs
	}
	return p
}

func writeProblem(w nethttp.ResponseWriter, _ *nethttp.Request, p Problem) {
	w.Header().Set("Content-Type", "application/problem+json")
	w.WriteHeader(p.Status)
	_ = json.NewEncoder(w).Encode(p)
}
