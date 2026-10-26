// Package http is the public HTTP entry point of the api. Its routes come from
// openapi.yaml (ADR-0010): api.gen.go is generated from it, and server implements the
// generated strict interface. Every error leaves as Problem Details (ADR-0013).
package http

import (
	"fmt"
	"log/slog"
	nethttp "net/http"
	"runtime/debug"

	"go.opentelemetry.io/otel/trace"
)

// Options configures the public handler.
type Options struct {
	Logger *slog.Logger
	// DocsEnabled serves /api/openapi.json and the Scalar page at /api/docs (DEV only).
	DocsEnabled bool
}

// NewPublicHandler serves the public API on API_HTTP_ADDR. The health probes are
// never served here (ADR-0015).
func NewPublicHandler(o Options) nethttp.Handler {
	return newPublicHandler(o, &server{logger: o.Logger})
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
		Middlewares: []MiddlewareFunc{limitClientErrors(newIPLimiter(clientErrorRate, clientErrorBurst))},
		ErrorHandlerFunc: func(w nethttp.ResponseWriter, r *nethttp.Request, err error) {
			writeProblem(w, r, newProblem(r.Context(), MalformedRequest, err.Error(), nil))
		},
	})
	return requestIDHeader(recoverPanics(o.Logger, mux))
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
