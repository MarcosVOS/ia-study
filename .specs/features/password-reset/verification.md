# 0007 Recover password - verification

**Verdict**: FAIL
**Profile**: ui
**Diff range**: 69e08da..1bb881e19bbccc69f995197e5eee4f15d006ec20
**Round**: 1 - full
**Verifier**: independent sub-agent (author != verifier) - fresh context; did not write the plan, the checks or the code

Why FAIL, in order of weight:

1. **C42 contradicts the binding source.** Frame `31:1240` draws "Enviar de novo" as a `Button`
   instance with **Variant = Secondary** (white fill, border, dark label; read from the instance's
   properties in Figma). AC 25 says "secondary button" too. C42 writes `.button-ghost`, the screen
   renders `.button-ghost` (transparent, accent-coloured label) at
   `web/src/routes/(public)/esqueci-a-senha/+page.svelte:77`, and the test enshrines it at
   `web/src/routes/(public)/esqueci-a-senha/page.test.ts:105`. `web/src/lib/styles/app.css:141`
   ships only "Primary and Ghost", so there is no Secondary class to use: the design system port is
   missing a variant the frame uses.
2. **Three DEV proofs not run - blocked: DEV ports held by the user's stack.** C15
   (`exec_password_reset_mail`), C45 (`web_password_reset_screens`) and C48's
   `exec_health_ok` were not run on instruction, because the user's own compose stack holds the
   ports. AC 11 (email in Mailpit), the per-state screenshots of AC 37 and the worker's runtime
   start are therefore unproven at HEAD.
3. **C44: the `web-design-guidelines` review has open findings** (minor, listed below).
4. **C18: precision gap.** The claim names values (`WORKER_QUEUES=email=4`,
   `SMTP_ADDR=localhost:1025`, `WEB_BASE_URL=http://localhost:5173`); the proof
   `repo_env_example_matches` only compares the *set of names* `.env.example` defines with the set
   the code reads (`tests/dev/dev_env_test.sh:300-311`). No proof asserts a value.
5. Uncovered binding-source elements: the chevron icon of "Voltar ao login" (frames `8:283`,
   `31:1240`) and the grouping of `31:1240` (Title / Reenviar / Back) are asserted by no run proof.

Step 5 (walk the flow with the user) was not available to this sub-agent and did not run.

## Binding sources

All four frames were opened in the user's Chrome on 2026-10-28 (Figma file `XDERoAhkZwIy6XKTCa31Tk`,
page "Telas" `4:2`), each fitted to screen and the form column zoomed; the `31:1240` button
instance and its layer tree were inspected read-only (a variant dropdown was opened and closed with
Escape, nothing changed). The Svelte screens were compared against each.

| Source | Opened | Contradiction | Uncovered |
| --- | --- | --- | --- |
| Figma `8:283` T-03 Esqueci a senha | yes - `?node-id=8-283`, screenshot + zoom | none: title, text, field "E-mail", primary "Enviar link", "< Voltar ao login" match in copy, order and kind | chevron-left icon before "Voltar ao login" (code has it at `esqueci-a-senha/+page.svelte:56`, but `arrangement.ts:4` ignores `img` and C45 did not run) |
| Figma `31:1240` T-03 enviado | yes - `?node-id=31-1240`, screenshot + zoom + layer tree + instance properties | **C42 and the code use `.button-ghost`; the frame's "Enviar de novo" is `Button` Variant=Secondary** (AC 25 also says secondary) - `esqueci-a-senha/+page.svelte:77`, `page.test.ts:105` | the frame's grouping Form > {Title, Reenviar (hint + button), Back}: the code mirrors it (`.title`, `.again`), but C42 asserts flat document order only; chevron icon as above |
| Figma `8:335` T-04 Nova senha | yes - `?node-id=8-335`, screenshot + zoom | none: title, text, field "Senha nova" with "Mostrar" inside, helper "pelo menos 8 caracteres", primary "Salvar e entrar"; no back link in frame or code | - |
| Figma `8:377` T-04 link inválido | yes - `?node-id=8-377`, screenshot + zoom | none: title, text, primary "Pedir outro link" | - |
| Figma "Design System" `0:1` | partially - the Button component's variant list (Primary, Secondary, Ghost, Danger) read from the instance in `31:1240` | `web/src/lib/styles/app.css:141` ports Primary and Ghost only; Secondary (used by `31:1240`) and Danger are missing | Secondary button variant |
| `docs/wireframes.md` T-03, T-04 | yes - lines 185-247 | none with the checks; the wireframe says "Veja o spam ou" and omits T-04's subtitle, and the checks follow the Figma frames (user decision, plan Sources) | - |
| `docs/api-map.md#contas` | yes - lines 26-32, 122, 147 | none with the checks (routes, bodies, statuses match Surface); the trigger column still names the T-04 button "Salvar senha" where the frame says "Salvar e entrar" - doc drift, not a check contradiction | - |

The brand panel: both screens sit under `web/src/routes/(public)/`, so SvelteKit renders them inside
`web/src/routes/(public)/+layout.svelte:9-31` (the panel). Framework placement, read directly.

### `web-design-guidelines` review (C44, AC 38)

Guidelines fetched fresh from `vercel-labs/web-interface-guidelines/command.md`.

- `web/src/routes/(public)/esqueci-a-senha/+page.svelte:101` - placeholder `aluno@exemplo.com` does not end with `…` (rule: placeholders end with `…`) - **open**
- `web/src/routes/(public)/nova-senha/+page.svelte:78-85` - the verifying and load-failure states render no heading; the page has no `h1` in those states (rule: hierarchical headings) - **open**
- `web/src/routes/(public)/esqueci-a-senha/+page.svelte:102` - `autofocus`: allowed, AC 36 requires focus - not a finding
- loading copy ends with `…` (`nova-senha/+page.svelte:78`), submit stays enabled until the request starts and shows a spinner, errors inline with focus on the field, `autocomplete`/`name`/`type` set, `spellcheck="false"` on the email, `img` with `width`/`height` and `alt=""`, `text-wrap: balance` on headings, long email wraps (`overflow-wrap: anywhere`) - pass

## Checks

Go proofs: one invocation over 7 packages,
`go -C api test ./migrations ./internal/adapters/in/http ./internal/app/account ./internal/adapters/out/postgres ./internal/adapters/out/smtp ./internal/config ./internal/adapters/in/jobs -count=1 -v -run '^(TestPasswordResetsMigrationSchema|...|TestSecretsNotInTelemetry)$'`
exit 0, every named test and subtest listed `--- PASS` (49 PASS lines, 0 FAIL). Web proofs: one
`vitest run` over the 4 files with one `-t` alternation, exit 0, 18 named tests passed.

| Check | Claim | Proof run | Evidence | Result |
| --- | --- | --- | --- | --- |
| C1 | migration columns, constraints, index, behaviour, down | `TestPasswordResetsMigrationSchema`, `TestPasswordResetsMigrationDown` PASS | `api/migrations/password_resets_test.go:28` `slices.Equal(got, want)` (6 columns), `:40` constraints incl. `ON DELETE CASCADE`, `UNIQUE (token_hash)`, CHECK; `:50` index `(user_id, created_at)`; `:83` refused inserts; `:88` cascade count 0; `:99` only `users` left after down | PASS |
| C2 | 202 empty both ways; one job, queue email, 3 attempts, normalised args; no password_resets | `TestCreatePasswordReset/accepted` PASS | `api/internal/adapters/in/http/password_resets_test.go:86` `r.code != 202 \|\| len(r.body) != 0`; `:115-116` kind/queue/attempts/`maps.Equal(j.args, {"email": wantEmails[i]})` with `ana@x.com`; `:120` password_resets 0 | PASS |
| C3 | same statements with and without account | `TestRequestPasswordReset/same_statements` PASS | `api/internal/app/account/password_reset_test.go:56-58` calls equal `["Jobs","Enqueue password_reset_request"]` for both emails | PASS |
| C4 | 422 email required/invalid_format/too_long, no job | `TestCreatePasswordReset/validation_failed` PASS | `password_resets_test.go:137-138` `checkProblem(..., 422, ValidationFailed)` and `(*errs)[0].Field != "email" \|\| Code != c.code`; `:142` river_job 0 | PASS |
| C5 | 400 malformed on three routes, nothing changed | `TestPasswordResetRoutes/malformed` PASS | `password_resets_test.go:156` `checkProblem(t, path, r, 400, MalformedRequest)`; `:158`, `:161` | PASS |
| C6 | 403 cross-site on three routes, nothing changed | `TestCrossOrigin/password_resets` PASS | `api/internal/adapters/in/http/accounts_test.go:565` `403, CrossOriginRequest`; `:568` river_job 0; password, used links and sessions unchanged in the next lines | PASS |
| C7 | contract lists 3 public ops with Surface statuses; generated code matches; no 401 | `TestPublicOperations`, `TestContractSecurity` PASS; `scripts/check-generated.sh` "Generated code is up to date." exit 0 | `accounts_test.go:489` public list; `:513` `slices.Equal(got, wantCodes)` for the three status sets; `:458` public op answering 401 fails | PASS |
| C8 | request job decision table at the use case | `TestRunPasswordResetRequest` (6 table rows + enqueue_failure_rolls_back) PASS | `password_reset_test.go:134-139` table (0, 2, 3, 2+1 old, no account, normalised); `:151` inserted == want; `:154` email jobs == want; `:158-160` new row null token and job naming it; `:173` rollback leaves 0 | PASS |
| C9 | two concurrent request jobs leave 3 rows, 1 email job | `TestRunPasswordResetRequest/concurrent` PASS | `password_reset_test.go:191` `n != 3`; `:194` email jobs `!= 1` | PASS |
| C10 | token committed before send, T+1h, message fields, link form, sha256 | `TestSendPasswordResetEmail/sent` PASS | `password_reset_test.go:248` read in `onSend` (separate pool connection); `:259-260` To, Subject, sentence; `:210` line regex `^http://localhost:5173/nova-senha#token=[A-Za-z0-9_-]{43}$`; `:267` stored == sha(token); `:270` `expires.Equal(at.Add(time.Hour))` | PASS |
| C11 | failed send errors; retry overwrites hash and expiry; old token dead | `TestSendPasswordResetEmail/retry_overwrites` PASS | `password_reset_test.go:280` error on failing mailer; `:298` hash and expiry differ; `:302` sent link hashes to stored; `:305` first hash matches 0 rows | PASS |
| C12 | Enqueue queue email, max_attempts 3, traceparent | `TestEnqueue/insert_options` PASS | `api/internal/adapters/out/postgres/unit_of_work_test.go:335-338` want `"password_reset_email email 3 " + wantParent` (and request), `slices.Equal(got, want)` | PASS |
| C13 | no row -> nil, 0 sends | `TestSendPasswordResetEmail/no_row` PASS | `password_reset_test.go:312` nil; `:315` `len(e.mail.sent) != 0` | PASS |
| C14 | smtp adapter against mailpit; closed port errors | `TestSend` (+`closed_port`) PASS | `api/internal/adapters/out/smtp/smtp_test.go:81` From; `:84` To; `:87` Subject; `:90` text equal; `:99` error on closed port. Note: the subject is ASCII, so the Q-encoding of a non-ASCII subject (`smtp.go:82`) is not exercised | PASS |
| C15 | `make dev`: email in Mailpit in 10 s | not run - blocked: DEV ports held by the user's stack | no evidence at HEAD | NOT RUN |
| C16 | LoadWorker variables and WORKER_QUEUES table | `TestLoadWorker`, `TestWorkerQueues` PASS | `api/internal/config/config_test.go:128` values; `:134` each unset var named in the error; `:147` `email=4`, `email=4,documents=2`; `:153` 5 invalid inputs error naming `WORKER_QUEUES` | PASS |
| C17 | River config queues, 7-day retention x3, both workers | `TestClientConfig` PASS | `api/internal/adapters/in/jobs/jobs_test.go:132` queues; `:136` three retentions == week; `:149` a request ends in one email (both workers registered) | PASS |
| C18 | `.env.example` values; app worker `SMTP_ADDR=mailpit:1025` | `repo_env_example_matches` PASS, `compose_app_worker_mail` PASS | `tests/dev/dev_env_test.sh:627` asserts `SMTP_ADDR: mailpit:1025`; `tests/dev/dev_env_test.sh:304-311` compares variable **names** only - no proof asserts `WORKER_QUEUES=email=4`, `SMTP_ADDR=localhost:1025` or `WEB_BASE_URL=http://localhost:5173` (they are in `.env.example:20-26` by reading) | GAP (precision) |
| C19 | verification table at the use case, clock fixed | `TestVerifyPasswordReset` (account) PASS | `password_reset_test.go:338-345` fresh `T+1s`, empty, unknown, `T`, `T-1s`, used; `:347` fresh nil; `:350` no row written; `:354` each `errors.Is(err, ErrPasswordResetInvalid)` | PASS |
| C20 | 204 fresh; 404 bodies equal but request_id | `TestVerifyPasswordReset` (http) PASS | `password_resets_test.go:176` 204 and empty; `:182` `404, PasswordResetInvalid` x4; `:185` `sameProblem` (`:60` deletes `request_id`, `:65` `maps.Equal`) | PASS |
| C21 | 201 `{id,email}`, cookie, Argon2id, used_at | `TestRedeemPasswordReset/created` PASS | `password_resets_test.go:199` `checkUserBody` id == link's user; `:202` `checkSessionCookie`; `:204` Verify + `phcHash` regex `:20`; `:207` used 1 | PASS |
| C22 | old cookies 401, new 200, other user's 200 | `TestRedeemPasswordReset/ends_other_sessions` PASS | `password_resets_test.go:223` `401, Unauthenticated` for both; `:225` new 200; `:228` other user 200 | PASS |
| C23 | other unused links used; another user's untouched | `TestRedeemPasswordReset/marks_other_links_used` PASS | `password_reset_test.go:383` user's unused 0; `:386` other user's unused 1 | PASS |
| C24 | login new 201, old 401 invalid_credentials | `TestRedeemPasswordReset/login_after` PASS | `password_resets_test.go:240` 201; `:243` `401, InvalidCredentials` | PASS |
| C25 | 4 invalid tokens 404, same body but request_id, nothing changed | `TestRedeemPasswordReset/invalid_link` PASS | `password_resets_test.go:257` `404, PasswordResetInvalid`; `:260` `sameProblem`; `:261` hash unchanged; `:264` sessions count unchanged | PASS |
| C26 | 422 password codes, nothing changed, 422 before 404 | `TestRedeemPasswordReset/validation_failed` PASS | `password_resets_test.go:281-284` cases incl. unknown token + 7 chars; `:288-289` 422 with `{password, code}`; `:293` nothing changed | PASS |
| C27 | concurrent redemptions: one 201, one 404, winner's hash | `TestRedeemPasswordReset/concurrent` (account and http) PASS | `password_reset_test.go:407` one nil and one `ErrPasswordResetInvalid`; `:414` hash verifies winner; `password_resets_test.go:317` one 201 one 404; `:320` | PASS |
| C28 | job spans share request trace; first job parent = request span | `TestTracePropagation` PASS | `jobs_test.go:188` both trace ids == request's; `:192` first job's parent == request span id | PASS |
| C29 | token, link, clear email absent from logs/spans; masked email present | `TestSecretsNotInTelemetry` (jobs) PASS | `jobs_test.go:241` logs non-empty; `:245` none of token/link/email in logs + span names/attrs/events; `:249` `redact.Email(email)` present | PASS |
| C30 | T-03 form copy, focus, link | vitest `renders the form` PASS | `web/src/routes/(public)/esqueci-a-senha/page.test.ts:26` h1; `:27` text; `:28` `activeElement` is the email input; `:30` href `/entrar` | PASS |
| C31 | T-03 sent view copy | `shows the sent view` PASS | `esqueci-a-senha/page.test.ts:37-41` heading, `sentText` (`:20-21`), hint, button, link; `:42` form gone | PASS |
| C32 | "Enviar de novo" re-sends same body, keeps view | `sends again` PASS | `esqueci-a-senha/page.test.ts:55` second body `{email: 'aluno@exemplo.com'}`; `:57` heading kept | PASS |
| C33 | T-03 422 messages per code | `shows the field error` PASS | `esqueci-a-senha/page.test.ts:62-64` cases; `:70` `description(emailInput())` == want | PASS |
| C34 | T-03 and T-04 buttons disabled while pending | `disables the button while pending` x2 PASS | `esqueci-a-senha/page.test.ts:82` true then `:84` false; `web/src/routes/(public)/nova-senha/page.test.ts:146`, `:148` | PASS |
| C35 | replaceState before fetch, body `{token}`, "Verificando o link…" | `drops the token from the address and verifies it` PASS | `nova-senha/page.test.ts:45` `replace` called; `:46` address at fetch has no `#`; `:50` body `{token: 'abc'}`; `:51` loading text | PASS |
| C36 | invalid state on 404 and on no token (no request) | `shows the invalid link state` PASS | `nova-senha/page.test.ts:28-31` heading, text, link href `/esqueci-a-senha`, no field; `:66` 0 requests without token | PASS |
| C37 | 500 and network error -> message + retry | `retries after a load failure` PASS | `nova-senha/page.test.ts:77` and `:81` alert text after each failure; `:83-84` third request with token | PASS |
| C38 | 201 -> `/` | `goes to T-05 when saved` PASS | `nova-senha/page.test.ts:107` `goto` called with `'/'` | PASS |
| C39 | T-04 422 messages per code | `shows the field error` PASS | `nova-senha/page.test.ts:114-116` cases; `:123` description contains want | PASS |
| C40 | 404 on save -> invalid state | `shows the invalid link state after saving` PASS | `nova-senha/page.test.ts:135` `expectInvalidState()`; `:136` no navigation | PASS |
| C41 | T-04 form copy, type, autocomplete, Mostrar, hint, button | `renders the form` PASS | `nova-senha/page.test.ts:92-99` | PASS |
| C42 | arrangement of the four frames | `follows the Figma frames` x2 PASS | `esqueci-a-senha/page.test.ts:91-97` (8:283), `:101-107` (31:1240) asserts **`button-ghost Enviar de novo`**; `nova-senha/page.test.ts:156-161`, `:169-173`. The claim itself contradicts frame `31:1240` (Variant=Secondary) - green proof, wrong claim | FAIL (contradicts binding source) |
| C43 | no colour/length literal outside `var()` | `password reset screens use only tokens` PASS | `web/src/lib/styles/tokens.test.ts:25-26` both regexes `toBeUndefined()` over both screens | PASS |
| C44 | lint, check, design review with no open finding | `npm run lint` exit 0; `npm run check` 0 errors 0 warnings | review recorded above: 2 open findings, `esqueci-a-senha/+page.svelte:101`, `nova-senha/+page.svelte:78-85` | FAIL (review findings open) |
| C45 | DEV screenshots per state at 1440x900 | not run - blocked: DEV ports held by the user's stack | no screenshots at HEAD; the frame comparison in Binding sources was made against the Svelte source, not a rendered screen | NOT RUN |
| C46 | T-01 and T-02 links render T-03 | `links to password recovery` PASS (+ `criar-conta/page.test.ts` run separately, 6 PASS) | `web/src/routes/(public)/entrar/page.test.ts:90` href; `:92` route file exists; T-01 half held by the pre-existing `web/src/routes/(public)/criar-conta/page.test.ts:81`, not by the named proof | PASS |
| C47 | api-map lists the routes; sequence diagram shows enqueue-only | `TestErrorCodesComplete` PASS; grep exit 0 | `accounts_test.go:592`; `docs/sequence-diagrams.md:124` "cria job password_reset_request" (absent at 69e08da, so the grep is not vacuous); `docs/api-map.md:26-28` | PASS |
| C48 | worker comment updated; River client starts with health probes | grep proof exit 0; `exec_health_ok` not run - blocked: DEV ports held by the user's stack | `api/cmd/worker/main.go:1-2` new comment; `:59` `jobs.NewClient(pool, jobs.Options{Queues: cfg.Queues, ...})`; `:87` `queue.Start(ctx)` - read, not run | NOT RUN |

## Coverage

Recomputed from the authority of each set, not from the checks' table.

| Set (size) | Recomputed from | Member -> proof | Unproven |
| --- | --- | --- | --- |
| `POST /api/password_resets` statuses (4) | `openapi.yaml`, asserted at `accounts_test.go:513` | 202 C2 · 400 C5 · 403 C6 · 422 C4 | - |
| `.../verification` statuses (4) | same | 204 C20 · 400 C5 · 403 C6 · 404 C20 | - |
| `.../redemption` statuses (5) | same | 201 C21 · 400 C5 · 403 C6 · 404 C25 · 422 C26 | - |
| Landing doors (7) | plan Landing | 1 C1 · 2 C2 C3 · 3 C12 C16 C17 C28 · 4 C16 · 5 C10 · 6 C14 · 7 C35 | - |
| Relations constraints (4) | plan Relations, migration `00004_password_resets.sql:7-15` | table, cascade, unique, both-or-neither: C1 | - |
| request job outcomes (6) | `app/account/password_reset.go:139-151` branches | not found, count error/limit, under limit, insert, enqueue, rollback: C8 · race C9 | - |
| email job outcomes (3) | `password_reset.go:168-186` | sent C10 · send failed C11 · no row C13 | - |
| verification outcomes (6) | `password_reset.go:47-63`, `user.go` `Valid` | fresh, empty, unknown, expires=now, expired, used: C19 (use case) · C20 (boundary, 4 of them) | - |
| redemption outcomes (6) | `password_reset.go:68-116` | C21 C22 C23 C25 C26 C27 | - |
| `email` / `password` field codes (3 + 3) | `domain/user` validators | C4 · C26 | - |
| `WORKER_QUEUES` inputs (7) | `config.go` `parseQueues` | C16, all 7 | - |
| worker variables (4) | `config.go:75-83` | C16 (names); `.env.example` values unasserted (C18) | `.env.example` values of `WORKER_QUEUES`, `SMTP_ADDR`, `WEB_BASE_URL` |
| River retention (3) | `jobs.go:50-52` | C17 | - |
| job kinds (2) | `password_reset.go:23-32` | C8 C10 C12 C17 | - |
| Figma frames (4) | the Figma file (binding), not the code | `8:283` C42 · `31:1240` C42 (contradicted) · `8:335` C42 · `8:377` C42; C45 not run for any | `31:1240` (button variant contradicted; grouping unasserted); per-frame visual comparison (C45 blocked) |
| T-04 states (9) | `nova-senha/+page.svelte:20` view union + submit outcomes | verifying C35 · no token C36 · invalid C36 · load failure C37 · form C41 · loading C34 · field error C39 · 404 on save C40 · saved C38 | - |
| T-03 states (5) | `esqueci-a-senha/+page.svelte` | form C30 · loading C34 · field error C33 · sent C31 · sent again C32 | - |
| startup assemblies (2) | `api/cmd/worker/main.go:51-63` read directly; test harness `jobs_test.go:79` | test harness C17 C28 C29 · `cmd/worker` constructed by reading `main.go:59`, never run (C48 DEV blocked) | `cmd/worker` runtime start |

## Test policy rows

| Row | Files it classifies | Required proof | Expectation met |
| --- | --- | --- | --- |
| Decides, pure | `config/config.go` `parseQueues` | unit test, one case per input | yes - `config_test.go:147`, `:153`, 7 inputs |
| Decides, against the database | `app/account/password_reset.go` | PG18 integration + boundary once per outcome | yes - C8 C9 C10 C11 C13 C19 C23 C27 at the use case; C2 C20 C21 C22 C24 C25 C26 C27 at HTTP |
| Job worker that decides nothing | `adapters/in/jobs/jobs.go` | one test through a River client on the test DB | yes - `jobs_test.go:79-90`; note the proofs wait by polling a background client (`jobs_test.go:111-121`, `time.Sleep(50ms)`), which the checks' proof conventions say jobs are "never" run by |
| Entry point that decides nothing | `adapters/in/http/password_resets.go` | boundary: accepted, each rejected input, each error path | yes - C2 C4 C5 C6 C20 C21 C25 C26 |
| Outbound adapter | `adapters/out/smtp/smtp.go` | integration vs compose image, success + failure | yes - `smtp_test.go:63-92`, `:99` |
| Screen | `esqueci-a-senha/+page.svelte`, `nova-senha/+page.svelte` | Vitest per screen + DEV screenshots; one case per state, one arrangement test per frame | not met - DEV screenshots not run (blocked); the `31:1240` arrangement test asserts the wrong button variant |

Swept rows resolving to **existing**, read against the code: the cross-origin guard and `security: []`
(C6, C7) are exercised by `accounts_test.go:565` and `:458`; the `500`/`/readyz` path on PostgreSQL
down is unchanged by this diff (`cmd/worker/main.go` keeps the `postgres` health check). Both hold.

## Faults injected

Scratch worktree `/Users/marck/.claude/jobs/c92ffd34/tmp/verify-scratch` at HEAD; real-tree
`git status --porcelain` empty before and after (compared with `cmp`: identical); scratch removed
with `git worktree remove --force`. No `git stash`.

| Mutation | Location | Killed |
| --- | --- | --- |
| drop `FOR UPDATE` from the users row lock of the request job | `api/internal/adapters/out/postgres/db/users.sql.go:210` | yes - `TestRunPasswordResetRequest/concurrent` failed 3/3 runs: "password_resets 4, want 3" |
| limit bound `n >= MaxPasswordResets` -> `n >` | `api/internal/app/account/password_reset.go:144` | yes - `TestRunPasswordResetRequest/3_links` "inserted 1 links, want 0" |
| skip `DeleteSessions` in redemption | `api/internal/app/account/password_reset.go:99` | yes - `TestRedeemPasswordReset/ends_other_sessions` (http) old sessions 200, want 401 |
| `maxAttempts` 3 -> 1 in Enqueue | `api/internal/adapters/out/postgres/unit_of_work.go:85` | yes - `TestEnqueue/insert_options` got `email 1`, want `email 3` |
| remove `history.replaceState` in T-04 | `web/src/routes/(public)/nova-senha/+page.svelte:30` | yes - `drops the token from the address and verifies it`: "expected replaceState to be called at least once" |

## Mid-build amendments ("Settled mid-build")

- **C20/C25, bodies equal except `request_id`: legitimate.** `api/internal/adapters/in/http/problem.go:56`
  sets `request_id` to each request's trace id, so byte-equal bodies cannot exist; the excluded field
  carries no information about the link, so the anti-oracle intent of AC 13 is preserved.
  `sameProblem` (`password_resets_test.go:52-69`) compares every other field.
- **"…" in C35 and AC 29: legitimate, but it edits the approved plan.** The guideline AC 38 adopts
  requires loading copy to end with `…`, so the two criteria conflicted and the build resolved it the
  only way both can hold. It rewrote the text of `plan.md` AC 29 without the user seeing it (and left
  nested parentheses there); the user should confirm it.
- **DEV proofs without the `test_` prefix: legitimate, mechanical.** The runner at
  `tests/dev/dev_env_test.sh` (end of file) calls `test_$name` itself, so the original proof lines
  would have resolved to `test_test_...` and exited 2. No claim changed.

## Gate

- Go: one invocation over 7 packages - 49 PASS lines (every named test and subtest), 0 failed, exit 0
- Web: one vitest invocation over 4 files - 18 passed, 0 failed (4 skipped, unnamed T-02 tests); `criar-conta/page.test.ts` 6 passed
- `npm run lint` exit 0; `npm run check` 0 errors, 0 warnings; `scripts/check-generated.sh` exit 0
- DEV static: `repo_env_example_matches` PASS, `compose_app_worker_mail` PASS
- DEV not run (blocked: DEV ports held by the user's stack): `exec_password_reset_mail`, `web_password_reset_screens`, `exec_health_ok`
