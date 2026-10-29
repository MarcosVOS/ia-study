# Delete account verification

**Verdict**: PASS
**Profile**: standard
**Diff range**: 9e2fba9..e2b1da9
**Round**: 3 - scoped
**Verifier**: independent sub-agent (author != verifier), a third instance, no inherited context

Round 2 (at `d669a08`) returned PASS with two precision gaps recorded as findings about the
checks. The fix under review is the single commit `e2b1da9`, which touches test code and the two
artifacts only - `git show --stat e2b1da9` lists `deletion_test.go`, `page.test.ts`, `checks.md`
and `verification.md`, and no production file. This round is scoped to that diff: **C16** and
**C35**. Every proof was re-run in full at this `HEAD` - that part is never carried, even in a
narrow round - and every other section says whether it is `verified at e2b1da9` or
`carried from d669a08`.

The two headline judgements of this round:

- **C16's new vacuity guard is real.** It covers every table the subtest's deletion assertions
  count except `users`, whose row the fixture creates unconditionally. I could not construct a
  surviving vacuity case, and I proved the fix closed a live hole rather than documenting one:
  the identical fault (`ClearFailures` dropped from `DeleteAccount`) **survives** the `concurrent`
  subtest at `d669a08` and is **killed** by it at `e2b1da9`.
- **C35's open precision gap is acceptable, not a FAIL.** I verified the `requestSubmit()`
  semantics myself in this repository's own jsdom rather than taking the author's word, and the
  corrected claim is accurate on every point. The gap is enumerated, names the one clause it
  leaves, and the binding convention is not uncovered - it has a check. One narrowing finding:
  the clause the check calls unprovable in jsdom *is* provable there, by clicking the default
  button rather than pressing Enter. That is recorded as a precision gap, not a verdict.

## Binding sources

*Carried from `d669a08`, where the `Uncovered` column was re-judged and every cell was empty.
Step 1 re-runs only where the fix touched the interface: `e2b1da9` changes no `.svelte`, no
`app.css` and no `docs/`, so the comparison between the design and the code cannot have moved.
What the fix did touch is the **wording of C35**, whose source is the "Convenções de interface"
row - that row's coverage is re-judged at `e2b1da9` below and stays covered, because C35 still
exists and still carries a proof.*

| Source | Opened | Contradiction | Uncovered |
| --- | --- | --- | --- |
| `docs/wireframes.md` T-13 Conta (drawing + state table) | yes - carried from `d669a08` | none | - |
| `docs/wireframes.md` M-08 Excluir conta (drawing + state table) | yes - carried from `d669a08` | none | - |
| `docs/wireframes.md` "Convenções de interface" (line 52, "Teclado") | yes - re-opened at `e2b1da9` | none | - |
| `docs/wireframes.md` header (`[Conta] [Sair]`) | yes - carried from `d669a08` | none | - |
| `docs/api-map.md` "Contas" | yes - carried from `d669a08` | none | - |
| `docs/user-stories.md` US-05 + RF-08, RF-40, RNF-23 | yes - carried from `d669a08` | none | - |
| `docs/data-model.md` "Posse" + `docs/backlog/README.md` | yes - carried from `d669a08` | none | - |

On the one source this round re-opened: `docs/wireframes.md:52` reads "**Teclado.** O primeiro
campo de cada formulário já vem com o foco; Enter envia o formulário; Esc fecha o modal, como
'Cancelar'." The clause binding this item is "Enter envia o formulário", and **C35 covers it**.
The question this round had to answer is not whether it is covered but whether the proof behind
it is strong enough; see the C35 judgement below. The convention is not left uncovered, and no
blanket exemption stands in for an enumeration: round 1's element-by-element enumeration of both
screens is what rounds 2 and 3 carry.

## Checks

*Proofs **verified at `e2b1da9`** - every one re-run here, batched by target, including the three
DEV functions. Citations **refreshed at `e2b1da9`** for the two files the fix touched
(`api/internal/app/account/deletion_test.go`, `web/src/routes/(app)/conta/page.test.ts`);
citations for untouched files **carried from `d669a08`**, where they were located line by line.*

Invocations run (all at `e2b1da9`, all exit 0):

- **GO-1** `go -C api test ./internal/adapters/in/http ./internal/app/account -run '^TestDeleteAccount$|^TestAccountDeletionLeavesNoRow$|^TestPublicOperations$|^TestContractSecurity$|^TestCrossOrigin$|^TestErrorCodesComplete$|^TestSecretsNotInTelemetry$' -count=1 -v` → `ok .../adapters/in/http 20.351s`, `ok .../app/account 8.152s`; all 7 top-level tests and all 15 subtests appear individually as `--- PASS`, `TestDeleteAccount/concurrent` among them
- **WEB-1** `npm --prefix web test -- --reporter=verbose` (the whole suite in one invocation) → 12 files, **58 tests passed**, each named test listed individually, `submits with Enter` included
- **LINT** `npm --prefix web run lint` → exit 0 · **CHECK** `npm --prefix web run check` → exit 0, `361 FILES 0 ERRORS 0 WARNINGS`
- **DEV-1** `tests/dev/dev_env_test.sh generated_code_up_to_date` → exit 0, `Generated code is up to date.`, `PASS`
- **DEV-2** `tests/dev/dev_env_test.sh exec_account_deletion` → exit 0, `PASS` (re-run rather than carried: the dev stack was already up, so it cost one minute, and C20 is the only proof of the deletion against a real running stack)
- **DEV-3** `SHOTS=/tmp/r3-shots tests/dev/dev_env_test.sh web_account_screens` → exit 0, `PASS`, seven PNGs written

**Nothing was carried in this section.** The parent brief allowed judging whether DEV-2 and DEV-3
were worth their minutes, since `e2b1da9` touches none of their inputs. I ran all three anyway:
`verify.md` is unconditional that green is a property of a commit, the stack was already running,
and the total cost was under four minutes - cheaper than writing the paragraph that would have
justified carrying them.

| Check | Claim | Proof run | Evidence | Result |
| --- | --- | --- | --- | --- |
| C1 | contract declares the operation, its body and its 5 statuses | GO-1 `TestPublicOperations` PASS | carried from `d669a08`: `accounts_test.go:497` - `"/users/me/deletion": {"204","400","401","403","422"}`, compared by `slices.Equal(got, wantCodes)` at `:516`; absent from the public list at `:493` | PASS |
| C2 | generated Go and TS match the changed contract | DEV-1 PASS | carried from `d669a08`: `tests/dev/dev_env_test.sh:449` - `scripts/check-generated.sh` guarded by `fail "the drift check fails on a clean tree"` | PASS |
| C3 | `204`, empty body, one clearing `Set-Cookie` | GO-1 `TestDeleteAccount/deleted` PASS | carried from `d669a08`: `account_deletion_test.go:49-55` - `r.code != 204`, `len(r.body) != 0`, then `checkClearedCookie` at `:23-27`, which errors on any of `c.Value != ""`, `c.MaxAge != -1`, `c.Path != "/api"`, `!c.HttpOnly` | PASS |
| C4 | every owned table empty, list walked from the catalogue, another student untouched | GO-1 `TestAccountDeletionLeavesNoRow` PASS | carried from `d669a08`: `account_deletion_test.go:161` `owned := testsupport.OwnedTables(t, h.pool)`, `:162` `len(owned) < 2` fatal; `:166` `testsupport.CountOwned(...) == 0` before the deletion is fatal ("would pass vacuously"); `:182-183` `!= 0` after; `:185-186` the other student's rows must survive; `:190` `login_attempts` by email | PASS |
| C5 | both of the student's cookies answer `401` | GO-1 `/sessions_gone` PASS | carried from `d669a08`: `account_deletion_test.go:67-69` - `checkProblem(t, label, h.send(...GET /api/users/me...), 401, Unauthenticated)` over both tokens | PASS |
| C6 | the email is free, new id | GO-1 `/email_free` PASS | carried from `d669a08`: `account_deletion_test.go:77-79` - `after, _ := h.signUp(...)` then `if after == before` | PASS |
| C7 | login with the deleted email is `401 invalid_credentials` | GO-1 `/login_refused` PASS | carried from `d669a08`: `account_deletion_test.go:90` - `checkProblem(t, "login after the deletion", r, 401, InvalidCredentials)` | PASS |
| C8 | wrong password: `422`, exact `errors`, no row touched, still logged in | GO-1 `/wrong_password` PASS | carried from `d669a08`: `account_deletion_test.go:99` - `checkPasswordError(..., InvalidPassword)`, which at `:34-37` asserts `422`/`ValidationFailed` and `slices.Equal(*r.problem.Errors, []FieldError{{Field:"password", Code:code}})`; `:101` counts unchanged; `:104` `GET /api/users/me` is `200` | PASS |
| C9 | `{}` and `{"password":""}` both `422 required`, no row deleted | GO-1 `/password_required` PASS | carried from `d669a08`: `account_deletion_test.go:113` - `checkPasswordError(t, body, ..., Required)` over both bodies; `:115` counts unchanged | PASS |
| C10 | no session and an unknown cookie both `401`; the contract walk classifies the route | GO-1 `TestContractSecurity` and `/unauthenticated` PASS | carried from `d669a08`: `accounts_test.go:461-463` - `if !op.public && !unauthenticated { t.Errorf(...) }` over every contract operation; `account_deletion_test.go:127` - `checkProblem(..., 401, Unauthenticated)` for both tokens, `:129` counts unchanged | PASS |
| C11 | cross-site and foreign Origin: `403`, nothing deleted | GO-1 `TestCrossOrigin/account_deletion` PASS | carried from `d669a08`: `accounts_test.go:586` - `checkProblem(t, label, r, 403, CrossOriginRequest)`; `:588` `users` rows still `1`; `:591` `GET /api/users/me` still `200` | PASS |
| C12 | invalid JSON: `400 malformed_request`, nothing deleted | GO-1 `/malformed` PASS | carried from `d669a08`: `account_deletion_test.go:137` - `checkProblem(t, "malformed", r, 400, MalformedRequest)`; `:139` counts unchanged | PASS |
| C13 | neither a wrong nor a right confirmation writes a `login_attempts` row | GO-1 `/records_no_attempt` PASS | refreshed at `e2b1da9` (same file, lines unmoved): `deletion_test.go:82` and `:88` - `count(*) FROM login_attempts WHERE email = 'ana@x.com'` `!= 0` after each call | PASS |
| C14 | a blocked email still deletes with the right password | GO-1 `/blocked_email` PASS | refreshed at `e2b1da9`: `deletion_test.go:104` `errors.As(err, &blocked)`; `:107` `DeleteAccount(...) != nil` fatal; `:110` `users` rows `!= 0`; `:113` attempts `!= 0`. Precision carried from `136fd4c`: the check says "a login answers `429`", the assertion is `account.BlockedError` at the use case, the layer the check names | PASS |
| C15 | an account already gone returns nil and deletes nothing | GO-1 `/already_gone` PASS | refreshed at `e2b1da9`: `deletion_test.go:122` `DeleteAccount(ctx, u.ID, ...) != nil` after the row was deleted; `:125` the same for an id that never existed | PASS |
| C16 | two concurrent deletions both return nil; no row in `users`, in any walked table, or in `login_attempts`, **each of which held at least one row of the student before the deletion** | GO-1 `/concurrent` PASS | **re-verified at `e2b1da9`**. Fixture: `deletion_test.go:135` `INSERT INTO password_resets (id, user_id) VALUES (uuidv7(), $1::uuid)`, `:136` `e.failures(t, "race@x.com", 1)`, `:137` `filled := map[string]int{"login_attempts": e.count(...)}`, `:138-140` `filled[table] = testsupport.CountOwned(...)` over `OwnedTables`. Deletion assertions: `:153` `close(start)`; `:155-158` both errors nil; `:162-163` `users` rows `0`; `:165-167` `len(tables) < 2` fatal; `:169-172` `CountOwned(...) != 0` over every walked table; `:174-175` `login_attempts WHERE email = 'race@x.com'`. **Vacuity guard**: `:178-181` `for table, before := range filled { if before == 0 { t.Errorf("%s had no row of the student before the deletion: its count proves nothing", table) } }`. Round 2's precision gap is closed, and closed on a live hole, not a theoretical one - see Faults 1 and 1b | PASS |
| C17 | `Verify` runs with no transaction open, one `UnitOfWork.Do` on a refusal, called once with the stored hash | GO-1 `/verifies_outside_the_transaction` PASS | refreshed at `e2b1da9` (shifted by the new fixture): `deletion_test.go:208` `if n := after - before; n != 1`; `:212` `len(openAt) != 1`; `:215` `openAt[0] != 0`; `:218` `verified[0] != hash`; `:229` `openAt[1] != 0` for the successful call | PASS |
| C18 | password and both session tokens absent from logs and spans; email only masked | GO-1 `TestSecretsNotInTelemetry` PASS | carried from `d669a08`: `accounts_test.go:698` - `secrets := []string{password, token, signUpToken, deletionToken, "tel@x.com"}`; `:700` - `if logs == "" { t.Fatal("no log output: the check would pass vacuously") }` | PASS |
| C19 | `ErrInvalidPassword` -> `invalid_password`, a valid contract code, documented | GO-1 `TestErrorCodesComplete` PASS | carried from `d669a08`: `accounts_test.go:608` `if !InvalidPassword.Valid()`; `:611-614` `docs/api-map.md` must contain `` `invalid_password` `` | PASS |
| C20 | DEV: wrong password changes nothing, right one answers `204` and empties the account's rows by the student's id, the email signs up again | DEV-2 PASS at `e2b1da9` | carried from `d669a08`: `dev_env_test.sh:728` `id="$(psql_dev "SELECT id FROM users WHERE email = '$email'")"` captured before the deletion, `:729` `[ -n "$id" ]`; pre-counts `:730`, `:732`, `:736-739` each `-ge 1`; post-counts `:751`, `:752`, `:754`, `:756` each `= 0`; `:758` the cookie now `401`; `:760-762` re-signup `201` | PASS |
| C21 | "Conta" links to `/conta` before "Sair" | WEB-1 `offers Conta before Sair` PASS | carried from `d669a08`: `layout.test.ts:67` `expect(conta.getAttribute('href')).toBe('/conta')`; `:69` `expect(actions).toEqual(['Conta', 'Sair'])` | PASS |
| C22 | loading state, no email, exactly one request | WEB-1 `shows the loading state` PASS | carried from `d669a08`: `page.test.ts:38-40` - `getByRole('status').textContent === 'Carregando…'`, `queryByText('E-mail: …')` null, `requests` length `1`; `:43` still `1` after resolving | PASS |
| C23 | `500` and a rejected `fetch` both show the message and "Tentar de novo" retries | WEB-1 `retries after a failure` PASS | carried from `d669a08`: `page.test.ts:47` loops both failures; `:51` `expect(alert.textContent).toBe('Não foi possível carregar. Tente de novo.')`; `:52-53` click "Tentar de novo" then `ready()` | PASS |
| C24 | T-13 ready shows all six elements | WEB-1 `shows the account` PASS | carried from `d669a08`: `page.test.ts:71-75` - `heading level 1 === 'Conta'`, `button 'Sair'`, `heading 'Excluir conta' level 2`, `getByText('Apaga todos os seus dados. Não pode ser desfeito.')`, `button 'Excluir conta'`; the email via `ready()` at `:20` | PASS |
| C25 | M-08 opens as a modal with its texts, field, "Mostrar", button order and initial focus | WEB-1 `opens M-08` PASS | carried from `d669a08`: `page.test.ts:28-29` `dialog.open === true` and `modals.slice(before) === [dialog]`; `:86-88` texts; `:91-93` `input.type` `password` -> `text`; `:97` `expect(buttons).toEqual(['Cancelar','Excluir conta de vez'])`; `:98` `document.activeElement === button 'Cancelar'` | PASS |
| C26 | the action is disabled while the field is empty | WEB-1 `keeps the action disabled until a password is typed` PASS | carried from `d669a08` (lines unmoved - the fix touched only lines after `:214`): `page.test.ts:106` `expect(action().disabled).toBe(true)`; `:108` `expect(action().disabled).toBe(false)` after one character | PASS |
| C27 | disabled in flight, no second request | WEB-1 `disables the action while deleting` PASS | carried from `d669a08` (lines unmoved): `page.test.ts:128` `await waitFor(() => expect(action().disabled).toBe(true))` while pending; `:131` `expect(requests).toHaveLength(sent)` after `fireEvent.click(action())` on the now-disabled default button | PASS |
| C28 | Cancelar and Esc close, clear the password, send nothing | WEB-1 `cancelling changes nothing` PASS | carried from `d669a08`: `page.test.ts:144` and `:150` `expect(dialog.open).toBe(false)`; `:147` and `:153` `expect(typed().value).toBe('')` on reopening; `:155` `expect(loadPage).not.toHaveBeenCalled()` | PASS |
| C29 | `422 invalid_password` keeps M-08 open with the message; `204` calls `loadPage('/entrar')` | WEB-1 `shows a wrong password and then deletes` PASS | carried from `d669a08`: `page.test.ts:171` `expect(description(input)).toContain('Senha incorreta.')`; `:172` `aria-invalid === 'true'`; `:173` `dialog.open === true`; `:174` `loadPage` not called; `:179` `expect(loadPage).toHaveBeenCalledWith('/entrar')`. Precision carried from `136fd4c`: "`goto` is never called" has no assertion; the component imports no `goto` | PASS |
| C30 | both arrangements equal the drawings; the new CSS is all tokens | WEB-1 `follows the wireframe drawings`, `account screens use only tokens`, `the modal block of the design system declares only tokens` - all three PASS individually | refreshed at `e2b1da9` (shifted +4 by the C35 edit): `page.test.ts:233` `expect(arrangement(document.querySelector('.account')))` .toEqual over six entries; `:242` `expect(arrangement(dialog)).toEqual` over six entries; `tokens.test.ts:55-57` no colour or length literal in `(app)/conta/+page.svelte`; `tokens.test.ts:70-74` every `.modal` declaration must `toMatch(/var\(--/)` | PASS |
| C31 | seven screenshots at 1440x900, each a non-empty PNG, all seven different, each ending on a selector only its own state renders | DEV-3 PASS at `e2b1da9` | carried from `d669a08`, where the pictures were opened by eye: `screenshot.mjs:44-50` sets the `session` cookie over `Network.setCookie`; `:54-59` `Runtime.evaluate` with `awaitPromise: true` throws on `exceptionDetails`. Per-state requirements `dev_env_test.sh:803-809` (`need()`), `:831-833`, `:834-836`, `:837-839`, `:840-841`, `:842-846`, `:847-850`, `:851-853`; the seven-way `cksum` guard at `:856-863`. At this `HEAD` I confirmed the run writes seven PNGs and exits 0; the UI they picture is byte-identical to `d669a08` | PASS |
| C32 | a `401` renders nothing and sends to `/entrar?next=%2Fconta` | WEB-1 both named tests PASS | carried from `d669a08`: `layout.test.ts:27-29` `loadPage` called with the `next` query, no child, no "Sair"; `page.test.ts:62-64` `loadPage` called with `/entrar?next=%2Fconta`, no email, no "Excluir conta" button | PASS |
| C33 | lint, types, the design review and the focus ring | LINT exit 0 · CHECK exit 0, `361 FILES 0 ERRORS 0 WARNINGS` · WEB-1 `button variants keep the focus ring` PASS | carried from `d669a08`: `tokens.test.ts:28` the focus-ring test; the `web-design-guidelines` review is carried below and leaves no finding open | PASS |
| C34 | a non-422 failure shows a non-empty alert in the dialog, keeps it open, shows no "Senha incorreta.", re-enables the action, does not navigate | WEB-1 `shows a failure that is not the password` PASS | carried from `d669a08` (lines unmoved): `page.test.ts:189` loops both failures; `:194` `expect(el, 'no alert in the dialog').toBeTruthy()` scoped to `dialog.querySelector('[role=alert]')`; `:197` `expect(alert.textContent?.trim()).toBeTruthy()`; `:198` `expect(description(input)).not.toContain('Senha incorreta.')`; `:199` `expect(dialog.open).toBe(true)`; `:200` `expect(loadPage).not.toHaveBeenCalled()`; `:201` `expect(action().disabled).toBe(false)` | PASS |
| C35 | the field's `form` is the modal's form, that form holds exactly one `button[type="submit"]`, so the default button is unambiguous, and `form.requestSubmit()` sends `POST /api/users/me/deletion`; **precision gap left open: no proof presses a real Enter** | WEB-1 `submits with Enter` PASS | **re-verified at `e2b1da9`**: `page.test.ts:214` `expect(input.form).toBe(form)`; `:215` `expect(form.querySelectorAll('button[type="submit"]')).toHaveLength(1)`; `:223` `form.requestSubmit()`; `:224` `await waitFor(() => expect(requests).toHaveLength(1))`; `:225` `expect(new URL(requests[0].url).pathname).toBe('/api/users/me/deletion')`. The assertions cover every clause of the corrected claim and add nothing it does not state. I verified the claim's `requestSubmit()` reasoning independently in this repository's own jsdom (see the C35 judgement) and it is accurate. Non-vacuous: Fault 2 | PASS |
| C36 | `app.css` carries a narrow-screen rule for `.modal-actions` that stacks it in a column and stretches its buttons | WEB-1 `the modal actions take the full width on a narrow screen` PASS | carried from `d669a08`: `tokens.test.ts:63` the `@media (max-width: …) { .modal-actions { … } }` match; `:64` `expect(rule, 'no narrow-screen rule for .modal-actions').toBeTruthy()`; `:65` `toContain('flex-direction: column')`; `:66` `toContain('align-items: stretch')`. The rule it reaches is `app.css:343-347` | PASS |

### The C16 judgement (verified at `e2b1da9`)

**Is the vacuity guard real, and does it cover every table the assertion counts?** Yes, with one
structurally harmless exception. The subtest's post-deletion assertions count three sets of
tables, and the guard is built from the same authority as two of them:

| Counted at | Table(s) | In `filled`? | Non-vacuous because |
| --- | --- | --- | --- |
| `:162` | `users` | **no** | `e.signUp` at `:132` creates the row unconditionally and fatals on failure; the count is `1` before the deletion by construction, not by assertion |
| `:169-172` | every table `OwnedTables` returns (today `sessions`, `password_resets`) | yes, `:138-140` | the same function builds both loops, so the key sets coincide; `sessions` is filled by `e.signUp`, `password_resets` by the explicit `INSERT` at `:135` |
| `:174-175` | `login_attempts` | yes, `:137` | seeded by `e.failures(t, "race@x.com", 1)` at `:136` |

I tried to construct a case where a count is still vacuous and found none:

- **The walk returns nothing, or shrinks.** Blocked before the guard by the pre-existing
  `len(tables) < 2` fatal at `:165-167`, which came out of round 1.
- **A new table joins the walk with no fixture row.** `filled[table]` is `0`, and the guard at
  `:178-181` errors. This is the case the guard exists for, and I proved it fires (Fault 1b).
- **A table joins the walk with no `OwnershipPath` entry.** `testsupport/owned.go:66` fatals with
  an instruction, on both the `filled` loop and the assertion loop. Round 2 killed this one.
- **An `OwnershipPath` predicate that matches nothing** (a typo, or a column renamed). The
  post-deletion count would read `0` and pass; the pre-deletion count reads `0` too, so the guard
  errors. The guard is therefore stronger than the gap asked for: it catches a wrong ownership
  predicate, not only an unfilled table.
- **Two `OwnedTables` calls disagreeing** (`:138` before, `:165` after). Both run against the one
  Testcontainers database of this subtest, over `information_schema` foreign keys that no test
  code alters, so the sets are identical. A table present only in the second call would be
  asserted without a guard - but nothing in this repository can produce that.
- **`users` itself** is the one count with no guard, because `OwnedTables` returns the children of
  `users`, never `users`. Recorded as a precision note below rather than a gap: a fixture that
  failed to create the user cannot reach the assertion.

**Does it matter?** This is the part that decides whether `e2b1da9` fixed something or merely
documented it, and it does fix something. I injected the fault the brief suggested - dropping
`ClearFailures` from `DeleteAccount`'s write transaction, so `login_attempts` survives - and ran
**the same fault at both commits**:

- at `d669a08`: `ok github.com/.../internal/app/account 2.351s` - **the mutant survives**
  `TestDeleteAccount/concurrent`, because nothing had written a `login_attempts` row for it to
  find
- at `e2b1da9`: `--- FAIL: TestDeleteAccount/concurrent`,
  `deletion_test.go:175: login_attempts rows of the email: 1, want 0` - **killed**

So before this commit, C16's `login_attempts` clause was an assertion no regression could reach,
and now it is one. C4 still carries the same obligation at the boundary; C16 now carries it too,
at the use case, where its own claim puts it.

### The C35 judgement (verified at `e2b1da9`)

**Is the corrected claim accurate about `requestSubmit()`?** Yes. I did not take the author's word
and I did not rely on reading the spec alone; I ran the semantics in the exact jsdom this suite
uses (`jsdom ^30.1.3`, resolved from `web/node_modules`), on a minimal form with one text input
and one submit button:

| Experiment | `submit` fired | `event.submitter` |
| --- | --- | --- |
| `form.requestSubmit()`, default button **disabled** | yes | `null` |
| `form.requestSubmit()`, default button enabled | yes | `null` |
| `form.requestSubmit(disabledButton)` | yes | the button |
| `disabledButton.click()` | **no** | - |
| enabled `button.click()` | yes | the button |
| synthetic `KeyboardEvent` Enter (keydown/keypress/keyup) on the field, button enabled or disabled | **no** | - |

That matches the HTML standard, which is why it is the right reading rather than a jsdom quirk.
`requestSubmit(submitter)` sets `submitter` to the form itself when the argument is omitted and
then submits; the submission algorithm has no step that consults the submitter's disabled state,
and `SubmitEvent.submitter` is `null` precisely when the form, not a button, is the submitter.
Implicit submission is a different algorithm: it runs the *synthetic click activation steps* on
the form's default button, and a disabled form control has no activation behaviour, which is
exactly the `disabledButton.click()` row above. So the two claims the check now makes - that
no-argument `requestSubmit()` ignores the default button's disabled state, and that implicit
submission honours it - are both correct, and round 2's attempt failed for the stated reason
rather than for a mistake in the code. I also confirmed the cause in the component:
`(app)/conta/+page.svelte:58` `deleteAccount` has no guard on `password` or `pending`; the only
thing standing between an empty password and a request is `disabled={!password || pending}` on the
submit button at `:144`. A `requestSubmit()` that ignores that attribute therefore *does* send the
request, which is what the author saw.

**Does the test assert exactly what the claim says, and nothing more?** Yes. Clause by clause:
the field's `form` is the modal's form (`:214`), that form holds exactly one submit button
(`:215`), and submitting it sends to `/api/users/me/deletion` (`:223-225`). "So it has an
unambiguous default button" is an inference drawn from `:215`, not an unproven assertion. Nothing
in the test reaches beyond the claim.

**Is recording the gap the right resolution, or is this a FAIL?** It is the right resolution, and
I would not fail the feature on it. Four reasons, in order of weight:

1. **The binding convention is covered, not uncovered.** What fails a feature in `verify.md` is an
   element or arrangement a binding source decides that *no check covers*, or a **blanket**
   exemption standing in for an enumerated one. Neither applies: `docs/wireframes.md:52` has
   C35, C35 has a proof that runs and can fail, and the exemption is the opposite of blanket -
   it names the single clause it leaves (AC 19 under Enter) and the mechanical reason.
   A precision gap is listed in `verify.md` as "the most useful thing this step produces", never
   as a FAIL trigger.
2. **The residual is a user-agent guarantee, not application behaviour.** The application owes
   three things for "Enter envia o formulário": the field inside the form, exactly one submit
   button so the default button is unambiguous, and a submit handler that sends the request. All
   three are asserted. The remaining step - mapping Enter onto the default button's activation -
   belongs to the browser, and a jsdom test could only ever assert a reimplementation of it.
3. **The clause it names is, in substance, already proven at the same mechanism.** C26
   (`page.test.ts:105`) proves the default button is `disabled` while the field is empty, and C27
   (`:129`) clicks that default button while it is disabled mid-flight and asserts no second
   request. Since implicit submission *is* a click on the default button, the pair already
   exercises the behaviour the open clause describes - from the other direction.
4. **The honest alternative was worse.** Round 2's attempt made the test assert something false;
   correcting the claim and recording the gap leaves the artifact true. A check that overstates
   its proof is the failure mode step 3 exists to catch.

**One narrowing finding, recorded as a precision gap** (see Ranked gaps). The check's reason -
"jsdom does no implicit submission and a synthetic `KeyboardEvent` is untrusted" - is correct about
*Enter*, but it is used to justify leaving a clause open that jsdom *can* settle. Implicit
submission is defined as synthetic click activation on the default button, and
`disabledButton.click()` does nothing in this very jsdom (row 4 of the table above). So
`(form.querySelector('button[type="submit"]') as HTMLButtonElement).click()` with the field empty
would assert "nothing is sent while the default button is disabled" at the exact mechanism the
browser uses, in one line, with no new dependency. The gap is narrower than the check states: what
is genuinely out of reach is only the key-to-default-button mapping, not its consequence.

## Coverage

*Recomputed at `e2b1da9` for the rows whose authority the fix touched - which is none of them, so
the recompute confirms rather than moves. `e2b1da9` adds no branch, no table, no status and no
screen; it adds fixture rows and assertions inside two existing tests. The rows below are
**carried from `d669a08`** except the two the fix's own claims sit in, which are **re-verified at
`e2b1da9`** from their authority.*

| Set (size) | Recomputed from | Member -> proof | Unproven |
| --- | --- | --- | --- |
| `POST /api/users/me/deletion` statuses (5) | carried from `d669a08` - plan `Surface` + `openapi.yaml` | `204` C3 · `400` C12 · `401` C10 · `403` C11 · `422` C8, C9 | - |
| Landing doors (4) | carried from `d669a08` - plan `Landing` | 1 C1, C3, C8 · 2 C4 · 3 C4, C16 · 4 C25, C28, C30 | - |
| constraints relied on (3) | carried from `d669a08` - `00003_accounts.sql`, `00004_password_resets.sql` | `sessions.user_id` cascade C4 · `password_resets.user_id` cascade C4 · `login_attempts` by email C4 | - |
| tables the deletion empties (4) | **re-verified at `e2b1da9`** - the live catalogue, walked by `testsupport.OwnedTables` from both call sites; the walk returned `sessions`, `password_resets`, and `users` and `login_attempts` are the two the walk cannot reach | `users` C4, C16 · `sessions` C4, C16 · `password_resets` C4, **C16 (newly non-vacuous)** · `login_attempts` C4, C13, C20, **C16 (newly non-vacuous, proven by Fault 1)**. Each member is now non-vacuous in two independent proofs: C4 fatals before the deletion on an unfilled walked table (`account_deletion_test.go:166`) and C16 errors on one (`deletion_test.go:178-181`) | - |
| `DeleteAccount` outcomes (5) | carried from `d669a08` - the branches of `account.go:202-233`, re-read at this `HEAD` and unchanged | empty password C9 · wrong password C8, C13, C17 · success C3, C4 · row already gone C15 · two at once C16 | - |
| `password` field codes on this route (2) | carried from `d669a08` | `required` C9 · `invalid_password` C8, C19 | - |
| what a deletion must not touch (3) | carried from `d669a08` | another student's rows C4 · `login_attempts` on a wrong password C13 · the login session on a wrong password C8 | - |
| T-13 states (5) | carried from `d669a08` - the T-13 state table + plan `Observable` | Carregando C22 · Erro C23 · Sucesso C24 · Vazio n/a · unauthorised C32 | - |
| M-08 states (6) | carried from `d669a08` - the M-08 state table + the branches `+page.svelte` renders, which `e2b1da9` does not touch | Vazio/disabled C26 · Carregando C27 · senha errada C29 · Sucesso C29 · cancelado C28 · generic request failure (`+page.svelte:117-119`) C34 | - |
| "Convenções de interface" rules reaching this item (7) | **re-verified at `e2b1da9`** - `docs/wireframes.md` lines 46-58, re-opened for this round | Cancelar left / destructive right / focus on Cancelar C25 · Esc closes C28 · "Mostrar" C25 · verb+object labels C24, C25 · no highlighted action drawn C30 · **Enter submits C35** (structural precondition + submission path; the open clause is recorded as a precision gap, and the rule itself has a check with a proof that can fail) · narrow screen C36 | - |
| screen states with a screenshot (7) | carried from `d669a08` - the checks C22-C29 name them, C31 captures them | T-13 loading · T-13 failure · T-13 ready · M-08 empty · M-08 in flight · M-08 field error · M-08 password shown - all seven C31, each gated on a state-specific selector, DEV-3 green again at this `HEAD` | - |
| M-08 and T-13 elements and arrangement (12 + 6) | carried from `d669a08` - the two drawings | every drawn element in C24, C25, C30; both document orders in C30 | - |
| interface review (2) | carried from `d669a08` - plan AC 24, AC 25 | arrangement + tokens C30 · `web-design-guidelines`, lint, types C33 | - |
| secrets this feature must not log (3) | carried from `d669a08` - ADR-0015 | typed password C18 · the deleting session's token C18 · another session's token C18 | - |

**Acceptance-criteria sweep**: carried from `136fd4c` through `d669a08` - AC 1-25 each land on at
least one check. `e2b1da9` adds no criterion and removes none; AC 19 keeps C26 as its proof, and
the clause C35 leaves open is AC 19 *reached through Enter*, which is a second route to a criterion
already proven, not a criterion without a proof.

**No startup-configuration row**: carried from `d669a08`. `e2b1da9` adds no package and joins no
assembly.

## Test policy rows

*The cascade row classifies `deletion_test.go`, which the fix touched, so it is **re-judged at
`e2b1da9`**. The `Screen` row classifies no file the fix touched - `page.test.ts` is the screen's
test, not the screen - but its bar includes "one asserted case per `Observable` state", and C35
sits against a convention rather than a state, so it is **re-judged at `e2b1da9`** too. The other
two are **carried from `d669a08`**.*

| Row | Files it classifies | Required proof | Expectation met |
| --- | --- | --- | --- |
| Decides, against the database (`app/account`: the deletion) | `api/internal/app/account/account.go` | one integration test against PostgreSQL 18 **and** one crossing the HTTP boundary | yes - carried from `d669a08`; `deletion_test.go` asserts all five outcomes against a Testcontainers PostgreSQL, C3/C8/C9 cross the boundary |
| Entry point that decides nothing (the HTTP handler) | `api/internal/adapters/in/http/accounts.go` `DeleteOwnAccount` | one at the boundary per accepted input, rejected input and error path | yes - carried from `d669a08`; accepted C3, rejected C9 and C12, error paths C8, C10, C11 |
| A cascade the database performs | `account_deletion_test.go`, `deletion_test.go`, `testsupport/owned.go` | one integration test that fills, deletes and counts, its table list derived from the catalogue | yes - re-judged at `e2b1da9`; **this row is the one `e2b1da9` improves**. "Fills, deletes and counts" now holds at both call sites rather than one: `deletion_test.go:135-140` fills `password_resets` and `login_attempts` and records what every walked table held, and `:178-181` errors when any of it was empty. The list still comes from `testsupport.OwnedTables`, `CountOwned` still fatals on a walked table absent from `OwnershipPath`, and Fault 1 shows the filling is load-bearing rather than decorative |
| Screen | `(app)/conta/+page.svelte`, `(app)/+layout.svelte` | one Vitest + `jsdom` test per screen, **plus the DEV screenshots**; one asserted case per `Observable` state, one arrangement test per drawing | yes - re-judged at `e2b1da9`; 12 tests in `page.test.ts` and 5 in `layout.test.ts`, one arrangement test per drawing (C30), every `Observable` state with its own asserted case (C22, C23, C24, C26, C27, C28, C29, C32, C34), and DEV-3 green at this `HEAD`. The row prices states and drawings; the clause C35 leaves open is a keyboard convention, which this row does not price and which has its own check regardless |

## Faults injected

*Verified at `e2b1da9`. Isolated in three scratch worktrees - `git worktree add /tmp/r3-scratch
HEAD`, `git worktree add /tmp/r3-scratch-pre d669a08` and `git worktree add
/Users/marck/r3-scratch-web HEAD` (the web one on the same volume, so `node_modules` could be
hard-linked in rather than resolved across a symlink). The real tree's `git status --porcelain`
was captured before and after and the two captures are identical and empty; all three scratch
worktrees were removed with `git worktree remove --force` and `git worktree list` shows only the
main checkout and this worktree. **No `git stash` was used.** Faults are scoped to the two
surfaces `e2b1da9` touched - the surfaces round 2's fix added, which had never been made to fail
once.*

| Mutation | Location | Narrowest covering proof | Killed |
| --- | --- | --- | --- |
| 1. the deletion stops clearing the failed logins: `return tx.Users().ClearFailures(ctx, u.Email)` -> `return nil`, so `login_attempts` survives | `api/internal/app/account/account.go:231` | `TestDeleteAccount/concurrent` (C16) | yes - `--- FAIL: TestDeleteAccount/concurrent`, `deletion_test.go:175: login_attempts rows of the email: 1, want 0`. This is the fault that shows the fix matters, and it is the surface C16 gained |
| 1b. **the same fault, run at `d669a08`** - the control for fault 1, to decide whether `e2b1da9` fixed a hole or described one | `api/internal/app/account/account.go:231` at `d669a08` | `TestDeleteAccount/concurrent` at `d669a08` | yes - and this row is deliberately the inverse reading: at `d669a08` the subtest answered `ok … 2.351s`, so the mutant **was alive there** and `e2b1da9` is what kills it. Nothing survives at this `HEAD`; the surviving run is the pre-fix commit, which is the evidence, not a finding |
| 2. the submit handler moves off the form onto the button: `onsubmit={deleteAccount}` removed from `<form class="modal-body">`, added as `onclick` on the submit button - the state in which the structure still looks right and only the submission path is broken | `web/src/routes/(app)/conta/+page.svelte:113,144` | `page.test.ts` "submits with Enter" (C35) | yes - `AssertionError: expected [] to have a length of 1 but got +0` at `page.test.ts:224`: `requestSubmit()` reached no handler and no request was sent. C35's new assertion is not vacuous |
| 3. the sign-up creates no session row: `return tx.Users().CreateSession(ctx, session)` -> `return nil`, so a walked table is empty before the deletion while its post-deletion count still reads 0 | `api/internal/app/account/account.go:72` | `TestDeleteAccount/concurrent` (C16's new guard) | yes - `deletion_test.go:180: sessions had no row of the student before the deletion: its count proves nothing`. The guard itself fires, with its own message, rather than the deletion assertions: the fix's new assertion surface is live |

Three distinct assertion surfaces were forced to fail - C16's deletion counts, C16's new vacuity
guard, and C35's submission path - plus one control run at the previous commit that makes fault 1
mean something. **No surviving mutant at `e2b1da9`.** The faults round 2 injected on the surfaces
it created (the shared ownership map, C34's alert, C35's single-submit-button clause, C36's CSS
rule, C31's in-flight selector) are carried from `d669a08`; `e2b1da9` touches none of them.

## web-design-guidelines review (C33, AC 25)

*Carried from `136fd4c` through `d669a08`. `e2b1da9` changes neither `(app)/conta/+page.svelte` nor
`app.css` - confirmed with `git show --stat e2b1da9`, which lists four files and neither of those -
so the review still describes this `HEAD`.* It found one deviation (the submit button disabled
while the field is empty), resolved as the wireframe's explicit decision carried by AC 19, and left
no finding open.

## Gate

`python3 .claude/skills/tlc-spec-lean/scripts/validate_verification.py delete-account`

## Ranked gaps

None blocking; the verdict is PASS. Round 2's gap 1 (C16) is **closed**, and closed on a hole that
was demonstrably live. Round 2's gap 2 (C35) is **narrowed and deliberately left open in the check
itself**, which is the right resolution for the reasons set out in the C35 judgement. What remains
is two precision gaps, both findings about the checks rather than failed checks, and neither leaves
a coverage member unproven:

1. **C35's stated reason is broader than its real limit** -
   `web/src/routes/(app)/conta/page.test.ts:217-220` and `checks.md:133`. The check says the
   clause "implicit submission does nothing while the default button is disabled" cannot be
   settled, because jsdom does no implicit submission. The first half of that is right about
   *Enter*; the conclusion is not. Implicit submission is defined as synthetic click activation on
   the default button, and I measured that `disabledButton.click()` fires no `submit` in this very
   jsdom while the enabled one does. One line -
   `(form.querySelector('button[type="submit"]') as HTMLButtonElement).click()` with the field
   empty, asserting no request - would settle the clause at the browser's own mechanism, with no
   new dependency (`@testing-library/user-event` is not in `web/package.json`, and this does not
   need it). What stays genuinely out of reach in jsdom is only the key-to-default-button mapping.
   Not blocking: C26 proves the button is disabled in that state and C27 clicks it disabled and
   asserts no request, so the behaviour itself is proven from the other direction.
2. **C16's vacuity guard does not cover `users`** - `deletion_test.go:137-140` against `:162`.
   `filled` is seeded with `login_attempts` and then with everything `OwnedTables` returns, and
   `OwnedTables` returns the children of `users`, never `users` itself. So the one count with no
   recorded "before" is the `users` count, while the check's wording ("each of which held at least
   one row of the student before the deletion") covers it. Harmless in substance - `e.signUp` at
   `:132` creates that row and fatals if it cannot, so the count cannot be vacuous - but the
   guard's own promise is one table short of the claim's. The cheap close is one more entry in the
   map at `:137`.

**Observations, not gaps:**

- C35's claim says `requestSubmit()` sends **`POST`** `/api/users/me/deletion`, and `:225` asserts
  the pathname only, never `requests[0].method`. Trivially settled elsewhere (C3 asserts the route
  at the boundary, and `+page.svelte:65` calls `api.POST`), and it predates this commit, so it is
  an observation rather than a carried gap.
- Fault 2 also broke C27 ("disables the action while deleting", 3 requests where 2 were expected).
  That is expected from moving the handler onto the button and does not weaken the reading: C35
  was forced to fail, which is what the fault was for.
- The guard at `deletion_test.go:178-181` uses `t.Errorf`, so it reports alongside the deletion
  assertions rather than pre-empting them. That is the better order for a diagnosis: a run that
  fails both tells you the table was empty *and* stayed empty, which is the vacuous case named
  exactly.
- `go test ./...` has known flakiness in item 0007's password-reset tests under parallel load. The
  proof invocation above alternates test names instead, as the brief directs, and nothing in this
  round's runs was retried.
