# 0007 Recover password - verification

**Verdict**: PASS
**Profile**: ui
**Diff range**: 69e08da..16e10ad
**Round**: 3 - scoped
**Verifier**: independent sub-agent (author != verifier) - fresh context; did not write the plan, the checks, the code or the earlier reports

Scope of this round: the fix diff `037c8c5..16e10ad` (`web/src/lib/styles/app.css`,
`web/src/lib/styles/tokens.test.ts`, `tests/dev/dev_env_test.sh`, `tests/dev/screenshot.mjs`,
`checks.md` Handoff and C44's added proof) and every round-2 verdict that was not PASS: C44 FAIL
(the `.button-secondary` focus ring, binding source `0:1` `Secondary, Focus`), C45 GAP (6 of the
named states captured) and the Screen `Test policy` row that C45 left unmet. Every proof of all 48
checks was re-run at `16e10ad`, including the six DEV proofs. Sections say `verified at 16e10ad` or
`carried from 037c8c5`.

Why PASS:

1. **C44 / `0:1` `Secondary, Focus` - closed.** `web/src/lib/styles/app.css:181-185` adds
   `.button-secondary:focus-visible { box-shadow: inset 0 0 0 1px var(--color-border-strong), var(--focus-ring) }`.
   Headless Chrome (the user's Chrome binary, `--headless=new --dump-dom`, against a copy of HEAD's
   `app.css` with only the two font `@import` lines removed; each button focused, `matches(':focus-visible')` true):
   - Primary: `rgb(255, 255, 255) 0px 0px 0px 2px, rgb(43, 71, 176) 0px 0px 0px 4px`
   - **Secondary: `rgb(207, 200, 186) 0px 0px 0px 1px inset, rgb(255, 255, 255) 0px 0px 0px 2px, rgb(43, 71, 176) 0px 0px 0px 4px`** (border kept, ring added)
   - Ghost: same ring as Primary
   - Secondary unfocused: `rgb(207, 200, 186) 0px 0px 0px 1px inset` (unchanged)
   Compared with Figma's Button set `4:130` (opened this round, zoomed on the Focus column): the
   `Secondary, Focus` variant draws the white fill, the thin warm border inside, a white gap and the
   blue outer ring - the same composition the computed style yields. New proof
   `button variants keep the focus ring` (`tokens.test.ts:24-31`) passes and was made to fail by
   deleting the rule (faults table).
2. **C45 - closed.** `tests/dev/dev_env_test.sh:681-695` now captures and checks 10 states; all 10
   PNGs were read and compared below.
3. **Round 2's non-gap observation (T-04 shows helper and error together):** judged against the
   precedent. T-01 on `main` renders `pelo menos 8 caracteres` and the field error together
   (`git show main:'web/src/routes/(public)/criar-conta/+page.svelte'`, lines 108-109); T-04 does the
   same at `nova-senha/+page.svelte:125-126` (error first, helper second; T-01 has helper first).
   The design system's TextField Error variant (page `0:1`, seen this round) draws a single red
   line in the helper slot, so both screens differ from it the same way. Under C45 ("states with no
   frame follow the nearest drawn state; every difference is listed") this is a listed difference
   that follows the shipped T-01 pattern, not a contradiction of the four binding frames - recorded,
   not a gap. If the team wants the TextField Error rule enforced, it is a change to T-01 and T-04 together.

Step 5 (walk the flow with the user) was not available to this sub-agent and did not run.

## Binding sources

Step 1 re-run only where the fix touched the interface (the Button `Secondary` focus state, the
frameless states now captured), verified at 16e10ad; other rows carried from 037c8c5. Figma opened
read-only in a new tab of the user's Chrome on 2026-10-28 (5 browser actions: open, wait,
screenshot, two zooms; no click on the canvas; tab closed afterwards; no `mcp__figma__*` tool used).

| Source | Opened | Contradiction | Uncovered |
| --- | --- | --- | --- |
| Figma `0:1` Button set `4:130`, `Secondary, Focus` | yes - `?node-id=4-130`, zoomed on the Focus column (verified at 16e10ad) | none: white fill, inner `border/strong` line, white gap, blue outer ring; code computes `1px inset rgb(207,200,186)` + `2px rgb(255,255,255)` + `4px rgb(43,71,176)` (`app.css:181-185`, `:76` `--focus-ring`) | - |
| Figma `0:1` `Secondary, Default` / `Hover` / `Pressed` | carried from 037c8c5 | none (`app.css:168-179`) | - |
| Figma `0:1` TextField Error variant | yes - seen in the same view (verified at 16e10ad) | none against a check (C33/C39 only say "under the field"); the variant shows the error in the helper slot, T-04 and T-01 show both lines - listed difference, see verdict item 3 | - |
| Figma `31:1240` T-03 enviado (`31:1297` Secondary) | carried from 037c8c5; DEV screenshot re-read at 16e10ad | none | - |
| Figma `8:283` T-03 | carried from 037c8c5; screenshot re-read | none | - |
| Figma `8:335` T-04 Nova senha | carried from 037c8c5; screenshot re-read | none | - |
| Figma `8:377` T-04 link inválido | carried from 037c8c5; screenshot re-read | none | - |
| `docs/wireframes.md`, `docs/api-map.md#contas` | carried from 037c8c5 | none | - |

### DEV screenshots against the frames (C45), verified at 16e10ad

`SHOTS=/Users/marck/.claude/jobs/c92ffd34/tmp/verify-shots3 tests/dev/dev_env_test.sh web_password_reset_screens`
exit 0, 10 PNGs at 1440 x 900, each read:

- `T-03-form.png` vs `8:283`: brand panel left; title, text, focused empty "E-mail" field, primary "Enviar link", chevron + "Voltar ao login". Difference: empty focused field vs the frame's Filled example value - expected.
- `T-03-field-error.png` (no frame; nearest `8:283` + TextField Error): red field border, "Informe um e-mail válido." under the field; same column otherwise. Follows the nearest state.
- `T-03-loading.png` (no frame; nearest `8:283`): typed email kept, "Enviar link" with the spinner left of the label, same size and position. Follows the nearest state.
- `T-03-sent.png` vs `31:1240`: title, text with the typed email, hint, white Secondary "Enviar de novo" full width with the warm border, chevron + "Voltar ao login". No difference found.
- `T-04-verifying.png` (no frame; nearest `8:335`): "Nova senha" heading, "Verificando o link…" below it, no field. Follows the frame's heading and column.
- `T-04-load-failure.png` (no frame; nearest `8:335` + Alert): "Nova senha", danger alert "Não foi possível carregar. Tente de novo." with its icon, primary "Tentar de novo" full width. Follows the nearest state.
- `T-04-form.png` vs `8:335`: title, text, "Senha nova" with "Mostrar" inside, helper, primary "Salvar e entrar". No difference found.
- `T-04-field-error.png` (no frame): error "A senha precisa ter pelo menos 8 caracteres." and helper "pelo menos 8 caracteres" both under the field. Difference listed (verdict item 3; T-01 precedent).
- `T-04-loading.png` (no frame; nearest `8:335`): masked password, "Salvar e entrar" with the spinner, same position. Follows the nearest state.
- `T-04-invalid.png` vs `8:377`: title, text, primary "Pedir outro link". No difference found.

### `web-design-guidelines` review (C44, AC 38), verified at 16e10ad

- round 2 `app.css:168-172` `.button-secondary` hid the focus ring - **closed** by `app.css:181-185` (computed style above)
- round 1 findings (placeholder, headings in verifying/load-failure) - closed, carried from 037c8c5
- note, not open: `.button-secondary:active:not(:disabled)` (`app.css:176-179`, specificity 0,3,0) outranks `.button-secondary:focus-visible` (0,2,0), so while the button is held down its box-shadow is the pressed border without the ring. Figma's `Secondary, Pressed` variant draws no ring either, and focus returns as soon as it is released, so this matches the design system rather than breaking the visible-focus rule
- loading states: spinner `alt=""`, `disabled` and `aria-busy` while pending (C34) - pass

## Checks

Proofs verified at 16e10ad, all re-run. Citations refreshed for files the fix touched
(`tokens.test.ts`, `dev_env_test.sh`, `app.css`); citations in untouched files carried from
037c8c5 (those files are unchanged in `037c8c5..16e10ad`).

Go: one invocation over 7 packages,
`go -C api test ./migrations ./internal/adapters/in/http ./internal/app/account ./internal/adapters/out/postgres ./internal/adapters/out/smtp ./internal/config ./internal/adapters/in/jobs -count=1 -v -run '^(TestPasswordResetsMigrationSchema|TestPasswordResetsMigrationDown|TestCreatePasswordReset|TestRequestPasswordReset|TestPasswordResetRoutes|TestCrossOrigin|TestPublicOperations|TestContractSecurity|TestRunPasswordResetRequest|TestSendPasswordResetEmail|TestEnqueue|TestSend|TestLoadWorker|TestWorkerQueues|TestClientConfig|TestVerifyPasswordReset|TestRedeemPasswordReset|TestTracePropagation|TestSecretsNotInTelemetry|TestErrorCodesComplete)$'`
- exit 0, 7 packages `ok`, 49 `--- PASS`, 0 `--- FAIL`; every named test and subtest listed individually.
Web: one `vitest run` over `esqueci-a-senha/page.test.ts`, `nova-senha/page.test.ts`, `tokens.test.ts`,
`entrar/page.test.ts`, `criar-conta/page.test.ts` with `--reporter=verbose` - exit 0, 5 files, 29 passed
(28 of round 2 plus `focus ring > button variants keep the focus ring`), each listed.

| Check | Claim | Proof run | Evidence | Result |
| --- | --- | --- | --- | --- |
| C1 | migration columns, constraints, index, behaviour, down | `TestPasswordResetsMigrationSchema`, `TestPasswordResetsMigrationDown` PASS | carried: `api/migrations/password_resets_test.go:28` `slices.Equal(got, want)`; `:40`; `:50`; `:83`; `:88`; `:99` | PASS |
| C2 | 202 empty both ways; one job, queue email, 3 attempts, normalised args; no rows | `TestCreatePasswordReset/accepted` PASS | carried: `api/internal/adapters/in/http/password_resets_test.go:86`; `:115-116`; `:120` | PASS |
| C3 | same statements with and without account | `TestRequestPasswordReset/same_statements` PASS | carried: `api/internal/app/account/password_reset_test.go:56-58` | PASS |
| C4 | 422 email codes, no job | `TestCreatePasswordReset/validation_failed` PASS | carried: `password_resets_test.go:137-138`, `:142` | PASS |
| C5 | 400 malformed on three routes | `TestPasswordResetRoutes/malformed` PASS | carried: `password_resets_test.go:156` `checkProblem(t, path, r, 400, MalformedRequest)` | PASS |
| C6 | 403 cross-site on three routes | `TestCrossOrigin/password_resets` PASS | carried: `api/internal/adapters/in/http/accounts_test.go:565`, `:568` | PASS |
| C7 | contract public ops, statuses, generated code, no 401 | `TestPublicOperations`, `TestContractSecurity` PASS; `scripts/check-generated.sh` exit 0 "Generated code is up to date." | carried: `accounts_test.go:489`, `:513`, `:458` | PASS |
| C8 | request job decision table | `TestRunPasswordResetRequest` (6 rows + enqueue_failure_rolls_back) PASS | carried: `password_reset_test.go:151`, `:154`, `:158-160`, `:173` | PASS |
| C9 | concurrent request jobs | `TestRunPasswordResetRequest/concurrent` PASS | carried: `password_reset_test.go:191`, `:194` | PASS |
| C10 | token before send, T+1h, message, link, sha256 | `TestSendPasswordResetEmail/sent` PASS | carried: `password_reset_test.go:248`, `:259-260`, `:210`, `:267`, `:270` | PASS |
| C11 | retry overwrites, old token dead | `TestSendPasswordResetEmail/retry_overwrites` PASS | carried: `password_reset_test.go:280`, `:298`, `:302`, `:305` | PASS |
| C12 | Enqueue options, traceparent | `TestEnqueue/insert_options` PASS | carried: `api/internal/adapters/out/postgres/unit_of_work_test.go:335-338` | PASS |
| C13 | no row -> nil, 0 sends | `TestSendPasswordResetEmail/no_row` PASS | carried: `password_reset_test.go:312`, `:315` | PASS |
| C14 | smtp vs mailpit; closed port errors | `TestSend` (+`closed_port`) PASS | carried: `api/internal/adapters/out/smtp/smtp_test.go:82`, `:85`, `:88`, `:91`, `:100` | PASS |
| C15 | DEV: mail in Mailpit in 10 s | `tests/dev/dev_env_test.sh exec_password_reset_mail` exit 0 "PASS: exec_password_reset_mail" | carried: `tests/dev/dev_env_test.sh:608`, `:611`, `:613-618`, `:621`, `:622` (lines unchanged by the fix, which only appends after `:680`) | PASS |
| C16 | LoadWorker variables; WORKER_QUEUES table | `TestLoadWorker`, `TestWorkerQueues` PASS | carried: `api/internal/config/config_test.go:128-129`, `:132-135`, `:147`, `:153` | PASS |
| C17 | River config | `TestClientConfig` PASS | carried: `api/internal/adapters/in/jobs/jobs_test.go:142`, `:146`, `:159` | PASS |
| C18 | `.env.example` values; app worker SMTP_ADDR | `repo_env_example_matches`, `repo_env_example_password_reset`, `compose_app_worker_mail` each exit 0 PASS | carried: `tests/dev/dev_env_test.sh:627-631`, `:638` | PASS |
| C19 | verification table | `TestVerifyPasswordReset` (account) PASS | carried: `password_reset_test.go:338-345`, `:347`, `:350`, `:354` | PASS |
| C20 | 204 / 404 bodies equal but request_id | `TestVerifyPasswordReset` (http) PASS | carried: `password_resets_test.go:176`, `:182`, `:185` | PASS |
| C21 | 201, cookie, Argon2id, used_at | `TestRedeemPasswordReset/created` PASS | carried: `password_resets_test.go:199`, `:202`, `:204`, `:207` | PASS |
| C22 | other sessions end | `TestRedeemPasswordReset/ends_other_sessions` PASS | carried: `password_resets_test.go:223`, `:225`, `:228` | PASS |
| C23 | other links marked used | `TestRedeemPasswordReset/marks_other_links_used` PASS | carried: `password_reset_test.go:383`, `:386` | PASS |
| C24 | login new 201, old 401 | `TestRedeemPasswordReset/login_after` PASS | carried: `password_resets_test.go:240`, `:243` | PASS |
| C25 | invalid tokens 404, nothing changed | `TestRedeemPasswordReset/invalid_link` PASS | carried: `password_resets_test.go:257`, `:260`, `:261`, `:264` | PASS |
| C26 | 422 password codes before 404 | `TestRedeemPasswordReset/validation_failed` PASS | carried: `password_resets_test.go:281-284`, `:288-289`, `:293` | PASS |
| C27 | concurrent redemptions | `TestRedeemPasswordReset/concurrent` (account, http) PASS | carried: `password_reset_test.go:407`, `:414`; `password_resets_test.go:317`, `:320` | PASS |
| C28 | job spans share the request trace | `TestTracePropagation` PASS | carried: `jobs_test.go:195`, `:199` | PASS |
| C29 | secrets out of telemetry | `TestSecretsNotInTelemetry` PASS | carried: `jobs_test.go:252`, `:256` | PASS |
| C30 | T-03 form | `renders the form` PASS | carried: `web/src/routes/(public)/esqueci-a-senha/page.test.ts:27-31` | PASS |
| C31 | T-03 sent view | `shows the sent view` PASS | carried: `esqueci-a-senha/page.test.ts:38-43` | PASS |
| C32 | send again | `sends again` PASS | carried: `esqueci-a-senha/page.test.ts:56`, `:58` | PASS |
| C33 | T-03 422 messages | `shows the field error` PASS | carried: `esqueci-a-senha/page.test.ts:71` | PASS |
| C34 | buttons disabled while pending | `disables the button while pending` x2 PASS | carried: `esqueci-a-senha/page.test.ts:83`, `:85`; `web/src/routes/(public)/nova-senha/page.test.ts:148`, `:150` | PASS |
| C35 | replaceState before fetch, body, "Verificando o link…" | `drops the token from the address and verifies it` PASS | carried: `nova-senha/page.test.ts:45`, `:46`, `:50`, `:51`, `:52` | PASS |
| C36 | invalid state on 404 and no token | `shows the invalid link state` PASS | carried: `nova-senha/page.test.ts:28-31`, `:67` | PASS |
| C37 | load failure + retry | `retries after a load failure` PASS | carried: `nova-senha/page.test.ts:78`, `:79`, `:83`, `:85-86` | PASS |
| C38 | 201 -> `/` | `goes to T-05 when saved` PASS | carried: `nova-senha/page.test.ts:109` | PASS |
| C39 | T-04 422 messages | `shows the field error` PASS | carried: `nova-senha/page.test.ts:125` | PASS |
| C40 | 404 on save -> invalid state | `shows the invalid link state after saving` PASS | carried: `nova-senha/page.test.ts:132-138` | PASS |
| C41 | T-04 form | `renders the form` PASS | carried: `nova-senha/page.test.ts:94-101` | PASS |
| C42 | arrangement of the four frames | `follows the Figma frames` x2 PASS | carried: `esqueci-a-senha/page.test.ts:94-101`, `:105-114`; `nova-senha/page.test.ts:158-164`, `:171` | PASS |
| C43 | no colour/length literal outside `var()` | `password reset screens use only tokens` PASS | verified at 16e10ad (moved by the fix): `web/src/lib/styles/tokens.test.ts:39` `expect(rules.match(COLOUR)?.[0], ...).toBeUndefined()`; `:40` same for `LENGTH` | PASS |
| C44 | lint, check, focus ring, design review with no open finding | `npm --prefix web run lint` exit 0; `button variants keep the focus ring` PASS; `npm --prefix web run check` exit 0, 358 files, 0 errors, 0 warnings | verified at 16e10ad: `web/src/lib/styles/tokens.test.ts:27` `expect(shadowed.length, ...).toBeGreaterThan(0)`; `:30` `expect(rule, \`.${variant}:focus-visible\`).toContain('var(--focus-ring)')`; rule at `web/src/lib/styles/app.css:181-185`; computed style in headless Chrome shows the ring on `.button-secondary` (verdict item 1); review above leaves no finding open | PASS |
| C45 | DEV screenshots of each state match the frames; frameless states follow the nearest; differences listed | `SHOTS=.../verify-shots3 tests/dev/dev_env_test.sh web_password_reset_screens` exit 0, 10 PNGs | verified at 16e10ad: `tests/dev/dev_env_test.sh:685`, `:687`, `:688`, `:689` capture the four new states with preloads (`:682-684`, applied at `tests/dev/screenshot.mjs:41`); `:693-695` `[ -s "$dir/$shot.png" ]` else `fail "$shot.png missing"`, over all 10; the 10 PNGs compared above, the one difference listed | PASS |
| C46 | T-01/T-02 links render T-03 | `links to password recovery` PASS (+ `criar-conta` 6 PASS) | carried: `web/src/routes/(public)/entrar/page.test.ts:90`, `:92`; `criar-conta/page.test.ts:81` | PASS |
| C47 | api-map and sequence diagram | `TestErrorCodesComplete` PASS; grep exit 0 | carried: `accounts_test.go:592`; `docs/sequence-diagrams.md:124`; `docs/api-map.md:26-28` | PASS |
| C48 | worker comment; River client with health probes | grep exit 0; `exec_health_ok` exit 0 "PASS: exec_health_ok" | carried: `tests/dev/dev_env_test.sh:147-151`; `api/cmd/worker/main.go:59`, `:87`; run in DEV by C15 at 16e10ad | PASS |

## Coverage

Rows whose authority the fix touched are verified at 16e10ad; the rest carried from 037c8c5.

| Set (size) | Recomputed from | Member -> proof | Unproven |
| --- | --- | --- | --- |
| `POST /api/password_resets` statuses (4) | carried | 202 C2 · 400 C5 · 403 C6 · 422 C4 | - |
| `.../verification` statuses (4) | carried | 204 C20 · 400 C5 · 403 C6 · 404 C20 | - |
| `.../redemption` statuses (5) | carried | 201 C21 · 400 C5 · 403 C6 · 404 C25 · 422 C26 | - |
| Landing doors (7) | carried | 1 C1 · 2 C2 C3 · 3 C12 C16 C17 C28 · 4 C14 C16 C18 · 5 C10 C15 · 6 C14 · 7 C35 | - |
| Relations constraints (4) | carried | C1 | - |
| request job outcomes (6) | carried | C8 · race C9 | - |
| email job outcomes (3) | carried | C10 C11 C13 | - |
| verification outcomes (6) | carried | C19 · C20 | - |
| redemption outcomes (6) | carried | C21 C22 C23 C25 C26 C27 | - |
| `email` / `password` field codes (3 + 3) | carried | C4 · C26 | - |
| `WORKER_QUEUES` inputs (7) | carried | C16 | - |
| worker variables (4), names and DEV values | carried | C16 · C18 | - |
| River retention (3) | carried | C17 | - |
| job kinds (2) | carried | C8 C10 C12 C17 | - |
| sender identity (door 4) | carried | C14 | - |
| Figma frames (4) | carried | `8:283` C42 C45 · `31:1240` C42 C45 · `8:335` C42 C45 · `8:377` C42 C45 | - |
| `31:1240` elements: group, Secondary variant, chevron | carried | `esqueci-a-senha/page.test.ts:113`, `:109`, `:101`, `:114` | - |
| Button Secondary states drawn in `0:1` (Default, Hover, Pressed, Focus, Disabled) | Figma Button set `4:130` (Focus re-read at 16e10ad) | Default, Hover, Pressed: `app.css:168-179` (carried) · Focus: `app.css:181-185`, asserted by `tokens.test.ts:30`, computed in headless Chrome · Disabled: shared `.button:disabled` | - |
| bordered button variants needing their own focus rule | `app.css` base rules setting `box-shadow` (verified at 16e10ad: only `.button-secondary`, `app.css:168-172`; `.button-primary` and `.button-ghost` set none) | `tokens.test.ts:26-31` iterates the set read from the file, so a new bordered variant joins it | - |
| T-03 states (5) | carried | C30 C34 C33 C31 C32 (Vitest) | - |
| T-04 states (9) | carried | C35 C36 C37 C41 C34 C39 C40 C38 (Vitest) | - |
| DEV screenshots per state (C45 claim + plan Observable) | C45 claim, plan Observable (verified at 16e10ad) | T-03: form, field error, loading, sent · T-04: verifying, load failure, form, field error, loading, invalid - all 10 at `dev_env_test.sh:693-694`; "sent again" (same view as sent), "no token" (same view as invalid), "404 on save" (same view as invalid) and "saved" (navigates away) share a captured view | - |
| startup assemblies (2) | carried | test harness C17 C28 C29 · `cmd/worker` C48 + C15 | - |

## Test policy rows

| Row | Files it classifies | Required proof | Expectation met |
| --- | --- | --- | --- |
| Decides, pure | `config/config.go` `parseQueues` | unit test per input | yes - carried from 037c8c5 |
| Decides, against the database | `app/account/password_reset.go` | PG18 integration + boundary once per outcome | yes - carried from 037c8c5 |
| Job worker that decides nothing | `adapters/in/jobs/jobs.go` | one test through a River client on the test DB | yes - carried from 037c8c5 |
| Entry point that decides nothing | `adapters/in/http/password_resets.go` | boundary | yes - carried from 037c8c5 |
| Outbound adapter | `adapters/out/smtp/smtp.go` | integration vs compose image, success + failure | yes - carried from 037c8c5 |
| Screen | `esqueci-a-senha/+page.svelte`, `nova-senha/+page.svelte`, `app.css` (touched) | Vitest per screen + DEV screenshots; one case per state, one arrangement test per frame | yes - verified at 16e10ad: Vitest cases per state and per frame as before; DEV screenshots now cover every distinct view of the plan's Observable (10 PNGs); the touched `app.css` focus rule carries its own test |

Swept rows resolving to existing: carried from 037c8c5 (the fix touches neither the cross-origin
guard nor the `/readyz` path).

## Faults injected

Verified at 16e10ad. Only surfaces 16e10ad touched or created. Scratch worktree
`/Users/marck/.claude/jobs/c92ffd34/tmp/verify-scratch4` at HEAD (`.env` copied; `web/node_modules`
cloned with `cp -Rc`). Real-tree `git status --porcelain` empty before (0 bytes,
`porcelain3-before.txt`) and empty after (0 bytes); scratch removed with `git worktree remove --force`
and absent from `git worktree list`. No `git stash`. Each fault reverted with `git checkout --` in the
scratch before the next.

| Mutation | Location | Killed |
| --- | --- | --- |
| delete the `.button-secondary:focus-visible` rule | `web/src/lib/styles/app.css:180-185` | yes - `button variants keep the focus ring`: `AssertionError: .button-secondary:focus-visible: expected '' to contain 'var(--focus-ring)'` |
| drop the T-04 loading capture (keep it in the checked list) | `tests/dev/dev_env_test.sh:689-691` | yes - `web_password_reset_screens` exit 1 `FAIL: T-04-loading.png missing` (fresh `SHOTS` dir) |
| make the preload a no-op (`if (false && preload)`) | `tests/dev/screenshot.mjs:41` | yes - by C45's comparison half: the script exits 0 (it checks only that each PNG is non-empty), and reading the PNGs shows `T-04-verifying.png` and `T-04-load-failure.png` as the T-04 form instead of their states; C45 names that comparison as the Verifier's part of its proof |

Earlier faults (rounds 1 and 2: request lock, limit bound, session deletion, max attempts,
replaceState, Secondary class, chevron, verifying heading, smtp display name): carried from 037c8c5 -
the fix diff does not touch those surfaces.

## Mid-build amendments ("Settled mid-build")

Carried from 037c8c5. New at 16e10ad: C44 gains the proof `button variants keep the focus ring`,
and the Handoff records the round 2 fixes - both trace to round 2's findings and are proven above.

## Observations (not gaps)

1. The script half of C45 cannot tell a held state from the default view (fault 3): it asserts only that each PNG is non-empty (`dev_env_test.sh:695`), and it does not clear `SHOTS`, so a PNG left by an earlier run would also satisfy it. The claim puts the comparison on the Verifier, which caught the fault; a DOM marker check in `screenshot.mjs` or an emptied directory would make the script catch it alone.
2. T-04 field error shows error and helper together, as T-01 on `main` does; the design system's TextField Error variant shows one line (verdict item 3).
3. `.button-secondary` loses the ring while held down (`app.css:176-179` outranks `:181`), matching Figma's `Secondary, Pressed`.

## Gate

Verified at 16e10ad.

- Go: one invocation over 7 packages - 49 PASS lines, 0 failed, exit 0
- Web: one vitest invocation over 5 files - 29 passed, 0 failed, exit 0
- `npm run lint` exit 0; `npm run check` 0 errors, 0 warnings (358 files); `scripts/check-generated.sh` exit 0
- C47 grep exit 0; C48 grep exit 0
- DEV: `exec_password_reset_mail` PASS, `exec_health_ok` PASS, `repo_env_example_matches` PASS, `repo_env_example_password_reset` PASS, `compose_app_worker_mail` PASS, `web_password_reset_screens` PASS (10 PNGs)
- Fault injection: 3 injected, 3 killed
- `python3 .claude/skills/tlc-spec-lean/scripts/validate_verification.py password-reset` - exit 0, "validate_verification: 0 error(s), 0 warning(s) across [password-reset]"
