# Delete account verification

**Verdict**: FAIL
**Profile**: standard
**Diff range**: 9e2fba9..136fd4c
**Round**: 1 - full
**Verifier**: independent sub-agent (author != verifier)

One check is red at `HEAD` (C31, reproduced twice), one `Test policy` row is therefore unmet,
one proof asserts its claim vacuously (C20's cascade counts), and one element the code renders
has no check (M-08's generic error alert). Everything else is proven with located evidence, and
all five injected faults were killed.

## Binding sources

| Source | Opened | Contradiction | Uncovered |
| --- | --- | --- | --- |
| `docs/wireframes.md` T-13 Conta (drawing + state table, lines 249-272) | yes - read in the tree | none - title, `E-mail:` prefix, `[Sair]`, "Excluir conta" heading, its sentence and its button all appear, in the drawn order | - |
| `docs/wireframes.md` M-08 Excluir conta (drawing + state table, lines 274-300) | yes - read in the tree | none - title, both paragraphs, the label, the field with "Mostrar", `[Cancelar]` then `[Excluir conta de vez]`, in the drawn order | M-08's generic error alert (`+page.svelte:117-119`, the `message` branch for a non-422 failure) is rendered by the code, is not in the drawing, and no check names it |
| `docs/wireframes.md` "Convenções de interface" (lines 46-58) | yes - read in the tree | none - "Cancelar" left, destructive right, initial focus on "Cancelar", Esc as Cancelar, "Mostrar" on the password field, no `[[highlighted]]` action drawn on either screen, all honoured | "Enter envia o formulário" and "Tela estreita" (`.modal-actions` stacking at `max-width: 480px`, `app.css:341-346`) are decided here, implemented, and have no check |
| `docs/wireframes.md` header (line 38 + drawing) | yes | none - the drawing's `[Conta] [Sair]` is what shipped; the prose's "um menu" is resolved as a plan assumption | - |
| `docs/api-map.md` "Contas" | yes - read in the tree | none - route, `{ password }`, `204` + cleared cookie, `422 invalid_password`, and the stated reason it is not a `401`, all match `openapi.yaml` and the handler | - |
| `docs/user-stories.md` US-05 + `docs/requirements.md` RF-08, RF-40, RNF-23 | yes | none - all three US-05 acceptance lines land on AC 1-6 and on C3, C6, C7, C8 | - |
| `docs/data-model.md` "Convenções"/"Posse" + `docs/backlog/README.md` "Valem para todos os itens" | yes | none - the cascade rule is what door 2 relies on, and the test every later item extends exists (C4) | - |

Enumeration note (not an exemption): the checks put no blanket "visual fidelity is unproven"
clause in place. Colour, spacing and type weight are held by the design system through C30's
token assertion and C33's focus-ring assertion, and every selector-reachable element and the
document order of both screens are enumerated in C24, C25 and C30. The three Uncovered cells
above are what the enumeration found missing.

## Checks

| Check | Claim | Proof run | Evidence | Result |
| --- | --- | --- | --- | --- |
| C1 | contract declares the operation, its body and its 5 statuses | `go -C api test ./internal/adapters/in/http -run '^TestPublicOperations$'` - PASS | `accounts_test.go:497` - `"/users/me/deletion": {"204","400","401","403","422"}` compared by `slices.Equal(got, wantCodes)` at `:516`; absence from the public list at `accounts_test.go:493`. `operationId`, the exact body and the `Set-Cookie` declaration are settled by the generated types `api.gen.go:217` (`DeleteOwnAccountJSONBody{Password string}`) and `api.gen.go:1134` (`DeleteOwnAccount204ResponseHeaders{SetCookie}`), which C2 proves are regenerated from the committed `openapi.yaml` | PASS |
| C2 | generated Go and TS match the changed contract | `tests/dev/dev_env_test.sh generated_code_up_to_date` - PASS | `tests/dev/dev_env_test.sh:449` - `scripts/check-generated.sh \|\| fail "the drift check fails on a clean tree"` | PASS |
| C3 | `204`, empty body, one clearing `Set-Cookie` | `go -C api test ./internal/adapters/in/http -run '^TestDeleteAccount$'` - `deleted` PASS | `account_deletion_test.go:49-55` - `r.code != 204`, `len(r.body) != 0`, then `checkClearedCookie` at `:23-27` - `c.Value != "" \|\| c.MaxAge != -1 \|\| c.Path != "/api" \|\| !c.HttpOnly` | PASS |
| C4 | every owned table empty, list walked from the catalogue, another student untouched | `go -C api test ./internal/adapters/in/http -run '^TestAccountDeletionLeavesNoRow$'` - PASS | `account_deletion_test.go:158` - `len(owned) < 2` fatal; `:163` - `countOwned(...) == 0` before the deletion is fatal ("would pass vacuously"); `:181-183` - `countOwned(table, id) != 0` after; `:184-186` - `countOwned(table, other) == 0` fails; `:188` - `login_attempts` by email `!= 0`; `countOwned` at `:243` fatals on a table missing from `ownershipPath` | PASS |
| C5 | both of the student's cookies answer `401` | same invocation - `sessions_gone` PASS | `account_deletion_test.go:67-69` - `checkProblem(t, label, h.send(...GET /api/users/me...), 401, Unauthenticated)` over both tokens | PASS |
| C6 | the email is free, new id | same invocation - `email_free` PASS | `account_deletion_test.go:77-79` - `after, _ := h.signUp(...)` (fatals on a non-`201`) then `if after == before` | PASS |
| C7 | login with the deleted email is `401 invalid_credentials` | same invocation - `login_refused` PASS | `account_deletion_test.go:90` - `checkProblem(t, "login after the deletion", r, 401, InvalidCredentials)` | PASS |
| C8 | wrong password: `422`, exact `errors`, no row touched, still logged in | same invocation - `wrong_password` PASS | `account_deletion_test.go:99` - `checkPasswordError(..., InvalidPassword)`, which at `:34-37` asserts `422`/`ValidationFailed` and `slices.Equal(*r.problem.Errors, []FieldError{{Field:"password", Code:code}})`; `:101` counts unchanged; `:104` `GET /api/users/me` is `200` | PASS |
| C9 | `{}` and `{"password":""}` both `422 required`, no row deleted | same invocation - `password_required` PASS | `account_deletion_test.go:113` - `checkPasswordError(t, body, ..., Required)` over both bodies; `:115` counts unchanged | PASS |
| C10 | no session and an unknown cookie both `401`; the contract walk classifies the route | `-run '^TestContractSecurity$'` PASS and `^TestDeleteAccount$` - `unauthenticated` PASS | `accounts_test.go:461-463` - `if !op.public && !unauthenticated { t.Errorf(...) }` over every contract operation; `account_deletion_test.go:127` - `checkProblem(..., 401, Unauthenticated)` for both tokens, `:129` counts unchanged | PASS |
| C11 | cross-site and foreign Origin: `403`, nothing deleted | `-run '^TestCrossOrigin$'` - `account_deletion` PASS | `accounts_test.go:586` - `checkProblem(t, label, r, 403, CrossOriginRequest)`; `:588` - `users` rows still `1`; `:591` - `GET /api/users/me` still `200` | PASS |
| C12 | invalid JSON: `400 malformed_request`, nothing deleted | `^TestDeleteAccount$` - `malformed` PASS | `account_deletion_test.go:137` - `checkProblem(t, "malformed", r, 400, MalformedRequest)`; `:139` counts unchanged | PASS |
| C13 | neither a wrong nor a right confirmation writes a `login_attempts` row | `go -C api test ./internal/app/account -run '^TestDeleteAccount$'` - `records_no_attempt` PASS | `deletion_test.go:82` and `:88` - `count(*) FROM login_attempts WHERE email = 'ana@x.com'` `!= 0` after each call | PASS |
| C14 | a blocked email still deletes with the right password | same invocation - `blocked_email` PASS | `deletion_test.go:104` - `errors.As(err, &blocked)` proves the email is blocked first; `:107` `DeleteAccount(...) != nil` fatal; `:110` `users` rows `!= 0`; `:113` attempts `!= 0`. Precision: the check says "a login answers `429`"; the assertion is `account.BlockedError` at the use case, the layer the check names | PASS |
| C15 | an account already gone returns nil and deletes nothing | same invocation - `already_gone` PASS | `deletion_test.go:122` - `DeleteAccount(ctx, u.ID, ...) != nil` after the row was deleted; `:125` - the same for an id that never existed | PASS |
| C16 | two concurrent deletions both return nil, nothing left | same invocation - `concurrent` PASS | `deletion_test.go:144` `close(start)` releases both goroutines; `:147` both errors nil; `:151-158` `count(*) = 0` over `users`, `sessions`, `password_resets`. Precision: "no row of that student is left in any table" is asserted over a hand-written list of three, not the catalogue walk C4 uses, and `login_attempts` is not among them | PASS |
| C17 | `Verify` runs with no transaction open, one `UnitOfWork.Do` on a refusal, called once with the stored hash | same invocation - `verifies_outside_the_transaction` PASS | `deletion_test.go:185` - `after - before != 1`; `:189` - `len(openAt) != 1`; `:192` - `openAt[0] != 0`; `:195` - `verified[0] != hash`; `:206` - `openAt[1] != 0` for the successful call | PASS |
| C18 | password and both session tokens absent from logs and spans; email only masked | `-run '^TestSecretsNotInTelemetry$'` PASS | `accounts_test.go:698` - `secrets := []string{password, token, signUpToken, deletionToken, "tel@x.com"}`; `:700` - `if logs == "" { t.Fatal("no log output: the check would pass vacuously") }`; the deletion requests that feed it at `:689-694` | PASS |
| C19 | `ErrInvalidPassword` -> `invalid_password`, a valid contract code, documented | `-run '^TestErrorCodesComplete$'` PASS | `accounts_test.go:608` - `if !InvalidPassword.Valid()`; `:611-614` - `docs/api-map.md` must contain `` `invalid_password` ``. The `fieldCodes` entry itself has no direct assertion there; it is settled behaviourally and more strongly by C8's exact `errors` body | PASS |
| C20 | DEV: wrong password changes nothing, right one answers `204` and empties the account's rows, the email signs up again | `tests/dev/dev_env_test.sh exec_account_deletion` - PASS | `dev_env_test.sh:741` `422`, `:742` session still `200`, `:746` `204`, `:748` `users` count `0`, `:749` `login_attempts` count `0`, `:755` cookie now `401`, `:757-759` re-signup `201`. **Precision gap**: `:751` and `:753` count `sessions`/`password_resets` through `JOIN users u ON u.id = s.user_id WHERE u.email = ...`; with the `users` row deleted that join returns 0 whatever those tables hold, so those two assertions cannot fail. The obligation is met by C4, which counts by `user_id` | PASS |
| C21 | "Conta" links to `/conta` before "Sair" | `npm --prefix web test -- 'src/routes/(app)/layout.test.ts'` - PASS | `layout.test.ts:67` - `expect(conta.getAttribute('href')).toBe('/conta')`; `:69` - `expect(actions).toEqual(['Conta', 'Sair'])` over the `nav`'s children | PASS |
| C22 | loading state, no email, exactly one request | `npm --prefix web test -- 'src/routes/(app)/conta/page.test.ts'` - PASS | `page.test.ts:38-40` - `getByRole('status').textContent === 'Carregando…'`, `queryByText('E-mail: …')` null, `requests` length `1`; `:43` still `1` after resolving | PASS |
| C23 | `500` and a rejected `fetch` both show the message and "Tentar de novo" retries | same invocation - PASS | `page.test.ts:47` loops both failures; `:51` - `expect(alert.textContent).toBe('Não foi possível carregar. Tente de novo.')`; `:52-53` - click "Tentar de novo" then `ready()` | PASS |
| C24 | T-13 ready shows all six elements | same invocation - PASS | `page.test.ts:71-75` - `heading level 1 === 'Conta'`, `button 'Sair'`, `heading 'Excluir conta' level 2`, `getByText('Apaga todos os seus dados. Não pode ser desfeito.')`, `button 'Excluir conta'`; the email via `ready()` at `:20` | PASS |
| C25 | M-08 opens as a modal with its texts, field, "Mostrar", button order and initial focus | same invocation - PASS | `page.test.ts:28-29` - `dialog.open === true` and `modals.slice(before) === [dialog]` (so `showModal`, not `show`); `:86-88` texts; `:91-93` `input.type` `password` -> `text`; `:97` - `expect(buttons).toEqual(['Cancelar','Excluir conta de vez'])`; `:98` - `document.activeElement === button 'Cancelar'` | PASS |
| C26 | the action is disabled while the field is empty | same invocation - PASS | `page.test.ts:106` - `expect(action().disabled).toBe(true)`; `:108` - `false` after one character | PASS |
| C27 | disabled in flight, no second request | same invocation - PASS | `page.test.ts:128` - `expect(action().disabled).toBe(true)` while pending; `:131` - `expect(requests).toHaveLength(sent)` after a second click | PASS |
| C28 | Cancelar and Esc close, clear the password, send nothing | same invocation - PASS | `page.test.ts:144` and `:150` - `expect(dialog.open).toBe(false)` after the click and after `pressEsc`; `:147` and `:153` - `expect(typed().value).toBe('')` on reopening; `:155` - `expect(loadPage).not.toHaveBeenCalled()`; `:154` `ready()` keeps the email | PASS |
| C29 | `422 invalid_password` keeps M-08 open with the message; `204` calls `loadPage('/entrar')` | same invocation - PASS | `page.test.ts:171` - `expect(description(input)).toContain('Senha incorreta.')`; `:172` - `aria-invalid === 'true'`; `:173` - `dialog.open === true`; `:174` - `loadPage` not called; `:179` - `expect(loadPage).toHaveBeenCalledWith('/entrar')`. Precision: "`goto` is never called" has no assertion; the component imports no `goto` | PASS |
| C30 | both arrangements equal the drawings; the new CSS is all tokens | `npm --prefix web test -- 'src/routes/(app)/conta/page.test.ts'` and `'src/lib/styles/tokens.test.ts'` - PASS | `page.test.ts:187-194` - `expect(arrangement(.account)).toEqual([...six drawn rows...])`; `:196-203` - the same for the dialog's six rows; `tokens.test.ts:55-57` - no colour or length literal in `(app)/conta/+page.svelte`; `tokens.test.ts:70-71` - every `.modal` declaration must `toMatch(/var\(--/)`. **Note**: the check's second proof command, `-t 'uses only tokens'`, does not match the modal test's name ("the modal block of the design system declares only tokens"), so as written it runs only half the claim; I ran the whole file | PASS |
| C32 | a `401` renders nothing and sends to `/entrar?next=%2Fconta` | both web files - PASS | `layout.test.ts:27-29` - `loadPage` called with the `next` query, no child, no "Sair"; `page.test.ts:62-64` - `loadPage` called with `/entrar?next=%2Fconta`, no email, no "Excluir conta" button | PASS |
| C33 | lint, types, the design review and the focus ring | `npm --prefix web run lint` exit 0 · `npm --prefix web run check` - `361 FILES 0 ERRORS 0 WARNINGS` · `tokens.test.ts -t 'button variants keep the focus ring'` PASS | `tokens.test.ts:28` - the focus-ring test; the `web-design-guidelines` review is recorded below and leaves no finding open | PASS |
| C31 | seven screenshots of seven distinct states at 1440 x 900 | `tests/dev/dev_env_test.sh web_account_screens` - **FAIL, twice** (11:23 and 11:24) | `dev_env_test.sh:811` fails with `the script threw: TypeError: Cannot read properties of null (reading 'click')` - `document.querySelector('.danger button')` is null, because the shared `CHROME_PROFILE` did not carry the login into the next Chrome process. Only four PNGs are written; `T-13-ready.png` is a picture of the **login screen** (read and confirmed visually), which is the vacuous outcome this check exists to prevent | **FAIL** |

## Coverage

| Set (size) | Recomputed from | Member -> proof | Unproven |
| --- | --- | --- | --- |
| `POST /api/users/me/deletion` statuses (5) | plan `Surface` + `openapi.yaml` responses | `204` C3 · `400` C12 · `401` C10 · `403` C11 · `422` C8, C9 | - |
| Landing doors (4) | plan `Landing` | 1 C1, C3, C8 · 2 C4 · 3 C4 · 4 C25, C28, C30 | - |
| constraints relied on (3) | `00003_accounts.sql`, `00004_password_resets.sql`, `docs/data-model.md` "Posse" | `sessions.user_id` cascade C4 · `password_resets.user_id` cascade C4 · `login_attempts` without a foreign key, by email C4 | - |
| tables the deletion empties (4) | the live catalogue, walked by the test itself | `users` C4 · `sessions` C4 · `password_resets` C4 · `login_attempts` C4, C13 | - |
| `DeleteAccount` outcomes (5) | the branches of `account.go:200-233` | empty password C9 · wrong password C8, C13, C17 · success C3, C4 · row already gone C15 · two at once C16 | - (a `Passwords.Verify` infrastructure error is propagation, not an outcome, and the plan does not enumerate it) |
| `password` field codes on this route (2) | the contract's `FieldErrorCode` reachable here | `required` C9 · `invalid_password` C8, C19 | - |
| what a deletion must not touch (3) | plan AC 6, AC 9 | another student's rows C4 (`countOwned(table, other)` and `login_attempts` of `bob@x.com`) · `login_attempts` on a wrong password C13 · the login session on a wrong password C8 | - |
| T-13 states (5) | `docs/wireframes.md` T-13 state table + plan `Observable` | Carregando C22 · Erro C23 · Sucesso C24 · Vazio n/a (the drawing has one email) · unauthorised C32 | - |
| M-08 states (6) | `docs/wireframes.md` M-08 state table + the branches `+page.svelte` renders | Vazio/disabled C26 · Carregando C27 · senha errada C29 · Sucesso C29 · cancelado C28 · **generic request failure (`message` alert, `+page.svelte:117-119`)** | **the generic failure state has no check** |
| M-08 and T-13 elements and arrangement (12 + 6) | the two drawings, element by element | every drawn element in C24, C25, C30; both document orders in C30 | - |
| "Convenções de interface" rules that reach this item (7) | `docs/wireframes.md` lines 46-58 | Cancelar left / destructive right / focus on Cancelar C25 · Esc closes C28 · "Mostrar" C25 · verb+object labels C24, C25 · no highlighted action drawn C30 (`button-secondary` twice) · **Enter submits** · **narrow screen** | **"Enter envia o formulário" and "Tela estreita" have no check** |
| screen states with a screenshot (7) | the checks C22-C29 name them | all seven rest on C31 | **all 7 - C31 is red** |
| interface review (2) | plan AC 24, AC 25 | arrangement + tokens C30 · `web-design-guidelines`, lint, types C33 | - |
| secrets this feature must not log (3) | ADR-0015 + the request's inputs | typed password C18 · the deleting session's token C18 · another session's token C18 | - |

**Acceptance-criteria sweep (plan AC 1-25).** Every criterion lands on at least one check:
1 C3 · 2 C4 · 3 C5 · 4 C6 · 5 C7 · 6 C8 · 7 C9 · 8 C10, C11 · 9 C13 · 10 C14 · 11 C12 · 12 C15 ·
13 C16 · 14 C21 · 15 C22, C32 · 16 C23 · 17 C24 · 18 C25 · 19 C26 · 20 C27 · 21 C28 · 22 C29 ·
23 C29 · 24 C30, C31 · 25 C33. No criterion beyond AC 25 was uncovered, so the author's late
find was the only one.

**No startup-configuration row.** `cmd/api` builds the same `Options.Accounts` assembly the
handler joins and the route is mounted by the generated router; this diff adds no environment
variable and no wiring, which I confirmed by reading the diff of `api.gen.go` and `accounts.go`.

## Test policy rows

| Row | Files it classifies | Required proof | Expectation met |
| --- | --- | --- | --- |
| Decides, against the database (`app/account`: the deletion) | `api/internal/app/account/account.go` | one integration test against PostgreSQL 18 **and** one crossing the HTTP boundary | yes - `deletion_test.go` asserts all five outcomes case by case against a Testcontainers PostgreSQL; C3, C8, C9 cross the boundary for the three a request can reach |
| Entry point that decides nothing (the HTTP handler) | `api/internal/adapters/in/http/accounts.go` `DeleteOwnAccount` | one at the boundary per accepted input, rejected input and error path | yes - accepted C3, rejected C9 and C12, error paths C8, C10, C11 |
| A cascade the database performs | `account_deletion_test.go` `TestAccountDeletionLeavesNoRow` | one integration test that fills, deletes and counts, its table list derived from the catalogue | yes - the list comes from a recursive `information_schema` walk, a table the walk finds with no `ownershipPath` entry fatals, and a table the fixture left empty fatals before the deletion |
| Screen | `(app)/conta/+page.svelte`, `(app)/+layout.svelte` | one Vitest + `jsdom` test per screen, **plus the DEV screenshots**; one asserted case per `Observable` state, one arrangement test per drawing | **no** - the Vitest side is complete (10 tests, one arrangement test per drawing), but the DEV screenshots this row requires do not pass at `HEAD` (C31), and M-08's generic failure state has no asserted case |

## Faults injected

Isolated in `git worktree add /tmp/verify-scratch-0008 HEAD`; the real tree's
`git status --porcelain` was empty before and empty after, and the scratch was removed.

| Mutation | Location | Narrowest covering proof | Killed |
| --- | --- | --- | --- |
| the cleared cookie becomes a live one: `s.sessionCookie("")` -> `s.sessionCookie("still-here")` | `http/accounts.go:128` | `TestDeleteAccount/deleted` | yes |
| the `login_attempts` deletion is dropped: `return tx.Users().ClearFailures(ctx, u.Email)` -> `return nil` | `app/account/account.go:231` | `TestAccountDeletionLeavesNoRow` | yes - `login_attempts rows of the email: 1, want 0` |
| a wrong password is accepted: `if !ok {` -> `if false {` | `app/account/account.go:220` | `TestDeleteAccount/records_no_attempt`, `/verifies_outside_the_transaction`, and `TestDeleteAccount/wrong_password` at the boundary | yes |
| the empty-password guard is dropped: `if password == "" {` -> `if false {` | `app/account/account.go:203` | `TestDeleteAccount/password_required` | yes - `errors [{invalid_password password}], want [{required password}]` |
| the action stays enabled with an empty field: `disabled={!password \|\| pending}` -> `disabled={pending}` | `(app)/conta/+page.svelte:144` | `page.test.ts` "keeps the action disabled until a password is typed" | yes |

Five faults, five distinct proofs forced to fail, across the HTTP boundary, the cascade test, the
use case and the screen. No surviving mutant.

## web-design-guidelines review (C33, AC 25)

Rules fetched from `vercel-labs/web-interface-guidelines`. Files reviewed:
`web/src/routes/(app)/conta/+page.svelte` and the `.modal` block of `web/src/lib/styles/app.css`.

```
## web/src/routes/(app)/conta/+page.svelte

web/src/routes/(app)/conta/+page.svelte:144 - submit button disabled while the field is empty,
  against "submit button stays enabled until the request starts" - DEVIATION, NOT A FINDING:
  docs/wireframes.md fixes it ("Sem senha: 'Excluir conta de vez' desabilitado") and the plan
  carries it as AC 19. The wireframe is the binding visual source for this item, so the
  specific decision outranks the general rule. Recorded, not left open.

(everything else: pass)
  :90  loading copy uses "…", role="status" announces it
  :95,:118 decorative icons carry alt="" with explicit width/height (no CLS)
  :97,:103,:107 actions are <button>, navigation in the header is <a> (+layout.svelte:46)
  :93,:105 headings are hierarchical, h1 then h2
  :121-133 label/for pair, autocomplete="current-password", correct type toggle,
           aria-invalid + aria-describedby on error
  :77  the field with the error takes focus on submit
  :134 "Mostrar"/"Ocultar" is a text button, so no aria-label is owed
  :141-147 specific button labels; the destructive action is behind a confirmation
  :145 spinner during the request; app.css:214 stops it under prefers-reduced-motion
  :152-171 no transition: all, no outline-none, every value a token

## web/src/lib/styles/app.css (.modal block)

✓ pass
  :320-325 native <dialog>: top layer, backdrop, focus containment and Esc from the browser
  :330 overscroll-behavior: contain on the modal body
  :341-346 actions stack full-width under 480px
  no outline-none, no transition: all, no literal colour or length
```

No finding left open.

## Observations about the repository (not this feature)

- The pre-existing flakiness the brief warns about (item 0007's `TestVerifyPasswordReset` /
  `TestRedeemPasswordReset`) did not appear: I ran the two packages by name alternation, not the
  whole suite. Both files are untouched by this diff (`git diff --stat` lists neither), so
  nothing here could have caused it.
- C4's walk cannot find a table that holds student data with **no** foreign key chain to `users`.
  That is the gap `login_attempts` already occupies and which door 3 names explicitly; a future
  item adding such a table would have to name it by hand. The author's claim that a table the
  walk *finds* cannot escape is correct: `countOwned` fatals on a missing `ownershipPath` entry
  (`account_deletion_test.go:243`) and a zero count before the deletion fatals as vacuous
  (`:163`).
- `tests/dev/screenshot.mjs` kills Chrome with `proc.kill()` and waits for `exit`, but Chrome
  flushes its cookie store asynchronously; that is the likely reason the shared `CHROME_PROFILE`
  lost the session between runs here.

## Gate

`python3 .claude/skills/tlc-spec-lean/scripts/validate_verification.py delete-account`

## Ranked gaps

1. **C31 is red at `HEAD`** - `tests/dev/dev_env_test.sh:811` - reproduced twice. The shared
   `CHROME_PROFILE` does not carry the login into the next Chrome process, so `/conta` renders
   the login screen and `document.querySelector('.danger button')` is null. `T-13-ready.png` is
   a picture of the login screen. This also leaves the `Screen` `Test policy` row unmet and all
   seven members of the screenshot coverage set unproven.
2. **C31's duplicate-image guard does not make the seven states genuine** -
   `tests/dev/dev_env_test.sh:821-827` - the three T-13 shots run no script and assert no
   content, so when the session is lost they are three *different* pictures of the login screen
   (5.8 KB, 12.5 KB and 64 KB here) and pass the `cksum` comparison. Only the throw on a null
   selector in the four M-08 shots caught the run. The hardening is real but partial.
3. **C20 asserts two of its cascade counts vacuously** - `tests/dev/dev_env_test.sh:751,753` -
   `sessions` and `password_resets` are counted through a join on the `users` row that was just
   deleted, so those two lines return 0 whatever the tables hold. Count by `user_id` captured
   before the deletion, as C4 does.
4. **M-08's generic failure state has no check** - `(app)/conta/+page.svelte:117-119` - the
   `message` alert is rendered for a non-422 failure, is not in the M-08 drawing, and no check
   names it.
5. **Two "Convenções de interface" rules are implemented but unchecked** - "Enter envia o
   formulário" (the `<form onsubmit>` at `+page.svelte:113`) and "Tela estreita"
   (`app.css:341-346`).
6. **C30's second proof command does not run the claim it names** - `checks.md:118` - `-t 'uses
   only tokens'` does not match `tokens.test.ts:62` ("the modal block of the design system
   declares only tokens"). The assertion exists and passes; the command in the artifact is stale.
7. **C16 asserts "no row in any table" over a hand-written list of three** -
   `deletion_test.go:151-158` - `login_attempts` is not among them, and the list is exactly the
   kind door 3 rejected for C4.
