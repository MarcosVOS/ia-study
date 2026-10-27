#!/usr/bin/env bash
# Fails when the code generated from openapi.yaml (ADR-0010) or by sqlc from the
# queries and migrations (ADR-0009) is stale. Generates into a temporary directory, or
# lets sqlc diff, and compares; the working tree is not touched.
set -euo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT

# Same configuration, writing into $tmp (oapi-codegen ignores -o when the config sets output).
sed "s|^output: .*|output: $tmp/api.gen.go|" "$ROOT/api/internal/adapters/in/http/oapi-codegen.yaml" >"$tmp/oapi-codegen.yaml"
go -C "$ROOT/api" tool oapi-codegen -config "$tmp/oapi-codegen.yaml" "$ROOT/openapi.yaml"
(cd "$ROOT/web" && npx --no-install openapi-typescript "$ROOT/openapi.yaml" -o "$tmp/schema.d.ts" >/dev/null)

stale=()
cmp -s "$tmp/api.gen.go" "$ROOT/api/internal/adapters/in/http/api.gen.go" || stale+=("api/internal/adapters/in/http/api.gen.go")
cmp -s "$tmp/schema.d.ts" "$ROOT/web/src/lib/api/schema.d.ts" || stale+=("web/src/lib/api/schema.d.ts")
go -C "$ROOT/api" tool sqlc diff -f sqlc.yaml >/dev/null || stale+=("api/internal/adapters/out/postgres/db")
if [ ${#stale[@]} -gt 0 ]; then
	echo "Generated code is stale; run 'make generate':" >&2
	printf '  %s\n' "${stale[@]}" >&2
	exit 1
fi
echo "Generated code is up to date."
