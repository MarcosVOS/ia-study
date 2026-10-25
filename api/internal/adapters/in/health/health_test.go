package health

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func ok(context.Context) error   { return nil }
func fail(context.Context) error { return errors.New("unreachable") }
func hang(context.Context) error { select {} }

type body struct {
	Status string            `json:"status"`
	Checks map[string]string `json:"checks"`
}

func get(t *testing.T, h http.Handler, path string) (int, body) {
	t.Helper()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
	var b body
	if err := json.Unmarshal(rec.Body.Bytes(), &b); err != nil {
		t.Fatalf("%s: body %q is not JSON: %v", path, rec.Body.String(), err)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
		t.Errorf("%s: Content-Type %q, want application/json", path, ct)
	}
	return rec.Code, b
}

func TestHealthz(t *testing.T) {
	code, b := get(t, NewHandler(Checks{"postgres": fail, "storage": fail}), "/healthz")
	if code != http.StatusOK || b.Status != "ok" || b.Checks != nil {
		t.Fatalf("got %d %+v, want 200 {\"status\":\"ok\"}", code, b)
	}
}

func TestReadyzAllOK(t *testing.T) {
	code, b := get(t, NewHandler(Checks{"postgres": ok, "storage": ok}), "/readyz")
	if code != http.StatusOK || b.Status != "ok" || b.Checks["postgres"] != "ok" || b.Checks["storage"] != "ok" {
		t.Fatalf("got %d %+v", code, b)
	}
}

func TestReadyzPostgresDown(t *testing.T) {
	code, b := get(t, NewHandler(Checks{"postgres": fail, "storage": ok}), "/readyz")
	if code != http.StatusServiceUnavailable || b.Status != "unavailable" ||
		b.Checks["postgres"] != "down" || b.Checks["storage"] != "ok" {
		t.Fatalf("got %d %+v", code, b)
	}
}

func TestReadyzStorageDown(t *testing.T) {
	code, b := get(t, NewHandler(Checks{"postgres": ok, "storage": fail}), "/readyz")
	if code != http.StatusServiceUnavailable || b.Status != "unavailable" ||
		b.Checks["storage"] != "down" || b.Checks["postgres"] != "ok" {
		t.Fatalf("got %d %+v", code, b)
	}
}

func TestReadyzBoundedWhenCheckerHangs(t *testing.T) {
	start := time.Now()
	code, b := get(t, NewHandler(Checks{"postgres": hang, "storage": ok}), "/readyz")
	elapsed := time.Since(start)
	if elapsed >= 3*time.Second {
		t.Fatalf("readyz took %v, want < 3s", elapsed)
	}
	if code != http.StatusServiceUnavailable || b.Checks["postgres"] != "down" || b.Checks["storage"] != "ok" {
		t.Fatalf("got %d %+v", code, b)
	}
}
