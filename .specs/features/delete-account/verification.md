# Delete account verification

**Verdict**: PASS
**Profile**: standard
**Diff range**: 9e2fba9..d669a08
**Round**: 2 - scoped
**Verifier**: independent sub-agent (author != verifier), a different instance from round 1

Round 1 (at `136fd4c`) returned FAIL on seven ranked gaps. The fix under review is the single
commit `d669a08`. Every proof was re-run in full at this `HEAD` - that part is never carried -
and the review was scoped to the fix's diff plus every round-1 verdict that was not PASS. Each
section below says whether it was `verified at d669a08` or `carried from 136fd4c`.

All 36 checks pass with located evidence, C31 included: I ran `web_account_screens` myself,
opened four of the seven PNGs, and they are genuine pictures of T-13 and M-08, not of the login
screen. Five faults were injected on the surfaces this fix touched or created; all five were
killed. Two precision gaps are recorded below; neither leaves a coverage member unproven.

## Binding sources

*Carried from `136fd4c`; the `Uncovered` column re-judged at `d669a08`. The fix changed no
`.svelte` and no `app.css` - `git show --stat d669a08` touches only tests, the DEV scripts, the
new `testsupport` helper and the artifacts - so step 1's comparison could not have moved. What
did move is what the round-1 enumeration had found uncovered.*

| Source | Opened | Contradiction | Uncovered |
| --- | --- | --- | --- |
| `docs/wireframes.md` T-13 Conta (drawing + state table) | yes - carried from `136fd4c` | none | - |
| `docs/wireframes.md` M-08 Excluir conta (drawing + state table) | yes - carried from `136fd4c` | none | - |
| `docs/wireframes.md` "Convenções de interface" | yes - carried from `136fd4c` | none | - |
| `docs/wireframes.md` header (`[Conta] [Sair]`) | yes - carried from `136fd4c` | none | - |
| `docs/api-map.md` "Contas" | yes - carried from `136fd4c` | none | - |
| `docs/user-stories.md` US-05 + RF-08, RF-40, RNF-23 | yes - carried from `136fd4c` | none | - |
| `docs/data-model.md` "Posse" + `docs/backlog/README.md` | yes - carried from `136fd4c` | none | - |

The three cells round 1 left non-empty are now empty, and each because a check was added and
verified at `d669a08`, not because the enumeration was softened:

- M-08's generic failure alert (`(app)/conta/+page.svelte:117-119`), rendered by the code and
  absent from the drawing, is **C34**.
- "Enter envia o formulário" is **C35** (with a precision gap recorded below).
- "Tela estreita" (`app.css:343-347`) is **C36**.

No blanket exemption: round 1 enumerated both screens element by element and both document
orders, and that enumeration is what this round carries.

## Checks

*Proofs verified at `d669a08` - every one re-run here, batched by target. Citations refreshed at
`d669a08` for every file the fix touched (`account_deletion_test.go`, `deletion_test.go`,
`testsupport/owned.go`, `dev_env_test.sh`, `screenshot.mjs`, `page.test.ts`, `tokens.test.ts`);
citations for untouched files carried from `136fd4c`.*

Invocations run (all at `d669a08`, all exit 0):

- **GO-1** `go -C api test ./internal/adapters/in/http ./internal/app/account -run '^TestDeleteAccount$|^TestAccountDeletionLeavesNoRow$|^TestPublicOperations$|^TestContractSecurity$|^TestCrossOrigin$|^TestErrorCodesComplete$|^TestSecretsNotInTelemetry$' -count=1 -v` → `ok .../adapters/in/http 20.200s`, `ok .../app/account 7.945s`; every named test and subtest appears individually as `--- PASS`
- **WEB-1** `npm --prefix web test -- 'src/routes/(app)/conta/page.test.ts' 'src/routes/(app)/layout.test.ts' 'src/lib/styles/tokens.test.ts' --reporter=verbose` → 3 files, 22 tests passed, each named test listed individually
- **DEV-1** `tests/dev/dev_env_test.sh generated_code_up_to_date` → `PASS`
- **DEV-2** `tests/dev/dev_env_test.sh exec_account_deletion` → `PASS`
- **DEV-3** `SHOTS=/tmp/v2/shots tests/dev/dev_env_test.sh web_account_screens` → `PASS`, seven PNGs written
- **LINT** `npm --prefix web run lint` → exit 0 · **CHECK** `npm --prefix web run check` → `361 FILES 0 ERRORS 0 WARNINGS`

| Check | Claim | Proof run | Evidence | Result |
| --- | --- | --- | --- | --- |
| C1 | contract declares the operation, its body and its 5 statuses | GO-1 `TestPublicOperations` PASS | `accounts_test.go:497` - `"/users/me/deletion": {"204","400","401","403","422"}`, compared by `slices.Equal(got, wantCodes)` at `:516`; absent from the public list at `:493` | PASS |
| C2 | generated Go and TS match the changed contract | DEV-1 PASS | `tests/dev/dev_env_test.sh:449` - `scripts/check-generated.sh` guarded by `fail "the drift check fails on a clean tree"` | PASS |
| C3 | `204`, empty body, one clearing `Set-Cookie` | GO-1 `TestDeleteAccount/deleted` PASS | `account_deletion_test.go:49-55` - `r.code != 204`, `len(r.body) != 0`, then `checkClearedCookie` at `:23-27`, which errors on any of `c.Value != ""`, `c.MaxAge != -1`, `c.Path != "/api"`, `!c.HttpOnly` | PASS |
| C4 | every owned table empty, list walked from the catalogue, another student untouched | GO-1 `TestAccountDeletionLeavesNoRow` PASS | re-located at `d669a08`: `account_deletion_test.go:161` `owned := testsupport.OwnedTables(t, h.pool)`, `:162` `len(owned) < 2` fatal; `:166` `testsupport.CountOwned(...) == 0` before the deletion is fatal ("would pass vacuously"); `:182-183` `!= 0` after; `:185-186` the other student's rows must survive; `:190` `login_attempts` by email; `testsupport/owned.go:66` fatals on a walked table missing from `OwnershipPath` | PASS |
| C5 | both of the student's cookies answer `401` | GO-1 `/sessions_gone` PASS | `account_deletion_test.go:67-69` - `checkProblem(t, label, h.send(...GET /api/users/me...), 401, Unauthenticated)` over both tokens | PASS |
| C6 | the email is free, new id | GO-1 `/email_free` PASS | `account_deletion_test.go:77-79` - `after, _ := h.signUp(...)` (fatals on a non-`201`) then `if after == before` | PASS |
| C7 | login with the deleted email is `401 invalid_credentials` | GO-1 `/login_refused` PASS | `account_deletion_test.go:90` - `checkProblem(t, "login after the deletion", r, 401, InvalidCredentials)` | PASS |
| C8 | wrong password: `422`, exact `errors`, no row touched, still logged in | GO-1 `/wrong_password` PASS | `account_deletion_test.go:99` - `checkPasswordError(..., InvalidPassword)`, which at `:34-37` asserts `422`/`ValidationFailed` and `slices.Equal(*r.problem.Errors, []FieldError{{Field:"password", Code:code}})`; `:101` counts unchanged; `:104` `GET /api/users/me` is `200` | PASS |
| C9 | `{}` and `{"password":""}` both `422 required`, no row deleted | GO-1 `/password_required` PASS | `account_deletion_test.go:113` - `checkPasswordError(t, body, ..., Required)` over both bodies; `:115` counts unchanged | PASS |
| C10 | no session and an unknown cookie both `401`; the contract walk classifies the route | GO-1 `TestContractSecurity` and `/unauthenticated` PASS | `accounts_test.go:461-463` - `if !op.public && !unauthenticated { t.Errorf(...) }` over every contract operation; `account_deletion_test.go:127` - `checkProblem(..., 401, Unauthenticated)` for both tokens, `:129` counts unchanged | PASS |
| C11 | cross-site and foreign Origin: `403`, nothing deleted | GO-1 `TestCrossOrigin/account_deletion` PASS | `accounts_test.go:586` - `checkProblem(t, label, r, 403, CrossOriginRequest)`; `:588` `users` rows still `1`; `:591` `GET /api/users/me` still `200` | PASS |
| C12 | invalid JSON: `400 malformed_request`, nothing deleted | GO-1 `/malformed` PASS | `account_deletion_test.go:137` - `checkProblem(t, "malformed", r, 400, MalformedRequest)`; `:139` counts unchanged | PASS |
| C13 | neither a wrong nor a right confirmation writes a `login_attempts` row | GO-1 `/records_no_attempt` PASS | `deletion_test.go:82` and `:88` - `count(*) FROM login_attempts WHERE email = 'ana@x.com'` `!= 0` after each call | PASS |
| C14 | a blocked email still deletes with the right password | GO-1 `/blocked_email` PASS | `deletion_test.go:104` `errors.As(err, &blocked)`; `:107` `DeleteAccount(...) != nil` fatal; `:110` `users` rows `!= 0`; `:113` attempts `!= 0`. Precision carried from `136fd4c`: the check says "a login answers `429`", the assertion is `account.BlockedError` at the use case, the layer the check names | PASS |
| C15 | an account already gone returns nil and deletes nothing | GO-1 `/already_gone` PASS | `deletion_test.go:122` `DeleteAccount(ctx, u.ID, ...) != nil` after the row was deleted; `:125` the same for an id that never existed | PASS |
| C16 | two concurrent deletions both return nil; no row in `users`, in any walked table, or in `login_attempts` | GO-1 `/concurrent` PASS | re-located at `d669a08`: `deletion_test.go:144` `close(start)`; `:146-149` both errors nil; `:153-155` `users` rows `0`; `:156` `tables := testsupport.OwnedTables(t, e.pool)`, `:157-159` `len(tables) < 2` fatal, `:161-162` `testsupport.CountOwned(...) != 0` over every walked table; `:165-166` `login_attempts WHERE email = 'race@x.com'`. The hand-written list of three is gone, which is what round-1 gap 7 asked for. **Precision gap** (new, see Ranked gaps): this subtest's fixture is `e.signUp` only, which fills `users` and `sessions`; the `password_resets` and `login_attempts` assertions therefore count 0 against a table the fixture never filled and cannot fail. C4 has the explicit vacuity guard (`account_deletion_test.go:166`) and proves all four non-vacuously at the boundary | PASS |
| C17 | `Verify` runs with no transaction open, one `UnitOfWork.Do` on a refusal, called once with the stored hash | GO-1 `/verifies_outside_the_transaction` PASS | `deletion_test.go:193` `after - before != 1`; `:197` `len(openAt) != 1`; `:200` `openAt[0] != 0`; `:203` `verified[0] != hash`; `:214` `openAt[1] != 0` for the successful call | PASS |
| C18 | password and both session tokens absent from logs and spans; email only masked | GO-1 `TestSecretsNotInTelemetry` PASS | `accounts_test.go:698` - `secrets := []string{password, token, signUpToken, deletionToken, "tel@x.com"}`; `:700` - `if logs == "" { t.Fatal("no log output: the check would pass vacuously") }` | PASS |
| C19 | `ErrInvalidPassword` -> `invalid_password`, a valid contract code, documented | GO-1 `TestErrorCodesComplete` PASS | `accounts_test.go:608` `if !InvalidPassword.Valid()`; `:611-614` `docs/api-map.md` must contain `` `invalid_password` ``. The `fieldCodes` entry is settled behaviourally by C8's exact `errors` body | PASS |
| C20 | DEV: wrong password changes nothing, right one answers `204` and empties the account's rows by the student's id, the email signs up again | DEV-2 PASS | re-located at `d669a08`: `dev_env_test.sh:728` `id="$(psql_dev "SELECT id FROM users WHERE email = '$email'")"` captured before the deletion, `:729` `[ -n "$id" ]`; pre-counts `:730` `login_attempts` `-ge 1`, `:732` `sessions WHERE user_id = '$id'` `-ge 1`, `:736-739` `password_resets WHERE user_id = '$id'` `-ge 1`; post-counts `:751` `users WHERE id = '$id'` `= 0`, `:752` `login_attempts` `= 0`, `:754` `sessions WHERE user_id = '$id'` `= 0`, `:756` `password_resets WHERE user_id = '$id'` `= 0`; `:758` the cookie now `401`; `:760-762` re-signup `201`. Round-1 gap 3 is closed: no count goes through the deleted `users` row, and each is paired with a non-vacuous pre-count | PASS |
| C21 | "Conta" links to `/conta` before "Sair" | WEB-1 `offers Conta before Sair` PASS | `layout.test.ts:67` `expect(conta.getAttribute('href')).toBe('/conta')`; `:69` `expect(actions).toEqual(['Conta', 'Sair'])` | PASS |
| C22 | loading state, no email, exactly one request | WEB-1 `shows the loading state` PASS | `page.test.ts:38-40` - `getByRole('status').textContent === 'Carregando…'`, `queryByText('E-mail: …')` null, `requests` length `1`; `:43` still `1` after resolving | PASS |
| C23 | `500` and a rejected `fetch` both show the message and "Tentar de novo" retries | WEB-1 `retries after a failure` PASS | `page.test.ts:47` loops both failures; `:51` `expect(alert.textContent).toBe('Não foi possível carregar. Tente de novo.')`; `:52-53` click "Tentar de novo" then `ready()` | PASS |
| C24 | T-13 ready shows all six elements | WEB-1 `shows the account` PASS | `page.test.ts:71-75` - `heading level 1 === 'Conta'`, `button 'Sair'`, `heading 'Excluir conta' level 2`, `getByText('Apaga todos os seus dados. Não pode ser desfeito.')`, `button 'Excluir conta'`; the email via `ready()` at `:20` | PASS |
| C25 | M-08 opens as a modal with its texts, field, "Mostrar", button order and initial focus | WEB-1 `opens M-08` PASS | `page.test.ts:28-29` `dialog.open === true` and `modals.slice(before) === [dialog]` (so `showModal`); `:86-88` texts; `:91-93` `input.type` `password` -> `text`; `:97` `expect(buttons).toEqual(['Cancelar','Excluir conta de vez'])`; `:98` `document.activeElement === button 'Cancelar'` | PASS |
| C26 | the action is disabled while the field is empty | WEB-1 `keeps the action disabled…` PASS | `page.test.ts:106` `expect(action().disabled).toBe(true)`; `:108` `false` after one character | PASS |
| C27 | disabled in flight, no second request | WEB-1 `disables the action while deleting` PASS | `page.test.ts:128` `expect(action().disabled).toBe(true)` while pending; `:131` `expect(requests).toHaveLength(sent)` after a second click | PASS |
| C28 | Cancelar and Esc close, clear the password, send nothing | WEB-1 `cancelling changes nothing` PASS | `page.test.ts:144` and `:150` `expect(dialog.open).toBe(false)`; `:147` and `:153` `expect(typed().value).toBe('')` on reopening; `:155` `expect(loadPage).not.toHaveBeenCalled()` | PASS |
| C29 | `422 invalid_password` keeps M-08 open with the message; `204` calls `loadPage('/entrar')` | WEB-1 `shows a wrong password and then deletes` PASS | `page.test.ts:171` `expect(description(input)).toContain('Senha incorreta.')`; `:172` `aria-invalid === 'true'`; `:173` `dialog.open === true`; `:174` `loadPage` not called; `:179` `expect(loadPage).toHaveBeenCalledWith('/entrar')`. Precision carried from `136fd4c`: "`goto` is never called" has no assertion; the component imports no `goto` | PASS |
| C30 | both arrangements equal the drawings; the new CSS is all tokens | WEB-1 `follows the wireframe drawings`, `account screens use only tokens`, `the modal block of the design system declares only tokens` - all three PASS individually | `page.test.ts:229-236` `expect(arrangement(.account)).toEqual([...])`; `:238-245` the same for the dialog; `tokens.test.ts:55-57` no colour or length literal in `(app)/conta/+page.svelte`; `tokens.test.ts:70-74` every `.modal` declaration must `toMatch(/var\(--/)`. Round-1 gap 6 is closed: `checks.md:118-119` now names both tests by their real names, and I ran each as written | PASS |
| C32 | a `401` renders nothing and sends to `/entrar?next=%2Fconta` | WEB-1 both named tests PASS | `layout.test.ts:27-29` `loadPage` called with the `next` query, no child, no "Sair"; `page.test.ts:62-64` `loadPage` called with `/entrar?next=%2Fconta`, no email, no "Excluir conta" button | PASS |
| C33 | lint, types, the design review and the focus ring | LINT exit 0 · CHECK `361 FILES 0 ERRORS 0 WARNINGS` · WEB-1 `button variants keep the focus ring` PASS | `tokens.test.ts:28` the focus-ring test; the `web-design-guidelines` review is carried below and leaves no finding open | PASS |
| C34 | a non-422 failure shows a non-empty alert in the dialog, keeps it open, shows no "Senha incorreta.", re-enables the action, does not navigate | WEB-1 `shows a failure that is not the password` PASS | new at `d669a08`: `page.test.ts:183` `stubFetch(json(200,user), problem(500,'internal_error'), () => Promise.reject(new TypeError('Failed to fetch')))`; `:189` loops both failures; `:194` `expect(el, 'no alert in the dialog').toBeTruthy()` scoped to `dialog.querySelector('[role=alert]')`; `:197` `expect(alert.textContent?.trim()).toBeTruthy()`; `:198` `expect(description(input)).not.toContain('Senha incorreta.')`; `:199` `expect(dialog.open).toBe(true)`; `:200` `expect(loadPage).not.toHaveBeenCalled()`; `:201` `expect(action().disabled).toBe(false)`. All five clauses of the claim and both failure modes are asserted | PASS |
| C35 | the field's `form` is the modal's form, that form holds exactly one `button[type="submit"]`, and submitting it sends `POST /api/users/me/deletion` | WEB-1 `submits with Enter` PASS | new at `d669a08`: `page.test.ts:214` `expect(input.form).toBe(form)`; `:215` `expect(form.querySelectorAll('button[type="submit"]')).toHaveLength(1)`; `:221` `expect(new URL(requests[0].url).pathname).toBe('/api/users/me/deletion')`. The assertions match the check's own wording exactly. **Precision gap** (see Ranked gaps): against the binding source, "Enter envia o formulário", this is a structural proxy - no key is pressed, here or in C31 | PASS |
| C36 | `app.css` carries a narrow-screen rule for `.modal-actions` that stacks it in a column and stretches its buttons | WEB-1 `the modal actions take the full width on a narrow screen` PASS | new at `d669a08`: `tokens.test.ts:63` `appCss().match(/@media \(max-width: \d+px\) \{\s*\.modal-actions \{([^}]*)\}/)?.[1]`; `:64` `expect(rule, 'no narrow-screen rule for .modal-actions').toBeTruthy()`; `:65` `toContain('flex-direction: column')`; `:66` `toContain('align-items: stretch')`. The rule it reaches is `app.css:343-347` | PASS |
| C31 | seven screenshots at 1440x900, each a non-empty PNG, all seven different, each ending on a selector only its own state renders | DEV-3 PASS - **red at `136fd4c`, green at `d669a08`** | `screenshot.mjs:44-50` sets the `session` cookie over `Network.setCookie` before `Page.navigate`; `:54-59` `Runtime.evaluate` with `awaitPromise: true` throws on `exceptionDetails`, which exits non-zero before the PNG is written at `:62-63`. The per-state requirements are `dev_env_test.sh:803-809` (`need()` loops for the selector and throws otherwise), `:831-833` T-13 ready needs `.danger button`, `:834-836` T-13 loading needs `.app-header` then `[role=status]`, `:837-839` T-13 failure needs `.app-header` then `.account [role=alert]`, `:840-841` M-08 empty needs `dialog[open]`, `:842-846` M-08 shown asserts `#deletion-password.type === 'text'`, `:847-850` M-08 field error asserts the text is exactly `'Senha incorreta.'`, `:851-853` M-08 in flight needs `.modal-actions button[aria-busy=true]`; the seven-way `cksum` guard at `:856-863`. **I opened four of the seven PNGs**: `T-13-ready.png` is the Conta screen with the header, `E-mail: shots-…@x.com`, `[Sair]`, the "Excluir conta" section and its button; `T-13-loading.png` is the header with "Carregando…" and nothing else; `M-08-field-error.png` is the dialog over T-13 with "Senha incorreta." in red under the field; `M-08-deleting.png` is the dialog with the submit button widened by its spinner. Round-1's seven pictures of the login screen are gone | PASS |

## Coverage

*Rows whose authority the fix touched are **recomputed at `d669a08`**; the rest are
**carried from `136fd4c`**, where they were recomputed from the same authorities.*

| Set (size) | Recomputed from | Member -> proof | Unproven |
| --- | --- | --- | --- |
| `POST /api/users/me/deletion` statuses (5) | carried from `136fd4c` - plan `Surface` + `openapi.yaml` | `204` C3 · `400` C12 · `401` C10 · `403` C11 · `422` C8, C9 | - |
| Landing doors (4) | carried from `136fd4c` - plan `Landing` | 1 C1, C3, C8 · 2 C4 · 3 C4, C16 · 4 C25, C28, C30 | - |
| constraints relied on (3) | carried from `136fd4c` - `00003_accounts.sql`, `00004_password_resets.sql` | `sessions.user_id` cascade C4 · `password_resets.user_id` cascade C4 · `login_attempts` by email C4 | - |
| tables the deletion empties (4) | **recomputed at `d669a08`** - the live catalogue, walked by `testsupport.OwnedTables` from both call sites; the fix moved this authority | `users` C4, C16 · `sessions` C4, C16 · `password_resets` C4 · `login_attempts` C4, C13, C20; each is non-vacuous in C4, which fatals before the deletion on a walked table the fixture left empty (`account_deletion_test.go:166`) | - |
| `DeleteAccount` outcomes (5) | carried from `136fd4c` - the branches of `account.go:200-233` | empty password C9 · wrong password C8, C13, C17 · success C3, C4 · row already gone C15 · two at once C16 | - |
| `password` field codes on this route (2) | carried from `136fd4c` | `required` C9 · `invalid_password` C8, C19 | - |
| what a deletion must not touch (3) | carried from `136fd4c` | another student's rows C4 · `login_attempts` on a wrong password C13 · the login session on a wrong password C8 | - |
| T-13 states (5) | carried from `136fd4c` - the T-13 state table + plan `Observable` | Carregando C22 · Erro C23 · Sucesso C24 · Vazio n/a · unauthorised C32 | - |
| M-08 states (6) | **recomputed at `d669a08`** - the M-08 state table + the branches `+page.svelte` renders | Vazio/disabled C26 · Carregando C27 · senha errada C29 · Sucesso C29 · cancelado C28 · generic request failure (`+page.svelte:117-119`) C34 | - |
| "Convenções de interface" rules reaching this item (7) | **recomputed at `d669a08`** - `docs/wireframes.md` lines 46-58 | Cancelar left / destructive right / focus on Cancelar C25 · Esc closes C28 · "Mostrar" C25 · verb+object labels C24, C25 · no highlighted action drawn C30 · Enter submits C35 · narrow screen C36 | - |
| screen states with a screenshot (7) | **recomputed at `d669a08`** - the checks C22-C29 name them, C31 captures them | T-13 loading · T-13 failure · T-13 ready · M-08 empty · M-08 in flight · M-08 field error · M-08 password shown - all seven C31, each now gated on a state-specific selector and four inspected by eye | - |
| M-08 and T-13 elements and arrangement (12 + 6) | carried from `136fd4c` - the two drawings | every drawn element in C24, C25, C30; both document orders in C30 | - |
| interface review (2) | carried from `136fd4c` - plan AC 24, AC 25 | arrangement + tokens C30 · `web-design-guidelines`, lint, types C33 | - |
| secrets this feature must not log (3) | carried from `136fd4c` - ADR-0015 | typed password C18 · the deleting session's token C18 · another session's token C18 | - |

**Acceptance-criteria sweep**: carried from `136fd4c` - AC 1-25 each land on at least one check,
unchanged by this fix, which added no criterion. The three checks added here (C34, C35, C36) sit
under AC 24's binding source rather than adding a criterion.

**No startup-configuration row**: carried from `136fd4c`. The fix adds one package,
`api/internal/testsupport/owned.go`, which is test-only and joins no assembly.

## Test policy rows

*The `Screen` row was the unmet one at `136fd4c` and is **re-judged at `d669a08`**; the cascade
row classifies files the fix touched and is **re-judged at `d669a08`**; the other two are
**carried from `136fd4c`**.*

| Row | Files it classifies | Required proof | Expectation met |
| --- | --- | --- | --- |
| Decides, against the database (`app/account`: the deletion) | `api/internal/app/account/account.go` | one integration test against PostgreSQL 18 **and** one crossing the HTTP boundary | yes - carried from `136fd4c`; `deletion_test.go` asserts all five outcomes against a Testcontainers PostgreSQL, C3/C8/C9 cross the boundary |
| Entry point that decides nothing (the HTTP handler) | `api/internal/adapters/in/http/accounts.go` `DeleteOwnAccount` | one at the boundary per accepted input, rejected input and error path | yes - carried from `136fd4c`; accepted C3, rejected C9 and C12, error paths C8, C10, C11 |
| A cascade the database performs | `account_deletion_test.go`, `deletion_test.go`, `testsupport/owned.go` | one integration test that fills, deletes and counts, its table list derived from the catalogue | yes - re-judged at `d669a08`; the list comes from `testsupport.OwnedTables` at both call sites, `CountOwned` fatals on a walked table absent from `OwnershipPath` (proven by fault 1 below, which killed both call sites), and C4 still fatals before the deletion on a table the fixture left empty |
| Screen | `(app)/conta/+page.svelte`, `(app)/+layout.svelte` | one Vitest + `jsdom` test per screen, **plus the DEV screenshots**; one asserted case per `Observable` state, one arrangement test per drawing | yes - re-judged at `d669a08`; the two round-1 reasons it was short are both closed: the DEV screenshots pass at this `HEAD` (C31, DEV-3, inspected by eye) and M-08's generic failure state now has its asserted case (C34). 12 tests in `page.test.ts`, 5 in `layout.test.ts`, one arrangement test per drawing |

## Faults injected

*Verified at `d669a08`. Isolated in `git worktree add /tmp/v2/scratch HEAD`; the real tree's
`git status --porcelain` was empty before and is empty after (`diff` of the two captures is
empty), and the scratch worktree was removed with `git worktree remove --force`. No `git stash`
was used. Faults were chosen on the surfaces this fix touched or created, per the scoped-round
rule that an added assertion has never been made to fail once.*

| Mutation | Location | Narrowest covering proof | Killed |
| --- | --- | --- | --- |
| drop `"password_resets"` from the shared ownership map | `api/internal/testsupport/owned.go:58` (new file) | both call sites: `TestAccountDeletionLeavesNoRow` and `TestDeleteAccount/concurrent` | yes - `account_deletion_test.go:166: table "password_resets" reaches users but OwnershipPath does not say how to count one student's rows` and `deletion_test.go:161:` the same. The map is not a hand-kept list by another name: it cannot silently shrink |
| the non-password failure sets no message: `message = toUserError(error).message` -> `message = ''` (both the `else` branch and the `catch`) | `(app)/conta/+page.svelte:79,82` | `page.test.ts` "shows a failure that is not the password" (C34) | yes - `no alert in the dialog: expected null to be truthy` at `page.test.ts:194` |
| a second submit button in the modal form: Cancelar's `type="button"` -> `type="submit"` | `(app)/conta/+page.svelte:141` | `page.test.ts` "submits with Enter" (C35) | yes - `expected <button …(2)></button>` on the `toHaveLength(1)` |
| the narrow-screen rule stops stretching: `align-items: stretch` -> `align-items: center` | `web/src/lib/styles/app.css:346` | `tokens.test.ts` "the modal actions take the full width on a narrow screen" (C36) | yes - `expected '…flex-direction: column;…' to contain 'align-items: stretch'` |
| the in-flight state loses its marker: remove `aria-busy={pending}` from the submit button | `(app)/conta/+page.svelte:144` | `tests/dev/dev_env_test.sh web_account_screens` (C31) | yes - `Error: the script threw: Error: not in the M-08 in flight state: no .modal-actions button[aria-busy=true]`, `FAIL: M-08 in flight`, exit 1, and `M-08-deleting.png` was never written. No other proof in the suite notices this change, so it is C31's new state requirement that killed it |

Five faults, five distinct proofs forced to fail, across the shared test helper (both of its call
sites), the two new Vitest assertions, the new CSS assertion and the new screenshot state
requirement. No surviving mutant.

## web-design-guidelines review (C33, AC 25)

*Carried from `136fd4c`. The fix changed neither `(app)/conta/+page.svelte` nor the `.modal`
block of `app.css`, so the review it recorded still describes this `HEAD` - I confirmed with
`git show --stat d669a08` that neither file is in the diff.* The review found one deviation
(the submit button disabled while the field is empty), resolved as the wireframe's explicit
decision carried by AC 19, and left no finding open.

## Gate

`python3 .claude/skills/tlc-spec-lean/scripts/validate_verification.py delete-account`

## Ranked gaps

None blocking. Two precision gaps, both findings about the checks rather than failed checks, and
neither leaves a coverage member unproven:

1. **C16's strengthening is half vacuous** - `api/internal/app/account/deletion_test.go:156-166`.
   The `concurrent` subtest's fixture is `e.signUp` alone, which fills `users` and `sessions`
   and nothing else, so the walked `password_resets` count and the `login_attempts` count assert
   0 against tables that were empty before the deletion too. The fix did close round-1 gap 7 -
   the hand-written list is gone and `CountOwned` fatals on an unmapped table (fault 1) - but it
   did not carry over C4's vacuity guard (`account_deletion_test.go:166`), which is the half of
   door 3 that makes the walk mean something. The obligation itself is met non-vacuously by C4
   at the boundary, which is why this is a precision gap and not an unproven member. The cheap
   close is to call `fillAccount`'s equivalent in the `concurrent` fixture, or to copy the
   `n == 0` pre-check.
2. **C35 proves Enter structurally, not by pressing it** -
   `web/src/routes/(app)/conta/page.test.ts:214-221`. The check's own wording is honest about
   this and the assertions match it exactly, so the check passes as written; but the binding
   source says "Teclado: Enter envia o formulário", and nothing in the suite presses Enter -
   not here, where jsdom does not implement implicit submission, and not in C31, whose M-08
   shots click the button. The structural property is the right proxy (a form with exactly one
   submit button has an unambiguous default button), with one unstated edge: implicit submission
   does nothing while that default button is `disabled`, which it is until a password is typed.
   That is correct behaviour per AC 19, but it is the kind of interaction only a real key press
   settles. A DEV shot that dispatches Enter would close it.

**Observations about the screenshot proof** (not gaps):

- An invalid or missing `SESSION_COOKIE` can no longer pass. Every one of the seven shots now
  ends on a selector that only a logged-in render produces: `.danger button` and `dialog[open]`
  exist only in `(app)/conta/+page.svelte`, and `.app-header` only in the `ready` branch of
  `(app)/+layout.svelte`. With a 401 the layout renders nothing at all
  (`(app)/+layout.svelte:39-59` has no `unauthenticated` branch), so all seven throw.
- `.app-header` is indeed on every logged-in screen, so it cannot by itself prove the shot is
  T-13 - but it is never used alone. It is a precondition, always followed by a T-13-only
  selector: `[role=status]` (the only other `role="status"` in the tree is in `(public)/nova-senha`,
  outside this layout) and `.account [role=alert]`, which exists only in T-13's failed branch.
- The `hold`/`fail_me` preloads let the first `/users/me` through and hold the second. If the
  page's own request were the first, the layout's would be held and `.app-header` would never
  appear, so the shot would throw rather than capture the wrong state. The requirement is
  fail-safe about the ordering it depends on.
- `screenshot.mjs:60` sleeps 1500 ms between the state assertion and `Page.captureScreenshot`,
  so the picture is taken shortly after the state was confirmed rather than at the same instant.
  For these seven states that is harmless - the held promises never resolve - but it is worth
  knowing if a future state is transient on its own.
