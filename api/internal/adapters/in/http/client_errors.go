package http

import (
	"context"
	"log/slog"
	"regexp"
	"time"
	"unicode/utf8"

	"go.opentelemetry.io/otel/metric"

	"github.com/MarcosVOS/ia-study/api/internal/app/account"
	appdocument "github.com/MarcosVOS/ia-study/api/internal/app/document"
	"github.com/MarcosVOS/ia-study/api/internal/app/events"
	appquiz "github.com/MarcosVOS/ia-study/api/internal/app/quiz"
	appsubject "github.com/MarcosVOS/ia-study/api/internal/app/subject"
)

var requestIDFormat = regexp.MustCompile(`^[0-9a-f]{32}$`)

// server implements the routes of openapi.yaml.
type server struct {
	logger         *slog.Logger
	accounts       *account.Service
	subjects       *appsubject.Service
	documents      *appdocument.Service
	quizzes        *appquiz.Service
	events         *events.Hub
	insecureCookie bool
	// keepalive is how often an idle event connection receives a comment line.
	keepalive time.Duration
	// reportsByReason counts the questions the student reports, by motive: the early
	// signal of the PRD on the panel (ADR-0015).
	reportsByReason metric.Int64Counter
}

var _ StrictServerInterface = (*server)(nil)

// ReportClientError writes a browser error to the log (ADR-0015); nothing is stored.
func (s *server) ReportClientError(ctx context.Context, req ReportClientErrorRequestObject) (ReportClientErrorResponseObject, error) {
	b := req.Body
	var errs []FieldError
	check := func(field, value string, required bool, max int) {
		switch {
		case required && value == "":
			errs = append(errs, FieldError{Field: field, Code: Required})
		case utf8.RuneCountInString(value) > max:
			errs = append(errs, FieldError{Field: field, Code: TooLong})
		}
	}
	check("message", b.Message, true, 1000)
	check("url", b.Url, true, 2000)
	check("stack", deref(b.Stack), false, 10000)
	if b.RequestId != nil && !requestIDFormat.MatchString(*b.RequestId) {
		errs = append(errs, FieldError{Field: "request_id", Code: InvalidFormat})
	}
	if len(errs) > 0 {
		return ReportClientError422ApplicationProblemPlusJSONResponse(newProblem(ctx, ValidationFailed, "", errs)), nil
	}
	s.logger.WarnContext(ctx, "client error",
		"message", b.Message, "url", b.Url, "stack", deref(b.Stack), "client_request_id", deref(b.RequestId))
	return ReportClientError204Response{}, nil
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}
