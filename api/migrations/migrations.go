// Package migrations holds the goose SQL migrations (ADR-0003). make migrate applies
// them from this directory; tests apply them from FS.
package migrations

import "embed"

// FS holds every migration file.
//
//go:embed *.sql
var FS embed.FS
