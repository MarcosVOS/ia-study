#!/usr/bin/env bash
# Live proofs on GitHub for the CI (.specs/features/ci-image/checks.md). They act on the
# remote repository: each throwaway test pushes a branch, opens a draft pull request to
# main, waits for its checks, then closes it and deletes the branch. Run only with the
# go-ahead of the repository owner.
# Usage: tests/ci/live_test.sh <test> [arg]
#   LIVE_BASE: the ref throwaway branches start from (default origin/main); before the
#   workflows reach main, use the feature branch.
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
cd "$ROOT"

fail() { echo "FAIL: $*" >&2; exit 1; }
pass() { echo "PASS: $1"; }

JOBS=('Contrato' 'Código gerado' 'Go' 'Vulnerabilidades Go' 'Testes Go' 'Migrations' 'Front-end' 'Imagem' 'Título do PR')
REQUIRED=('Código gerado' 'Go' 'Vulnerabilidades Go' 'Testes Go' 'Migrations' 'Front-end' 'Imagem' 'Título do PR')

# wait_checks <pr>: waits until every check of the pull request finished (up to 30 min)
# and prints them as JSON: [{name, bucket}], bucket one of pass, fail, skipping, cancel.
wait_checks() {
	local i out
	for ((i = 0; i < 180; i++)); do
		out="$(gh pr checks "$1" --json name,bucket,link 2>/dev/null || true)"
		if [ -n "$out" ] && [ "$(echo "$out" | jq '[.[] | select(.bucket == "pending")] | length')" = 0 ] &&
			[ "$(echo "$out" | jq 'length')" -gt 1 ]; then
			echo "$out"
			return 0
		fi
		sleep 10
	done
	fail "checks of PR $1 did not finish in 30 minutes"
}

# wait_check <pr> <name>: waits until that one check finished (up to 30 min) and prints
# its bucket; the rest of the checks keep running.
wait_check() {
	local i out b
	for ((i = 0; i < 360; i++)); do
		out="$(gh pr checks "$1" --json name,bucket,link 2>/dev/null || true)"
		b="$(echo "${out:-[]}" | jq -r --arg n "$2" '[.[] | select(.name == $n)][0].bucket // "missing"')"
		if [ "$b" != missing ] && [ "$b" != pending ]; then
			echo "$out"
			return 0
		fi
		sleep 5
	done
	fail "check '$2' of PR $1 did not finish in 30 minutes"
}

# bounded <seconds> <command...>: runs the command and kills it after the limit, so a
# stalled connection fails the proof instead of hanging it.
bounded() {
	local limit="$1"; shift
	"$@" &
	local pid=$! i
	for ((i = 0; i < limit; i++)); do
		kill -0 "$pid" 2>/dev/null || { wait "$pid"; return; }
		sleep 1
	done
	kill "$pid" 2>/dev/null || true
	echo "timed out after ${limit}s: $*" >&2
	return 124
}

bucket() { echo "$1" | jq -r --arg n "$2" '[.[] | select(.name == $n)][0].bucket // "missing"'; }

PR=""
BRANCH=""
WT=""
cleanup() {
	[ -n "$PR" ] && gh pr close "$PR" --delete-branch >/dev/null 2>&1 || true
	[ -n "$BRANCH" ] && git push -q origin --delete "$BRANCH" >/dev/null 2>&1 || true
	[ -n "$WT" ] && git worktree remove --force "$WT" >/dev/null 2>&1 || true
	[ -n "$BRANCH" ] && git branch -D "$BRANCH" >/dev/null 2>&1 || true
}
trap cleanup EXIT

# throwaway_pr <name> <title> <change function>: opens a draft pull request to main from
# a branch of LIVE_BASE changed by the function (run inside the worktree); sets PR.
throwaway_pr() {
	BRANCH="throwaway/$1-$$"
	WT="$(mktemp -d)/wt"
	git fetch -q origin
	git worktree add -q -b "$BRANCH" "$WT" "${LIVE_BASE:-origin/main}"
	(cd "$WT" && "$3" && git add -A && git commit -q -m "test: throwaway $1")
	bounded 120 git push -q -u origin "$BRANCH" || fail "git push of $BRANCH"
	PR="$(gh pr create --draft --base main --head "$BRANCH" --title "$2" --body "Throwaway pull request of tests/ci/live_test.sh $1; closed automatically." |
		sed -E 's|.*/pull/([0-9]+)$|\1|')"
	[ -n "$PR" ] || fail "could not open the pull request"
}

change_docs() { printf '\n' >>docs/to-do.md; }
change_domain_import() {
	printf 'package domain\n\nimport "github.com/MarcosVOS/ia-study/api/internal/adapters/out/postgres"\n\nvar _ = postgres.NewPool\n' >api/internal/domain/zz_layer.go
}

test_feature_pr_checks_green() {
	local pr checks name
	pr="$(gh pr list --head feature/ci-image --state open --json number -q '.[0].number')"
	[ -n "$pr" ] || fail "no open pull request from feature/ci-image"
	checks="$(wait_checks "$pr")"
	for name in "${JOBS[@]}"; do
		[ "$(bucket "$checks" "$name")" = pass ] || fail "'$name' is $(bucket "$checks" "$name") on PR $pr"
	done
}

test_docs_only_pr_skips() {
	throwaway_pr docs-only "docs: throwaway docs-only change" change_docs
	local checks name
	checks="$(wait_checks "$PR")"
	[ "$(bucket "$checks" 'Título do PR')" = pass ] || fail "'Título do PR' is $(bucket "$checks" 'Título do PR')"
	for name in "${JOBS[@]}"; do
		[ "$name" = 'Título do PR' ] && continue
		[ "$(bucket "$checks" "$name")" = skipping ] || fail "'$name' is $(bucket "$checks" "$name"), want skipping"
	done
	[ "$(echo "$checks" | jq '[.[] | select(.bucket == "fail" or .bucket == "pending")] | length')" = 0 ] || fail "a check failed or is pending: $checks"
}

test_domain_import_fails() {
	throwaway_pr domain-import "test: throwaway domain import of an adapter" change_domain_import
	local checks link job
	checks="$(wait_check "$PR" Go)"
	[ "$(bucket "$checks" Go)" = fail ] || fail "'Go' is $(bucket "$checks" Go), want fail"
	link="$(echo "$checks" | jq -r '[.[] | select(.name == "Go")][0].link')"
	job="$(echo "$link" | sed -E 's|.*/job/([0-9]+).*|\1|')"
	# The job's own log is readable once the job ends, while the run's other jobs go on.
	bounded 120 gh api "repos/$(gh repo view --json nameWithOwner -q .nameWithOwner)/actions/jobs/$job/logs" \
		--allow-escape-sequences >"$WT.log" || fail "could not download the Go job log"
	grep -q depguard "$WT.log" || fail "the failed Go job log does not name depguard"
}

test_bad_title_fails() {
	throwaway_pr bad-title "Update stuff" change_docs
	local checks
	checks="$(wait_check "$PR" 'Título do PR')"
	[ "$(bucket "$checks" 'Título do PR')" = fail ] || fail "'Título do PR' is $(bucket "$checks" 'Título do PR'), want fail"
}

# C14 on the GitHub Free plan: a private repository has no branch protection, so only the
# merge settings are enforced (user decision; test_main_protected waits for Pro or public).
test_repo_merge_settings() {
	local repo
	repo="$(gh repo view --json nameWithOwner -q .nameWithOwner)"
	[ "$(gh api "repos/$repo" | jq -c '[.allow_merge_commit, .allow_squash_merge, .allow_rebase_merge, .delete_branch_on_merge]')" = '[true,false,false,true]' ] ||
		fail "merge settings are $(gh api "repos/$repo" | jq -c '[.allow_merge_commit, .allow_squash_merge, .allow_rebase_merge, .delete_branch_on_merge]'), want merge commit only and delete on merge"
}

test_main_protected() {
	local repo p want got
	repo="$(gh repo view --json nameWithOwner -q .nameWithOwner)"
	p="$(gh api "repos/$repo/branches/main/protection")"
	want="$(printf '%s\n' "${REQUIRED[@]}" | jq -R . | jq -sc 'sort')"
	got="$(echo "$p" | jq -c '.required_status_checks.contexts | sort')"
	[ "$got" = "$want" ] || fail "required checks are $got, want $want"
	[ "$(echo "$p" | jq '.required_status_checks.strict')" = false ] || fail "strict is on: every merge would need an up-to-date branch"
	[ "$(echo "$p" | jq '.enforce_admins.enabled')" = true ] || fail "admins are not included"
	[ "$(echo "$p" | jq '.allow_force_pushes.enabled')" = false ] || fail "force pushes are allowed"
	[ "$(echo "$p" | jq '.allow_deletions.enabled')" = false ] || fail "deletion is allowed"
	[ "$(gh api "repos/$repo" | jq -c '[.allow_merge_commit, .allow_squash_merge, .allow_rebase_merge, .delete_branch_on_merge]')" = '[true,false,false,true]' ] ||
		fail "merge settings are $(gh api "repos/$repo" | jq -c '[.allow_merge_commit, .allow_squash_merge, .allow_rebase_merge, .delete_branch_on_merge]'), want merge commit only and delete on merge"
}

test_release_created_by_workflow() {
	local tag="${ARG:?usage: $0 release_created_by_workflow <tag>}" release body
	release="$(gh release view "$tag" --json author,body)" || fail "no Release for $tag"
	[ "$(echo "$release" | jq -r .author.login)" = github-actions ] || [ "$(echo "$release" | jq -r .author.login)" = 'github-actions[bot]' ] ||
		fail "the Release of $tag was created by $(echo "$release" | jq -r .author.login), not the workflow"
	git fetch -q --force origin "refs/tags/$tag:refs/tags/$tag"
	body="$(git tag -l --format='%(contents:body)' "$tag" | head -1)"
	[ "$(echo "$release" | jq -r .body | head -1)" = "$body" ] || fail "the notes do not open with the tag body '$body'"
}

# claude_activity <pr>: waits up to 30 min for a comment or review by the Claude app on
# the pull request and prints the latest body.
claude_activity() {
	local repo i body
	repo="$(gh repo view --json nameWithOwner -q .nameWithOwner)"
	for ((i = 0; i < 180; i++)); do
		body="$( {
			gh api "repos/$repo/issues/$1/comments" --jq '.[] | select(.user.login == "claude[bot]") | .created_at + " " + (.body | @json)'
			gh api "repos/$repo/pulls/$1/reviews" --jq '.[] | select(.user.login == "claude[bot]") | .submitted_at + " " + (.body | @json)'
			gh api "repos/$repo/pulls/$1/comments" --jq '.[] | select(.user.login == "claude[bot]") | .created_at + " " + (.body | @json)'
		} | sort | tail -1 | cut -d' ' -f2- )"
		[ -n "$body" ] && { echo "$body" | jq -r .; return 0; }
		sleep 10
	done
	return 1
}

test_claude_review_posted() {
	local pr="${ARG:?usage: $0 claude_review_posted <pr>}"
	claude_activity "$pr" >/dev/null || fail "no comment or review by claude[bot] on PR $pr after 30 minutes"
}

test_claude_mention_answers() {
	local pr="${ARG:?usage: $0 claude_mention_answers <pr>}" before
	before="$(gh api "repos/$(gh repo view --json nameWithOwner -q .nameWithOwner)/issues/$pr/comments" --jq '[.[] | select(.user.login == "claude[bot]")] | length')"
	gh pr comment "$pr" --body "@claude resuma em uma frase o que este PR muda." >/dev/null
	local i n
	for ((i = 0; i < 180; i++)); do
		n="$(gh api "repos/$(gh repo view --json nameWithOwner -q .nameWithOwner)/issues/$pr/comments" --jq '[.[] | select(.user.login == "claude[bot]")] | length')"
		[ "$n" -gt "$before" ] && return 0
		sleep 10
	done
	fail "claude[bot] did not answer the @claude comment on PR $pr in 30 minutes"
}

name="${1:-}"
ARG="${2:-}"
[ -n "$name" ] && declare -F "test_$name" >/dev/null || {
	echo "usage: $0 <test> [arg]; tests:" >&2
	declare -F | awk '{print $3}' | grep '^test_' | sed 's/^test_/  /' >&2
	exit 2
}
"test_$name"
pass "$name"
