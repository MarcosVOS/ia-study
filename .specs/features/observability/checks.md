# 0002 Observability checks

Profile: standard
Plan: `.specs/features/observability/plan.md`

18 checks in 4 slices · 6 one-way doors · 0 open, of which 0 block

Proof conventions: as in `monorepo-dev-env` - Go proofs from the repository root, shell proofs
in `tests/dev/dev_env_test.sh <test>`, run sequentially. Go tests that need spans, metrics or
logs build the telemetry with an in-memory span exporter, a manual metric reader and a buffer
for stdout; nothing is exported over the network unless the check says so.

## Checks

### S1 - A request leaves a trace, a metric and a log · ~6 files · ~15 KB · ~4k

**C1** - A request through the instrumented public handler produces exactly one server span, named `GET /things/{id}` for a request matching that route and `GET` for a request matching none (AC 1)
Proof: `go -C api test ./internal/telemetry -run '^TestHTTPRequestSpan$'`

**C2** - A request records one point in `http.server.request.duration` (unit `s`) carrying `http.route` = the matched route and `http.response.status_code` = the response status (AC 2)
Proof: `go -C api test ./internal/telemetry -run '^TestHTTPRequestDurationMetric$'`

**C3** - A request writes exactly one JSON line with `msg` `http request`, `method`, `route`, `status`, `duration_ms` and `request_id` (AC 3)
Proof: `go -C api test ./internal/telemetry -run '^TestHTTPAccessLog$'`

**C4** - The `request_id` of the access log line, and of a record logged by the handler with the request context, equals the span's trace id and matches `^[0-9a-f]{32}$` (AC 4)
Proof: `go -C api test ./internal/telemetry -run '^TestRequestIDIsTraceID$'`

**C5** - In the `api` assembly, requests to `/healthz` and `/readyz` produce 0 spans, 0 metric points and 0 log lines, while one request to the public handler produces 1 of each (AC 5)
Proof: `go -C api test ./cmd/api -run '^TestHealthNotInstrumented$'`

### S2 - Export only while a collector is configured · ~4 files · ~10 KB · ~3k

**C6** - With `OTEL_EXPORTER_OTLP_ENDPOINT` empty, blank or unset, the telemetry setup creates no OTLP exporter for traces, metrics or logs (AC 6)
Proof: `go -C api test ./internal/telemetry -run '^TestNoExporterWithoutEndpoint$'`

**C7** - With `.env` from `.env.example` (endpoint empty), `api` and `worker` answer `/healthz` and `/readyz` `200` and the public address `404`, as in item 0001 (AC 7)
Proof: `tests/dev/dev_env_test.sh exec_health_ok`
Proof: `tests/dev/dev_env_test.sh exec_public_has_no_health`

**C8** - With the `observability` profile up and the `api` exporting to `http://localhost:4318`, one request to the `api` is found in Tempo by the `request_id` of its log line, Loki returns a log line containing that `request_id`, and Prometheus has a `http_server_request_duration_seconds` series for it (AC 8)
Proof: `tests/dev/dev_env_test.sh obs_request_in_grafana`

**C9** - With the endpoint set to an address where nothing listens, a request through the instrumented handler returns the handler's status in under 1 s (AC 9)
Proof: `go -C api test ./internal/telemetry -run '^TestUnreachableEndpointDoesNotChangeResponse$'`

**C10** - With the endpoint set to a server that accepts and never replies, shutting the telemetry down after recording a span returns in at most 5.5 s (AC 10)
Proof: `go -C api test ./internal/telemetry -run '^TestShutdownBounded$'`

### S3 - Sensitive data never leaves the process · ~3 files · ~8 KB · ~2k

**C11** - A log record with `password`, `session_id`, `reset_link`, `pdf_text`, `ai_prompt` or `ai_response`, at the top level and inside a group, is written with the value `[REDACTED]` and the original value appears nowhere in the line (AC 11)
Proof: `go -C api test ./internal/redact -run '^TestLogRedactsSensitiveKeys$'`
Proof: `go -C api test ./internal/telemetry -run '^TestProcessLoggerRedacts$'`

**C12** - A log record with `email` `ana@example.com` is written as `a***@example.com`, and `ana` appears nowhere in the line (AC 12)
Proof: `go -C api test ./internal/redact -run '^TestLogMasksEmail$'`
Proof: `go -C api test ./internal/telemetry -run '^TestProcessLoggerRedacts$'`

**C13** - A log record with an `email` value without `@` is written as `[REDACTED]` (AC 13)
Proof: `go -C api test ./internal/redact -run '^TestLogEmailWithoutAt$'`

**C14** - A span exported through the telemetry setup with each of the 6 sensitive keys and `email` carries `[REDACTED]` for the first six and the masked email, and the original values appear in no exported attribute (AC 14)
Proof: `go -C api test ./internal/telemetry -run '^TestSpanExportRedacts$'`
Proof: `go -C api test ./internal/telemetry -run '^TestOTLPExportRedacts$'`

### S4 - Observability profile in Compose · ~3 files · ~5 KB · ~1k

**C15** - `docker compose --profile observability up -d --wait` exits `0` with `lgtm`, `postgres`, `seaweedfs` and `mailpit` all `healthy` (AC 15)
Proof: `tests/dev/dev_env_test.sh obs_profile_healthy`

**C16** - After `docker compose --profile observability down` and `docker compose up -d --wait` without the profile, no `lgtm` container is running (AC 16)
Proof: `tests/dev/dev_env_test.sh obs_profile_off_by_default`

**C17** - With the profile active, the `lgtm` image tag is `0.38.0` and every port it publishes is bound to `127.0.0.1` (AC 17)
Proof: `tests/dev/dev_env_test.sh obs_profile_pinned_loopback`

**C18** - `readme.md` mentions `--profile observability`, `OTEL_EXPORTER_OTLP_ENDPOINT=http://localhost:4318` and `http://localhost:3000` (AC 18)
Proof: `tests/dev/dev_env_test.sh readme_observability_section`

## Coverage

| Set (size) | Member -> proof | Unproven |
| --- | --- | --- |
| signals per request (3) | span C1, C5 · metric C2, C5 · log C3, C5 | - |
| route match (2) | matched C1, C2 · unmatched C1 | - |
| sensitive keys (6) | `password` C11, C14 · `session_id` C11, C14 · `reset_link` C11, C14 · `pdf_text` C11, C14 · `ai_prompt` C11, C14 · `ai_response` C11, C14 | - |
| email values (2) | with `@` C12, C14 · without `@` C13 | - |
| redaction sinks (2) | log C11, C12, C13 · span C14 | - |
| attribute nesting (2) | top level C11 · inside a group C11 | - |
| endpoint states (4) | unset C6 · empty or blank C6, C7 · reachable C8 · unreachable or silent C9, C10 | - |
| startup config: instrumentation mounted (2 assemblies) | `cmd/api` C5, C8 · `cmd/worker` C7 | - |
| Landing doors (6) | 1 C6, C8 · 2 C2, C8 · 3 C3, C4 · 4 C1, C2, C8 · 5 C11-C14 · 6 C15, C16, C17 | - |
| Grafana backends (3) | Tempo C8 · Loki C8 · Prometheus C8 | - |

- Claims naming a metric, a field or a status: C1-C5, C8, C9, C11-C14 - each proof reads the emitted signal
- No other check claims more than the single case its proof exercises

## Test policy

The `monorepo-dev-env` rows hold; this feature adds no new code shape beyond them.

| Code | Required proofs | Coverage expectation |
| --- | --- | --- |
| Decides, no I/O (redaction, masking) | one unit test | one case per sensitive key and per email shape |
| Decides, reached across a boundary (instrumentation) | one at its own layer with in-memory signals **and** one through the running executable to the real backend | each signal at its own layer; the three backends end to end |
| Wiring in `cmd/` | one assembly test where the wiring decides something (which handler is instrumented) | the instrumented and the non-instrumented handler |

Evidence:

- redaction: 6 sensitive keys + `email` with 2 shapes + group recursion, 4 branch points -> decides
- HTTP instrumentation: route matched or not, span naming, labeler and log fields, 3 branch points -> decides
- `cmd/api`: chooses which of two handlers is wrapped -> decides
- closest analogue in the repo: `api/internal/adapters/in/health` (decides, proven at its own layer and through the executable)

Cost: 13 Go tests, 6 shell proofs.

## Swept

- validation: C13
- failure modes: C9, C10
- idempotency: n/a - telemetry is append-only output; no write the application could repeat
- authorization: C17 - the observability ports are loopback-only; redaction C11-C14
- concurrency: n/a - the SDK providers are safe for concurrent use and this code shares no mutable state of its own
- data lifecycle: n/a - retention of telemetry lives in the `lgtm` container (DEV) and with the hosting (production)
- dependency failure: C9, C10
- state transitions: n/a - no state machine in this item
- observability: C1-C5, C8

## Handoff

- S1-S4 together ≈ 13k tokens (about 12 new or changed Go files, the Compose file, the readme and the shell proofs, ~50 KB), under the 150k budget - one builder

- **Boundary:** C1-C18 closed; every proof green at the commit that adds this line
- **Settled mid-build:** none - no clarification was needed; otelhttp v0.72 already names spans and sets `http.route` from the ServeMux pattern, so no custom formatter or labeler was written
- **Abandoned:** none

Round 2, after the first verification (FAIL, 4 of 12 faults survived): proofs added, none
removed or weakened - `TestProcessLoggerRedacts` (C11, C12: the logger the executables use),
`TestOTLPExportRedacts` (C14: the real OTLP exporters, spans and logs), a `span_id` assertion in
`TestRequestIDIsTraceID` (C4), `TestNoExporterWithoutEndpoint` now inspects the exporters
themselves (C6), and `obs_profile_pinned_loopback` asserts the published ports 3000/4317/4318
and the `lgtm-data` volume (C17, door 6).

Round 3, after the second verification (FAIL, 1 of 24 faults survived: synchronous OTLP export
went unnoticed because C9 only used a refused port): `TestUnreachableEndpointDoesNotChangeResponse`
now also runs against a collector that accepts and never replies. Nothing removed or weakened.
