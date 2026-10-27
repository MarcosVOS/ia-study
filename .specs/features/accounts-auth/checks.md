# 0006 Create account, login and logout checks

Profile: standard
Plan: `.specs/features/accounts-auth/plan.md`

45 checks in 6 slices · 9 one-way doors · 0 open, of which 0 block

Proof conventions: Go proofs from the repository root, against PostgreSQL 18 from
Testcontainers where they touch the database (`testsupport.Postgres`); front-end proofs with
Node.js 24 (`source ~/.nvm/nvm.sh && nvm use 24`), Vitest selected by file and test name. The
HTTP tests build the handler the `api` serves, wrapped in the telemetry middleware with in-memory
logs and spans (`newHarness`, item 0003), now backed by the real `account` use cases on a test
database. Time-dependent checks age rows by updating their timestamps in the database, never by
sleeping.

## Checks

### S1 - Create account · ~14 files · ~120 KB · ~30k

**C1** - Migration `00003_accounts.sql` creates `users`, `sessions` and `login_attempts` with the columns, nullability and types of `docs/data-model.md`, the constraints `users_email_key` and `sessions_token_hash_key`, `sessions.user_id` referencing `users` with `ON DELETE CASCADE`, the indexes on `sessions (user_id)`, `sessions (last_used_at)` and `login_attempts (email, attempted_at)`, and no foreign key on `login_attempts`; down drops all three (door 1, AC 1)
Proof: `go -C api test ./migrations -run '^TestAccountsMigrationSchema$'`
Proof: `go -C api test ./migrations -run '^TestAccountsMigrationDown$'`

**C2** - `POST /api/users` with a new email and an 8-character password answers `201` with exactly the keys `id` (a UUIDv7) and `email`, and one `Set-Cookie` named `session` with `Path=/api`, `HttpOnly`, `SameSite=Lax`, `Max-Age=2592000`, `Secure`, and a 43-character base64url value; one row each in `users` and `sessions` (AC 1, doors 3, 4)
Proof: `go -C api test ./internal/adapters/in/http -run '^TestCreateUser/created$'`

**C3** - With `API_INSECURE_COOKIE=true` the same cookie carries no `Secure`; with the variable unset or any other value it carries `Secure` (door 3)
Proof: `go -C api test ./internal/config -run '^TestInsecureCookie$'`
Proof: `go -C api test ./internal/adapters/in/http -run '^TestSessionCookie/insecure$'`

**C4** - `sessions.token_hash` holds the SHA-256 of the cookie value, and no column of `sessions` holds the cookie value itself (door 3)
Proof: `go -C api test ./internal/app/account -run '^TestSignUp/stores_token_hash$'`

**C5** - Email normalisation trims surrounding spaces and lowercases: `" Ana@X.COM "` is stored and answered as `ana@x.com` (AC 2)
Proof: `go -C api test ./internal/domain/user -run '^TestNormalizeEmail$'`
Proof: `go -C api test ./internal/adapters/in/http -run '^TestCreateUser/normalized_email$'`

**C6** - `users.password_hash` matches `^\$argon2id\$v=19\$m=19456,t=2,p=1\$[A-Za-z0-9+/]{22}\$[A-Za-z0-9+/]{43}$`, verifies the original password, rejects another, and two hashes of the same password differ (AC 3, door 7)
Proof: `go -C api test ./internal/adapters/out/argon2 -run '^TestPasswordHash$'`
Proof: `go -C api test ./internal/app/account -run '^TestSignUp/stores_argon2id_hash$'`

**C7** - An email whose normalised form already has an account (`ANA@x.com ` after `ana@x.com`) answers `409 email_taken` and leaves one user and one session (AC 4)
Proof: `go -C api test ./internal/adapters/in/http -run '^TestCreateUser/email_taken$'`

**C8** - The email rule, table-driven at its own layer: missing or empty -> `required`; `a@b` (no `.` in the domain), `@x.com`, `a@@x.com`, `a b@x.com`, `ab.x.com` -> `invalid_format`; 255 characters -> `too_long`; 254 characters and `a@x.co` -> valid (AC 5)
Proof: `go -C api test ./internal/domain/user -run '^TestValidateEmail$'`

**C9** - The password rule, table-driven, counted in code points: missing or empty -> `required`; 7 code points -> `too_short`; 8 and 128 -> valid; 129 -> `too_long`; 8 code points of 2 bytes each (`"éééééééé"`) -> valid (AC 6)
Proof: `go -C api test ./internal/domain/user -run '^TestValidatePassword$'`

**C10** - At the boundary, an invalid email and a short password in one body answer `422 validation_failed` with `errors` holding `{field: email, code: invalid_format}` and `{field: password, code: too_short}`, and no row is written (AC 5, AC 6)
Proof: `go -C api test ./internal/adapters/in/http -run '^TestCreateUser/validation_failed$'`

**C11** - A body that is not JSON answers `400 malformed_request` (Surface)
Proof: `go -C api test ./internal/adapters/in/http -run '^TestCreateUser/malformed$'`

**C12** - Two concurrent sign-ups with the same email: exactly one `201` and one `409 email_taken`, one row in `users` and one in `sessions`; the violation of `users_email_key` is registered in `postgres.Constraints` (AC 7)
Proof: `go -C api test ./internal/app/account -run '^TestSignUp/concurrent_same_email$'`
Proof: `go -C api test ./internal/adapters/out/postgres -run '^TestConstraints/users_email_key$'`
Proof: `go -C api test ./internal/adapters/in/http -run '^TestCreateUser/concurrent_same_email$'` (added after verification: the statuses crossed at the boundary)

### S2 - Login · ~4 files · ~40 KB · ~10k

**C13** - The right password with fewer than 5 recent failures answers `201` with `{id, email}` of the account and a new `session` cookie (same attributes as C2), and adds one `sessions` row (AC 8)
Proof: `go -C api test ./internal/adapters/in/http -run '^TestCreateSession/created$'`

**C14** - A successful login deletes every `login_attempts` row of that email and leaves the rows of other emails (AC 9)
Proof: `go -C api test ./internal/app/account -run '^TestLogIn/success_clears_attempts$'`

**C15** - An email with no account and a wrong password for an existing one both answer `401 invalid_credentials` with equal `type`, `title`, `status`, `code` and `detail`, no `Set-Cookie`, and each adds one `login_attempts` row for the normalised email (AC 10)
Proof: `go -C api test ./internal/adapters/in/http -run '^TestCreateSession/invalid_credentials$'`
Proof: `go -C api test ./internal/app/account -run '^TestLogIn/failure_recorded$'`

**C16** - A login for an email with no account calls the password verifier exactly once, with the fixed hash, which is a valid Argon2id hash of the door 7 parameters (AC 11)
Proof: `go -C api test ./internal/app/account -run '^TestLogIn/unknown_email_verifies_fixed_hash$'`

**C17** - The login decision table, at the use case: with 4 failures in 15 minutes and the right password -> success; with 5 -> blocked; with 5 of which 1 is older than 15 minutes -> not blocked; blocked with the right password -> blocked; blocked for an email with no account -> blocked; blocked never calls the verifier (AC 12)
Proof: `go -C api test ./internal/app/account -run '^TestLogIn/attempt_limit$'`

**C18** - At the boundary, the sixth attempt after five failures answers `429 too_many_attempts` with `Retry-After` even with the right password, and records no row (AC 12, AC 13; "Pronto quando")
Proof: `go -C api test ./internal/adapters/in/http -run '^TestCreateSession/too_many_attempts$'`

**C19** - `Retry-After` is the whole seconds, rounded up, until the oldest of the last five failures is 15 minutes old: failures aged 10 min, 9, 8, 7 and 6 give a value in `[300, 301]` (AC 13)
Proof: `go -C api test ./internal/app/account -run '^TestLogIn/retry_after$'`
Proof: `go -C api test ./internal/adapters/in/http -run '^TestCreateSession/too_many_attempts$'` (added after verification: the exact header, rounded up, at the boundary)

**C20** - `" Ana@X.com "` logs into `ana@x.com`, and failures under both spellings count against one limit (AC 14)
Proof: `go -C api test ./internal/app/account -run '^TestLogIn/normalized_email$'`

**C21** - A login body missing `email` or `password` answers `422 validation_failed` with `required` for each missing field and records no failure; a body that is not JSON answers `400 malformed_request` (AC 15, Surface)
Proof: `go -C api test ./internal/adapters/in/http -run '^TestCreateSession/validation_failed$'`
Proof: `go -C api test ./internal/adapters/in/http -run '^TestCreateSession/malformed$'`

### S3 - Authenticated request · ~5 files · ~60 KB · ~15k

**C22** - The session lookup table, at the use case: no token -> unauthenticated; a token matching no hash -> unauthenticated; a session last used 30 days and 1 minute ago -> unauthenticated and its row deleted; one last used 61 minutes ago -> authenticated, `last_used_at` set to now, cookie re-issue requested; one last used 59 minutes ago -> authenticated and no write to `sessions` (AC 16 to 19)
Proof: `go -C api test ./internal/app/account -run '^TestAuthenticate$'`

**C23** - At the boundary, `GET /api/users/me` without a cookie, with a forged cookie and with an expired session answers `401 unauthenticated`; with a session older than an hour it answers `200` and a `Set-Cookie` with `Max-Age=2592000`; with a fresh session it answers `200` and no `Set-Cookie` (AC 16, 17, 18)
Proof: `go -C api test ./internal/adapters/in/http -run '^TestAuthentication$'`

**C24** - `GET /api/users/me` with a valid session answers `200` with exactly `{id, email}` of the session's user, not another user's (AC 20, door 4)
Proof: `go -C api test ./internal/adapters/in/http -run '^TestGetMe$'`

**C25** - Every operation of `openapi.yaml`, read from the embedded spec: one without `security: []` answers `401 unauthenticated` when called without a cookie, and one with `security: []` never answers `401 unauthenticated` without a cookie; the test lists operations from the spec, not by hand (AC 22, door 5)
Proof: `go -C api test ./internal/adapters/in/http -run '^TestContractSecurity$'`

**C26** - The contract applies the cookie security scheme globally and exactly `POST /api/client_errors`, `POST /api/users`, `POST /api/sessions` and `DELETE /api/sessions/current` carry `security: []` (door 5, Surface)
Proof: `go -C api test ./internal/adapters/in/http -run '^TestPublicOperations$'`

**C27** - A `POST`, `PATCH` or `DELETE` with `Sec-Fetch-Site: cross-site`, or with an `Origin` whose host differs from the request's `Host`, answers `403` Problem `cross_origin_request` and runs nothing (no user created on `POST /api/users`); the same request with a same-origin `Origin`, or with neither header, passes; a cross-site `GET` passes (AC 21, door 6)
Proof: `go -C api test ./internal/adapters/in/http -run '^TestCrossOrigin$'`

**C28** - `ErrorCode` holds `cross_origin_request` with status `403` and a fixed title, `FieldErrorCode` holds `too_short`, and `docs/api-map.md`'s error table lists both (door 2)
Proof: `go -C api test ./internal/adapters/in/http -run '^TestErrorCodesComplete$'`
Proof: `make check-generated`

### S4 - Logout · ~2 files · ~25 KB · ~6k

**C29** - `DELETE /api/sessions/current` with a valid session answers `204`, deletes that session only (a second session of the same user survives), and sends `Set-Cookie: session=; Path=/api; Max-Age=0` (AC 23)
Proof: `go -C api test ./internal/adapters/in/http -run '^TestDeleteSession/valid$'`

**C30** - Without a cookie, and with a cookie of no session, it answers `204` with the clearing `Set-Cookie` (AC 24)
Proof: `go -C api test ./internal/adapters/in/http -run '^TestDeleteSession/no_session$'`

**C31** - After logout, `GET /api/users/me` with the old cookie answers `401 unauthenticated` (AC 25)
Proof: `go -C api test ./internal/adapters/in/http -run '^TestDeleteSession/old_cookie_rejected$'`

### S5 - Secrets stay out of telemetry · ~1 file · ~15 KB · ~4k

**C32** - Creating an account, logging in with the right and a wrong password, calling `GET /api/users/me` and logging out, each with a known password and the session token, leave neither string in the log buffer nor in any span attribute or event (AC 26; "Pronto quando")
Proof: `go -C api test ./internal/adapters/in/http -run '^TestSecretsNotInTelemetry$'`

### S6 - Screens T-01, T-02 and the logged-in layout · ~14 files · ~70 KB · ~18k

**C33** - `@testing-library/svelte` and `jsdom` are dev dependencies of `web`, and a screen test renders a `+page.svelte` with the API client's `fetch` stubbed (door 9)
Proof: `npm --prefix web test -- 'src/routes/(public)/criar-conta/page.test.ts' -t 'renders the form'`

**C34** - T-01 on `201` goes to `/` (AC 27)
Proof: `npm --prefix web test -- 'src/routes/(public)/criar-conta/page.test.ts' -t 'goes to T-05 when created'`

**C35** - T-01 maps each field error to its copy: `email` -> "Informe um e-mail válido.", `too_short` -> "A senha precisa ter pelo menos 8 caracteres.", `too_long` -> "A senha pode ter até 128 caracteres.", `required` -> "Preencha este campo.", each under its own field (AC 28)
Proof: `npm --prefix web test -- 'src/routes/(public)/criar-conta/page.test.ts' -t 'shows each field error under its field'`

**C36** - T-01 on `409 email_taken` shows "Este e-mail já está em uso." and a "Recuperar senha" link with `href="/esqueci-a-senha"` (AC 29)
Proof: `npm --prefix web test -- 'src/routes/(public)/criar-conta/page.test.ts' -t 'offers password recovery when the email is taken'`

**C37** - T-01 and T-02 disable the submit button while the request is pending and enable it after the answer (AC 30)
Proof: `npm --prefix web test -- 'src/routes/(public)/criar-conta/page.test.ts' -t 'disables the button while pending'`
Proof: `npm --prefix web test -- 'src/routes/(public)/entrar/page.test.ts' -t 'disables the button while pending'`

**C38** - T-02 on `401 invalid_credentials` shows "E-mail ou senha inválidos." and on `429 too_many_attempts` shows "Muitas tentativas. Tente de novo em 15 minutos." (AC 31, AC 32)
Proof: `npm --prefix web test -- 'src/routes/(public)/entrar/page.test.ts' -t 'shows invalid credentials'`
Proof: `npm --prefix web test -- 'src/routes/(public)/entrar/page.test.ts' -t 'shows too many attempts'`

**C39** - After an error, T-01 keeps both fields and T-02 keeps the email and clears the password (AC 40)
Proof: `npm --prefix web test -- 'src/routes/(public)/criar-conta/page.test.ts' -t 'keeps the fields after an error'`
Proof: `npm --prefix web test -- 'src/routes/(public)/entrar/page.test.ts' -t 'keeps the email and clears the password after an error'`

**C40** - The return-to rule, table-driven: `/disciplinas/1?x=2` -> itself; `/` -> `/`; absent, empty, `//evil.com`, `https://evil.com`, `evil` and `/\evil.com` -> `/`; T-02 on `201` navigates to the rule's result for its `next` (AC 33, door 8)
Proof: `npm --prefix web test -- src/lib/auth/next.test.ts -t 'accepts only same-app paths'`
Proof: `npm --prefix web test -- 'src/routes/(public)/entrar/page.test.ts' -t 'goes to next after login'`

**C41** - The logged-in layout on `401` from `GET /api/users/me` goes to `/entrar?next=<encoded path and query>` and renders no child screen (AC 34)
Proof: `npm --prefix web test -- 'src/routes/(app)/layout.test.ts' -t 'sends to login when unauthenticated'`

**C42** - Any API call through the shared client answering `401` with `code: unauthenticated`, from a path outside `/entrar` and `/criar-conta`, goes to `/entrar?next=<current path and query>`; a `401 invalid_credentials` does not redirect (AC 35)
Proof: `npm --prefix web test -- src/lib/api/client.test.ts -t 'redirects to login on unauthenticated'`

**C43** - The layout on `500` or a network failure of `GET /api/users/me` shows "Não foi possível carregar. Tente de novo." and a "Tentar de novo" button whose click calls `GET /api/users/me` again (AC 36)
Proof: `npm --prefix web test -- 'src/routes/(app)/layout.test.ts' -t 'retries after a load failure'`

**C44** - The layout with a valid session shows the product name as a link to `/` and a "Sair" action; "Sair" calls `DELETE /api/sessions/current` and then loads `/entrar` with a full page load (`location.assign`), not a client navigation (AC 37, AC 38)
Proof: `npm --prefix web test -- 'src/routes/(app)/layout.test.ts' -t 'shows the header'`
Proof: `npm --prefix web test -- 'src/routes/(app)/layout.test.ts' -t 'logs out with a full page load'`

**C45** - T-05 shows the heading "Disciplinas" and no list (AC 39)
Proof: `npm --prefix web test -- 'src/routes/(app)/page.test.ts' -t 'shows the subjects heading'`

## Coverage

| Set (size) | Member -> proof | Unproven |
| --- | --- | --- |
| `POST /api/users` statuses (5) | 201 C2 · 400 C11 · 403 C27 · 409 C7 · 422 C10 | - |
| `POST /api/sessions` statuses (6) | 201 C13 · 400 C21 · 401 C15 · 403 C27 · 422 C21 · 429 C18 | - |
| `DELETE /api/sessions/current` statuses (2) | 204 C29 · 403 C27 | - |
| `GET /api/users/me` statuses (2) | 200 C24 · 401 C23 | - |
| every other non-public route: `401` added (1) | C25, table-driven over every operation of the contract | - |
| Landing doors (9) | 1 C1 · 2 C28 · 3 C2 · 4 C24 · 5 C25 · 6 C27 · 7 C6 · 8 C40 · 9 C33 | - |
| Relations entities and constraints (6) | `users` C1 · `sessions` C1 · `login_attempts` C1 · `users.email` unique C12 · `sessions.token_hash` unique C1 · cascade on `sessions.user_id` C1 | - |
| `email` field codes (3) | `required` C8 · `invalid_format` C8 · `too_long` C8 | - |
| `password` field codes (3) | `required` C9 · `too_short` C9 · `too_long` C9 | - |
| password bound (4 edges) | 7 C9 · 8 C9 · 128 C9 · 129 C9 | - |
| email bound (2 edges) | 254 C8 · 255 C8 | - |
| login decision table (6) | under limit, right C17 · at limit C17 · old failure leaves window C17 · blocked, right C17 · blocked, no account C17 · no account, verifier runs C16 | - |
| session lookup table (5) | no token C22 · unknown hash C22 · expired C22 · stale over 1 h C22 · fresh C22 | - |
| cookie attributes (6) | `HttpOnly` C2 · `SameSite=Lax` C2 · `Path=/api` C2 · `Max-Age` C2 · `Secure` on C2 · `Secure` off C3 | - |
| cross-origin cases (5) | cross-site `Sec-Fetch-Site` C27 · foreign `Origin` C27 · same `Origin` C27 · no header C27 · cross-site `GET` C27 | - |
| return-to inputs (8) | C40, table-driven over all 8 | - |
| T-01 states (4) | loading C37 · field error C35 · `409` C36 · success C34 | - |
| T-02 states (5) | loading C37 · `401` C38 · `429` C38 · success C40 · fields kept C39 | - |
| logged-in layout states (3) | `401` C41 · failure C43 · loaded C44 | - |
| startup config: `API_INSECURE_COOKIE` and the account use cases (1 shared assembly) | `NewPublicHandler`, called by `cmd/api` and by the test harness, C2 and C3 | - |

- Claims naming a status code, route or response shape: C2, C7, C10, C11, C13, C15, C18, C21, C23, C24, C25, C27, C29, C30, C31 - each has a proof that crosses the HTTP boundary
- The layout's loading state renders nothing until `GET /api/users/me` answers - placement, per the plan's Observable, with no check of its own
- Decision tables (C8, C9, C17, C22, C40) are proven at their own layer and also crossed once at the boundary (C10, C18, C23, C41)

## Test policy

ADR-0017 says which level tests what (unit for pure rules, integration against real services,
the API over HTTP) but not how much of a decision table a proof must assert, and nothing for
screens beyond "Vitest for logic that does not depend on the API". These rows are the bar this
build runs under.

| Code | Required proofs | Coverage expectation |
| --- | --- | --- |
| Decides, pure (`domain/user`: email and password rules; `adapters/out/argon2`: hash format; `web/src/lib/auth`: return-to rule) | one unit test at its own layer | one asserted case per row and per bound edge |
| Decides, against the database (`app/account`: login limit, session lookup) | one integration test against PostgreSQL 18 **and** one crossing the HTTP boundary | one asserted case per row of the table at the use case; the boundary proves the status and headers once per outcome |
| Entry point that decides nothing (HTTP handlers of the four routes) | one at the boundary | accepted input, each rejected input, each error path |
| Screen | one Vitest + `jsdom` test per screen | one asserted case per state in `docs/wireframes.md` |

Evidence:

- `domain/user` email rule: 4 outcomes over 5 malformed shapes and 2 bounds -> decides
- `domain/user` password rule: 4 outcomes over 4 edges -> decides
- `app/account` login: limit check, account present or not, password right or not, 6 rows -> decides, reached across a boundary
- `app/account` authentication: 5 rows -> decides, reached across a boundary
- closest analogue in the repo: `api/internal/adapters/in/http/limit.go` (the per-IP limiter, proven table-driven at its own package and once at the boundary in `public_test.go`)

Cost: 5 table-driven tests at their own layer and 5 screen test files. Without these rows, the
login limit and the session lookup would be proven only by the boundary path that happens to
reach them.

## Swept

- validation: C8, C9, C10, C21 - formats and bounds of both fields, and the malformed body (C11)
- failure modes: C10, C12 - nothing is written on a rejected sign-up, and the unique index decides the race inside one transaction; C43 for the front-end's load failure
- idempotency: C30 - logout is the same answer with or without a session; sign-up and login are not idempotent by design (a retry of a lost `201` gets `409` or a second session, both safe)
- authorization: C25, C26, C27 - the contract decides who needs a session, and cross-origin writes are refused
- concurrency: C12 - two sign-ups race to one user; racing wrong logins may pass the limit by the race width (plan Assumptions); concurrent `last_used_at` writes set the same value
- data lifecycle: C22 - an expired session is deleted when presented; C14 - attempts cleared on success; periodic cleanup is item 0015, account deletion item 0008
- dependency failure: n/a - the only dependency is PostgreSQL, whose failure is the `500` path every route already has (item 0003), and `/readyz` reports it
- state transitions: C22, C29 - a session goes from active to touched to deleted by expiry or logout, and a deleted one is never accepted again (C31)
- observability: C32 - secrets never in logs or spans; every request already has its span with route and status (item 0002), which counts `401` and `429` per route

## Handoff

- S1 = 30k, enters the contract, domain, app, adapters and migrations; S2 = 40k total; S3 = 55k; S4 = 61k; S5 = 65k; S6 enters `web` at 83k total, under the 150k budget - one builder
- Mechanism: one builder (fits the budget)
- Closed: C1 to C32 (API, slices S1 to S5); C33 to C45 (screens, slice S6)
