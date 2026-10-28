# 0007 Recover password checks

Profile: ui
Plan: `.specs/features/password-reset/plan.md`

48 checks in 6 slices · 7 one-way doors · 0 open, of which 0 block

Profile `ui`, above the project's `standard`: the user asked on 2026-10-28 for T-03 and T-04 to be
validated against their Figma frames, which is the class of failure `ui` adds (binding sources
opened and compared, copy and arrangement enumerated per screen). The binding sources are the
four frames of plan criterion 37: `8:283`, `31:1240`, `8:335` and `8:377`.

Proof conventions: as in 0006. Go proofs from the repository root, against PostgreSQL 18 from
Testcontainers where they touch the database (`testsupport.Postgres`), and against the compose
`mailpit` image (`testsupport.ComposeImage`) where they send mail; front-end proofs with Node.js 24
(`source ~/.nvm/nvm.sh && nvm use 24`), Vitest selected by file and test name. The HTTP tests use
the 0006 harness (`newHarness`) on a test database. Jobs are run in tests by our own worker types,
called directly or through a River client on the test database, never by sleeping until a
background client picks them up. Time-dependent checks inject the clock or age rows by updating
their timestamps, never by sleeping. A mail failure is a `Mailer` double that returns an error.

## Checks

### S1 - Ask for a link · ~16 files · ~150 KB · ~38k

**C1** - Migration `00004_password_resets.sql` creates `password_resets` with the columns, nullability and types of `docs/data-model.md`, `user_id` referencing `users` with `ON DELETE CASCADE`, the constraints `password_resets_token_hash_key` (`UNIQUE (token_hash)`) and `password_resets_token_expiry_check`, and the index on `(user_id, created_at)`; two rows with a null `token_hash` coexist, a second row with the same `token_hash` is refused, a row with `token_hash` set and `expires_at` null (and the reverse) is refused, deleting the user deletes its rows; down drops the table (door 1)
Proof: `go -C api test ./migrations -run '^TestPasswordResetsMigrationSchema$'`
Proof: `go -C api test ./migrations -run '^TestPasswordResetsMigrationDown$'`

**C2** - `POST /api/password_resets` with an email that has an account and with one that has none both answer `202` with an empty body; each adds exactly one `river_job` row with kind `password_reset_request`, queue `email`, `max_attempts` 3 and args exactly `{"email": "<normalised>"}` (`" Ana@X.com "` -> `ana@x.com`), and `password_resets` keeps zero rows (AC 1, AC 2, door 2)
Proof: `go -C api test ./internal/adapters/in/http -run '^TestCreatePasswordReset/accepted$'`

**C3** - `account.RequestPasswordReset`, run against a recording `Tx`, makes one call to `Jobs().Enqueue` and no call to `Users()` for an email with an account and for one without, so both paths run the same statements (AC 2, door 2)
Proof: `go -C api test ./internal/app/account -run '^TestRequestPasswordReset/same_statements$'`

**C4** - At the boundary, an email missing, `a@b` and 255 characters long answer `422 validation_failed` with `errors` `[{field: email, code: required}]`, `[{field: email, code: invalid_format}]` and `[{field: email, code: too_long}]`, and no `river_job` row is added (AC 3; the rule itself is 0006's `TestValidateEmail`)
Proof: `go -C api test ./internal/adapters/in/http -run '^TestCreatePasswordReset/validation_failed$'`

**C5** - A body that is not JSON answers `400 malformed_request` on each of the three routes, and adds no job and changes no row (Surface)
Proof: `go -C api test ./internal/adapters/in/http -run '^TestPasswordResetRoutes/malformed$'`

**C6** - Each of the three routes with `Sec-Fetch-Site: cross-site` answers `403 cross_origin_request` and adds no job, changes no password and creates no session (Surface, 0006 door 6)
Proof: `go -C api test ./internal/adapters/in/http -run '^TestCrossOrigin/password_resets$'`

**C7** - The contract lists `POST /api/password_resets`, `POST /api/password_resets/verification` and `POST /api/password_resets/redemption` with `security: []` and the statuses of the plan's Surface, and the generated server and TypeScript types match it; none of the three answers `401` without a cookie (Surface, 0006 door 5)
Proof: `go -C api test ./internal/adapters/in/http -run '^TestPublicOperations$'`
Proof: `go -C api test ./internal/adapters/in/http -run '^TestContractSecurity$'`
Proof: `make check-generated`

**C8** - The `password_reset_request` decision table, at the use case on a test database: an account with 0 links in the last hour -> one `password_resets` row with null `token_hash` and `expires_at`, and one `password_reset_email` job whose args are `{"password_reset_id": "<that row's id>"}`; with 2 -> the same, 3 in all; with 3 -> nothing inserted, nothing enqueued, `nil` returned; with 3 of which 1 was created 61 minutes ago -> one inserted; no account -> nothing inserted, nothing enqueued, `nil` returned; `" Ana@X.com "` finds `ana@x.com`; when the enqueue fails, the inserted row is rolled back (AC 4, AC 5, AC 6)
Proof: `go -C api test ./internal/app/account -run '^TestRunPasswordResetRequest$'`

**C9** - Two `password_reset_request` jobs for the same account with 2 links in the last hour, run at the same time, leave exactly 3 `password_resets` rows and exactly 1 new `password_reset_email` job (AC 7)
Proof: `go -C api test ./internal/app/account -run '^TestRunPasswordResetRequest/concurrent$'`

### S2 - Get the email · ~12 files · ~90 KB · ~23k

**C10** - The `password_reset_email` job, with the clock fixed at `T`: before `Mailer.Send` is called, a separate connection reads the row with `token_hash` set and `expires_at` = `T + 1h`; the message has `To` = the account's email, `Subject` = "Redefinir sua senha do IA Study", and a text holding one link matching `^http://localhost:5173/nova-senha#token=[A-Za-z0-9_-]{43}$` and the sentence "Ele vale por 1 hora e só pode ser usado uma vez."; `sha256` of the token decoded from the link equals the stored `token_hash` (AC 8, door 5)
Proof: `go -C api test ./internal/app/account -run '^TestSendPasswordResetEmail/sent$'`

**C11** - With a `Mailer` that fails, the job returns an error; a second attempt stores a `token_hash` and an `expires_at` different from the first, sends a link whose token hashes to the new value, and the first attempt's token no longer verifies (AC 9)
Proof: `go -C api test ./internal/app/account -run '^TestSendPasswordResetEmail/retry_overwrites$'`

**C12** - `txScope.Enqueue` inserts a job with the queue and the maximum attempts its kind declares: both `password_reset_request` and `password_reset_email` land with queue `email` and `max_attempts` 3, and the job's `metadata` carries the `traceparent` of the context's span (door 3, AC 9)
Proof: `go -C api test ./internal/adapters/out/postgres -run '^TestEnqueue/insert_options$'`

**C13** - The `password_reset_email` job for an id with no `password_resets` row returns `nil` and calls `Mailer.Send` zero times (AC 10)
Proof: `go -C api test ./internal/app/account -run '^TestSendPasswordResetEmail/no_row$'`

**C14** - The `smtp` adapter, against the compose `mailpit` image, delivers one message whose `From` is `IA Study <SMTP_FROM>` (door 4 as renegotiated: the address in `SMTP_FROM`, the name fixed), `To` the recipient, `Subject` the given one in UTF-8, and plain-text body equal to the given text, read back through Mailpit's HTTP API; against a closed port it returns an error (door 6)
Proof: `go -C api test ./internal/adapters/out/smtp -run '^TestSend$'`

**C15** - With `make dev` running, `POST /api/password_resets` for an existing account puts one message in Mailpit within 10 seconds, with the subject of door 5 and a link starting with `http://localhost:5173/nova-senha#token=` (AC 11)
Proof: `tests/dev/dev_env_test.sh exec_password_reset_mail`

**C16** - `LoadWorker` reads `WORKER_QUEUES`, `SMTP_ADDR`, `SMTP_FROM` and `WEB_BASE_URL`, and with any one of them unset returns an error naming it; `WORKER_QUEUES` table-driven: `email=4` -> `{email: 4}`; `email=4,documents=2` -> both; empty, `email`, `email=0`, `email=x` and `email=4,email=2` -> error (doors 3, 4)
Proof: `go -C api test ./internal/config -run '^TestLoadWorker$'`
Proof: `go -C api test ./internal/config -run '^TestWorkerQueues$'`

**C17** - The worker's River configuration, built from a `config.Worker`, has the queues and slots of `WORKER_QUEUES`, `CompletedJobRetentionPeriod`, `CancelledJobRetentionPeriod` and `DiscardedJobRetentionPeriod` of 7 days, and workers registered for `password_reset_request` and `password_reset_email` (door 3, AC 24)
Proof: `go -C api test ./internal/adapters/in/jobs -run '^TestClientConfig$'`

**C18** - `.env.example` holds `WORKER_QUEUES=email=4`, `SMTP_ADDR=localhost:1025`, `SMTP_FROM=nao-responda@iastudy.local` and `WEB_BASE_URL=http://localhost:5173`, and the compose `app` profile's worker sets `SMTP_ADDR=mailpit:1025` (door 4, Impact)
Proof: `tests/dev/dev_env_test.sh repo_env_example_matches`
Proof: `tests/dev/dev_env_test.sh repo_env_example_password_reset` (added after verification: the values, not only the names)
Proof: `tests/dev/dev_env_test.sh compose_app_worker_mail`

### S3 - Open the link · ~4 files · ~40 KB · ~10k

**C19** - The verification table, at the use case with the clock fixed at `T`: a token whose link has `used_at` null and `expires_at` = `T + 1s` -> valid and no row written; empty token -> invalid; unknown token -> invalid; `expires_at` = `T` -> invalid; `expires_at` = `T - 1s` -> invalid; `used_at` set -> invalid (AC 12, AC 13)
Proof: `go -C api test ./internal/app/account -run '^TestVerifyPasswordReset$'`

**C20** - At the boundary, a fresh token answers `204` with an empty body; an empty, a random, an expired and a used token each answer `404 password_reset_invalid` with bodies equal in every field but `request_id` (AC 12, AC 13; amended in build: `request_id` is each request's own trace id, so byte-equal bodies cannot exist)
Proof: `go -C api test ./internal/adapters/in/http -run '^TestVerifyPasswordReset$'`

### S4 - Set the new password · ~5 files · ~60 KB · ~15k

**C21** - `POST /api/password_resets/redemption` with a fresh token and a 10-character password answers `201` with exactly `{id, email}` of the link's user and one `session` cookie with 0006's attributes; `users.password_hash` is an Argon2id hash of door 7 of 0006 that verifies the new password; the link's `used_at` is set (AC 14)
Proof: `go -C api test ./internal/adapters/in/http -run '^TestRedeemPasswordReset/created$'`

**C22** - After a redemption, two cookies of sessions created before it answer `401 unauthenticated` on `GET /api/users/me`, the returned cookie answers `200`, and a session of another user survives (AC 15)
Proof: `go -C api test ./internal/adapters/in/http -run '^TestRedeemPasswordReset/ends_other_sessions$'`

**C23** - A redemption sets `used_at` on the user's 2 other unused links and leaves another user's unused link with `used_at` null (AC 16)
Proof: `go -C api test ./internal/app/account -run '^TestRedeemPasswordReset/marks_other_links_used$'`

**C24** - After a redemption, `POST /api/sessions` with the new password answers `201` and with the old one `401 invalid_credentials` (AC 17)
Proof: `go -C api test ./internal/adapters/in/http -run '^TestRedeemPasswordReset/login_after$'`

**C25** - An empty, an unknown, an expired and a used token, each with a valid password, answer `404 password_reset_invalid` with bodies equal in every field but `request_id` (amended in build, as C20), and leave `users.password_hash` and the `sessions` rows unchanged (AC 18)
Proof: `go -C api test ./internal/adapters/in/http -run '^TestRedeemPasswordReset/invalid_link$'`

**C26** - A missing, a 7-code-point and a 129-code-point password answer `422 validation_failed` with `errors` `[{field: password, code: required | too_short | too_long}]` and change nothing; an unknown token with a 7-character password answers `422`, not `404` (AC 19)
Proof: `go -C api test ./internal/adapters/in/http -run '^TestRedeemPasswordReset/validation_failed$'`

**C27** - Two redemptions of one token with different passwords, at the same time, answer one `201` and one `404 password_reset_invalid`, and the stored hash verifies the password of the `201` (AC 20)
Proof: `go -C api test ./internal/app/account -run '^TestRedeemPasswordReset/concurrent$'`
Proof: `go -C api test ./internal/adapters/in/http -run '^TestRedeemPasswordReset/concurrent$'`

### S5 - The trace and the secrets · ~3 files · ~40 KB · ~10k

**C28** - With in-memory spans, `POST /api/password_resets` followed by both jobs run by the River client yields a `password_reset_request` span and a `password_reset_email` span whose trace id equals the request span's, the first job span's parent being the request's span (AC 21, door 3)
Proof: `go -C api test ./internal/adapters/in/jobs -run '^TestTracePropagation$'`

**C29** - Asking for a link, running both jobs, verifying and redeeming, with in-memory logs and spans, leave the token, the link and the clear email out of every log record and every span name, attribute and event, and the email appears at least once in the form `redact.Email` gives (AC 22, AC 23)
Proof: `go -C api test ./internal/adapters/in/jobs -run '^TestSecretsNotInTelemetry$'`

### S6 - Screens T-03 and T-04 · ~6 files · ~60 KB · ~15k

**C30** - T-03 (`/esqueci-a-senha`) renders the title "Recuperar senha", the text "Enviamos um link para criar uma senha nova.", the field "E-mail" with focus, the button "Enviar link" and the link "Voltar ao login" with `href="/entrar"` (AC 36)
Proof: `npm --prefix web test -- 'src/routes/(public)/esqueci-a-senha/page.test.ts' -t 'renders the form'`

**C31** - T-03 on `202` replaces the form with "Confira seu e-mail", "Se aluno@exemplo.com estiver cadastrado, enviamos um link. Ele vale por 1 hora e só pode ser usado uma vez." (the typed email), "Não chegou? Veja a caixa de spam ou", the button "Enviar de novo" and the link "Voltar ao login" (AC 25)
Proof: `npm --prefix web test -- 'src/routes/(public)/esqueci-a-senha/page.test.ts' -t 'shows the sent view'`

**C32** - "Enviar de novo" sends a second `POST /api/password_resets` with the same `email` body and keeps the sent view (AC 26)
Proof: `npm --prefix web test -- 'src/routes/(public)/esqueci-a-senha/page.test.ts' -t 'sends again'`

**C33** - T-03 on `422` shows "Informe um e-mail válido." for `invalid_format` and for `too_long`, and "Preencha este campo." for `required`, under the field (AC 27)
Proof: `npm --prefix web test -- 'src/routes/(public)/esqueci-a-senha/page.test.ts' -t 'shows the field error'`

**C34** - T-03's "Enviar link" and T-04's "Salvar e entrar" are disabled while the request is pending and enabled after the answer (AC 28)
Proof: `npm --prefix web test -- 'src/routes/(public)/esqueci-a-senha/page.test.ts' -t 'disables the button while pending'`
Proof: `npm --prefix web test -- 'src/routes/(public)/nova-senha/page.test.ts' -t 'disables the button while pending'`

**C35** - T-04 opened at `/nova-senha#token=abc` calls `history.replaceState` with a URL that has no fragment before its first `fetch`, sends `POST /api/password_resets/verification` with body `{"token": "abc"}`, and shows "Verificando o link…" until the answer (AC 29, door 7; the typographic ellipsis amended in build, a `web-design-guidelines` rule)
Proof: `npm --prefix web test -- 'src/routes/(public)/nova-senha/page.test.ts' -t 'drops the token from the address and verifies it'`

**C36** - T-04 on a `404` verification, and T-04 opened with no `token` in the fragment (with no request sent), show "Este link não vale mais", "O link expirou ou já foi usado. Peça outro para criar a senha nova." and a "Pedir outro link" control leading to `/esqueci-a-senha`, and no password field (AC 30)
Proof: `npm --prefix web test -- 'src/routes/(public)/nova-senha/page.test.ts' -t 'shows the invalid link state'`

**C37** - T-04 on a `500` and on a network error of the verification shows "Não foi possível carregar. Tente de novo." and a "Tentar de novo" button whose click sends the verification again (AC 31)
Proof: `npm --prefix web test -- 'src/routes/(public)/nova-senha/page.test.ts' -t 'retries after a load failure'`

**C38** - T-04 on `201` from the redemption goes to `/` (AC 32)
Proof: `npm --prefix web test -- 'src/routes/(public)/nova-senha/page.test.ts' -t 'goes to T-05 when saved'`

**C39** - T-04 on `422` shows "A senha precisa ter pelo menos 8 caracteres." for `too_short`, "A senha pode ter até 128 caracteres." for `too_long` and "Preencha este campo." for `required`, under the field (AC 33)
Proof: `npm --prefix web test -- 'src/routes/(public)/nova-senha/page.test.ts' -t 'shows the field error'`

**C40** - T-04 on a `404` from the redemption shows the state of C36 (AC 34)
Proof: `npm --prefix web test -- 'src/routes/(public)/nova-senha/page.test.ts' -t 'shows the invalid link state after saving'`

**C41** - T-04's form has the title "Nova senha", the text "As outras sessões de login vão terminar.", the field "Senha nova" with `type="password"` and `autocomplete="new-password"`, a "Mostrar" control that switches it to `type="text"`, the hint "pelo menos 8 caracteres", and the button "Salvar e entrar" (AC 35)
Proof: `npm --prefix web test -- 'src/routes/(public)/nova-senha/page.test.ts' -t 'renders the form'`

**C42** - Arrangement of each drawn state, in document order, inside the public layout's brand panel: frame `8:283` title, text, `.field` "E-mail", `.button-primary` "Enviar link", link "Voltar ao login"; frame `31:1240` title, text, then the hint and a `.button-secondary` "Enviar de novo" in one group, link "Voltar ao login"; the link "Voltar ao login" carries the chevron icon in both T-03 frames; frame `8:335` title, text, `.field` "Senha nova" with its helper, `.button-primary` "Salvar e entrar"; frame `8:377` title, text, `.button-primary` "Pedir outro link" (AC 37; amended after verification: the frame's "Enviar de novo" is the Button variant Secondary, which C42 had as Ghost, and the chevron and the grouping were uncovered)
Proof: `npm --prefix web test -- 'src/routes/(public)/esqueci-a-senha/page.test.ts' -t 'follows the Figma frames'`
Proof: `npm --prefix web test -- 'src/routes/(public)/nova-senha/page.test.ts' -t 'follows the Figma frames'`

**C43** - The sources of T-03 and T-04 (`+page.svelte` and any component they add) hold no colour literal (`#hex`, `rgb(`, `hsl(`) and no length literal (`px`, `rem`, `em`) outside a `var(--...)` (AC 37)
Proof: `npm --prefix web test -- src/lib/styles/tokens.test.ts -t 'password reset screens use only tokens'`

**C44** - T-03 and T-04 pass `npm --prefix web run lint` and `npm --prefix web run check`, and the `web-design-guidelines` review of both screens, recorded in `verification.md`, leaves no finding open (AC 38)
Proof: `npm --prefix web run lint`
Proof: `npm --prefix web test -- src/lib/styles/tokens.test.ts -t 'button variants keep the focus ring'` (added after the second verification: a bordered button hid the keyboard focus ring)
Proof: `npm --prefix web run check`

**C45** - Each state of T-03 and T-04, screenshot in DEV at 1440 × 900, matches its frame (`8:283`, `31:1240`, `8:335`, `8:377`) in layout, spacing, typography, colour and icons, and the states with no frame (loading, field error, load failure) follow the nearest drawn state; every difference is listed (AC 37)
Proof: `tests/dev/dev_env_test.sh web_password_reset_screens` (captures the screenshots; the comparison with the frames is the Verifier's binding-source step at profile `ui`)

**C46** - The links on T-01 and T-02 to `/esqueci-a-senha` render T-03 and not the not-found page (Impact)
Proof: `npm --prefix web test -- 'src/routes/(public)/entrar/page.test.ts' -t 'links to password recovery'`

**C47** - `docs/api-map.md` lists the three routes and `docs/sequence-diagrams.md#recuperar-senha-us-04` shows the API only enqueuing and the lookup, the limit and the insert in the worker (Impact)
Proof: `go -C api test ./internal/adapters/in/http -run '^TestErrorCodesComplete$'`
Proof: `grep -q 'password_reset_request' docs/sequence-diagrams.md && grep -q '/api/password_resets/redemption' docs/api-map.md`

**C48** - The package comment of `cmd/worker` no longer says it will consume the queues "once the first job exists", and the worker starts the River client with the queues of `WORKER_QUEUES` alongside the health probes (Impact)
Proof: `tests/dev/dev_env_test.sh exec_health_ok`
Proof: `! grep -q 'once the first job exists' api/cmd/worker/main.go`

## Coverage

| Set (size) | Member -> proof | Unproven |
| --- | --- | --- |
| `POST /api/password_resets` statuses (4) | 202 C2 · 400 C5 · 403 C6 · 422 C4 | - |
| `POST /api/password_resets/verification` statuses (4) | 204 C20 · 400 C5 · 403 C6 · 404 C20 | - |
| `POST /api/password_resets/redemption` statuses (5) | 201 C21 · 400 C5 · 403 C6 · 404 C25 · 422 C26 | - |
| Landing doors (7) | 1 C1 · 2 C2 C3 · 3 C12 C16 C17 C28 · 4 C16 C18 · 5 C10 · 6 C14 · 7 C35 | - |
| Relations entities and constraints (4) | `password_resets` C1 · cascade on `user_id` C1 · `token_hash` unique C1 · token and expiry both or neither C1 | - |
| request job decision table (6) | under 3 C8 · at 2 C8 · at 3 C8 · old link leaves window C8 · no account C8 · race C9 | - |
| email job outcomes (3) | sent C10 · send failed, retried C11 · no row C13 | - |
| verification table (6) | fresh C19 · empty C19 · unknown C19 · expiry now C19 · expired C19 · used C19 | - |
| redemption outcomes (6) | success C21 · other sessions end C22 · other links used C23 · invalid link C25 · invalid password first C26 · race C27 | - |
| `email` field codes (3) | `required` C4 · `invalid_format` C4 · `too_long` C4 | - |
| `password` field codes (3) | `required` C26 · `too_short` C26 · `too_long` C26 | - |
| `WORKER_QUEUES` inputs (7) | C16, table-driven over all 7 | - |
| worker variables (4) | `WORKER_QUEUES` C16 · `SMTP_ADDR` C16 · `SMTP_FROM` C16 · `WEB_BASE_URL` C16 | - |
| River retention (3) | completed C17 · cancelled C17 · discarded C17 | - |
| job kinds (2) | `password_reset_request` C8 C12 C17 · `password_reset_email` C10 C12 C17 | - |
| T-03 states (5) | form C30 · loading C34 · field error C33 · sent C31 · sent again C32 | - |
| T-04 states (9) | verifying C35 · no token C36 · invalid link C36 · load failure C37 · form C41 · loading C34 · field error C39 · `404` on save C40 · saved C38 | - |
| Figma frames (4) | `8:283` C42 C45 · `31:1240` C42 C45 · `8:335` C42 C45 · `8:377` C42 C45 | - |
| startup config: worker variables and River client (2 assemblies) | `cmd/worker` C48 C15 · test harness C17 C28, both through one `jobs.NewClient` | - |

- Claims naming a status code, route or response shape: C2, C4, C5, C6, C7, C20, C21, C22, C24, C25, C26, C27 - each has a proof that crosses the HTTP boundary
- Decision tables (C8, C19, the redemption at C23 and C27) are proven at their own layer and crossed at the boundary (C2, C20, C25, C27)

## Test policy

ADR-0017 still leaves open how much of a decision table a proof must assert, and the rows of 0006
were not written into the repo's guidelines. These are the bar this build runs under, 0006's rows
plus one for jobs.

| Code | Required proofs | Coverage expectation |
| --- | --- | --- |
| Decides, pure (`config`: `WORKER_QUEUES` parsing) | one unit test at its own layer | one asserted case per input row |
| Decides, against the database (`app/account`: request limit, email job, verification, redemption) | one integration test against PostgreSQL 18 **and**, where a route reaches it, one crossing the HTTP boundary | one asserted case per row of the table at the use case; the boundary proves the status and body once per outcome |
| Job worker that decides nothing (`adapters/in/jobs`: decodes args, calls the use case) | one test through a River client on the test database | the job runs, its trace continues (C28), its config holds (C17) |
| Entry point that decides nothing (HTTP handlers of the three routes) | one at the boundary | accepted input, each rejected input, each error path |
| Outbound adapter (`adapters/out/smtp`) | one integration test against the compose image | one success, one failure |
| Screen | one Vitest + `jsdom` test per screen, plus the DEV screenshots | one asserted case per state of the plan's Observable, one arrangement test per Figma frame |

Evidence:

- `app/account` request job: account present or not, count against 3, window edge, race -> 6 rows -> decides, reached through a job
- `app/account` verification: 6 rows -> decides, reached across a boundary
- `app/account` redemption: validation before link, link state, 4 writes in one transaction, race -> decides, reached across a boundary
- `config` `WORKER_QUEUES`: 7 inputs, 3 outcomes -> decides
- closest analogue in the repo: `app/account` login limit and session lookup (0006 C17, C22), proven table-driven at the use case and once at the boundary

Cost: 4 table-driven tests at their own layer, 1 SMTP integration test, 2 screen test files, 1
token test and 2 DEV tests. Without these rows, the request limit and the verification table would
be proven only by the boundary path that happens to reach them.

## Swept

- validation: C4, C26 - email and password formats and bounds at the boundary, the password checked before the link; C5 for the malformed body
- failure modes: C8 (enqueue failure rolls back the insert), C11 (send failure fails the attempt), C37 (front-end load failure)
- idempotency: C11 - a retried email job overwrites the token, so only the last email's link works; C32 - asking again is a new request, bounded by C8; a redeemed link answers `404` the second time (C25)
- authorization: C6, C7 - the three routes are public by contract, cross-origin writes refused; the link token is the authorisation of verification and redemption (C19, C25)
- concurrency: C9 - two request jobs race to one row; C27 - two redemptions race to one success
- data lifecycle: C1 - links cascade with the account; C17 - finished jobs, holding the email, kept 7 days and then deleted; expired and used links are cleaned by item 0015
- dependency failure: C11, C14 - SMTP down fails the attempt and River retries at most 3 times; PostgreSQL down is the existing `500` and `/readyz` path
- state transitions: C8, C10, C19, C21, C23 - a link goes created without token -> token set -> used, or expires; it is never valid again after `used_at` (C20, C25)
- observability: C28, C29 - the trace crosses request to jobs, and the token, the link and the clear email stay out of logs and spans

## Handoff

- S1 = 38k, enters migrations, contract, domain, app, the postgres adapter and HTTP; S2 enters config, the jobs and smtp adapters and the DEV tests at 61k total; S3 = 71k; S4 = 86k; S5 = 96k; S6 enters `web` at 111k total, under the 150k budget - one builder
- Arithmetic: files the build reads or edits today, `wc -c` = 151 KB (~38k), plus the new files and tests estimated at ~290 KB (~73k)
- Mechanism: one builder (fits the budget)
- Closed: C1 to C14, C16 to C44, C46, C47; C15, C45 and C48's DEV proofs wait for the DEV ports (the user's own stack holds them)
- **Settled mid-build:** C20 and C25 compare 404 bodies in every field but `request_id` (byte-equal is impossible: it is each request's trace id); C35 and AC 29 use "…" for the `web-design-guidelines` rule of AC 38; the DEV proofs are called without the `test_` prefix, as the script's runner expects
- **Abandoned:** none
- **Round 2 fixes:** `.button-secondary` restores the focus ring on `:focus-visible` (its border is a box-shadow that hid it), proven for every bordered variant; C45's screenshots add the states with no frame: T-03 loading, T-04 verifying, loading and load failure (10 in all)
- **Door 4 renegotiated (user, 2026-10-28):** `SMTP_FROM` holds the address only and the smtp adapter fixes the name "IA Study"; the approved `IA Study <...>` value broke loading `.env` from the shell and from make, found by the DEV proof C15
- **Round 1 fixes:** C42 uses the Button variant Secondary of frame `31:1240` (added to the design system as `.button-secondary` with the file's `surface-hover`, `surface-pressed` and `border/strong` tokens), and asserts the chevron and the hint-and-button group; T-03 drops the placeholder (the frame's field is in the Filled state); T-04's verifying and load-failure states carry the "Nova senha" heading; C18 gains a proof of the values; the jobs tests wait for River's job_completed event instead of polling; C14 sends a non-ASCII subject; `docs/api-map.md` names the T-04 button "Salvar e entrar"
