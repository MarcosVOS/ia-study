package http

import (
	nethttp "net/http"
)

// serveSpec serves the contract embedded in api.gen.go at generation (DEV only).
func serveSpec(w nethttp.ResponseWriter, r *nethttp.Request) {
	spec, err := decodeSpecCached()()
	if err != nil {
		writeProblem(w, r, newProblem(r.Context(), InternalError, internalErrorDetail, nil))
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write(spec)
}

// docsPage loads Scalar at a pinned version (ADR-0002) and points it at the contract.
const docsPage = `<!doctype html>
<html>
  <head>
    <title>IA Study API</title>
    <meta charset="utf-8" />
    <meta name="viewport" content="width=device-width, initial-scale=1" />
  </head>
  <body>
    <div id="app"></div>
    <script type="module">
      import { createApiReference } from 'https://cdn.jsdelivr.net/npm/@scalar/api-reference@1.76.0/esm.js'
      createApiReference('#app', { url: '/api/openapi.json' })
    </script>
  </body>
</html>
`

func serveDocs(w nethttp.ResponseWriter, _ *nethttp.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write([]byte(docsPage))
}
