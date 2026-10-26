// Package redact is the one place that applies the sensitive-data rule of ADR-0015 to
// logs and spans: passwords, login session ids, recovery links, PDF text and AI content
// never leave the process, and emails leave masked.
package redact

import (
	"context"
	"log/slog"
	"strings"

	"go.opentelemetry.io/otel/attribute"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
)

// Redacted replaces the value of a sensitive attribute.
const Redacted = "[REDACTED]"

var sensitive = map[string]bool{
	"password":    true,
	"session_id":  true,
	"reset_link":  true,
	"pdf_text":    true,
	"ai_prompt":   true,
	"ai_response": true,
}

const emailKey = "email"

// value returns the replacement for the value of key, and whether key is covered.
func value(key, v string) (string, bool) {
	switch {
	case sensitive[key]:
		return Redacted, true
	case key == emailKey:
		return Email(v), true
	}
	return v, false
}

// Email masks an address as its first character, "***@" and its domain.
func Email(v string) string {
	at := strings.LastIndexByte(v, '@')
	if at <= 0 || at == len(v)-1 {
		return Redacted
	}
	first := []rune(v[:at])[0]
	return string(first) + "***@" + v[at+1:]
}

// Attr applies the rule to a log attribute, recursing into groups.
func Attr(a slog.Attr) slog.Attr {
	a.Value = a.Value.Resolve()
	if a.Value.Kind() == slog.KindGroup {
		attrs := a.Value.Group()
		out := make([]slog.Attr, len(attrs))
		for i, g := range attrs {
			out[i] = Attr(g)
		}
		return slog.Attr{Key: a.Key, Value: slog.GroupValue(out...)}
	}
	if v, ok := value(a.Key, a.Value.String()); ok {
		return slog.String(a.Key, v)
	}
	return a
}

// KeyValue applies the rule to a span attribute.
func KeyValue(kv attribute.KeyValue) attribute.KeyValue {
	if v, ok := value(string(kv.Key), kv.Value.String()); ok {
		return attribute.String(string(kv.Key), v)
	}
	return kv
}

// NewHandler wraps a slog handler so every attribute passes the rule.
func NewHandler(next slog.Handler) slog.Handler { return handler{next} }

type handler struct{ next slog.Handler }

func (h handler) Enabled(ctx context.Context, l slog.Level) bool { return h.next.Enabled(ctx, l) }

func (h handler) Handle(ctx context.Context, r slog.Record) error {
	out := slog.NewRecord(r.Time, r.Level, r.Message, r.PC)
	r.Attrs(func(a slog.Attr) bool {
		out.AddAttrs(Attr(a))
		return true
	})
	return h.next.Handle(ctx, out)
}

func (h handler) WithAttrs(attrs []slog.Attr) slog.Handler {
	out := make([]slog.Attr, len(attrs))
	for i, a := range attrs {
		out[i] = Attr(a)
	}
	return handler{h.next.WithAttrs(out)}
}

func (h handler) WithGroup(name string) slog.Handler { return handler{h.next.WithGroup(name)} }

// NewSpanExporter wraps a span exporter so every exported attribute passes the rule.
func NewSpanExporter(next sdktrace.SpanExporter) sdktrace.SpanExporter { return spanExporter{next} }

type spanExporter struct{ next sdktrace.SpanExporter }

func (e spanExporter) ExportSpans(ctx context.Context, spans []sdktrace.ReadOnlySpan) error {
	out := make([]sdktrace.ReadOnlySpan, len(spans))
	for i, s := range spans {
		out[i] = redactedSpan{s}
	}
	return e.next.ExportSpans(ctx, out)
}

func (e spanExporter) Shutdown(ctx context.Context) error { return e.next.Shutdown(ctx) }

type redactedSpan struct{ sdktrace.ReadOnlySpan }

func (s redactedSpan) Attributes() []attribute.KeyValue {
	attrs := s.ReadOnlySpan.Attributes()
	out := make([]attribute.KeyValue, len(attrs))
	for i, kv := range attrs {
		out[i] = KeyValue(kv)
	}
	return out
}
