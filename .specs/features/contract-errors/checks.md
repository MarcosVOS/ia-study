# 0003 Contract and errors checks

Profile: standard
Plan: `.specs/features/contract-errors/plan.md`

24 checks in 4 slices · 8 one-way doors · 0 open, of which 0 block

Proof conventions: Go proofs from the repository root; front-end proofs with Node.js 24
(`source ~/.nvm/nvm.sh && nvm use 24`), Vitest selected by file and test name; shell proofs in
`tests/dev/dev_env_test.sh <test>`, run sequentially. The public-handler tests build the handler
the `api` serves, wrapped in the telemetry middleware with in-memory signals where a check reads
the `request_id` or the log.

## Checks

### S1 - The contract generates both sides · ~8 files · ~30 KB · ~8k

**C1** - The public handler serves `POST /api/client_errors` through the router generated from `openapi.yaml` (a valid body answers `204`), and the implementation is asserted at compile time to satisfy the generated strict interface (AC 1)
Proof: `go -C api test ./internal/adapters/in/http -run '^TestClientErrorRouteFromContract$'`

**C2** - The `web` posts client errors through the `openapi-fetch` client typed by the generated `paths`, and `svelte-check` passes with no type error (AC 2)
Proof: `npm --prefix web test -- src/lib/api/client.test.ts -t 'posts client errors through the generated client'`
Proof: `npm --prefix web run check`

**C3** - With `openapi.yaml` changed and nothing regenerated, the drift check exits non-zero and names both `api.gen.go` and `schema.d.ts`; with everything regenerated it exits `0` (AC 3)
Proof: `tests/dev/dev_env_test.sh generated_code_drift_detected`
Proof: `tests/dev/dev_env_test.sh generated_code_up_to_date`

**C4** - With docs enabled, `GET /api/openapi.json` answers `200` with JSON whose `paths` contain `/client_errors` with `post` and whose `components.schemas` contain `Problem` (AC 4)
Proof: `go -C api test ./internal/adapters/in/http -run '^TestOpenAPIJSON$'`

**C5** - With docs enabled, `GET /api/docs` answers `200` `text/html` loading `@scalar/api-reference@1.76.0` from jsDelivr with `url: '/api/openapi.json'` (AC 5)
Proof: `go -C api test ./internal/adapters/in/http -run '^TestDocsPage$'`

**C6** - With docs disabled, `GET /api/openapi.json` and `GET /api/docs` answer the Problem Details `404` `not_found`; the `api` enables them only for `API_DOCS_ENABLED=true`, not for unset, empty or `false` (AC 21)
Proof: `go -C api test ./internal/adapters/in/http -run '^TestDocsDisabled$'`
Proof: `go -C api test ./internal/config -run '^TestLoadDocsEnabled$'`

### S2 - Every error is a Problem Details body · ~4 files · ~15 KB · ~4k

**C7** - Each error status the public handler produces - `400`, `404`, `422`, `429`, `500` - has `Content-Type: application/problem+json` and a body with `type` `/errors/<code>`, a non-empty `title`, `status` equal to the HTTP status, the expected `code` and a 32-hex `request_id` (AC 6)
Proof: `go -C api test ./internal/adapters/in/http -run '^TestProblemShape$'`

**C8** - In the `api` assembly, the `request_id` of a Problem Details body equals the trace id of its span and the `request_id` of its access log line (AC 7)
Proof: `go -C api test ./cmd/api -run '^TestProblemRequestIDMatchesTrace$'`

**C9** - `GET /api/client_errors`, `POST /api/nope` and `GET /` answer `404` `not_found` (AC 8)
Proof: `go -C api test ./internal/adapters/in/http -run '^TestUnknownRouteNotFound$'`

**C10** - A panic in a handler and an error returned by a strict handler both answer `500` `internal_error` with `detail` `An unexpected error occurred.`, the real error text appears in no response, and one log record carries it with the same `request_id` (AC 9)
Proof: `go -C api test ./internal/adapters/in/http -run '^TestPanicIsInternalError$|^TestHandlerErrorIsInternalError$'`

**C11** - A body that is not JSON, and a body whose `message` is a number, answer `400` `malformed_request` (AC 10)
Proof: `go -C api test ./internal/adapters/in/http -run '^TestMalformedBody$'`

**C12** - Responses `204`, `404`, `422` and the docs `200` all carry `X-Request-Id` equal to the request's trace id (AC 11)
Proof: `go -C api test ./internal/adapters/in/http -run '^TestRequestIDHeader$'`

### S3 - Front-end errors reach the API log · ~6 files · ~20 KB · ~5k

**C13** - A valid client error answers `204` and writes exactly one log record with `msg` `client error`, the posted `message`, `url` and `stack`, `client_request_id` = the posted `request_id`, and a `request_id` of the request's own trace (AC 12)
Proof: `go -C api test ./internal/adapters/in/http -run '^TestClientErrorLogged$'`

**C14** - `422` `validation_failed` with exactly the listed `errors` for: `message` missing, `message` empty, `url` missing (`required`); `message` 1001, `url` 2001, `stack` 10001 characters (`too_long`); `request_id` not 32 lowercase hex (`invalid_format`); and `204` at exactly 1000, 2000 and 10000 characters (AC 13)
Proof: `go -C api test ./internal/adapters/in/http -run '^TestClientErrorValidation$'`
Proof: `go -C api test ./internal/adapters/in/http -run '^TestClientErrorBodyTooLarge$'`

**C15** - From one IP, 20 posts answer `204` and the 21st answers `429` `too_many_attempts` with a `Retry-After` header that is a positive whole number of seconds; a post from another IP right after answers `204` (AC 14)
Proof: `go -C api test ./internal/adapters/in/http -run '^TestClientErrorRateLimit$|^TestClientErrorRateLimitCountsMalformedBodies$|^TestRetryAfterIsRoundedUp$'`

**C16** - The capture posts an `error` event and an `unhandledrejection` event with `message`, `stack`, the page URL stripped of query string and fragment, and the last `X-Request-Id` the client received (AC 15)
Proof: `npm --prefix web test -- src/lib/api/capture.test.ts -t 'reports unhandled errors and rejections'`

**C17** - A failed report triggers no further report, and the 11th error of a page load is not sent (AC 16)
Proof: `npm --prefix web test -- src/lib/api/capture.test.ts -t 'never reports its own failure and stops at 10'`

**C18** - With the `api` and the Vite dev server running, an error thrown in the page loaded by headless Chrome appears in the `api` stdout as a `client error` record with that message (AC 17)
Proof: `tests/dev/dev_env_test.sh web_client_error_reaches_log`

**C19** - `docs/api-map.md` lists `malformed_request` with status `400`, and `docs/requirements.md` has RNF-27 with 20 requests per minute per IP (Impact)
Proof: `tests/dev/dev_env_test.sh docs_contract_errors_updated`

### S4 - One error handler in the web · ~3 files · ~8 KB · ~2k

**C20** - Given a `422` Problem with two `errors`, the handler returns the `validation_failed` message and the messages of both field codes under their fields; given a `409` `subject_name_taken`, its message and no fields (AC 18)
Proof: `npm --prefix web test -- src/lib/api/errors.test.ts -t 'maps the code and the field errors'`

**C21** - The handler's message tables have exactly the 21 `ErrorCode` and 5 `FieldErrorCode` values of `openapi.yaml`, each mapped to a non-empty message (AC 19)
Proof: `npm --prefix web test -- src/lib/api/errors.test.ts -t 'covers every code of the contract'`
Proof: `npm --prefix web run check`

**C22** - Given a non-Problem response (HTML `502`) or a network failure, the handler returns the `internal_error` message and no fields (AC 20)
Proof: `npm --prefix web test -- src/lib/api/errors.test.ts -t 'falls back to internal_error'`

### Regression

**C23** - The 0001 and 0002 shell proofs that touch the public address still pass: the Vite proxy returns what the `api` returns, health stays off the public address, and `.env.example` matches the variables read (Impact)
Proof: `tests/dev/dev_env_test.sh web_proxy_forwards_api`
Proof: `tests/dev/dev_env_test.sh exec_public_has_no_health`
Proof: `tests/dev/dev_env_test.sh repo_env_example_matches`

**C24** - The whole Go suite and `go vet` pass (Impact)
Proof: `go -C api vet ./... && go -C api test ./... -count=1`

## Coverage

| Set (size) | Member -> proof | Unproven |
| --- | --- | --- |
| `POST /api/client_errors` statuses (4) | 204 C1, C13 · 400 C11 · 422 C14 · 429 C15 | - |
| `GET /api/openapi.json` statuses (2) | 200 C4 · 404 C6 | - |
| `GET /api/docs` statuses (2) | 200 C5 · 404 C6 | - |
| unknown routes (3 shapes) | unknown path C9 · known path, other method C9 · root C9 | - |
| error statuses the handler produces (5) | 400 C7, C11 · 404 C7, C9 · 422 C7, C14 · 429 C7, C15 · 500 C7, C10 | - |
| `500` sources (2) | panic C10 · handler error C10 | - |
| field rules (10) | `message` missing C14 · `message` empty C14 · `url` missing C14 · `message` too long C14 · `url` too long C14 · `stack` too long C14 · `request_id` format C14 · `message` at 1000 C14 · `url` at 2000 C14 · `stack` at 10000 C14 | - |
| `API_DOCS_ENABLED` values (4) | `true` C4, C5, C6 · unset C6 · empty C6 · `false` C6 | - |
| browser events (2) | `error` C16 · `unhandledrejection` C16 | - |
| `ErrorCode` (21) | C21, table-driven over all 21, read from `openapi.yaml` | - |
| `FieldErrorCode` (5) | C21, table-driven over all 5, read from `openapi.yaml` | - |
| handler inputs (4) | Problem with fields C20 · Problem without fields C20 · non-Problem C22 · network failure C22 | - |
| generated sides (2) | Go C1, C3 · TypeScript C2, C3 | - |
| startup config: public handler assembly (2) | handler tests C1-C15 · `cmd/api` C8, C18, C23 | - |
| Landing doors (8) | 1 C3, C4, C21 · 2 C1, C2, C3 · 3 C7, C10 · 4 C12 · 5 C20-C22 · 6 C15, C19 · 7 C14, C16, C17 · 8 C4, C5, C6 | - |

- Claims naming a status, code or field: C1, C4-C15, C20-C22 - each proof sends the request or feeds the handler the response
- No other check claims more than the single case its proof exercises

## Test policy

| Code | Required proofs | Coverage expectation |
| --- | --- | --- |
| Decides, reached across a boundary (validation, limiter, problem writer, routing) | one at the HTTP boundary of the public handler **and**, where the decision reaches the running process, one through the executable | each row of the decision table at the handler boundary |
| Decides, no I/O (front-end error handler, capture) | one Vitest unit test | one case per input shape and per guard |
| Generated code | none of its own | proven through the code that uses it (C1, C2) and the drift check (C3) |

Evidence:

- client-error validation: 3 required, 3 length bounds, 1 format rule -> decides, 7 rows
- per-IP limiter: allow, deny with `Retry-After`, independent keys -> decides
- error handler: Problem with and without fields, non-Problem, network failure -> decides
- capture: two event kinds, URL stripping, self-failure guard, per-load cap -> decides
- closest analogue in the repo: `api/internal/adapters/in/health` (decides, proven at the handler boundary and through the executable)

Cost: 13 Go tests, 6 Vitest tests, 5 shell proofs.

## Swept

- validation: C11, C14
- failure modes: C10, C17, C22
- idempotency: n/a - a client error is a log line; a repeated report is two lines, by design
- authorization: C6 (docs only in DEV), C15 (per-IP limit on a public route)
- concurrency: C15 - the limiter keys each IP independently; it is shared by concurrent requests and guarded by its own lock
- data lifecycle: n/a - client errors are not persisted (ADR-0015)
- dependency failure: C22 - the network failure path of the web handler
- state transitions: n/a - no state machine in this item
- observability: C8, C12, C13, C18

## Handoff

- S1-S4 together ≈ 19k tokens (about 25 new or changed files - contract, generated Go and TypeScript, handler, problem writer, limiter, web client, capture and error handler, tests - ~75 KB, of which the generated files are ~35 KB read once), under the 150k budget - one builder

- **Boundary:** C1-C24 closed; every proof green at the commit that adds this line
- **Settled mid-build:** the user made Scalar DEV-only (`API_DOCS_ENABLED`, AC 21) during the plan review; `openapi-typescript` 7.13 declares TypeScript 5 as a peer while the project uses 6, resolved with an npm `overrides` entry and verified by generating; the 0001 proof `web_proxy_forwards_api` now compares the proxied and direct responses without `request_id`, because every response has its own (plan Impact updated); the `ErrorCode` count in Landing door 1 was corrected to 20 codes from `docs/api-map.md` plus `malformed_request`
- **Abandoned:** `oapi-codegen -o` for the drift check - ignored when the configuration sets `output`, so the check writes a temporary copy of the configuration

Round 2, after the first verification (FAIL, 4 of 28 faults survived, and malformed bodies
escaped the limiter): the limiter moved before the body is read and the body is capped at
32 KiB (`TestClientErrorRateLimitCountsMalformedBodies`, `TestClientErrorBodyTooLarge`); C15
now varies the source port per request and asserts `Retry-After` = `3`; C14 adds uppercase,
31- and 33-character `request_id` cases; C16 and C18 load a URL with a token in the query string
and a fragment and assert neither is sent nor logged; `TestEveryCodeHasStatusAndTitle` covers the
status and title tables; the Vitest proofs run through `npm --prefix web test` so
`web/vitest.config.ts` is loaded. Nothing removed or weakened.

Round 3, after the second verification (FAIL: the 32 KiB body cap from round 2 rejected valid
client errors written in multi-byte characters, because the contract counts characters and the
cap counts bytes): the cap is 160 KiB, above the largest valid body (every field at its character
limit, every character as a 12-byte `\u` surrogate pair, ~156 KB), and
`TestClientErrorBodyTooLarge` sends that body and a raw multi-byte one (both `204`) and a body one
byte over the cap (`400`) - added as a proof of C14. The exact `Retry-After` moved to
`TestRetryAfterIsRoundedUp`, with a fixed clock (3, 3, 2 and 1 s at 0, 0.5, 1.5 and 2.9 s after the
burst), because the HTTP-level value depended on how fast the burst ran; the HTTP test keeps a
1-3 s bound. Nothing removed or weakened.

Closed without a fourth round: the third verification (FAIL) left two test gaps, no code
defect, and the user chose to open the PR with them accepted - (1) the body-cap test does not
send a chunked body nor one whose bytes exceed the cap while its characters do not, so a
`Content-Length`-only or character-counting cap would pass; (2) the HTTP test bounds
`Retry-After` to 1-3 s instead of asserting the middleware uses the rounding the unit test
proves. Both are follow-ups.
