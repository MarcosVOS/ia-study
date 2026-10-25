// Package http is the public HTTP entry point of the api. Its routes come from the
// contract (ADR-0010) starting with item 0003.
package http

import nethttp "net/http"

// NewPublicHandler serves the public API on API_HTTP_ADDR. The health probes are
// never served here (ADR-0015).
func NewPublicHandler() nethttp.Handler {
	return nethttp.NewServeMux()
}
