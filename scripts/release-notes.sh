#!/usr/bin/env bash
# Prints the notes of the Release of an annotated tag (CLAUDE.md): the tag annotation's
# body, then the commits since the previous tag grouped by type (cliff.toml).
# Usage: scripts/release-notes.sh <tag>
set -euo pipefail
tag="${1:?usage: $0 <tag>}"
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"

[ "$(git cat-file -t "$tag")" = tag ] || { echo "$tag is not an annotated tag" >&2; exit 1; }
body="$(git tag -l --format='%(contents:body)' "$tag")"
[ -n "$body" ] || { echo "$tag has no annotation body: the opening sentence goes there" >&2; exit 1; }

range="$tag"
if prev="$(git describe --tags --abbrev=0 "$tag^" 2>/dev/null)"; then
	range="$prev..$tag"
fi
printf '%s\n' "$body"
npx --yes git-cliff@2.14.2 --config "$ROOT/cliff.toml" --strip all "$range"
