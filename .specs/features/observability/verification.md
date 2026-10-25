# 0002 Observability verification

**Verdict**: PASS
**Profile**: standard
**Diff range**: main..77de204 (main = d554176); fix under re-verification: fbfdff5..77de204 (round 2 report commit 7d11f14, fix commit 77de204)
**Round**: 3 - scoped (proofs re-run in full at `77de204`; faults, coverage, citations and Test policy re-judged where the fix touched; everything else carried from `fbfdff5`, round 2, and marked so)
**Verifier**: independent fresh sub-agent, round 3 (author != verifier; did not write the code, the fix or the round 1 and round 2 reports; no inherited build context)

Scope. The fix `77de204` changes `api/internal/telemetry/telemetry_test.go` (C9's test now also runs
against a collector that accepts and never replies, via a shared `silentCollector` helper that
`TestShutdownBounded` now uses too) and appends a paragraph to `checks.md`. No production code,
shell proof, Compose file or readme changed in `fbfdff5..77de204`. The only non-PASS verdict of
round 2 was F15 and its coverage and Test policy consequences; all are re-judged here.

All proofs were run by this Verifier at `77de204`: the 14 named Go tests in one `go test -v -count=1`
invocation, each shown as `--- PASS`, plus `go -C api vet ./...` and `go -C api test ./... -count=1`;
then the seven shell proofs named in `checks.md`, sequentially, each exit code read directly, with
`nvm use 24` and ports 8080/8081/8082/5173 free (`lsof` exit 1) before every process-starting proof.
Faults were injected only in a scratch worktree (`git worktree add /tmp/obs-verify3 HEAD`), reverted
after each mutant (`git checkout -- .`) and removed at the end (`git worktree remove --force`,
`git worktree prune`). The real tree's `git status --porcelain` was empty before and still empty
after the worktree was removed. The Compose stack ended in the default state (no `lgtm`
container) after `obs_profile_off_by_default`.

The round 2 gap is closed: F15 (synchronous OTLP span export) is now killed by C9 (the request took
1m28s against the silent collector), and the two C9/C10 neighbours (F16, F13) plus one new surface
the fix created (the handler now logs during the request, so a synchronous OTLP log processor, F25)
are killed. Every check C1-C18 is proven with located evidence at `77de204`. No finding.

## Binding sources

Step 1 is owed only under `ui`. Carried from `fbfdff5` (round 2): the round 3 fix touched only a
test file and `checks.md`, no interface.

| Source | Opened | Contradiction | Uncovered |
| --- | --- | --- | --- |
| `docs/backlog/0002-fundacao-observabilidade.md` (Objetivo, Entrega, Pronto quando) | yes - read in full | none | - |
| `docs/adr/0015-observability.md` (request_id = trace id, JSON slog, sensitive data, OTLP by env var, `grafana/otel-lgtm`) | yes - read in full | none | - |

## Checks

Proofs re-run and verified at `77de204`. Citations refreshed for `telemetry_test.go` (the only
code file the fix touched; lines from 200 down moved); every other citation carried from `fbfdff5`
(round 2), files unchanged in `fbfdff5..77de204`.

| Check | Claim | Proof run | Evidence | Result |
| --- | --- | --- | --- | --- |
| C1 | one server span, `GET /things/{id}` matched, `GET` unmatched | batched `go -C api test ./internal/telemetry ./internal/redact ./cmd/api -run '^(...14 names...)$' -v -count=1` at `77de204`, all three packages `ok`; `--- PASS: TestHTTPRequestSpan` | `api/internal/telemetry/telemetry_test.go:89` - `len(spans) != 2`; `:92` - `spans[0].Name != "GET /things/{id}" OR spans[0].SpanKind != trace.SpanKindServer`; `:95` - `spans[1].Name != "GET"` | PASS |
| C2 | one point in `http.server.request.duration`, unit `s`, `http.route`, `http.response.status_code` | same batch, `--- PASS: TestHTTPRequestDurationMetric` | `telemetry_test.go:112` - `m.Unit != "s"`; `:116` - `!ok OR len(hist.DataPoints) != 1`; `:122` - `route.AsString() != "/things/{id}" OR status.AsInt64() != 204 OR dp.Count != 1` | PASS |
| C3 | exactly one JSON line `http request` with method, route, status, duration_ms, request_id | same batch, `--- PASS: TestHTTPAccessLog` | `telemetry_test.go:135` - `len(lines) != 1`; `:139` - `l["method"] != "GET" OR l["route"] != "/things/{id}" OR l["status"] != float64(204)`; `:142` - `duration_ms` is float64; `:145` - `request_id` is string | PASS |
| C4 | request_id of access line and handler record == span trace id, `^[0-9a-f]{32}$` (and door 3 `span_id`) | same batch, `--- PASS: TestRequestIDIsTraceID` | `telemetry_test.go:169` - `id != want OR !hex32.MatchString(id)` with `want = spans[0].SpanContext.TraceID().String()` (`:159`); `:172` - `l["span_id"] != wantSpan` with `wantSpan = spans[0].SpanContext.SpanID().String()` (`:160`); `:176` - `seen != 2` | PASS |
| C5 | api assembly: health 0/0/0, public 1/1/1 | same batch, `--- PASS: TestHealthNotInstrumented` | `api/cmd/api/main_test.go:31` - calls `handlers(...)`, the function `run` uses (`api/cmd/api/main.go:49,62-64`); `:54` - `s != 0 OR p != 0 OR l != 0`; `:58` - `s != 1 OR p != 1 OR l != 1` | PASS |
| C6 | endpoint empty, blank or unset -> no OTLP exporter for traces, metrics or logs | same batch, `--- PASS: TestNoExporterWithoutEndpoint` | `telemetry_test.go:187` - `tel.otlpSpans != nil OR tel.otlpMetrics != nil OR tel.otlpLogs != nil OR tel.logs != nil OR tel.Exporting()` for `""` and `"   "` (`:182`); `:197` - the positive control, all three non-nil with an endpoint. The fields are the exporters `New` creates (`telemetry.go:76-87`); F1 now killed. Unset reads as `""` through `optional` (`config.go:45,57`) | PASS |
| C7 | endpoint empty: api and worker health 200, public 404 | `dev_env_test.sh exec_health_ok` exit 0; `dev_env_test.sh exec_public_has_no_health` exit 0 (`.env` has `OTEL_EXPORTER_OTLP_ENDPOINT=` empty) | `tests/dev/dev_env_test.sh:148` - `wait_code .../readyz 200`; `:149` - healthz body `= '{"status":"ok"}'`; `:150-151` - `readyz_check` postgres/storage ok; `:232` - `[ "$code" = 404 ]` | PASS |
| C8 | profile up, api exporting: trace in Tempo by request_id, Loki line with it, Prometheus series | `dev_env_test.sh obs_request_in_grafana` exit 0 | `tests/dev/dev_env_test.sh:421` - `[[ "$rid" =~ ^[0-9a-f]{32}$ ]]`; `:422` - Tempo `/api/v2/traces/$rid` `.trace.resourceSpans OR length > 0`; `:424-425` - Loki `{service_name="api"} OR request_id="$rid"` result non-empty; `:427-428` - Prometheus `http_server_request_duration_seconds_count{service_name="api",http_response_status_code="404"}` non-empty | PASS |
| C9 | unreachable endpoint (refused or silent): handler status, < 1 s | same batch, `--- PASS: TestUnreachableEndpointDoesNotChangeResponse` | `telemetry_test.go:223` - endpoints `refused` `http://127.0.0.1:1` and `silent` (`silentCollector`, `:203-219`, accepts and never replies); `:238` - `code != http.StatusNoContent`; `:241` - `elapsed >= time.Second`, per endpoint; handler also logs with the request context (`:231`), so the OTLP log path runs during the request. F15, F16, F25 killed | PASS |
| C10 | silent endpoint: shutdown <= 5.5 s | same batch, `--- PASS: TestShutdownBounded (5.00s)` | `telemetry_test.go:257` - `d > 5500*time.Millisecond`, endpoint `silentCollector(t)` (`:248`); F13 killed | PASS |
| C11 | 6 sensitive keys, top level and in a group -> `[REDACTED]`, original absent; on the process logger too | same batch, `--- PASS: TestLogRedactsSensitiveKeys`, `--- PASS: TestProcessLoggerRedacts` | `api/internal/redact/redact_test.go:26` - `len(sensitiveKeys) != 6`; `:34` - `m[key] != Redacted OR strings.Contains(line, secret)`; `:41` - same inside `slog.Group("user", ...)`; `api/internal/telemetry/redaction_test.go:43` - `strings.Contains(line, v)` -> leak; `:46` - `!strings.Contains(line, "k":"[REDACTED]")` on `h.tel.Logger()` (`:40`), the logger `New` builds at `telemetry.go:93` | PASS |
| C12 | `ana@example.com` -> `a***@example.com`, `ana` absent; on the process logger too | same batch, `--- PASS: TestLogMasksEmail`, `--- PASS: TestProcessLoggerRedacts` | `redact_test.go:55` - `m["email"] != "a***@example.com" OR strings.Contains(line, "ana")`; `redaction_test.go:43,46` - `ana@example.com` absent and `"email":"a***@example.com"` present (`wantValue`, `:25-29`) | PASS |
| C13 | email without `@` -> `[REDACTED]` | same batch, `--- PASS: TestLogEmailWithoutAt` | `redact_test.go:62` - `m["email"] != Redacted` | PASS |
| C14 | span through the telemetry setup: 6 keys `[REDACTED]`, email masked, no original value; on the real OTLP exporters | same batch, `--- PASS: TestSpanExportRedacts`, `--- PASS: TestOTLPExportRedacts` | `telemetry_test.go:282` - `strings.Contains(kv.Value.Emit(), v)` -> leak; `:292` - `got[k] != want`; `redaction_test.go:124` - `got[k] != wantValue(k)` over the span attributes decoded from the `/v1/traces` protobuf bodies (`:88-101`) and the log attributes from `/v1/logs` (`:104-121`), sent by `New(... Endpoint: collector.URL ...)` (`:66`) | PASS |
| C15 | `--profile observability up -d --wait` exit 0, 4 services healthy | `dev_env_test.sh obs_profile_healthy` exit 0 | `tests/dev/dev_env_test.sh:363` - `obs_up` fails on non-zero; `:374` - `[ "$h" = healthy ]` for lgtm, postgres, seaweedfs, mailpit | PASS |
| C16 | without the profile, no lgtm container | `dev_env_test.sh obs_profile_off_by_default` exit 0 | `tests/dev/dev_env_test.sh:382` - `[ -z "$(docker compose --profile observability ps -q lgtm)" ]` | PASS |
| C17 | lgtm tag `0.38.0`, every port on 127.0.0.1 (and door 6 ports, volume) | `dev_env_test.sh obs_profile_pinned_loopback` exit 0 | `tests/dev/dev_env_test.sh:389` - image `= grafana/otel-lgtm:0.38.0`; `:391-392` - unique host_ip `= 127.0.0.1`; `:393-394` - published ports sorted `= 3000,4317,4318`; `:395-396` - named volume `= lgtm-data:/data` | PASS |
| C18 | readme mentions the three strings | `dev_env_test.sh readme_observability_section` exit 0 | `tests/dev/dev_env_test.sh:435` - `grep -qF -- "$want" readme.md` over `--profile observability`, `OTEL_EXPORTER_OTLP_ENDPOINT=http://localhost:4318`, `http://localhost:3000` | PASS |

(In the evidence cells, `OR` stands for the Go operator `||` and for the jq/LogQL pipe `|`,
rewritten so the table parses.)

At `77de204`, all 14 named Go tests appeared individually as `--- PASS` in one `go test` invocation over three
packages (`telemetry` 5.52 s, `redact`, `cmd/api`). Each name resolves to a `func Test...` in the
tree (`telemetry_test.go:83,100,131,150,181,222,247,262`, `redaction_test.go:34,54`,
`redact_test.go:25,53,60`, `main_test.go:19`), and every test file is added in this diff. Every shell
test name resolves to a `test_<name>` function in `tests/dev/dev_env_test.sh`. All seven shell proofs named in
`checks.md` were re-run at `77de204`, sequentially, exit codes read directly, ports free (`lsof` exit 1)
before each process-starting proof.

## Coverage

The `endpoint states` row (the one whose authority the fix touched) recomputed at `77de204`; all
other rows carried from `fbfdff5` (round 2), their sources unchanged in `fbfdff5..77de204`.

| Set (size) | Recomputed from | Member -> proof | Unproven |
| --- | --- | --- | --- |
| signals per request (3) | plan AC 1-3; `telemetry.go:118-136` | span C1, C5 · metric C2, C5 · log C3, C5 | - |
| route match (2) | plan AC 1; `telemetry.go:140-145`, otelhttp naming | matched C1, C2, C3 · unmatched C1 (name), C5 (counts) | - |
| sensitive keys (6) | plan door 5 / AC 11; `redact.go:18-25` | all 6 by loop: C11 (`redact_test.go:11`, `redaction_test.go:20-23`), C14 (`telemetry_test.go:251-254`, `redaction_test.go:20-23`) | - |
| email values (2) | plan AC 12-13; `redact.go:41-48` | with `@` C12, C14 · without `@` C13 | - |
| redaction sinks (4 assemblies) | read directly: `telemetry.go:67` (test seam), `telemetry.go:85` (OTLP span exporter), `telemetry.go:93` (process logger -> stdout), `telemetry.go:88` (process logger -> OTLP logs) | seam C14 (`TestSpanExportRedacts`, F14) · OTLP spans C14 (`TestOTLPExportRedacts`, F2) · stdout logger C11, C12 (`TestProcessLoggerRedacts`, F4) · OTLP logs C14 (`TestOTLPExportRedacts` log half, F5) | - |
| attribute nesting (2) | plan AC 11; `redact.go:51-65` | top level C11 · group C11 (`redact_test.go:41`; the process logger uses the same `redact.NewHandler`, wired-in proven by F4) | - |
| endpoint states (5) | plan door 1, AC 6-10; checks Coverage row "unreachable or silent C9, C10"; `telemetry.go:60,74-89` | unset/empty/blank C6 (exporters inspected, F1 round 2) · reachable C8, C14 · refused, during a request C9 (`telemetry_test.go:223`) · silent, during a request C9 (`telemetry_test.go:223`, F15 and F25 killed) · silent, at shutdown C10 (`:248,257`, F13 killed) | - |
| startup config: instrumentation mounted (2 assemblies) | `cmd/api/main.go:34-36,49,62-64`; `cmd/worker/main.go:34-36,49-52` - read directly | `cmd/api` C5, C8 · `cmd/worker` (health not wrapped) C7 | - |
| log record fields, door 3 (7) | plan Landing door 3; `telemetry.go:130-135`, `handlers.go:22` | `msg` `method` `route` `status` `duration_ms` C3 · `request_id` C3, C4 · `span_id` C4 (`telemetry_test.go:172`, F3) | - |
| lgtm service shape, door 6 (7) | plan Landing door 6; `compose.yaml:61-74` | image tag C17 (F19) · profile C16 (F21) · loopback C17 · ports 3000/4317/4318 C17 (`:393-394`, F17) · named volume C17 (`:395-396`, F18) · health check C15 (F24) | - |
| Landing doors (7, incl. 5b) | plan Landing | 1 C6, C8, C9 · 2 C2, C8 · 3 C3, C4 · 4 C1, C2, C8 · 5 C11-C14 · 5b C14 (`TestOTLPExportRedacts`, F2) · 6 C15-C17 | - |
| Grafana backends (3) | plan AC 8 | Tempo C8 · Loki C8 (F23) · Prometheus C8 | - |

Round 1's observation about door 5 ("span processor" vs exporter wrapper) is resolved: the plan now
records door 5b at `plan.md:59`.

## Test policy rows

Row 2 (unmet in round 2, and classifying the touched proof surface) re-judged at `77de204`; rows 1
and 3 carried from `fbfdff5` (round 2).

| Row | Files it classifies | Required proof | Expectation met |
| --- | --- | --- | --- |
| Decides, no I/O (redaction, masking) | `api/internal/redact/redact.go` | unit C11, C12, C13 - one case per key and per email shape | yes |
| Decides, reached across a boundary (instrumentation) | `api/internal/telemetry/telemetry.go`, `handlers.go` | own layer C1-C4, C6, C9, C10, C11, C12, C14 · executable to real backend C8 | yes - each signal at its own layer and the three backends end to end; the round 2 open member (silent collector during a request) is now proven at the own layer by C9 (`telemetry_test.go:223,241`), F15 killed |
| Wiring in `cmd/` | `api/cmd/api/main.go`, `api/cmd/worker/main.go` | assembly C5 (instrumented vs not) · executable C7, C8 | yes |

## Faults injected

Round 3 mutants verified at `77de204` in `/tmp/obs-verify3`, on the surface the fix touched (C9,
C10) and the one it created (logging inside the request against a silent collector). The other
mutants are carried from `fbfdff5` (round 2), on surfaces `fbfdff5..77de204` did not touch (no
production code, shell proof, Compose file or readme changed); their round 2 results are cited
as such.

| Mutation | Location | Killed |
| --- | --- | --- |
| F15 OTLP span export made synchronous (`WithBatcher` -> `WithSyncer`) - round 3, at `77de204` | `api/internal/telemetry/telemetry.go:85` | yes - `TestUnreachableEndpointDoesNotChangeResponse` failed (`telemetry_test.go:241`, `silent collector: request took 1m28.6s, want < 1s`) |
| F16 `statusWriter.WriteHeader` stops forwarding the code (`w.ResponseWriter.WriteHeader(code)` -> `_ = code`) - round 3, at `77de204` | `api/internal/telemetry/telemetry.go:154` | yes - `TestUnreachableEndpointDoesNotChangeResponse` failed (`telemetry_test.go:238`, both `refused` and `silent`: status 200, want 204) |
| F13 shutdown timeout 5 s -> 30 s - round 3, at `77de204` | `api/internal/telemetry/telemetry.go:32` | yes - `TestShutdownBounded` failed (`telemetry_test.go:258`, `shutdown took 30.0s, want <= 5.5s`) |
| F25 OTLP log processor made synchronous (`NewBatchProcessor` -> `NewSimpleProcessor`) - round 3, new surface, at `77de204` | `api/internal/telemetry/telemetry.go:87` | yes - `TestUnreachableEndpointDoesNotChangeResponse` failed (`telemetry_test.go:241`, `silent collector: request took 2m8.8s`) |
| F1 export switch `if endpoint != ""` -> `if true` - carried from `fbfdff5` | `api/internal/telemetry/telemetry.go:74` | yes - round 2: `TestNoExporterWithoutEndpoint` failed |
| F2 OTLP span exporter without the redact wrapper - carried from `fbfdff5` | `api/internal/telemetry/telemetry.go:85` | yes - round 2: `TestOTLPExportRedacts` failed |
| F3 `span_id` dropped from request-scoped records - carried from `fbfdff5` | `api/internal/telemetry/handlers.go:22` | yes - round 2: `TestRequestIDIsTraceID` failed |
| F4 process logger without `redact.NewHandler` - carried from `fbfdff5` | `api/internal/telemetry/telemetry.go:93` | yes - round 2: `TestProcessLoggerRedacts` failed |
| F5 OTLP log handler not added to the fanout - carried from `fbfdff5` | `api/internal/telemetry/telemetry.go:88` | yes - round 2: `TestOTLPExportRedacts` failed |
| F6 removed `"ai_response"` from the sensitive set - carried from `fbfdff5` | `api/internal/redact/redact.go:24` | yes - round 2: `TestLogRedactsSensitiveKeys` failed |
| F7 mask keeps the whole local part - carried from `fbfdff5` | `api/internal/redact/redact.go:47` | yes - round 2: `TestLogMasksEmail` failed |
| F8 email without `@` returns the raw value - carried from `fbfdff5` | `api/internal/redact/redact.go:44` | yes - round 2: `TestLogEmailWithoutAt` failed |
| F9 span name formatter always `"http"` - carried from `fbfdff5` | `api/internal/telemetry/telemetry.go:120` | yes - round 2: `TestHTTPRequestSpan` failed |
| F10 otelhttp given a meter provider with no reader - carried from `fbfdff5` | `api/internal/telemetry/telemetry.go:120` | yes - round 2: `TestHTTPRequestDurationMetric` failed |
| F11 access log `status` always 200 - carried from `fbfdff5` | `api/internal/telemetry/telemetry.go:133` | yes - round 2: `TestHTTPAccessLog` failed |
| F12 health handler wrapped in the middleware - carried from `fbfdff5` | `api/cmd/api/main.go:63` | yes - round 2: `TestHealthNotInstrumented` failed |
| F14 test-seam span exporter without the redact wrapper - carried from `fbfdff5` | `api/internal/telemetry/telemetry.go:67` | yes - round 2: `TestSpanExportRedacts` failed |
| F17 port `127.0.0.1:4317:4317` removed - carried from `fbfdff5` | `compose.yaml:66` | yes - round 2: `obs_profile_pinned_loopback` exit 1 |
| F18 volume target `/data` -> `/var/lib/lgtm` - carried from `fbfdff5` | `compose.yaml:69` | yes - round 2: `obs_profile_pinned_loopback` exit 1 |
| F19 image tag `0.38.0` -> `latest` - carried from `fbfdff5` | `compose.yaml:62` | yes - round 2: `obs_profile_pinned_loopback` exit 1 |
| F20 readme Grafana address `3000` -> `3001` - carried from `fbfdff5` | `readme.md:71` | yes - round 2: `readme_observability_section` exit 1 |
| F21 removed `profiles: [observability]` - carried from `fbfdff5` | `compose.yaml:63` | yes - round 2: `obs_profile_off_by_default` exit 1 |
| F22 worker reads `OTEL_EXPORTER_OTLP_ENDPOINT` as required - carried from `fbfdff5` | `api/internal/config/config.go:57` | yes - round 2: `exec_health_ok` exit 1 |
| F23 api `service.name` `"api"` -> `"api-x"` - carried from `fbfdff5` | `api/cmd/api/main.go:35` | yes - round 2: `obs_request_in_grafana` exit 1 |
| F24 lgtm health check always fails - carried from `fbfdff5` | `compose.yaml:71-74` | yes - round 2: `obs_profile_healthy` exit 1 |

## Gate

At `77de204`: `go -C api vet ./... && go -C api test ./... -count=1` - exit 0, 8 packages ok, 0
failed; 14/14 named Go proofs `--- PASS` in one invocation; shell proofs
`readme_observability_section`, `obs_profile_pinned_loopback`, `obs_profile_healthy`,
`obs_request_in_grafana`, `exec_health_ok`, `exec_public_has_no_health`,
`obs_profile_off_by_default` - 7 exit 0, 0 failed.

## Ranked gaps

None.

Observation (not a finding): `TestUnreachableEndpointDoesNotChangeResponse` calls `go tel.Shutdown()`
without waiting (`telemetry_test.go:243`), so up to 5 s of shutdown can outlive the test in the same
process; harmless for the verdict, since each `New` registers fresh global providers and the
assertions read only the per-iteration `tel`.
