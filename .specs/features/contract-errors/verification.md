# 0003 Contract and errors verification

**Verdict**: FAIL
**Profile**: standard
**Diff range**: main..d182438 (main = a10d9b6; round 3 fix range 1681de0..d182438 = d182438)
**Round**: 3 - scoped (every proof re-run at d182438; faults re-injected on the surfaces d182438 touched or created - the body cap, `retryAfter`, the injected clock and the HTTP `Retry-After` bound; untouched fault surfaces carried from 94da046 and 632eac3)
**Verifier**: independent fresh sub-agent, round 3 (author != verifier; did not write the code, the tests, the plan, the checks or the round 1 and round 2 reports; no inherited build context)

Scope. Every check C1-C24 of `checks.md`, over `main..d182438` on `feature/contract-errors`. All
proofs were run by this Verifier at `d182438`: the 19 Go tests named by the checks plus
`TestEveryCodeHasStatusAndTitle` in one
`go -C api test ./internal/adapters/in/http ./internal/config ./cmd/api -run '^(...19 names...)$' -v -count=1`
invocation, each shown as `--- PASS`, three packages `ok`; `go -C api vet ./... && go -C api test ./... -count=1`
exit 0 (8 packages ok); `npm --prefix web test -- --reporter=verbose` with Node.js 24 (root
`/Users/marck/Developer/projects/IA_STUDY_/web`, 3 files, 6 tests, each `✓`); `npm --prefix web run check`
(0 errors, 0 warnings); then the seven shell proofs sequentially, each exit code read directly,
with ports 8080/8081/8082/5173 free (`lsof` exit 1) before every proof. No `node_modules/` at the
repo root.

Faults were injected only in a scratch worktree (`git worktree add /tmp/ce-verify3 HEAD`),
reverted after each mutant (`git checkout -- .`) and removed at the end
(`git worktree remove --force`, `git worktree prune`). The real tree's `git status --short` was
empty before and is empty after, apart from this report.

The round 2 finding is closed: a contract-valid body at every character bound, in the worst-case
JSON encoding (156082 bytes) and in raw multi-byte UTF-8, now answers `204`, and lowering the cap
below it is caught by the `204` assertion itself. The `Retry-After` rounding is now deterministic.
The verdict is FAIL because three of the eight faults on the surfaces d182438 touched survived:
the over-cap case of `TestClientErrorBodyTooLarge` cannot tell a byte cap from a `Content-Length`
check or a character count, and the HTTP `1-3` bound cannot tell the middleware calling
`retryAfter` from one that truncates inline. None contradicts the claim text of C1-C24; all three
are assertions that pass under a plausible wrong implementation. This is the third round, the
bound in `verify.md`, so the decision goes to the user.

## Binding sources

Step 1 is owed only under `ui`. Carried from 632eac3: d182438 touched no binding source, no plan
`Surface` row and no check's claim (it added a proof to C14 and a test to C15), so the round 1
comparison stands.

| Source | Opened | Contradiction | Uncovered |
| --- | --- | --- | --- |
| `docs/backlog/0003-fundacao-contrato-e-erros.md` | yes - round 1, carried from 632eac3 | none | - |
| `docs/adr/0010-contract-first-openapi.md` | yes - round 1, carried from 632eac3 | none | - |
| `docs/adr/0013-problem-details-errors.md` | yes - round 1, carried from 632eac3 | none | - |
| `docs/adr/0015-observability.md` "Erros no front-end" | yes - round 1, carried from 632eac3 | none | - |
| `docs/api-map.md` `code` table and `client_errors` row | yes - round 1, carried from 632eac3 | none | - |

## Checks

Verified at d182438 (all proofs re-run). Citations refreshed for `public_test.go` (touched by the
fix; lines moved by +2 to +3); `client.test.ts`, `capture.test.ts`, `errors.test.ts`,
`config_test.go`, `main_test.go` and `dev_env_test.sh` are unchanged since 94da046 and their
citations carry.

| Check | Claim | Proof run | Evidence | Result |
| --- | --- | --- | --- | --- |
| C1 | contract router serves `POST /api/client_errors` -> `204`; compile-time strict interface | Go batch, `--- PASS: TestClientErrorRouteFromContract` | `api/internal/adapters/in/http/public_test.go:100` - `var _ StrictServerInterface = (*server)(nil)`; `:102` - `r.code != 204` | PASS |
| C2 | web posts via the `openapi-fetch` client typed by `paths`; `svelte-check` clean | Vitest `✓ posts client errors through the generated client`; `npm --prefix web run check` exit 0 | `web/src/lib/api/client.test.ts:17-19` - method `POST`, pathname `/api/client_errors`, body `toEqual({ message, url })`; `web/src/lib/api/client.ts:16` - `createClient<paths>` | PASS |
| C3 | drift check names both stale files and exits non-zero; `0` when regenerated | `generated_code_drift_detected` exit 0; `generated_code_up_to_date` exit 0 | `tests/dev/dev_env_test.sh:463` - check passing -> fail; `:464` - grep `api.gen.go`; `:465` - grep `schema.d.ts`; `:449` - clean tree must pass | PASS |
| C4 | docs on: `/api/openapi.json` `200` with `/client_errors` `post` and `Problem` | Go batch, `--- PASS: TestOpenAPIJSON` | `public_test.go:110` - `r.code != 200`; `:122` - `spec.Paths["/client_errors"]["post"]`; `:125` - `spec.Components.Schemas["Problem"]` | PASS |
| C5 | docs on: `/api/docs` `200` `text/html`, Scalar `1.76.0` from jsDelivr, `url: '/api/openapi.json'` | Go batch, `--- PASS: TestDocsPage` | `public_test.go:134` - `r.code != 200 OR !HasPrefix(Content-Type, "text/html")`; `:137` - body contains `https://cdn.jsdelivr.net/npm/@scalar/api-reference@1.76.0/` and `url: '/api/openapi.json'` | PASS |
| C6 | docs off: both paths Problem `404` `not_found`; only `true` enables | Go batch, `--- PASS: TestDocsDisabled`, `--- PASS: TestLoadDocsEnabled` | `public_test.go:148` - `r.code != 404 OR r.problem.Code != NotFound` for both paths (`:146`); `api/internal/config/config_test.go:88-91` - `""`, `"false"`, `"1"` -> false, `"true"` -> true; `:94-95` - unset -> false | PASS |
| C7 | `400/404/422/429/500` all problem+json with type, title, status, code, 32-hex request_id | Go batch, `--- PASS: TestProblemShape` | `public_test.go:157` - `r.code != status OR !HasPrefix(Content-Type, "application/problem+json")`; `:161` - `p.Type != "/errors/"+code OR p.Title == "" OR p.Status != status OR p.Code != code OR !hex32.MatchString(p.RequestId)`; the 5 statuses at `:180-188` | PASS |
| C8 | `api` assembly: Problem `request_id` == span trace id == access log `request_id` | Go batch, `--- PASS: TestProblemRequestIDMatchesTrace` | `api/cmd/api/main_test.go:82` - `TraceID().String() != problem.RequestID`; `:91` - `access["request_id"] != problem.RequestID` | PASS |
| C9 | `GET /api/client_errors`, `POST /api/nope`, `GET /` -> `404` `not_found` | Go batch, `--- PASS: TestUnknownRouteNotFound` | `public_test.go:194` - `checkProblem(..., 404, NotFound)` over the three requests | PASS |
| C10 | panic and strict handler error -> `500` `internal_error`, generic detail, no leak, one log record with same request_id | Go batch, `--- PASS: TestPanicIsInternalError`, `--- PASS: TestHandlerErrorIsInternalError` | `public_test.go:201` - `*Detail != "An unexpected error occurred."`; `:204` - body contains secret -> leak; `:208-213` - `found != 1` for log lines with the secret and the problem's `request_id` | PASS |
| C11 | not-JSON and `message` as number -> `400` `malformed_request` | Go batch, `--- PASS: TestMalformedBody` | `public_test.go:230-231` - `checkProblem(..., 400, MalformedRequest)` for `not json` and `{"message":5,...}` | PASS |
| C12 | `204`, `404`, `422`, docs `200` carry `X-Request-Id` == trace id | Go batch, `--- PASS: TestRequestIDHeader` | `public_test.go:249` - `r.header.Get("X-Request-Id") != want` (span trace id) over the four cases at `:237-240` | PASS |
| C13 | valid -> `204` and exactly one `client error` record with message, url, stack, client_request_id, own request_id | Go batch, `--- PASS: TestClientErrorLogged` | `public_test.go:258` - `r.code != 204`; `:262` - `len(lines) != 1`; `:267-268` - `message`, `url`, `stack`, `client_request_id`, `request_id == trace` | PASS |
| C14 | 7 invalid rules -> `422` `validation_failed` with exactly the listed error; `204` at 1000/2000/10000 characters | Go batch, `--- PASS: TestClientErrorValidation`, `--- PASS: TestClientErrorBodyTooLarge` | `public_test.go:298` - `checkProblem(..., 422, ValidationFailed)`; `:299` - `len(*Errors) != 1 OR (*Errors)[0] != c.want` over `:285-294`; `:304` - ASCII boundary body `r.code != 204`; `:379` - largest valid body (every field at its limit as `😀`, 156082 bytes) `r.code != 204`; `:385` - raw `日`/`😀` body at the limits `r.code != 204` (closes round 2 finding 1) | PASS |
| C15 | 20 x `204`, 21st `429` `too_many_attempts` with positive whole-second `Retry-After`; other IP `204` | Go batch, `--- PASS: TestClientErrorRateLimit`, `--- PASS: TestClientErrorRateLimitCountsMalformedBodies`, `--- PASS: TestRetryAfterIsRoundedUp` | `public_test.go:313` - posts 1-20 from `10.3.0.1:<40000+i>` `r.code != 204`; `:318` - 21st `checkProblem(..., 429, TooManyAttempts)`; `:321` - `Atoi(Retry-After)` error OR `s < 1 OR s > 3`; `:324` - other IP `!= 204`; `:363` - 21st malformed post `429`; `:345-347` - fixed clock `ok OR retryAfter(wait) != c.want` for 3/3/2/1 at 0/0.5/1.5/2.9 s; `:351-352` - allowed at 3 s. See finding 2: the HTTP bound does not pin the middleware to `retryAfter` | PASS |
| C16 | capture posts `error` and `unhandledrejection` with message, stack, URL without query/fragment, last X-Request-Id | Vitest `✓ reports unhandled errors and rejections` | `web/src/lib/api/capture.test.ts:37-42` - `sent[0]` `toEqual({ message, stack, url: 'http://localhost:5173/redefinir-senha', request_id })`; `:44` - rejection url; `:46-48` - url `not.toMatch(/[?#]/)`, body `not.toContain('secret-token')`, `not.toContain('step-2')` | PASS |
| C17 | failed report not reported; 11th error not sent | Vitest `✓ never reports its own failure and stops at 10` | `capture.test.ts:66` - `calls` `toBe(1)`; `:67` - no unhandled rejection; `:70` - `calls` `toBe(10)` after 11 errors | PASS |
| C18 | headless Chrome error appears in `api` stdout as `client error`, URL stripped | `web_client_error_reaches_log` exit 0 (record: `"msg":"client error","message":"Uncaught Error: client-error-probe-90364","url":"http://localhost:5173/"`) | `tests/dev/dev_env_test.sh:478` - page `/?token=secret-token-$$#frag-$$`; `:484` - record absent -> fail; `:485` - `jq -r .url` must equal `http://localhost:5173/`; `:486` - token or fragment in the line -> fail | PASS |
| C19 | api-map lists `malformed_request` 400; RNF-27 with 20 per minute | `docs_contract_errors_updated` exit 0 | `tests/dev/dev_env_test.sh:490` - grep `` `malformed_request` `` 400 row; `:491` - RNF-27 row contains `20 por minuto` | PASS |
| C20 | 422 with two errors -> validation_failed + both field messages; 409 -> its message, no fields | Vitest `✓ maps the code and the field errors` | `web/src/lib/api/errors.test.ts:24` - `got.message` `toBe(errorMessages.validation_failed)`; `:25` - `got.fields` `toEqual({ name, email })`; `:33` - `toEqual({ message: subject_name_taken, fields: {} })` | PASS |
| C21 | tables have exactly the 21 + 5 codes of `openapi.yaml`, non-empty | Vitest `✓ covers every code of the contract`; `npm --prefix web run check` exit 0 | `errors.test.ts:39-40` - lengths 21 and 5 read from `openapi.yaml`; `:41-42` - sorted keys `toEqual` the contract enums; `:44` - `m.trim()` `not.toBe('')` | PASS |
| C22 | HTML 502 and network failure -> internal_error, no fields | Vitest `✓ falls back to internal_error` | `errors.test.ts:50` - HTML string `toEqual(fallback)`; `:51` - `TypeError('Failed to fetch')` `toEqual(fallback)`; `:52` - `{ status: 502 }` `toEqual(fallback)` | PASS |
| C23 | 0001/0002 shell proofs on the public address still pass | `web_proxy_forwards_api` exit 0; `exec_public_has_no_health` exit 0; `repo_env_example_matches` exit 0 | `tests/dev/dev_env_test.sh:269` - proxied and direct equal after `jq -cS 'del(.request_id)'` plus status; `:274` - proxied `request_id` 32-hex and equal to `X-Request-Id`; `:232` - `[ "$code" = 404 ]`; `:312` - defined vs read equal | PASS |
| C24 | whole Go suite and `go vet` pass | `go -C api vet ./... && go -C api test ./... -count=1` exit 0, 8 packages ok | `api/internal/adapters/in/http/public_test.go:99-409` and `api/cmd/api/main_test.go:64` run inside the suite; every package `ok` | PASS |

(In the evidence cells, `OR` stands for the Go `||`.)

Every Go name resolves to a `func Test...` (`public_test.go:99,107,130,144,178,191,218,223,228,234,255,273,309,329,356,370,393`,
`main_test.go:64`, `config_test.go:87`); every Vitest name to an `it(...)` (`client.test.ts:5`,
`capture.test.ts:28,52`, `errors.test.ts:12,36,48`); every shell name to a `test_<name>` function
(`dev_env_test.sh:224,256,300,448,452,468,489`). No filter matched nothing; the new
`TestRetryAfterIsRoundedUp` is in this diff (d182438).

## Coverage

Recomputed at d182438 for the rows whose authority d182438 touched (field bounds, request body
size, limiter); the other rows carried from 94da046 / 632eac3.

| Set (size) | Recomputed from | Member -> proof | Unproven |
| --- | --- | --- | --- |
| `POST /api/client_errors` statuses (4 + `500`) | `openapi.yaml` responses; plan Surface - carried from 94da046 | 204 C1, C13 · 400 C11 · 422 C14 · 429 C15 · 500 C10 | - |
| `GET /api/openapi.json`, `GET /api/docs` statuses (2 each) | plan Surface - carried from 632eac3 | 200 C4, C5 · 404 C6 | - |
| unknown routes (3 shapes) | plan Surface - carried from 632eac3 | C9 | - |
| error statuses produced (5) | `http.go`, `limit.go:78`, `client_errors.go` - carried from 94da046 (`limit.go` only renumbered) | 400 C7, C11 · 404 C7, C9 · 422 C7, C14 · 429 C7, C15 · 500 C7, C10 | - |
| `ErrorCode` -> status and title tables (21) | `openapi.yaml` enum; `problem.go` - carried from 94da046 | `TestEveryCodeHasStatusAndTitle`, run in C24 | - |
| field rules (AC 13, door 7) | plan AC 13; `openapi.yaml:57,60,64` `maxLength` (characters); `client_errors.go:25` `utf8.RuneCountInString` - verified at d182438 | required x3, too_long x3, `request_id` format x4 C14 (`public_test.go:285-294`) · ASCII boundaries C14 (`:304`) · worst-case `\u` boundaries C14 (`:379`) · raw multi-byte boundaries C14 (`:385`) | - |
| request body size (decision from 19e385b, resized in d182438) | `limit.go:19-21,81` - `MaxBytesReader(w, r.Body, 160 << 10)`, a cap on bytes read whatever the framing - verified at d182438 | largest valid body under the cap -> `204` (`:379`) · ASCII body over the cap with a known `Content-Length` -> `400` (`:390`) | the cap is not proven to count bytes read: a `Content-Length`-only check (F3) and a rune count (F4) both pass `TestClientErrorBodyTooLarge`; no case sends an over-cap body without `Content-Length` (chunked) or one whose bytes exceed the cap while its characters do not |
| limiter decisions (door 6, AC 14) | plan door 6; `limit.go:39-57,69-90` - verified at d182438 | allow C15 · deny C15 (`:318`) · `Retry-After` whole seconds 1-3 over HTTP (`:321`) · `retryAfter` = ceil(wait) with fixed clock (`:345-347`) · clock injected (`:351-352`) · key = IP without port (`:313,317`) · independent IPs (`:324`) · malformed bodies counted (`:363`) | the middleware's use of `retryAfter` (ceil): a middleware truncating inline answers `2` right after the burst, inside the `1-3` bound (F10) |
| `API_DOCS_ENABLED` values (4) | plan AC 21; `config.go:48` - carried from 632eac3 | `true` C4-C6 · unset, empty, `false` C6 | - |
| browser events (2) | plan AC 15; `capture.ts` - carried from 632eac3 | C16 | - |
| capture guards (door 7, AC 15-16) | plan door 7; `capture.ts:20-31` - carried from 94da046 | per-load cap C17 · self-failure C17 · `request_id` C16 · no query string, no fragment C16, C18 | - |
| `ErrorCode` (21), `FieldErrorCode` (5) in the web | `openapi.yaml` enums - carried from 632eac3 | C21 | - |
| handler inputs (4) | plan AC 18-20 - carried from 632eac3 | C20, C22 | - |
| generated sides (2) | plan door 2 - carried from 632eac3 | Go C1, C3 · TypeScript C2, C3 | - |
| startup config: public handler assembly | `api/cmd/api/main.go` builds `tel.Middleware(httpin.NewPublicHandler(...))`; the limiter is inside `NewPublicHandler` - carried from 94da046 (d182438 changed neither file) | handler tests C1-C15 · `cmd/api` C8 · executable C18, C23 | - |
| Landing doors (8) | plan Landing - verified at d182438 for doors 6 and 7 | 1 C3, C4, C21 · 2 C1-C3 · 3 C7, C10 · 4 C12 · 5 C20-C22 · 6 C15, C19 · 7 C14, C16, C17 · 8 C4-C6 | - (door 7 bounds now honoured for multi-byte text; the gaps above are in the cap and the `Retry-After` wiring, not in a door's literal shape) |

## Test policy rows

| Row | Files it classifies | Required proof | Expectation met |
| --- | --- | --- | --- |
| Decides, reached across a boundary (validation, limiter, problem writer, routing) | `http.go`, `problem.go`, `limit.go`, `client_errors.go`, `docs.go` - re-judged at d182438 | handler boundary C1, C4-C15 · executable C18, C23 | yes - every row of the decision table that a check names now has a case at the handler boundary, including the length bounds in multi-byte characters (round 2's unmet row); the cap-framing and `Retry-After`-wiring gaps are recorded as surviving faults, not as a missing row |
| Decides, no I/O (front-end error handler, capture) | `errors.ts`, `capture.ts`, `client.ts` - carried from 94da046 | Vitest C2, C16, C17, C20-C22 | yes |
| Generated code | `api.gen.go`, `schema.d.ts` - carried from 632eac3 | through C1, C2, C3 | yes |

## Faults injected

Round 3 rows verified at d182438 (scratch worktree `/tmp/ce-verify3`); rows marked "carried" were
killed at 94da046 or 632eac3 on code d182438 did not change, and their proofs were re-run green at
d182438.

| Mutation | Location | Killed |
| --- | --- | --- |
| F1 cap 160 KiB -> 152 KiB (below the 156082-byte largest valid body) | `api/internal/adapters/in/http/limit.go:21` | yes - `TestClientErrorBodyTooLarge` failed at the test-side guard (`public_test.go:377`, "156082 bytes, above the 155648-byte cap") |
| F1b same, with the test-side length guard disabled in the scratch | `limit.go:21` | yes - `TestClientErrorBodyTooLarge` failed at the behaviour (`public_test.go:380`, "status 400 ... request body too large") |
| F2 cap removed (`MaxBytesReader` line deleted) | `limit.go:81` | yes - `TestClientErrorBodyTooLarge` failed (`public_test.go:390`, `422` instead of `400`) |
| F3 cap counts something else: `if r.ContentLength > maxClientErrorBody` -> `400`, replacing `MaxBytesReader` (a chunked or length-less body is never capped) | `limit.go:81` | no - `TestClientErrorBodyTooLarge` passed: `httptest.NewRequest` with a `strings.Reader` sets `ContentLength`. Probe (throwaway test, deleted): the same over-cap body with `ContentLength = -1` answers `400` at d182438 and `422 too_long` under F3, i.e. read and decoded in full |
| F4 cap counts something else: `io.ReadAll` then `utf8.RuneCount(body) > maxClientErrorBody` -> `400` (characters, not bytes; unbounded read) | `limit.go:81` | no - `TestClientErrorBodyTooLarge` passed: the over-cap body is ASCII, so bytes = runes |
| F5 `retryAfter` `math.Ceil` -> `math.Floor` | `limit.go:89` | yes - `TestRetryAfterIsRoundedUp` failed (`public_test.go:347`, "500ms ... Retry-After "2", want "3"") |
| F6 `retryAfter` `math.Ceil` -> `math.Round` | `limit.go:89` | yes - `TestRetryAfterIsRoundedUp` failed (`public_test.go:347`, "2.9s ... "0", want "1"") |
| F7 injected clock ignored (`now := time.Now()` in `allow`) | `limit.go:50` | yes - `TestRetryAfterIsRoundedUp` failed (`public_test.go:347` "1.5s ... "3", want "2""; `:352` refused at 3 s) |
| F8 middleware writes the wait in milliseconds instead of `retryAfter(wait)` | `limit.go:77` | yes - `TestClientErrorRateLimit` failed (`public_test.go:322`, `"2998", want 1-3`) |
| F9 middleware drops the `Retry-After` header | `limit.go:77` | yes - `TestClientErrorRateLimit` failed (`public_test.go:322`, `"", want 1-3`) |
| F10 middleware truncates inline: `strconv.Itoa(int(wait.Seconds()))` instead of `retryAfter(wait)` (round 2's F11 moved into the wiring) | `limit.go:77` | no - `TestClientErrorRateLimit` and `TestRetryAfterIsRoundedUp` passed: the HTTP value is `2`, inside `1-3`, and the unit test calls `retryAfter` directly |
| F8a-c, F9, F10 (burst), P1, P1b, P4, T1, W6 - carried from 94da046 | `client_errors.go`, `limit.go` (key, burst, placement, pattern guard), `problem.go`, `capture.ts` | yes - carried from 94da046 (code unchanged by d182438 apart from renumbering in `limit.go`; proofs green at d182438). Round 2's F11 (Floor, HTTP `"3"`) and P3 (32 -> 128 KiB) are superseded by F5/F10 and F1 above |
| F1-F7b, F12-F17 (problem writer, catch-all, request-error handler, panic recovery, handler error, `X-Request-Id`, bounds, docs switch, config, `client_request_id`, Scalar url, spec endpoint, `cmd/api` telemetry) - carried from 632eac3 | `problem.go`, `http.go`, `client_errors.go`, `config.go`, `docs.go`, `cmd/api/main.go` | yes - carried from 632eac3 |
| W1-W5, W7, W8, D1, L1 (error handler, capture cap and self-failure, `request_id`, client header, drift check, layout) - carried from 632eac3 | `errors.ts`, `capture.ts`, `client.ts`, `scripts/check-generated.sh`, `+layout.svelte` | yes - carried from 632eac3 |

## Gate

At `d182438`: `go -C api vet ./... && go -C api test ./... -count=1` - exit 0, 8 packages ok, 0
failed; 20/20 Go tests (19 named by the checks plus `TestEveryCodeHasStatusAndTitle`) `--- PASS` in
one invocation; 6/6 Vitest tests `✓` (3 files); `npm --prefix web run check` - 0 errors, 0
warnings; shell proofs `generated_code_drift_detected`, `generated_code_up_to_date`,
`docs_contract_errors_updated`, `repo_env_example_matches`, `web_proxy_forwards_api`,
`exec_public_has_no_health`, `web_client_error_reaches_log` - 7 exit 0, 0 failed. Faults this
round: 11 injected, 8 killed, 3 survived (F3, F4, F10).

## Ranked gaps

1. The over-cap case does not prove the cap counts bytes read - C14 proof `TestClientErrorBodyTooLarge` - `api/internal/adapters/in/http/public_test.go:389-390` against `limit.go:81`. The only over-cap body is ASCII and carries a `Content-Length` (`httptest.NewRequest` with a `strings.Reader`), so a `Content-Length`-only check (F3) and a character count (F4) both pass. F3 is the dangerous one: a chunked body is then read and decoded in full, which is what the round 2 cap was added to prevent. The current `MaxBytesReader` is correct (probe: chunked over-cap body -> `400`). A fix needs an over-cap case with `ContentLength = -1` and one whose bytes exceed the cap while its character count does not (e.g. `日` x ~56000).
2. The HTTP `Retry-After` bound does not pin the middleware to `retryAfter` - C15 - `public_test.go:321` against `limit.go:77`. `TestRetryAfterIsRoundedUp` proves `retryAfter` exactly but calls it directly (`:345-347`); the HTTP test accepts `1-3`, so a middleware that truncates inline (F10, answering `2`) survives. Round 2 killed this rounding fault at the boundary with the exact `"3"`; moving the exact value to the unit test reopened it in the wiring. A fix needs the handler's limiter clock injectable from the HTTP test (so the boundary asserts `"3"` deterministically), or an assertion that the header equals `retryAfter` of the limiter's wait.

Round 2 finding, closed at d182438:

- (R2-1) the 32 KiB cap rejected contract-valid multi-byte bodies: the cap is 160 KiB (`limit.go:21`), above the worst-case 156082-byte body; `public_test.go:379,385` assert `204` for the worst-case `\u` body and a raw multi-byte one; F1/F1b killed.

Observations (not findings):

- The comment and checks.md call the over-cap body "one byte over the cap"; it is `cap + 36` bytes (`public_test.go:389`: 34-byte prefix + `maxClientErrorBody` + 2). It moves with the constant, so it still pins the cap from above, but a `MaxBytesReader` limit up to `cap + 35` would pass.
- Any cap at or above ~156 KB passes; the test has no upper pin on the constant itself, only a body sized by it. That is by design (the constant is the decision).
- The round 2 timing observation is resolved: no assertion at d182438 depends on how fast the burst runs.
- This is round 3, the bound in `verify.md`: the two gaps go to the user, not to another automatic round.
