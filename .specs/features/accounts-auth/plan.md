# 0006 Create account, login and logout

## Problem

Nobody can use the product. The foundation (items 0001 to 0005) serves one public route,
`POST /api/client_errors`, and the front-end is a page with the product name. There is no
student, so there is nothing to own a subject, a PDF or a quiz: items 0007 to 0023 all start with
"the student is logged in", and each one would otherwise invent who the caller is. Whatever this
item settles about how a request is authenticated - which routes are public, what a missing
session answers, where the guard sits - is copied by every route after it, so a route forgotten
by the guard is a route open to anyone.

Evidence: `docs/backlog/0006-criar-conta-login-e-logout.md` places it right after the foundation
and before every product item; ADR-0006 already decided server-side sessions, Argon2id and the
login attempt limit. This is construction, not pain: there is no usage to measure.

When this ships, a student creates an account with email and password and is logged in, logs in
again later, logs out, and every screen behind the login sends them to the login screen and back
to where they were going. Every API route not marked public answers `401 unauthenticated`
without a valid login session.

## Flow

Reuses the generated strict router and Problem Details (item 0003), the `UnitOfWork` and the
constraint translation (item 0004), the redaction of `password` and `session_id` (item 0002), and
Go's own cross-origin protection instead of a hand-written `Origin` check.

1. any `/api` request -> `http` adapter (exists): the cross-origin guard (door 6) refuses a
   `POST`, `PATCH` or `DELETE` from another origin with `403`
2. -> the authentication middleware (door 5): an operation the contract marks `security: []`
   passes untouched; any other reads the cookie (door 3), looks the session up by the SHA-256 of
   its token through the `account` use cases, refuses with `401 unauthenticated` or puts the
   `user_id` in the context; touches `last_used_at` when it is over an hour old
3. `POST /api/users` -> `account` use case (new capability in `app/`, per ADR-0021) - validates
   with `domain/user` (new aggregate package), hashes through the `Passwords` port with
   `adapters/out/argon2` (door 7; an adapter, because `domain/` and `app/` import only the
   standard library) outside the transaction, then in one `UnitOfWork.Do` inserts `users` and `sessions` (door 1); a violation
   of the unique email becomes `email_taken` through `postgres.Constraints` (exists)
4. `POST /api/sessions` -> `account` - counts `login_attempts` of the email in the last 15
   minutes, verifies the password (against a fixed hash when there is no account), then either
   records a failure or, in one `UnitOfWork.Do`, inserts `sessions` and deletes the email's
   `login_attempts`
5. `DELETE /api/sessions/current` -> `account` - deletes the session of the cookie, if any
6. out: `User` JSON and `Set-Cookie` (door 3) -> the front-end: the `(app)` layout calls
   `GET /api/users/me`; a `401` from it or from any later call sends the browser to
   `/entrar?next=<path>` (door 8)

## Impact

| Front | What changes |
| --- | --- |
| domain | new term in code: `User` (glossary **Aluno** / **Conta**, `user`) - the first aggregate, `domain/user`, owning `users`, `sessions`, `login_attempts` (ADR-0021 rule 1) |
| domain | new term in code: `Session` (glossary **Sessão de login**, `session`) - never "session" alone in prose, which the glossary forbids; `Quiz` stays the word for a quiz session |
| stored data | nothing to migrate - the three tables are new and empty |
| `openapi.yaml` | gains a cookie security scheme applied globally, so every operation is authenticated unless it says `security: []`; `POST /api/client_errors` already says it and stays public; gains `ErrorCode` `cross_origin_request` and `FieldErrorCode` `too_short` (door 2); `docs/api-map.md` error table follows |
| `api/internal/adapters/out/postgres` | `Constraints` gains its first entry, the unique email; `sqlc` gets its first queries, which brings `make generate` and the drift check the `sqlc.yaml` comment promises for this item |
| `api/.golangci.yml` | the `app` depguard rule stops applying to `_test.go` files, because ADR-0021 rule 3 tests use cases against the real PostgreSQL adapter (changed during the build) |
| `api/internal/config` and `.env.example` | gain `API_INSECURE_COOKIE` (door 3); DEV sets it to `true` |
| `docs/data-model.md` | nothing - `users`, `sessions` and `login_attempts` are already in the ERD and the dictionary and are built as written |
| `web/src/routes` | the root page moves into `(app)/` as T-05; `(public)/entrar` and `(public)/criar-conta` are created; the client-error capture stays in the root layout |
| `web/src/lib/api/client.ts` | gains the `401` handling: an `unauthenticated` response outside the public screens sends the browser to the login |

## Relations

```mermaid
erDiagram
    users ||--o{ sessions : "has, cascade on delete"
    users ||..o{ login_attempts : "same email, no foreign key"
```

One-way constraints: `users.email` unique, stored trimmed and lowercased (door 1);
`sessions.token_hash` unique (door 1); `sessions.user_id` references `users` with
`ON DELETE CASCADE` (door 1); `login_attempts` has no foreign key, because the email may have no
account (RNF-19). No columns and no types here - they are in `docs/data-model.md`.

## Surface

Only routes this adds or whose signature changes. All four keep the shapes of
`docs/api-map.md#contas`.

| Route | In | Out | Status |
| --- | --- | --- | --- |
| `POST /api/users` (public) | `email`, `password` | `User` (`id`, `email`) · `Set-Cookie` | `201`, `400`, `403`, `409`, `422` |
| `POST /api/sessions` (public) | `email`, `password` | `User` · `Set-Cookie` | `201`, `400`, `401`, `403`, `422`, `429` |
| `DELETE /api/sessions/current` (public) | the cookie, if any | no body · `Set-Cookie` clearing it | `204`, `403` |
| `GET /api/users/me` | the cookie | `User` | `200`, `401` |
| every other non-public route, now and later | the cookie | as its own contract | `401` added |

`DELETE /api/sessions/current` is public in the contract so it can answer `204` without a valid
session (api-map); it still reads the cookie when there is one.

## Landing

| One-way door | Literal shape | Alternative rejected |
| --- | --- | --- |
| 1. Migration `00003_accounts.sql` | the three tables of `docs/data-model.md` exactly; constraints named `users_email_key` and `sessions_token_hash_key`; index on `sessions (user_id)`, on `sessions (last_used_at)` and on `login_attempts (email, attempted_at)` | a `citext` email column - the dictionary already fixes `text` normalised by the API, and `citext` would be a second extension for one column |
| 2. Contract codes | `ErrorCode` gains `cross_origin_request` (`403`, "Cross-origin request refused"); `FieldErrorCode` gains `too_short` | reusing `invalid_format` for a short password - the front-end could not tell "8 characters" from a malformed email without reading `field` |
| 3. The login session cookie | `session=<43-char base64url of 32 random bytes>; Path=/api; HttpOnly; SameSite=Lax; Max-Age=2592000`, plus `Secure` unless `API_INSECURE_COOKIE=true`; cleared with the same name and path and `Max-Age=0`; the database stores only `sha256(token)` in `sessions.token_hash` | `Secure` decided by an environment name (`APP_ENV=production`) - the project has no environment variable and an opt-out is fail-safe: a production that forgets it still sends `Secure` |
| 4. User response | `User` = `{ id: uuid, email: string }`, both required, returned by `201` of both public `POST`s and by `GET /api/users/me` | returning `created_at` too - no screen shows it, and a field in a response is a field nobody can remove |
| 5. Authentication is decided by the contract | the strict router's per-operation security requirement: `security: []` makes an operation public; every other operation runs only with a session, and the handler receives the `user_id` from the context | a per-handler "require login" call - a handler that forgets it is a route open to anyone, and items 0007 to 0023 add about thirty of them |
| 6. Cross-origin guard | `net/http.CrossOriginProtection` (Go 1.25+, the module is on 1.27) on the public handler, its deny handler writing the Problem `cross_origin_request`; requests with neither `Sec-Fetch-Site` nor `Origin` pass | a hand-written `Origin` versus `Host` comparison - it re-implements the standard library and misses `Sec-Fetch-Site` |
| 7. Password hashing dependency | `golang.org/x/crypto/argon2` (already an indirect dependency, becomes direct), Argon2id `m=19456, t=2, p=1`, 16-byte salt, 32-byte key, stored as `$argon2id$v=19$m=19456,t=2,p=1$<salt>$<hash>` in unpadded base64 (data-model) | a third-party PHC wrapper - one more dependency for forty lines of encoding |
| 8. Return-to after login | `/entrar?next=<path and query>`; `next` is honoured only when it starts with `/` and not `//`, otherwise the student lands on `/` | keeping the target in `sessionStorage` - it is lost when the link is opened in another tab, and a query parameter shows in the address bar what will happen |

| 9. Screen test tooling (added while writing the checks) | `@testing-library/svelte` and `jsdom` as `web` dev dependencies; a screen test is `<route>/page.test.ts` beside the `+page.svelte`, rendered in `jsdom` with the API client's `fetch` stubbed | Playwright end to end - a browser download in CI and a running API for every screen state, where the states come from the response alone |

- Nothing else in this change is hard to reverse

## Criteria

### S1: Create account (P1)

A visitor creates an account and is logged in (US-01).

**Acceptance Criteria**

1. WHEN `POST /api/users` receives an email with no account and a password of 8 to 128 characters THEN the system SHALL create the user and a login session and answer `201` with `{ id, email }` and the session cookie (door 3)
2. The system SHALL store the email trimmed of surrounding spaces and in lowercase, and answer that stored form in `User.email`
3. The system SHALL store the password only as an Argon2id hash in the format of door 7, never in clear
4. IF the email, after trimming and lowercasing, already has an account THEN the system SHALL answer `409 email_taken` and create nothing
5. IF the email is missing, has no single `@` with a non-empty local part and a domain containing a `.`, contains a space, or is longer than 254 characters THEN the system SHALL answer `422 validation_failed` with `errors` `[{ field: "email", code }]` (`required`, `invalid_format` or `too_long`) and create nothing
6. IF the password is missing, shorter than 8 or longer than 128 characters, counted as Unicode code points THEN the system SHALL answer `422 validation_failed` with `errors` `[{ field: "password", code }]` (`required`, `too_short` or `too_long`) and create nothing
7. IF two `POST /api/users` with the same email arrive at the same time THEN the system SHALL answer `201` to exactly one and `409 email_taken` to the other, leaving one user and one session

**Independent test:** with an empty database, create an account through the API, then call `GET /api/users/me` with the returned cookie and get the same user.

### S2: Login (P1)

A student with an account logs in, within the attempt limit (US-02, RNF-19).

**Acceptance Criteria**

8. WHEN `POST /api/sessions` receives the email and the correct password of an account with fewer than 5 failures in the last 15 minutes THEN the system SHALL create a new login session and answer `201` with `{ id, email }` and the session cookie
9. WHEN a login succeeds THEN the system SHALL delete every `login_attempts` row of that email
10. IF the email has no account or the password is wrong THEN the system SHALL answer `401 invalid_credentials` with the same `type`, `title`, `status`, `code` and `detail` in both cases, and record one failure for the email
11. IF the email has no account THEN the system SHALL still run one Argon2id verification, against a fixed hash, before answering
12. WHILE the email has 5 or more failures recorded in the last 15 minutes the system SHALL answer `429 too_many_attempts` without verifying the password, whether the account exists or not and whether the password is right
13. WHEN the system answers `429 too_many_attempts` THEN it SHALL send `Retry-After` with the whole seconds, rounded up, until fewer than 5 failures of the email remain within 15 minutes, and record no failure
14. The system SHALL match the email of a login the same way it is stored (criterion 2), so `" Ana@X.com "` logs into the account of `ana@x.com` and counts against the same limit
15. IF the login body is missing `email` or `password` THEN the system SHALL answer `422 validation_failed` with the `required` field errors and record no failure

**Independent test:** create an account, log in with the right password (`201`), fail five times (`401` each), then get `429` with `Retry-After` even with the right password.

### S3: Authenticated request (P1)

Every route not marked public requires a valid login session (RF-05, RNF-22, ADR-0006).

**Acceptance Criteria**

16. IF a request to an operation without `security: []` carries no session cookie, or a cookie whose hash matches no session THEN the system SHALL answer `401 unauthenticated`
17. IF the session of the cookie was last used more than 30 days ago THEN the system SHALL answer `401 unauthenticated` and delete that session
18. WHEN an authenticated request uses a session last used more than 1 hour ago THEN the system SHALL set its `last_used_at` to the current time and send the session cookie again with `Max-Age=2592000`
19. WHILE the session of an authenticated request was last used 1 hour ago or less the system SHALL not write to `sessions`
20. WHEN `GET /api/users/me` is called with a valid session THEN the system SHALL answer `200` with the `{ id, email }` of the session's user
21. IF a `POST`, `PATCH` or `DELETE` to any `/api` route arrives from another origin THEN the system SHALL answer `403 cross_origin_request` without running the operation, public routes included
22. The system SHALL accept, on every operation without `security: []` in `openapi.yaml`, only requests with a valid session - checked by a test that walks the contract's operations, so a route added later is covered without editing the test

**Independent test:** call `GET /api/users/me` without a cookie (`401`), with a forged cookie (`401`), with a fresh one (`200`); age the session past 30 days in the database and get `401` with the row gone.

### S4: Logout (P1)

A student ends their login session (US-03, RF-04).

**Acceptance Criteria**

23. WHEN `DELETE /api/sessions/current` is called with a valid session THEN the system SHALL delete that session only, answer `204` and clear the cookie (door 3)
24. IF `DELETE /api/sessions/current` is called with no cookie or with a cookie of no session THEN the system SHALL answer `204` and clear the cookie
25. WHEN a session has been deleted by logout THEN a request with its cookie SHALL answer `401 unauthenticated`

**Independent test:** log in twice (two sessions), log out with the first cookie, then `GET /api/users/me` gives `401` with the first and `200` with the second.

### S5: Secrets stay out of telemetry (P1)

The password and the session token never leave the process (RNF-16, ADR-0015).

**Acceptance Criteria**

26. The system SHALL write neither the password nor the session cookie token in any log record or span attribute produced while creating an account, logging in with right and wrong passwords, calling an authenticated route and logging out

**Independent test:** run those five requests with known secrets through the instrumented handler with in-memory logs and spans, and search the output for both strings.

### S6: Screens T-01, T-02 and the logged-in layout (P1)

The student does all of the above through the screens (US-01 to US-03, RF-05).

**Acceptance Criteria**

27. WHEN T-01 (`/criar-conta`) submits and the API answers `201` THEN the front-end SHALL show T-05 (`/`)
28. IF T-01 receives `422` THEN the front-end SHALL show each field error under its field: "Informe um e-mail válido." for `email`, "A senha precisa ter pelo menos 8 caracteres." for `too_short`, "A senha pode ter até 128 caracteres." for `too_long`, "Preencha este campo." for `required`
29. IF T-01 receives `409 email_taken` THEN the front-end SHALL show "Este e-mail já está em uso." with a "Recuperar senha" link to `/esqueci-a-senha`
30. WHILE T-01 or T-02 waits for the API the front-end SHALL keep its submit button disabled
31. IF T-02 (`/entrar`) receives `401 invalid_credentials` THEN the front-end SHALL show "E-mail ou senha inválidos."
32. IF T-02 receives `429 too_many_attempts` THEN the front-end SHALL show "Muitas tentativas. Tente de novo em 15 minutos."
33. WHEN T-02 logs in THEN the front-end SHALL show the path in `next` when it starts with `/` and not `//`, and T-05 otherwise (door 8)
34. WHEN a logged-in screen opens and `GET /api/users/me` answers `401` THEN the front-end SHALL go to `/entrar?next=<the path and query that was opened>`
35. WHEN any API call made from a logged-in screen answers `401 unauthenticated` THEN the front-end SHALL go to `/entrar?next=<the current path and query>`
36. IF `GET /api/users/me` fails with `500` or a network error THEN the logged-in layout SHALL show "Não foi possível carregar. Tente de novo." with a "Tentar de novo" button that repeats the call
37. WHILE a logged-in screen is shown the front-end SHALL show the header with the product name linking to T-05 and a "Sair" action
38. WHEN "Sair" is chosen THEN the front-end SHALL call `DELETE /api/sessions/current` and load `/entrar` as a new page, so going back in the browser reopens a logged-in screen that calls `GET /api/users/me` again and gets `401`
39. WHEN T-05 opens with a valid session THEN the front-end SHALL show the title "Disciplinas" and no list yet (item 0009)
40. IF a field error, a `401`, a `429` or a `409` is shown on T-01 or T-02 THEN the front-end SHALL keep the typed email and clear nothing but the password on T-02

**Independent test:** in the DEV environment, create an account in the browser, land on T-05, choose "Sair", press back and land on T-02; open `/` logged out, log in, and land back on `/`.

## Out of scope

| Excluded | Why |
| --- | --- |
| Recover and reset password (T-03, T-04) | item 0007; T-01 and T-02 link to `/esqueci-a-senha`, which answers the SPA's not-found until then |
| "Conta" in the header menu, T-13, deleting the account | item 0008, which also adds `sessions` and `login_attempts` to the cascade test |
| Periodic cleanup of expired sessions and old login attempts | item 0015; until then an expired session is deleted when it is presented (criterion 17) and old attempts stop counting by their date |
| Email verification | RF-01 says the account is used without it |
| Logging out of all devices | no story asks; RF-07 (password reset) does it in 0007 |
| The subject list on T-05 | item 0009 |

## Assumptions

| Assumption | Chosen default | Rationale | Confirmed? |
| --- | --- | --- | --- |
| A logged-in student opens `/entrar` or `/criar-conta` | the form is shown; logging in again creates a second session | no story asks for a redirect, and a second session is harmless | n |
| A blocked email's `Retry-After` | sliding window: seconds until the oldest of the last five failures is 15 minutes old | the sequence diagram counts failures in the last 15 minutes and records none while blocked; the screen text stays "15 minutos" (US-02) | n |
| Several wrong logins racing past the count | each is verified and recorded, so the count can pass 5 before the block starts | the limit throttles guessing; a lock per email would serialise logins for a margin of one or two attempts | n |
| What counts as a valid email | criterion 5's rule, not full RFC 5322 | the mailer of item 0007 is the real test of an address; the rule only catches typos | n |
| Maximum password length | 128 code points | bounds the Argon2id input and allows passphrases (OWASP: at least 64) | n |
| Sliding cookie expiry | the cookie is re-sent with 30 days whenever `last_used_at` is touched | keeps the browser cookie alive as long as the server session (RNF-22) | n |

| Login survives closing the browser | yes: persistent cookie, `Max-Age` 30 days (door 3) | same span RNF-22 gives the server session | y |

**Open questions:** none - all resolved or logged above.

## Observable

| Surface | Decision | Landing |
| --- | --- | --- |
| screen T-01 | empty state | n/a - a form has no data to be empty of |
| screen T-01 | loading state | AC 30 |
| screen T-01 | error state | AC 28, AC 29, AC 40 |
| screen T-01 | unauthorised state | n/a - public screen |
| screen T-02 | loading state | AC 30 |
| screen T-02 | error state | AC 31, AC 32, AC 40 |
| screen T-02 | empty and unauthorised states | n/a - public form |
| screen T-02 | what happens after success | AC 33 |
| logged-in layout | loading state | existing - the layout renders nothing until `GET /api/users/me` answers; placement |
| logged-in layout | error state | AC 36 |
| logged-in layout | unauthorised state | AC 34, AC 35 |
| screen T-05 | empty state | AC 39 - the list and its empty state arrive with 0009 |
| header "Sair" | destructive action confirms | n/a - logout loses nothing and is undone by logging in; the wireframe has no confirmation |
| API `POST /api/users` | error shape and codes | AC 4, AC 5, AC 6, AC 21 |
| API `POST /api/sessions` | error shape and codes | AC 10, AC 12, AC 13, AC 15, AC 21 |
| API `DELETE /api/sessions/current` | error shape and codes | AC 24, AC 21 |
| API `GET /api/users/me` | error shape and codes | AC 16, AC 17 |
| all four routes | who may call | AC 16, AC 21, AC 22 |
| `POST /api/sessions` | rate limit | AC 12, AC 13 |
| `POST /api/users` | rate limit | n/a - no limit in this item: the per-IP limiter of item 0003 covers only `POST /api/client_errors`, and sign-up reveals nothing RF-02 does not already reveal; a limit waits for the hosting decision (0025), which settles which client IP can be trusted (corrected during the build) |
| all four routes | versioning | n/a - the API has one consumer, the product's own front-end (ADR-0002) |
| all four routes | response shape | door 4 |

## Sources

- `docs/backlog/0006-criar-conta-login-e-logout.md` - the item and its "Pronto quando"
- ADR-0006, `docs/sequence-diagrams.md#contas`, `docs/api-map.md#contas`, `docs/data-model.md` - the shape of sessions, routes and tables
- `docs/wireframes.md` (T-01, T-02) and `docs/user-stories.md` (US-01 to US-03) - screens and acceptance criteria
