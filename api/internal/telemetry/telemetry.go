// Package telemetry sets up traces, metrics and logs (ADR-0015). The trace id of a
// request is its request_id. Signals leave the process by OTLP only while an endpoint
// is configured; the JSON log on stdout is always written.
package telemetry

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"go.opentelemetry.io/contrib/bridges/otelslog"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/exporters/otlp/otlplog/otlploghttp"
	"go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetrichttp"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	"go.opentelemetry.io/otel/metric"
	"go.opentelemetry.io/otel/propagation"
	sdklog "go.opentelemetry.io/otel/sdk/log"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.40.0"

	"github.com/MarcosVOS/ia-study/api/internal/redact"
)

// shutdownTimeout bounds the flush of pending telemetry when the process stops.
const shutdownTimeout = 5 * time.Second

// Options configures the telemetry of one process.
type Options struct {
	Service  string    // service.name: "api" or "worker"
	Endpoint string    // OTEL_EXPORTER_OTLP_ENDPOINT; empty disables OTLP export
	Stdout   io.Writer // where the JSON log goes

	// Tests replace the exporters with in-memory ones.
	SpanExporter sdktrace.SpanExporter
	MetricReader sdkmetric.Reader
}

// Telemetry holds the providers of one process.
type Telemetry struct {
	logger  *slog.Logger
	tracers *sdktrace.TracerProvider
	meters  *sdkmetric.MeterProvider
	logs    *sdklog.LoggerProvider // nil without an endpoint

	// The OTLP exporters; all nil without an endpoint.
	otlpSpans   sdktrace.SpanExporter
	otlpMetrics sdkmetric.Exporter
	otlpLogs    sdklog.Exporter
}

// New builds the providers and registers them as the global ones.
func New(ctx context.Context, o Options) (*Telemetry, error) {
	endpoint := strings.TrimRight(strings.TrimSpace(o.Endpoint), "/")
	res := resource.NewSchemaless(semconv.ServiceName(o.Service))
	t := &Telemetry{}

	traceOpts := []sdktrace.TracerProviderOption{sdktrace.WithResource(res)}
	metricOpts := []sdkmetric.Option{sdkmetric.WithResource(res)}
	if o.SpanExporter != nil {
		traceOpts = append(traceOpts, sdktrace.WithSyncer(redact.NewSpanExporter(o.SpanExporter)))
	}
	if o.MetricReader != nil {
		metricOpts = append(metricOpts, sdkmetric.WithReader(o.MetricReader))
	}
	handlers := []slog.Handler{slog.NewJSONHandler(o.Stdout, nil)}

	if endpoint != "" {
		var err error
		if t.otlpSpans, err = otlptracehttp.New(ctx, otlptracehttp.WithEndpointURL(endpoint+"/v1/traces")); err != nil {
			return nil, err
		}
		if t.otlpMetrics, err = otlpmetrichttp.New(ctx, otlpmetrichttp.WithEndpointURL(endpoint+"/v1/metrics")); err != nil {
			return nil, err
		}
		if t.otlpLogs, err = otlploghttp.New(ctx, otlploghttp.WithEndpointURL(endpoint+"/v1/logs")); err != nil {
			return nil, err
		}
		traceOpts = append(traceOpts, sdktrace.WithBatcher(redact.NewSpanExporter(t.otlpSpans)))
		metricOpts = append(metricOpts, sdkmetric.WithReader(sdkmetric.NewPeriodicReader(t.otlpMetrics)))
		t.logs = sdklog.NewLoggerProvider(sdklog.WithResource(res), sdklog.WithProcessor(sdklog.NewBatchProcessor(t.otlpLogs)))
		handlers = append(handlers, otelslog.NewHandler(o.Service, otelslog.WithLoggerProvider(t.logs)))
	}

	t.tracers = sdktrace.NewTracerProvider(traceOpts...)
	t.meters = sdkmetric.NewMeterProvider(metricOpts...)
	t.logger = slog.New(redact.NewHandler(requestIDHandler{fanout(handlers)}))
	otel.SetTracerProvider(t.tracers)
	otel.SetMeterProvider(t.meters)
	otel.SetTextMapPropagator(propagation.TraceContext{})
	return t, nil
}

// Logger returns the process logger: JSON on stdout, and OTLP while exporting.
func (t *Telemetry) Logger() *slog.Logger { return t.logger }

// Meters returns the process meter provider. It is the same one installed globally; a
// caller that takes it from here measures into this process's readers even when another
// provider was installed first, which is what a test binary does (ADR-0015).
func (t *Telemetry) Meters() metric.MeterProvider { return t.meters }

// Exporting reports whether OTLP exporters were created.
func (t *Telemetry) Exporting() bool { return t.otlpSpans != nil }

// Shutdown flushes pending telemetry, for at most 5 s.
func (t *Telemetry) Shutdown() error {
	ctx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()
	errs := []error{t.tracers.Shutdown(ctx), t.meters.Shutdown(ctx)}
	if t.logs != nil {
		errs = append(errs, t.logs.Shutdown(ctx))
	}
	return errors.Join(errs...)
}

// Middleware traces, measures and logs every request that reaches next.
func (t *Telemetry) Middleware(next http.Handler) http.Handler {
	return otelhttp.NewHandler(t.accessLog(next), "http",
		otelhttp.WithTracerProvider(t.tracers), otelhttp.WithMeterProvider(t.meters))
}

// accessLog writes one line per request. It runs inside otelhttp, so the request
// context carries the span, and after next the ServeMux has set the route pattern.
func (t *Telemetry) accessLog(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		sw := &statusWriter{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(sw, r)
		t.logger.InfoContext(r.Context(), "http request",
			"method", r.Method,
			"route", route(r.Pattern),
			"status", sw.status,
			"duration_ms", float64(time.Since(start).Microseconds())/1000,
		)
	})
}

// route drops the method from a ServeMux pattern: "GET /things/{id}" -> "/things/{id}".
func route(pattern string) string {
	if i := strings.IndexByte(pattern, '/'); i >= 0 {
		return pattern[i:]
	}
	return ""
}

type statusWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusWriter) WriteHeader(code int) {
	w.status = code
	w.ResponseWriter.WriteHeader(code)
}

func (w *statusWriter) Unwrap() http.ResponseWriter { return w.ResponseWriter }
