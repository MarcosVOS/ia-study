#!/usr/bin/env bash
# Fails when the pull request title is not a Conventional Commit header (ADR-0019): it
# becomes the merge commit message. The title comes from PR_TITLE, never from the
# command line, so a title is never run by the shell.
set -euo pipefail
re='^(feat|fix|refactor|docs|test|style|perf|build|ci|chore|revert)(\([a-z0-9-]+\))?!?: [^ ].*$'
if [[ "${PR_TITLE:-}" =~ $re ]]; then
	echo "PR title follows Conventional Commits."
	exit 0
fi
echo "PR title '${PR_TITLE:-}' does not follow Conventional Commits: <type>(<scope>): <description>," >&2
echo "with type one of feat, fix, refactor, docs, test, style, perf, build, ci, chore, revert." >&2
exit 1
