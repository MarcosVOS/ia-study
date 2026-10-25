# 0002 Observability verification

**Verdict**: FAIL
**Profile**: standard
**Diff range**: main..d5332eb (main = d554176)
**Round**: 1 - full
**Verifier**: independent fresh sub-agent (author != verifier; no inherited build context)

All proofs were run by the Verifier at `d5332eb`. Ports 8080, 8081, 8082 and 5173 were free
(`lsof` exit 1) before every shell proof that starts processes. Shell proofs ran sequentially;
each exit code was read directly. Faults were injected in a scratch worktree (`/tmp/obs-verify`)
that was removed afterwards; the real tree's `git status --porcelain` matched the empty baseline
after each round, and the Compose stack was returned to the default (no `lgtm`) state.

Every claim the checks make is green, but four injected faults survived: the checks prove the
redaction rule and the export switch only on test seams, not on the assembly the `api` and the
`worker` actually run (see Coverage and Faults).

## Binding sources

Step 1 is owed only under `ui`; recorded because the sources were opened anyway.

| Source | Opened | Contradiction | Uncovered |
| --- | --- | --- | --- |
| `docs/backlog/0002-fundacao-observabilidade.md` (Entrega, Pronto quando) | yes - read in full | none | - |
| `docs/adr/0015-observability.md` (request_id = trace id, JSON slog, sensitive data, OTLP by env var, `grafana/otel-lgtm`) | yes - read in full | none | - |

## Checks

| Check | Claim | Proof run | Evidence | Result |
| --- | --- | --- | --- | --- |
| C1 | one server span, `GET /things/{id}` matched, `GET` unmatched | batched `go -C api test ./internal/telemetry ./internal/redact ./cmd/api -run '^(...12 names...)$' -v -count=1` exit 0, `--- PASS: TestHTTPRequestSpan` | `api/internal/telemetry/telemetry_test.go:89` - `len(spans) != 2`; `:92` - `spans[0].Name != "GET /things/{id}" OR spans[0].SpanKind != trace.SpanKindServer`; `:95` - `spans[1].Name != "GET"` | PASS |
| C2 | one point in `http.server.request.duration`, unit `s`, `http.route`, `http.response.status_code` | same batch, `--- PASS: TestHTTPRequestDurationMetric` | `telemetry_test.go:112` - `m.Unit != "s"`; `:116` - `!ok OR len(hist.DataPoints) != 1`; `:122` - `route.AsString() != "/things/{id}" OR status.AsInt64() != 204 OR dp.Count != 1` | PASS |
| C3 | exactly one JSON line `http request` with method, route, status, duration_ms, request_id | same batch, `--- PASS: TestHTTPAccessLog` | `telemetry_test.go:135` - `len(lines) != 1`; `:139` - `l["method"] != "GET" OR l["route"] != "/things/{id}" OR l["status"] != float64(204)`; `:142` - `duration_ms` is float64; `:145` - `request_id` is string | PASS |
| C4 | request_id of access line and handler record == span trace id, `^[0-9a-f]{32}$` | same batch, `--- PASS: TestRequestIDIsTraceID` | `telemetry_test.go:168` - `id != want OR !hex32.MatchString(id)` with `want = spans[0].SpanContext.TraceID().String()` (`:159`); `:172` - `seen != 2` | PASS |
| C5 | api assembly: health 0/0/0, public 1/1/1 | same batch, `--- PASS: TestHealthNotInstrumented` | `api/cmd/api/main_test.go:31` - uses `handlers(...)` from `main.go:62-64` (the function `run` calls at `main.go:49`); `:54` - `s != 0 OR p != 0 OR l != 0`; `:58` - `s != 1 OR p != 1 OR l != 1` | PASS |
| C6 | endpoint empty, blank or unset -> no OTLP exporter for traces, metrics or logs | same batch, `--- PASS: TestNoExporterWithoutEndpoint` | `telemetry_test.go:183` - `tel.Exporting()` and `:193` - `!tel.Exporting()`; `Exporting()` returns the flag `t.exporting` (`telemetry.go:58,102`), not whether an exporter exists. Fault F5 (`telemetry.go:70` `if t.exporting` -> `if true`, exporters created with an empty endpoint) survived: the assertion does not reach the claimed value | FAIL |
| C7 | endpoint empty: api and worker health 200, public 404 | `dev_env_test.sh exec_health_ok` exit 0; `dev_env_test.sh exec_public_has_no_health` exit 0 (`.env` has `OTEL_EXPORTER_OTLP_ENDPOINT=` empty) | `tests/dev/dev_env_test.sh:148` - `wait_code .../readyz 200`; `:149` - healthz body `= '{"status":"ok"}'`; `:150-151` - `readyz_check` postgres/storage ok; `:232` - `[ "$code" = 404 ]` | PASS |
| C8 | profile up, api exporting: trace in Tempo by request_id, Loki line with it, Prometheus series | `dev_env_test.sh obs_request_in_grafana` exit 0 | `tests/dev/dev_env_test.sh:417` - `[[ "$rid" =~ ^[0-9a-f]{32}$ ]]`; `:418` - Tempo `/api/v2/traces/$rid` `.trace.resourceSpans OR length > 0`; `:420-421` - Loki `{service_name="api"} OR request_id="$rid"` result non-empty; `:423-424` - Prometheus `http_server_request_duration_seconds_count{service_name="api",http_response_status_code="404"}` non-empty | PASS |
| C9 | unreachable endpoint: handler status, < 1 s | same batch, `--- PASS: TestUnreachableEndpointDoesNotChangeResponse` | `telemetry_test.go:208` - `code != http.StatusNoContent`; `:211` - `d >= time.Second` | PASS |
| C10 | silent endpoint: shutdown <= 5.5 s | same batch, `--- PASS: TestShutdownBounded (5.00s)` | `telemetry_test.go:240` - `d > 5500*time.Millisecond` | PASS |
| C11 | 6 sensitive keys, top level and in a group -> `[REDACTED]`, original absent | same batch, `--- PASS: TestLogRedactsSensitiveKeys` | `api/internal/redact/redact_test.go:26` - `len(sensitiveKeys) != 6`; `:34` - `m[key] != Redacted OR strings.Contains(line, secret)`; `:41` - same inside `slog.Group("user", ...)` | PASS |
| C12 | `ana@example.com` -> `a***@example.com`, `ana` absent | same batch, `--- PASS: TestLogMasksEmail` | `redact_test.go:55` - `m["email"] != "a***@example.com" OR strings.Contains(line, "ana")` | PASS |
| C13 | email without `@` -> `[REDACTED]` | same batch, `--- PASS: TestLogEmailWithoutAt` | `redact_test.go:62` - `m["email"] != Redacted` | PASS |
| C14 | span through the telemetry setup: 6 keys `[REDACTED]`, email masked, no original value | same batch, `--- PASS: TestSpanExportRedacts` | `telemetry_test.go:265` - `strings.Contains(kv.Value.Emit(), v)` -> leak; `:275` - `got[k] != want` (`[REDACTED]`, email `a***@example.com`) | PASS |
| C15 | `--profile observability up -d --wait` exit 0, 4 services healthy | `dev_env_test.sh obs_profile_healthy` exit 0 | `tests/dev/dev_env_test.sh:363` - `obs_up` fails on non-zero; `:374` - `[ "$h" = healthy ]` for lgtm, postgres, seaweedfs, mailpit | PASS |
| C16 | without the profile, no lgtm container | `dev_env_test.sh obs_profile_off_by_default` exit 0 | `tests/dev/dev_env_test.sh:382` - `[ -z "$(docker compose --profile observability ps -q lgtm)" ]` | PASS |
| C17 | lgtm tag `0.38.0`, every port on 127.0.0.1 | `dev_env_test.sh obs_profile_pinned_loopback` exit 0 | `tests/dev/dev_env_test.sh:389` - image `= grafana/otel-lgtm:0.38.0`; `:390` - port count `-gt 0`; `:391` - unique host_ip `= 127.0.0.1` | PASS |
| C18 | readme mentions the three strings | `dev_env_test.sh readme_observability_section` exit 0 | `tests/dev/dev_env_test.sh:431` - `grep -qF -- "$want" readme.md` over `--profile observability`, `OTEL_EXPORTER_OTLP_ENDPOINT=http://localhost:4318`, `http://localhost:3000` | PASS |

(In the evidence cells, `OR` stands for the Go operator `||` and for the jq/LogQL pipe `|`,
rewritten so the table parses.)

All 12 named Go tests appeared individually as `--- PASS` in one `go test` invocation over three
packages. Every shell test name resolves to a `test_<name>` function in
`tests/dev/dev_env_test.sh`, and every proof targets code added in this diff. Also re-run, since the
diff touched it: `dev_env_test.sh repo_env_example_matches` exit 0 (item 0001's `.env.example`
proof, now reading `optional(...)`).

## Coverage

| Set (size) | Recomputed from | Member -> proof | Unproven |
| --- | --- | --- | --- |
| signals per request (3) | plan AC 1-3; `telemetry.go:116-135` | span C1, C5 · metric C2, C5 · log C3, C5 | - |
| route match (2) | plan AC 1; `telemetry.go:138-143`, otelhttp naming | matched C1, C2, C3 · unmatched C1 (name), C5 (counts) | - |
| sensitive keys (6) | plan door 5 / AC 11; `redact.go:18-25` | all 6 by loop: C11 (`redact_test.go:11`), C14 (`telemetry_test.go:247-249`) | - |
| email values (2) | plan AC 12-13; `redact.go:41-48` | with `@` C12, C14 · without `@` C13 | - |
| redaction sinks (3 assemblies) | `telemetry.go:63` (test seam), `telemetry.go:83` (OTLP span exporter), `telemetry.go:91` (the process logger, stdout + OTLP logs) - read directly | span via test seam C14 · process logger: none (C11-C13 build their own handler at `redact_test.go:16`; F12 survived) · OTLP span exporter: none (F7 survived) | process logger `telemetry.go:91`; OTLP span exporter `telemetry.go:83` |
| attribute nesting (2) | plan AC 11; `redact.go:51-65` | top level C11 · group C11 (plus `logger.With`, `redact_test.go:47`) | - |
| endpoint states (4) | plan door 1, AC 6-10; `telemetry.go:56-87` | unset/empty/blank: flag only, C6 (F5 survived) · reachable C8 · unreachable C9 · silent C10 | empty/blank/unset -> no exporter created (`telemetry.go:70`) |
| startup config: instrumentation mounted (2 assemblies) | `cmd/api/main.go:34-36,49,62-64`; `cmd/worker/main.go:34-36,49-52` - read directly | `cmd/api` C5, C8 · `cmd/worker` (health not wrapped) C7 | - |
| log record fields, door 3 (7) | plan Landing door 3; `telemetry.go:128-133`, `handlers.go:22` | `msg` `method` `route` `status` `duration_ms` C3 · `request_id` C3, C4 · `span_id`: none (`rg span_id` hits only `handlers.go:11,22`; F8 survived) | `span_id` |
| lgtm service shape, door 6 (6) | plan Landing door 6; `compose.yaml` `lgtm:` block | image tag C17 · profile C16 · loopback C17 · ports 3000 and 4318 exercised C8 · health check C15 · port 4317 published: none · named volume `lgtm-data`: none (`rg 'lgtm-data' tests` no hit) | port 4317 published; named volume |
| Landing doors (6) | plan Landing | 1 C6, C8 · 2 C2, C8 · 3 C3, C4 · 4 C1, C2, C8 · 5 C11-C14 · 6 C15-C17 | see the rows above for door 1, 3, 5, 6 members |
| Grafana backends (3) | plan AC 8 | Tempo C8 · Loki C8 · Prometheus C8 | - |

Observation (not counted as a failure): door 5's literal shape says "a log handler and a span
processor"; the code applies the rule in a span *exporter* decorator (`redact.go:101-125`). The
behaviour AC 14 asks for is the same, and an SDK span processor cannot rewrite attributes at
`OnEnd`, so this reads as a sound deviation - but it is a deviation from an approved one-way door
and should be recorded in the plan.

## Test policy rows

| Row | Files it classifies | Required proof | Expectation met |
| --- | --- | --- | --- |
| Decides, no I/O (redaction, masking) | `api/internal/redact/redact.go` | unit C11, C12, C13 - one case per key and per email shape | yes |
| Decides, reached across a boundary (instrumentation) | `api/internal/telemetry/telemetry.go`, `handlers.go` | own layer C1-C4, C6, C9, C10, C14 · executable to real backend C8 | no - the export switch (C6) is asserted through a flag that F5 bypasses, and the redaction this file wires into the process logger and the OTLP span path has no proof at either layer (F7, F12) |
| Wiring in `cmd/` | `api/cmd/api/main.go`, `api/cmd/worker/main.go` | assembly C5 (instrumented vs not) · executable C7, C8 | yes |

## Faults injected

Twelve faults, over the per-procedure cap of five, because the brief asked for one per named
surface and the first survivors called for probes of the neighbouring wiring.

| Mutation | Location | Killed |
| --- | --- | --- |
| F1 removed `"ai_response"` from the sensitive set | `api/internal/redact/redact.go:24` | yes - `TestLogRedactsSensitiveKeys`, `TestSpanExportRedacts` failed |
| F2 mask keeps the whole local part (`ana***@example.com`) | `api/internal/redact/redact.go:47` | yes - `TestLogMasksEmail`, `TestSpanExportRedacts` failed |
| F3 email without `@` returns the raw value | `api/internal/redact/redact.go:44` | yes - `TestLogEmailWithoutAt` failed |
| F4 `request_id` built from the span id instead of the trace id | `api/internal/telemetry/handlers.go:22` | yes - `TestRequestIDIsTraceID` failed |
| F5 export switch `if t.exporting` -> `if true` (exporters created with no endpoint) | `api/internal/telemetry/telemetry.go:70` | no - `TestNoExporterWithoutEndpoint` passed |
| F6 health handler wrapped in the middleware | `api/cmd/api/main.go:63` | yes - `TestHealthNotInstrumented` failed (2 spans, 2 points, 2 lines) |
| F7 OTLP span exporter without the redaction decorator | `api/internal/telemetry/telemetry.go:83` | no - all tests in telemetry, redact, cmd/api passed |
| F8 `span_id` dropped from request-scoped records | `api/internal/telemetry/handlers.go:22` | no - all tests in telemetry, cmd/api passed |
| F9 shutdown timeout 5 s -> 30 s | `api/internal/telemetry/telemetry.go:32` | yes - `TestShutdownBounded` failed (30.0 s) |
| F10 removed `profiles: [observability]` from `lgtm` | `compose.yaml:63` | yes - `obs_profile_off_by_default` exit 1 |
| F11 port `127.0.0.1:4317:4317` -> `4317:4317` | `compose.yaml:66` | yes - `obs_profile_pinned_loopback` exit 1 |
| F12 process logger built without `redact.NewHandler` | `api/internal/telemetry/telemetry.go:91` | no - all tests in telemetry, redact, cmd/api passed |

## Gate

`go -C api vet ./... && go -C api test ./... -count=1` - 8 packages ok, 0 failed; 12/12 named Go
proofs `--- PASS`; shell proofs `readme_observability_section`, `obs_profile_pinned_loopback`,
`repo_env_example_matches`, `obs_profile_healthy`, `obs_request_in_grafana`, `exec_health_ok`,
`exec_public_has_no_health`, `obs_profile_off_by_default` - 8 exit 0, 0 failed.

## Ranked gaps

1. The process logger's redaction is unproven: removing `redact.NewHandler` from the logger the
   `api` and `worker` use survives every test; C11-C13 test a handler they build themselves - F12 -
   `api/internal/telemetry/telemetry.go:91`
2. The OTLP span path's redaction is unproven: C14 runs through the test-only `SpanExporter` seam
   (`telemetry.go:63`), and removing the decorator on the real exporter survives - F7 -
   `api/internal/telemetry/telemetry.go:83`
3. C6 asserts the `Exporting()` flag, not the absence of exporters; creating them unconditionally
   survives - F5 - `api/internal/telemetry/telemetry_test.go:183`, `telemetry.go:70`
4. Door 3 member `span_id` has no proof - F8 - `api/internal/telemetry/handlers.go:22`
5. Door 6 members with no proof: port 4317 published, named volume `lgtm-data` - `compose.yaml:66`, `compose.yaml:69`
   `lgtm:` block
