# 0002 Observability

## Problem

The `api` and the `worker` run, but nothing they do can be seen afterwards: a request leaves no
trace, no duration is measured, and the only output is a startup error on stderr. Every RNF of
latency (RNF-01, RNF-02, RNF-04) is unverifiable, and the first product route (item 0003 onwards)
would arrive with nothing that links an error the student sees to what happened in the server.
ADR-0015 also forbids passwords, login session ids, recovery links, PDF text and AI content in
logs and spans, and today nothing enforces it.

Evidence: `docs/backlog/0002-fundacao-observabilidade.md` places this before any product route;
the backlog gives no measurement because there is no traffic yet.

When this ships, every request to the public API leaves a trace, a duration measurement and a
JSON log line carrying the same `request_id`; with the `observability` profile up, all three
appear together in Grafana; without it, the processes behave exactly as before.

## Flow

Reuses the public handler, the health handler, the configuration loader and the executables from
item 0001; the OpenTelemetry SDK does the span, metric and export work.

1. in: a request on `API_HTTP_ADDR` -> the HTTP instrumentation around the public handler (door 4) - starts the server span; its trace id is the `request_id`
2. the public handler (exists) - answers (404 for every path until item 0003)
3. the HTTP instrumentation records `http.server.request.duration` by route and status (door 2) and writes one access log line with the `request_id` (door 3)
4. every log record and span attribute passes the sensitive-data rule (door 5) before it leaves the process
5. out: JSON log on stdout always; traces, metrics and logs by OTLP only while `OTEL_EXPORTER_OTLP_ENDPOINT` is set (door 1) - to `grafana/otel-lgtm` in the `observability` profile (door 6)

The `worker` gets steps 4-5 only: it serves no public request until River arrives (item 0004). The health probes (`/healthz`, `/readyz`) are not instrumented (assumption below).

## Impact

| Front | What changes |
| --- | --- |
| domain | new term: `request_id` - the trace id of the request, already named by ADR-0013 and ADR-0015; lives in the telemetry setup, read later by Problem Details (0003) |
| stored data | nothing to migrate - no table is touched |
| process output | stderr startup errors stay; the processes add JSON lines on stdout - anything parsing their output today: nothing |
| `.env.example` | gains `OTEL_EXPORTER_OTLP_ENDPOINT`, empty by default; the 0001 proof that compares `.env.example` with the variables read learns the optional reader |

## Relations

`None - no stored-data shape change`

## Surface

`None - nothing consumed outside; the public API keeps its 0001 behaviour, and the telemetry signals are internal`

## Landing

| One-way door | Literal shape | Alternative rejected |
| --- | --- | --- |
| 1. Export switch | `OTEL_EXPORTER_OTLP_ENDPOINT` (the OpenTelemetry standard variable) empty or unset means no exporter is created; set, traces, metrics and logs go by OTLP over HTTP to that endpoint (`http://localhost:4318` with the profile) | OTLP over gRPC - a second protocol stack in the binary for no gain at this volume; a project-specific variable - every OTLP backend and collector already documents the standard one |
| 2. HTTP duration metric | `http.server.request.duration` (seconds, histogram) with `http.route` and `http.response.status_code`, as the OpenTelemetry semantic conventions name them | a project metric name - dashboards and alerts of ADR-0015 would bind to a name no library emits |
| 3. Log record shape | one JSON object per line on stdout from `log/slog`; request-scoped records carry `request_id` (32 hex characters, the W3C trace id) and `span_id`; the access log record is `msg` `"http request"` with `method`, `route`, `status`, `duration_ms` | a separate generated request id - two ids to correlate instead of one, and ADR-0015 fixes the trace id as the `request_id` |
| 4. Instrumentation dependencies | `go.opentelemetry.io/otel` SDK (traces, metrics, logs), `otlptracehttp`, `otlpmetrichttp`, `otlploghttp`, `go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp`, `go.opentelemetry.io/contrib/bridges/otelslog` | a Prometheus client with a `/metrics` endpoint - rejected by ADR-0015 |
| 5. Sensitive-data rule in one place | one package owns the list of sensitive attribute keys (`password`, `session_id`, `reset_link`, `pdf_text`, `ai_prompt`, `ai_response`) and the email keys (`email`); a log handler and a span processor both apply it: sensitive values become `[REDACTED]`, emails become first character + `***@` + domain (`a***@example.com`) | redacting at each call site - the rule would be repeated in every feature that logs, and ADR-0015 asks for one place |
| 6. Compose profile `observability` | service `lgtm`, image `grafana/otel-lgtm:0.38.0`, profile `observability`, Grafana on `127.0.0.1:3000`, OTLP on `127.0.0.1:4317` and `127.0.0.1:4318`, a named volume, a health check | separate Collector, Prometheus, Tempo, Loki and Grafana containers - rejected by ADR-0015 |
| 5b. Span redaction mechanism (added during the build) | door 5 applies to spans through a wrapper around every span exporter, which rewrites attributes at export | an SDK span processor - it cannot rewrite the attributes of a span that has ended |

- Nothing else in this change is hard to reverse

## Criteria

### S1: A request leaves a trace, a metric and a log (P1)

Each request to the public API is traced, measured and logged with one `request_id`.

**Acceptance Criteria**

1. WHEN the `api` serves a request on `API_HTTP_ADDR` THEN the system SHALL record one server span for it, named after the method and route
2. WHEN the `api` serves a request on `API_HTTP_ADDR` THEN the system SHALL record its duration in `http.server.request.duration` with the attributes `http.route` and `http.response.status_code`
3. WHEN the `api` serves a request on `API_HTTP_ADDR` THEN the system SHALL write one JSON line on stdout with `msg` `http request`, `method`, `route`, `status`, `duration_ms` and `request_id`
4. The system SHALL set the `request_id` of every request-scoped log record to the trace id of that request's span, as 32 lowercase hex characters
5. WHEN a request reaches `/healthz` or `/readyz` on the internal address THEN the system SHALL record no span, no metric point and no log line for it

**Independent test:** run the `api` with an in-memory exporter, send one request, and compare the span's trace id with the `request_id` of the log line.

### S2: Export only while a collector is configured (P1)

OTLP export follows `OTEL_EXPORTER_OTLP_ENDPOINT`; without it the processes behave as in item 0001.

**Acceptance Criteria**

6. WHILE `OTEL_EXPORTER_OTLP_ENDPOINT` is empty or unset the system SHALL create no OTLP exporter and open no connection for telemetry
7. WHILE `OTEL_EXPORTER_OTLP_ENDPOINT` is empty or unset the `api` and the `worker` SHALL start and answer `/healthz` and `/readyz` as in item 0001
8. WHEN the `observability` profile is up and the `api` runs with `OTEL_EXPORTER_OTLP_ENDPOINT=http://localhost:4318` THEN a request to the `api` SHALL be findable in Grafana as a trace by its `request_id`, with its log line in Loki carrying that `request_id` and its duration in Prometheus under `http_server_request_duration_seconds`
9. IF the OTLP endpoint is set but unreachable THEN the `api` SHALL still answer requests with the same status it would without telemetry
10. WHEN the `api` or the `worker` receives SIGINT or SIGTERM THEN the system SHALL flush pending telemetry for at most 5 s before exiting

**Independent test:** `docker compose --profile observability up -d --wait`, run the `api` with the endpoint set, send a request, open Grafana and search the trace id printed in the log line.

### S3: Sensitive data never leaves the process (P1)

The ADR-0015 rule is applied in one place to logs and spans.

**Acceptance Criteria**

11. WHEN a log record carries an attribute named `password`, `session_id`, `reset_link`, `pdf_text`, `ai_prompt` or `ai_response`, at any nesting level THEN the system SHALL write its value as `[REDACTED]`
12. WHEN a log record carries an attribute named `email` THEN the system SHALL write it masked as its first character, `***@` and its domain, so `ana@example.com` becomes `a***@example.com`
13. IF an `email` value has no `@` THEN the system SHALL write it as `[REDACTED]`
14. WHEN a span carries an attribute with one of the keys of AC 11 or AC 12 THEN the system SHALL export it redacted or masked by the same rule

**Independent test:** a unit test logs `email=ana@example.com` and `password=secret` and reads `a***@example.com` and `[REDACTED]` in the JSON.

### S4: Observability profile in Compose (P1)

The `grafana/otel-lgtm` stack starts on demand, outside the everyday mode.

**Acceptance Criteria**

15. WHEN `docker compose --profile observability up -d --wait` runs THEN the `lgtm` service SHALL be reported `healthy` along with the three dependencies
16. WHEN `docker compose up -d --wait` runs without the profile THEN the system SHALL NOT start the `lgtm` service
17. The `lgtm` service SHALL use a pinned image tag and publish its ports on `127.0.0.1` only
18. The `readme.md` SHALL describe how to start the profile, the value of `OTEL_EXPORTER_OTLP_ENDPOINT` to set, and the Grafana address

**Independent test:** start with and without the profile and compare `docker compose ps`.

## Out of scope

| Excluded | Why |
| --- | --- |
| Spans for database queries, jobs and AI calls | items 0004, 0007, 0017 create those paths (backlog 0002) |
| The other ADR-0015 metrics (preparation, PDF, queue, AI cost, reports) | each arrives with the item that creates the measured path |
| `request_id` in Problem Details responses | item 0003 |
| `POST /api/client_errors` and front-end error capture | item 0003 |
| Alerts and dashboards | ADR-0015: defined for production, with the hosting |

## Assumptions

| Assumption | Chosen default | Rationale | Confirmed? |
| --- | --- | --- | --- |
| Health probes are not instrumented | `/healthz` and `/readyz` produce no span, metric or log | Compose and the hosting probe them every few seconds; they would bury real requests and the "process down" alert reads `/readyz` itself | y |
| Logs without a request | startup and shutdown records go out as JSON without `request_id` | there is no request to correlate; ADR-0015's "always" applies to request-scoped records | y |
| Log level | `INFO`, fixed | no requirement for a level switch yet; adding one is a new variable | y |
| Service names | `service.name` = `api` or `worker`, set in code | the resource identifies which process emitted the signal; no variable needed | y |
| Mailpit and SeaweedFS data in spans | not applicable in this item | no code path talks to them yet beyond the readiness checks, which are not instrumented | y |

**Open questions:** none - all resolved or logged above.

## Observable

| Surface | Decision | Landing |
| --- | --- | --- |
| process output (stdout) | format and verbosity | AC 3, AC 4; level in Assumptions |
| process output (stdout) | what it prints when it fails halfway | AC 9 - export errors never change the response; startup errors stay on stderr as in 0001 |
| command `docker compose --profile observability up -d --wait` | exit codes and failure halfway | AC 15 - from Compose itself |
| command `go run ./cmd/api`, `./cmd/worker` | flags and their defaults | n/a - configuration comes only from environment variables (ADR-0005) |
| document `readme.md` | structure and what the reader does next | AC 18 |
| screen Grafana | empty, loading, error states | n/a - third-party UI, not built here |
| API public routes | response shape, error shape, versioning, rate limit | n/a - unchanged from 0001; the first route is item 0003 |

## Sources

- `docs/backlog/0002-fundacao-observabilidade.md` - scope and "Pronto quando"
- ADR-0015 - signals, `request_id`, sensitive data, `grafana/otel-lgtm`
