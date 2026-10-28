# 0007 Recover password

## Problem

A student who forgets the password has lost the account. Item 0006 shipped sign-up, login and
logout. T-01 and T-02 already link to `/esqueci-a-senha`, and that link lands on the SPA's
not-found page. Nobody can recover the password, and creating a new account does not work
either, because the email is taken (`409 email_taken`). Everything in that account (subjects,
PDFs, history, once items 0009 onwards exist) stays out of reach.

There is a second gap. The queue tables exist (migration `00002_river.sql`) and `UnitOfWork`
can already enqueue, but `cmd/worker` only serves health probes. No job runs anywhere. Whatever
this item settles about the worker is copied by items 0011, 0013, 0015 and 0017: how it reads
its queues and slots, how retries are bounded, and how the trace crosses from request to job.

Evidence: `docs/backlog/0007-recuperar-senha.md` puts this item right after 0006 and calls it
the first job of the queue. RNF-20 and RNF-21 fix the limits. This is construction, not pain:
there is no usage to measure.

When this ships, a student asks for a link on T-03, gets an email (in Mailpit, in DEV), opens
T-04 from it, sets a new password and lands on T-05 logged in. Every other login session of
that student ends.

## Flow

This reuses the `account` service and the `domain/user` validation of 0006, the `UnitOfWork`
with its `Jobs` port, the redaction of `email` and `reset_link` (item 0002), and the cookie,
the cross-origin guard and the `security: []` mechanism of 0006. It adds no second session
mechanism and no second validation.

```mermaid
flowchart TD
    T03["T-03 /esqueci-a-senha (door 7)"] -->|POST /api/password_resets| H["http adapter (exists)"]
    H --> A1["account.RequestPasswordReset (exists: account service)"]
    A1 -->|"UnitOfWork.Do: enqueue only (door 2)"| Q[("river_job, queue email")]
    A1 --> R202["out: 202 (door 2)"]
    Q --> W1["worker: password_reset_request (door 3)"]
    W1 -->|"lock users row, count resets in the last hour"| DB[("users, password_resets (door 1)")]
    W1 -->|"under 3: insert password_resets + enqueue in one tx"| Q2[("river_job, queue email (door 3)")]
    Q2 --> W2["worker: password_reset_email (door 3)"]
    W2 -->|"new token: token_hash, expires_at = now + 1 h; commit"| DB
    W2 -->|"Mailer port, smtp adapter (door 6)"| SMTP["Mailpit in DEV"]
    SMTP -->|"link /nova-senha#token=... (door 5)"| T04["T-04 /nova-senha"]
    T04 -->|POST /api/password_resets/verification| A2["account service (exists)"]
    T04 -->|POST /api/password_resets/redemption| A3["account service (exists)"]
    A3 -->|"one tx: lock link, new hash, used_at, delete every session, new session"| DB
    A3 --> OUT["201 User + Set-Cookie (0006 door 3)"]
```

1. `POST /api/password_resets` -> `http` adapter (exists) -> `account` (exists): validates the
   email with `user.ValidateEmail` and, in one `UnitOfWork.Do`, enqueues
   `password_reset_request{email}` on the `email` queue (door 2). It reads no table. It answers
   `202` either way.
2. `cmd/worker` (exists, gains the River client, door 3) -> `adapters/in` River worker for
   `password_reset_request` -> `account`: in one transaction it locks the user row of the
   normalised email (`FOR UPDATE`). With no account, it ends. Otherwise it counts the user's
   `password_resets` created in the last hour. At 3 or more it ends. Under 3, it inserts
   `password_resets` (no token) and enqueues `password_reset_email{password_reset_id}`.
3. River worker for `password_reset_email` -> `account`: generates the token (32 random bytes)
   and stores `token_hash` and `expires_at = now + 1 h`, then commits. Then it sends the email
   through the `Mailer` port, implemented by `adapters/out/smtp` (door 6). A send failure
   returns an error, River retries (door 3), and the retry overwrites the hash. With no row
   (account deleted meanwhile), it ends without sending.
4. `POST /api/password_resets/verification` -> `account`: reads `password_resets` by
   `sha256(token)` and answers `204`, or `404 password_reset_invalid` when the link is unknown,
   expired or used.
5. `POST /api/password_resets/redemption` -> `account`: validates the password and hashes it
   with Argon2id outside the transaction. Then, in one `UnitOfWork.Do`: locks the link by its
   hash (`FOR UPDATE`), refuses it if expired or used, writes `users.password_hash`, sets
   `used_at` on every unused link of the user, deletes every `sessions` row of the user and
   inserts the new session.
6. out: `User` and `Set-Cookie`, then T-04 goes to T-05.

## Impact

| Front | What changes |
| --- | --- |
| domain | new term in code: `PasswordReset` (glossary **Link de recuperação de senha**, `password_reset`). It joins the `User` aggregate in `domain/user`, which now owns `users`, `sessions`, `login_attempts` and `password_resets`. "token" stays an internal word: the glossary forbids it as a name for the link in prose and on screens |
| stored data | nothing to migrate - `password_resets` is new and empty |
| `river_job` | first real jobs. `password_reset_request` carries the email in clear in `args`, also for emails with no account, and it is kept for the 7-day retention of ADR-0008 rule 6 |
| `docs/sequence-diagrams.md#recuperar-senha-us-04` | changes: the API only enqueues, and the lookup, the limit and the insert move to the worker (user decision, 2026-10-27). The rest of the diagram (token born in the worker, overwritten on retry, row lock in redemption) stays |
| `docs/data-model.md` | `password_resets` is built as written. The note on River's tables gains the email in `password_reset_request` args and its retention |
| `cmd/worker` and `internal/config` | the worker gains the River client, its queues, slots and retention from the environment (door 3), the SMTP settings and the link base (door 4). The package comment "will consume ... once the first job exists" stops being true |
| `api/internal/adapters/out/postgres` | `txScope.Enqueue` gains the insert options of a job (queue, max attempts) and the trace context (door 3). `Constraints` gains no entry - nothing here becomes a domain error by constraint |
| `.env.example`, `compose.yaml` (`app` profile) | gain `WORKER_QUEUES`, `SMTP_ADDR`, `SMTP_FROM` and `WEB_BASE_URL`. The `app` profile worker points at `mailpit:1025` |
| `openapi.yaml`, `docs/api-map.md` | three public operations. `password_reset_invalid` is already in `ErrorCode` |
| `web/src/routes/(public)` | `esqueci-a-senha` (T-03) and `nova-senha` (T-04) are created, as `docs/architecture.md` already places them; the links in T-01 and T-02 start working |

## Relations

```mermaid
erDiagram
    users ||--o{ password_resets : "has, cascade on delete"
```

One-way constraints: `password_resets.user_id` references `users` with `ON DELETE CASCADE`
(door 1). `password_resets.token_hash` is unique when not null (door 1). `token_hash` and
`expires_at` are both null or both set (door 1). No columns and no types here - they are in
`docs/data-model.md`.

## Surface

Only routes this adds. All three are public (`security: []`) and keep the shapes of
`docs/api-map.md#contas`.

| Route | In | Out | Status |
| --- | --- | --- | --- |
| `POST /api/password_resets` | `email` | no body | `202`, `400`, `403`, `422` |
| `POST /api/password_resets/verification` | `token` | no body | `204`, `400`, `403`, `404` |
| `POST /api/password_resets/redemption` | `token`, `password` | `User` (`id`, `email`) · `Set-Cookie` | `201`, `400`, `403`, `404`, `422` |

The email in the message is a surface too, read by a person. Its literal shape is door 5.

## Landing

| One-way door | Literal shape | Alternative rejected |
| --- | --- | --- |
| 1. Migration `00004_password_resets.sql` | the table of `docs/data-model.md` exactly; `user_id` `REFERENCES users ON DELETE CASCADE`; constraint `password_resets_token_hash_key` `UNIQUE (token_hash)`; constraint `password_resets_token_expiry_check` `CHECK ((token_hash IS NULL) = (expires_at IS NULL))`; index on `password_resets (user_id, created_at)` | a partial unique index `WHERE token_hash IS NOT NULL` - a plain `UNIQUE` already allows many nulls in PostgreSQL, and a named constraint is what `Constraints` matches |
| 2. The request path only enqueues | `POST /api/password_resets` runs `user.ValidateEmail` and one `INSERT` into `river_job` with kind `password_reset_request`, args `{"email": "<normalised>"}`. It reads no table, with or without an account | the API reading `users` and writing `password_resets`, as the old diagram had it - the path with an account does more statements, so the time reveals the account, and padding to a fixed minimum cannot be proven by a test (user decision, 2026-10-27) |
| 3. Worker runtime and job conventions | `WORKER_QUEUES` = comma-separated `<queue>=<slots>`, DEV `email=4`; River's `Queues` built from it; every job inserted with its queue and `MaxAttempts: 3` (ADR-0008 rule 5, River's default backoff); completed, cancelled and discarded jobs retained 7 days (rule 6); the W3C trace context injected into the job's `metadata` under `traceparent` at insert and extracted as the parent of the job's span at work, through River middleware of our own; job kinds `password_reset_request` and `password_reset_email`, both on `email` | (a) `rivercontrib/otelriver` - a new dependency, and I could not confirm in its documentation that it carries the trace across insert and work, which is what ADR-0015 asks; (b) one env var per queue - every new queue (0011, 0017) would add config fields |
| 4. Worker configuration | `SMTP_ADDR` (DEV `localhost:1025`), `SMTP_FROM` (DEV `nao-responda@iastudy.local`, the address only; the display name "IA Study" is fixed in the smtp adapter), `WEB_BASE_URL` (DEV `http://localhost:5173`), all required by `LoadWorker`. Renegotiated with the user on 2026-10-28: the approved value `IA Study <nao-responda@iastudy.local>` cannot be written in `.env` so that both the shell (`set -a; . ./.env`) and make (`-include .env`) read it | SMTP credentials and TLS settings now - production's provider is chosen with hosting (0025, ADR-0008); `net/smtp` already upgrades with STARTTLS when the server offers it; and the full `Name <address>` in `SMTP_FROM`, quoted and unquoted by the code - a workaround for one variable |
| 5. The link and the email | link `<WEB_BASE_URL>/nova-senha#token=<43-char base64url of 32 random bytes>`; the database stores only `sha256(token)`; email in plain text, subject "Redefinir sua senha do IA Study", body in pt-BR with the link and "Ele vale por 1 hora e só pode ser usado uma vez." | the token in the query string (`?token=`) - it would reach any server log and the `Referer` of the next page, and the fragment never leaves the browser |
| 6. Mail adapter | port `app.Mailer` with `Send(ctx, Message{To, Subject, Text})`; adapter `adapters/out/smtp` on the standard library's `net/smtp`; integration test against the compose `mailpit` image, read through Mailpit's HTTP API | a mail library (e.g. `go-mail`) - a dependency for one plain-text message to one recipient, and production's provider may well be an HTTP API instead |
| 7. T-04 reads and drops the token | T-04 reads `token` from `location.hash`, removes the hash from the address bar with `history.replaceState` before the first request, and sends it only in request bodies | keeping it in the URL - it would stay in the browser's history and in a screenshot of the address bar |

- Nothing else in this change is hard to reverse

## Criteria

### S1: Ask for a link (P1)

A student asks for a link, and the answer reveals nothing (US-04, RF-06, RNF-20).

**Acceptance Criteria**

1. WHEN `POST /api/password_resets` receives a valid email THEN the system SHALL answer `202` with no body, whether the email has an account or not
2. The system SHALL handle `POST /api/password_resets` with one insert into `river_job`, of kind `password_reset_request`, and with no read of `users` or `password_resets`. The same statements run with and without an account (door 2)
3. IF the email is missing, malformed or longer than 254 characters (0006 criterion 5's rule) THEN the system SHALL answer `422 validation_failed` with `errors` `[{ field: "email", code }]` and enqueue nothing
4. WHEN the `password_reset_request` job runs for an email whose normalised form has an account with fewer than 3 `password_resets` created in the last hour THEN the system SHALL insert one `password_resets` row with no token and enqueue one `password_reset_email` job in the same transaction
5. IF the `password_reset_request` job runs for an email with no account THEN the system SHALL insert nothing, enqueue nothing and complete the job
6. IF the `password_reset_request` job runs for an account with 3 or more `password_resets` created in the last hour THEN the system SHALL insert nothing, enqueue nothing and complete the job
7. IF two `password_reset_request` jobs for the same account run at the same time with 2 links already in the last hour THEN the system SHALL insert exactly one more row

**Independent test:** with an account and an unknown email, ask four times for each; the API answers `202` eight times; three `password_resets` rows and three emails exist for the account, none for the unknown email.

### S2: Get the email (P1)

The link reaches the student, valid once and for 1 hour (US-04, RNF-21).

**Acceptance Criteria**

8. WHEN the `password_reset_email` job runs THEN the system SHALL store `sha256` of a new 32-byte random token and `expires_at` = the current time + 1 hour, commit, and then send one email to the account's address with the link of door 5
9. IF sending the email fails THEN the system SHALL fail the job attempt, so River retries it, at most 3 attempts in all, and every attempt SHALL store a new token hash and expiry
10. IF the `password_reset_email` job finds no `password_resets` row THEN the system SHALL send nothing and complete the job
11. WHEN `make dev` runs and a student asks for a link THEN the email SHALL arrive in Mailpit with the subject and the link of door 5

**Independent test:** in DEV, ask for a link on T-03 and open the message in Mailpit at `http://localhost:8025`.

### S3: Open the link (P1)

T-04 checks the link before showing the form (US-04).

**Acceptance Criteria**

12. WHEN `POST /api/password_resets/verification` receives a token whose hash matches a link with `used_at` null and `expires_at` in the future THEN the system SHALL answer `204` and change nothing
13. IF the token is empty, matches no link, matches a link with `expires_at` now or in the past, or a link with `used_at` set THEN the system SHALL answer `404 password_reset_invalid`, with the same body in every case

**Independent test:** verify a fresh token (`204`), the same token after redemption (`404`), a token aged past 1 hour in the database (`404`) and a random one (`404`).

### S4: Set the new password (P1)

The password changes, every login session ends, and the student is logged in (US-04, RF-07).

**Acceptance Criteria**

14. WHEN `POST /api/password_resets/redemption` receives a valid link's token and a password of 8 to 128 characters THEN the system SHALL store the new password as Argon2id (0006 door 7), set `used_at` on the link, and answer `201` with the user's `{ id, email }` and a new session cookie
15. WHEN a redemption succeeds THEN the system SHALL delete every login session the user had before it, so their cookies answer `401 unauthenticated`
16. WHEN a redemption succeeds THEN the system SHALL set `used_at` on every other unused link of the user
17. WHEN a redemption succeeds THEN a login with the new password SHALL answer `201`, and one with the old password SHALL answer `401 invalid_credentials`
18. IF the token is empty, unknown, expired or used THEN the system SHALL answer `404 password_reset_invalid` and change neither the password nor any session
19. IF the password is missing, shorter than 8 or longer than 128 code points THEN the system SHALL answer `422 validation_failed` with `errors` `[{ field: "password", code }]` (`required`, `too_short` or `too_long`) and change nothing, checked before the link
20. IF two redemptions of the same token arrive at the same time THEN the system SHALL answer `201` to exactly one and `404 password_reset_invalid` to the other, leaving the password of the one that succeeded

**Independent test:** log in twice, ask for a link, redeem it; both old cookies answer `401`, the returned cookie answers `200` on `GET /api/users/me`, and the old password fails.

### S5: The trace and the secrets (P1)

The request's trace continues in the jobs, and the link never leaves the process (ADR-0015).

**Acceptance Criteria**

21. WHEN `POST /api/password_resets` enqueues a job THEN the spans of the `password_reset_request` job and of the `password_reset_email` job it enqueues SHALL belong to the request's trace
22. The system SHALL write neither the token nor the link in any log record or span attribute produced while asking for a link, running both jobs, verifying and redeeming
23. The system SHALL write the student's email in logs and spans only in the masked form of `redact.Email`
24. WHILE a job of the `email` queue has been finished for less than 7 days the system SHALL keep it, and SHALL delete it after that (ADR-0008 rule 6)

**Independent test:** run the four steps through the instrumented handler and the worker with in-memory logs and spans; search the output for the token, the link and the clear email, and compare trace ids.

### S6: Screens T-03 and T-04 (P1)

The student does all of the above through the screens (US-04).

**Acceptance Criteria**

25. WHEN T-03 (`/esqueci-a-senha`) submits and the API answers `202` THEN the front-end SHALL replace the form with the title "Confira seu e-mail", the text "Se <the typed email> estiver cadastrado, enviamos um link. Ele vale por 1 hora e só pode ser usado uma vez.", the hint "Não chegou? Veja a caixa de spam ou", the secondary button "Enviar de novo" and the link "Voltar ao login" (Figma frame `31:1240`)
26. WHEN "Enviar de novo" is chosen THEN the front-end SHALL send `POST /api/password_resets` again with the same email and keep the "Confira seu e-mail" view
27. IF T-03 receives `422` THEN the front-end SHALL show "Informe um e-mail válido." under the field, or "Preencha este campo." for `required`
28. WHILE T-03 or T-04 waits for the API the front-end SHALL keep its submit button disabled
29. WHEN T-04 (`/nova-senha`) opens THEN the front-end SHALL read the token from the fragment, remove the fragment from the address bar, call `POST /api/password_resets/verification`, and show "Verificando o link…" until it answers (door 7; the ellipsis amended in build for the `web-design-guidelines` rule of criterion 38)
30. IF the verification answers `404`, or T-04 opens with no token in the fragment, THEN the front-end SHALL show, in place of the form, the title "Este link não vale mais", the text "O link expirou ou já foi usado. Peça outro para criar a senha nova." and a primary button "Pedir outro link" that goes to `/esqueci-a-senha` (Figma frame `8:377`)
31. IF the verification fails with `500` or a network error THEN T-04 SHALL show "Não foi possível carregar. Tente de novo." with a "Tentar de novo" button that repeats the verification
32. WHEN T-04 saves and the API answers `201` THEN the front-end SHALL show T-05 (`/`)
33. IF T-04 receives `422` on save THEN the front-end SHALL show the field error with 0006's texts: "A senha precisa ter pelo menos 8 caracteres.", "A senha pode ter até 128 caracteres.", "Preencha este campo."
34. IF T-04 receives `404` on save THEN the front-end SHALL show the state of criterion 30
35. The T-04 screen SHALL have the title "Nova senha", the text "As outras sessões de login vão terminar." and the field "Senha nova" (Figma frame `8:335`); the field SHALL have "Mostrar", the hint "pelo menos 8 caracteres", `autocomplete="new-password"`, and a submit button "Salvar e entrar"
36. The T-03 form SHALL have the title "Recuperar senha", the text "Enviamos um link para criar uma senha nova.", the field "E-mail" with focus, the button "Enviar link" and the link "Voltar ao login" to `/entrar` (Figma frame `8:283`)
37. The T-03 and T-04 screens, in each state of criteria 25 to 34, SHALL match their frames on the "Telas" page of the Figma file "IA Study — Design System & Telas" (`XDERoAhkZwIy6XKTCa31Tk`, page `4:2`: T-03 `8:283`, T-03 sent `31:1240`, T-04 `8:335`, T-04 invalid link `8:377`) in layout, spacing, typography, colour and icons, built only from the tokens, text styles and `.button`, `.field` and `.alert` classes of `web/src/lib/styles/app.css` and the public layout's brand panel, with no colour, font size or spacing written outside a token. A state with no frame of its own follows the nearest drawn state and the design system page (`0:1`)
38. The T-03 and T-04 screens SHALL pass a `web-design-guidelines` review with no finding left open

**Independent test:** in DEV, from T-02 choose "Esqueci a senha", ask for a link, open it from Mailpit, save a new password and land on T-05; open the same link again and see "Este link não vale mais". Put a screenshot of every state of T-03 and T-04 next to the screenshot of its Figma frame and list each difference.

## Out of scope

| Excluded | Why |
| --- | --- |
| Periodic cleanup of expired and used `password_resets` | item 0015; until then expired links stop working by their date (criterion 13) |
| Production email provider, SMTP authentication and TLS settings | chosen with hosting (0025, ADR-0008) |
| HTML email | no story asks; plain text carries the link |
| Clearing the login attempt block on redemption | not asked; the redemption logs the student in anyway (criterion 14) |
| Pre-filling T-03 with the email typed on T-01 or T-02 | no story or wireframe asks |
| The `documents` and `quiz_preparation` queues | items 0011 and 0017 register them in `WORKER_QUEUES` |

## Assumptions

| Assumption | Chosen default | Rationale | Confirmed? |
| --- | --- | --- | --- |
| Where the rate limit counts | links created per account in the last hour; a refused request leaves no row, so the window counts sent links | the sequence diagram and `data-model.md` already count `password_resets` by `user_id` and `created_at`; with no account there is nothing to send || y, 2026-10-28 |
| When the 1 hour starts | at the send (`expires_at` set by the worker), not at the request | the sequence diagram sets it in the worker; a slow queue does not shorten the link || y, 2026-10-28 |
| A redeemed link and the user's other links | all marked used (criterion 16) | a stolen older email stops working once the student has chosen a new password (OWASP Forgot Password) || y, 2026-10-28 |
| Password check before link check | `422` wins over `404` (criterion 19) | validation happens before hashing, which happens outside the transaction (sequence diagram) || y, 2026-10-28 |
| Email with the job's last attempt failed | nothing more happens; the row stays without a token and counts toward the limit | ADR-0008 rule 5 has no domain failure state for email; the student sees "Não chegou? ... Enviar de novo" || y, 2026-10-28 |
| A logged-in student opens T-03 or T-04 | the screen works normally; redeeming ends the current session too and creates a new one | same as 0006's public screens; no story asks for a redirect || y, 2026-10-28 |
| Mail library | the standard library's `net/smtp` (door 6) | no new dependency for one plain-text message || y, 2026-10-28 |

**Open questions:** none - all resolved or logged above.

## Observable

| Surface | Decision | Landing |
| --- | --- | --- |
| screen T-03 | loading state | AC 28 |
| screen T-03 | error state | AC 27 |
| screen T-03 | success state | AC 25, AC 26 |
| screen T-03 | empty and unauthorised states | n/a - public form with no data |
| screen T-04 | loading state | AC 28, AC 29 |
| screen T-04 | error state | AC 30, AC 31, AC 33, AC 34 |
| screen T-04 | success state | AC 32 |
| screen T-04 | empty and unauthorised states | n/a - public form; the link is its authorisation (AC 30) |
| screens T-03 and T-04 | visual design and interface review | AC 37 (Figma frames), AC 38 (`web-design-guidelines`) |
| screen T-04 | destructive action confirms | n/a - setting a password loses nothing the student can see; the wireframe has none |
| API `POST /api/password_resets` | error shape and codes | AC 3; `403` and `400` existing - 0006's cross-origin guard and the generated router |
| API `POST /api/password_resets/verification` | error shape and codes | AC 13 |
| API `POST /api/password_resets/redemption` | error shape and codes | AC 18, AC 19, AC 20 |
| all three routes | who may call | existing - public by `security: []` (0006 door 5), cross-origin refused (0006 door 6) |
| `POST /api/password_resets` | rate limit | AC 6, AC 7 - per account, in the worker; per IP n/a - waits for the hosting decision (0025), as in 0006 |
| verification and redemption | rate limit | n/a - guessing a 256-bit token is not a practical attack |
| all three routes | versioning | n/a - one consumer, the product's own front-end (ADR-0002) |
| all three routes | response shape | door 2, AC 14 (`User` of 0006 door 4) |
| email message | structure, tone, what the reader does next | door 5 |
| `WORKER_QUEUES` and the other worker variables | format, defaults, failure | door 3, door 4 - required, and the worker refuses to start when any is missing (`LoadWorker`) |

## Sources

- `docs/backlog/0007-recuperar-senha.md` - the item and its "Pronto quando"
- `docs/user-stories.md` (US-04), RF-06, RF-07, RNF-20, RNF-21 - the behaviour and the limits
- `docs/sequence-diagrams.md#recuperar-senha-us-04`, `docs/api-map.md#contas`, `docs/data-model.md`, `docs/wireframes.md` (T-03, T-04), ADR-0008, ADR-0015 - the shape, changed by the user's decision on door 2
- Figma file "IA Study — Design System & Telas" (https://www.figma.com/design/XDERoAhkZwIy6XKTCa31Tk), pages "Telas" (`4:2`, frames `8:283`, `31:1240`, `8:335` and `8:377`, all 1440 × 900 with the public layout's brand panel) and "Design System" (`0:1`) - the look and the texts of both screens (user decision, 2026-10-28; frames read in the browser on 2026-10-28)
- `web/src/lib/styles/app.css` and commit `b84cdeb` - the design system already brought from that file into the web app
