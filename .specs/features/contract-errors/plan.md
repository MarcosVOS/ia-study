# 0003 Contract and errors

## Problem

The API has no contract and no error format. The public handler answers every path with Go's
plain-text `404 page not found`, the `web` has no typed client, and a JavaScript error in the
browser disappears without a trace. Every product route from item 0006 onwards would have to
invent its own error body, and ADR-0010 (contract first, generated code on both sides) and
ADR-0013 (Problem Details with `code`, `errors` and `request_id`) would be decided by whoever
writes the first handler.

Evidence: `docs/backlog/0003-fundacao-contrato-e-erros.md` places this before any product
route; ADR-0015 asks for front-end errors in the API log with the `request_id` of the screen's
last request.

When this ships, `openapi.yaml` generates the Go server interface and the TypeScript client,
a drift between the contract and the generated code fails a check, every API error is a
Problem Details body, and an unhandled JavaScript error reaches the API log through
`POST /api/client_errors`.

## Flow

Reuses the public handler, the telemetry middleware (spans, access log, `request_id`) and the
logger from items 0001-0002; the generators do the typing on both sides.

1. `openapi.yaml` (door 1) -> `oapi-codegen` -> the strict server interface the `api` implements (door 2); -> `openapi-typescript` -> the types the `web` client uses (door 2)
2. in: `POST /api/client_errors` -> the telemetry middleware (exists) -> the per-IP limiter (door 6) -> the generated router -> the handler: validates the body, writes one log record, answers `204`
3. any failure on the public address - malformed body, invalid field, limit reached, unknown route, panic - leaves as a Problem Details body built in one place (door 3), carrying the span's `request_id`
4. every response on the public address carries `X-Request-Id` (door 4); the `web` keeps the last one it saw
5. in the browser: `error` and `unhandledrejection` -> the capture (door 7) -> `POST /api/client_errors` with the last `X-Request-Id`
6. in the `web`: any API error -> the single error handler (door 5) -> the message for its `code` and the messages for its `errors`
7. while `API_DOCS_ENABLED=true` (DEV), the contract is served at `/api/openapi.json` and shown by Scalar at `/api/docs` (door 8); otherwise both paths are unknown routes

## Impact

| Front | What changes |
| --- | --- |
| public API | every unknown path changes from plain text `404 page not found` to a Problem Details `404` with `code` `not_found`; each response now carries its own `request_id`, so the 0001 proof `web_proxy_forwards_api` compares the proxied and direct responses without `request_id` and checks the proxied `request_id` against its `X-Request-Id` (changed during the build) |
| domain | new term: `client error` - a JavaScript error the browser reports; lives in the public HTTP adapter, never persisted |
| domain | the error `code` enum of `docs/api-map.md` gains `malformed_request` (400), because ADR-0013 sends malformed JSON as `400` and no code exists for it; `docs/api-map.md` is updated in the same change |
| `.env.example` | gains `API_DOCS_ENABLED=true`; the 0001 proof comparing `.env.example` with the variables read covers it |
| `docs/requirements.md` | gains RNF-27, the limit of `POST /api/client_errors` per IP (backlog 0003 "Decidir ao construir") |
| stored data | nothing to migrate |
| telemetry | the route of unmatched requests becomes `/` (the catch-all that answers the Problem Details `404`) instead of empty |

## Relations

`None - no stored-data shape change`

## Surface

| Route | In | Out | Status |
| --- | --- | --- | --- |
| `POST /api/client_errors` | `message`, `url`, `stack` (optional), `request_id` (optional) | nothing (`204`); Problem Details on error | `204`, `400`, `422`, `429` |
| `GET /api/openapi.json` | nothing | the contract as JSON, only while `API_DOCS_ENABLED=true` | `200`, `404` |
| `GET /api/docs` | nothing | the Scalar page for the contract, only while `API_DOCS_ENABLED=true` | `200`, `404` |
| any other path or method on the public address | anything | Problem Details `not_found` | `404` |

## Landing

| One-way door | Literal shape | Alternative rejected |
| --- | --- | --- |
| 1. Contract file | `openapi.yaml` at the repository root, `openapi: 3.0.3`, `servers: [{url: /api}]`; schemas `Problem` (`type`, `title`, `status`, `detail`, `code`, `errors`, `request_id`), `FieldError` (`field`, `code`), `ErrorCode` (the 20 codes of `docs/api-map.md` plus `malformed_request`, 21 in all) and `FieldErrorCode` (`required`, `too_long`, `invalid_format`, `invalid_password`, `invalid_option`) | OpenAPI 3.1 - not fully supported by `oapi-codegen` (ADR-0010) |
| 2. Generators and where their output lives | `oapi-codegen` v2, `std-http-server` + `strict-server` + `models` + `embedded-spec`, output committed under the public HTTP adapter, pinned as a Go `tool` in `api/go.mod`; `openapi-typescript` output committed under `web/src/lib/api/`, client from `openapi-fetch`; `make generate` regenerates both | generating at build time without committing - the drift check of ADR-0010 needs the generated code in the diff |
| 3. Problem Details in one place | `Content-Type: application/problem+json`; `type` = `/errors/<code>`; `title` fixed per `code`; `detail` never shown to the student and, for `500`, generic ("An unexpected error occurred."); `request_id` = the span's trace id | building error bodies per handler - ADR-0013 asks for one shape |
| 4. `X-Request-Id` response header | every response on the public address carries `X-Request-Id: <request_id>` | reading the id only from error bodies - a JavaScript error after a successful request would have nothing to correlate with |
| 5. Front-end error handler | one module maps every `ErrorCode` and `FieldErrorCode` to a pt-BR message (a missing code fails the type check), falls back to the `internal_error` message for a non-Problem response or a network failure, and returns `{ message, fields }` | messages per screen - ADR-0013 asks for one handler |
| 6. Client-error limit | per client IP (the connection's remote address), 20 requests per minute with a burst of 20, in memory per `api` process; above it `429` `too_many_attempts` with `Retry-After` in seconds; recorded as RNF-27 | trusting `X-Forwarded-For` now - spoofable without a known proxy; decided with the hosting |
| 7. Client-error body and capture | body `{ message ≤ 1000, url ≤ 2000, stack ≤ 10000 optional, request_id 32 hex optional }`; the browser sends `url` without query string or fragment, no form values, at most 10 reports per page load, and never reports a failure of the report itself | sending the full URL - recovery links carry their token in it (US-04) |
| 8. Contract served by the `api`, in DEV only | `GET /api/openapi.json` from the spec embedded at generation and `GET /api/docs`, an HTML page loading `@scalar/api-reference` at a pinned version from jsDelivr, both registered only while `API_DOCS_ENABLED` is `true` (set in `.env.example`, absent in production) | a separate docs container - one more service for a single page; deciding by an environment name - no such variable exists, and a feature switch says what it does |

- Nothing else in this change is hard to reverse

## Criteria

### S1: The contract generates both sides (P1)

`openapi.yaml` is the source of the server interface and of the client types, and drift is caught.

**Acceptance Criteria**

1. The `api` SHALL serve `POST /api/client_errors` through the handler generated from `openapi.yaml`, so a route missing from the contract does not compile
2. The `web` SHALL call `POST /api/client_errors` through the client typed by the types generated from `openapi.yaml`
3. IF `openapi.yaml` changes and the generated Go or TypeScript code is not regenerated THEN the drift check SHALL exit non-zero naming the stale files
4. WHILE `API_DOCS_ENABLED` is `true`, WHEN `GET /api/openapi.json` is requested THEN the `api` SHALL return `200` with the contract, including `POST /api/client_errors` and the `Problem` schema
5. WHILE `API_DOCS_ENABLED` is `true`, WHEN `GET /api/docs` is requested THEN the `api` SHALL return `200` with an HTML page that loads Scalar pointed at `/api/openapi.json`
21. WHILE `API_DOCS_ENABLED` is unset or not `true` the `api` SHALL answer `GET /api/openapi.json` and `GET /api/docs` with the Problem Details `404` `not_found`

**Independent test:** add a field to `openapi.yaml` without running `make generate` and watch the drift check fail.

### S2: Every error is a Problem Details body (P1)

All failures on the public address share one shape.

**Acceptance Criteria**

6. WHEN the `api` answers any error on the public address THEN the body SHALL be `application/problem+json` with `type` `/errors/<code>`, `title`, `status` equal to the HTTP status, `code` and `request_id`
7. The system SHALL set the `request_id` of a Problem Details body to the trace id of the request's span, the same value as the `request_id` of its access log line
8. WHEN a request reaches a path or method the contract does not define THEN the `api` SHALL answer `404` with `code` `not_found`
9. IF a handler panics or returns an unexpected error THEN the `api` SHALL answer `500` with `code` `internal_error` and the generic `detail`, and SHALL log the real error with the same `request_id`
10. IF a request body is not valid JSON or does not match the contract's types THEN the `api` SHALL answer `400` with `code` `malformed_request`
11. The `api` SHALL add `X-Request-Id` with the `request_id` to every response on the public address

**Independent test:** `curl` an unknown path and a malformed body and read two Problem Details bodies whose `request_id` matches the `X-Request-Id` header and the log.

### S3: Front-end errors reach the API log (P1)

`POST /api/client_errors` records browser errors, limited per IP, without student data.

**Acceptance Criteria**

12. WHEN a valid client error is posted THEN the `api` SHALL answer `204` and write one log record with `msg` `client error`, `message`, `url`, `stack`, the request's own `request_id` and the posted `request_id` as `client_request_id`
13. IF `message` or `url` is missing or empty, a field exceeds its bound, or `request_id` is not 32 lowercase hex characters THEN the `api` SHALL answer `422` with `code` `validation_failed` and one `errors` entry per invalid field, with `required`, `too_long` or `invalid_format`
14. WHEN one IP exceeds 20 requests to `POST /api/client_errors` within a minute THEN the `api` SHALL answer `429` with `code` `too_many_attempts` and a `Retry-After` header in whole seconds, while another IP is still answered `204`
15. WHEN an unhandled error or an unhandled promise rejection occurs in the `web` THEN the `web` SHALL post it to `POST /api/client_errors` with `message`, `stack`, the page URL without query string and fragment, and the last `X-Request-Id` it received
16. IF posting a client error fails THEN the `web` SHALL not report that failure, and the `web` SHALL send at most 10 reports per page load
17. WHEN an error is thrown on purpose in the running `web` THEN its `message` SHALL appear in the `api` log in a `client error` record

**Independent test:** open the `web`, throw an error from the browser console, and find it in the `api` stdout.

### S4: One error handler in the web (P1)

Every API error becomes a pt-BR message chosen by `code`, with field messages from `errors`.

**Acceptance Criteria**

18. WHEN the error handler receives a Problem Details body THEN it SHALL return the message mapped to its `code` and, for each `errors` entry, the message mapped to its `code` under its `field`
19. The error handler SHALL map every `ErrorCode` and every `FieldErrorCode` of the contract to a non-empty message
20. IF the error handler receives a response that is not Problem Details, or a network failure THEN it SHALL return the `internal_error` message and no field messages

**Independent test:** unit tests feed the handler a `422` with two field errors, a `500`, and a network failure.

## Out of scope

| Excluded | Why |
| --- | --- |
| Screens that show the errors | each screen arrives with its item; this item delivers the handler they will use |
| Product routes of `docs/api-map.md` | each arrives with its item, contract first |
| Persisting client errors | ADR-0015 sends them to the log only |
| CI job for the drift check | item 0005 runs it in CI; this item makes the check exist and runnable |

## Assumptions

| Assumption | Chosen default | Rationale | Confirmed? |
| --- | --- | --- | --- |
| Limit of `POST /api/client_errors` | 20 per minute per IP, burst 20 (RNF-27) | a page in an error loop is capped by the 10-per-load client limit; 20 leaves room for two tabs and a reload while stopping a flood | y |
| Scalar version source | jsDelivr CDN at a pinned version | no build step or vendored bundle for one page; the page is for developers | y |
| Field error codes | `required`, `too_long`, `invalid_format` now; `invalid_password` and `invalid_option` declared for items 0006 and 0018 | `docs/api-map.md` names the last two; the first three cover length and format rules | y |
| Frontend unit tests | Vitest, as ADR-0017 names | first front-end unit test in the repo | y |

**Open questions:** none - all resolved or logged above.

## Observable

| Surface | Decision | Landing |
| --- | --- | --- |
| API `POST /api/client_errors` | response shape | AC 12 |
| API `POST /api/client_errors` | error shape and codes | AC 6, AC 10, AC 13, AC 14 |
| API `POST /api/client_errors` | who may call it | public, by design (ADR-0015); limited per IP, AC 14 |
| API `POST /api/client_errors` | what happens at the rate limit | AC 14 |
| API all routes | versioning | n/a - no external consumer; the contract and both clients ship together in the monorepo (ADR-0016) |
| API `GET /api/openapi.json`, `GET /api/docs` | response shape | AC 4, AC 5 |
| API `GET /api/openapi.json`, `GET /api/docs` | who may call it | DEV only, AC 21 - decided by the user |
| API `GET /api/openapi.json`, `GET /api/docs` | rate limit | n/a - DEV only, static content |
| API unknown routes | error shape and codes | AC 8 |
| command `make generate` and the drift check | output and exit codes | AC 3 |
| screen any | error state | AC 18-20 - the handler every screen will use; no screen in this item |
| screen any | empty, loading, unauthorised | n/a - no screen in this item |
| document `docs/api-map.md`, `docs/requirements.md` | structure | Impact - one code row and one RNF row, in the existing tables |

## Sources

- `docs/backlog/0003-fundacao-contrato-e-erros.md` - scope and "Pronto quando"
- ADR-0010, ADR-0013, ADR-0015 - contract first, Problem Details, client errors
- `docs/api-map.md` - the `code` enum and the `client_errors` row
