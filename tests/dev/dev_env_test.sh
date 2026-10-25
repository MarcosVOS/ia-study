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

# ---- runner -----------------------------------------------------------------

name="${1:-}"
[ -n "$name" ] && declare -F "test_$name" >/dev/null || {
	echo "usage: $0 <test>; tests:" >&2
	declare -F | awk '{print $3}' | grep '^test_' | sed 's/^test_/  /' >&2
	exit 2
}
"test_$name"
pass "$name"
