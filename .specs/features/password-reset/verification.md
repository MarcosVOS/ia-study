# 0007 Recover password - verification

**Verdict**: FAIL
**Profile**: ui
**Diff range**: 69e08da..037c8c5
**Round**: 2 - scoped
**Verifier**: independent sub-agent (author != verifier) - fresh context; did not write the plan, the checks, the code or the round 1 report

Scope of this round: the fix diff `1bb881e..037c8c5` (`3895e4f`, `e8abc31`, `037c8c5`) and every
round-1 verdict that was not PASS (C42 FAIL, C44 FAIL, C18 GAP, C15/C45/C48 NOT RUN, the uncovered
chevron and grouping of `31:1240`, the unproven `.env.example` values and `cmd/worker` runtime, the
jobs-test polling breach). Every proof of all 48 checks was re-run at `037c8c5`, including the three
DEV proofs. Sections say `verified at 037c8c5` or `carried from 1bb881e`.

Why FAIL, in order of weight:

1. **The new `.button-secondary` removes the keyboard focus ring (C44, binding source `0:1`).**
   `web/src/lib/styles/app.css:168-172` sets `box-shadow: inset 0 0 0 1px var(--color-border-strong)`
   with the same specificity (0,1,0) as the global `:focus-visible { outline: none; box-shadow:
   var(--focus-ring) }` at `app.css:139-142`, and it comes later, so it wins. Proven in headless Chrome
   against a copy of `app.css` whose `:focus-visible` selector was renamed to `.fv` (same specificity,
   same position): Primary computes `rgb(255,255,255) 0 0 0 2px, rgb(43,71,176) 0 0 0 4px` (the ring),
   Secondary computes `rgb(207,200,186) 0 0 0 1px inset` (no ring). "Enviar de novo" on T-03 sent
   therefore has no visible focus: a `web-design-guidelines` finding (visible focus on interactive
   elements), and the Figma Button set draws a "Secondary, Focus" variant (seen in the layer list of
   the Button set on page `0:1`) that the port does not render. No proof asserts focus styling, so
   every check stayed green.
2. **C45 covers 6 of the states it names.** `tests/dev/dev_env_test.sh:663-680` captures T-03 form,
   field error and sent, and T-04 form, field error and invalid. The claim also names the frameless
   loading and load-failure states (and T-04's verifying state is one of the plan's Observable
   states); none is captured, so they are unproven by C45.

Step 5 (walk the flow with the user) was not available to this sub-agent and did not run.

## Binding sources

Step 1 re-run only where the fix touched the interface (T-03 sent, T-03 form field, T-04 verifying
and load-failure headings, the Button set), verified at 037c8c5; the other rows carried from 1bb881e.
Figma opened read-only in a new tab of the user's Chrome on 2026-10-28 (14 browser actions, tab
closed afterwards; no `mcp__figma__*` tool used).

| Source | Opened | Contradiction | Uncovered |
| --- | --- | --- | --- |
| Figma `0:1` Button set, `Secondary, Default` (`4:94`) | yes - selected in the Button set, properties panel read | none: fill `color/bg/surface`, stroke `color/border/strong` 1 px Inside, label `color/text/primary`, radius 10 - matches `app.css:168-171` (`--color-bg-surface`, inset 1px `--color-border-strong`, `--color-text-primary`, `.button` radius `--radius-md` = 10px at `app.css:66`, `:153`) | - |
| Figma `0:1` `Secondary, Hover` (`?node-id=26-563`) | yes - properties panel read | none: fill `color/bg/surface-hover`, stroke `color/border/strong` 1 Inside, radius 10 - matches `app.css:173-175` (stroke kept from the base rule) | - |
| Figma `0:1` `Secondary, Pressed` (`?node-id=26-566`) | yes - properties panel read | none: fill `color/bg/surface-pressed`, stroke `color/border/input` 1 Inside - matches `app.css:176-179` | - |
| Figma `0:1` `Secondary, Focus` (layer list of the Button set) | yes - listed in the layers panel; drawn with the 2-ring focus treatment like the other Focus variants | **the code renders no focus ring on `.button-secondary`**: `app.css:170` overrides `:focus-visible` at `app.css:141` (headless Chrome probe, see verdict item 1) | `Secondary, Focus` state: no check covers focus styling |
| Figma variables `bg/surface-hover = paper/100`, `bg/surface-pressed = paper/200`, `border/strong = paper/300` | not opened this round (browser budget); token names confirmed on the variants above; the paper aliases taken from the orchestrator's 2026-10-28 read | none against `app.css:33-34`, `:49` (`paper-100`, `paper-200`, `paper-300`) | - |
| Figma `31:1240` T-03 enviado, instance `31:1297` | yes - `?node-id=31-1297`, properties panel and canvas | none: `Button` Variant=Secondary, State=Default, Label "Enviar de novo", no icon, 360 Fill x 40; hint above it, "< Voltar ao login" below. Code `esqueci-a-senha/+page.svelte:75-80` (`.again` group, `button-secondary wide`); DEV screenshot `T-03-sent.png` matches in order, grouping, fill, border and label colour | - |
| Figma `8:283` T-03 (TextField `8:314` State=Filled, value aluno@exemplo.com) | carried from 1bb881e (frame); the field state from the orchestrator's read, not reopened | none: the placeholder is gone (`3895e4f`); the frame's Filled value is example data, and the DEV screenshot shows the empty focused field | - |
| Figma `8:335` T-04 Nova senha | carried from 1bb881e | none; the verifying and load-failure states now carry the "Nova senha" heading (`nova-senha/+page.svelte:79`, `:84`), following this frame | - |
| Figma `8:377` T-04 link inválido | carried from 1bb881e | none | - |
| `docs/wireframes.md`, `docs/api-map.md#contas` | carried from 1bb881e; `docs/api-map.md` now names the T-04 button "Salvar e entrar" (fix diff) | none | - |

### DEV screenshots against the frames (C45), verified at 037c8c5

Six PNGs from `web_password_reset_screens` at 1440 x 900, in
`/Users/marck/.claude/jobs/c92ffd34/tmp/verify-shots/`, each read and compared:

- `T-03-form.png` vs `8:283`: brand panel left, form column right; title, text, "E-mail" field, primary "Enviar link", chevron + "Voltar ao login". Difference: the field is empty and focused where the frame shows the Filled example value - expected.
- `T-03-sent.png` vs `31:1240`: title, text with the typed email, hint, white Secondary "Enviar de novo" full width with a 1 px warm border, chevron + "Voltar ao login". No difference found.
- `T-03-field-error.png` (no frame; nearest `8:283` + TextField Error): red field border, "Informe um e-mail válido." under the field. Follows the nearest drawn state.
- `T-04-form.png` vs `8:335`: title, text, "Senha nova" with "Mostrar" inside, helper, primary "Salvar e entrar". No difference found.
- `T-04-field-error.png` (no frame): the error "A senha precisa ter pelo menos 8 caracteres." and the helper "pelo menos 8 caracteres" both show under the field. Difference listed; whether the design system's TextField Error state replaces the helper was not opened this round.
- `T-04-invalid.png` vs `8:377`: title, text, primary "Pedir outro link". No difference found.
- Not captured: T-03 loading, T-04 verifying, T-04 loading, T-04 load failure (gap 2).

### `web-design-guidelines` review (C44, AC 38), verified at 037c8c5

- round 1 `esqueci-a-senha/+page.svelte:101` placeholder without `…` - **closed**: the placeholder was removed (`3895e4f`)
- round 1 `nova-senha/+page.svelte:78-85` no heading in the verifying and load-failure states - **closed**: `<h1>Nova senha</h1>` at `:79` and `:84`, asserted at `nova-senha/page.test.ts:52`, `:79`
- `web/src/lib/styles/app.css:168-172` - `.button-secondary` replaces the global focus ring (`app.css:139-142`), so the "Enviar de novo" button has no visible keyboard focus (rule: interactive elements need a visible focus state) - **open**
- `.button-secondary` hover and active states, disabled shared with `.button:disabled`, spinner with `alt=""` and `width`/`height` - pass

## Checks

Proofs verified at 037c8c5, all re-run. Citations refreshed for the files the fix touched
(`esqueci-a-senha/page.test.ts`, `nova-senha/page.test.ts`, `smtp_test.go`, `config_test.go`,
`jobs_test.go`, `dev_env_test.sh`); citations in untouched files carried from 1bb881e (those files
are unchanged in `1bb881e..037c8c5`, so their line numbers hold).

Go proofs: one invocation over 7 packages,
`go -C api test ./migrations ./internal/adapters/in/http ./internal/app/account ./internal/adapters/out/postgres ./internal/adapters/out/smtp ./internal/config ./internal/adapters/in/jobs -count=1 -v -run '^(TestPasswordResetsMigrationSchema|TestPasswordResetsMigrationDown|TestCreatePasswordReset|TestRequestPasswordReset|TestPasswordResetRoutes|TestCrossOrigin|TestPublicOperations|TestContractSecurity|TestRunPasswordResetRequest|TestSendPasswordResetEmail|TestEnqueue|TestSend|TestLoadWorker|TestWorkerQueues|TestClientConfig|TestVerifyPasswordReset|TestRedeemPasswordReset|TestTracePropagation|TestSecretsNotInTelemetry|TestErrorCodesComplete)$'`
- exit 0, 49 `--- PASS` lines, 0 `--- FAIL`; every named test and subtest listed individually.
Web proofs: one `vitest run` over 5 files (`esqueci-a-senha`, `nova-senha`, `tokens`, `entrar`,
`criar-conta`), `--reporter=verbose`, exit 0, 28 passed, each named test listed.

| Check | Claim | Proof run | Evidence | Result |
| --- | --- | --- | --- | --- |
| C1 | migration columns, constraints, index, behaviour, down | `TestPasswordResetsMigrationSchema`, `TestPasswordResetsMigrationDown` PASS | carried from 1bb881e: `api/migrations/password_resets_test.go:28` `slices.Equal(got, want)`; `:40` constraints; `:50` index; `:83` refused inserts; `:88` cascade; `:99` down | PASS |
| C2 | 202 empty both ways; one job, queue email, 3 attempts, normalised args; no password_resets | `TestCreatePasswordReset/accepted` PASS | carried: `api/internal/adapters/in/http/password_resets_test.go:86` `r.code != 202 \|\| len(r.body) != 0`; `:115-116` kind/queue/attempts/`maps.Equal(j.args, ...)`; `:120` password_resets 0 | PASS |
| C3 | same statements with and without account | `TestRequestPasswordReset/same_statements` PASS | carried: `api/internal/app/account/password_reset_test.go:56-58` calls equal `["Jobs","Enqueue password_reset_request"]` | PASS |
| C4 | 422 email required/invalid_format/too_long, no job | `TestCreatePasswordReset/validation_failed` PASS | carried: `password_resets_test.go:137-138` `checkProblem(..., 422, ValidationFailed)`, field/code; `:142` river_job 0 | PASS |
| C5 | 400 malformed on three routes, nothing changed | `TestPasswordResetRoutes/malformed` PASS | carried: `password_resets_test.go:156` `checkProblem(t, path, r, 400, MalformedRequest)` | PASS |
| C6 | 403 cross-site on three routes, nothing changed | `TestCrossOrigin/password_resets` PASS | carried: `api/internal/adapters/in/http/accounts_test.go:565` `403, CrossOriginRequest`; `:568` river_job 0 | PASS |
| C7 | contract: 3 public ops, Surface statuses, generated code matches, no 401 | `TestPublicOperations`, `TestContractSecurity` PASS; `scripts/check-generated.sh` exit 0 "Generated code is up to date." | carried: `accounts_test.go:489`, `:513` `slices.Equal(got, wantCodes)`, `:458` | PASS |
| C8 | request job decision table | `TestRunPasswordResetRequest` (6 rows + enqueue_failure_rolls_back) PASS | carried: `password_reset_test.go:151` inserted == want; `:154` jobs == want; `:158-160`; `:173` rollback | PASS |
| C9 | concurrent request jobs: 3 rows, 1 email job | `TestRunPasswordResetRequest/concurrent` PASS | carried: `password_reset_test.go:191` `n != 3`; `:194` | PASS |
| C10 | token committed before send, T+1h, message, link, sha256 | `TestSendPasswordResetEmail/sent` PASS | carried: `password_reset_test.go:248`, `:259-260`, `:210` link regex, `:267`, `:270` | PASS |
| C11 | failed send errors; retry overwrites; old token dead | `TestSendPasswordResetEmail/retry_overwrites` PASS | carried: `password_reset_test.go:280`, `:298`, `:302`, `:305` | PASS |
| C12 | Enqueue: queue email, max_attempts 3, traceparent | `TestEnqueue/insert_options` PASS | carried: `api/internal/adapters/out/postgres/unit_of_work_test.go:335-338` `slices.Equal(got, want)` | PASS |
| C13 | no row -> nil, 0 sends | `TestSendPasswordResetEmail/no_row` PASS | carried: `password_reset_test.go:312`, `:315` `len(e.mail.sent) != 0` | PASS |
| C14 | smtp vs mailpit: From `IA Study <SMTP_FROM>`, To, UTF-8 Subject, text; closed port errors | `TestSend` (+`closed_port`) PASS | verified at 037c8c5: `api/internal/adapters/out/smtp/smtp_test.go:57` `New(addr, "nao-responda@iastudy.local")`; `:82` `got.From != (address{"IA Study", "nao-responda@iastudy.local"})`; `:85` To; `:88` `got.Subject != msg.Subject` with the non-ASCII subject of `:63`; `:91` text; `:100` error on closed port | PASS |
| C15 | `make dev`: email in Mailpit in 10 s, subject, link | `tests/dev/dev_env_test.sh exec_password_reset_mail` exit 0 "PASS: exec_password_reset_mail" | verified at 037c8c5: `tests/dev/dev_env_test.sh:608` sign-up 201; `:611` 202; `:613-618` 40 x 0.25 s search in Mailpit; `:621` Subject = "Redefinir sua senha do IA Study"; `:622` text line starts `http://localhost:5173/nova-senha#token=` | PASS |
| C16 | LoadWorker variables; WORKER_QUEUES table | `TestLoadWorker`, `TestWorkerQueues` PASS | verified at 037c8c5: `api/internal/config/config_test.go:128-129` values incl. `c.SMTPFrom != "nao-responda@iastudy.local"`; `:132-135` each unset var named; `TestWorkerQueues` cases carried (`:147`, `:153` at 1bb881e; the file's line count is unchanged by the fix) | PASS |
| C17 | River config: queues, 7-day retention x3, both workers | `TestClientConfig` PASS | verified at 037c8c5: `api/internal/adapters/in/jobs/jobs_test.go:142` queues; `:146` three retentions; `:159` a request ends in one email to ana@x.com (both workers registered) | PASS |
| C18 | `.env.example` values; app worker `SMTP_ADDR=mailpit:1025` | `repo_env_example_matches` PASS, `repo_env_example_password_reset` PASS, `compose_app_worker_mail` PASS | verified at 037c8c5: `tests/dev/dev_env_test.sh:627-631` `grep -qxF -- "$want" .env.example` for `WORKER_QUEUES=email=4`, `SMTP_ADDR=localhost:1025`, `SMTP_FROM=nao-responda@iastudy.local`, `WEB_BASE_URL=http://localhost:5173`; `:638` `grep -qE '^      SMTP_ADDR: mailpit:1025$'` on the app worker | PASS |
| C19 | verification table at the use case | `TestVerifyPasswordReset` (account) PASS | carried: `password_reset_test.go:338-345`, `:347`, `:350`, `:354` `errors.Is(err, ErrPasswordResetInvalid)` | PASS |
| C20 | 204 fresh; 404 bodies equal but request_id | `TestVerifyPasswordReset` (http) PASS | carried: `password_resets_test.go:176`, `:182` `404, PasswordResetInvalid`, `:185` `sameProblem` | PASS |
| C21 | 201 `{id,email}`, cookie, Argon2id, used_at | `TestRedeemPasswordReset/created` PASS | carried: `password_resets_test.go:199`, `:202`, `:204`, `:207` | PASS |
| C22 | old cookies 401, new 200, other user 200 | `TestRedeemPasswordReset/ends_other_sessions` PASS | carried: `password_resets_test.go:223` `401, Unauthenticated`; `:225`; `:228` | PASS |
| C23 | other unused links used; other user's untouched | `TestRedeemPasswordReset/marks_other_links_used` PASS | carried: `password_reset_test.go:383`, `:386` | PASS |
| C24 | login new 201, old 401 invalid_credentials | `TestRedeemPasswordReset/login_after` PASS | carried: `password_resets_test.go:240`, `:243` `401, InvalidCredentials` | PASS |
| C25 | 4 invalid tokens 404, same body, nothing changed | `TestRedeemPasswordReset/invalid_link` PASS | carried: `password_resets_test.go:257`, `:260`, `:261`, `:264` | PASS |
| C26 | 422 password codes, 422 before 404 | `TestRedeemPasswordReset/validation_failed` PASS | carried: `password_resets_test.go:281-284`, `:288-289`, `:293` | PASS |
| C27 | concurrent redemptions: one 201, one 404, winner's hash | `TestRedeemPasswordReset/concurrent` (account, http) PASS | carried: `password_reset_test.go:407`, `:414`; `password_resets_test.go:317`, `:320` | PASS |
| C28 | job spans share the request trace; parent = request span | `TestTracePropagation` PASS | verified at 037c8c5: `jobs_test.go:195` trace ids of request, request job and email job equal; `:199` request job's parent == request span id; spans read once after `waitForMail` (`:119-128`, River `EventKindJobCompleted` subscription at `:89`), no polling | PASS |
| C29 | token, link, clear email out of logs/spans; masked email present | `TestSecretsNotInTelemetry` (jobs) PASS | verified at 037c8c5: `jobs_test.go:252` none of token/link/email found; `:256` `redact.Email(email)` present | PASS |
| C30 | T-03 form copy, focus, link | `renders the form` PASS | verified at 037c8c5: `web/src/routes/(public)/esqueci-a-senha/page.test.ts:27` h1; `:28`; `:29` `document.activeElement` is the email input; `:31` href `/entrar` | PASS |
| C31 | T-03 sent view copy | `shows the sent view` PASS | `esqueci-a-senha/page.test.ts:38-42` heading, sentText, hint, button, link; `:43` form gone | PASS |
| C32 | "Enviar de novo" re-sends same body, keeps view | `sends again` PASS | `esqueci-a-senha/page.test.ts:56` `toEqual({ email: 'aluno@exemplo.com' })`; `:58` heading kept | PASS |
| C33 | T-03 422 messages per code | `shows the field error` PASS | `esqueci-a-senha/page.test.ts:71` `description(emailInput())).toBe(want)` | PASS |
| C34 | T-03 and T-04 buttons disabled while pending | `disables the button while pending` x2 PASS | `esqueci-a-senha/page.test.ts:83` true, `:85` false; `web/src/routes/(public)/nova-senha/page.test.ts:148` true, `:150` false | PASS |
| C35 | replaceState before fetch, body `{token}`, "Verificando o link…" | `drops the token from the address and verifies it` PASS | verified at 037c8c5: `nova-senha/page.test.ts:45` replace called; `:46` no `#` at fetch; `:50` `{ token: 'abc' }`; `:51` loading text; `:52` heading "Nova senha" (new) | PASS |
| C36 | invalid state on 404 and with no token (no request) | `shows the invalid link state` PASS | `nova-senha/page.test.ts:28-31`; `:67` `requests` length 0 | PASS |
| C37 | 500 and network error -> message + retry | `retries after a load failure` PASS | `nova-senha/page.test.ts:78`, `:83` alert text; `:79` heading "Nova senha" (new); `:85-86` third request with the token | PASS |
| C38 | 201 -> `/` | `goes to T-05 when saved` PASS | `nova-senha/page.test.ts:109` `goto` called with `'/'` | PASS |
| C39 | T-04 422 messages per code | `shows the field error` PASS | `nova-senha/page.test.ts:125` description contains want | PASS |
| C40 | 404 on save -> invalid state | `shows the invalid link state after saving` PASS | `nova-senha/page.test.ts:132-138`, `expectInvalidState()` (`:28-31`), `:138` no navigation | PASS |
| C41 | T-04 form copy, type, autocomplete, Mostrar, hint, button | `renders the form` PASS | `nova-senha/page.test.ts:94-101` | PASS |
| C42 | arrangement of the four frames, Secondary button, chevron, hint+button group | `follows the Figma frames` x2 PASS | verified at 037c8c5: `esqueci-a-senha/page.test.ts:94-100` (`8:283`), `:101` chevron; `:105-111` (`31:1240`) incl. `'button-secondary Enviar de novo'` at `:109`; `:113` `again.parentElement` == hint's parent; `:114` chevron; `nova-senha/page.test.ts:158-164` (`8:335`), `:171` (`8:377`). Claim now agrees with frame `31:1240` (`31:1297` Variant=Secondary, read this round) | PASS |
| C43 | no colour/length literal outside `var()` | `password reset screens use only tokens` PASS | carried: `web/src/lib/styles/tokens.test.ts:25-26` both regexes `toBeUndefined()` | PASS |
| C44 | lint, check, design review with no open finding | `npm run lint` exit 0; `npm run check` 0 errors 0 warnings | review above: 1 open finding, `web/src/lib/styles/app.css:168-172` overrides `:focus-visible` at `app.css:139-142` - no focus ring on `.button-secondary` (headless Chrome probe) | FAIL (review finding open) |
| C45 | DEV screenshots per state at 1440x900 match the frames; frameless states follow the nearest | `SHOTS=... tests/dev/dev_env_test.sh web_password_reset_screens` exit 0, 6 PNGs | `tests/dev/dev_env_test.sh:663-684` captures and checks 6 files; the 4 drawn frames compared above with no unexpected difference; loading, verifying and load-failure states not captured | GAP (coverage) |
| C46 | T-01 and T-02 links render T-03 | `links to password recovery` PASS (+ `criar-conta` 6 PASS) | carried: `web/src/routes/(public)/entrar/page.test.ts:90` href; `:92` route file exists; `criar-conta/page.test.ts:81` | PASS |
| C47 | api-map lists the routes; sequence diagram enqueue-only | `TestErrorCodesComplete` PASS; grep exit 0 | carried: `accounts_test.go:592`; `docs/sequence-diagrams.md:124`; `docs/api-map.md:26-28` | PASS |
| C48 | worker comment updated; River client starts with the health probes | grep proof exit 0; `exec_health_ok` exit 0 "PASS: exec_health_ok" | verified at 037c8c5: `tests/dev/dev_env_test.sh:147-151` worker `/readyz` 200, `/healthz` body, postgres and storage ok; the River client of `api/cmd/worker/main.go:59`, `:87` is shown running in DEV by C15 (the DEV worker consumed both jobs and sent the mail, `dev_env_test.sh:613-622`) | PASS |

## Coverage

Rows whose authority the fix touched are verified at 037c8c5; the rest carried from 1bb881e.

| Set (size) | Recomputed from | Member -> proof | Unproven |
| --- | --- | --- | --- |
| `POST /api/password_resets` statuses (4) | carried: `openapi.yaml`, `accounts_test.go:513` | 202 C2 · 400 C5 · 403 C6 · 422 C4 | - |
| `.../verification` statuses (4) | carried | 204 C20 · 400 C5 · 403 C6 · 404 C20 | - |
| `.../redemption` statuses (5) | carried | 201 C21 · 400 C5 · 403 C6 · 404 C25 · 422 C26 | - |
| Landing doors (7) | plan Landing (door 4 as renegotiated) | 1 C1 · 2 C2 C3 · 3 C12 C16 C17 C28 · 4 C14 C16 C18 · 5 C10 C15 · 6 C14 · 7 C35 | - |
| Relations constraints (4) | carried | C1 | - |
| request job outcomes (6) | carried | C8 · race C9 | - |
| email job outcomes (3) | carried | C10 C11 C13 | - |
| verification outcomes (6) | carried | C19 · C20 | - |
| redemption outcomes (6) | carried | C21 C22 C23 C25 C26 C27 | - |
| `email` / `password` field codes (3 + 3) | carried | C4 · C26 | - |
| `WORKER_QUEUES` inputs (7) | carried | C16 | - |
| worker variables (4), names and DEV values | `config.go:75-83`, `.env.example:20-26` (verified at 037c8c5) | names C16 · values C18 (`dev_env_test.sh:627-631`) | - |
| River retention (3) | carried | C17 | - |
| job kinds (2) | carried | C8 C10 C12 C17 | - |
| sender identity (door 4: name fixed, address from env) | `smtp.go:29`, `:37` (verified at 037c8c5) | C14 `smtp_test.go:82` | - |
| Figma frames (4) | the Figma file | `8:283` C42 C45 · `31:1240` C42 C45 · `8:335` C42 C45 · `8:377` C42 C45 | - |
| `31:1240` elements: hint+button group, Secondary variant, chevron | Figma `31:1240` / `31:1297` | group `page.test.ts:113` · variant `:109` · chevron `:101`, `:114` | - |
| Button Secondary states drawn in `0:1` (Default, Hover, Pressed, Focus, Disabled) | Figma Button set | Default, Hover, Pressed: read against `app.css:168-179` (no proof asserts CSS values; colour is out of selector reach by C43's policy) · Disabled: shared `.button:disabled` | Focus: no ring rendered (`app.css:170` beats `:139`) |
| T-04 states (9) | carried: `nova-senha/+page.svelte` view union | C35 C36 C37 C41 C34 C39 C40 C38 (Vitest) | - |
| T-03 states (5) | carried | C30 C34 C33 C31 C32 (Vitest) | - |
| DEV screenshots of the frameless states (C45) | C45 claim + plan Observable | field error T-03, T-04 captured | T-03 loading, T-04 verifying, T-04 loading, T-04 load failure |
| startup assemblies (2) | `api/cmd/worker/main.go:51-63` (read), test harness `jobs_test.go:79-95` | test harness C17 C28 C29 · `cmd/worker` C48 + C15 run in DEV at 037c8c5 | - |

## Test policy rows

| Row | Files it classifies | Required proof | Expectation met |
| --- | --- | --- | --- |
| Decides, pure | `config/config.go` `parseQueues` | unit test per input | yes - carried from 1bb881e |
| Decides, against the database | `app/account/password_reset.go` | PG18 integration + boundary once per outcome | yes - carried from 1bb881e |
| Job worker that decides nothing | `adapters/in/jobs/jobs.go` | one test through a River client on the test DB | yes - verified at 037c8c5: the polling breach is fixed, `jobs_test.go:89` subscribes to `EventKindJobCompleted`, `:119-128` waits on it with a 15 s timeout; no `time.Sleep` left in the file |
| Entry point that decides nothing | `adapters/in/http/password_resets.go` | boundary | yes - carried from 1bb881e |
| Outbound adapter | `adapters/out/smtp/smtp.go` | integration vs compose image, success + failure | yes - verified at 037c8c5: `smtp_test.go:82-91` success (now with a non-ASCII subject), `:100` failure |
| Screen | `esqueci-a-senha/+page.svelte`, `nova-senha/+page.svelte` | Vitest per screen + DEV screenshots; one case per state, one arrangement test per frame | not met - Vitest cases and arrangement tests per frame are there; the DEV screenshots miss the loading, verifying and load-failure states (C45) |

Swept rows resolving to existing: carried from 1bb881e (the fix diff touches neither the
cross-origin guard nor the `/readyz` path).

## Faults injected

Verified at 037c8c5. Only surfaces the fix touched or created. Scratch worktree
`/Users/marck/.claude/jobs/c92ffd34/tmp/verify-scratch3` at HEAD (`.env` copied; `web/node_modules`
cloned with `cp -Rc`, because a symlink made Vite refuse the path - a harness problem, not a kill).
Real-tree `git status --porcelain` empty before (0 bytes saved to `porcelain-before.txt`) and empty after;
scratch removed with `git worktree remove --force` and absent from `git worktree list`. No `git stash`.

| Mutation | Location | Killed |
| --- | --- | --- |
| "Enviar de novo" `button-secondary` -> `button-ghost` | `web/src/routes/(public)/esqueci-a-senha/+page.svelte:77` | yes - `follows the Figma frames`: `- "button-secondary Enviar de novo"` / `+ "button-ghost Enviar de novo"` |
| remove the chevron `img` from "Voltar ao login" | `web/src/routes/(public)/esqueci-a-senha/+page.svelte:56` | yes - `follows the Figma frames`: `expected false to be true` (`backHasChevron()`) |
| remove `<h1>Nova senha</h1>` from the verifying state | `web/src/routes/(public)/nova-senha/+page.svelte:79` | yes - `drops the token from the address and verifies it`: `Unable to find an accessible element with the role "heading"` |
| drop the display name in `smtp.New` (`&mail.Address{Address: ...}`) | `api/internal/adapters/out/smtp/smtp.go:37` | yes - `TestSend`: `smtp_test.go:83: From {Name: Address:nao-responda@iastudy.local}` |

Round 1 faults (request lock, limit bound, session deletion, max attempts, replaceState): carried
from 1bb881e - the fix diff does not touch those surfaces.

## Mid-build amendments ("Settled mid-build")

Carried from 1bb881e: C20/C25 `request_id`, the "…" in C35/AC 29, the DEV proof names - all
legitimate. New at 037c8c5:

- **Door 4 renegotiated (user, 2026-10-28):** a user decision, not a finding. Checked against the code: `.env.example:24` `SMTP_FROM=nao-responda@iastudy.local`; `smtp.go:29` `senderName = "IA Study"`, `:37` builds the sender from the parsed address; no other reader of `SMTP_FROM` in the repo (`grep -rn SMTP_FROM`).
- **C18 second proof, C42 amendment, T-04 headings, placeholder removal:** each traces to a round 1 finding and is proven above.

## Gate

Verified at 037c8c5.

- Go: one invocation over 7 packages - 49 PASS lines, 0 failed, exit 0
- Web: one vitest invocation over 5 files - 28 passed, 0 failed, exit 0
- `npm run lint` exit 0; `npm run check` 0 errors, 0 warnings (358 files); `scripts/check-generated.sh` exit 0
- C47 grep exit 0; C48 grep exit 0
- DEV: `repo_env_example_matches` PASS, `repo_env_example_password_reset` PASS, `compose_app_worker_mail` PASS, `exec_health_ok` PASS, `exec_password_reset_mail` PASS, `web_password_reset_screens` PASS (6 PNGs)
- Fault injection: 4 injected, 4 killed
