# 0006 Create account, login and logout - verification

**Verdict**: PASS
**Profile**: standard
**Diff range**: cff3430..c137d03 (fix under review: 70b7bc6..c137d03)
**Round**: 2 - scoped
**Verifier**: independent sub-agent (author != verifier) - fresh context, did not write the code, the checks or the fix, and did not write round 1

Round 1 (`carried from 70b7bc6`) failed on two findings. Both are closed at `c137d03`:

1. **C19 / C18, `Retry-After` rounding.** The boundary test now ages five failures to 10, 9, 8, 7
   and 6 minutes plus 100 ms, using the clock the api reads. It then asserts the exact header:
   `r.header.Get("Retry-After") != "300"` (`api/internal/adapters/in/http/accounts_test.go:338`).
   About 299.9 s rounds up to 300 and would round down to 299. The `math.Ceil` -> `math.Floor`
   mutant at `accounts.go:85` is now killed: `Retry-After "299", want 300`.
2. **C12, level gap.** `TestCreateUser/concurrent_same_email` sends two `POST /api/users` with the
   same email through the served handler. It asserts the sorted statuses equal `[201, 409]`
   (`accounts_test.go:231`), and that a 409 carries `"code":"email_taken"` (`:224`). It also checks
   one user (`:234`) and one session (`:237`). Mapping `ErrEmailTaken` away from 409, or changing
   the 409's code, now fails it.

**The extra C12 Proof line is acceptable.** The claim text in `checks.md` is unchanged, so no
obligation moved. The added line names a proof at the level the claim already required (statuses
`201`/`409` cross HTTP), and its parenthetical says it was added after verification, so where it
came from is visible. It brings the proof up to the claim, not the claim down to the proof.

Scope of this round, per verify.md "Re-verifying after a fix":

- Every proof re-ran at `c137d03`.
- Faults were re-injected on the surfaces the fix touched or created.
- Coverage rows the fix touched were recomputed.
- Citations were refreshed in the two touched test files. `git diff --stat 70b7bc6 c137d03` shows
  no other source or test file changed, so the other citations are carried from `70b7bc6` at
  unchanged line numbers.
- The unmet Test policy row was re-judged, along with the rows that classify touched files.

## Binding sources

`carried from 70b7bc6`. Step 1 runs under `ui` only, and this feature is `standard`. The fix did not
touch the interface (no contract, route or screen source changed), so it does not re-open here.

## Checks

`verified at c137d03`. Every proof re-ran at HEAD in three invocations.

- Go: `go -C api test -count=1 -v <7 packages> -run '^(TestAccountsMigrationSchema|...|TestSecretsNotInTelemetry)$'`
  (22 top-level names). Exit 0, and every leaf named below shows `--- PASS` individually.
- Front-end: `npx vitest run <6 files> --reporter=verbose` on Node 24. 19 ✓, 0 skipped.
- `make check-generated`: exit 0.

Each `Evidence` cell is marked:

- **refreshed**: the citation was re-located in a file the fix touched.
- **carried from 70b7bc6**: the citation is in an untouched file, at the same line.

| Check | Claim | Proof run | Evidence | Result |
| --- | --- | --- | --- | --- |
| C1 | migration schema, constraints, indexes, no FK on login_attempts; down drops all | `TestAccountsMigrationSchema`, `TestAccountsMigrationDown` PASS | carried from 70b7bc6: `api/migrations/accounts_test.go:63` - `slices.Equal(got, want)` over 12 column rows; `:84` - constraints set; `:101` - 3 indexes; `:112` - `len(left) != 0` after down | PASS |
| C2 | 201, exactly `{id (v7), email}`, one cookie with door 3 attributes, one row each | `TestCreateUser/created` PASS | refreshed: `api/internal/adapters/in/http/accounts_test.go:151` - keys `== ["email","id"]`; `:155` - `id[6]>>4 != 7`; `:127` - `Path=/api && HttpOnly && SameSiteLax && MaxAge==2592000 && Secure==secure`; `:133` - `base64url43.MatchString`; `:180`, `:183` - counts `== 1` | PASS |
| C3 | `API_INSECURE_COOKIE=true` drops `Secure`, anything else keeps it | `TestInsecureCookie`, `TestSessionCookie/insecure` PASS | carried from 70b7bc6: `api/internal/config/config_test.go:104`, `:109`; refreshed: `accounts_test.go:267` - `checkSessionCookie(..., false)`; `:268` - `strings.Contains(..., "Secure")` is an error | PASS |
| C4 | token_hash = sha256(cookie); no column holds the token | `TestSignUp/stores_token_hash` PASS | carried from 70b7bc6: `api/internal/app/account/account_test.go:107`, `:111` | PASS |
| C5 | `" Ana@X.COM "` stored and answered `ana@x.com` | `TestNormalizeEmail`, `TestCreateUser/normalized_email` PASS | carried from 70b7bc6: `api/internal/domain/user/user_test.go:10`; refreshed: `accounts_test.go:193` - `checkUserBody(..., "ana@x.com")`; `:194` - stored row `== 1` | PASS |
| C6 | argon2id PHC regex, verifies, rejects other, salts differ | `TestPasswordHash`, `TestSignUp/stores_argon2id_hash` PASS | carried from 70b7bc6: `api/internal/adapters/out/argon2/argon2_test.go:16`, `:19`, `:22`, `:29`; `account_test.go:122` | PASS |
| C7 | normalised duplicate -> 409 email_taken, one user and one session | `TestCreateUser/email_taken` PASS | refreshed: `accounts_test.go:202` - `checkProblem(t, "taken", r, 409, EmailTaken)`; `:203`, `:206` - counts `== 1` | PASS |
| C8 | email rule table | `TestValidateEmail` PASS | carried from 70b7bc6: `user_test.go:26`-`:34`, `:37` | PASS |
| C9 | password rule table in code points | `TestValidatePassword` PASS | carried from 70b7bc6: `user_test.go:49`-`:54`, `:57` | PASS |
| C10 | 422 with both field errors, no row | `TestCreateUser/validation_failed` PASS | refreshed: `accounts_test.go:245` - 422 `ValidationFailed`; `:247` - errors `== [{email invalid_format},{password too_short}]`; `:250` - `after != before` is an error | PASS |
| C11 | non-JSON -> 400 malformed_request | `TestCreateUser/malformed` PASS | refreshed: `accounts_test.go:256` - `checkProblem(..., 400, MalformedRequest)` | PASS |
| C12 | concurrent same email: one `201`, one `409 email_taken`, one user, one session; constraint registered | `TestSignUp/concurrent_same_email`, `TestConstraints/users_email_key`, `TestCreateUser/concurrent_same_email` PASS | refreshed: `accounts_test.go:231` - `slices.Equal(codes, []int{201, 409})` over two concurrent `ServeHTTP` calls on the served handler; `:224` - a 409 without `"code":"email_taken"` becomes `-1`; `:234` - users `== 1`; `:237` - sessions `== 1`; carried from 70b7bc6: `api/internal/adapters/out/postgres/constraints_test.go:17` - `Constraints["users_email_key"] == user.ErrEmailTaken` | PASS |
| C13 | login 201 `{id,email}` of the account, cookie, +1 session | `TestCreateSession/created` PASS | refreshed: `accounts_test.go:283` - 201; `:286` - `got != id` is an error; `:289` - `checkSessionCookie(..., true)`; `:290` - sessions `== 2` | PASS |
| C14 | success deletes that email's attempts only | `TestLogIn/success_clears_attempts` PASS | carried from 70b7bc6: `account_test.go:172`, `:175` | PASS |
| C15 | unknown email and wrong password: identical 401, no cookie, one attempt each | `TestCreateSession/invalid_credentials`, `TestLogIn/failure_recorded` PASS | refreshed: `accounts_test.go:299`, `:300` - 401 `InvalidCredentials`; `:302`-`:303` - `Detail/Type/Title/Status/Code` equal; `:307` - no session cookie; `:310` - one failure each; carried from 70b7bc6: `account_test.go:187` | PASS |
| C16 | unknown email verifies once, against the fixed argon2id hash | `TestLogIn/unknown_email_verifies_fixed_hash` PASS | carried from 70b7bc6: `account_test.go:199`, `:202`, `:207` | PASS |
| C17 | login decision table; blocked never verifies | `TestLogIn/attempt_limit` PASS | carried from 70b7bc6: `account_test.go:221`-`:225`, `:236`, `:242` | PASS |
| C18 | 6th attempt 429 with Retry-After even with right password, no row | `TestCreateSession/too_many_attempts` PASS | refreshed: `accounts_test.go:321` - 429 `TooManyAttempts`; `:322` - `Retry-After` integer in `1..900`; `:325` - failures `== 5`; `:337`-`:338` - aged failures: 429 and `Retry-After == "300"` | PASS |
| C19 | Retry-After = whole seconds rounded up; ages 10..6 min -> `[300, 301]` | `TestLogIn/retry_after` PASS; the handler's rounding is asserted by `TestCreateSession/too_many_attempts` (C18's proof) PASS | carried from 70b7bc6: `account_test.go:256` - use case gives a duration whose ceiling is in `[300, 301]`; refreshed: `accounts_test.go:338` - `r.header.Get("Retry-After") != "300"` for failures aged 10..6 min plus 100 ms (about 299.9 s), on the code that rounds (`accounts.go:85`); Floor mutant killed (see Faults) | PASS |
| C20 | `" Ana@X.com "` logs in; spellings share one limit | `TestLogIn/normalized_email` PASS | carried from 70b7bc6: `account_test.go:267`, `:276` | PASS |
| C21 | missing fields -> 422 required each, no failure; non-JSON -> 400 | `TestCreateSession/validation_failed`, `TestCreateSession/malformed` PASS | refreshed: `accounts_test.go:348`-`:350` - `{}`, no password, no email; `:355` - errors equal; `:359` - failures `== 0`; `:365` - 400 `MalformedRequest` | PASS |
| C22 | session lookup table at use case | `TestAuthenticate` PASS | carried from 70b7bc6: `account_test.go:300`, `:303`, `:309`, `:312`, `:320`, `:323`, `:336`, `:342` | PASS |
| C23 | me: no/forged/expired cookie 401; stale 200 + cookie; fresh 200 no cookie | `TestAuthentication` PASS | refreshed: `accounts_test.go:379`, `:380`, `:384` - 401 `Unauthenticated`; `:392` - stale re-sends the cookie with door 3 attributes; `:398` - fresh `200` with no `Set-Cookie` | PASS |
| C24 | me answers the session's own user | `TestGetMe` PASS | refreshed: `accounts_test.go:411` - `checkUserBody(..., "a@x.com") != idA` is an error, with `b@x.com` also signed up (`:406`) | PASS |
| C25 | every contract operation: non-public 401 without cookie, public never | `TestContractSecurity` PASS | refreshed: `accounts_test.go:423` - operations from `GetSwagger()`; `:457` - public and 401 is an error; `:460` - non-public and not 401 is an error | PASS |
| C26 | global cookie scheme; exactly 4 public operations | `TestPublicOperations` PASS | refreshed: `accounts_test.go:471`-`:478` - global security `session`, apiKey in cookie; `:488` - public set `==` the 4 operations | PASS |
| C27 | cross-origin writes 403 and run nothing; same-origin, headerless and cross-site GET pass | `TestCrossOrigin` PASS | refreshed: `accounts_test.go:501`-`:507` - POST, PATCH and DELETE each with cross-site `Sec-Fetch-Site` **and** with a foreign `Origin` (new at `:505`, `:507`); `:511` - each `checkProblem(..., 403, CrossOriginRequest)`; `:513` - users `== 0`; `:517` - same `Origin` 201; `:520` - no header 201; `:523` - cross-site GET 401 | PASS |
| C28 | `cross_origin_request` 403 + title, `too_short` valid, api-map lists both; generated code current | `TestErrorCodesComplete` PASS; `make check-generated` exit 0 | refreshed: `accounts_test.go:529` - status 403 and title; `:532` - both `Valid()`; `:540` - api-map contains each | PASS |
| C29 | logout 204, deletes that session only, clearing cookie | `TestDeleteSession/valid` PASS | refreshed: `accounts_test.go:550` - 204; `:554` - one cookie, empty, `Path=/api`, `Max-Age=0`; `:570` - first `== 0`; `:573` - second `== 1` | PASS |
| C30 | no cookie / unknown cookie -> 204 + clearing cookie | `TestDeleteSession/no_session` PASS | refreshed: `accounts_test.go:579`, `:580` - `checkCleared` (`:550`, `:554`) | PASS |
| C31 | old cookie after logout -> 401 | `TestDeleteSession/old_cookie_rejected` PASS | refreshed: `accounts_test.go:587` - 401 `Unauthenticated`; `:588` - other session still 200 | PASS |
| C32 | password and tokens absent from logs and span names/attributes/events | `TestSecretsNotInTelemetry` PASS | refreshed: `accounts_test.go:619` - non-empty log guard; `:623` - >= 5 spans; `:627` - log; `:631` - span name; `:635` - attributes; `:641` - event attributes | PASS |
| C33 | testing-library/svelte and jsdom dev deps; screen test renders a page with stubbed fetch | `T-01 Criar conta > renders the form` ✓ | carried from 70b7bc6: `web/package.json:22`, `:27`; refreshed: `web/src/routes/(public)/criar-conta/page.test.ts:28` - heading `Criar conta` | PASS |
| C34 | T-01 on 201 goes to `/` | `goes to T-05 when created` ✓ | refreshed: `criar-conta/page.test.ts:39` - `goto` with `'/'`; `:41` - POST `/api/users` | PASS |
| C35 | field error copy under each field | `shows each field error under its field` ✓ | refreshed: `criar-conta/page.test.ts:62` email `invalid_format` -> "Informe um e-mail válido."; `:63` `too_short`; `:67` email `required` -> "Preencha este campo."; `:68` password `too_long`; `:71` password `required` -> "Preencha este campo." (new); `:72` email `too_long` -> "Informe um e-mail válido." (new). All six field/code pairs, each read through the field's `aria-describedby` | PASS |
| C36 | 409 copy and `Recuperar senha` -> `/esqueci-a-senha` | `offers password recovery when the email is taken` ✓ | refreshed: `criar-conta/page.test.ts:80` - text; `:81` - `href === '/esqueci-a-senha'` | PASS |
| C37 | submit disabled while pending, enabled after | both `disables the button while pending` ✓ | refreshed: `criar-conta/page.test.ts:90` `disabled === true`, `:92` `false`; carried from 70b7bc6: `entrar/page.test.ts:33`, `:35` | PASS |
| C38 | T-02 401 and 429 copy | `shows invalid credentials` ✓, `shows too many attempts` ✓ | carried from 70b7bc6: `web/src/routes/(public)/entrar/page.test.ts:42`, `:52` | PASS |
| C39 | T-01 keeps both fields; T-02 keeps email, clears password | `keeps the fields after an error` ✓, `keeps the email and clears the password after an error` ✓ | refreshed: `criar-conta/page.test.ts:100`, `:101`; carried from 70b7bc6: `entrar/page.test.ts:65`, `:66` | PASS |
| C40 | return-to rule table; T-02 navigates by it | `accepts only same-app paths` ✓, `goes to next after login` ✓ | carried from 70b7bc6: `web/src/lib/auth/next.test.ts:7`-`:15`, `:17`; `entrar/page.test.ts:82` | PASS |
| C41 | layout on 401 -> `/entrar?next=<encoded>`, no child | `sends to login when unauthenticated` ✓ | carried from 70b7bc6: `web/src/routes/(app)/layout.test.ts:27`, `:28` | PASS |
| C42 | shared client redirects on 401 unauthenticated outside public screens, not on invalid_credentials | `redirects to login on unauthenticated` ✓ | carried from 70b7bc6: `web/src/lib/api/client.test.ts:42`, `:49`, `:57` | PASS |
| C43 | 500 or network failure: message and retry repeats GET me | `retries after a load failure` ✓ | carried from 70b7bc6: `layout.test.ts:39`, `:43`, `:48` | PASS |
| C44 | header with product link and Sair; Sair -> DELETE then full page load | `shows the header` ✓, `logs out with a full page load` ✓ | carried from 70b7bc6: `layout.test.ts:59`, `:60`, `:68`, `:69`, `:70` | PASS |
| C45 | T-05 heading "Disciplinas", no list | `shows the subjects heading` ✓ | carried from 70b7bc6: `web/src/routes/(app)/page.test.ts:9`, `:10` | PASS |

Precision notes. These are findings about the checks or the tests, and none of them fails the
feature.

- **C19's Proof lines in `checks.md` do not name the proof that settles "rounded up".** That
  proof is `TestCreateSession/too_many_attempts`, listed under C18 (`accounts_test.go:338`).
  C19's own proof still rounds inside the test (`account_test.go:256`). The evidence is located,
  ran at HEAD and kills the mutant, so C19 passes. Its Proof lines should still name the boundary
  test, or the next reader repeats round 1's finding.
- **C18's exact-value assertion has a timing margin.** It expects `300` as long as the request
  takes less than about 0.9 s between `start` (`accounts_test.go:332`) and the handler's
  `time.Now`. A blocked login does not run Argon2id, so in practice it took 0.17 s for the whole
  subtest, but the margin is real.
- **C12's HTTP proof cannot show that the two requests actually overlapped.** Run one after the
  other, they would give the same `[201, 409]`. This does not weaken the claim, because `SignUp`
  has no "email exists" pre-check (`api/internal/app/account/account.go:53`-`:78`): every 409 on
  this route comes from the `users_email_key` violation translated through `postgres.Constraints`,
  which is the race's path, whether the requests interleave or not.
- **Resolved from round 1.** C35 now covers all six field/code pairs (email `too_long` takes the
  email copy, `:72`), and C27 now sends a foreign `Origin` on PATCH and DELETE as well as POST.

## Coverage

Rows the fix touched are recomputed and marked `verified at c137d03`. Every other row is carried
from `70b7bc6`, whose authority (code, contract, docs) the fix did not change.

| Set (size) | Recomputed from | Member -> proof | Unproven |
| --- | --- | --- | --- |
| `POST /api/users` statuses (5) - verified at c137d03 | plan Surface + `docs/api-map.md#contas` | 201 C2 (`accounts_test.go:175`) and C12 (`:231`) · 400 C11 (`:256`) · 403 C27 (`:511`) · 409 C7 (`:202`) and C12 (`:231`) · 422 C10 (`:245`) | - |
| `POST /api/sessions` statuses (6) - verified at c137d03 | plan Surface + api-map | 201 C13 (`:283`) · 400 C21 (`:365`) · 401 C15 (`:299`) · 403 C27 (`:503`, `:511`) · 422 C21 (`:354`) · 429 C18 (`:321`, `:337`) | - |
| `DELETE /api/sessions/current` statuses (2) - carried from 70b7bc6, lines refreshed | plan Surface + api-map | 204 C29, C30 (`:550`) · 403 C27 (`:504`, `:505`) | - |
| `GET /api/users/me` statuses (2) - carried from 70b7bc6 | plan Surface + api-map | 200 C24 · 401 C23 | - |
| non-public routes answer 401 (all operations) - carried from 70b7bc6 | embedded `openapi.yaml` via `GetSwagger()` | C25 walks every operation (`:423`-`:462`) | - |
| `429` response headers (1: `Retry-After`, whole seconds rounded up) - verified at c137d03 | AC 13, api-map | present and in `1..900` C18 (`:322`); exact rounded-up value on the handler's own output, `== "300"` for about 299.9 s (`:338`); Floor mutant killed | - |
| claims naming a status code, route or response shape (16) - verified at c137d03 | each claim's own text | C2, C7, C10, C11, C12, C13, C15, C18, C21, C23, C24, C25, C27, C29, C30, C31 each have a proof that crosses HTTP; C12 at `accounts_test.go:231` | - |
| cross-origin cases (method x signal: 3 x 2, plus same `Origin`, no header, cross-site GET) - verified at c137d03 | door 6 + AC 21 | POST/PATCH/DELETE x `Sec-Fetch-Site: cross-site` (`:501`, `:503`, `:504`, `:506`) · POST/PATCH/DELETE x foreign `Origin` (`:502`, `:505`, `:507`) · same `Origin` `:517` · no header `:520` · cross-site GET `:523` | - |
| T-01 field/code pairs (6: email x {required, invalid_format, too_long}, password x {required, too_short, too_long}) - verified at c137d03 | AC 28 + `FieldErrorCode` subset AC 5/6 | `criar-conta/page.test.ts:67`, `:62`, `:72`, `:71`, `:63`, `:68` | - |
| Landing doors (9) - carried from 70b7bc6 | plan Landing | 1 C1 · 2 C28 · 3 C2, C3, C4, C29 · 4 C2, C24 · 5 C25, C26 · 6 C27 · 7 C6 · 8 C40 · 9 C33 | - |
| tables, columns and constraints - carried from 70b7bc6 | `docs/data-model.md` | C1 set equality (`migrations/accounts_test.go:63`, `:84`, `:101`); `users_email_key` also C12 | - |
| `email` field codes (3) - carried from 70b7bc6 | AC 5 | C8 (`user_test.go:26`-`:32`) | - |
| `password` field codes and edges - carried from 70b7bc6 | AC 6 | C9 (`user_test.go:49`-`:54`) | - |
| login decision table (6) - carried from 70b7bc6 | AC 10-12 | 5 rows C17 · no account verifies C16 | - |
| session lookup table (5) - carried from 70b7bc6 | AC 16-19 | C22 all five | - |
| cookie attributes (6 + clear) - carried from 70b7bc6, lines refreshed | door 3 | C2 (`:127`) · no `Secure` C3 (`:268`) · clear C29 (`:554`) | - |
| return-to inputs (8) - carried from 70b7bc6 | door 8 | C40 (`next.test.ts:7`-`:15`) | - |
| T-01 states - carried from 70b7bc6 | `docs/wireframes.md` T-01 | Carregando C37 · Erro C35, C36 · Sucesso C34 | - |
| T-02 states - carried from 70b7bc6 | wireframes T-02 | Carregando C37 · Erro C38, C39 · Sucesso C40 | - |
| logged-in layout states (3) - carried from 70b7bc6 | plan Observable | 401 C41 · failure C43 · loaded C44 | - |
| startup assembly - carried from 70b7bc6 | `api/cmd/api/main.go` read directly | `main.go:54`, `:60`, `:76`; `config.go:52` | - |

## Test policy rows

`verified at c137d03` for the round-1 unmet row and the rows that classify the touched files.
`carried from 70b7bc6` for the rest.

| Row | Files it classifies | Required proof | Expectation met |
| --- | --- | --- | --- |
| Decides, pure - carried from 70b7bc6 | `domain/user/user.go`, `adapters/out/argon2/argon2.go`, `web/src/lib/auth/next.ts` | own layer C8, C9, C6, C40 | yes - one case per row and per bound edge |
| Decides, against the database - re-judged at c137d03 | `app/account/account.go` (login limit, session lookup) | integration C17, C19, C22 · boundary C18, C23 | yes - every use-case table row is asserted against PostgreSQL. The boundary proves status and headers once per outcome: 201 (C13), 401 (C15) and 429 with the exact `Retry-After` value (`accounts_test.go:338`) for login; 401, 200 with re-sent cookie, and 200 with none for lookup (C23) |
| Entry point that decides nothing - re-judged at c137d03 | `adapters/in/http/accounts.go` (four routes), proven in the touched `accounts_test.go` | boundary C2, C7, C10, C11, C12, C13, C15, C18, C21, C23, C24, C27, C29, C30 | yes - accepted input, each rejected input and each error path per route, now with the concurrent 409 path (C12) and foreign `Origin` on every write method (C27) |
| Screen - re-judged at c137d03 | `criar-conta` (touched test), `entrar`, `(app)/+layout`, `(app)/+page` | one Vitest + jsdom file per screen | yes - one case per wireframe or Observable state; T-01's error state covers all six field/code pairs |

Swept rows resolving to existing code: `carried from 70b7bc6` (observability at
`api/internal/telemetry/telemetry.go:132`, `:133`; dependency failure `n/a`, user-approved).

## Faults injected

`verified at c137d03`. Each fault ran alone in a scratch `git worktree add --detach
/private/tmp/claude-501/verify-r2-wt HEAD` (no `git stash`). Each was reverted with
`git checkout -- .` in the scratch before the next one.

The worktree's `web/node_modules` is an APFS clone of the real tree's copy. A symlink did not work:
Vite refused the `/@fs` path, and the suite loaded no tests. That was caught by running an
unmutated baseline in the scratch, which showed the T-01 test passing before F4 was applied.

The worktree was then removed. The real tree's `git status --porcelain` matched the baseline taken
before the first fault: only `?? .specs/features/accounts-auth/verification.md`.

Five faults: the cap, one per new assertion surface the fix created.

| Mutation | Location | Killed |
| --- | --- | --- |
| F1 `Retry-After` `math.Ceil` -> `math.Floor` (round 1's survivor) | `api/internal/adapters/in/http/accounts.go:85` | yes - `TestCreateSession/too_many_attempts` FAIL: `accounts_test.go:339: Retry-After "299", want 300` |
| F2 `ErrEmailTaken` no longer mapped to 409 (`if false && errors.Is(...)`; falls through to 500) | `api/internal/adapters/in/http/accounts.go:63` | yes - `TestCreateUser/concurrent_same_email` FAIL: `accounts_test.go:232: statuses [201 500]` |
| F3 409 kept, Problem code `EmailTaken` -> `MalformedRequest` | `api/internal/adapters/in/http/accounts.go:64` | yes - `TestCreateUser/concurrent_same_email` FAIL: `statuses [-1 201]` (the `email_taken` body check at `:224`) |
| F4 T-01 email copy only for `invalid_format` (`field === 'email' && code === 'invalid_format'`), so email `too_long` falls to the password copy | `web/src/routes/(public)/criar-conta/+page.svelte:19` | yes - `shows each field error under its field` FAIL at `page.test.ts:72:37`: expected 'A senha pode ter até 128 caracteres.' to contain 'Informe um e-mail válido.' |
| F5 `Origin` stripped on non-POST requests before `CrossOriginProtection` | `api/internal/adapters/in/http/http.go:73` | yes - `TestCrossOrigin` FAIL at `accounts_test.go:511`: `DELETE foreign Origin: status 204`, `PATCH foreign Origin: status 404` (only the two rows the fix added) |

Round 1 faults on surfaces the fix did not touch (`user.go:69`, `user.go:134`, `account.go:165`,
`accounts.go:27` HttpOnly, `next.ts:6`): `carried from 70b7bc6`, all killed there.

## Gate

`verified at c137d03`:

- **Go**, 7 packages, all `ok`. 40 named leaf tests and subtests passed, 0 failed: migrations 2,
  config 1, domain/user 3, argon2 1, postgres 1, app/account 10, adapters/in/http 22 (one more than
  round 1, `TestCreateUser/concurrent_same_email`).
- **Front-end**: `npx vitest run --reporter=verbose` over 6 files gave 19 passed, 0 failed,
  0 skipped.
- **`make check-generated`**: exit 0, "Generated code is up to date."
