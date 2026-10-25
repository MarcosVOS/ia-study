package redact

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"strings"
	"testing"
)

var sensitiveKeys = []string{"password", "session_id", "reset_link", "pdf_text", "ai_prompt", "ai_response"}

func logLine(t *testing.T, log func(*slog.Logger)) (string, map[string]any) {
	t.Helper()
	var buf bytes.Buffer
	log(slog.New(NewHandler(slog.NewJSONHandler(&buf, nil))))
	line := buf.String()
	var m map[string]any
	if err := json.Unmarshal([]byte(line), &m); err != nil {
		t.Fatalf("not JSON: %q: %v", line, err)
	}
	return line, m
}

func TestLogRedactsSensitiveKeys(t *testing.T) {
	if len(sensitiveKeys) != 6 {
		t.Fatalf("sensitive set changed: %d", len(sensitiveKeys))
	}
	for _, key := range sensitiveKeys {
		secret := "secret-value-of-" + key
		line, m := logLine(t, func(l *slog.Logger) {
			l.Info("top", key, secret)
		})
		if m[key] != Redacted || strings.Contains(line, secret) {
			t.Errorf("top level %s: %s", key, line)
		}
		line, m = logLine(t, func(l *slog.Logger) {
			l.Info("group", slog.Group("user", key, secret))
		})
		g, _ := m["user"].(map[string]any)
		if g[key] != Redacted || strings.Contains(line, secret) {
			t.Errorf("inside a group %s: %s", key, line)
		}
		line, m = logLine(t, func(l *slog.Logger) {
			l.With(key, secret).Info("with")
		})
		if m[key] != Redacted || strings.Contains(line, secret) {
			t.Errorf("logger.With %s: %s", key, line)
		}
	}
}

func TestLogMasksEmail(t *testing.T) {
	line, m := logLine(t, func(l *slog.Logger) { l.Info("login", "email", "ana@example.com") })
	if m["email"] != "a***@example.com" || strings.Contains(line, "ana") {
		t.Fatalf("got %s", line)
	}
}

func TestLogEmailWithoutAt(t *testing.T) {
	_, m := logLine(t, func(l *slog.Logger) { l.Info("login", "email", "not-an-email") })
	if m["email"] != Redacted {
		t.Fatalf("got %v", m["email"])
	}
}

func TestLogKeepsOtherAttributes(t *testing.T) {
	_, m := logLine(t, func(l *slog.Logger) { l.Info("ok", "route", "/things", "status", 200) })
	if m["route"] != "/things" || m["status"] != float64(200) {
		t.Fatalf("got %v", m)
	}
}
