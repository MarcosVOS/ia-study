#!/usr/bin/env bash
# Fails when the code generated from openapi.yaml is stale (ADR-0010). Generates into a
# temporary directory and compares; the working tree is not touched.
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
if [ ${#stale[@]} -gt 0 ]; then
	echo "Generated code is stale; run 'make generate':" >&2
	printf '  %s\n' "${stale[@]}" >&2
	exit 1
fi
echo "Generated code is up to date."
