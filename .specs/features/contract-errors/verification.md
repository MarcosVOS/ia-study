# 0003 Contract and errors verification

**Verdict**: FAIL
**Profile**: standard
**Diff range**: main..94da046 (main = a10d9b6; round 2 fix range 6154664..94da046 = 19e385b, 94da046)
**Round**: 2 - scoped (every proof re-run at 94da046; faults re-injected on the four round 1 survivors, on the surfaces the fix touched or created, and one per remaining touched assertion surface; untouched fault surfaces carried from 632eac3)
**Verifier**: independent fresh sub-agent, round 2 (author != verifier; did not write the code, the tests, the plan, the checks or the round 1 report; no inherited build context)

Scope. Every check C1-C24 of `checks.md`, over `main..94da046` on `feature/contract-errors`. All
proofs were run by this Verifier at `94da046`: the 16 Go tests named by the checks plus the two new
round 2 tests (`TestClientErrorBodyTooLarge`, `TestEveryCodeHasStatusAndTitle`) in one
`go -C api test ./internal/adapters/in/http ./internal/config ./cmd/api -run '^(...18 names...)$' -v -count=1`
invocation, each shown as `--- PASS`; `go -C api vet ./... && go -C api test ./... -count=1` exit 0;
the 6 Vitest tests in one `npm --prefix web test -- <3 files> -t '<6-name alternation>' --reporter=verbose`
(Vitest root now `/Users/marck/Developer/projects/IA_STUDY_/web`, each shown as `✓`, exit 0);
`npm --prefix web run check` exit 0 (0 errors, 0 warnings); then the seven shell proofs sequentially,
each exit code read directly, with Node.js 24 and ports 8080/8081/8082/5173 free (`lsof` exit 1)
before every process-starting proof. No `node_modules/` appeared at the repo root, and
`/tmp/ia-study-proxy-headers` is now removed by the 0001 proof.

Faults were injected only in a scratch worktree (`git worktree add /tmp/ce-verify2 HEAD`, a symlink
to the main tree's `web/node_modules`, a copy of the gitignored `.env`), reverted after each mutant
(`git checkout -- .`) and removed at the end (`git worktree remove --force`, `git worktree prune`).
The real tree's `git status --porcelain` was empty before and matches after, apart from this report.

All six round 1 findings are closed and all four round 1 survivors are now killed. The verdict is
still FAIL because the 32 KiB body cap added by 19e385b rejects bodies that the contract and C14's
own claim accept: the bounds are in characters (`openapi.yaml:57,60,64` `maxLength`,
`client_errors.go:25` `utf8.RuneCountInString`), the cap is in bytes, and a body of 1000 / 2000 /
10000 multi-byte characters answers `400` `malformed_request` instead of `204` (probe below). C14
proves the bounds with ASCII only, so nothing caught it.

## Binding sources

Step 1 is owed only under `ui`. Carried from 632eac3: the fix touched no binding source, no plan
`Surface` row and no check's claim, so the round 1 comparison stands (no contradiction, nothing
uncovered).

| Source | Opened | Contradiction | Uncovered |
| --- | --- | --- | --- |
| `docs/backlog/0003-fundacao-contrato-e-erros.md` | yes - round 1, carried from 632eac3 | none | - |
| `docs/adr/0010-contract-first-openapi.md` | yes - round 1, carried from 632eac3 | none | - |
| `docs/adr/0013-problem-details-errors.md` | yes - round 1, carried from 632eac3 | none | - |
| `docs/adr/0015-observability.md` "Erros no front-end" | yes - round 1, carried from 632eac3 | none | - |
| `docs/api-map.md` `code` table and `client_errors` row | yes - round 1, carried from 632eac3 | none | - |

## Checks

Verified at 94da046. Citations refreshed for `public_test.go`, `capture.test.ts` and
`dev_env_test.sh` (touched by the fix); `client.test.ts`, `errors.test.ts`, `config_test.go`,
`main_test.go` are unchanged since 632eac3 and their citations carry.

| Check | Claim | Proof run | Evidence | Result |
| --- | --- | --- | --- | --- |
| C1 | contract router serves `POST /api/client_errors` -> `204`; compile-time strict interface | Go batch, `--- PASS: TestClientErrorRouteFromContract` | `api/internal/adapters/in/http/public_test.go:98` - `var _ StrictServerInterface = (*server)(nil)`; `:100` - `r.code != 204` | PASS |
| C2 | web posts via the `openapi-fetch` client typed by `paths`; `svelte-check` clean | Vitest batch `✓ posts client errors through the generated client`; `npm --prefix web run check` exit 0 | `web/src/lib/api/client.test.ts:17-19` - method `POST`, pathname `/api/client_errors`, body `toEqual({ message, url })`; `web/src/lib/api/client.ts:16` - `createClient<paths>` | PASS |
| C3 | drift check names both stale files and exits non-zero; `0` when regenerated | `generated_code_drift_detected` exit 0; `generated_code_up_to_date` exit 0 | `tests/dev/dev_env_test.sh:463` - check passing -> fail; `:464` - grep `api.gen.go`; `:465` - grep `schema.d.ts`; `:449` - clean tree must pass | PASS |
| C4 | docs on: `/api/openapi.json` `200` with `/client_errors` `post` and `Problem` | Go batch, `--- PASS: TestOpenAPIJSON` | `public_test.go:108` - `r.code != 200`; `:120` - `spec.Paths["/client_errors"]["post"]`; `:123` - `spec.Components.Schemas["Problem"]` | PASS |
| C5 | docs on: `/api/docs` `200` `text/html`, Scalar `1.76.0` from jsDelivr, `url: '/api/openapi.json'` | Go batch, `--- PASS: TestDocsPage` | `public_test.go:132` - `r.code != 200 OR !HasPrefix(Content-Type, "text/html")`; `:135-136` - body contains the jsDelivr `@scalar/api-reference@1.76.0/` URL and `url: '/api/openapi.json'` | PASS |
| C6 | docs off: both paths Problem `404` `not_found`; only `true` enables | Go batch, `--- PASS: TestDocsDisabled`, `--- PASS: TestLoadDocsEnabled` | `public_test.go:146` - `r.code != 404 OR r.problem.Code != NotFound` for both paths; `api/internal/config/config_test.go:88-91` - `""`, `"false"`, `"1"` -> false, `"true"` -> true; `:94-95` - unset -> false | PASS |
| C7 | `400/404/422/429/500` all problem+json with type, title, status, code, 32-hex request_id | Go batch, `--- PASS: TestProblemShape` | `public_test.go:155` - status and `application/problem+json`; `:159` - `p.Type != "/errors/"+code OR p.Title == "" OR p.Status != status OR p.Code != code OR !hex32.MatchString(p.RequestId)`; the 5 statuses at `:178-186` (the `429` now produced by the net/http limiter) | PASS |
| C8 | `api` assembly: Problem `request_id` == span trace id == access log `request_id` | Go batch, `--- PASS: TestProblemRequestIDMatchesTrace` | `api/cmd/api/main_test.go:82` - `TraceID().String() != problem.RequestID`; `:91` - `access["request_id"] != problem.RequestID` | PASS |
| C9 | `GET /api/client_errors`, `POST /api/nope`, `GET /` -> `404` `not_found` | Go batch, `--- PASS: TestUnknownRouteNotFound` | `public_test.go:191-192` - `checkProblem(..., 404, NotFound)` over the three requests | PASS |
| C10 | panic and strict handler error -> `500` `internal_error`, generic detail, no leak, one log record with same request_id | Go batch, `--- PASS: TestPanicIsInternalError`, `--- PASS: TestHandlerErrorIsInternalError` | `public_test.go:199` - `*Detail != "An unexpected error occurred."`; `:202` - body contains secret -> leak; `:207-211` - exactly 1 log line with the secret and the problem's `request_id` | PASS |
| C11 | not-JSON and `message` as number -> `400` `malformed_request` | Go batch, `--- PASS: TestMalformedBody` | `public_test.go:228-229` - `checkProblem(..., 400, MalformedRequest)` for `not json` and `{"message":5,...}` | PASS |
| C12 | `204`, `404`, `422`, docs `200` carry `X-Request-Id` == trace id | Go batch, `--- PASS: TestRequestIDHeader` | `public_test.go:247` - `r.header.Get("X-Request-Id") != want` (span trace id) over the four cases at `:235-238` | PASS |
| C13 | valid -> `204` and exactly one `client error` record with message, url, stack, client_request_id, own request_id | Go batch, `--- PASS: TestClientErrorLogged` | `public_test.go:256` - `r.code != 204`; `:260` - `len(lines) != 1`; `:265-266` - `message`, `url`, `stack`, `client_request_id`, `request_id == trace` | PASS |
| C14 | 7 invalid rules -> `422` `validation_failed` with exactly the listed error; `204` at 1000/2000/10000 | Go batch, `--- PASS: TestClientErrorValidation` | `public_test.go:296` - `checkProblem(..., 422, ValidationFailed)`; `:297` - `len(*Errors) != 1 OR (*Errors)[0] != c.want` over `:283-292` (now incl. uppercase `:290`, 31 chars `:291`, 33 chars `:292`); `:302` - boundary body `r.code != 204`. Precision gap: the boundary body is ASCII only (`:301` `strings.Repeat("a", n)`), see finding 1 | PASS |
| C15 | 20 x `204`, 21st `429` `too_many_attempts` with `Retry-After`; other IP `204`; malformed bodies count | Go batch, `--- PASS: TestClientErrorRateLimit`, `--- PASS: TestClientErrorRateLimitCountsMalformedBodies` | `public_test.go:311` - posts 1-20 from `10.3.0.1:<40000+i>` `r.code != 204`; `:316` - 21st from port 50000 `checkProblem(..., 429, TooManyAttempts)`; `:319` - `Retry-After != "3"`; `:322` - other IP `!= 204`; `:334` - 21st malformed post `checkProblem(..., 429, TooManyAttempts)` | PASS |
| C16 | capture posts `error` and `unhandledrejection` with message, stack, URL without query/fragment, last X-Request-Id | Vitest batch `✓ reports unhandled errors and rejections` | `web/src/lib/api/capture.test.ts:13-15` - fake location now carries `search: '?token=secret-token'`, `hash: '#step-2'`; `:37-42` - `sent[0]` `toEqual({ message, stack, url: 'http://localhost:5173/redefinir-senha', request_id })`; `:44` - rejection url; `:46-48` - url `not.toMatch(/[?#]/)`, body `not.toContain('secret-token')`, `not.toContain('step-2')` | PASS |
| C17 | failed report not reported; 11th error not sent | Vitest batch `✓ never reports its own failure and stops at 10` | `capture.test.ts:66` - `calls` `toBe(1)`; `:67` - no unhandled rejection; `:70` - `calls` `toBe(10)` after 11 errors | PASS |
| C18 | headless Chrome error appears in `api` stdout as `client error`, URL stripped | `web_client_error_reaches_log` exit 0 (record: `"msg":"client error","message":"Uncaught Error: client-error-probe-83201","url":"http://localhost:5173/"`) | `tests/dev/dev_env_test.sh:478` - page `/?token=secret-token-$$#frag-$$`; `:484` - record absent -> fail; `:485` - `jq -r .url` must equal `http://localhost:5173/`; `:486` - token or fragment in the line -> fail | PASS |
| C19 | api-map lists `malformed_request` 400; RNF-27 with 20 per minute | `docs_contract_errors_updated` exit 0 | `tests/dev/dev_env_test.sh:490` - grep `` `malformed_request` `` 400 row; `:491` - RNF-27 row contains `20 por minuto` | PASS |
| C20 | 422 with two errors -> validation_failed + both field messages; 409 -> its message, no fields | Vitest batch `✓ maps the code and the field errors` | `web/src/lib/api/errors.test.ts:24` - `got.message` `toBe(errorMessages.validation_failed)`; `:25` - `got.fields` `toEqual({ name, email })`; `:33` - `toEqual({ message: subject_name_taken, fields: {} })` | PASS |
| C21 | tables have exactly the 21 + 5 codes of `openapi.yaml`, non-empty | Vitest batch `✓ covers every code of the contract`; `npm --prefix web run check` exit 0 | `errors.test.ts:39-40` - lengths 21 and 5 read from `openapi.yaml`; `:41-42` - sorted keys `toEqual` the contract enums; `:44` - `m.trim()` `not.toBe('')` | PASS |
| C22 | HTML 502 and network failure -> internal_error, no fields | Vitest batch `✓ falls back to internal_error` | `errors.test.ts:50` - HTML string `toEqual(fallback)`; `:51` - `TypeError('Failed to fetch')` `toEqual(fallback)`; `:52` - `{ status: 502 }` `toEqual(fallback)` | PASS |
| C23 | 0001/0002 shell proofs on the public address still pass | `web_proxy_forwards_api` exit 0; `exec_public_has_no_health` exit 0; `repo_env_example_matches` exit 0 | `tests/dev/dev_env_test.sh:269` - proxied and direct equal after `jq -cS 'del(.request_id)'` plus status; `:274` - proxied `request_id` 32-hex and equal to `X-Request-Id`; `:232` - `[ "$code" = 404 ]`; `:312` - defined vs read equal | PASS |
| C24 | whole Go suite and `go vet` pass | `go -C api vet ./... && go -C api test ./... -count=1` exit 0, 8 packages ok | `api/internal/adapters/in/http/public_test.go:97-359` and `api/cmd/api/main_test.go:64` run inside the suite; every package `ok` | PASS |

(In the evidence cells, `OR` stands for the Go `||`.)

Every Go name resolves to a `func Test...` in this diff (`public_test.go:97,105,128,142,176,189,216,221,226,232,253,271,307,327,337,343`,
`main_test.go:64`, `config_test.go:87`); every Vitest name to an `it(...)` in a file added in this
diff (`client.test.ts:5`, `capture.test.ts:28,52`, `errors.test.ts:12,36,48`); every shell name to a
`test_<name>` function (`dev_env_test.sh:224,256,300,448,452,468,489`). No filter matched nothing.

## Coverage

Recomputed at 94da046 for the rows whose authority the fix touched (limiter, field bounds, capture
URL, problem tables, and the new body-size decision); the other rows are carried from 632eac3.

| Set (size) | Recomputed from | Member -> proof | Unproven |
| --- | --- | --- | --- |
| `POST /api/client_errors` statuses (4 + `500`) | `openapi.yaml` responses; plan Surface - carried from 632eac3 | 204 C1, C13 · 400 C11 · 422 C14 · 429 C15 · 500 C10 | - |
| `GET /api/openapi.json`, `GET /api/docs` statuses (2 each) | plan Surface - carried from 632eac3 | 200 C4, C5 · 404 C6 | - |
| unknown routes (3 shapes) | plan Surface - carried from 632eac3 | C9 | - |
| error statuses produced (5) | `http.go:31,40,43,52`, `limit.go:75`, `client_errors.go:36` - verified at 94da046 | 400 C7, C11 · 404 C7, C9 · 422 C7, C14 · 429 C7, C15 · 500 C7, C10 | - |
| `ErrorCode` -> status and title tables (21) | `openapi.yaml` enum; `problem.go:14-46` - verified at 94da046 | `TestEveryCodeHasStatusAndTitle` (`public_test.go:352,356`), run in C24 (closes the round 1 observation) | - |
| field rules (AC 13, door 7) | plan AC 13; `openapi.yaml:57,60,64` `maxLength` (characters); `client_errors.go:21-34` - verified at 94da046 | required x3, too_long x3, `request_id` lowercase / exactly 32 C14 (`:289-292`) · ASCII boundaries 1000/2000/10000 C14 (`:301-302`) | boundaries in characters for multi-byte text: 1000 + 2000 + 10000 `日` (35034 bytes) answers `400` `malformed_request` (`request body too large`), not `204`; the 32 KiB byte cap at `limit.go:20,78` contradicts the character bounds and C14's claim, and no test sends a non-ASCII boundary |
| request body size (new decision, 19e385b) | `limit.go:19-20,78` - verified at 94da046 | > cap -> `400` `malformed_request` `TestClientErrorBodyTooLarge` (`public_test.go:340`, 64 KiB), run in C24 · below cap, valid ASCII boundary body -> `204` C14 | the cap's upper side: any cap between ~35 KB and 64 KiB passes (observation, not counted) |
| limiter decisions (door 6, AC 14) | plan door 6; `limit.go:37-82` - verified at 94da046 | allow C15 · deny with `Retry-After` = ceil(wait) C15 (`:319`) · key = IP without port C15 (`:311,315`) · independent IPs C15 (`:322`) · malformed bodies counted C15 (`:334`) | - |
| `API_DOCS_ENABLED` values (4) | plan AC 21; `config.go:48` - carried from 632eac3 | `true` C4-C6 · unset, empty, `false` C6 | - |
| browser events (2) | plan AC 15; `capture.ts:33-39` - carried from 632eac3 | C16 | - |
| capture guards (door 7, AC 15-16) | plan door 7; `capture.ts:20-31` - verified at 94da046 | per-load cap C17 · self-failure C17 · `request_id` C16 · no query string C16 (`:47`), C18 (`dev_env_test.sh:485-486`) · no fragment C16 (`:48`), C18 | - |
| `ErrorCode` (21), `FieldErrorCode` (5) in the web | `openapi.yaml` enums - carried from 632eac3 | C21 | - |
| handler inputs (4) | plan AC 18-20 - carried from 632eac3 | C20, C22 | - |
| generated sides (2) | plan door 2 - carried from 632eac3 | Go C1, C3 · TypeScript C2, C3 | - |
| startup config: public handler assembly | read directly: `api/cmd/api/main.go:49,62-64` builds `tel.Middleware(httpin.NewPublicHandler(...))`; the limiter is now inside `NewPublicHandler` (`http.go:50`), so both assemblies carry it - verified at 94da046 | handler tests C1-C15 · `cmd/api` C8 · executable C18, C23 | - |
| Landing doors (8) | plan Landing - verified at 94da046 for doors 6 and 7 | 1 C3, C4, C21 · 2 C1-C3 · 3 C7, C10 · 4 C12 · 5 C20-C22 · 6 C15, C19 · 7 C14, C16, C17 · 8 C4-C6 | door 7 "message ≤ 1000, url ≤ 2000, stack ≤ 10000" is not honoured for multi-byte characters (row above) |

## Test policy rows

| Row | Files it classifies | Required proof | Expectation met |
| --- | --- | --- | --- |
| Decides, reached across a boundary (validation, limiter, problem writer, routing) | `http.go`, `problem.go`, `limit.go`, `client_errors.go`, `docs.go` - verified at 94da046 | handler boundary C1, C4-C15 · executable C18, C23 | no - the limiter rows and the `request_id` row are now met, but the length-bound row "204 at exactly 1000/2000/10000 characters" is proven only for ASCII and fails for multi-byte characters because the body cap added to `limit.go` is in bytes |
| Decides, no I/O (front-end error handler, capture) | `errors.ts`, `capture.ts`, `client.ts` - verified at 94da046 | Vitest C2, C16, C17, C20-C22 | yes - the URL-stripping guard now has a case with a query string and a fragment (W6 killed) |
| Generated code | `api.gen.go`, `schema.d.ts` - carried from 632eac3 | through C1, C2, C3 | yes - D1 killed in round 1 |

## Faults injected

Round 2 rows verified at 94da046 (scratch worktree `/tmp/ce-verify2`); rows marked "carried" were
killed at 632eac3 on code the fix did not change, and their proofs were re-run green at 94da046.

| Mutation | Location | Killed |
| --- | --- | --- |
| F8a `request_id` regex `(?i)^[0-9a-f]{32}$` (round 1 survivor) | `api/internal/adapters/in/http/client_errors.go:10` | yes - `TestClientErrorValidation` failed (`public_test.go:296,298`, "request_id uppercase: status 204") |
| F8b `request_id` regex `^[0-9a-f]{1,64}$` (round 1 survivor) | `client_errors.go:10` | yes - `TestClientErrorValidation` failed (31 and 33 chars answered 204) |
| F8c `request_id` regex `^[0-9a-fA-F]{31,33}$` | `client_errors.go:10` | yes - `TestClientErrorValidation` failed (uppercase, 31, 33) |
| F9 limiter key `clientIP(r)` -> `r.RemoteAddr` (IP:port, round 1 survivor) | `limit.go:73` | yes - `TestClientErrorRateLimit` failed (`public_test.go:316`, 21st post 204) |
| F11 `Retry-After` `math.Ceil` -> `math.Floor` (round 1 survivor) | `limit.go:74` | yes - `TestClientErrorRateLimit` failed (`public_test.go:320`, `"2", want 3`) |
| F10 burst 20 -> 21 (re-run: 429 path rewritten) | `limit.go:17` | yes - `TestClientErrorRateLimit` failed (`public_test.go:316`) |
| P1 limiter placement: round 1 strict middleware after decoding (`limit.go`, `http.go` from 6154664) | `http.go:38,50`, `limit.go:66-82` | yes - `TestClientErrorRateLimitCountsMalformedBodies` failed (`public_test.go:334`, 21st malformed post 400) |
| P1b limiter in place but skipped when the body is not valid JSON (decode before counting) | `limit.go:73` | yes - `TestClientErrorRateLimitCountsMalformedBodies` failed (`public_test.go:334`) |
| P4 pattern guard `POST /api/client_errors` -> `POST /client_errors` (limiter never applies) | `limit.go:69` | yes - `TestClientErrorRateLimit` failed (`public_test.go:316`) |
| P2 body cap removed (`MaxBytesReader` line deleted) | `limit.go:78` | yes - `TestClientErrorBodyTooLarge` failed (`public_test.go:340`, 422 instead of 400), runs in C24 |
| P3 body cap 32 KiB -> 128 KiB | `limit.go:20` | yes - `TestClientErrorBodyTooLarge` failed (`public_test.go:340`) |
| T1 `errorTitle[InvalidCursor]` removed | `problem.go:43` | yes - `TestEveryCodeHasStatusAndTitle` failed (`public_test.go:353,357`), runs in C24 |
| W6 URL keeps query and fragment (`origin + pathname + search + hash`, round 1 survivor) | `web/src/lib/api/capture.ts:26` | yes - `reports unhandled errors and rejections` failed (`toEqual`); and `web_client_error_reaches_log` exit 1 ("logged url: http://localhost:5173/?token=secret-token-85157#frag-85157") |
| F1-F7b, F12-F17 (problem writer, catch-all, request-error handler, panic recovery, handler error, `X-Request-Id`, bounds, docs switch, config, `client_request_id`, Scalar url, spec endpoint, `cmd/api` telemetry) - carried from 632eac3 | `problem.go`, `http.go`, `client_errors.go`, `config.go`, `docs.go`, `cmd/api/main.go` | yes - carried from 632eac3 (code unchanged by the fix; proofs green at 94da046) |
| W1-W5, W7, W8, D1, L1 (error handler, capture cap and self-failure, `request_id`, client header, drift check, layout) - carried from 632eac3 | `errors.ts`, `capture.ts`, `client.ts`, `scripts/check-generated.sh`, `+layout.svelte` | yes - carried from 632eac3 |

Probe (not a mutant; the current code, a throwaway test in the scratch worktree, deleted):
`{"message": 1000 x "日", "url": 2000 x "a", "stack": 10000 x "日"}` = 35034 bytes -> `400`
`{"code":"malformed_request","detail":"can't decode JSON body: http: request body too large",...}`;
a stack of 10000 x `😀` (40036 bytes) -> `400`; a stack of 10000 x `日` alone (30036 bytes) -> `204`.
The real capture can produce such a body: it slices by UTF-16 units (`capture.ts:25,28`), so 1000 +
10000 BMP CJK units plus a 2000-character URL is about 35 KB.

## Gate

At `94da046`: `go -C api vet ./... && go -C api test ./... -count=1` - exit 0, 8 packages ok, 0
failed; 18/18 named Go tests `--- PASS` in one invocation; 6/6 Vitest tests `✓` in one
invocation (exit 0); `npm --prefix web run check` - 0 errors; shell proofs
`generated_code_up_to_date`, `generated_code_drift_detected`, `docs_contract_errors_updated`,
`repo_env_example_matches`, `web_proxy_forwards_api`, `exec_public_has_no_health`,
`web_client_error_reaches_log` - 7 exit 0, 0 failed. Faults this round: 13 injected (W6 against two
proofs), 13 killed, 0 survived; 24 carried killed from 632eac3.

## Ranked gaps

1. The 32 KiB body cap rejects contract-valid client errors - C14, AC 12-13, door 7 - `api/internal/adapters/in/http/limit.go:19-20,78`. The bounds are characters (`openapi.yaml:57,60,64`, `client_errors.go:25`), the cap is bytes, and the comment "at most ~13 KB of fields" counts characters as bytes: 13000 characters are up to ~52 KB in UTF-8 and ~78 KB with `\u` escapes. A body at the three bounds in `日` answers `400` `malformed_request` instead of `204`. C14's boundary case is ASCII only (`public_test.go:301`), so it cannot fail. Introduced by 19e385b. A fix needs a cap at or above the worst-case encoding of a valid body and a C14 boundary case with multi-byte characters.

Round 1 findings, all closed at 94da046:

- (R1-1) limiter key per IP: proven, `public_test.go:311,315`; F9 killed.
- (R1-2) malformed bodies escaped the limiter: the limiter is a net/http middleware ahead of decoding (`http.go:50`, `limit.go:66-82`; generated wrapper applies it at `api.gen.go:193-195` before the strict handler decodes); proven by `public_test.go:334`; P1, P1b killed.
- (R1-3) query and fragment stripping: proven in Vitest (`capture.test.ts:46-48`) and end to end (`dev_env_test.sh:485-486`); W6 killed by both.
- (R1-4) `request_id` 32 lowercase hex: `public_test.go:290-292`; F8a, F8b, F8c killed.
- (R1-5) `Retry-After` rounding: `public_test.go:319`; F11 killed.
- (R1-6) Vitest from the repo root: `npm --prefix web test` runs with root `web/`, no repo-root `node_modules/`.

Observations (not findings):

- `TestClientErrorRateLimit` asserts `Retry-After` = `"3"` (`public_test.go:319`); that holds only while the 20 burst requests take under 1 s, which is true here (0.00 s) but timing-dependent on a very slow runner.
- `TestClientErrorBodyTooLarge` sends only 64 KiB (`public_test.go:339`), so it pins the cap below ~64 KiB, not at 32 KiB.
- The `400` for an oversized body echoes Go's decoder text in `detail` (`http.go:40`); acceptable under ADR-0013 (`detail` is never shown to the student), same as round 1.
