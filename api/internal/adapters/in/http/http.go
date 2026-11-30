// Package http is the public HTTP entry point of the api. Its routes come from
// openapi.yaml (ADR-0010): api.gen.go is generated from it, and server implements the
// generated strict interface. Every error leaves as Problem Details (ADR-0013).
package http

import (
	"fmt"
	"log/slog"
	nethttp "net/http"
	"runtime/debug"
	"strings"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/metric"
	"go.opentelemetry.io/otel/trace"

	"github.com/MarcosVOS/ia-study/api/internal/app/account"
	"github.com/MarcosVOS/ia-study/api/internal/app/document"
	"github.com/MarcosVOS/ia-study/api/internal/app/events"
	"github.com/MarcosVOS/ia-study/api/internal/app/quiz"
	"github.com/MarcosVOS/ia-study/api/internal/app/subject"
)

// Options configures the public handler.
type Options struct {
	Logger *slog.Logger
	// Meters is where the routes' metrics go. Empty means the global provider, which is
	// what the api does in production; a test passes its own so it reads what it served.
	Meters metric.MeterProvider
	// DocsEnabled serves /api/openapi.json and the Scalar page at /api/docs (DEV only).
	DocsEnabled bool
	Accounts    *account.Service
	Subjects    *subject.Service
	Documents   *document.Service
	Quizzes     *quiz.Service
	// Events is the hub of the open channels of GET /api/events (ADR-0018).
	Events *events.Hub
	// InsecureCookie leaves Secure off the session cookie (API_INSECURE_COOKIE, DEV).
	InsecureCookie bool
	// Keepalive overrides how often an idle event connection receives a comment line;
	// zero means KeepaliveInterval.
	Keepalive time.Duration
}

// Validate reports the services the public handler needs and does not have. Every
// route of a missing service answers 500, so an assembly that forgot one has to fail
// where it is built and never serve the route as if it worked.
func (o Options) Validate() error {
	var missing []string
	if o.Accounts == nil {
		missing = append(missing, "accounts")
	}
	if o.Subjects == nil {
		missing = append(missing, "subjects")
	}
	if o.Documents == nil {
		missing = append(missing, "documents")
	}
	if o.Quizzes == nil {
		missing = append(missing, "quizzes")
	}
	if o.Events == nil {
		missing = append(missing, "events")
	}
	if len(missing) > 0 {
		return fmt.Errorf("http options carry no %s service", strings.Join(missing, " and no "))
	}
	return nil
}

// NewPublicHandler serves the public API on API_HTTP_ADDR. The health probes are
// never served here (ADR-0015).
func NewPublicHandler(o Options) nethttp.Handler {
	return newPublicHandler(o, newServer(o))
}

func newServer(o Options) *server {
	keepalive := o.Keepalive
	if keepalive == 0 {
		keepalive = KeepaliveInterval
	}
	// Created here and not at import time: an instrument made before the process
	// installs its meter provider is bound to whichever provider comes first, and in a
	// test binary that is another test's. The error comes back with a no-op counter, so
	// measuring never decides whether a request is served (ADR-0015).
	//
	meters := o.Meters
	if meters == nil {
		meters = otel.GetMeterProvider()
	}
	reports, _ := meters.Meter("api").Int64Counter(ReportMetric,
		metric.WithDescription("Questions reported by the student, by reason (early signal of the PRD)."))
	return &server{
		logger: o.Logger, accounts: o.Accounts, subjects: o.Subjects, documents: o.Documents,
		quizzes: o.Quizzes,
		events:  o.Events, insecureCookie: o.InsecureCookie, keepalive: keepalive,
		reportsByReason: reports,
	}
}

func newPublicHandler(o Options, ssi StrictServerInterface) nethttp.Handler {
	mux := nethttp.NewServeMux()
	mux.HandleFunc("/", func(w nethttp.ResponseWriter, r *nethttp.Request) {
		writeProblem(w, r, newProblem(r.Context(), NotFound, "No route matches this method and path.", nil))
	})
	if o.DocsEnabled {
		mux.HandleFunc("GET /api/openapi.json", serveSpec)
		mux.HandleFunc("GET /api/docs", serveDocs)
	}

	strict := NewStrictHandlerWithOptions(ssi, nil, StrictHTTPServerOptions{
		RequestErrorHandlerFunc: func(w nethttp.ResponseWriter, r *nethttp.Request, err error) {
			writeProblem(w, r, newProblem(r.Context(), MalformedRequest, err.Error(), nil))
		},
		ResponseErrorHandlerFunc: func(w nethttp.ResponseWriter, r *nethttp.Request, err error) {
			internalError(w, r, o.Logger, err.Error(), nil)
		},
	})
	HandlerWithOptions(strict, StdHTTPServerOptions{
		BaseURL:    "/api",
		BaseRouter: mux,
		// Runs before the body is read, so malformed bodies count against the limit too.
		Middlewares: []MiddlewareFunc{
			authenticate(newServer(o), o.Logger),
			limitClientErrors(newIPLimiter(clientErrorRate, clientErrorBurst)),
		},
		ErrorHandlerFunc: func(w nethttp.ResponseWriter, r *nethttp.Request, err error) {
			writeProblem(w, r, newProblem(r.Context(), MalformedRequest, err.Error(), nil))
		},
	})
	// Refuses POST, PATCH and DELETE from another origin (door 6); requests with neither
	// Sec-Fetch-Site nor Origin, which browsers always send, pass.
	cop := nethttp.NewCrossOriginProtection()
	cop.SetDenyHandler(nethttp.HandlerFunc(func(w nethttp.ResponseWriter, r *nethttp.Request) {
		writeProblem(w, r, newProblem(r.Context(), CrossOriginRequest, "", nil))
	}))
	return requestIDHeader(recoverPanics(o.Logger, cop.Handler(mux)))
}

// requestIDHeader exposes the request_id (the trace id) to the browser, which sends it
// back with the client errors of the page (ADR-0015).
func requestIDHeader(next nethttp.Handler) nethttp.Handler {
	return nethttp.HandlerFunc(func(w nethttp.ResponseWriter, r *nethttp.Request) {
		w.Header().Set("X-Request-Id", trace.SpanContextFromContext(r.Context()).TraceID().String())
		next.ServeHTTP(w, r)
	})
}

func recoverPanics(logger *slog.Logger, next nethttp.Handler) nethttp.Handler {
	return nethttp.HandlerFunc(func(w nethttp.ResponseWriter, r *nethttp.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				internalError(w, r, logger, fmt.Sprint(rec), debug.Stack())
			}
		}()
		next.ServeHTTP(w, r)
	})
}

// internalError logs the real error and answers the generic 500.
func internalError(w nethttp.ResponseWriter, r *nethttp.Request, logger *slog.Logger, cause string, stack []byte) {
	args := []any{"error", cause}
	if stack != nil {
		args = append(args, "stack", string(stack))
	}
	logger.ErrorContext(r.Context(), "unexpected error", args...)
	writeProblem(w, r, newProblem(r.Context(), InternalError, internalErrorDetail, nil))
}
