# 0008 Delete account

## Problem

A student cannot leave. Items 0006 and 0007 shipped sign-up, login, logout and password
recovery, and the header after login carries one action, "Sair". There is no screen that shows
the account, so the email the student signed up with is not visible anywhere and nothing offers
to delete anything. RF-08 and RNF-23 promise the data leaves the database at once; no code does
it.

The email makes it worse rather than neutral. `users_email_key` is unique and nothing ever
releases it, so an address that signed up once is taken forever: the student can neither delete
the account nor start a clean one with the same address, and `POST /api/users` answers
`409 email_taken` indefinitely.

There is a second gap, structural. `docs/backlog/README.md` ("Valem para todos os itens") makes
every later item extend one integration test: "Toda tabela nova que pertence ao aluno entra no
teste de integração de excluir conta (0008)". That test does not exist, so items 0009 onwards
have nothing to extend, and a table added without a cascade would be found by nobody.

Evidence: `docs/backlog/0008-excluir-conta.md` places this right after 0006 and names the three
"Pronto quando" lines. RNF-23 fixes the deadline (database at once). This is construction, not
measured pain: there are no users yet.

When this ships, a student opens "Conta" in the header, sees the email, chooses "Excluir conta",
types the password, and lands back on the login with every row of the account gone and the email
free for a new one.

## Flow

This reuses the `account` service and its `Passwords.Verify` of 0006, the `UnitOfWork`, the
session cookie helper and the `authenticate` middleware, the `validationProblem` mapping of field
errors to `422`, the `(app)` layout that already loads `GET /api/users/me`, and above all the
`ON DELETE CASCADE` chain already written in the migrations. It adds no table, no migration and
no second password check.

1. T-13 `/conta` (new, `web/src/routes/(app)/conta/`, where `docs/architecture.md` already places
   it) -> `GET /api/users/me` (exists) - shows the email, "Sair" and the deletion section.
2. M-08 (new, inside T-13) submits `{ password }` -> `POST /api/users/me/deletion` (door 1) ->
   `http` adapter (exists): the `authenticate` middleware puts the student's id in the context.
3. `account.DeleteAccount` (new method on the existing service) - reads the student's
   `password_hash` and email by id and verifies the password with `Passwords.Verify` **outside**
   the transaction, as `SignUp` does, because Argon2id is the slow step. A mismatch returns a
   field error on `password` and nothing is opened.
4. Then one `UnitOfWork.Do` (door 2): `DELETE FROM users WHERE id = $1`, which cascades to every
   table that reaches `users` by foreign keys (today `sessions` and `password_resets`), and
   `DELETE FROM login_attempts WHERE email = $1`, which has no foreign key to cascade through.
5. out: `204` with the cleared session cookie; the front-end loads `/entrar` as a new page.

```mermaid
flowchart TD
    T13["T-13 /conta (door 1)"] -->|GET /api/users/me| H["http adapter (exists)"]
    T13 -.->|opens| M08["M-08 Excluir conta (door 1)"]
    M08 -->|"POST /api/users/me/deletion { password }"| H
    H -->|"authenticate middleware (exists)"| A["account.DeleteAccount (exists: account service)"]
    A -->|"Passwords.Verify, outside the transaction (exists)"| V{"password matches?"}
    V -->|no| E422["out: 422 invalid_password, nothing deleted, still logged in"]
    V -->|yes| TX["UnitOfWork.Do (exists), one transaction (door 2)"]
    TX -->|"DELETE FROM users: cascade"| DB[("users, sessions, password_resets (exists)")]
    TX -->|"DELETE FROM login_attempts WHERE email"| DB
    TX --> OUT["out: 204 + cleared cookie -> /entrar"]
```

The deletion job that `docs/sequence-diagrams.md#excluir-conta-us-05` draws for the PDF objects is
not a hop here: there are no `documents` until item 0011, and the backlog item puts the storage
side in 0013.

## Impact

| Front | What changes |
| --- | --- |
| domain | no new term. The `User` aggregate gains the use case "excluir conta" (`docs/architecture.md` already lists it under `account`). A new field-error value reaches the domain: `invalid_password`, which exists in the contract's `FieldErrorCode` but has no `user.Err*` and no row in the `fieldCodes` map of the http adapter yet |
| stored data | nothing to migrate - no schema change. What is new is that a statement now runs **against existing rows** through the cascades of `00003_accounts.sql` and `00004_password_resets.sql`, which no code has exercised until now |
| `login_attempts` | gains a third deletion path, by email: until now the rows left only on a successful login (`ClearFailures`) and will leave by age in item 0015 |
| `river_job` | not touched. The `args` of a `password_reset_request` job hold the email in clear (ADR-0008 rule 6, `docs/data-model.md`), so a deleted student's address survives in finished job rows for the 7-day retention - see the assumption below |
| `openapi.yaml`, `docs/api-map.md` | one new operation, with the shape `docs/api-map.md#contas` already specifies. `invalid_password` is already in `FieldErrorCode`; no `ErrorCode` is added |
| `docs/sequence-diagrams.md#excluir-conta-us-05` | kept as drawn; its `documents` and storage hops arrive with items 0011 and 0013. The diagram's note that this is the same shape as "Apagar PDF" stays true |
| `web/src/routes/(app)/+layout.svelte` | the header gains "Conta" before "Sair", on every screen after login |
| `web/src/routes/(app)/conta/` | T-13 and M-08 are created, as `docs/architecture.md` already places them |
| `web/src/lib/styles/app.css` | gains the `.modal` block of door 4 and the two tokens it needs, `--color-bg-backdrop` and `--size-modal-md`. The seven other modals of `docs/wireframes.md` use it as it lands here |
| `web/src/lib/testing/` | gains `dialog.ts`: jsdom 30 ships `<dialog>` with its `open` property but with none of its methods, so a modal screen test drives the element the way the browser would. `tokens.test.ts` gains the account screens and the `.modal` block, and its `screen()` helper now takes the route group in the path, because the screens are no longer all under `(public)` |
| the cascade test (door 3) | a new integration test that every item from 0009 on extends by adding a table to the student's data it creates. Its list of tables to check is derived from the catalogue, not hand-kept |

## Relations

`None - no stored-data shape change`. The deletion depends on constraints that already exist:
`sessions.user_id` and `password_resets.user_id` reference `users` with `ON DELETE CASCADE`
(`00003_accounts.sql`, `00004_password_resets.sql`), and `login_attempts` has no foreign key at
all, which is why it is deleted by email. No columns and no types here.

## Surface

Only the route this adds. It is authenticated, like `GET /api/users/me`.

| Route | In | Out | Status |
| --- | --- | --- | --- |
| `POST /api/users/me/deletion` | `password` | no body · `Set-Cookie` clearing the session | `204`, `400`, `401`, `403`, `422` |

## Landing

| One-way door | Literal shape | Alternative rejected |
| --- | --- | --- |
| 1. The route and its answers | `POST /api/users/me/deletion`, body `{ "password": "<typed>" }`, answers `204` with no body and the `Set-Cookie` of `sessionCookie("")` (`Max-Age=0`); a wrong password answers `422` with `code: validation_failed` and `errors` exactly `[{ "field": "password", "code": "invalid_password" }]` | (a) `DELETE /api/users/me` with the password in a header or the query string - ADR-0015 forbids a secret in a path, a query or a log line, and a `DELETE` body is not reliably read by clients and proxies; (b) `401` for a wrong password - ADR-0013 makes the front-end send a `401` to the login, and M-08 has to stay open with the error on the field (`docs/api-map.md#contas` states both) |
| 2. Deleting by cascade, not statement by statement | one transaction with exactly two statements: `DELETE FROM users WHERE id = $1` and `DELETE FROM login_attempts WHERE email = $1` | listing each owned table in the service - `docs/data-model.md` ("Posse") already makes every ownership foreign key `ON DELETE CASCADE`, so a second list in Go would be a copy that items 0009 to 0023 have to keep in step, and the one that drifts deletes nothing while still answering `204`; soft delete or anonymising the row was rejected by RNF-23 (rows leave the database at once) and by the email having to be free for a new account |
| 3. The cascade test derives its table list from the database | one integration test that fills an account, deletes it, and asserts `count(*) = 0` for every table reached from `users` by a recursive walk of `information_schema` foreign keys, plus `login_attempts` by email, named explicitly because it has no foreign key; a table that the walk finds and the student's fixture never filled fails the test as not covered | a hand-kept list of table names - the item whose table is missing from it is exactly the item that forgot, and the test would pass while proving nothing, which is the failure `docs/backlog/README.md` asks this test to prevent |

| 4. The first modal of the product | the native `<dialog>` element opened with `showModal()`: the browser gives the top layer, the `::backdrop`, focus containment and Esc; a `.modal` block in `web/src/lib/styles/app.css` built from the existing tokens; the footer puts "Cancelar" left and the destructive action right, with the initial focus on "Cancelar", as "Convenções de interface" of `docs/wireframes.md` requires | a `div` with an overlay and a focus trap written by hand - M-08 is the first of the eight modals in `docs/wireframes.md` (M-01 to M-08), so whatever shape lands here is copied by items 0009 to 0023, and a hand-rolled trap moves Esc, the return of focus and the containment into code that each of those items would have to keep correct |

- Added while writing the checks: M-08 is the first modal in the code base, and a pattern the
  next seven modals copy is not reversible by a refactor.
- Nothing else in this change is hard to reverse: the screens, the header entry, the port method
  names and the placement of the handler are all settled in the diff.

## Criteria

### S1: Delete the account through the API (P1)

The account and everything of it leaves the database, and the email is free again (US-05, RF-08,
RNF-23).

**Acceptance Criteria**

1. WHEN `POST /api/users/me/deletion` receives the password of the logged-in student THEN the system SHALL answer `204` with an empty body and a `Set-Cookie` header that clears the session cookie
2. WHEN a deletion succeeds THEN the system SHALL delete, in one transaction, the student's `users` row, every row of every table that reaches `users` through a chain of foreign keys, and every `login_attempts` row whose email is the student's
3. WHEN a deletion succeeds THEN `GET /api/users/me` with any cookie that student held SHALL answer `401 unauthenticated`
4. WHEN a deletion succeeds THEN `POST /api/users` with the same email and any valid password SHALL answer `201`
5. WHEN a deletion succeeds THEN `POST /api/sessions` with the deleted email and its password SHALL answer `401 invalid_credentials`
6. IF the password does not match the account THEN the system SHALL answer `422` with `code` `validation_failed` and `errors` `[{ field: "password", code: "invalid_password" }]`, delete no row, and leave the login session able to answer `200` on `GET /api/users/me`
7. IF the `password` field is missing or empty THEN the system SHALL answer `422` with `errors` `[{ field: "password", code: "required" }]` and delete no row
8. IF the request carries no valid login session THEN the system SHALL answer `401 unauthenticated` and delete no row
9. IF the password does not match THEN the system SHALL add no `login_attempts` row, so a mistyped confirmation never counts toward the login block of RNF-19
10. WHILE the email of the student is over the login attempt limit of RNF-19 the system SHALL still answer `204` to a deletion with the correct password
11. IF the body is not valid JSON THEN the system SHALL answer `400 malformed_request` and delete no row
12. IF the student's `users` row no longer exists when the deletion runs THEN the system SHALL answer `204` with the cleared cookie and delete nothing
13. IF two deletions of the same account are redeemed at the same time THEN the system SHALL answer `204` to both and leave no row of that student in any table

**Independent test:** log in twice with the same account, ask for a password reset link so
`password_resets` has a row, fail a login once so `login_attempts` has a row, then delete the
account with one of the cookies; both cookies answer `401` on `GET /api/users/me`, every table is
empty for that student, and `POST /api/users` with the same email answers `201`.

### S2: Screen T-13 and modal M-08 (P1)

The student reaches the deletion from the header and confirms it with the password (US-05,
RF-40).

**Acceptance Criteria**

14. The header of every screen after login SHALL offer "Conta", leading to `/conta`, before "Sair"
15. WHILE T-13 (`/conta`) waits for `GET /api/users/me` the front-end SHALL show a loading state and no email
16. IF `GET /api/users/me` fails other than with `401` THEN T-13 SHALL show "Não foi possível carregar. Tente de novo." and a "Tentar de novo" button that repeats the request
17. WHEN `GET /api/users/me` answers `200` THEN T-13 SHALL show the title "Conta", the student's email, a "Sair" button, and the section "Excluir conta" with the text "Apaga todos os seus dados. Não pode ser desfeito." and a button "Excluir conta"
18. WHEN "Excluir conta" is chosen on T-13 THEN the front-end SHALL open M-08 with the title "Excluir conta", the text "Vão ser apagados: disciplinas, PDFs, questões, sessões, respostas e reportes.", the text "Não pode ser desfeito.", the label "Digite sua senha para confirmar", a password field with "Mostrar", a "Cancelar" button holding the initial focus and an "Excluir conta de vez" button
19. WHILE the password field of M-08 is empty the front-end SHALL keep "Excluir conta de vez" disabled
20. WHILE M-08 waits for the API the front-end SHALL keep "Excluir conta de vez" disabled
21. WHEN M-08 is dismissed, by "Cancelar" or by Esc, THEN the front-end SHALL close it, clear the typed password and send no request
22. IF the deletion answers `422` with `invalid_password` THEN M-08 SHALL show "Senha incorreta." under the field, stay open, and leave the student on T-13 still logged in
23. WHEN the deletion answers `204` THEN the front-end SHALL load `/entrar` as a new page, not a client-side navigation
24. The T-13 and M-08 screens SHALL match their drawings in `docs/wireframes.md`, in every state of criteria 15 to 22, built only from the tokens, text styles and `.button`, `.field` and `.alert` classes of `web/src/lib/styles/app.css`, with no colour, font size or spacing written outside a token
25. The T-13 and M-08 screens SHALL pass a `web-design-guidelines` review with no finding left open

**Independent test:** in DEV, log in, open "Conta" in the header, choose "Excluir conta", submit a
wrong password and see the field error with the modal still open, then submit the right one and
land on `/entrar`; going back in the browser lands on the login too.

## Out of scope

| Excluded | Why |
| --- | --- |
| Deleting the student's PDF objects from the storage | item 0013, where `documents` and the storage job exist; there are no PDFs to delete until item 0011 |
| Deleting finished `river_job` rows that hold the student's email in `args` | ADR-0008 rule 6 already drops them after 7 days; see the assumption below |
| Exporting the student's data before deleting it | no story asks for it |
| A grace period, an undo, or a confirmation email after the deletion | no story or wireframe asks; RNF-23 says the rows leave at once |
| Asking for the password again after a while (re-authentication) for other actions | only the deletion asks for the password (RF-40, RF-08) |
| A periodic cleanup of `login_attempts` by age | item 0015 |

## Assumptions

| Assumption | Chosen default | Rationale | Confirmed? |
| --- | --- | --- | --- |
| The student's email surviving in `river_job` args after the deletion | leave it; it disappears with the job's 7-day retention | RNF-23 already accepts a window for the backups (up to 7 days, RNF-13); deleting by `args` would mean scanning a queue table the application does not own, and ADR-0008 rule 6 fixes the same 7 days | n |
| The "Conta" entry in the header | two buttons side by side, "Conta" then "Sair", as the T-13 drawing shows | the drawing in `docs/wireframes.md` shows `[Conta] [Sair]`, while its prose calls it "um menu"; with two entries a dropdown costs a click and buys nothing, and the drawing is the binding source for this item | n |
| The M-08 text naming things that do not exist yet (disciplinas, PDFs, questões, sessões, respostas, reportes) | keep the wireframe's sentence literally | it is the promise of RF-08 and it becomes true as items 0009 to 0020 land; rewording it now would mean rewording it again at every item | n |
| What a deletion does to the login block of the email | the `login_attempts` rows of the email are deleted with the account (criterion 2), and a failed confirmation adds none (criterion 9) | the backlog item names `login_attempts` explicitly; the confirmation is not a login, and letting it feed the block would let a student lock themselves out of the account they are in | y, 2026-10-29 - in the backlog item |
| Verifying the password before opening the transaction | as `SignUp` does: hash work outside, one short transaction | Argon2id takes ~100 ms by design; holding a transaction open through it would hold the row lock for the same time | n |

**Open questions:** none - all resolved or logged above.

## Observable

| Surface | Decision | Landing |
| --- | --- | --- |
| screen T-13 | loading state | AC 15 |
| screen T-13 | error state | AC 16 |
| screen T-13 | success state | AC 17 |
| screen T-13 | empty state | n/a - the screen shows one email, which every account has |
| screen T-13 | unauthorised state | existing - the `(app)` layout sends a `401` to `/entrar?next=` (item 0006) |
| screen T-13 | density and ordering | AC 17, AC 24 - one email and two actions, in the order the drawing has them |
| screen T-13 | destructive action confirms | AC 18 - M-08, with the password (RF-40) |
| modal M-08 | loading state | AC 20 |
| modal M-08 | error state | AC 22 |
| modal M-08 | success state | AC 23 |
| modal M-08 | empty state | AC 19 - no password typed yet, the action disabled |
| modal M-08 | unauthorised state | n/a - it only opens on T-13, which is already behind the layout's check |
| modal M-08 | cancelling changes nothing | AC 21 (RF-40) |
| screens T-13 and M-08 | visual design and interface review | AC 24 (the wireframes and the design system), AC 25 (`web-design-guidelines`) |
| API `POST /api/users/me/deletion` | error shape and codes | AC 6, AC 7, AC 8, AC 11 |
| API `POST /api/users/me/deletion` | who may call | existing - authenticated by the `authenticate` middleware of 0006 (door 5 there); cross-origin refused by 0006 door 6 |
| API `POST /api/users/me/deletion` | response shape | door 1 - `204` with no body, as `docs/api-map.md#contas` specifies |
| API `POST /api/users/me/deletion` | rate limit | n/a - it needs a valid login session and the student's own password; the per-IP limit waits for the hosting decision (0025), as in 0006 and 0007 |
| API `POST /api/users/me/deletion` | versioning | n/a - one consumer, the product's own front-end (ADR-0002) |

## Sources

- `docs/backlog/0008-excluir-conta.md` - the item, its "Pronto quando" and what it defers to 0013
- `docs/user-stories.md` (US-05), RF-08, RF-40, RNF-23 - the behaviour and the deadline for the data to be gone
- `docs/api-map.md#contas` - the route, the `422` with `invalid_password` and why it is not a `401`
- `docs/wireframes.md` (T-13, M-08, "Convenções de interface") - the binding drawings and texts for both screens, and the modal conventions (user decision, 2026-10-29: the wireframes, not Figma, are the binding source for this item)
- `docs/data-model.md` ("Posse", the `login_attempts` row) and `docs/backlog/README.md` ("Valem para todos os itens") - the cascade rule and the test every later item extends
