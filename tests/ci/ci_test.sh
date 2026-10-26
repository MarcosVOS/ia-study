#!/usr/bin/env bash
# Local proofs for the CI, the image and the release (.specs/features/ci-image/checks.md).
# Usage: tests/ci/ci_test.sh <test>
# Needs Docker, Go, Node.js 24, jq and python3 with PyYAML. The image and Compose tests
# start and stop the profile app of the DEV stack.
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
cd "$ROOT"

fail() { echo "FAIL: $*" >&2; exit 1; }
pass() { echo "PASS: $1"; }

GOLANGCI_IMAGE=golangci/golangci-lint:v2.15.0
ACTIONLINT_IMAGE=rhysd/actionlint:1.7.12
IMAGE=ia-study:dev
WF=.github/workflows

# wf <file> <python expression over w>: evaluates the expression over the parsed workflow
# and prints the result as JSON. YAML 1.1 reads the key "on" as true.
wf() {
	python3 - "$1" "$2" <<'PY'
import json, sys, yaml
w = yaml.safe_load(open(sys.argv[1]))
if True in w:
    w["on"] = w.pop(True)
print(json.dumps(eval(sys.argv[2], {"w": w})))
PY
}

job_by_name() { wf "$WF/ci.yml" "[k for k, j in w['jobs'].items() if j.get('name') == '$1'][0]" | tr -d '"'; }

# run_steps <file> <job key>: the run: lines of a job, in order.
run_steps() { wf "$1" "[s.get('run', '') for s in w['jobs']['$2']['steps']]"; }

# ---- S1: a pull request is checked ------------------------------------------

test_workflows_lint() {
	docker run --rm -v "$ROOT":/repo -w /repo "$ACTIONLINT_IMAGE" -no-color -oneline || fail "actionlint reported errors"
}

test_ci_job_names() {
	[ "$(wf "$WF/ci.yml" "sorted(w['on'].keys())")" = '["pull_request", "workflow_call"]' ] || fail "ci.yml triggers are not pull_request and workflow_call"
	[ "$(wf "$WF/ci.yml" "w['on']['pull_request']['branches']")" = '["main"]' ] || fail "pull_request is not limited to main"
	local name
	for name in 'Contrato' 'Código gerado' 'Go' 'Vulnerabilidades Go' 'Testes Go' 'Migrations' 'Front-end' 'Imagem' 'Título do PR'; do
		[ "$(wf "$WF/ci.yml" "sum(1 for j in w['jobs'].values() if j.get('name') == '$name')")" = 1 ] || fail "no single job named '$name'"
	done
}

test_ci_concurrency() {
	[ "$(wf "$WF/ci.yml" "w['concurrency']")" = '{"group": "ci-${{ github.event.pull_request.number || github.ref }}", "cancel-in-progress": true}' ] ||
		fail "ci.yml does not cancel superseded runs of the same pull request"
}

test_ci_path_filters() {
	local filters
	filters="$(wf "$WF/ci.yml" "__import__('yaml').safe_load([s for s in w['jobs']['changes']['steps'] if s.get('id') == 'filter'][0]['with']['filters'])")"
	check_filter() { # <filter> <paths...>
		local f="$1"; shift
		local want got
		want="$(printf '%s\n' "$@" '.github/workflows/**' | jq -R . | jq -sc 'sort')"
		got="$(echo "$filters" | jq -c --arg f "$f" '.[$f] | sort')"
		[ "$got" = "$want" ] || fail "filter $f is $got, want $want"
	}
	check_filter contract openapi.yaml redocly.yaml
	check_filter generated openapi.yaml 'api/**' 'web/**' scripts/check-generated.sh
	check_filter go 'api/**' openapi.yaml compose.yaml
	check_filter vuln 'api/**'
	check_filter migrations 'api/migrations/**' compose.yaml Makefile
	check_filter web 'web/**' openapi.yaml
	check_filter image 'api/**'
	check_if() { # <job name> <output>
		local job cond
		job="$(job_by_name "$1")"
		cond="$(wf "$WF/ci.yml" "w['jobs']['$job'].get('if', '')")"
		echo "$cond" | grep -qF "needs.changes.outputs.$2 == 'true'" || fail "'$1' if does not use outputs.$2: $cond"
		echo "$cond" | grep -qF "needs.changes.result != 'success'" || fail "'$1' does not run when the filter fails: $cond"
	}
	check_if 'Contrato' contract
	check_if 'Código gerado' generated
	check_if 'Go' go
	check_if 'Testes Go' go
	check_if 'Vulnerabilidades Go' vuln
	check_if 'Migrations' migrations
	check_if 'Front-end' web
	check_if 'Imagem' image
	[ "$(wf "$WF/ci.yml" "'needs' in w['jobs']['$(job_by_name 'Título do PR')']")" = false ] || fail "'Título do PR' depends on the path filter"
}

# golangci_on <dir>: runs the pinned golangci-lint with the repository's config on dir.
golangci_on() {
	docker run --rm -v "$1":/src -v ia-study-golangci-cache:/root/.cache -w /src "$GOLANGCI_IMAGE" golangci-lint run ./... 2>&1
}

test_depguard_layers() {
	golangci_on "$ROOT/api" >/tmp/ia-study-lint.log || { tail -20 /tmp/ia-study-lint.log >&2; fail "golangci-lint fails on the unchanged tree"; }
	local out
	TMP="$(mktemp -d)"
	trap 'rm -rf "$TMP"' EXIT
	local tmp="$TMP"
	for layer in domain app; do
		rm -rf "$tmp/api" && cp -R api "$tmp/api" && rm -rf "$tmp/api/.bin"
		# domain imports the postgres adapter; app imports the health adapter, the one
		# whose package and tests do not import app, so no import cycle stops the type
		# check before depguard runs.
		if [ "$layer" = domain ]; then
			printf 'package domain\n\nimport "github.com/MarcosVOS/ia-study/api/internal/adapters/out/postgres"\n\nvar _ = postgres.NewPool\n' >"$tmp/api/internal/domain/zz_layer.go"
		else
			printf 'package app\n\nimport "github.com/MarcosVOS/ia-study/api/internal/adapters/in/health"\n\nvar _ = health.NewHandler\n' >"$tmp/api/internal/app/zz_layer.go"
		fi
		if out="$(golangci_on "$tmp/api")"; then
			fail "golangci-lint exited 0 with $layer importing adapters"
		fi
		echo "$out" | grep -q 'depguard' || fail "$layer importing adapters: output does not name depguard: $out"
	done
}

test_golangci_config() {
	local f=api/.golangci.yml
	[ "$(wf "$f" "w['linters']['exclusions']['presets']")" = '["std-error-handling"]' ] || fail "exclusion presets are not std-error-handling only"
	[ "$(wf "$f" "w['linters']['settings']['errcheck']['exclude-functions']")" = '["(*github.com/MarcosVOS/ia-study/api/internal/telemetry.Telemetry).Shutdown"]' ] ||
		fail "errcheck excludes more or less than Telemetry.Shutdown"
	[ "$(wf "$f" "[w['issues']['max-issues-per-linter'], w['issues']['max-same-issues']]")" = '[0, 0]' ] || fail "lint output is capped"
}

test_pr_title_rule() {
	local t
	for t in 'feat: x' 'fix(api): x' 'feat!: x' 'ci: x' 'revert: x' 'refactor: x' 'docs: x' 'test: x' 'style: x' 'perf: x' 'build: x' 'chore: x'; do
		PR_TITLE="$t" scripts/check-pr-title.sh >/dev/null 2>&1 || fail "valid title rejected: '$t'"
	done
	for t in 'Feat: x' 'feat:x' 'feature: x' 'feat(API): x' 'feat: ' ''; do
		if PR_TITLE="$t" scripts/check-pr-title.sh >/dev/null 2>&1; then fail "invalid title accepted: '$t'"; fi
	done
	local marker
	marker="$(mktemp -u)"
	PR_TITLE="feat: \$(touch $marker)" scripts/check-pr-title.sh >/dev/null 2>&1 || true
	PR_TITLE="\$(touch $marker)" scripts/check-pr-title.sh >/dev/null 2>&1 || true
	[ ! -e "$marker" ] || { rm -f "$marker"; fail "a title was executed by the shell"; }
}

redocly() { npx --yes @redocly/cli@2.71.0 lint --config "$ROOT/redocly.yaml" "$1" >/tmp/ia-study-redocly.log 2>&1; }

test_contract_lint() {
	[ "$(wf "$WF/ci.yml" "[s.get('run','') for s in w['jobs']['$(job_by_name Contrato)']['steps'] if 'redocly' in s.get('run','')]")" = '["npx --yes @redocly/cli@2.71.0 lint openapi.yaml"]' ] ||
		fail "Contrato does not run the pinned Redocly lint"
	redocly openapi.yaml || { tail -20 /tmp/ia-study-redocly.log >&2; fail "lint fails on openapi.yaml"; }
	TMP="$(mktemp -d)"
	trap 'rm -rf "$TMP"' EXIT
	local tmp="$TMP"
	grep -v '^openapi: 3.0.3$' openapi.yaml >"$tmp/no-version.yaml"
	if redocly "$tmp/no-version.yaml"; then fail "lint passed without the openapi field"; fi
	sed 's|#/components/schemas/ClientError|#/components/schemas/Missing|' openapi.yaml >"$tmp/missing-ref.yaml"
	cmp -s openapi.yaml "$tmp/missing-ref.yaml" && fail "the missing-schema copy did not change the contract"
	if redocly "$tmp/missing-ref.yaml"; then fail "lint passed with a missing schema"; fi
}

test_contract_public_security() {
	[ "$(python3 -c "import yaml; print(yaml.safe_load(open('openapi.yaml'))['paths']['/client_errors']['post']['security'])")" = '[]' ] ||
		fail "POST /client_errors does not declare security: []"
	TMP="$(mktemp -d)"
	trap 'rm -rf "$TMP"' EXIT
	grep -v '^      security: \[\]$' openapi.yaml >"$TMP/no-security.yaml"
	if redocly "$TMP/no-security.yaml"; then fail "lint passed without security: []"; fi
	grep -q 'security-defined' /tmp/ia-study-redocly.log || fail "the failure does not name security-defined"
}

test_ci_job_commands() {
	run_steps "$WF/ci.yml" "$(job_by_name 'Código gerado')" | grep -qF '"make check-generated"' || fail "Código gerado does not run make check-generated"
	local go
	go="$(run_steps "$WF/ci.yml" "$(job_by_name Go)")"
	echo "$go" | grep -qF 'gofmt -l api' || fail "Go does not run gofmt -l"
	echo "$go" | grep -qF 'exit 1' || fail "Go does not fail on gofmt output"
	echo "$go" | grep -qF '"go -C api vet ./..."' || fail "Go does not run go vet"
	echo "$go" | grep -qF '"go -C api build ./cmd/api ./cmd/worker ./cmd/migrate"' || fail "Go does not build the three executables"
	[ "$(wf "$WF/ci.yml" "[s['with']['version'] for s in w['jobs']['go']['steps'] if s.get('uses','').startswith('golangci/golangci-lint-action@')]")" = '["v2.15.0"]' ] ||
		fail "Go does not run golangci-lint v2.15.0"
	run_steps "$WF/ci.yml" "$(job_by_name 'Testes Go')" | grep -qF '"go -C api test ./... -count=1"' || fail "Testes Go does not run go test"
	run_steps "$WF/ci.yml" "$(job_by_name 'Vulnerabilidades Go')" | grep -qF 'govulncheck@v1.9.0 ./...' || fail "Vulnerabilidades Go does not run govulncheck"
}

test_go_job_passes() {
	[ -z "$(gofmt -l api)" ] || fail "gofmt: $(gofmt -l api)"
	go -C api vet ./... || fail "go vet"
	golangci_on "$ROOT/api" >/tmp/ia-study-lint.log || { tail -20 /tmp/ia-study-lint.log >&2; fail "golangci-lint"; }
	go -C api build ./cmd/api ./cmd/worker ./cmd/migrate || fail "go build"
	go -C api run golang.org/x/vuln/cmd/govulncheck@v1.9.0 ./... >/tmp/ia-study-vuln.log 2>&1 || { tail -20 /tmp/ia-study-vuln.log >&2; fail "govulncheck"; }
}

test_migrations_job_steps() {
	[ "$(run_steps "$WF/ci.yml" "$(job_by_name Migrations)")" = '["", "", "cp .env.example .env", "docker compose up -d --wait postgres", "make migrate", "make migrate-down"]' ] ||
		fail "Migrations steps are $(run_steps "$WF/ci.yml" "$(job_by_name Migrations)")"
}

test_frontend_job_steps() {
	local job
	job="$(job_by_name Front-end)"
	[ "$(wf "$WF/ci.yml" "w['jobs']['$job']['defaults']['run']['working-directory']")" = '"web"' ] || fail "Front-end does not run in web/"
	[ "$(run_steps "$WF/ci.yml" "$job" | jq -c '[.[] | select(. != "")]')" = '["cp ../.env.example ../.env","npm ci","npm run check","npm run lint","npm test","npm run build"]' ] ||
		fail "Front-end steps are $(run_steps "$WF/ci.yml" "$job")"
}

test_web_lint() {
	npm --prefix web run lint >/tmp/ia-study-eslint.log 2>&1 || { tail -20 /tmp/ia-study-eslint.log >&2; fail "npm run lint fails on the tree"; }
	local f=web/src/lib/zz_lint_probe.ts
	trap 'rm -f "$ROOT/web/src/lib/zz_lint_probe.ts"' EXIT
	printf 'export function probe() {\n\tconst unused = 1;\n}\n' >"$f"
	if npm --prefix web run lint >/tmp/ia-study-eslint.log 2>&1; then fail "npm run lint passed with an unused variable"; fi
	grep -q 'no-unused-vars' /tmp/ia-study-eslint.log || fail "lint failure does not name no-unused-vars"
}

test_weekly_vulncheck() {
	[ "$(wf "$WF/weekly.yml" "list(w['on'].keys())")" = '["schedule"]' ] || fail "weekly.yml does not trigger only on schedule"
	wf "$WF/weekly.yml" "w['on']['schedule'][0]['cron']" | grep -qE '^"[0-9]+ [0-9]+ \* \* [0-6]"$' || fail "the cron is not weekly"
	[ "$(wf "$WF/weekly.yml" "[j['name'] for j in w['jobs'].values()]")" = '["Vulnerabilidades Go"]' ] || fail "weekly.yml runs more than Vulnerabilidades Go"
	run_steps "$WF/weekly.yml" vuln | grep -qF 'govulncheck@v1.9.0 ./...' || fail "the weekly job does not run govulncheck"
}

# ---- S2: the image runs the application -------------------------------------

load_env() {
	[ -f .env ] || cp .env.example .env
	set -a; . ./.env; set +a
}

app_down() { docker compose --profile app rm -sf migrate api worker >/dev/null 2>&1 || true; }

test_image_contents() {
	docker build -q -t "$IMAGE" api >/dev/null || fail "docker build api"
	local out
	out="$(docker run --rm --entrypoint sh "$IMAGE" -c 'for b in api worker migrate; do test -x /usr/local/bin/$b || echo "missing $b"; done; id -u; command -v curl')"
	echo "$out" | grep -q missing && fail "$out"
	[ "$(echo "$out" | sed -n 1p)" = 10001 ] || fail "user is $(echo "$out" | sed -n 1p), want 10001"
	echo "$out" | grep -q '/curl$' || fail "curl is missing"
	# The binaries are built with the toolchain go.mod requires (door 12), not an older Go.
	local want got cid
	want="$(awk '$1 == "toolchain" {print $2}' api/go.mod)"
	[ -n "$want" ] || fail "api/go.mod has no toolchain line"
	TMP="$(mktemp -d)"
	trap 'rm -rf "$TMP"' EXIT
	cid="$(docker create "$IMAGE")"
	docker cp -q "$cid:/usr/local/bin/api" "$TMP/api" >/dev/null && docker rm -f "$cid" >/dev/null
	got="$(go version "$TMP/api" | awk '{print $2}')"
	[ "$got" = "$want" ] || fail "the image's api was built with $got, want $want from api/go.mod"
}

test_app_profile_up() {
	load_env
	trap 'app_down' EXIT
	app_down
	docker compose up -d --wait >/dev/null 2>&1 || fail "dependencies did not start"
	docker compose exec -T postgres psql -U "$POSTGRES_USER" -d "$POSTGRES_DB" -qc 'DROP SCHEMA public CASCADE; CREATE SCHEMA public; DROP EXTENSION IF EXISTS unaccent' >/dev/null ||
		fail "could not empty the DEV database"
	docker compose --profile app up -d --build --wait >/tmp/ia-study-app.log 2>&1 || { tail -20 /tmp/ia-study-app.log >&2; fail "profile app did not come up"; }
	[ "$(docker inspect -f '{{.State.ExitCode}}' "$(docker compose --profile app ps -aq migrate)")" = 0 ] || fail "migrate did not exit 0"
	local files version
	files="$(ls api/migrations/*.sql | wc -l | tr -d ' ')"
	version="$(docker compose exec -T postgres psql -U "$POSTGRES_USER" -d "$POSTGRES_DB" -tAc 'SELECT max(version_id) FROM goose_db_version WHERE is_applied')"
	[ "$version" = "$files" ] || fail "goose version $version, want $files"
	local s
	for s in api worker; do
		[ "$(docker compose --profile app ps --format '{{.Health}}' "$s")" = healthy ] || fail "$s is not healthy"
	done
	[ "$(curl -s -o /dev/null -w '%{http_code}' 127.0.0.1:8081/readyz)" = 200 ] || fail "api /readyz is not 200"
	[ "$(curl -s -o /dev/null -w '%{http_code}' 127.0.0.1:8082/readyz)" = 200 ] || fail "worker /readyz is not 200"
}

test_app_profile_migrate_fails() {
	load_env
	trap 'app_down; rm -f "$ROOT/compose.override.yaml"' EXIT
	app_down
	docker compose up -d --wait >/dev/null 2>&1 || fail "dependencies did not start"
	cat >compose.override.yaml <<'EOF'
services:
  migrate:
    environment:
      DATABASE_URL: postgres://iastudy:iastudy@127.0.0.1:1/iastudy?sslmode=disable
EOF
	docker compose --profile app up -d --build >/tmp/ia-study-app.log 2>&1 || true
	sleep 3
	[ "$(docker inspect -f '{{.State.ExitCode}}' "$(docker compose --profile app ps -aq migrate)")" != 0 ] || fail "migrate exited 0 against an unreachable database"
	local s id
	for s in api worker; do
		id="$(docker compose --profile app ps -aq "$s")"
		[ -z "$id" ] || [ "$(docker inspect -f '{{.State.StartedAt}}' "$id")" = 0001-01-01T00:00:00Z ] || fail "$s started although migrate failed"
	done
}

test_image_job_no_push() {
	local job step
	job="$(job_by_name Imagem)"
	step="$(wf "$WF/ci.yml" "[s['with'] for s in w['jobs']['$job']['steps'] if s.get('uses','').startswith('docker/build-push-action@')]")"
	[ "$(echo "$step" | jq -c '.[0] | {context, push}')" = '{"context":"api","push":false}' ] || fail "Imagem build step is $step"
}

test_default_profile_unchanged() {
	[ "$(docker compose config --services | sort | tr '\n' ' ')" = 'mailpit postgres seaweedfs ' ] || fail "default services are $(docker compose config --services | tr '\n' ' ')"
}

# ---- S3: a tag publishes its Release ----------------------------------------

test_release_workflow_shape() {
	local f="$WF/release.yml"
	[ "$(wf "$f" "w['on']")" = '{"push": {"tags": ["v*"]}}' ] || fail "release.yml does not trigger on tags v* only"
	[ "$(wf "$f" "w['jobs']['ci']")" = '{"uses": "./.github/workflows/ci.yml", "with": {"all": true}}' ] || fail "release.yml does not call ci.yml with all: true"
	[ "$(wf "$f" "w['jobs']['release']['needs']")" = '"ci"' ] || fail "the release job does not need ci"
	run_steps "$f" release | grep -qE 'gh release create .*--verify-tag' || fail "the release job does not run gh release create --verify-tag"
	run_steps "$f" release | grep -qF 'scripts/release-notes.sh' || fail "the release job does not build the notes with scripts/release-notes.sh"
	# The called side: with all: true the filter is skipped and every output is true.
	[ "$(wf "$WF/ci.yml" "w['on']['workflow_call']['inputs']['all']['type']")" = '"boolean"' ] || fail "ci.yml has no boolean input all"
	[ "$(wf "$WF/ci.yml" "[s.get('if') for s in w['jobs']['changes']['steps'] if s.get('id') == 'filter']")" = '["${{ !inputs.all }}"]' ] ||
		fail "the path filter is not skipped when all is true"
	local out
	for out in contract generated go vuln migrations web image; do
		[ "$(wf "$WF/ci.yml" "w['jobs']['changes']['outputs']['$out']")" = "\"\${{ inputs.all || steps.filter.outputs.$out == 'true' }}\"" ] ||
			fail "output $out does not become true when all is true: $(wf "$WF/ci.yml" "w['jobs']['changes']['outputs']['$out']")"
	done
}

test_release_notes() {
	local notes
	TMP="$(mktemp -d)"
	trap 'rm -rf "$TMP"' EXIT
	local tmp="$TMP"
	git init -q "$tmp/r"
	(
		cd "$tmp/r"
		git commit -q --allow-empty -m "chore: start"
		git tag -a v9.0.0 -m "Release 9.0.0" -m "Primeira."
		for m in "feat(api): a1" "fix: b1" "build: c1" "test: d1" "docs: e1" "style: f1" "refactor: g1" "ci: h1" "chore: i1" "perf: k1" "revert: l1"; do
			git commit -q --allow-empty -m "$m"
		done
		git switch -q -c side && git commit -q --allow-empty -m "fix: j1" && git switch -q -
		git merge -q --no-ff side -m "Merge pull request #9 from x/side"
		git tag -a v9.1.0 -m "Release 9.1.0" -m "Frase de teste."
		"$ROOT/scripts/release-notes.sh" v9.1.0 2>/dev/null
	) >"$tmp/notes.md" || fail "release-notes.sh failed"
	notes="$tmp/notes.md"
	[ "$(sed -n 1p "$notes")" = 'Frase de teste.' ] || fail "notes do not open with the tag body: $(sed -n 1p "$notes")"
	grep -q 'Merge' "$notes" && fail "a merge commit is in the notes"
	grep -q 'start' "$notes" && fail "a commit before the previous tag is in the notes"
	under() { # <heading> <line>
		awk -v h="### $1" '$0 == h {f=1; next} /^### /{f=0} f' "$notes" | grep -qxE -- "$2" || fail "'$2' is not under '### $1'"
	}
	under Funcionalidades '- \*\*api:\*\* a1 \([0-9a-f]{7}\)'
	under 'Correções' '- b1 \([0-9a-f]{7}\)'
	under 'Correções' '- j1 \([0-9a-f]{7}\)'
	under Build '- c1 \([0-9a-f]{7}\)'
	under Testes '- d1 \([0-9a-f]{7}\)'
	under 'Documentação' '- e1 \([0-9a-f]{7}\)'
	under Estilo '- f1 \([0-9a-f]{7}\)'
	under 'Refatoração' '- g1 \([0-9a-f]{7}\)'
	under CI '- h1 \([0-9a-f]{7}\)'
	under Tarefas '- i1 \([0-9a-f]{7}\)'
	under Desempenho '- k1 \([0-9a-f]{7}\)'
	under 'Reversões' '- l1 \([0-9a-f]{7}\)'
}

# ---- S4: the rules are written down -----------------------------------------

test_claude_md_rules() {
	grep -q 'Until the GitHub remote exists' CLAUDE.md && fail "CLAUDE.md still has the local-merge clause"
	grep -E '^- Git workflow:' CLAUDE.md | grep -q 'only through a pull request' || fail "Git rule does not say merges are by pull request only"
	grep -E '^- Tags:' CLAUDE.md | grep -qF 'git tag -a vX.Y.Z -m "Release X.Y.Z" -m "<opening sentence>"' || fail "tag rule lacks the annotation body"
	grep -E '^- Releases:' CLAUDE.md | grep -qF '.github/workflows/release.yml' || fail "release rule does not name the workflow"
	grep -E '^- Releases:' CLAUDE.md | grep -q 'creates the GitHub Release' || fail "release rule does not say the workflow creates the Release"
}

test_readme_app_profile() {
	grep -qF 'docker compose --profile app up -d --build --wait' readme.md || fail "readme does not document the profile app"
}

# ---- Claude in pull requests (feature claude-review) --------------------------

test_claude_workflows() {
	local r="$WF/claude-code-review.yml" c="$WF/claude.yml" step
	# Automatic review with the official code-review plugin.
	[ "$(wf "$r" "w['on']['pull_request']['types']")" = '["opened", "ready_for_review", "reopened"]' ] || fail "review triggers are $(wf "$r" "w['on']")"
	[ "$(wf "$r" "w['jobs']['claude-review']['if']")" = '"github.event.pull_request.draft == false"' ] || fail "the review does not skip drafts"
	[ "$(wf "$r" "w['jobs']['claude-review']['timeout-minutes']")" = 30 ] || fail "the review has no 30-minute timeout"
	[ "$(wf "$r" "w['jobs']['claude-review']['permissions']")" = '{"contents": "read", "pull-requests": "read", "issues": "read", "id-token": "write"}' ] ||
		fail "review permissions are $(wf "$r" "w['jobs']['claude-review']['permissions']")"
	step="$(wf "$r" "[s['with'] for s in w['jobs']['claude-review']['steps'] if s.get('uses') == 'anthropics/claude-code-action@v1'][0]")"
	[ "$(echo "$step" | jq -r .claude_code_oauth_token)" = '${{ secrets.CLAUDE_CODE_OAUTH_TOKEN }}' ] || fail "the review does not use the subscription token"
	[ "$(echo "$step" | jq -r .plugins)" = 'code-review@claude-code-plugins' ] || fail "the review does not load the code-review plugin"
	[ "$(echo "$step" | jq -r .plugin_marketplaces)" = 'https://github.com/anthropics/claude-code.git' ] || fail "the plugin marketplace is not anthropics/claude-code"
	[ "$(echo "$step" | jq -r .prompt)" = '/code-review:code-review --comment ${{ github.repository }}/pull/${{ github.event.pull_request.number }}' ] ||
		fail "the review prompt is $(echo "$step" | jq -r .prompt)"
	[ "$(echo "$step" | jq -r .claude_args)" = '--allowedTools "mcp__github_inline_comment__create_inline_comment"' ] || fail "the review tools are $(echo "$step" | jq -r .claude_args)"
	# @claude in a comment, a review, a review comment or an issue.
	[ "$(wf "$c" "sorted(w['on'].keys())")" = '["issue_comment", "issues", "pull_request_review", "pull_request_review_comment"]' ] || fail "mention triggers are $(wf "$c" "w['on']")"
	local cond event
	cond="$(wf "$c" "w['jobs']['claude']['if']")"
	for event in issue_comment pull_request_review_comment pull_request_review issues; do
		echo "$cond" | grep -qE "github\.event_name == '$event' && \(?contains\(" || fail "the mention condition does not cover $event"
	done
	[ "$(echo "$cond" | grep -o "'@claude'" | wc -l | tr -d ' ')" = 5 ] || fail "the mention condition does not check @claude in all 5 places"
	[ "$(wf "$c" "w['jobs']['claude']['permissions']")" = '{"contents": "read", "pull-requests": "read", "issues": "read", "id-token": "write", "actions": "read"}' ] ||
		fail "mention permissions are $(wf "$c" "w['jobs']['claude']['permissions']")"
	step="$(wf "$c" "[s['with'] for s in w['jobs']['claude']['steps'] if s.get('uses') == 'anthropics/claude-code-action@v1'][0]")"
	[ "$(echo "$step" | jq -r .claude_code_oauth_token)" = '${{ secrets.CLAUDE_CODE_OAUTH_TOKEN }}' ] || fail "the mention job does not use the subscription token"
	# Neither is part of the CI or the release.
	grep -qE 'claude(-code-review)?\.yml' "$WF/release.yml" "$WF/ci.yml" && fail "a CI or release workflow calls a Claude workflow"
	return 0
}

test_readme_claude() {
	local section
	section="$(awk '/^### Claude nos pull requests/{f=1; print; next} /^##/{f=0} f' readme.md)"
	[ -n "$section" ] || fail "readme has no '### Claude nos pull requests' section"
	local want
	for want in '@claude' 'code-review' 'CLAUDE_CODE_OAUTH_TOKEN' 'claude setup-token' 'https://github.com/apps/claude' 'não é um check obrigatório'; do
		echo "$section" | grep -qF -- "$want" || fail "the section does not mention '$want'"
	done
}

# ---- runner -----------------------------------------------------------------

name="${1:-}"
[ -n "$name" ] && declare -F "test_$name" >/dev/null || {
	echo "usage: $0 <test>; tests:" >&2
	declare -F | awk '{print $3}' | grep '^test_' | sed 's/^test_/  /' >&2
	exit 2
}
"test_$name"
pass "$name"
