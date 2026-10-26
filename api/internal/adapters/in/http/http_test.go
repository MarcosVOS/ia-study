package http

import (
	"log/slog"
	nethttp "net/http"
	"net/http/httptest"
	"testing"
)

func TestPublicHandlerHasNoHealthRoutes(t *testing.T) {
	h := NewPublicHandler(Options{Logger: slog.New(slog.DiscardHandler)})
	for _, path := range []string{"/healthz", "/readyz"} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(nethttp.MethodGet, path, nil))
		if rec.Code != nethttp.StatusNotFound {
			t.Errorf("GET %s on the public handler: %d, want 404", path, rec.Code)
		}
	}
}
