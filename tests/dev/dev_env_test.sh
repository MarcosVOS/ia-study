#!/usr/bin/env bash
# Proofs for the DEV environment (.specs/features/monorepo-dev-env/checks.md).
# Usage: tests/dev/dev_env_test.sh <test>
# Needs Docker, Go, Node.js and curl. Starts the DEV stack itself; restarts and
# stops its services, so do not run it against data you care about.
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
cd "$ROOT"

fail() { echo "FAIL: $*" >&2; exit 1; }
pass() { echo "PASS: $1"; }

load_env() {
	[ -f .env ] || cp .env.example .env
	set -a; . ./.env; set +a
}

# stack_up starts the stack and waits until every service is healthy. A service that
# just left a pause or a stop can report unhealthy for a moment, and --wait gives up
# on the first unhealthy report, so retry for up to a minute.
stack_up() {
	local i
	for ((i = 0; i < 12; i++)); do
		docker compose up -d --wait >/tmp/ia-study-compose.log 2>&1 && return 0
		sleep 5
	done
	tail -5 /tmp/ia-study-compose.log >&2
	fail "docker compose up -d --wait"
}

# http_code URL [curl args...]
http_code() { local url="$1"; shift; curl -s -o /dev/null -w '%{http_code}' --max-time 10 "$@" "$url" || true; }

s3_signed() { echo --aws-sigv4 "aws:amz:${S3_REGION}:s3" --user "${S3_ACCESS_KEY_ID}:${S3_SECRET_ACCESS_KEY}"; }

PIDS=()
cleanup() { for p in "${PIDS[@]:-}"; do [ -n "$p" ] && kill "$p" 2>/dev/null || true; done; wait 2>/dev/null || true; }
trap cleanup EXIT

# start_go <api|worker>: runs the executable from a fresh build in the background.
start_go() {
	local bin="$ROOT/api/.bin/$1"
	go -C api build -o "$bin" "./cmd/$1" || fail "build $1"
	"$bin" >"/tmp/ia-study-$1.log" 2>&1 &
	PIDS+=("$!")
}

health_url() { if [ "$1" = api ]; then echo "http://${API_HEALTH_ADDR}"; else echo "http://${WORKER_HEALTH_ADDR}"; fi; }

# wait_code URL CODE SECONDS
wait_code() {
	local i
	for ((i = 0; i < $3 * 4; i++)); do
		[ "$(http_code "$1")" = "$2" ] && return 0
		sleep 0.25
	done
	fail "$1 did not answer $2 within $3 s (last: $(http_code "$1"))"
}

# readyz_check <api|worker> <check> <value>
readyz_check() {
	local body
	body="$(curl -s --max-time 10 "$(health_url "$1")/readyz")"
	[ "$(echo "$body" | jq -r ".checks.$2")" = "$3" ] || fail "$1 /readyz: checks.$2 is not $3 in $body"
}

# ---- S1: dependencies -------------------------------------------------------

test_compose_up_healthy() {
	load_env
	docker compose up -d --wait >/dev/null 2>&1 || fail "docker compose up -d --wait exited non-zero"
	local s h
	for s in postgres seaweedfs mailpit; do
		h="$(docker compose ps --format '{{.Health}}' "$s")"
		[ "$h" = healthy ] || fail "$s is '$h', want healthy"
	done
}

test_compose_images_pinned() {
	load_env
	local images img
	images="$(docker compose config --images)"
	[ "$(echo "$images" | wc -l | tr -d ' ')" = 3 ] || fail "want 3 images, got: $images"
	while read -r img; do
		[[ "$img" == *:* ]] || fail "$img has no tag"
		[[ "${img##*:}" != latest ]] || fail "$img uses latest"
	done <<<"$images"
	echo "$images" | grep -Eq '^postgres:18\.[0-9]+' || fail "postgres does not use a 18.x tag: $images"
}

test_compose_ports_loopback() {
	load_env
	local ips
	ips="$(docker compose config --format json | jq -r '.services[].ports[]?.host_ip // "MISSING"')"
	[ -n "$ips" ] || fail "no published ports found"
	while read -r ip; do
		[ "$ip" = 127.0.0.1 ] || fail "a port is published on '$ip', want 127.0.0.1"
	done <<<"$ips"
}

test_compose_data_survives_restart() {
	load_env
	stack_up
	local obj="persist-$$.txt"
	docker compose exec -T postgres psql -U "$POSTGRES_USER" -d "$POSTGRES_DB" -qc \
		"DROP TABLE IF EXISTS persist_check; CREATE TABLE persist_check (id int);" >/dev/null
	[ "$(http_code "$S3_ENDPOINT/$S3_BUCKET/$obj" -X PUT --data-binary kept $(s3_signed))" = 200 ] || fail "put object"
	docker compose down >/dev/null 2>&1
	stack_up
	docker compose exec -T postgres psql -U "$POSTGRES_USER" -d "$POSTGRES_DB" -qtAc \
		"SELECT to_regclass('persist_check') IS NOT NULL" | grep -q t || fail "table lost after restart"
	[ "$(curl -s --max-time 10 $(s3_signed) "$S3_ENDPOINT/$S3_BUCKET/$obj")" = kept ] || fail "object lost after restart"
	docker compose exec -T postgres psql -U "$POSTGRES_USER" -d "$POSTGRES_DB" -qc "DROP TABLE persist_check;" >/dev/null
	http_code "$S3_ENDPOINT/$S3_BUCKET/$obj" -X DELETE $(s3_signed) >/dev/null
}

test_compose_bucket_signed_put() {
	load_env
	stack_up
	local obj="signed-$$.txt" code
	code="$(http_code "$S3_ENDPOINT/$S3_BUCKET/$obj" -X PUT --data-binary hello $(s3_signed))"
	[ "$code" = 200 ] || fail "signed PUT answered $code, want 200"
	http_code "$S3_ENDPOINT/$S3_BUCKET/$obj" -X DELETE $(s3_signed) >/dev/null
}

test_compose_bucket_unsigned_refused() {
	load_env
	stack_up
	local obj="unsigned-$$.txt" code
	code="$(http_code "$S3_ENDPOINT/$S3_BUCKET/$obj" -X PUT --data-binary hello)"
	[ "$code" = 403 ] || fail "unsigned PUT answered $code, want 403"
	http_code "$S3_ENDPOINT/$S3_BUCKET/$obj" -X PUT --data-binary hello $(s3_signed) >/dev/null
	code="$(http_code "$S3_ENDPOINT/$S3_BUCKET/$obj")"
	[ "$code" = 403 ] || fail "unsigned GET answered $code, want 403"
	http_code "$S3_ENDPOINT/$S3_BUCKET/$obj" -X DELETE $(s3_signed) >/dev/null
}

# ---- S2: api and worker -----------------------------------------------------

test_exec_health_ok() {
	load_env
	stack_up
	start_go api
	start_go worker
	local p
	for p in api worker; do
		wait_code "$(health_url $p)/readyz" 200 20
		[ "$(curl -s "$(health_url $p)/healthz")" = '{"status":"ok"}' ] || fail "$p /healthz body"
		readyz_check $p postgres ok
		readyz_check $p storage ok
	done
}

test_exec_readyz_dependency_down() {
	load_env
	stack_up
	start_go api
	start_go worker
	local p
	for p in api worker; do wait_code "$(health_url $p)/readyz" 200 20; done
	docker compose stop postgres >/dev/null 2>&1
	for p in api worker; do
		wait_code "$(health_url $p)/readyz" 503 10
		readyz_check $p postgres down
	done
	stack_up
	docker compose stop seaweedfs >/dev/null 2>&1
	for p in api worker; do
		wait_code "$(health_url $p)/readyz" 503 10
		readyz_check $p storage down
	done
	stack_up
}

test_exec_readyz_bounded_when_paused() {
	load_env
	stack_up
	start_go api
	wait_code "$(health_url api)/readyz" 200 20
	# New connections to a paused container hang instead of being refused.
	pkill -f "$ROOT/api/.bin/api" || true
	docker compose pause postgres >/dev/null 2>&1
	start_go api
	sleep 1
	local out code secs
	out="$(curl -s -o /dev/null -w '%{http_code} %{time_total}' --max-time 10 "$(health_url api)/readyz" || true)"
	docker compose unpause postgres >/dev/null 2>&1
	code="${out% *}"; secs="${out#* }"
	[ "$code" = 503 ] || fail "readyz answered $code, want 503"
	awk -v s="$secs" 'BEGIN { exit !(s < 3) }' || fail "readyz took $secs s, want < 3 s"
}

test_exec_starts_without_postgres() {
	load_env
	stack_up
	docker compose stop postgres >/dev/null 2>&1
	start_go api
	start_go worker
	local p
	for p in api worker; do
		wait_code "$(health_url $p)/healthz" 200 20
		wait_code "$(health_url $p)/readyz" 503 10
	done
	docker compose start postgres >/dev/null 2>&1
	for p in api worker; do wait_code "$(health_url $p)/readyz" 200 10; done
	for p in "${PIDS[@]}"; do kill -0 "$p" 2>/dev/null || fail "a process exited"; done
}

test_exec_missing_variable_exits() {
	load_env
	local p out code
	for p in api worker; do
		go -C api build -o "$ROOT/api/.bin/$p" "./cmd/$p" || fail "build $p"
		set +e
		out="$(env -u DATABASE_URL "$ROOT/api/.bin/$p" 2>&1)"
		code=$?
		set -e
		[ "$code" -ne 0 ] || fail "$p exited 0 without DATABASE_URL"
		echo "$out" | grep -q DATABASE_URL || fail "$p did not print DATABASE_URL: $out"
	done
}

test_exec_public_has_no_health() {
	load_env
	stack_up
	start_go api
	wait_code "$(health_url api)/readyz" 200 20
	local path code
	for path in healthz readyz; do
		code="$(http_code "http://${API_HTTP_ADDR}/$path")"
		[ "$code" = 404 ] || fail "GET /$path on API_HTTP_ADDR answered $code, want 404"
	done
}

# ---- S3: web ----------------------------------------------------------------

start_vite() {
	(cd web && npm run dev >/tmp/ia-study-vite.log 2>&1) &
	PIDS+=("$!")
	wait_code "http://localhost:5173/" 200 30
}

stop_vite() { pkill -f "vite dev" 2>/dev/null || true; }

test_web_dev_serves_index() {
	load_env
	trap 'stop_vite; cleanup' EXIT
	start_vite
	local body
	body="$(curl -s --max-time 10 http://localhost:5173/)"
	echo "$body" | grep -q '<html' || fail "/ is not HTML"
	echo "$body" | grep -q 'kit.start(app, element)' || fail "/ does not mount the SvelteKit app"
}

test_web_proxy_forwards_api() {
	load_env
	trap 'stop_vite; cleanup' EXIT
	stack_up
	start_go api
	wait_code "$(health_url api)/readyz" 200 20
	start_vite
	local direct proxied header id
	direct="$(curl -s --max-time 10 -w ' %{http_code}' "http://${API_HTTP_ADDR}/api/does-not-exist")"
	proxied="$(curl -s --max-time 10 -D /tmp/ia-study-proxy-headers -w ' %{http_code}' "http://localhost:5173/api/does-not-exist")"
	[ "${direct##* }" = 404 ] || fail "api answered ${direct##* }, want 404"
	# Every response has its own request_id (item 0003): compare everything else, and
	# prove the proxied body was written by the api from its X-Request-Id.
	[ "$(echo "${proxied% *}" | jq -cS 'del(.request_id)') ${proxied##* }" = "$(echo "${direct% *}" | jq -cS 'del(.request_id)') ${direct##* }" ] ||
		fail "through Vite: '$proxied', directly: '$direct'"
	id="$(echo "${proxied% *}" | jq -r .request_id)"
	header="$(grep -i '^x-request-id:' /tmp/ia-study-proxy-headers | tr -d '\r' | awk '{print $2}')"
	rm -f /tmp/ia-study-proxy-headers
	[[ "$id" =~ ^[0-9a-f]{32}$ ]] && [ "$id" = "$header" ] || fail "proxied request_id '$id' vs X-Request-Id '$header'"
}

test_web_build_static() {
	load_env
	rm -rf web/build
	(cd web && npm run build >/tmp/ia-study-build.log 2>&1) || fail "npm run build exited non-zero"
	[ -f web/build/index.html ] || fail "web/build/index.html missing"
	[ ! -e web/build/server ] && [ ! -e web/build/handler.js ] && [ ! -e web/build/index.js ] ||
		fail "web/build contains a server bundle"
}

# ---- S4: repository ---------------------------------------------------------

test_repo_layout() {
	grep -qx 'module github.com/MarcosVOS/ia-study/api' api/go.mod || fail "module path"
	grep -qx 'go 1.27' api/go.mod || fail "go directive is not 'go 1.27'"
	local d
	for d in api/cmd/api api/cmd/worker api/internal/domain api/internal/app \
		api/internal/adapters/in api/internal/adapters/out; do
		[ -d "$d" ] && [ -n "$(git ls-files "$d")" ] || fail "$d missing or not tracked"
	done
	[ "$(cat web/.nvmrc)" = 24 ] || fail "web/.nvmrc is not 24"
	go -C api build ./... || fail "go build ./..."
}

test_repo_env_example_matches() {
	git check-ignore -q .env || fail ".env is not ignored"
	git ls-files --error-unmatch .env.example >/dev/null 2>&1 || fail ".env.example is not tracked"
	local defined read
	defined="$(grep -oE '^[A-Z][A-Z0-9_]*=' .env.example | tr -d = | sort -u)"
	read="$( {
		grep -ohE '(get|optional)\("[A-Z][A-Z0-9_]*"\)' api/internal/config/config.go | sed -E 's/.*\("(.*)"\)/\1/'
		grep -oE '\$\{[A-Z][A-Z0-9_]*\}' compose.yaml | tr -d '${}'
		grep -oE 'env\.[A-Z][A-Z0-9_]*' web/vite.config.ts | sed 's/env\.//'
	} | sort -u)"
	[ "$defined" = "$read" ] || fail "defined vs read differ:
$(diff <(echo "$defined") <(echo "$read"))"
}

test_readme_section_present() {
	local section
	section="$(awk '/^## Como rodar localmente/{f=1; print; next} /^## /{f=0} f' readme.md)"
	[ -n "$section" ] || fail "readme.md has no '## Como rodar localmente'"
	local want
	for want in 'Docker' 'Go 1.27' 'Node.js 24' 'cp .env.example .env' 'docker compose up -d --wait' \
		'./cmd/api' './cmd/worker' 'npm run dev'; do
		echo "$section" | grep -qF -- "$want" || fail "section does not mention '$want'"
	done
}

test_readme_clean_clone() {
	CLONE_DIR="$(mktemp -d)"
	# go run and npm start child processes; free the ports they hold on exit.
	trap 'cleanup; kill_ports; rm -rf "$CLONE_DIR"' EXIT
	git clone -q "$ROOT" "$CLONE_DIR/ia-study"
	# Every ```sh block of the section, in order; a block whose command keeps running
	# (go run, npm run dev) goes to the background, like a terminal of its own.
	awk '/^## Como rodar localmente/{f=1; next} /^## /{f=0} f' "$CLONE_DIR/ia-study/readme.md" |
		awk '/^```sh$/{b=1; n++; next} /^```$/{b=0; next} b{print > ("'"$CLONE_DIR"'/block-" n ".sh")}'
	cd "$CLONE_DIR/ia-study"
	local block
	for block in $(ls "$CLONE_DIR"/block-*.sh | sort -V); do
		if grep -qE 'go -C api run|npm run dev' "$block"; then
			bash -c "set -a; . ./.env; set +a; $(cat "$block")" >"$block.log" 2>&1 &
			PIDS+=("$!")
		else
			bash -e "$block" >"$block.log" 2>&1 || { tail -5 "$block.log" >&2; fail "block $(basename "$block") failed"; }
		fi
	done
	set -a; . ./.env; set +a
	wait_code "http://${API_HEALTH_ADDR}/readyz" 200 120
	wait_code "http://${WORKER_HEALTH_ADDR}/readyz" 200 120
	wait_code "http://localhost:5173/" 200 120
}

kill_ports() {
	local port
	for port in "${API_HTTP_ADDR##*:}" "${API_HEALTH_ADDR##*:}" "${WORKER_HEALTH_ADDR##*:}" 5173; do
		lsof -ti "tcp:$port" -sTCP:LISTEN 2>/dev/null | xargs kill 2>/dev/null || true
	done
}

test_todo_item_checked() {
	grep -qE '^- \[x\] \*\*Como rodar localmente\*\*' docs/to-do.md || fail "docs/to-do.md item not checked"
}

# ---- observability (feature observability) ----------------------------------

obs_up() {
	local i
	for ((i = 0; i < 12; i++)); do
		docker compose --profile observability up -d --wait >/tmp/ia-study-compose.log 2>&1 && return 0
		sleep 5
	done
	tail -5 /tmp/ia-study-compose.log >&2
	fail "docker compose --profile observability up -d --wait"
}

GRAFANA=http://localhost:3000/api/datasources/proxy/uid

test_obs_profile_healthy() {
	load_env
	obs_up
	local s h
	for s in lgtm postgres seaweedfs mailpit; do
		h="$(docker compose --profile observability ps --format '{{.Health}}' "$s")"
		[ "$h" = healthy ] || fail "$s is '$h', want healthy"
	done
}

test_obs_profile_off_by_default() {
	load_env
	docker compose --profile observability down >/dev/null 2>&1
	stack_up
	[ -z "$(docker compose --profile observability ps -q lgtm)" ] || fail "lgtm is running without the profile"
}

test_obs_profile_pinned_loopback() {
	load_env
	local svc
	svc="$(docker compose --profile observability config --format json | jq '.services.lgtm')"
	[ "$(echo "$svc" | jq -r .image)" = grafana/otel-lgtm:0.38.0 ] || fail "lgtm image: $(echo "$svc" | jq -r .image)"
	[ "$(echo "$svc" | jq '[.ports[]] | length')" -gt 0 ] || fail "lgtm publishes no port"
	[ "$(echo "$svc" | jq -r '[.ports[] | .host_ip // "MISSING"] | unique | join(",")')" = 127.0.0.1 ] ||
		fail "lgtm ports not all on 127.0.0.1: $(echo "$svc" | jq -c .ports)"
	[ "$(echo "$svc" | jq -r '[.ports[] | .published] | sort | join(",")')" = 3000,4317,4318 ] ||
		fail "lgtm does not publish exactly 3000, 4317 and 4318: $(echo "$svc" | jq -c .ports)"
	[ "$(echo "$svc" | jq -r '.volumes[] | select(.type == "volume") | .source + ":" + .target')" = lgtm-data:/data ] ||
		fail "lgtm does not keep /data in the named volume lgtm-data: $(echo "$svc" | jq -c .volumes)"
}

# poll URL JQ_FILTER SECONDS: waits until the JSON at URL satisfies the filter.
poll_json() {
	local i
	for ((i = 0; i < $3; i++)); do
		curl -sfG --max-time 5 "$1" "${@:4}" 2>/dev/null | jq -e "$2" >/dev/null 2>&1 && return 0
		sleep 1
	done
	return 1
}

test_obs_request_in_grafana() {
	load_env
	obs_up
	export OTEL_EXPORTER_OTLP_ENDPOINT=http://localhost:4318
	start_go api
	wait_code "$(health_url api)/readyz" 200 20
	local path="/api/obs-check-$$"
	[ "$(http_code "http://${API_HTTP_ADDR}$path")" = 404 ] || fail "request to the api"
	# Stopping the api flushes its telemetry (AC 10).
	kill -TERM "${PIDS[0]}"; wait "${PIDS[0]}" 2>/dev/null || true; PIDS=()
	local rid
	rid="$(grep '"msg":"http request"' /tmp/ia-study-api.log | tail -1 | jq -r .request_id)"
	[[ "$rid" =~ ^[0-9a-f]{32}$ ]] || fail "no request_id in the api log"
	poll_json "$GRAFANA/tempo/api/v2/traces/$rid" '.trace.resourceSpans | length > 0' 60 ||
		fail "trace $rid not found in Tempo"
	poll_json "$GRAFANA/loki/loki/api/v1/query_range" '.data.result | length > 0' 60 \
		--data-urlencode "query={service_name=\"api\"} | request_id=\"$rid\"" --data-urlencode since=15m ||
		fail "no log line with request_id $rid in Loki"
	poll_json "$GRAFANA/prometheus/api/v1/query" '.data.result | length > 0' 60 \
		--data-urlencode 'query=http_server_request_duration_seconds_count{service_name="api",http_response_status_code="404"}' ||
		fail "no http_server_request_duration_seconds series in Prometheus"
}

test_readme_observability_section() {
	local want
	for want in '--profile observability' 'OTEL_EXPORTER_OTLP_ENDPOINT=http://localhost:4318' 'http://localhost:3000'; do
		grep -qF -- "$want" readme.md || fail "readme.md does not mention '$want'"
	done
}

# ---- contract and errors (feature contract-errors) ---------------------------

test_generated_code_up_to_date() {
	scripts/check-generated.sh || fail "the drift check fails on a clean tree"
}

test_generated_code_drift_detected() {
	local out
	DRIFT_BACKUP="$(mktemp)"
	cp openapi.yaml "$DRIFT_BACKUP"
	trap 'cp "$DRIFT_BACKUP" openapi.yaml; rm -f "$DRIFT_BACKUP"; cleanup' EXIT
	python3 - <<'PY'
p = 'openapi.yaml'
s = open(p).read()
s = s.replace("        stack:\n", "        drift_probe:\n          type: string\n        stack:\n", 1)
open(p, 'w').write(s)
PY
	if out="$(scripts/check-generated.sh 2>&1)"; then fail "the drift check passed with a changed contract"; fi
	echo "$out" | grep -q 'api/internal/adapters/in/http/api.gen.go' || fail "the Go file is not named: $out"
	echo "$out" | grep -q 'web/src/lib/api/schema.d.ts' || fail "the TypeScript file is not named: $out"
}

test_web_client_error_reaches_log() {
	load_env
	trap 'stop_vite; cleanup' EXIT
	stack_up
	start_go api
	wait_code "$(health_url api)/readyz" 200 20
	start_vite
	local msg="client-error-probe-$$" line i
	# The page URL carries a token in the query string and a fragment, as a recovery
	# link does (US-04); neither may reach the log.
	node tests/dev/throw_in_browser.mjs "http://localhost:5173/?token=secret-token-$$#frag-$$" "$msg" || fail "headless Chrome run"
	for ((i = 0; i < 20; i++)); do
		line="$(grep '"msg":"client error"' /tmp/ia-study-api.log | grep "$msg" || true)"
		[ -n "$line" ] && break
		sleep 0.5
	done
	[ -n "$line" ] || fail "no client error record with '$msg' in the api log"
	[ "$(echo "$line" | jq -r .url)" = "http://localhost:5173/" ] || fail "logged url: $(echo "$line" | jq -r .url)"
	! echo "$line" | grep -qE "secret-token-$$|frag-$$" || fail "the query string or fragment reached the log: $line"
}

test_docs_contract_errors_updated() {
	grep -qE '^\| `malformed_request` \| 400 \|' docs/api-map.md || fail "docs/api-map.md lacks malformed_request 400"
	grep -E '^\| RNF-27 \|' docs/requirements.md | grep -q '20 por minuto' || fail "docs/requirements.md lacks RNF-27 with 20 per minute"
}

# ---- database and migrations (feature db-migrations) -------------------------

MIGRATE_DB=iastudy_migrate_test

psql_dev() { docker compose exec -T postgres psql -U "$POSTGRES_USER" -d "${2:-$POSTGRES_DB}" -tAc "$1"; }

# migrate_db_fresh creates an empty database of its own in the DEV PostgreSQL, so the
# developer's database is never touched, and drops it on exit.
migrate_db_fresh() {
	load_env
	stack_up
	psql_dev "DROP DATABASE IF EXISTS $MIGRATE_DB" >/dev/null 2>&1
	psql_dev "CREATE DATABASE $MIGRATE_DB" >/dev/null || fail "create $MIGRATE_DB"
	trap 'cleanup; psql_dev "DROP DATABASE IF EXISTS $MIGRATE_DB" >/dev/null 2>&1 || true' EXIT
	MIGRATE_URL="${DATABASE_URL/\/${POSTGRES_DB}\?//${MIGRATE_DB}?}"
	[ "$MIGRATE_URL" != "$DATABASE_URL" ] || fail "could not derive the test database URL from DATABASE_URL"
}

migrate_files() { ls api/migrations/*.sql | wc -l | tr -d ' '; }
migrate_version() { psql_dev "SELECT coalesce(max(version_id), 0) FROM goose_db_version WHERE is_applied" "$MIGRATE_DB"; }
migrate_has() { psql_dev "$1" "$MIGRATE_DB"; }

test_migrate_up_empty_db() {
	migrate_db_fresh
	make --no-print-directory migrate DATABASE_URL="$MIGRATE_URL" >/tmp/ia-study-migrate.log 2>&1 ||
		{ tail -5 /tmp/ia-study-migrate.log >&2; fail "make migrate exited non-zero"; }
	[ "$(migrate_has "SELECT count(*) FROM pg_extension WHERE extname = 'unaccent'")" = 1 ] || fail "unaccent not installed"
	[ "$(migrate_has "SELECT to_regclass('public.river_job') IS NOT NULL")" = t ] || fail "river_job missing"
	[ "$(migrate_version)" = "$(migrate_files)" ] || fail "version $(migrate_version), want $(migrate_files)"
	make --no-print-directory migrate DATABASE_URL="$MIGRATE_URL" >/tmp/ia-study-migrate.log 2>&1 || fail "second make migrate exited non-zero"
	[ "$(migrate_version)" = "$(migrate_files)" ] || fail "version after second migrate $(migrate_version), want $(migrate_files)"
}

test_migrate_down_then_up() {
	migrate_db_fresh
	local latest
	latest="$(migrate_files)"
	make --no-print-directory migrate DATABASE_URL="$MIGRATE_URL" >/dev/null 2>&1 || fail "make migrate exited non-zero"
	make --no-print-directory migrate-down DATABASE_URL="$MIGRATE_URL" >/tmp/ia-study-migrate.log 2>&1 ||
		{ tail -5 /tmp/ia-study-migrate.log >&2; fail "make migrate-down exited non-zero"; }
	[ "$(migrate_version)" = "$((latest - 1))" ] || fail "version after down $(migrate_version), want $((latest - 1))"
	[ "$(migrate_has "SELECT count(*) FROM pg_extension WHERE extname = 'unaccent'")" = 1 ] || fail "down removed an earlier migration's extension"
	make --no-print-directory migrate DATABASE_URL="$MIGRATE_URL" >/dev/null 2>&1 || fail "make migrate after down exited non-zero"
	[ "$(migrate_version)" = "$latest" ] || fail "version after up again $(migrate_version), want $latest"
}

test_migrate_unreachable_fails() {
	load_env
	if make --no-print-directory migrate \
		DATABASE_URL="postgres://iastudy:iastudy@127.0.0.1:1/iastudy?sslmode=disable" >/dev/null 2>&1; then
		fail "make migrate against an unreachable database exited 0"
	fi
}

test_make_dev_migrates_before_processes() {
	local out up goose procs
	out="$(make -n dev)"
	up="$(echo "$out" | grep -n 'docker compose up -d --wait' | head -1 | cut -d: -f1)"
	goose="$(echo "$out" | grep -n 'tool goose .* up$' | head -1 | cut -d: -f1)"
	procs="$(echo "$out" | grep -n -- '-j3 api worker web' | head -1 | cut -d: -f1)"
	[ -n "$up" ] && [ -n "$goose" ] && [ -n "$procs" ] || fail "make -n dev lacks a step (up=$up goose=$goose procs=$procs):
$out"
	[ "$up" -lt "$goose" ] && [ "$goose" -lt "$procs" ] || fail "order is up=$up goose=$goose procs=$procs, want up < goose < procs"
}

test_migrate_tools_pinned() {
	go -C api tool goose --version | grep -q 'v3.29.0' || fail "goose is not v3.29.0"
	go -C api tool river version | grep -q 'v0.49.0' || fail "river is not v0.49.0"
	[ "$(go -C api tool sqlc version)" = v1.31.1 ] || fail "sqlc is not v1.31.1"
	grep -qE '^\s*- engine: postgresql$' api/sqlc.yaml || fail "sqlc.yaml engine is not postgresql"
	grep -qE '^\s*schema: migrations$' api/sqlc.yaml || fail "sqlc.yaml schema is not the migrations directory"
}

test_app_imports_only_domain() {
	local deps bad
	deps="$(go -C api list -deps -f '{{if not .Standard}}{{.ImportPath}}{{end}}' ./internal/app/...)"
	[ -n "$deps" ] || fail "go list returned nothing"
	bad="$(echo "$deps" | grep -vE '^github.com/MarcosVOS/ia-study/api/internal/(app|domain)(/|$)' || true)"
	[ -z "$bad" ] || fail "internal/app depends on: $bad"
}

test_exec_pools_traced() {
	local f
	for f in api/cmd/api/main.go api/cmd/worker/main.go; do
		grep -q 'postgres.NewPool(cfg.DatabaseURL)' "$f" || fail "$f does not build its pool with postgres.NewPool"
	done
	local others
	others="$(grep -rlE 'pgxpool\.New(WithConfig)?\(' api --include='*.go' | grep -v '^api/internal/adapters/out/postgres/' || true)"
	[ -z "$others" ] || fail "pgxpool.New outside adapters/out/postgres: $others"
}

test_readme_migrate_documented() {
	local section
	section="$(awk '/^## Como rodar localmente/{f=1; print; next} /^## /{f=0} f' readme.md)"
	echo "$section" | awk '/^```sh$/{b=1; next} /^```$/{b=0} b' |
		grep -qF 'go -C api tool goose -dir migrations postgres "$DATABASE_URL" up' || fail "no sh block applies the migrations"
	echo "$section" | grep -qE '^make migrate +#' || fail "Atalhos com make lacks make migrate"
	echo "$section" | grep -qE '^make migrate-down +#' || fail "Atalhos com make lacks make migrate-down"
}

# ---- item 0007: password reset ----------------------------------------------

# The api enqueues, the worker sends, and the email lands in Mailpit (AC 11).
test_exec_password_reset_mail() {
	load_env
	stack_up
	go -C api tool goose -dir migrations postgres "$DATABASE_URL" up >/dev/null || fail "migrate"
	start_go api
	start_go worker
	local p
	for p in api worker; do wait_code "$(health_url $p)/readyz" 200 20; done
	local email="reset-$(date +%s)-$RANDOM@x.com" code
	code="$(http_code "http://${API_HTTP_ADDR}/api/users" -X POST -H 'Content-Type: application/json' \
		-d "{\"email\":\"$email\",\"password\":\"12345678\"}")"
	[ "$code" = 201 ] || fail "sign up answered $code"
	code="$(http_code "http://${API_HTTP_ADDR}/api/password_resets" -X POST -H 'Content-Type: application/json' \
		-d "{\"email\":\"$email\"}")"
	[ "$code" = 202 ] || fail "ask for a link answered $code"
	local i id=""
	for ((i = 0; i < 40; i++)); do
		id="$(curl -s --max-time 5 "http://localhost:8025/api/v1/search?query=to:$email" | jq -r '.messages[0].ID // empty')"
		[ -n "$id" ] && break
		sleep 0.25
	done
	[ -n "$id" ] || fail "no message to $email in Mailpit within 10 s"
	local msg
	msg="$(curl -s --max-time 5 "http://localhost:8025/api/v1/message/$id")"
	[ "$(echo "$msg" | jq -r .Subject)" = "Redefinir sua senha do IA Study" ] || fail "subject: $(echo "$msg" | jq -r .Subject)"
	echo "$msg" | jq -r .Text | grep -q '^http://localhost:5173/nova-senha#token=' || fail "no link in the text"
}

# The DEV values of the worker's queue and mail variables (door 4).
test_repo_env_example_password_reset() {
	local want
	for want in 'WORKER_QUEUES=email=4' 'SMTP_ADDR=localhost:1025' \
		'SMTP_FROM=nao-responda@iastudy.local' 'WEB_BASE_URL=http://localhost:5173'; do
		grep -qxF -- "$want" .env.example || fail ".env.example lacks the line '$want'"
	done
}

# The app profile's worker sends through the mailpit service (door 4).
test_compose_app_worker_mail() {
	local worker
	worker="$(awk '/^  worker:/{f=1; next} /^  [a-z]/{f=0} f' compose.yaml)"
	echo "$worker" | grep -qE '^      SMTP_ADDR: mailpit:1025$' || fail "the app worker does not set SMTP_ADDR=mailpit:1025"
	echo "$worker" | grep -qE '^      mailpit:$' || fail "the app worker does not depend on mailpit"
	docker compose --profile app config --quiet || fail "compose.yaml does not parse"
}

# Screenshots of every state of T-03 and T-04 at 1440 x 900, to compare with their Figma
# frames (8:283, 31:1240, 8:335, 8:377). Writes them to $SHOTS (default /tmp/ia-study-shots).
test_web_password_reset_screens() {
	load_env
	stack_up
	go -C api tool goose -dir migrations postgres "$DATABASE_URL" up >/dev/null || fail "migrate"
	start_go api
	start_go worker
	start_vite
	trap 'cleanup; stop_vite' EXIT
	local p
	for p in api worker; do wait_code "$(health_url $p)/readyz" 200 20; done
	wait_code "http://localhost:5173/esqueci-a-senha" 200 30
	local dir="${SHOTS:-/tmp/ia-study-shots}" web="http://localhost:5173"
	mkdir -p "$dir"
	local email="shots-$(date +%s)-$RANDOM@x.com" code
	code="$(http_code "http://${API_HTTP_ADDR}/api/users" -X POST -H 'Content-Type: application/json' \
		-d "{\"email\":\"$email\",\"password\":\"12345678\"}")"
	[ "$code" = 201 ] || fail "sign up answered $code"
	local fill="const i = document.querySelector('#email'); i.value = '$email'; i.dispatchEvent(new Event('input', {bubbles: true}));"
	node tests/dev/screenshot.mjs "$dir/T-03-form.png" "$web/esqueci-a-senha" || fail "T-03 form"
	node tests/dev/screenshot.mjs "$dir/T-03-field-error.png" "$web/esqueci-a-senha" \
		"const i = document.querySelector('#email'); i.value = 'a@b'; i.dispatchEvent(new Event('input', {bubbles: true})); document.querySelector('button[type=submit]').click();" || fail "T-03 field error"
	node tests/dev/screenshot.mjs "$dir/T-03-sent.png" "$web/esqueci-a-senha" \
		"$fill document.querySelector('button[type=submit]').click();" || fail "T-03 sent"
	local i id=""
	for ((i = 0; i < 40; i++)); do
		id="$(curl -s --max-time 5 "http://localhost:8025/api/v1/search?query=to:$email" | jq -r '.messages[0].ID // empty')"
		[ -n "$id" ] && break
		sleep 0.25
	done
	[ -n "$id" ] || fail "no message to $email in Mailpit"
	local link
	link="$(curl -s --max-time 5 "http://localhost:8025/api/v1/message/$id" | jq -r .Text | grep -o 'http://localhost:5173/nova-senha#token=[A-Za-z0-9_-]*' | head -1)"
	node tests/dev/screenshot.mjs "$dir/T-04-form.png" "$link" || fail "T-04 form"
	node tests/dev/screenshot.mjs "$dir/T-04-field-error.png" "$link" \
		"const i = document.querySelector('#password'); i.value = '1234567'; i.dispatchEvent(new Event('input', {bubbles: true})); document.querySelector('button[type=submit]').click();" || fail "T-04 field error"
	node tests/dev/screenshot.mjs "$dir/T-04-invalid.png" "$web/nova-senha" || fail "T-04 invalid link"
	# The states with no frame of their own, held by a fetch that never answers or fails.
	local hold="window.fetch = () => new Promise(() => {});"
	local hold_save="const f = window.fetch; window.fetch = (i, o) => String(i.url || i).includes('redemption') ? new Promise(() => {}) : f(i, o);"
	local fail_fetch="window.fetch = () => Promise.reject(new TypeError('Failed to fetch'));"
	node tests/dev/screenshot.mjs "$dir/T-03-loading.png" "$web/esqueci-a-senha" \
		"$fill document.querySelector('button[type=submit]').click();" "$hold" || fail "T-03 loading"
	node tests/dev/screenshot.mjs "$dir/T-04-verifying.png" "$link" "" "$hold" || fail "T-04 verifying"
	node tests/dev/screenshot.mjs "$dir/T-04-load-failure.png" "$link" "" "$fail_fetch" || fail "T-04 load failure"
	node tests/dev/screenshot.mjs "$dir/T-04-loading.png" "$link" \
		"const i = document.querySelector('#password'); i.value = 'nova-senha-123'; i.dispatchEvent(new Event('input', {bubbles: true})); document.querySelector('button[type=submit]').click();" \
		"$hold_save" || fail "T-04 loading"
	local shot
	for shot in T-03-form T-03-field-error T-03-sent T-03-loading T-04-form T-04-field-error T-04-invalid \
		T-04-verifying T-04-load-failure T-04-loading; do
		[ -s "$dir/$shot.png" ] || fail "$shot.png missing"
	done
	echo "screenshots in $dir"
}

# ---- item 0008: delete account ----------------------------------------------

# The account and everything of it leaves the running PostgreSQL in the request, and the
# email is free for a new account (AC 1, AC 2, AC 4, RNF-23).
test_exec_account_deletion() {
	load_env
	stack_up
	go -C api tool goose -dir migrations postgres "$DATABASE_URL" up >/dev/null || fail "migrate"
	start_go api
	start_go worker
	local p
	for p in api worker; do wait_code "$(health_url $p)/readyz" 200 20; done

	local email="delete-$(date +%s)-$RANDOM@x.com" api="http://${API_HTTP_ADDR}" jar code
	jar="$(mktemp)"
	code="$(http_code "$api/api/users" -c "$jar" -X POST -H 'Content-Type: application/json' \
		-d "{\"email\":\"$email\",\"password\":\"12345678\"}")"
	[ "$code" = 201 ] || fail "sign up answered $code"
	# A password reset link and a failed login, so every table of the account has a row.
	code="$(http_code "$api/api/password_resets" -X POST -H 'Content-Type: application/json' -d "{\"email\":\"$email\"}")"
	[ "$code" = 202 ] || fail "ask for a link answered $code"
	code="$(http_code "$api/api/sessions" -X POST -H 'Content-Type: application/json' \
		-d "{\"email\":\"$email\",\"password\":\"wrong\"}")"
	[ "$code" = 401 ] || fail "the failed login answered $code"

	# The student's id, captured before the deletion: counting the children through a join
	# on users answers 0 once the parent is gone, whether or not the children are.
	local id
	id="$(psql_dev "SELECT id FROM users WHERE email = '$email'")"
	[ -n "$id" ] || fail "no users row before the deletion"
	[ "$(psql_dev "SELECT count(*) FROM login_attempts WHERE email = '$email'")" -ge 1 ] ||
		fail "no login_attempts row before the deletion: the check would prove nothing"
	[ "$(psql_dev "SELECT count(*) FROM sessions WHERE user_id = '$id'")" -ge 1 ] ||
		fail "no sessions row before the deletion"
	local i resets=0
	for ((i = 0; i < 40; i++)); do
		resets="$(psql_dev "SELECT count(*) FROM password_resets WHERE user_id = '$id'")"
		[ "$resets" -ge 1 ] && break
		sleep 0.25
	done
	[ "$resets" -ge 1 ] || fail "the worker wrote no password_resets row within 10 s"

	# A wrong password changes nothing and leaves the login session usable.
	code="$(http_code "$api/api/users/me/deletion" -b "$jar" -X POST -H 'Content-Type: application/json' -d '{"password":"wrong"}')"
	[ "$code" = 422 ] || fail "a wrong password answered $code, want 422"
	[ "$(http_code "$api/api/users/me" -b "$jar")" = 200 ] || fail "the login session died after a wrong password"
	[ "$(psql_dev "SELECT count(*) FROM users WHERE id = '$id'")" = 1 ] || fail "a wrong password deleted the users row"

	code="$(http_code "$api/api/users/me/deletion" -b "$jar" -X POST -H 'Content-Type: application/json' -d '{"password":"12345678"}')"
	[ "$code" = 204 ] || fail "the deletion answered $code, want 204"

	[ "$(psql_dev "SELECT count(*) FROM users WHERE id = '$id'")" = 0 ] || fail "the users row is still there"
	[ "$(psql_dev "SELECT count(*) FROM login_attempts WHERE email = '$email'")" = 0 ] ||
		fail "login_attempts rows are still there"
	[ "$(psql_dev "SELECT count(*) FROM sessions WHERE user_id = '$id'")" = 0 ] ||
		fail "sessions rows are still there"
	[ "$(psql_dev "SELECT count(*) FROM password_resets WHERE user_id = '$id'")" = 0 ] ||
		fail "password_resets rows are still there"
	[ "$(http_code "$api/api/users/me" -b "$jar")" = 401 ] || fail "the cookie still works after the deletion"

	code="$(http_code "$api/api/users" -X POST -H 'Content-Type: application/json' \
		-d "{\"email\":\"$email\",\"password\":\"another-one\"}")"
	[ "$code" = 201 ] || fail "signing up again with the same email answered $code, want 201"
	rm -f "$jar"
}

# Screenshots of every state of T-13 and M-08 at 1440 x 900, to compare with the drawings
# of docs/wireframes.md. Writes them to $SHOTS (default /tmp/ia-study-shots).
test_web_account_screens() {
	load_env
	stack_up
	go -C api tool goose -dir migrations postgres "$DATABASE_URL" up >/dev/null || fail "migrate"
	start_go api
	start_vite
	trap 'cleanup; stop_vite' EXIT
	wait_code "$(health_url api)/readyz" 200 20
	wait_code "http://localhost:5173/entrar" 200 30

	local dir="${SHOTS:-/tmp/ia-study-shots}" web="http://localhost:5173"
	mkdir -p "$dir"
	local email="shots-$(date +%s)-$RANDOM@x.com" code
	code="$(http_code "http://${API_HTTP_ADDR}/api/users" -X POST -H 'Content-Type: application/json' \
		-d "{\"email\":\"$email\",\"password\":\"12345678\"}")"
	[ "$code" = 201 ] || fail "sign up answered $code"

	# T-13 is behind the login and every run of screenshot.mjs is a fresh Chrome, so the
	# session cookie is handed to it rather than left in a profile for the next process
	# to find: Chrome flushes its cookie jar on its own schedule, and a lost session
	# renders the login screen instead of T-13.
	local jar
	jar="$(mktemp)"
	code="$(http_code "http://${API_HTTP_ADDR}/api/sessions" -c "$jar" -X POST -H 'Content-Type: application/json' \
		-d "{\"email\":\"$email\",\"password\":\"12345678\"}")"
	[ "$code" = 201 ] || fail "log in answered $code"
	SESSION_COOKIE="$(awk '$6 == "session" { print $7 }' "$jar")"
	export SESSION_COOKIE
	rm -f "$jar"
	[ -n "$SESSION_COOKIE" ] || fail "no session cookie to hand to the browser"
	trap 'cleanup; stop_vite; unset SESSION_COOKIE' EXIT

	# Every shot ends by requiring a selector only its own state shows, so a screenshot of
	# the wrong screen fails the proof instead of being saved. screenshot.mjs awaits the
	# script and fails on a throw, which is what carries the requirement.
	local prelude="const need = async (sel, what) => {
			for (let i = 0; i < 40; i++) {
				if (document.querySelector(sel)) return document.querySelector(sel);
				await new Promise(r => setTimeout(r, 100));
			}
			throw new Error('not in the ' + what + ' state: no ' + sel);
		};"
	# Typing and submitting are separated by a turn of the event loop: the submit button is
	# disabled while the field is empty, and a click on a disabled button does nothing
	# silently, which would leave two states looking the same.
	local open_modal="(await need('.danger button', 'T-13 ready')).click();"
	local type_password="const i = await need('#deletion-password', 'M-08 open'); i.value = 'senha-errada'; i.dispatchEvent(new Event('input', {bubbles: true}));"
	local submit="await new Promise(r => setTimeout(r, 200));
		const b = document.querySelector('.modal-actions button[type=submit]');
		if (b.disabled) throw new Error('the submit button is still disabled');
		b.click();"
	local wrap_open="(async () => { $prelude $open_modal $type_password"
	# The transient states, held by a preload script. The logged-in layout asks for
	# /users/me too and renders nothing until it answers, so holding every call would
	# capture the layout's own state and not T-13's: the first call goes through and only
	# the screen's own, the second, is held or failed.
	local me="const isMe = u => String(u.url || u).includes('/users/me') && !String(u.url || u).includes('deletion');"
	local hold="$me let n = 0; const f = window.fetch;
		window.fetch = (i, o) => isMe(i) && ++n >= 2 ? new Promise(() => {}) : f(i, o);"
	local fail_me="$me let n = 0; const f = window.fetch;
		window.fetch = (i, o) => isMe(i) && ++n >= 2 ? Promise.reject(new TypeError('Failed to fetch')) : f(i, o);"
	local hold_delete="const f = window.fetch; window.fetch = (i, o) => String(i.url || i).includes('deletion') ? new Promise(() => {}) : f(i, o);"

	node tests/dev/screenshot.mjs "$dir/T-13-ready.png" "$web/conta" \
		"(async () => { $prelude await need('.danger button', 'T-13 ready'); })()" || fail "T-13 ready"
	# The header proves the layout resolved, so the state captured is the screen's own.
	node tests/dev/screenshot.mjs "$dir/T-13-loading.png" "$web/conta" \
		"(async () => { $prelude await need('.app-header', 'logged-in layout'); await need('[role=status]', 'T-13 loading'); })()" "$hold" ||
		fail "T-13 loading"
	node tests/dev/screenshot.mjs "$dir/T-13-failed.png" "$web/conta" \
		"(async () => { $prelude await need('.app-header', 'logged-in layout'); await need('.account [role=alert]', 'T-13 failure'); })()" "$fail_me" ||
		fail "T-13 failure"
	node tests/dev/screenshot.mjs "$dir/M-08-empty.png" "$web/conta" \
		"(async () => { $prelude $open_modal await need('dialog[open]', 'M-08 empty'); })()" || fail "M-08 empty"
	node tests/dev/screenshot.mjs "$dir/M-08-shown.png" "$web/conta" \
		"$wrap_open document.querySelector('.modal .field-action').click();
		 await new Promise(r => setTimeout(r, 200));
		 if (document.querySelector('#deletion-password').type !== 'text') throw new Error('the password is still hidden');
		 })()" || fail "M-08 password shown"
	node tests/dev/screenshot.mjs "$dir/M-08-field-error.png" "$web/conta" \
		"$wrap_open $submit const e = await need('.field-error', 'M-08 field error');
		 if (e.textContent.trim() !== 'Senha incorreta.') throw new Error('the field error reads ' + e.textContent);
		 })()" || fail "M-08 field error"
	node tests/dev/screenshot.mjs "$dir/M-08-deleting.png" "$web/conta" \
		"$wrap_open $submit await need('.modal-actions button[aria-busy=true]', 'M-08 in flight'); })()" "$hold_delete" ||
		fail "M-08 in flight"

	# Seven states means seven different pictures: a script that silently did nothing
	# would otherwise leave seven copies of the same screen and still pass.
	local shot sum sums=""
	for shot in T-13-loading T-13-failed T-13-ready M-08-empty M-08-deleting M-08-field-error M-08-shown; do
		[ -s "$dir/$shot.png" ] || fail "$shot.png missing"
		sum="$(cksum < "$dir/$shot.png" | cut -d' ' -f1)"
		case " $sums " in *" $sum "*) fail "$shot.png is a copy of another state" ;; esac
		sums="$sums $sum"
	done
	echo "screenshots in $dir"
}

# ---- 0009: subjects ---------------------------------------------------------

# api_call <jar> <method> <path> [json]: echoes the status code and writes the body to
# $API_BODY_FILE, which api_body reads. The subject proofs read ids and cursors out of
# the answers, and a variable set here would not survive: every caller takes the code
# through a command substitution, which is a subshell.
API_BODY_FILE=""
api_call() {
	local jar="$1" method="$2" path="$3" data="${4:-}"
	if [ -n "$data" ]; then
		curl -s -o "$API_BODY_FILE" -w '%{http_code}' --max-time 10 -b "$jar" -X "$method" \
			-H 'Content-Type: application/json' -d "$data" "http://${API_HTTP_ADDR}$path"
	else
		curl -s -o "$API_BODY_FILE" -w '%{http_code}' --max-time 10 -b "$jar" -X "$method" \
			"http://${API_HTTP_ADDR}$path"
	fi
}

# api_body: the body of the last api_call.
api_body() { cat "$API_BODY_FILE"; }

# signup_jar <jar>: a fresh student, logged in, with its cookie in the jar.
signup_jar() {
	local code
	code="$(http_code "http://${API_HTTP_ADDR}/api/users" -c "$1" -X POST -H 'Content-Type: application/json' \
		-d "{\"email\":\"subjects-$(date +%s)-$RANDOM@x.com\",\"password\":\"12345678\"}")"
	[ "$code" = 201 ] || fail "sign up answered $code"
}

# The subjects of a student against the stack make dev starts: the create and its
# duplicate rule, the search, the walk through the pages, the rename and the isolation.
test_exec_subjects_api() {
	load_env
	stack_up
	go -C api tool goose -dir migrations postgres "$DATABASE_URL" up >/dev/null || fail "migrate"
	start_go api
	wait_code "$(health_url api)/readyz" 200 20

	local mine theirs code id
	API_BODY_FILE="$(mktemp)"
	mine="$(mktemp)"
	theirs="$(mktemp)"
	signup_jar "$mine"
	signup_jar "$theirs"

	# Two subjects. The spaces around the name are trimmed and the accents are kept.
	code="$(api_call "$mine" POST /api/subjects '{"name":"  Gestão e Qualidade de Software  "}')"
	[ "$code" = 201 ] || fail "the create answered $code: $(api_body)"
	id="$(api_body | jq -r .id)"
	[ "$(api_body | jq -r .name)" = "Gestão e Qualidade de Software" ] ||
		fail "the created name is not the trimmed text: $(api_body)"
	code="$(api_call "$mine" POST /api/subjects '{"name":"Banco de Dados"}')"
	[ "$code" = 201 ] || fail "the second create answered $code: $(api_body)"

	# The same name ignoring case and accents is the same name.
	code="$(api_call "$mine" POST /api/subjects '{"name":"gestao e QUALIDADE de software"}')"
	[ "$code" = 409 ] || fail "the duplicate answered $code, want 409: $(api_body)"
	[ "$(api_body | jq -r .code)" = subject_name_taken ] || fail "the duplicate answered $(api_body)"

	# Part of a name, without accents, in any order of the terms.
	code="$(api_call "$mine" GET "/api/subjects?q=qualidade%20gestao")"
	[ "$code" = 200 ] || fail "the search answered $code: $(api_body)"
	[ "$(api_body | jq -r '.items | length')" = 1 ] || fail "the search answered $(api_body)"
	[ "$(api_body | jq -r '.items[0].id')" = "$id" ] || fail "the search found another subject: $(api_body)"

	# One item per page until the cursor runs out, with nothing repeated and nothing skipped.
	local seen="" cursor="" path="/api/subjects?limit=1" page item
	for ((page = 0; page < 10; page++)); do
		code="$(api_call "$mine" GET "$path")"
		[ "$code" = 200 ] || fail "page $page answered $code: $(api_body)"
		[ "$(api_body | jq -r '.items | length')" = 1 ] ||
			fail "page $page carried $(api_body | jq -r '.items | length') items, want 1"
		item="$(api_body | jq -r '.items[0].id')"
		case " $seen " in *" $item "*) fail "page $page repeated $item" ;; esac
		seen="$seen $item"
		cursor="$(api_body | jq -r '.next_cursor // empty')"
		[ -n "$cursor" ] || break
		path="/api/subjects?limit=1&cursor=$cursor"
	done
	[ -z "$cursor" ] || fail "the walk never reached the last page"
	[ "$(echo $seen | wc -w | tr -d " ")" = 2 ] || fail "the walk saw $(echo $seen | wc -w | tr -d " ") subjects, want 2"

	# The rename, and the subject read back by its id.
	code="$(api_call "$mine" PATCH "/api/subjects/$id" '{"name":"Qualidade de Software"}')"
	[ "$code" = 200 ] || fail "the rename answered $code: $(api_body)"
	[ "$(api_body | jq -r .name)" = "Qualidade de Software" ] || fail "the rename answered $(api_body)"
	code="$(api_call "$mine" GET "/api/subjects/$id")"
	[ "$code" = 200 ] || fail "reading it back answered $code: $(api_body)"
	[ "$(api_body | jq -r .name)" = "Qualidade de Software" ] || fail "the name read back is $(api_body)"

	# Another student's id is not found, exactly as an id nobody has (RNF-18).
	code="$(api_call "$theirs" GET "/api/subjects/$id")"
	[ "$code" = 404 ] || fail "another student's subject answered $code, want 404: $(api_body)"
	[ "$(api_body | jq -r .code)" = not_found ] || fail "the isolation answer is $(api_body)"
	code="$(api_call "$theirs" PATCH "/api/subjects/$id" '{"name":"Roubada"}')"
	[ "$code" = 404 ] || fail "renaming another student's subject answered $code, want 404"
	[ "$(api_call "$mine" GET "/api/subjects/$id")" = 200 ] || fail "the subject did not survive the attempt"
	[ "$(api_body | jq -r .name)" = "Qualidade de Software" ] || fail "the name changed: $(api_body)"

	rm -f "$mine" "$theirs"
}

# shot_cookie <jar>: hands the jar's login session to the next Chrome. Each run is a
# fresh browser with no cookies of its own, so the session travels per shot.
shot_cookie() {
	SESSION_COOKIE="$(awk '$6 == "session" { print $7 }' "$1")"
	export SESSION_COOKIE
	[ -n "$SESSION_COOKIE" ] || fail "no session cookie to hand to the browser"
}

# The prelude every shot script shares: it waits for a selector only its own state
# renders, so a screenshot of the wrong screen fails the proof instead of being saved.
shot_prelude() {
	echo "const need = async (sel, what) => {
			for (let i = 0; i < 40; i++) {
				if (document.querySelector(sel)) return document.querySelector(sel);
				await new Promise(r => setTimeout(r, 100));
			}
			throw new Error('not in the ' + what + ' state: no ' + sel);
		};
		const layout = () => need('.app-header', 'logged-in layout');
		const type = async (sel, value) => {
			const i = await need(sel, 'the field ' + sel);
			i.value = value;
			i.dispatchEvent(new Event('input', { bubbles: true }));
			await new Promise(r => setTimeout(r, 200));
			return i;
		};
		const submit = async () => {
			const b = document.querySelector('dialog[open] .modal-actions button[type=submit]');
			if (b.disabled) throw new Error('the submit button is still disabled');
			b.click();
		};"
}

# Screenshots of every state of T-05 and M-01 at 1440 x 900, to compare with the drawings
# of docs/wireframes.md. Writes them to $SHOTS (default /tmp/ia-study-shots).
test_web_subject_screens() {
	load_env
	stack_up
	go -C api tool goose -dir migrations postgres "$DATABASE_URL" up >/dev/null || fail "migrate"
	start_go api
	start_vite
	trap 'cleanup; stop_vite; unset SESSION_COOKIE' EXIT
	wait_code "$(health_url api)/readyz" 200 20
	wait_code "http://localhost:5173/entrar" 200 30

	local dir="${SHOTS:-/tmp/ia-study-shots}" web="http://localhost:5173"
	mkdir -p "$dir"

	# One student with no subject for the empty state, and one with two for the rest.
	local fresh stocked
	API_BODY_FILE="$(mktemp)"
	fresh="$(mktemp)"
	stocked="$(mktemp)"
	signup_jar "$fresh"
	signup_jar "$stocked"
	[ "$(api_call "$stocked" POST /api/subjects '{"name":"Gestão e Qualidade de Software"}')" = 201 ] ||
		fail "the first subject of the shots: $(api_body)"
	[ "$(api_call "$stocked" POST /api/subjects '{"name":"Banco de Dados"}')" = 201 ] ||
		fail "the second subject of the shots: $(api_body)"

	local prelude
	prelude="$(shot_prelude)"
	# The transient states, held by a preload script. The logged-in layout asks for
	# /users/me, which must go through, or the shot would capture the layout's own state
	# and not the screen's: only the screen's own call is held or failed.
	local is_list="const isList = r => String(r.url || r).includes('/api/subjects');"
	local is_create="const isCreate = r => isList(r) && (r.method || '') === 'POST';"
	local hold_list="$is_list const f = window.fetch; window.fetch = (i, o) => isList(i) ? new Promise(() => {}) : f(i, o);"
	local fail_list="$is_list const f = window.fetch; window.fetch = (i, o) => isList(i) ? Promise.reject(new TypeError('Failed to fetch')) : f(i, o);"
	local hold_create="$is_list $is_create const f = window.fetch; window.fetch = (i, o) => isCreate(i) ? new Promise(() => {}) : f(i, o);"

	# The student with no subject: the three steps and the one way to create.
	shot_cookie "$fresh"
	node tests/dev/screenshot.mjs "$dir/T-05-empty.png" "$web/" \
		"(async () => { $prelude await layout(); await need('.start', 'T-05 empty'); })()" || fail "T-05 empty"

	shot_cookie "$stocked"
	node tests/dev/screenshot.mjs "$dir/T-05-list.png" "$web/" \
		"(async () => { $prelude await layout(); await need('.row-link', 'T-05 list'); })()" || fail "T-05 list"
	node tests/dev/screenshot.mjs "$dir/T-05-loading.png" "$web/" \
		"(async () => { $prelude await layout(); await need('.list[aria-label=\"Carregando as disciplinas\"]', 'T-05 loading'); })()" \
		"$hold_list" || fail "T-05 loading"
	node tests/dev/screenshot.mjs "$dir/T-05-failed.png" "$web/" \
		"(async () => { $prelude await layout(); await need('.subjects [role=alert]', 'T-05 failure'); })()" \
		"$fail_list" || fail "T-05 failure"
	node tests/dev/screenshot.mjs "$dir/T-05-search-empty.png" "$web/" \
		"(async () => { $prelude await need('.row-link', 'T-05 list');
		 await type('#subject-search', 'zzz');
		 const p = await need('.nothing', 'T-05 search without result');
		 if (!p.textContent.includes(\"'zzz'\")) throw new Error('the message reads ' + p.textContent);
		 })()" || fail "T-05 search without result"

	# M-01, opened from T-05 to create.
	local open_modal="(await need('.title-row .button-primary', 'T-05 list')).click();
		 await need('dialog[open]', 'M-01 open');"
	node tests/dev/screenshot.mjs "$dir/M-01-empty.png" "$web/" \
		"(async () => { $prelude $open_modal
		 const t = document.querySelector('dialog[open] h2').textContent.trim();
		 if (t !== 'Nova disciplina') throw new Error('the modal is titled ' + t);
		 if (!document.querySelector('dialog[open] .modal-actions button[type=submit]').disabled)
			throw new Error('Salvar is enabled with an empty field');
		 })()" || fail "M-01 empty"
	node tests/dev/screenshot.mjs "$dir/M-01-saving.png" "$web/" \
		"(async () => { $prelude $open_modal
		 await type('dialog[open] input[name=name]', 'Redes de Computadores');
		 await submit();
		 await need('.modal-actions button[aria-busy=true]', 'M-01 saving');
		 })()" "$hold_create" || fail "M-01 saving"
	node tests/dev/screenshot.mjs "$dir/M-01-name-taken.png" "$web/" \
		"(async () => { $prelude $open_modal
		 await type('dialog[open] input[name=name]', 'gestao e qualidade de software');
		 await submit();
		 const e = await need('.field-error', 'M-01 name taken');
		 if (e.textContent.trim() !== 'Você já tem uma disciplina com este nome.')
			throw new Error('the field error reads ' + e.textContent);
		 })()" || fail "M-01 name taken"

	# The create that works: the notice in the layout's live region.
	node tests/dev/screenshot.mjs "$dir/T-05-notice.png" "$web/" \
		"(async () => { $prelude $open_modal
		 await type('dialog[open] input[name=name]', 'Redes $(date +%s)');
		 await submit();
		 const n = await need('[role=status] .notice-text', 'T-05 with the notice');
		 if (n.textContent.trim() !== 'Disciplina criada') throw new Error('the notice reads ' + n.textContent);
		 if (!document.querySelector('.row-link.highlighted')) throw new Error('no row is highlighted');
		 })()" || fail "T-05 notice"

	shots_differ "$dir" T-05-loading T-05-empty T-05-list T-05-failed T-05-search-empty \
		M-01-empty M-01-saving M-01-name-taken T-05-notice
	rm -f "$fresh" "$stocked"
	echo "screenshots in $dir"
}

# Screenshots of every state of T-06 and of M-01 opened to rename.
test_web_subject_detail_screens() {
	load_env
	stack_up
	go -C api tool goose -dir migrations postgres "$DATABASE_URL" up >/dev/null || fail "migrate"
	start_go api
	start_vite
	trap 'cleanup; stop_vite; unset SESSION_COOKIE' EXIT
	wait_code "$(health_url api)/readyz" 200 20
	wait_code "http://localhost:5173/entrar" 200 30

	local dir="${SHOTS:-/tmp/ia-study-shots}" web="http://localhost:5173"
	mkdir -p "$dir"

	local jar id
	API_BODY_FILE="$(mktemp)"
	jar="$(mktemp)"
	signup_jar "$jar"
	[ "$(api_call "$jar" POST /api/subjects '{"name":"Gestão e Qualidade de Software"}')" = 201 ] ||
		fail "the subject of the shots: $(api_body)"
	id="$(api_body | jq -r .id)"
	shot_cookie "$jar"

	local prelude is_one hold_one fail_one
	prelude="$(shot_prelude)"
	is_one="const isOne = r => String(r.url || r).includes('/api/subjects/');"
	hold_one="$is_one const f = window.fetch; window.fetch = (i, o) => isOne(i) ? new Promise(() => {}) : f(i, o);"
	fail_one="$is_one const f = window.fetch; window.fetch = (i, o) => isOne(i) ? Promise.reject(new TypeError('Failed to fetch')) : f(i, o);"

	node tests/dev/screenshot.mjs "$dir/T-06-ready.png" "$web/disciplinas/$id" \
		"(async () => { $prelude await layout();
		 const h = await need('.title-row h1', 'T-06 ready');
		 if (h.textContent.trim() !== 'Gestão e Qualidade de Software') throw new Error('the title reads ' + h.textContent);
		 })()" || fail "T-06 ready"
	# The list of frame 9:334, with one PDF in each state it draws. The worker does not
	# run in this test, so a PDF stays processing by itself and the two terminal states
	# are written straight into the database.
	local pdf
	pdf="$(mktemp -t ia-study-XXXXXX).pdf"
	go -C api run ./internal/testsupport/genpdf -pages 24 -out "$pdf" || fail "build the PDF of the shots"
	local name
	for name in aula-01-introducao.pdf aula-02-qualidade.pdf aula-03-metricas.pdf; do
		[ "$(curl -s -o /dev/null -w '%{http_code}' -b "$jar" -X POST \
			"http://${API_HTTP_ADDR}/api/subjects/$id/documents" -F "file=@$pdf;filename=$name")" = 201 ] ||
			fail "upload $name for the shots"
	done
	rm -f "$pdf"
	# Scoped to the subject this run created: by name alone the statement would also hit
	# the rows of every earlier run and abort on documents_page_count_with_status.
	psql_dev "UPDATE documents SET status = 'ready', page_count = 24
		WHERE subject_id = '$id' AND name = 'aula-01-introducao.pdf'" >/dev/null
	psql_dev "UPDATE documents SET status = 'rejected', rejection_reason = 'scanned'
		WHERE subject_id = '$id' AND name = 'aula-02-qualidade.pdf'" >/dev/null

	node tests/dev/screenshot.mjs "$dir/T-06-list.png" "$web/disciplinas/$id" \
		"(async () => { $prelude await layout();
		 await need('.list', 'T-06 list');
		 const rows = [...document.querySelectorAll('.list li')].map(li => ({
		   name: li.querySelector('.name')?.textContent.trim(),
		   detail: li.querySelector('.detail')?.textContent.trim(),
		   badge: li.querySelector('.badge')?.textContent.trim()
		 }));
		 if (rows.length !== 3) throw new Error('the list holds ' + rows.length + ' rows');
		 const rejected = rows.find(r => r.badge === 'recusado');
		 const processing = rows.find(r => r.badge === 'processando');
		 const ready = rows.find(r => r.detail === '24 páginas');
		 if (!rejected || !processing || !ready) throw new Error('states drawn: ' + JSON.stringify(rows));
		 if (rows[0].badge !== 'recusado') throw new Error('the rejected PDF is not first: ' + JSON.stringify(rows));
		 })()" || fail "T-06 list"

	node tests/dev/screenshot.mjs "$dir/T-06-loading.png" "$web/disciplinas/$id" \
		"(async () => { $prelude await layout(); await need('.waiting-title', 'T-06 loading'); })()" \
		"$hold_one" || fail "T-06 loading"
	node tests/dev/screenshot.mjs "$dir/T-06-failed.png" "$web/disciplinas/$id" \
		"(async () => { $prelude await layout(); await need('.subject [role=alert]', 'T-06 failure'); })()" \
		"$fail_one" || fail "T-06 failure"
	# A uuid no subject has answers exactly as another student's would.
	node tests/dev/screenshot.mjs "$dir/T-06-not-found.png" "$web/disciplinas/0192f0c4-6b1e-7c3a-9a55-2b8f1d0e4cff" \
		"(async () => { $prelude await layout();
		 const h = await need('h1', 'T-06 not found');
		 if (h.textContent.trim() !== 'Não encontrado') throw new Error('the title reads ' + h.textContent);
		 })()" || fail "T-06 not found"
	node tests/dev/screenshot.mjs "$dir/M-01-rename.png" "$web/disciplinas/$id" \
		"(async () => { $prelude await need('.menu button', 'T-06 ready');
		 document.querySelector('.menu button').click();
		 (await need('.menu-items button', 'the ⋯ menu open')).click();
		 await need('dialog[open]', 'M-01 open');
		 const t = document.querySelector('dialog[open] h2').textContent.trim();
		 if (t !== 'Renomear') throw new Error('the modal is titled ' + t);
		 const i = document.querySelector('dialog[open] input[name=name]');
		 if (i.value !== 'Gestão e Qualidade de Software') throw new Error('the field holds ' + i.value);
		 })()" || fail "M-01 rename"

	shots_differ "$dir" T-06-loading T-06-ready T-06-list T-06-not-found T-06-failed M-01-rename
	rm -f "$jar"
	echo "screenshots in $dir"
}

# shots_differ <dir> <name>...: every named shot is a non-empty PNG and no two are the
# same picture. A script that silently did nothing would otherwise leave copies of one
# screen and still pass.
shots_differ() {
	local dir="$1" shot sum sums=""
	shift
	for shot in "$@"; do
		[ -s "$dir/$shot.png" ] || fail "$shot.png missing"
		sum="$(cksum < "$dir/$shot.png" | cut -d' ' -f1)"
		case " $sums " in *" $sum "*) fail "$shot.png is a copy of another state" ;; esac
		sums="$sums $sum"
	done
}

# ---- item 0011: send and list PDFs -------------------------------------------

# documents_stack brings up the DEV stack with the api and the worker, and answers the
# cookie of a student who has one subject. The PDFs need both processes: the api stores
# the object and queues the job, the worker extracts the text.
documents_stack() {
	load_env
	stack_up
	go -C api tool goose -dir migrations postgres "$DATABASE_URL" up >/dev/null || fail "migrate"
	start_go api
	start_go worker
	local p
	for p in api worker; do wait_code "$(health_url $p)/readyz" 200 20; done
}

# A PDF at the page limit of RNF-07 is ready within the 10 s of RNF-05, measured from the
# answer of the upload, in the DEV stack with the real storage and the real pdftotext
# (item 0011, AC 18).
test_document_ready_under_10s() {
	documents_stack
	local api="http://${API_HTTP_ADDR}" email="pdf-$(date +%s)-$RANDOM@x.com" jar code
	jar="$(mktemp)"
	code="$(http_code "$api/api/users" -c "$jar" -X POST -H 'Content-Type: application/json' \
		-d "{\"email\":\"$email\",\"password\":\"12345678\"}")"
	[ "$code" = 201 ] || fail "sign up answered $code"
	local subject
	subject="$(curl -s -b "$jar" -X POST "$api/api/subjects" -H 'Content-Type: application/json' \
		-d '{"name":"Gestão e Qualidade de Software"}' | jq -r .id)"
	[ -n "$subject" ] && [ "$subject" != null ] || fail "no subject created"

	local pdf="$(mktemp -t ia-study-XXXXXX).pdf"
	go -C api run ./internal/testsupport/genpdf -pages 300 -out "$pdf" || fail "build the 300-page PDF"
	[ "$(wc -c < "$pdf")" -le $((20 * 1024 * 1024)) ] || fail "the fixture is over the 20 MB of RNF-07"

	local answer id status started elapsed
	answer="$(curl -s -b "$jar" -X POST "$api/api/subjects/$subject/documents" -F "file=@$pdf")"
	started="$(date +%s%N)"
	id="$(echo "$answer" | jq -r .id)"
	[ -n "$id" ] && [ "$id" != null ] || fail "the upload answered $answer"
	[ "$(echo "$answer" | jq -r .status)" = processing ] || fail "the upload answered $answer, want processing"

	local i
	for ((i = 0; i < 120; i++)); do
		status="$(curl -s -b "$jar" "$api/api/documents/$id" | jq -r .status)"
		[ "$status" != processing ] && break
		sleep 0.25
	done
	elapsed=$((($(date +%s%N) - started) / 1000000))
	rm -f "$pdf"
	[ "$status" = ready ] || fail "the PDF is $status after ${elapsed} ms, want ready"
	[ "$elapsed" -le 10000 ] || fail "the PDF took ${elapsed} ms to be ready, want at most 10000 (RNF-05)"
	local pages
	pages="$(curl -s -b "$jar" "$api/api/documents/$id" | jq -r .page_count)"
	[ "$pages" = 300 ] || fail "page_count is $pages, want 300"
	echo "ready in ${elapsed} ms"
}

# The worker a developer starts from .env.example serves the documents queue: without it
# every upload would stay processing for ever (item 0011, door 4).
test_worker_serves_documents_queue() {
	grep -qE '^WORKER_QUEUES=.*documents=' .env.example || fail ".env.example does not ask for the documents queue"
	documents_stack
	local i queues=
	for ((i = 0; i < 40; i++)); do
		queues="$(psql_dev "SELECT string_agg(name, ',' ORDER BY name) FROM river_queue")"
		case ",$queues," in *,documents,*) break ;; esac
		sleep 0.25
	done
	case ",$queues," in
	*,documents,*) ;;
	*) fail "the worker reports the queues '$queues' after 10 s, want the documents queue among them" ;;
	esac
}

# ---- questions worker (feature quiz-preparation) ----------------------------

# The second worker process ADR-0008 fixed, which item 0017 raises: it serves only the
# quiz_preparation queue, with the 10 slots ADR-0024 confirmed, so a burst of
# preparations of up to 47 s each never puts the PDF a student is waiting for behind
# them. What it does with a job is proven with the fake generator, because the AI is
# never called in a test (ADR-0017); what is proven here is that the process exists in
# the DEV environment and reports that queue.
test_worker_serves_quiz_preparation_queue() {
	grep -qE '^WORKER_QUESTIONS_QUEUES=quiz_preparation=10$' .env.example ||
		fail ".env.example does not ask the worker of questions for quiz_preparation=10"
	grep -q 'worker-questions:' compose.yaml ||
		fail "compose.yaml has no worker-questions service, so the app profile raises one worker and not two"
	# The dev loop runs from source, where compose's app profile raises nothing: the
	# target has to be there, and `dev` has to run it beside the other three. Without it
	# a preparation is enqueued and nobody ever takes it.
	grep -qE '^worker-questions:' Makefile ||
		fail "the Makefile has no worker-questions target, so make dev leaves quiz_preparation unserved"
	awk '/^dev:/ {found = 1} found && /\$\(MAKE\).*-j/ {print; exit}' Makefile |
		grep -q 'worker-questions' ||
		fail "make dev does not raise the worker of questions beside the api, the worker of PDFs and the front-end"

	load_env
	stack_up
	go -C api tool goose -dir migrations postgres "$DATABASE_URL" up >/dev/null || fail "migrate"
	# A process of its own, with the queue and the health address of the worker of
	# questions, beside the worker of PDFs the other proofs start.
	local bin="$ROOT/api/.bin/worker"
	go -C api build -o "$bin" ./cmd/worker || fail "build worker"
	WORKER_QUEUES="$WORKER_QUESTIONS_QUEUES" WORKER_HEALTH_ADDR="$WORKER_QUESTIONS_HEALTH_ADDR" \
		"$bin" >"/tmp/ia-study-worker-questions.log" 2>&1 &
	PIDS+=("$!")
	wait_code "http://${WORKER_QUESTIONS_HEALTH_ADDR}/readyz" 200 20

	local i queues= slots=
	for ((i = 0; i < 40; i++)); do
		queues="$(psql_dev "SELECT string_agg(name, ',' ORDER BY name) FROM river_queue")"
		case ",$queues," in *,quiz_preparation,*) break ;; esac
		sleep 0.25
	done
	case ",$queues," in
	*,quiz_preparation,*) ;;
	*) fail "the worker of questions reports the queues '$queues' after 10 s, want quiz_preparation among them" ;;
	esac
	# The slots are the ADR's: a number read from the configuration and not from a
	# literal in the code.
	slots="$(grep -oE 'quiz_preparation=[0-9]+' <<<"$WORKER_QUESTIONS_QUEUES" | cut -d= -f2)"
	[ "$slots" = 10 ] || fail "the worker of questions serves quiz_preparation with $slots slots, want the 10 of ADR-0024"
}

# A worker that serves quiz_preparation and carries no provider configuration refuses to
# start, instead of taking a job it cannot finish and leaving a preparation running for
# ever (ADR-0008, item 0017).
test_worker_questions_refuses_without_a_key() {
	load_env
	local bin="$ROOT/api/.bin/worker" out=
	go -C api build -o "$bin" ./cmd/worker || fail "build worker"
	out="$(ANTHROPIC_API_KEY= WORKER_QUEUES="$WORKER_QUESTIONS_QUEUES" \
		WORKER_HEALTH_ADDR="$WORKER_QUESTIONS_HEALTH_ADDR" "$bin" 2>&1)" && \
		fail "the worker of questions started with no provider key"
	grep -q 'ANTHROPIC_API_KEY' <<<"$out" ||
		fail "the refusal does not name the missing key: $out"
}

# ---- events channel (feature events-channel) --------------------------------

# The two terms the channel adds to the ubiquitous language (CLAUDE.md).
test_docs_glossary_events() {
	grep -q '^| \*\*Canal de eventos\*\* | `events` |' docs/glossary.md ||
		fail "docs/glossary.md does not name the canal de eventos with its code"
	grep -q '^| \*\*Evento\*\* | `document.updated` |' docs/glossary.md ||
		fail "docs/glossary.md does not name the evento with its code"
}

# events_pdf <jar> <subject> <pages>: sends a PDF and answers its id.
events_pdf() {
	local jar="$1" subject="$2" pages="$3" pdf answer id
	pdf="$(mktemp -t ia-study-XXXXXX).pdf"
	go -C api run ./internal/testsupport/genpdf -pages "$pages" -out "$pdf" >&2 || fail "build the PDF"
	answer="$(curl -s -b "$jar" -X POST "http://${API_HTTP_ADDR}/api/subjects/$subject/documents" -F "file=@$pdf")"
	rm -f "$pdf"
	id="$(echo "$answer" | jq -r .id)"
	[ -n "$id" ] && [ "$id" != null ] || fail "the upload answered $answer"
	echo "$id"
}

# events_subject <jar>: a student with one subject; answers the subject id.
events_subject() {
	local jar="$1" id
	signup_jar "$jar"
	id="$(curl -s -b "$jar" -X POST "http://${API_HTTP_ADDR}/api/subjects" \
		-H 'Content-Type: application/json' -d '{"name":"Gestão e Qualidade de Software"}' | jq -r .id)"
	[ -n "$id" ] && [ "$id" != null ] || fail "no subject created"
	echo "$id"
}

# events_ready <jar> <document>: waits until the PDF leaves processing.
events_ready() {
	local i status
	for ((i = 0; i < 120; i++)); do
		status="$(curl -s -b "$1" "http://${API_HTTP_ADDR}/api/documents/$2" | jq -r .status)"
		[ "$status" != processing ] && return 0
		sleep 0.25
	done
	fail "the PDF $2 is still processing after 30 s"
}

# The channel of one student never carries another student's event (RNF-18, item 0012).
# Her own event has to arrive in the same run: a channel that carries nothing at all
# would otherwise pass this proof.
test_events_isolated_by_owner() {
	documents_stack
	local ana bob ana_subject bob_subject stream listening i
	ana="$(mktemp)"
	bob="$(mktemp)"
	ana_subject="$(events_subject "$ana")"
	bob_subject="$(events_subject "$bob")"

	stream="$(mktemp)"
	curl -sN -b "$ana" "http://${API_HTTP_ADDR}/api/events" >"$stream" &
	listening=$!
	for ((i = 0; i < 40; i++)); do
		grep -q 'retry: 3000' "$stream" && break
		sleep 0.25
	done
	grep -q 'retry: 3000' "$stream" || fail "her channel did not open: $(cat "$stream")"

	local his hers
	his="$(events_pdf "$bob" "$bob_subject" 2)"
	events_ready "$bob" "$his"
	hers="$(events_pdf "$ana" "$ana_subject" 2)"
	events_ready "$ana" "$hers"
	# The event of hers is written after his, so a stream that has hers has had time for
	# his too.
	for ((i = 0; i < 40; i++)); do
		grep -q "$hers" "$stream" && break
		sleep 0.25
	done
	{ kill "$listening" && wait "$listening"; } 2>/dev/null || true

	grep -q "$hers" "$stream" || fail "her own event never arrived: $(cat "$stream")"
	grep -q 'event: document.updated' "$stream" || fail "the stream carries no document.updated frame"
	! grep -q "$his" "$stream" || fail "another student's event arrived: $(cat "$stream")"
	! grep -q "$bob_subject" "$stream" || fail "another student's subject appeared in her stream"
}

# A PDF sent on T-06 shows its page count without the page being reloaded (item 0012,
# AC 8). The worker starts only after the browser is already looking at the processing
# row, so a screen that showed the state of its own first read would fail this proof.
test_web_subject_pdf_ready_live() {
	load_env
	# A worker left behind by another run would take the PDF before the browser ever saw
	# it processing, and the proof would pass without the channel carrying anything.
	if pkill -f "api/.bin/worker" 2>/dev/null; then sleep 1; fi
	stack_up
	go -C api tool goose -dir migrations postgres "$DATABASE_URL" up >/dev/null || fail "migrate"
	start_go api
	start_vite
	trap 'cleanup; stop_vite; pkill -f "api/.bin/worker" 2>/dev/null || true; unset SESSION_COOKIE' EXIT
	wait_code "$(health_url api)/readyz" 200 20
	wait_code "http://localhost:5173/entrar" 200 30

	local jar subject document
	jar="$(mktemp)"
	subject="$(events_subject "$jar")"
	document="$(events_pdf "$jar" "$subject" 2)"
	shot_cookie "$jar"

	# The worker joins eight seconds in, while the browser is on the screen.
	go -C api build -o "$ROOT/api/.bin/worker" ./cmd/worker || fail "build worker"
	(
		sleep 8
		"$ROOT/api/.bin/worker" >/tmp/ia-study-worker-live.log 2>&1
	) &
	PIDS+=("$!")

	local dir="${SHOTS:-/tmp/ia-study-shots}" prelude
	mkdir -p "$dir"
	prelude="$(shot_prelude)"
	node tests/dev/screenshot.mjs "$dir/T-06-live.png" "http://localhost:5173/disciplinas/$subject" \
		"(async () => { $prelude await layout();
		 await need('.list li .badge', 'T-06 with a processing PDF');
		 if (document.querySelector('.list li .badge').textContent.trim() !== 'processando')
		   throw new Error('the row reads ' + document.querySelector('.list li .badge').textContent);
		 const loads = performance.getEntriesByType('navigation').length;
		 for (let i = 0; i < 300; i++) {
		   const detail = document.querySelector('.list li .detail');
		   if (detail && /página/.test(detail.textContent)) {
		     if (document.querySelector('.list li .badge')) throw new Error('the processing badge is still on the row');
		     if (performance.getEntriesByType('navigation').length !== loads) throw new Error('the page reloaded');
		     return;
		   }
		   await new Promise(r => setTimeout(r, 200));
		 }
		 throw new Error('the row never showed the page count: ' + document.querySelector('.list li .detail')?.textContent);
		 })()" || fail "T-06 live update"
}

# The channel comes back on its own: with a PDF processing, the api is restarted and the
# screen still ends up showing the state the database holds, with no reload (item 0012,
# AC 14 and AC 15).
test_web_subject_channel_reconnects() {
	load_env
	# As above: the PDF has to still be processing when the browser opens the screen.
	if pkill -f "api/.bin/worker" 2>/dev/null; then sleep 1; fi
	stack_up
	go -C api tool goose -dir migrations postgres "$DATABASE_URL" up >/dev/null || fail "migrate"
	go -C api build -o "$ROOT/api/.bin/api" ./cmd/api || fail "build api"
	go -C api build -o "$ROOT/api/.bin/worker" ./cmd/worker || fail "build worker"
	"$ROOT/api/.bin/api" >/tmp/ia-study-api.log 2>&1 &
	PIDS+=("$!")
	start_vite
	trap 'cleanup; stop_vite; pkill -f "api/.bin/api" 2>/dev/null || true; pkill -f "api/.bin/worker" 2>/dev/null || true; unset SESSION_COOKIE' EXIT
	wait_code "$(health_url api)/readyz" 200 20
	wait_code "http://localhost:5173/entrar" 200 30

	local jar subject document
	jar="$(mktemp)"
	subject="$(events_subject "$jar")"
	document="$(events_pdf "$jar" "$subject" 2)"
	shot_cookie "$jar"

	# While the browser is on the screen: the api goes away, comes back, and only then
	# does the worker write the new state. The event of that write is one no connection
	# of the old process could have carried.
	(
		sleep 8
		pkill -f "api/.bin/api"
		sleep 4
		"$ROOT/api/.bin/api" >>/tmp/ia-study-api.log 2>&1 &
		sleep 4
		"$ROOT/api/.bin/worker" >/tmp/ia-study-worker-reconnect.log 2>&1
	) &
	PIDS+=("$!")

	local dir="${SHOTS:-/tmp/ia-study-shots}" prelude
	mkdir -p "$dir"
	prelude="$(shot_prelude)"
	node tests/dev/screenshot.mjs "$dir/T-06-reconnected.png" "http://localhost:5173/disciplinas/$subject" \
		"(async () => { $prelude await layout();
		 await need('.list li .badge', 'T-06 with a processing PDF');
		 const loads = performance.getEntriesByType('navigation').length;
		 for (let i = 0; i < 400; i++) {
		   const detail = document.querySelector('.list li .detail');
		   if (detail && /página/.test(detail.textContent)) {
		     if (performance.getEntriesByType('navigation').length !== loads) throw new Error('the page reloaded');
		     return;
		   }
		   await new Promise(r => setTimeout(r, 200));
		 }
		 throw new Error('the row never caught up: ' + document.querySelector('.list li .detail')?.textContent);
		 })()" || fail "T-06 after the api restarted"
}

# ---- deleting a PDF (feature delete-document) --------------------------------

# object_code <document_id>: the HTTP status the storage answers for its object.
object_code() { http_code "$S3_ENDPOINT/$S3_BUCKET/documents/$1.pdf" $(s3_signed); }

# wait_object_gone <document_id> <seconds>: waits until the object is no longer there.
wait_object_gone() {
	local i
	for ((i = 0; i < $2 * 4; i++)); do
		[ "$(object_code "$1")" = 404 ] && return 0
		sleep 0.25
	done
	fail "the object of $1 is still in the bucket after $2 s (last: $(object_code "$1"))"
}

# A PDF deleted on the API leaves the database at once and the storage right after, and
# hands its name back (item 0013, AC 1, AC 6, AC 9).
test_document_delete_removes_object() {
	if pkill -f "api/.bin/worker" 2>/dev/null; then sleep 1; fi
	documents_stack
	local jar subject id
	jar="$(mktemp)"
	subject="$(events_subject "$jar")"
	id="$(events_pdf "$jar" "$subject" 2)"
	events_ready "$jar" "$id"
	[ "$(object_code "$id")" = 200 ] || fail "the upload stored no object for $id"

	local code
	code="$(http_code "http://${API_HTTP_ADDR}/api/documents/$id" -b "$jar" -X DELETE)"
	[ "$code" = 204 ] || fail "the delete answered $code, want 204"
	# The rows are gone the moment the request answers, which is what RNF-23 asks.
	[ "$(http_code "http://${API_HTTP_ADDR}/api/documents/$id" -b "$jar")" = 404 ] ||
		fail "the PDF is still readable after the delete"
	[ "$(psql_dev "SELECT count(*) FROM pages WHERE document_id = '$id'")" = 0 ] ||
		fail "the pages of the deleted PDF are still in the database"

	wait_object_gone "$id" 30

	# And the name is free again (invariant 4, US-10).
	local second
	second="$(events_pdf "$jar" "$subject" 2)"
	[ -n "$second" ] || fail "the name was not free after the delete"
}

# With the storage unreachable, the PDF still leaves the list at once and the job keeps
# trying until the object is gone (item 0013, AC 8; RNF-23).
test_document_delete_retries_without_storage() {
	if pkill -f "api/.bin/worker" 2>/dev/null; then sleep 1; fi
	documents_stack
	local jar subject id
	jar="$(mktemp)"
	subject="$(events_subject "$jar")"
	id="$(events_pdf "$jar" "$subject" 2)"
	events_ready "$jar" "$id"

	# Stopped and not paused: a paused container swallows the connection and the attempt
	# hangs instead of failing, and what this proof is about is the failure being retried.
	docker compose stop seaweedfs >/dev/null 2>&1 || fail "stop the storage"
	trap 'docker compose start seaweedfs >/dev/null 2>&1; cleanup' EXIT

	local code
	code="$(http_code "http://${API_HTTP_ADDR}/api/documents/$id" -b "$jar" -X DELETE)"
	[ "$code" = 204 ] || fail "the delete answered $code with the storage down, want 204"
	[ "$(psql_dev "SELECT count(*) FROM documents WHERE id = '$id'")" = 0 ] ||
		fail "the PDF stayed in the database because the storage was down"

	# The job cannot finish while the storage is down: it is retried, not discarded.
	local i state=
	for ((i = 0; i < 40; i++)); do
		state="$(psql_dev "SELECT state FROM river_job WHERE kind = 'document.delete_object'
			AND args->>'document_id' = '$id'")"
		[ "$state" = retryable ] && break
		sleep 0.5
	done
	[ "$state" = retryable ] || fail "the removal job is '$state' with the storage down, want retryable"

	docker compose start seaweedfs >/dev/null 2>&1 || fail "start the storage"
	wait_object_gone "$id" 180
}

# Deleting an account takes the objects of every PDF it held (item 0013, AC 17; RNF-23).
test_account_deletion_removes_objects() {
	if pkill -f "api/.bin/worker" 2>/dev/null; then sleep 1; fi
	documents_stack
	local jar subject first second
	jar="$(mktemp)"
	subject="$(events_subject "$jar")"
	first="$(events_pdf "$jar" "$subject" 2)"
	second="$(events_pdf "$jar" "$subject" 3)"
	events_ready "$jar" "$first"
	events_ready "$jar" "$second"
	[ "$(object_code "$first")" = 200 ] && [ "$(object_code "$second")" = 200 ] ||
		fail "the uploads stored no objects"

	local code
	code="$(http_code "http://${API_HTTP_ADDR}/api/users/me/deletion" -b "$jar" -X POST \
		-H 'Content-Type: application/json' -d '{"password":"12345678"}')"
	[ "$code" = 204 ] || fail "deleting the account answered $code, want 204"

	wait_object_gone "$first" 30
	wait_object_gone "$second" 30
}

# The browser walks the "⋯" into M-03 and the row goes; then the last PDF goes and the
# screen becomes the invitation of frame 31:1333 (item 0013, AC 10, AC 11, AC 14).
test_web_subject_delete_screens() {
	if pkill -f "api/.bin/worker" 2>/dev/null; then sleep 1; fi
	documents_stack
	start_vite
	trap 'cleanup; stop_vite; pkill -f "api/.bin/worker" 2>/dev/null || true; unset SESSION_COOKIE' EXIT
	wait_code "http://localhost:5173/entrar" 200 30

	local jar subject first second
	jar="$(mktemp)"
	subject="$(events_subject "$jar")"
	first="$(events_pdf "$jar" "$subject" 2)"
	second="$(events_pdf "$jar" "$subject" 3)"
	events_ready "$jar" "$first"
	events_ready "$jar" "$second"
	shot_cookie "$jar"

	local dir="${SHOTS:-/tmp/ia-study-shots}" prelude
	mkdir -p "$dir"
	prelude="$(shot_prelude)"

	# M-03 open over the screen, as the student sees it before confirming.
	node tests/dev/screenshot.mjs "$dir/M-03-apagar-pdf.png" "http://localhost:5173/disciplinas/$subject" \
		"(async () => { $prelude await layout();
		 await need('.list li .menu button', 'T-06 with the row actions');
		 document.querySelector('.list li .menu button').click();
		 const item = await need('.list li .menu-items button', 'the ⋯ menu open');
		 if (item.textContent.trim() !== 'Apagar PDF') throw new Error('the menu offers ' + item.textContent);
		 item.click();
		 const modal = await need('dialog[open]', 'M-03 open');
		 if (!modal.textContent.includes('Apagar')) throw new Error('the modal reads ' + modal.textContent);
		 if (document.activeElement.textContent.trim() !== 'Cancelar')
		   throw new Error('the focus is on ' + document.activeElement.textContent);
		 })()" || fail "M-03"

	# Confirmed: the row goes without the page being reloaded.
	node tests/dev/screenshot.mjs "$dir/T-06-after-delete.png" "http://localhost:5173/disciplinas/$subject" \
		"(async () => { $prelude await layout();
		 const rows = () => document.querySelectorAll('.list li').length;
		 const before = rows();
		 if (before !== 2) throw new Error('the list holds ' + before + ' rows, want 2');
		 const loads = performance.getEntriesByType('navigation').length;
		 document.querySelector('.list li .menu button').click();
		 (await need('.list li .menu-items button', 'the ⋯ menu open')).click();
		 await need('dialog[open]', 'M-03 open');
		 [...document.querySelectorAll('dialog[open] .modal-actions button')]
		   .find(b => b.textContent.trim() === 'Apagar PDF').click();
		 for (let i = 0; i < 100; i++) {
		   if (rows() === before - 1) {
		     if (performance.getEntriesByType('navigation').length !== loads) throw new Error('the page reloaded');
		     return;
		   }
		   await new Promise(r => setTimeout(r, 100));
		 }
		 throw new Error('the row is still there: ' + rows() + ' rows');
		 })()" || fail "T-06 after the delete"

	# The last PDF goes through the API, and the screen is the invitation again.
	[ "$(http_code "http://${API_HTTP_ADDR}/api/documents/$first" -b "$jar" -X DELETE)" = 204 ] ||
		[ "$(http_code "http://${API_HTTP_ADDR}/api/documents/$second" -b "$jar" -X DELETE)" = 204 ] ||
		fail "the remaining PDF was not deleted"
	node tests/dev/screenshot.mjs "$dir/T-06-empty-after-delete.png" "http://localhost:5173/disciplinas/$subject" \
		"(async () => { $prelude await layout();
		 await need('.dropzone-empty, .empty-state, [class*=empty]', 'T-06 with no PDF');
		 if (document.querySelector('.list')) throw new Error('the list is still drawn');
		 if (!document.body.textContent.includes('Envie o primeiro PDF'))
		   throw new Error('the screen does not invite the first PDF');
		 })()" || fail "T-06 with no PDF left"

	echo "screenshots in $dir"
}

# A subject deleted on the API takes its PDFs out of the database at once and their
# objects out of the storage right after, and hands its name back (item 0014, C15).
test_subject_delete_removes_objects() {
	if pkill -f "api/.bin/worker" 2>/dev/null; then sleep 1; fi
	documents_stack
	local jar subject first second
	jar="$(mktemp)"
	subject="$(events_subject "$jar")"
	first="$(events_pdf "$jar" "$subject" 2)"
	second="$(events_pdf "$jar" "$subject" 3)"
	events_ready "$jar" "$first"
	events_ready "$jar" "$second"
	[ "$(object_code "$first")" = 200 ] || fail "the upload stored no object for $first"
	[ "$(object_code "$second")" = 200 ] || fail "the upload stored no object for $second"

	local code
	code="$(http_code "http://${API_HTTP_ADDR}/api/subjects/$subject" -b "$jar" -X DELETE)"
	[ "$code" = 204 ] || fail "the delete answered $code, want 204"
	# The rows are gone the moment the request answers, which is what RNF-23 asks.
	[ "$(http_code "http://${API_HTTP_ADDR}/api/subjects/$subject" -b "$jar")" = 404 ] ||
		fail "the disciplina is still readable after the delete"
	[ "$(psql_dev "SELECT count(*) FROM documents WHERE subject_id = '$subject'")" = 0 ] ||
		fail "the PDFs of the deleted disciplina are still in the database"
	[ "$(psql_dev "SELECT count(*) FROM pages WHERE document_id IN ('$first', '$second')")" = 0 ] ||
		fail "the pages of the deleted disciplina are still in the database"

	# And both objects leave, one job each.
	wait_object_gone "$first" 30
	wait_object_gone "$second" 30

	# The name is free again (invariant 3, US-06).
	local again
	again="$(curl -s -b "$jar" -X POST "http://${API_HTTP_ADDR}/api/subjects" \
		-H 'Content-Type: application/json' -d '{"name":"Gestão e Qualidade de Software"}' | jq -r .id)"
	[ -n "$again" ] && [ "$again" != null ] || fail "the name was not free after the delete"
}

# The browser walks the "⋯" into M-02, confirms, and lands on T-05 without the
# disciplina, with the screenshot of M-02 written for the comparison with the design
# (item 0014, C24).
test_web_subject_removal_screens() {
	if pkill -f "api/.bin/worker" 2>/dev/null; then sleep 1; fi
	documents_stack
	start_vite
	trap 'cleanup; stop_vite; pkill -f "api/.bin/worker" 2>/dev/null || true; unset SESSION_COOKIE' EXIT
	wait_code "http://localhost:5173/entrar" 200 30

	local jar subject first second
	jar="$(mktemp)"
	subject="$(events_subject "$jar")"
	first="$(events_pdf "$jar" "$subject" 2)"
	second="$(events_pdf "$jar" "$subject" 3)"
	events_ready "$jar" "$first"
	events_ready "$jar" "$second"
	shot_cookie "$jar"

	local dir="${SHOTS:-/tmp/ia-study-shots}" prelude
	mkdir -p "$dir"
	prelude="$(shot_prelude)"

	# M-02 open over the screen, as the student sees it before confirming.
	node tests/dev/screenshot.mjs "$dir/M-02-apagar-disciplina.png" "http://localhost:5173/disciplinas/$subject" \
		"(async () => { $prelude await layout();
		 document.querySelector('.title-row .menu button').click();
		 await need('.title-row .menu-items button', 'the ⋯ menu open');
		 const items = [...document.querySelectorAll('.title-row .menu-items button')]
		   .map(b => b.textContent.trim());
		 if (items.join(' | ') !== 'Renomear | Apagar disciplina')
		   throw new Error('the menu offers ' + items.join(' | '));
		 [...document.querySelectorAll('.title-row .menu-items button')]
		   .find(b => b.textContent.trim() === 'Apagar disciplina').click();
		 const modal = await need('dialog[open]', 'M-02 open');
		 const said = modal.textContent.replace(/\s+/g, ' ');
		 if (!said.includes('Vão sumir 2 PDFs')) throw new Error('the modal reads ' + said);
		 if (!said.includes('Não pode ser desfeito')) throw new Error('the modal reads ' + said);
		 if (document.activeElement.textContent.trim() !== 'Cancelar')
		   throw new Error('the focus is on ' + document.activeElement.textContent);
		 })()" || fail "M-02"

	# Confirmed: the browser lands on T-05 without that disciplina, client-side, so the
	# notice written before the navigation is still on the screen.
	node tests/dev/screenshot.mjs "$dir/T-05-after-subject-delete.png" "http://localhost:5173/disciplinas/$subject" \
		"(async () => { $prelude await layout();
		 const loads = performance.getEntriesByType('navigation').length;
		 document.querySelector('.title-row .menu button').click();
		 await need('.title-row .menu-items button', 'the ⋯ menu open');
		 [...document.querySelectorAll('.title-row .menu-items button')]
		   .find(b => b.textContent.trim() === 'Apagar disciplina').click();
		 await need('dialog[open]', 'M-02 open');
		 [...document.querySelectorAll('dialog[open] .modal-actions button')]
		   .find(b => b.textContent.trim() === 'Apagar disciplina').click();
		 for (let i = 0; i < 100; i++) {
		   if (location.pathname === '/') {
		     if (performance.getEntriesByType('navigation').length !== loads) throw new Error('the page reloaded');
		     await new Promise(r => setTimeout(r, 300));
		     if (document.body.textContent.includes('Gestão e Qualidade de Software'))
		       throw new Error('T-05 still lists the deleted disciplina');
		     if (!document.body.textContent.includes('Disciplina apagada'))
		       throw new Error('T-05 does not carry the notice');
		     return;
		   }
		   await new Promise(r => setTimeout(r, 100));
		 }
		 throw new Error('the browser stayed on ' + location.pathname);
		 })()" || fail "T-05 after the delete"

	# The rows and the objects went with it, which is the half the browser cannot see.
	[ "$(psql_dev "SELECT count(*) FROM subjects WHERE id = '$subject'")" = 0 ] ||
		fail "the disciplina is still in the database"
	wait_object_gone "$first" 30
	wait_object_gone "$second" 30

	echo "screenshots in $dir"
}

# The periodic cleanup of item 0015, in the DEV stack. The worker schedules it by itself
# on the documents queue (ADR-0008, rule 7): nothing here enqueues anything.

# cleanups_done: how many maintenance.cleanup jobs have finished so far. The DEV database
# keeps what earlier runs left, so a proof waits for one more than it started with and
# never for "at least one".
cleanups_done() {
	psql_dev "SELECT count(*) FROM river_job WHERE kind = 'maintenance.cleanup'
		AND queue = 'documents' AND state = 'completed'"
}

# wait_cleanup <baseline> <seconds>: waits until one more cleanup than baseline has
# finished.
wait_cleanup() {
	local i done_
	for ((i = 0; i < $2 * 2; i++)); do
		done_="$(cleanups_done)"
		[ "${done_:-0}" -gt "$1" ] && return 0
		sleep 0.5
	done
	fail "no new maintenance.cleanup finished in $2 s (done: $(cleanups_done), baseline: $1)"
}

# The worker schedules the cleanup by itself, and the three database sweeps take what is
# past its window while the fresh row beside it stays (item 0015, C21).
#
# The stack is brought up in two steps on purpose: the rows this proof ages are exactly
# what the cleanup deletes, and the worker runs one as it starts (RunOnStart), so a test
# that wrote them with the worker already up would be racing its own subject.
test_maintenance_runs_on_schedule() {
	if pkill -f "api/.bin/worker" 2>/dev/null; then sleep 1; fi
	load_env
	stack_up
	go -C api tool goose -dir migrations postgres "$DATABASE_URL" up >/dev/null || fail "migrate"
	start_go api
	wait_code "$(health_url api)/readyz" 200 20

	local jar subject idle link
	jar="$(mktemp)"
	subject="$(events_subject "$jar")"
	[ -n "$subject" ] || fail "no student to age rows for"

	# One row on each side of every window, each tracked by its own id: the DEV database
	# is the developer's own and may already hold anything, so a global count would be
	# measuring somebody else's rows. The student's own session is the fresh one.
	idle="$(uuidgen | tr 'A-Z' 'a-z')"
	link="$(uuidgen | tr 'A-Z' 'a-z')"
	psql_dev "INSERT INTO sessions (id, user_id, token_hash, last_used_at)
		SELECT '$idle', id, decode(replace(gen_random_uuid()::text, '-', ''), 'hex'),
		now() - interval '31 days' FROM users LIMIT 1" >/dev/null
	psql_dev "INSERT INTO password_resets (id, user_id, token_hash, expires_at)
		SELECT '$link', id, decode(replace(gen_random_uuid()::text, '-', ''), 'hex'),
		now() - interval '2 hours' FROM users LIMIT 1" >/dev/null
	psql_dev "DELETE FROM login_attempts WHERE email IN ('stale@x.com', 'fresh@x.com')" >/dev/null
	psql_dev "INSERT INTO login_attempts (email, attempted_at)
		VALUES ('stale@x.com', now() - interval '16 minutes'), ('fresh@x.com', now())" >/dev/null

	[ "$(psql_dev "SELECT count(*) FROM sessions WHERE id = '$idle'")" = 1 ] ||
		fail "the idle session was not written"
	[ "$(psql_dev "SELECT count(*) FROM password_resets WHERE id = '$link'")" = 1 ] ||
		fail "the expired link was not written"

	# Only now does the scheduler exist: RunOnStart puts the first cleanup in the queue
	# as the worker starts, and nothing else enqueues anything.
	local before
	before="$(cleanups_done)"
	start_go worker
	wait_code "$(health_url worker)/readyz" 200 20
	wait_cleanup "$before" 30

	[ "$(psql_dev "SELECT count(*) FROM sessions WHERE id = '$idle'")" = 0 ] ||
		fail "the session idle for 31 days is still there"
	[ "$(psql_dev "SELECT count(*) FROM password_resets WHERE id = '$link'")" = 0 ] ||
		fail "the expired link is still there"
	[ "$(psql_dev "SELECT count(*) FROM login_attempts WHERE email = 'stale@x.com'")" = 0 ] ||
		fail "the attempt from 16 minutes ago is still there"

	# And what is inside its window stays: the student's own session, and the attempt of
	# a moment ago.
	[ "$(psql_dev "SELECT count(*) FROM login_attempts WHERE email = 'fresh@x.com'")" = 1 ] ||
		fail "a login attempt inside the window was deleted"
	[ "$(http_code "http://${API_HTTP_ADDR}/api/subjects/$subject" -b "$jar")" = 200 ] ||
		fail "the student's own session was deleted by the cleanup"
}

# What the sweep must never take, against the real storage: an object a PDF owns, and an
# orphan that is younger than the 24 h of ADR-0007 - which every orphan is, minutes after
# an upload (item 0015, C14).
#
# The objects are written before the worker starts, for the same reason the sweep proof
# above does it: the cleanup runs as the worker starts, and the next one is an hour away.
test_maintenance_keeps_the_objects_it_must() {
	if pkill -f "api/.bin/worker" 2>/dev/null; then sleep 1; fi
	load_env
	stack_up
	go -C api tool goose -dir migrations postgres "$DATABASE_URL" up >/dev/null || fail "migrate"
	start_go api
	wait_code "$(health_url api)/readyz" 200 20

	local jar subject owned orphan before
	jar="$(mktemp)"
	subject="$(events_subject "$jar")"
	# The upload writes the object and the row; the text extraction is the worker's and
	# is not what this proof is about, so the PDF stays processing and still owns its
	# object.
	owned="$(events_pdf "$jar" "$subject" 2)"
	[ "$(object_code "$owned")" = 200 ] || fail "the upload stored no object for $owned"
	[ "$(psql_dev "SELECT count(*) FROM documents WHERE id = '$owned'")" = 1 ] ||
		fail "the upload wrote no row for $owned"

	# An object with no row at all, written straight to the storage, as the upload would
	# leave behind if the database write failed (ADR-0007).
	orphan="$(uuidgen | tr 'A-Z' 'a-z')"
	printf '%%PDF-1.7 orphan' | curl -sf -X PUT --data-binary @- $(s3_signed) \
		"$S3_ENDPOINT/$S3_BUCKET/documents/$orphan.pdf" >/dev/null ||
		fail "the orphan object was not stored"
	[ "$(object_code "$orphan")" = 200 ] || fail "the orphan object is not in the bucket"
	[ "$(psql_dev "SELECT count(*) FROM documents WHERE id = '$orphan'")" = 0 ] ||
		fail "the orphan has a row, so it is not an orphan"

	before="$(cleanups_done)"
	start_go worker
	wait_code "$(health_url worker)/readyz" 200 20
	wait_cleanup "$before" 30

	# Both stay: one has its PDF, and the other is minutes old. A sweep that took either
	# would be destroying a student's file.
	[ "$(object_code "$owned")" = 200 ] || fail "the object of a PDF that exists was deleted"
	[ "$(object_code "$orphan")" = 200 ] || fail "an orphan younger than 24 h was deleted"
	[ "$(psql_dev "SELECT count(*) FROM documents WHERE id = '$owned'")" = 1 ] ||
		fail "the PDF row went away with the cleanup"
}

# ---- early signal of the PRD (feature report-question) -----------------------

SIGNAL_DB=iastudy_early_signal_test

# early_signal_on reads the stored query on the database given, in the unaligned form, so
# the four columns come back as one line.
early_signal_on() {
	docker compose exec -T postgres psql -U "$POSTGRES_USER" -d "$1" -tAf - < scripts/early-signal.sql
}

# The query the pilot review reads (docs/prd.md#sucesso) runs against the DEV PostgreSQL
# and answers the proportion of the reports that were written. The numbers are asserted
# on a database of its own, so the developer's own sessions neither fill the window of
# the first ten nor are touched.
test_early_signal() {
	load_env
	stack_up
	make --no-print-directory migrate >/dev/null 2>&1 || fail "make migrate"

	# Against the developer's own database, which is what `make early-signal` reads: it
	# runs, and it answers exactly one row.
	local out rows
	out="$(make --no-print-directory early-signal 2>&1)" || { echo "$out" >&2; fail "make early-signal exited non-zero"; }
	echo "$out" | grep -q reported_percent || fail "make early-signal printed no reported_percent column: $out"
	rows="$(echo "$out" | grep -cE '^ *[0-9]+ \|')"
	[ "$rows" = 1 ] || fail "make early-signal printed $rows rows, want exactly 1"

	# And the proportion itself, on rows this test wrote: one session of four questions
	# with one report is 25%.
	psql_dev "DROP DATABASE IF EXISTS $SIGNAL_DB" >/dev/null 2>&1
	psql_dev "CREATE DATABASE $SIGNAL_DB" >/dev/null || fail "create $SIGNAL_DB"
	trap 'cleanup; psql_dev "DROP DATABASE IF EXISTS $SIGNAL_DB" >/dev/null 2>&1 || true' EXIT
	local signal_url="${DATABASE_URL/\/${POSTGRES_DB}\?//${SIGNAL_DB}?}"
	[ "$signal_url" != "$DATABASE_URL" ] || fail "could not derive the test database URL from DATABASE_URL"
	make --no-print-directory migrate DATABASE_URL="$signal_url" >/dev/null 2>&1 || fail "make migrate on $SIGNAL_DB"

	local got
	got="$(early_signal_on "$SIGNAL_DB")"
	[ "$got" = "0|0|0|" ] || fail "with no session the query answered '$got', want 0|0|0| and no proportion"

	psql_dev "INSERT INTO users (id, email, password_hash) VALUES (uuidv7(), 'sinal@x.com', 'h');
		INSERT INTO subjects (id, user_id, name)
		SELECT uuidv7(), u.id, 'Gestao e Qualidade de Software' FROM users u WHERE u.email = 'sinal@x.com';
		INSERT INTO documents (id, subject_id, name, status, page_count)
		SELECT uuidv7(), s.id, 'aula-01.pdf', 'ready', 1 FROM subjects s;
		INSERT INTO pages (id, document_id, number, text) SELECT uuidv7(), d.id, 1, 'texto' FROM documents d;
		INSERT INTO questions (id, document_id, statement, explanation, cited_page_number)
		SELECT uuidv7(), d.id, 'Pergunta ' || n || '?', 'Porque sim.', 1
		FROM documents d, generate_series(1, 4) AS n;
		INSERT INTO quizzes (id, subject_id, kind, requested_count)
		SELECT uuidv7(), s.id, 'new', 5 FROM subjects s;
		INSERT INTO quiz_questions (id, quiz_id, question_id, position)
		SELECT uuidv7(), z.id, q.id, row_number() OVER (ORDER BY q.statement)
		FROM quizzes z, questions q;
		INSERT INTO reports (id, question_id, reason)
		SELECT uuidv7(), q.id, 'wrong_answer_key' FROM questions q ORDER BY q.statement LIMIT 1;" \
		"$SIGNAL_DB" >/dev/null || fail "seeding $SIGNAL_DB"

	got="$(early_signal_on "$SIGNAL_DB")"
	[ "$got" = "1|4|1|25.0" ] || fail "the query answered '$got', want 1|4|1|25.0"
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
