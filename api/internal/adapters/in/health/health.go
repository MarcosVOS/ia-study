// Package health serves the liveness and readiness probes on the internal address
// (ADR-0015).
package health

import (
	"context"
	"encoding/json"
	"net/http"
	"time"
)

// checkTimeout bounds each readiness check, so /readyz answers within 3 s even when
// a dependency accepts the connection and never replies.
const checkTimeout = 2 * time.Second

// Checks maps a dependency name, as reported in /readyz, to its reachability check.
type Checks map[string]func(context.Context) error

// NewHandler serves GET /healthz and GET /readyz.
func NewHandler(checks Checks) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		write(w, http.StatusOK, map[string]any{"status": "ok"})
	})
	mux.HandleFunc("GET /readyz", func(w http.ResponseWriter, r *http.Request) {
		results := run(r.Context(), checks)
		status, code := "ok", http.StatusOK
		for _, v := range results {
			if v != "ok" {
				status, code = "unavailable", http.StatusServiceUnavailable
			}
		}
		write(w, code, map[string]any{"status": status, "checks": results})
	})
	return mux
}

func run(ctx context.Context, checks Checks) map[string]string {
	ctx, cancel := context.WithTimeout(ctx, checkTimeout)
	defer cancel()
	type result struct{ name, value string }
	done := make(chan result, len(checks))
	for name, check := range checks {
		go func() {
			v := "ok"
			if check(ctx) != nil {
				v = "down"
			}
			done <- result{name, v}
		}()
	}
	results := make(map[string]string, len(checks))
	for name := range checks {
		results[name] = "down"
	}
	for range checks {
		select {
		case r := <-done:
			results[r.name] = r.value
		case <-ctx.Done():
			return results
		}
	}
	return results
}

func write(w http.ResponseWriter, code int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(body)
}
