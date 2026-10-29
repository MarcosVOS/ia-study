# 0008 Delete account checks

Profile: standard
Plan: `.specs/features/delete-account/plan.md`

36 checks in 2 slices · 4 one-way doors · 0 open, of which 0 block

Profile `standard`, the project's declared floor (`CLAUDE.md`). The binding visual source for
T-13 and M-08 is the drawings in `docs/wireframes.md` and the design system already in
`web/src/lib/styles/app.css`, not Figma (user decision, 2026-10-29), so the per-screen comparison
of `ui` does not run and no Figma frame is cited.

Proof conventions: as in 0006 and 0007. Go proofs from the repository root, against PostgreSQL 18
from Testcontainers wherever they touch the database (`testsupport.Postgres`), which is every
proof of S1 - there is nothing pure in this feature, because the cascade is the database's
behaviour (ADR-0017). The HTTP tests use the 0006 harness (`newAccountHarness`). Front-end proofs
run with Node.js 24 (`source ~/.nvm/nvm.sh && nvm use 24`), Vitest selected by file and test name.
The DEV proofs are functions of `tests/dev/dev_env_test.sh`, run as
`tests/dev/dev_env_test.sh <name>`. Concurrency checks start their requests from goroutines
released by one closed channel, never by sleeping.

## Checks

### S1 - Delete the account through the API · ~12 files · ~149 KB · ~37k

**C1** - `openapi.yaml` declares `POST /users/me/deletion` with `operationId` `deleteOwnAccount`, no `security: []` override, a required body of exactly `{ password }`, and exactly the statuses `204`, `400`, `401`, `403`, `422`; the `204` declares the `Set-Cookie` header; `POST /users/me/deletion` is absent from the list of public operations (door 1, Surface)
Proof: `go -C api test ./internal/adapters/in/http -run '^TestPublicOperations$'`

**C2** - The Go server and the TypeScript types regenerated from the changed `openapi.yaml` match what is committed (door 1)
Proof: `tests/dev/dev_env_test.sh generated_code_up_to_date`

**C3** - `POST /api/users/me/deletion` with the account's own password answers `204` with an empty body and one `Set-Cookie` of `session=` with `Max-Age=0`, `Path=/api` and `HttpOnly`, the same value `DELETE /api/sessions/current` clears with (AC 1, door 1)
Proof: `go -C api test ./internal/adapters/in/http -run '^TestDeleteAccount/deleted$'`

**C4** - After a deletion through the route, `count(*)` filtered by the student is 0 in `users`, in every table that reaches `users` through a chain of foreign keys walked recursively over `information_schema.referential_constraints` (today `sessions` and `password_resets`), and in `login_attempts` for the student's email; the walk is asserted to have found at least 2 tables, every table it finds is required to have been filled by the fixture, and the row of a second student created in the same test is still there (AC 2, door 2, door 3)
Proof: `go -C api test ./internal/adapters/in/http -run '^TestAccountDeletionLeavesNoRow$'`

**C5** - After a deletion, `GET /api/users/me` with each of the two cookies the student held - the one that sent the deletion and one from a second login - answers `401 unauthenticated` (AC 3)
Proof: `go -C api test ./internal/adapters/in/http -run '^TestDeleteAccount/sessions_gone$'`

**C6** - After a deletion, `POST /api/users` with the same email and a valid password answers `201`, and the new account's id differs from the deleted one (AC 4)
Proof: `go -C api test ./internal/adapters/in/http -run '^TestDeleteAccount/email_free$'`

**C7** - After a deletion, `POST /api/sessions` with the deleted email and its password answers `401 invalid_credentials` (AC 5)
Proof: `go -C api test ./internal/adapters/in/http -run '^TestDeleteAccount/login_refused$'`

**C8** - A deletion with a password that is not the account's answers `422` with `code` `validation_failed` and `errors` exactly `[{ field: "password", code: "invalid_password" }]`, leaves `count(*)` of `users`, `sessions` and `password_resets` unchanged, and the same cookie then answers `200` on `GET /api/users/me` (AC 6, door 1)
Proof: `go -C api test ./internal/adapters/in/http -run '^TestDeleteAccount/wrong_password$'`

**C9** - A deletion whose body is `{}` and one whose body is `{"password":""}` both answer `422` with `errors` exactly `[{ field: "password", code: "required" }]` and delete no row (AC 7)
Proof: `go -C api test ./internal/adapters/in/http -run '^TestDeleteAccount/password_required$'`

**C10** - `POST /api/users/me/deletion` with no cookie, and with a cookie that matches no session, answers `401 unauthenticated`; the contract-driven test that walks every operation of the embedded contract classifies it as needing a session (AC 8)
Proof: `go -C api test ./internal/adapters/in/http -run '^TestContractSecurity$'`
Proof: `go -C api test ./internal/adapters/in/http -run '^TestDeleteAccount/unauthenticated$'`

**C11** - `POST /api/users/me/deletion` with `Sec-Fetch-Site: cross-site`, and with a foreign `Origin`, answers `403 cross_origin_request` and deletes no row, before the password is verified (AC 8, Surface `403`)
Proof: `go -C api test ./internal/adapters/in/http -run '^TestCrossOrigin$'`

**C12** - A deletion whose body is not valid JSON answers `400 malformed_request` and deletes no row (AC 11, Surface `400`)
Proof: `go -C api test ./internal/adapters/in/http -run '^TestDeleteAccount/malformed$'`

**C13** - A deletion with a wrong password adds no `login_attempts` row, and a deletion with the right password adds none either (AC 9)
Proof: `go -C api test ./internal/app/account -run '^TestDeleteAccount/records_no_attempt$'`

**C14** - With 5 failed logins of the email inside the 15-minute window, so a login answers `429`, `account.DeleteAccount` with the correct password still succeeds and leaves no row of the student (AC 10)
Proof: `go -C api test ./internal/app/account -run '^TestDeleteAccount/blocked_email$'`

**C15** - `account.DeleteAccount` for a user id whose `users` row was deleted between the login and the call returns no error and deletes nothing (AC 12)
Proof: `go -C api test ./internal/app/account -run '^TestDeleteAccount/already_gone$'`

**C16** - Two `account.DeleteAccount` calls for the same account, released from goroutines by one closed channel, both return no error, and afterwards the student has no row in `users`, in any table the catalogue walk of door 3 finds, or in `login_attempts`, each of which held at least one row of the student before the deletion (AC 13; the walk replaced a hand-written list of three tables after the Verifier found the claim wider than the assertion, round 1)
Proof: `go -C api test ./internal/app/account -run '^TestDeleteAccount/concurrent$'`

**C17** - `account.DeleteAccount` verifies the password between the lookup transaction and the write transaction, with no transaction open while `Passwords.Verify` runs; a wrong password runs exactly one `UnitOfWork.Do`, the lookup, and no write, and `Verify` is called once with the account's stored hash (the `Flow` hop and the assumption on hashing outside the transaction; wording corrected with the user on 2026-10-29, because every read in this repository goes through `UnitOfWork.Do`, as `LogIn` does)
Proof: `go -C api test ./internal/app/account -run '^TestDeleteAccount/verifies_outside_the_transaction$'`

**C18** - The deletion's password, the session token it sends and the token of another session of the same student appear in no log record and in no span name, attribute or event produced by the request; the assertion fails when the log output is empty, and the student's email appears only in the masked form of `redact.Email` (observability, ADR-0015)
Proof: `go -C api test ./internal/adapters/in/http -run '^TestSecretsNotInTelemetry$'`

**C19** - `user.ErrInvalidPassword` maps to the contract's `FieldErrorCode` `invalid_password` in the `fieldCodes` table of the http adapter, `invalid_password` is a valid contract code, and `docs/api-map.md` still documents the route's `422` with that code (door 1)
Proof: `go -C api test ./internal/adapters/in/http -run '^TestErrorCodesComplete$'`

**C20** - In DEV, after `make dev`, signing up, asking for a password reset link and failing one login, `POST /api/users/me/deletion` with the right password answers `204`, the `users`, `sessions`, `password_resets` and `login_attempts` rows of that student are gone from the running PostgreSQL - counted by the student's id, captured before the deletion, never through a join on the deleted `users` row - and signing up again with the same email answers `201` (AC 1, AC 2, AC 4, RNF-23; the two child counts went through such a join until the Verifier found them vacuous, round 1)
Proof: `tests/dev/dev_env_test.sh exec_account_deletion`

### S2 - Screen T-13 and modal M-08 · ~7 files · ~102 KB · ~26k

**C21** - The header of the logged-in layout has a "Conta" link to `/conta` before the "Sair" button, in that document order (AC 14)
Proof: `npm --prefix web test -- 'src/routes/(app)/layout.test.ts' -t 'offers Conta before Sair'`

**C22** - While `GET /api/users/me` is pending, T-13 shows its loading state and renders no email; the request is sent exactly once (AC 15)
Proof: `npm --prefix web test -- 'src/routes/(app)/conta/page.test.ts' -t 'shows the loading state'`

**C23** - When `GET /api/users/me` answers `500`, and when `fetch` rejects, T-13 shows "Não foi possível carregar. Tente de novo." and a "Tentar de novo" button whose activation sends the request again and then shows the email (AC 16)
Proof: `npm --prefix web test -- 'src/routes/(app)/conta/page.test.ts' -t 'retries after a failure'`

**C24** - When `GET /api/users/me` answers `200`, T-13 shows the heading "Conta", the student's email, a "Sair" button, the heading "Excluir conta", the text "Apaga todos os seus dados. Não pode ser desfeito." and a button "Excluir conta" (AC 17)
Proof: `npm --prefix web test -- 'src/routes/(app)/conta/page.test.ts' -t 'shows the account'`

**C25** - Activating "Excluir conta" on T-13 opens a `dialog` that is modal (`open` and reached by `showModal`), holding the title "Excluir conta", the texts "Vão ser apagados: disciplinas, PDFs, questões, sessões, respostas e reportes." and "Não pode ser desfeito.", the field labelled "Digite sua senha para confirmar" of type `password` with a "Mostrar" button that switches it to `text`, and, in document order, "Cancelar" then "Excluir conta de vez"; the focus is on "Cancelar" (AC 18, door 4)
Proof: `npm --prefix web test -- 'src/routes/(app)/conta/page.test.ts' -t 'opens M-08'`

**C26** - "Excluir conta de vez" is `disabled` while the password field is empty, and stops being `disabled` once a character is typed (AC 19)
Proof: `npm --prefix web test -- 'src/routes/(app)/conta/page.test.ts' -t 'keeps the action disabled until a password is typed'`

**C27** - While the deletion request is pending, "Excluir conta de vez" is `disabled`, and a second activation sends no second request (AC 20)
Proof: `npm --prefix web test -- 'src/routes/(app)/conta/page.test.ts' -t 'disables the action while deleting'`

**C28** - "Cancelar" and the Esc key both close the dialog, leave the typed password empty when it is opened again, and send no request; T-13 still shows the email (AC 21, door 4, RF-40)
Proof: `npm --prefix web test -- 'src/routes/(app)/conta/page.test.ts' -t 'cancelling changes nothing'`

**C29** - When the deletion answers `422` with `errors` `[{ field: "password", code: "invalid_password" }]`, M-08 stays open, shows "Senha incorreta." in the element the field's `aria-describedby` points to, marks the input `aria-invalid="true"`, and does not navigate; when it answers `204`, the front-end calls `loadPage('/entrar')` and `goto` is never called (AC 22, AC 23)
Proof: `npm --prefix web test -- 'src/routes/(app)/conta/page.test.ts' -t 'shows a wrong password and then deletes'`

**C30** - The arrangement of T-13 and of M-08, read in document order by `arrangement()`, is exactly the sequence drawn in `docs/wireframes.md` for each of them; every declaration of colour, font size, font weight, radius and spacing added to `web/src/lib/styles/app.css` for the `.modal` block and to both screens is a `var(--…)` token, with no literal value (AC 24, door 4)
Proof: `npm --prefix web test -- 'src/routes/(app)/conta/page.test.ts' -t 'follows the wireframe drawings'`
Proof: `npm --prefix web test -- 'src/lib/styles/tokens.test.ts' -t 'account screens use only tokens'`
Proof: `npm --prefix web test -- 'src/lib/styles/tokens.test.ts' -t 'the modal block of the design system declares only tokens'`

**C32** - When `GET /api/users/me` answers `401` while T-13 is loading, the front-end renders neither the email nor the header's actions and calls `loadPage` with `/entrar?next=%2Fconta`, so the new route keeps the behaviour the `(app)` layout already gives every screen after login (AC 15, `Observable`: unauthorised)
Proof: `npm --prefix web test -- 'src/routes/(app)/layout.test.ts' -t 'sends to login when unauthenticated'`
Proof: `npm --prefix web test -- 'src/routes/(app)/conta/page.test.ts' -t 'renders nothing when unauthenticated'`

**C33** - T-13 and M-08 pass `npm --prefix web run lint` and `npm --prefix web run check`, and the `web-design-guidelines` review of both screens, recorded in `verification.md`, leaves no finding open; the `.modal` block adds no bordered button variant whose `:focus-visible` ring its own rule hides (AC 25; the check was missing when the checks were approved and is added here, as 0007's C44 is the same obligation)
Proof: `npm --prefix web run lint`
Proof: `npm --prefix web run check`
Proof: `npm --prefix web test -- src/lib/styles/tokens.test.ts -t 'button variants keep the focus ring'`

**C34** - When the deletion answers `500`, and when `fetch` rejects, M-08 shows a non-empty alert inside the dialog, keeps the dialog open, shows no "Senha incorreta." on the field, re-enables the action and does not navigate (the `Observable` error state of M-08 that is not the password; found uncovered by the Verifier, round 1)
Proof: `npm --prefix web test -- 'src/routes/(app)/conta/page.test.ts' -t 'shows a failure that is not the password'`

**C35** - The M-08 password field's `form` is the modal's form and that form holds exactly one `button[type="submit"]`, so it has an unambiguous default button, and `form.requestSubmit()` sends `POST /api/users/me/deletion` ("Teclado: Enter envia o formulário", `docs/wireframes.md`; found uncovered by the Verifier in round 1). **Precision gap, left open deliberately:** no proof presses a real Enter. jsdom does no implicit submission and a synthetic `KeyboardEvent` is untrusted, so what is proven is the structural precondition plus the submission path. The one clause neither settles is that implicit submission does nothing while the default button is disabled (AC 19) - a round 2 attempt to cover it with no-argument `requestSubmit()` was wrong and its test failed: that call submits with the form as submitter and ignores the default button
Proof: `npm --prefix web test -- 'src/routes/(app)/conta/page.test.ts' -t 'submits with Enter'`

**C36** - `app.css` carries a narrow-screen rule for `.modal-actions` that stacks it in a column and stretches its buttons, so both take the full width on a phone ("Tela estreita", `docs/wireframes.md`; found uncovered by the Verifier, round 1)
Proof: `npm --prefix web test -- 'src/lib/styles/tokens.test.ts' -t 'the modal actions take the full width on a narrow screen'`

**C31** - Screenshots at 1440 x 900 of all seven states the checks above name - T-13 loading, T-13 failure, T-13 ready, M-08 empty, M-08 in flight, M-08 field error, M-08 with the password shown - are captured in DEV, each a non-empty PNG and all seven different from one another, with the transient ones held by a preload script that stubs `fetch`; each shot ends by requiring a selector only its own state renders, so a picture of another screen fails the proof instead of being saved (AC 24; tightened after the Verifier found round 1 capturing the login screen seven times)
Proof: `tests/dev/dev_env_test.sh web_account_screens`

## Coverage

| Set (size) | Member -> proof | Unproven |
| --- | --- | --- |
| `POST /api/users/me/deletion` statuses (5) | `204` C3 · `400` C12 · `401` C10 · `403` C11 · `422` C8 C9 | - |
| Landing doors (4) | 1 C1 C2 C3 C8 C19 · 2 C4 · 3 C4 · 4 C25 C28 C30 | - |
| `Relations` constraints relied on (3) | `sessions.user_id` cascade C4 · `password_resets.user_id` cascade C4 · `login_attempts` without a foreign key, deleted by email C4 | - |
| tables the deletion empties (4) | `users` C4 · `sessions` C4 · `password_resets` C4 · `login_attempts` by email C4 C20 | - |
| `DeleteAccount` outcomes at the use case (5) | right password C3 C4 · wrong password C8 C13 C17 · password missing C9 · user row already gone C15 · two at once C16 | - |
| `password` field codes on this route (2) | `required` C9 · `invalid_password` C8 C19 | - |
| what a deletion must not touch (3) | another student's rows C4 · `login_attempts` of the email on a wrong password C13 · the login session on a wrong password C8 | - |
| T-13 states (4) | loading C22 · failure C23 · ready C24 · unauthorised C32 | - |
| binding interface conventions (3) | "Cancelar" left with the initial focus C25 · Enter submits C35 · narrow screen stretches the actions C36 | - |
| interface review (2) | the wireframe arrangement and the tokens C30 · `web-design-guidelines`, lint and types C33 | - |
| M-08 states (6) | empty, action disabled C26 · in flight C27 · field error C29 · failure that is not the password C34 · success C29 · cancelled C28 | - |
| screen states with a screenshot (7) | T-13 loading C31 · T-13 failure C31 · T-13 ready C31 · M-08 empty C31 · M-08 in flight C31 · M-08 field error C31 · M-08 password shown C31 | - |
| secrets this feature must not log (3) | the typed password C18 · the session token that sent the deletion C18 · another session's token of the same student C18 | - |

- Claims naming a status code, route or response shape: C1, C3, C8, C9, C10, C11, C12, C20 - each
  has a proof that crosses the HTTP boundary
- The five `DeleteAccount` outcomes are proven at the use case (C13 to C17) and crossed at the
  boundary for the three a request can reach (C3, C8, C9); `already gone` and `two at once` cannot
  be produced through the boundary, because the session is deleted with the account
- No startup-configuration set: this change adds no environment variable and no new wiring. The
  handler joins the `Options.Accounts` assembly that `cmd/api` and `newAccountHarness` already
  build, and the route is mounted by the generated router from the contract (C1)

## Test policy

ADR-0017 answers the first question for this feature - cascades are proven in a real PostgreSQL,
never a simulated one - and leaves the second open: how much of a decision's input space a proof
must assert. The rows of 0006 and 0007 were never written into the repository's guidelines, so
these are 0007's rows, unchanged, plus one for the cascade.

| Code | Required proofs | Coverage expectation |
| --- | --- | --- |
| Decides, against the database (`app/account`: the deletion) | one integration test against PostgreSQL 18 **and**, where a route reaches it, one crossing the HTTP boundary | one asserted case per outcome at the use case; the boundary proves the status and body once per outcome a request can reach |
| Entry point that decides nothing (the HTTP handler of the route) | one at the boundary | accepted input, each rejected input, each error path |
| A cascade the database performs | one integration test that fills, deletes and counts, with its table list derived from the catalogue | every table the walk finds, plus every table with no foreign key that the use case deletes by hand |
| Screen | one Vitest + `jsdom` test per screen, plus the DEV screenshots | one asserted case per state of the plan's `Observable`, one arrangement test per drawing |

Evidence:

- `app/account` `DeleteAccount`: password right or wrong, user row present or gone, two calls at
  once -> 5 outcomes, 4 branch points -> decides, reached across a boundary
- the HTTP handler: maps one domain error to a `422` and one success to `204` plus a cookie, no
  conditional of its own beyond that -> entry point
- `adapters/out/postgres` `Delete`: one `DELETE` statement forwarded, no conditional ->
  instrumentation, covered by C4 and C20
- closest analogue in the repo: `app/account` login limit and redemption (0006 C17, 0007 C19),
  proven case by case at the use case and once at the boundary
- the cascade row has no analogue: `TestConstraints` and the migration schema tests assert that a
  constraint exists, not that deleting a parent empties every descendant table

Cost: 5 subtests at the use case, 9 at the boundary, 1 catalogue-driven cascade test, 1 screen
test file and 2 DEV functions. Without the cascade row, "all the student's data is gone" would be
proven by whichever tables the author of the day remembered to count.

## Swept

- validation: C9 (`password` missing or empty), C8 (a password that is not the account's)
- failure modes: C23 (T-13 cannot load the account), C15 (the row is gone before the deletion runs)
- idempotency: C15, C16 - a repeated deletion with the cookie it cleared answers `401` (C5), and a true race answers `204` twice and leaves nothing (C16)
- authorization: C10 (no session, and the contract-driven walk), C11 (cross-origin), and only the student's own password opens it (C8); existing - the `authenticate` middleware of 0006
- concurrency: C16
- data lifecycle: C4, C20 - every row of the account leaves the database in the request, as RNF-23 requires; the student's email in the `args` of finished `river_job` rows leaves with ADR-0008's 7-day retention (plan assumption, out of scope)
- dependency failure: n/a - the deletion touches only PostgreSQL. A failure there rolls the transaction back and answers `500`, already proven by `TestUnitOfWorkErrorRollsBack`; there is no second dependency in this path
- state transitions: n/a - an account has no status column. It exists or it does not, and C4 proves the only transition
- observability: C18 (the password and the session tokens stay out of logs and spans, the email only masked)

## Handoff

- S1 = 149 KB / 4 = ~37k, in `api` and `openapi.yaml`; S2 enters `web` at ~63k in all, under the
  150k budget - **one builder**, no cut
- Files counted for S1: `openapi.yaml` 10.6 KB, `http/api.gen.go` 49.9, `http/accounts.go` 5.4,
  `http/accounts_test.go` 25.8, `app/account/account.go` 6.5, `app/account/account_test.go` 12.0,
  `app/ports.go` 3.9, `domain/user/user.go` 4.8, `postgres/users.go` 5.6,
  `postgres/queries/users.sql` 2.0, `postgres/db/users.sql.go` 8.7, `web/lib/api/schema.d.ts` 14.1
- **Boundary:** C1 to C33 closed at `feature/delete-account`, commits `5c38369`, `6538649` and the DEV commit that follows
- **Settled mid-build:** the profile stays `standard` with the wireframes as the binding visual source, not Figma (user, 2026-10-29); C17's wording corrected, because every read in this repository goes through `UnitOfWork.Do` (user, 2026-10-29); the `Test policy` rows stay in this file and are not written into the repository's guidelines (user, 2026-10-29); C33 added for AC 25, which had no check when the checks were approved; the DEV proofs are named without the `test_` prefix the runner strips
- **Abandoned:** a `.button-danger` variant for the destructive action. The design system has danger colours but draws no danger button, and `docs/wireframes.md` marks neither M-08 button as the highlighted action, so both are `.button-secondary` as drawn - raised with the user instead of invented here
- **Found by the proofs:** C31 passed on seven identical pictures of the login screen, because every run of `screenshot.mjs` got its own Chrome profile and a thrown script was swallowed. The tool now takes `CHROME_PROFILE` and fails on an exception, and C31 requires the seven states to be seven different images
- Files counted for S2: `lib/styles/app.css` 7.5 KB, `(app)/+layout.svelte` 2.9,
  `(app)/layout.test.ts` 3.1, `(app)/conta/+page.svelte` ~5 (new, the size of `nova-senha`),
  `(app)/conta/page.test.ts` ~7 (new), `docs/wireframes.md` 45.7, `tests/dev/dev_env_test.sh` 30.7
