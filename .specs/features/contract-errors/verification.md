# 0003 Contract and errors verification

**Verdict**: FAIL
**Profile**: standard
**Diff range**: main..632eac3 (main = a10d9b6)
**Round**: 1 - full
**Verifier**: independent fresh sub-agent (author != verifier; did not write the code, the tests, the plan or the checks; no inherited build context)

Scope. Every check C1-C24 of `checks.md`, over `main..632eac3` on `feature/contract-errors`. All
proofs were run by this Verifier at `632eac3`: the 15 named Go tests in one
`go -C api test ./internal/adapters/in/http ./internal/config ./cmd/api -run '^(...15 names...)$' -v -count=1`
invocation, each shown as `--- PASS`; `go -C api vet ./... && go -C api test ./... -count=1`; the 6
named Vitest tests in one `vitest run` over the three files with a `-t` alternation and
`--reporter=verbose`, each shown as `✓`; `npm --prefix web run check` (0 errors, 0 warnings); then the
seven shell proofs sequentially, each exit code read directly, with Node.js 24 and ports
8080/8081/8082/5173 free (`lsof` exit 1) before every process-starting proof. After
`generated_code_drift_detected`, `git status --short` showed `openapi.yaml` unchanged.

Faults were injected only in a scratch worktree (`git worktree add /tmp/ce-verify HEAD`, with a
symlink to the main tree's `web/node_modules` and a copy of the gitignored `.env`), reverted after
each mutant (`git checkout -- .`) and removed at the end (`git worktree remove --force`,
`git worktree prune`). The real tree's `git status --porcelain` was empty before and is empty after,
apart from this report. Note: the checks' Vitest proof form (`npm --prefix web exec -- vitest run`
from the repo root) left an untracked `node_modules/` (`.vite`, `.vitest-cache`) at the repo root;
this Verifier created it and removed it (finding 6).

Every check's proof is green with a located assertion, but four mutants survive on three distinct
assertion surfaces (limiter key, `request_id` format rule, capture URL stripping, plus the
`Retry-After` rounding), and one behaviour named by AC 14 is contradicted by the code with no check
covering it (malformed bodies are never limited). The verdict is FAIL.

## Binding sources

Step 1 is owed only under `ui`; recorded because the sources were opened for the Coverage
recompute.

| Source | Opened | Contradiction | Uncovered |
| --- | --- | --- | --- |
| `docs/backlog/0003-fundacao-contrato-e-erros.md` (Entrega, Decidir ao construir, Pronto quando) | yes - read in full | none (Scalar made DEV-only by the user, plan AC 21; "O Scalar mostra a rota" is C4 + C5) | - |
| `docs/adr/0010-contract-first-openapi.md` | yes - read in full | none (3.0.3, both generators, drift check C3) | - |
| `docs/adr/0013-problem-details-errors.md` | yes - read in full | none (`type` `/errors/<code>`, `title` fixed per code at `problem.go:24-46`, generic `500` `detail`) | - |
| `docs/adr/0015-observability.md` "Erros no front-end" | yes - read the section | none (public, per IP, `request_id` of the last request as `client_request_id`) | - |
| `docs/api-map.md` `code` table and `client_errors` row | yes - `:88`, `:139-163` | none - 21 codes (20 + `malformed_request` at `:162`) equal the 21 of `openapi.yaml` `ErrorCode` | - |

## Checks

| Check | Claim | Proof run | Evidence | Result |
| --- | --- | --- | --- | --- |
| C1 | contract router serves `POST /api/client_errors` -> `204`; compile-time strict interface | Go batch, `--- PASS: TestClientErrorRouteFromContract` | `api/internal/adapters/in/http/public_test.go:96` - `var _ StrictServerInterface = (*server)(nil)` (also `client_errors.go:15`); `:98` - `r.code != 204` | PASS |
| C2 | web posts via the `openapi-fetch` client typed by `paths`; `svelte-check` clean | Vitest batch, `✓ posts client errors through the generated client`; `npm --prefix web run check` exit 0, 0 errors | `web/src/lib/api/client.test.ts:17` - `calls[0].method` `toBe('POST')`; `:18` - pathname `toBe('/api/client_errors')`; `:19` - body `toEqual({ message, url })`; `web/src/lib/api/client.ts:16` - `createClient<paths>` | PASS |
| C3 | drift check names both stale files and exits non-zero; `0` when regenerated | `dev_env_test.sh generated_code_drift_detected` exit 0; `dev_env_test.sh generated_code_up_to_date` exit 0 | `tests/dev/dev_env_test.sh:462` - check passing -> fail; `:463` - grep `api/internal/adapters/in/http/api.gen.go`; `:464` - grep `web/src/lib/api/schema.d.ts`; `:448` - clean tree must pass | PASS |
| C4 | docs on: `/api/openapi.json` `200` with `/client_errors` `post` and `Problem` | Go batch, `--- PASS: TestOpenAPIJSON` | `public_test.go:106` - `r.code != 200`; `:118` - `spec.Paths["/client_errors"]["post"]` present; `:121` - `spec.Components.Schemas["Problem"]` present | PASS |
| C5 | docs on: `/api/docs` `200` `text/html`, Scalar `1.76.0` from jsDelivr, `url: '/api/openapi.json'` | Go batch, `--- PASS: TestDocsPage` | `public_test.go:130` - `r.code != 200 OR !HasPrefix(Content-Type, "text/html")`; `:133-134` - body contains `https://cdn.jsdelivr.net/npm/@scalar/api-reference@1.76.0/` and `url: '/api/openapi.json'` | PASS |
| C6 | docs off: both paths Problem `404` `not_found`; only `true` enables | Go batch, `--- PASS: TestDocsDisabled`, `--- PASS: TestLoadDocsEnabled` | `public_test.go:144` - `r.code != 404 OR r.problem.Code != NotFound` for both paths; `api/internal/config/config_test.go:88-91` - `""`, `"false"`, `"1"` -> false, `"true"` -> true; `:94-95` - unset -> false | PASS |
| C7 | `400/404/422/429/500` all problem+json with type, title, status, code, 32-hex request_id | Go batch, `--- PASS: TestProblemShape` | `public_test.go:153` - status and `application/problem+json`; `:157` - `p.Type != "/errors/"+code OR p.Title == "" OR p.Status != status OR p.Code != code OR !hex32.MatchString(p.RequestId)`; called for the 5 statuses at `:176-184` | PASS |
| C8 | `api` assembly: Problem `request_id` == span trace id == access log `request_id` | Go batch, `--- PASS: TestProblemRequestIDMatchesTrace` | `api/cmd/api/main_test.go:72` - `handlers(tel, false, ...)`, the function `run` uses (`main.go:49,62`); `:82` - `got[0].SpanContext.TraceID().String() != problem.RequestID`; `:91` - `access["request_id"] != problem.RequestID` | PASS |
| C9 | `GET /api/client_errors`, `POST /api/nope`, `GET /` -> `404` `not_found` | Go batch, `--- PASS: TestUnknownRouteNotFound` | `public_test.go:189-190` - `checkProblem(..., 404, NotFound)` over the three requests | PASS |
| C10 | panic and strict handler error -> `500` `internal_error`, generic detail, no leak, one log record with same request_id | Go batch, `--- PASS: TestPanicIsInternalError`, `--- PASS: TestHandlerErrorIsInternalError` | `public_test.go:197` - `*Detail != "An unexpected error occurred."`; `:200` - body contains secret -> leak; `:205-209` - exactly 1 log line with the secret and `"request_id":"<problem request_id>"` | PASS |
| C11 | not-JSON and `message` as number -> `400` `malformed_request` | Go batch, `--- PASS: TestMalformedBody` | `public_test.go:226-227` - `checkProblem(..., 400, MalformedRequest)` for `not json` and `{"message":5,...}` | PASS |
| C12 | `204`, `404`, `422`, docs `200` carry `X-Request-Id` == trace id | Go batch, `--- PASS: TestRequestIDHeader` | `public_test.go:244-245` - `r.header.Get("X-Request-Id") != spans[i].SpanContext.TraceID().String()` over the four cases at `:233-236` | PASS |
| C13 | valid -> `204` and exactly one `client error` record with message, url, stack, client_request_id, own request_id | Go batch, `--- PASS: TestClientErrorLogged` | `public_test.go:254` - `r.code != 204`; `:258` - `len(lines) != 1`; `:263-264` - `message`, `url`, `stack`, `client_request_id`, `request_id == trace` | PASS |
| C14 | 7 invalid cases -> `422` `validation_failed` with exactly one listed error; `204` at 1000/2000/10000 | Go batch, `--- PASS: TestClientErrorValidation` | `public_test.go:291` - `checkProblem(..., 422, ValidationFailed)`; `:292` - `len(*Errors) != 1 OR (*Errors)[0] != c.want` over `:281-287`; `:297` - boundary body `r.code != 204`. Precision gap: `request_id` rule exercised only with `"ABC"` (`:287`), see F8 | PASS |
| C15 | 20 x `204`, 21st `429` `too_many_attempts` with positive integer `Retry-After`; other IP `204` | Go batch, `--- PASS: TestClientErrorRateLimit` | `public_test.go:305` - posts 1-20 `r.code != 204`; `:310` - `checkProblem(..., 429, TooManyAttempts)`; `:311` - `Atoi(Retry-After)` err or `s <= 0`; `:314` - other IP `!= 204`. Every request from one IP uses the same port (`:62`), see F9 | PASS |
| C16 | capture posts `error` and `unhandledrejection` with message, stack, URL without query/fragment, last X-Request-Id | Vitest batch, `✓ reports unhandled errors and rejections` | `web/src/lib/api/capture.test.ts:30-35` - `sent[0]` `toEqual({ message, stack, url: 'http://localhost:5173/redefinir-senha', request_id })`; `:36-37` - rejection message and url; `:38` - url `not.toMatch(/[?#]/)`. The fake location (`:9`) carries no query or fragment, so the stripping is never exercised, see W6 | PASS |
| C17 | failed report not reported; 11th error not sent | Vitest batch, `✓ never reports its own failure and stops at 10` | `capture.test.ts:55` - `calls` `toBe(1)` after a failing send; `:56` - no unhandled rejection; `:59` - `calls` `toBe(10)` after 11 errors | PASS |
| C18 | headless Chrome error appears in `api` stdout as `client error` | `dev_env_test.sh web_client_error_reaches_log` exit 0 (record seen: `"msg":"client error","message":"Uncaught Error: client-error-probe-69535","url":"http://localhost:5173/"`) | `tests/dev/dev_env_test.sh:475` - throws through `throw_in_browser.mjs`; `:478` - `grep '"msg":"client error"' ... OR grep -q "$msg"`; `:481` - fail when absent | PASS |
| C19 | api-map lists `malformed_request` 400; RNF-27 with 20 per minute | `dev_env_test.sh docs_contract_errors_updated` exit 0 | `tests/dev/dev_env_test.sh:485` - grep `` ^\ `malformed_request` \ 400 \ ``; `:486` - RNF-27 row contains `20 por minuto`; rows at `docs/api-map.md:162`, `docs/requirements.md:180` | PASS |
| C20 | 422 with two errors -> validation_failed + both field messages; 409 -> its message, no fields | Vitest batch, `✓ maps the code and the field errors` | `web/src/lib/api/errors.test.ts:24` - `got.message` `toBe(errorMessages.validation_failed)`; `:25` - `got.fields` `toEqual({ name: required, email: invalid_format })`; `:33` - `toEqual({ message: subject_name_taken, fields: {} })` | PASS |
| C21 | tables have exactly the 21 + 5 codes of `openapi.yaml`, non-empty | Vitest batch, `✓ covers every code of the contract`; `npm --prefix web run check` exit 0 | `errors.test.ts:39-40` - lengths 21 and 5 read from `openapi.yaml` (`:5-9`); `:41-42` - sorted keys `toEqual` the contract enums; `:44` - `m.trim()` `not.toBe('')`; `errors.ts:5,29` - `Record<ErrorCode, string>`, `Record<FieldErrorCode, string>` | PASS |
| C22 | HTML 502 and network failure -> internal_error, no fields | Vitest batch, `✓ falls back to internal_error` | `errors.test.ts:50` - HTML string `toEqual(fallback)`; `:51` - `TypeError('Failed to fetch')` `toEqual(fallback)`; `:52` - `{ status: 502 }` `toEqual(fallback)` | PASS |
| C23 | 0001/0002 shell proofs on the public address still pass | `web_proxy_forwards_api` exit 0; `exec_public_has_no_health` exit 0; `repo_env_example_matches` exit 0 | `tests/dev/dev_env_test.sh:266` - direct `404`; `:269-270` - proxied and direct equal after `jq -cS 'del(.request_id)'` plus status; `:273` - proxied `request_id` 32-hex and equal to proxied `X-Request-Id`; `:232` - `[ "$code" = 404 ]`; `:309` - defined vs read equal (`.env.example:14` adds `API_DOCS_ENABLED`) | PASS |
| C24 | whole Go suite and `go vet` pass | `go -C api vet ./... && go -C api test ./... -count=1` exit 0, 8 packages ok | `api/internal/adapters/in/http/public_test.go:95-317` and `api/cmd/api/main_test.go:64` run inside the suite; every package `ok` | PASS |

(In the evidence cells, `OR` stands for the Go `||`, the shell `||` and the pipe `|`; the `|` of
the C19 regex is shown as a space, rewritten so the table parses.)

Every Go name resolves to a `func Test...` added in this diff (`public_test.go:95,103,126,140,174,187,214,219,224,230,251,269,302`,
`main_test.go:64`, `config_test.go:87`); every Vitest name resolves to an `it(...)` in a file added in
this diff (`client.test.ts:5`, `capture.test.ts:21,41`, `errors.test.ts:12,36,48`); every shell
name resolves to a `test_<name>` function (`dev_env_test.sh:224,256,299,447,451,467,484`). No
filter matched nothing: each named test appears individually in the output.

## Coverage

| Set (size) | Recomputed from | Member -> proof | Unproven |
| --- | --- | --- | --- |
| `POST /api/client_errors` statuses (4 + `500`) | `openapi.yaml` `paths./client_errors.post.responses`; plan Surface | 204 C1, C13 · 400 C11 · 422 C14 · 429 C15 · 500 C10 | - |
| `GET /api/openapi.json`, `GET /api/docs` statuses (2 each) | plan Surface; `http.go:33-36` | 200 C4, C5 · 404 C6 | - |
| unknown routes (3 shapes) | plan Surface; `http.go:30-31` catch-all | unknown path, known path other method, root C9 | - |
| error statuses produced (5) | `problem.go:14-22` reachable codes; `http.go:31,41,44,51`, `limit.go:74`, `client_errors.go:36` | 400 C7, C11 · 404 C7, C9 · 422 C7, C14 · 429 C7, C15 · 500 C7, C10 | - |
| `500` sources (2) | `http.go:43-45` (strict response error), `http.go:66-75` (recover) | panic C10 · handler error C10 | - |
| field rules (AC 13) | plan AC 13, door 7; `openapi.yaml` `ClientError`; `client_errors.go:21-34` | message missing/empty, url missing C14 · `url` empty: same decoded value as missing (`api.gen.go:135` `Url string`), covered by the url `required` row · too_long message/url/stack C14 · boundaries 1000/2000/10000 C14 | `request_id` "32 lowercase hex": only a 3-char uppercase value is sent (`public_test.go:287`), so neither the lowercase rule nor the length 32 is proven - F8 survived (`(?i)` and `{1,64}`) |
| limiter decisions (door 6, AC 14) | plan door 6 "per client IP (the connection's remote address)"; `limit.go:35-80` | allow C15 · deny with `Retry-After` C15 · independent IPs C15 | key = IP without port: every test request from one IP uses port 40000 (`public_test.go:62`) - F9 survived · `Retry-After` >= the real wait: F11 (floor) survived · requests whose body fails decoding are never counted (`api.gen.go:448-451` returns before the middleware chain at `:457-461`; probe: 25 malformed posts from one IP -> 25 x `400`, 0 x `429`), contradicting AC 14 "exceeds 20 requests", no check |
| `API_DOCS_ENABLED` values (4) | plan AC 21; `config.go:48` | `true` C4, C5, C6 · unset, empty, `false` C6 (plus `1`) | - |
| browser events (2) | plan AC 15; `capture.ts:33-39` | `error` C16 · `unhandledrejection` C16 | - |
| capture guards (door 7, AC 15-16) | plan door 7; `capture.ts:20-31` | per-load cap C17 · self-failure guard C17 · `request_id` from the client C16 | URL without query string, URL without fragment: the fake location has neither (`capture.test.ts:9`) and C18 loads `http://localhost:5173/` - W6 survived |
| `ErrorCode` (21) | `openapi.yaml` enum; `docs/api-map.md:141-163` | C21, read from `openapi.yaml` | - |
| `FieldErrorCode` (5) | `openapi.yaml` enum | C21, read from `openapi.yaml` | - |
| handler inputs (4) | plan AC 18-20; `errors.ts:42-58` | Problem with fields, without fields C20 · non-Problem, network failure C22 | - |
| generated sides (2) | plan door 2; `oapi-codegen.yaml`, `web/package.json` `generate` | Go C1, C3 · TypeScript C2, C3 | - |
| startup config: public handler assembly (1 constructor, 2 call sites) | read directly: `api/cmd/api/main.go:49,62-64` builds `tel.Middleware(httpin.NewPublicHandler(...))`; tests build the same `NewPublicHandler` inside `tel.Middleware` (`public_test.go:41`) | handler tests C1-C15 · `cmd/api` `handlers` C8 · running executable C18, C23 | - |
| Landing doors (8) | plan Landing | 1 C3, C4, C21 · 2 C1, C2, C3 · 3 C7, C10 · 4 C12 · 5 C20-C22 · 6 C15, C19 · 7 C14, C16, C17 · 8 C4, C5, C6 | door 6 key and door 7 URL rule, as above |

## Test policy rows

| Row | Files it classifies | Required proof | Expectation met |
| --- | --- | --- | --- |
| Decides, reached across a boundary (validation, limiter, problem writer, routing) | `http.go`, `problem.go`, `limit.go`, `client_errors.go`, `docs.go` | handler boundary C1, C4-C15 · executable C18 (204 path), C23 (404 Problem through the running `api` and the Vite proxy) | no - "each row of the decision table at the handler boundary" is not met for the limiter (key per IP vs IP:port, F9; malformed requests not counted) or the `request_id` format row (F8) |
| Decides, no I/O (front-end error handler, capture) | `errors.ts`, `capture.ts`, `client.ts` | Vitest C16, C17, C20-C22, C2 | no - "one case per input shape and per guard": the URL-stripping guard has no case with a query string or fragment (W6) |
| Generated code | `api.gen.go`, `schema.d.ts` | none of its own; through C1, C2 and the drift check C3 | yes - D1 killed |

## Faults injected

The brief asked for one fault per assertion surface, which overrides `verify.md`'s cap of five.

| Mutation | Location | Killed |
| --- | --- | --- |
| F1 problem writer `application/problem+json` -> `application/json` | `api/internal/adapters/in/http/problem.go:67` | yes - `TestProblemShape` failed (`public_test.go:176,177,184`) |
| F2 catch-all `NotFound` -> `InternalError` | `http.go:31` | yes - `TestUnknownRouteNotFound` failed (`public_test.go:190`, status 500) |
| F3 request-error handler `MalformedRequest` -> `ValidationFailed` | `http.go:41` | yes - `TestMalformedBody` failed (`public_test.go:226-227`, status 422) |
| F4 panic recovery removed (`requestIDHeader(mux)`) | `http.go:54` | yes - `TestPanicIsInternalError` panicked |
| F5 strict handler error written as `detail`, not logged | `http.go:44` | yes - `TestHandlerErrorIsInternalError` failed (`public_test.go:221`: detail, leak, 0 log records) |
| F6 `X-Request-Id` header not set | `http.go:61` | yes - `TestRequestIDHeader` failed (`public_test.go:246`, all four cases) |
| F7 `stack` bound 10000 -> 9999 | `client_errors.go:31` | yes - `TestClientErrorValidation` failed (`public_test.go:298`) |
| F7b `url` bound 2000 -> 2001 | `client_errors.go:30` | yes - `TestClientErrorValidation` failed (`public_test.go:291,293`) |
| F8 `request_id` regex `^[0-9a-f]{32}$` -> `(?i)^[0-9a-f]{32}$` (and, separately, `^[0-9a-f]{1,64}$`) | `client_errors.go:10` | no - survived; `TestClientErrorValidation` PASS for both variants |
| F9 limiter key `net.SplitHostPort` host -> `r.RemoteAddr` (IP:port) | `limit.go:54-60` | no - survived; `TestClientErrorRateLimit` PASS. In production each new connection gets a new port, so the per-IP limit would not hold |
| F10 burst 20 -> 21 | `limit.go:17` | yes - `TestClientErrorRateLimit` failed (`public_test.go:310,312`) |
| F11 `Retry-After` `math.Ceil` -> `math.Floor` (tells the client to retry ~1 s early) | `limit.go:73` | no - survived; `TestClientErrorRateLimit` PASS (only `s > 0` is asserted) |
| F12 docs switch `if o.DocsEnabled` -> `if true` | `http.go:33` | yes - `TestDocsDisabled` failed (`public_test.go:145`, status 200) |
| F13 config `== "true"` -> `!= "false"` | `api/internal/config/config.go:48` | yes - `TestLoadDocsEnabled` failed (`config_test.go:91,96`) |
| F14 `client_request_id` logged as `""` | `client_errors.go:39` | yes - `TestClientErrorLogged` failed (`public_test.go:265`) |
| F15 Scalar `url: '/api/openapi.json'` -> `"/openapi.yaml"` | `docs.go:30` | yes - `TestDocsPage` failed (`public_test.go:135`) |
| F16 spec endpoint writes `{}` | `docs.go:15` | yes - `TestOpenAPIJSON` failed (`public_test.go:119,122`) |
| F17 `cmd/api` public handler without the telemetry middleware | `api/cmd/api/main.go:63` | yes - `TestProblemRequestIDMatchesTrace` failed (`main_test.go:83`, request_id all zeros) |
| W1 field messages ignore the field code | `web/src/lib/api/errors.ts:56` | yes - `maps the code and the field errors` failed |
| W2 `invalid_option` message emptied | `errors.ts:34` | yes - `covers every code of the contract` failed (`'' not to be ''`) |
| W3 non-Problem fallback returns the raw value | `errors.ts:54` | yes - `falls back to internal_error` failed |
| W4 per-load cap `>=` -> `>` | `web/src/lib/api/capture.ts:22` | yes - `never reports its own failure and stops at 10` failed (`expected 11 to be 10`) |
| W5 a failed send is reported (`.catch(e => report(...))`) | `capture.ts:31` | yes - same test failed (`expected 10 to be 1`) |
| W6 URL keeps query and fragment (`origin + pathname + search + hash`) | `capture.ts:26` | no - survived; `reports unhandled errors and rejections` PASS |
| W7 `request_id` not sent | `capture.ts:29` | yes - `reports unhandled errors and rejections` failed |
| W8 client forgets `X-Request-Id` | `web/src/lib/api/client.ts:19` | yes - `posts client errors through the generated client` failed |
| D1 drift check drops the `schema.d.ts` comparison | `scripts/check-generated.sh:16` | yes - `generated_code_drift_detected` exit 1 ("the TypeScript file is not named") |
| L1 layout no longer installs the capture | `web/src/routes/+layout.svelte:10` | yes - `web_client_error_reaches_log` exit 1 (control run of the unmutated worktree exit 0) |

## Judgement of the `web_proxy_forwards_api` change (0001 proof)

Justified, and not a weakening of what the proof protects. Before, it required the proxied body
and status to equal the direct ones byte for byte; after this feature every response carries its
own `request_id`, so byte equality is impossible by design. The new form (`dev_env_test.sh:263-273`)
still compares status and the whole body minus `request_id` (`jq -cS 'del(.request_id)'`), and adds
that the proxied `request_id` is 32-hex and equals the proxied `X-Request-Id` - which proves the body
and the header came from the `api` through the proxy in the same request. The degenerate case
(both bodies non-JSON, `jq` printing nothing for both) cannot pass, because `:273` then fails on the
empty `request_id`. The change is recorded in plan Impact and in the checks Handoff. Not
fault-injected (its surface is the 0001 Vite proxy, outside this diff). Nit: it writes the headers to
a fixed `/tmp/ia-study-proxy-headers` that is never removed (`:265`).

## Gate

At `632eac3`: `go -C api vet ./... && go -C api test ./... -count=1` - exit 0, 8 packages ok, 0
failed; 15/15 named Go proofs `--- PASS` in one invocation; 6/6 named Vitest proofs `✓` in one
invocation (exit 0); `npm --prefix web run check` - 0 errors; shell proofs
`generated_code_up_to_date`, `generated_code_drift_detected`, `docs_contract_errors_updated`,
`repo_env_example_matches`, `web_proxy_forwards_api`, `exec_public_has_no_health`,
`web_client_error_reaches_log` - 7 exit 0, 0 failed. Faults: 28 injected, 24 killed, 4 survived.

## Ranked gaps

1. Limiter keyed by IP is unproven - C15 - `api/internal/adapters/in/http/limit.go:54-60`; the test sends every request from one IP on port 40000 (`public_test.go:62`), so keying by `IP:port` (F9) passes. In production that defeats RNF-27.
2. Malformed bodies bypass the limiter - AC 14, no check - `api.gen.go:448-451` returns `400` before the strict middleware chain (`:457-461`, limiter installed at `http.go:39`); 25 malformed posts from one IP give 25 x `400`, never `429`.
3. Capture URL stripping is unproven at every level - C16, C18 - `web/src/lib/api/capture.ts:26`; the fake location (`capture.test.ts:9`) has no query or fragment and C18 loads `/`, so a URL with `search`/`hash` (W6) passes. This is the US-04 token-leak guard of door 7.
4. `request_id` "32 lowercase hex" is a precision gap - C14 - `client_errors.go:10`; only `"ABC"` is sent (`public_test.go:287`), so a case-insensitive or length-relaxed regex (F8) passes.
5. `Retry-After` rounding is a precision gap - C15 - `limit.go:73`; only `s > 0` is asserted (`public_test.go:311`), so `Floor` (F11) passes and tells clients to retry about one second before a token exists.
6. Vitest proof form leaves repo-root artifacts and skips the config - C2, C16, C17, C20-C22 - `npm --prefix web exec -- vitest run` runs with the repo root as Vitest root (output shows `RUN v5.0.5 /Users/marck/Developer/projects/IA_STUDY_`), so `web/vitest.config.ts` is not loaded and an untracked, non-ignored `node_modules/` (`.vite`, `.vitest-cache`) is created at the repo root (`.gitignore` covers only `.env` and `api/.bin/`).

Observations (not findings):

- `errorStatus`/`errorTitle` (`problem.go:14-46`) have no completeness test against the 21-code enum; a future code missing from them would answer status `0` with an empty `title`. Only produced codes are tested today.
- `POST /api/client_errors` reads the whole body with no size cap before decoding (`api.gen.go:448`, no `MaxBytesReader`); the field bounds apply only after the full read. Public, unauthenticated route.
- Plan Impact "telemetry: the route of unmatched requests becomes `/`" has no check; it is a consequence, not an AC.
