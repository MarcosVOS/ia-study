# 0013 Delete a PDF verification

**Verdict**: PASS
**Profile**: ui
**Diff range**: 32badb5..2699cde
**Round**: 5 - scoped
**Verifier**: independent sub-agent (author != verifier)

**Round 5** accounts for `2699cde`, which changes `tests/dev/dev_env_test.sh` and nothing else: it
is the fix for the one thing round 4 carried out of the feature. All five DEV proofs the checks
cite were re-run at the new HEAD **by exit code**, and one fault was injected to show the harness
can still report a failure - see `## The DEV harness exit status`. Every other section carries from
`3dde3db`.

Round 3 failed this feature on one thing: the `PdfRow` component of the design draws the refused
row's action borderless, in the accent, with an ✕ before the label, and the code drew the bordered
neutral variant with no glyph. `3dde3db` draws it as the design draws it, and adds the one proof an
arrangement expectation structurally cannot give. I compared the fix against the component's own
render, injected two faults on the new surface and killed both. Everything else carries from
`3f8ea05` and says so.

One thing is **not** fixed and, after looking at it twice more, I am **not** failing the feature on
it: the tone of the row's `⋯`. The reasoning is under the Binding sources table and again in
`## The DEV harness exit status

*Verified at `2699cde`. This is the one thing round 4 carried out of the feature, and the only
thing `2699cde` changes.*

**What round 4 found.** `tests/dev/dev_env_test.sh web_subject_delete_screens` printed
`PASS: web_subject_delete_screens` and exited **1**, twice. No assertion failed: `fail()` prints
`FAIL:` and exits (`tests/dev/dev_env_test.sh:11`), `pass()` only echoes (`:12`), and the runner
calls `pass "$name"` last (`:1663`). The non-zero came from the EXIT trap, under
`set -euo pipefail` (`:6`): `pkill` answers 1 when nothing matches, `set -e` aborted the trap
there, and the shell exited 1 on a passing proof. `make test-dev` (`Makefile:70`) is
`for t in ...; do tests/dev/dev_env_test.sh $t || exit 1; done`, so a passing proof aborted the
whole DEV suite.

**What `2699cde` does.** The three traps that kill a worker end their `pkill`s with `|| true`
(`:1382`, `:1436`, `:1587`), and the six standalone `pkill ... && sleep 1` guards became
`if pkill ...; then sleep 1; fi`, so the compound carries no status of its own. No product code is
touched, which is why no fault is owed on the product this round.

**Re-run by exit code, not by the word PASS.** All five DEV proofs the checks cite, each on its own
stack at `2699cde`:

| Proof | Checks it carries | Verdict | Exit |
| --- | --- | --- | --- |
| `document_delete_removes_object` | C23 | `PASS` | 0 |
| `document_delete_retries_without_storage` | C13 second clause, C24 | `PASS` | 0 |
| `account_deletion_removes_objects` | C28 | `PASS` | 0 |
| `web_subject_delete_screens` | C25 | `PASS` | 0 |
| `worker_serves_documents_queue` | C15 second assembly | `PASS` | 0 |

**And one fault, because `|| true` on a teardown is exactly the shape of change that can silence a
failure.** The coordinator judged none was owed, and on the product that is right; on the harness
itself the risk the fix introduces is that nothing can fail any more, and only an injected failure
answers it. R5-F1 is in the Faults table: with an assertion of `web_subject_delete_screens` made
impossible, the proof printed `FAIL: T-06 after the delete` and exited **1**, from the step that
runs with the fixed trap at `:1587` installed. The failure signal survived the fix.

## Open, not failing`, so it can be overruled on sight.

## Binding sources

| Source | Opened | Contradiction | Uncovered |
| --- | --- | --- | --- |
| Figma `PdfRow` component `6:135` | yes - opened in round 3 by my own call; re-read this round from the PNG that call produced, because the call I made this round was refused again | none for this item's two actions. The round-3 contradiction is gone: the component draws `✕ Fechar` borderless and accent, and `web/src/lib/components/pdf-row.svelte:84-86` now renders `class="button button-ghost"` with the ✕ before the label | - |
| Figma frame `9:334` (T-06 with PDFs) | yes - read this round, from the PNG the `events-channel` verification downloaded from this frame and recorded (`/tmp/figma_verify_0012/t06_9_334.png`, provenance in `.specs/features/events-channel/verification.md:27`). My own call this round was refused. Cropped and enlarged four times to read the row actions | none. In the frame the refused row carries the `recusado` pill and then `✕ Fechar` in the accent, borderless, exactly as the component draws it and as the code now renders it | - |
| Figma frame `31:1333` (T-06 with no PDF) | no - refused in every round, including this one | not determinable by me | - |
| `docs/wireframes.md` T-06 section (lines 368-470) | yes - read in full, round 1 | none | - |
| `docs/wireframes.md` `### M-03 Apagar PDF` (lines 476-493) | yes - read in full, round 1 | none | - |
| `web/src/lib/components/pdf-row.svelte` documented contract (lines 2-23) | yes - read in full, round 1 | none | - |

**On `31:1333`, which I could not open.** What this item adds to that screen is the transition
into it, and C21 asserts the invitation, the absent `PDFs` heading and the absent search field.
The `design-fidelity` verification did open that frame and recorded its composition as faithful -
back link, title row with the `⋯`, the dropzone alone, no `PDFs` heading, and the five parts of
the Empty dropzone in order (`.specs/features/design-fidelity/verification.md:83-85`). That is
another verifier’s reading, not mine, and it is why the row’s `Uncovered` cell is empty rather
than carrying this item’s share of that screen.

**The fix, compared against the source element by element.** The component and the frame agree on
all four of them, and each has a check:

- borderless: `button-ghost` is transparent with no border (`web/src/lib/styles/app.css:212-215`),
  against `button-secondary`'s `box-shadow: inset 0 0 0 1px var(--color-border-strong)`
  (`:194-200`). Checked by C30 (`pdf-row.test.ts:70`, and `:71` requires `button-secondary` to be
  absent) and by the arrangement expectation, now `'button-ghost Fechar'`
  (`page.test.ts:639`).
- the ✕ before the label: `pdf-row.svelte:85` renders the glyph first, inside the button, and
  `.button` is `inline-flex` with `gap: var(--space-2)` and `align-items: center` (`app.css:171-176`),
  which is the same arrangement "Enviar PDFs" already had. Checked by C30
  (`pdf-row.test.ts:73`), and the mark itself by `:77` and `:78`.
- the mark is two crossing strokes: `web/src/lib/assets/icons/x.svg` is `M15 5L5 15` and
  `M5 5L15 15`, 20x20, `stroke-width="1.66667"`, round caps, `stroke="#2B47B0"` - the same export
  shape and the same hardcoded stroke as the rest of the set (`upload.svg`, `chevron-left.svg`).
  Checked by C30 asserting both path commands out of the inlined data URI.
- the label still reads Fechar and the glyph is decoration: `alt=""`, `aria-hidden="true"`,
  checked at `pdf-row.test.ts:80`, `:81` and `:83`.

**The `⋯`, which I am recording as none rather than as a contradiction.** In both renders - the
component and the frame - the row's `⋯` is drawn in a muted grey, while the accent blue is used in
the same frame for "Fechar", for "Histórico de sessões" and for the progress bar. The code draws
the `⋯` with `button-ghost`, which paints `--color-text-accent` (`app.css:214`). So the design and
the code do differ, and I saw it twice. I am not recording it as a contradiction for three
reasons, in order of weight. The structure matches: borderless, no background, at the end of the
row, which is what this step holds the design to. The difference is a colour that **came from a
token**, which this procedure explicitly does not fail against a mock. And this design system has
exactly three button variants - primary, secondary and ghost (`app.css:184`, `:194`, `:212`) - of
which `button-ghost` is the only borderless one, so drawing the `⋯` muted needs either a new
variant or a local override: a decision about the design system, not a defect in this item. The
named variant property of the layer is still unread, because the call after round 3's screenshot
was refused and so was this round's. It is the plan's open question 2 and `## Open, not failing`
below.

## Checks

Rows marked *carried* were verified at an earlier commit and their files are untouched by
`3dde3db`; every proof below was re-run at `3dde3db`.

| Check | Claim | Proof run | Evidence | Result |
| --- | --- | --- | --- | --- |
| C30 | "Fechar" is drawn as the component of the design draws it: borderless, in the accent, with the ✕ before the label, which is two strokes crossing and not merely some icon | `npm --prefix web test -- -t "PdfRow draws Fechar as the design draws it"` PASS, shown by name | `web/src/lib/components/pdf-row.test.ts:70` `expect(button.className.split(' ')).toContain('button-ghost')`; `:71` `.not.toContain('button-secondary')`; `:73` the glyph is not null; `:77` and `:78` the decoded `src` contains `M15 5L5 15` and `M5 5L15 15`; `:80`/`:81` `alt` is `''` and `aria-hidden` is `'true'`; `:83` `expect(button.textContent?.trim()).toBe('Fechar')` | PASS - gap 1 closed |
| C19 | each state carries the actions the design gives it and no others | `-t "PdfRow carries the actions of each state"` PASS | `pdf-row.test.ts:29` `expect(menu() !== null).toBe(c.menu)` and `:30` `expect(closeButton() !== null).toBe(c.close)` over the four-row table at `:22-27` | PASS |
| C20 | "Fechar" deletes with no confirmation and the row leaves | `-t "T-06 closes a refused PDF without asking"` PASS | `page.test.ts:1110` `expect(modals).toHaveLength(0)`, `:1112` the request is `DELETE`, `:1113` its path, `:1114` the row is gone | PASS |
| C1 | the contract declares `deleteDocument` with exactly four statuses, no body, no security override | the two contract proofs plus `TestContractSecurity`, all PASS | `api/internal/adapters/in/http/document_deletion_test.go:254`, `:257`, `:260`; boundary `accounts_test.go:481`, `:485` | PASS - carried |
| C2 | `204` with no body, the `documents` row and its `pages` rows gone | boundary and own-layer proofs PASS | `document_deletion_test.go:55`, `:58`, `:61`, `:65`; `api/internal/app/document/deletes_test.go:69`, `:73`, `:76` | PASS - carried |
| C3 | exactly one job in `documents`, carrying the id and no key | `-run 'TestDeleteDocument/enqueues_the_object_removal'` PASS | `document_deletion_test.go:77`, `:86`, `:89` | PASS - carried |
| C4 | rows and job are one transaction | `-run 'TestDocumentDeleteAndJobAreOneTransaction'` PASS | `api/internal/adapters/out/postgres/documents_test.go:333`, `:336`, `:339`, `:353`, `:356`, `:360` | PASS - carried |
| C5 | another student's id answers `404 not_found` and touches nothing | three proofs PASS | `document_deletion_test.go:103`, `:104`, `:107`, `:110`; `deletes_test.go:89`, `:92`, `:95`; `documents_test.go:218` | PASS - carried |
| C6 | an id already deleted answers `404 not_found` and enqueues nothing | three proofs PASS | `document_deletion_test.go:122`, `:123`; `deletes_test.go:109`, `:112`; `documents_test.go:218`, `:221`, `:224`, `:227` | PASS - carried |
| C7 | an id that is not a UUID answers `400 malformed_request` | `-run 'TestDeleteDocument/malformed_id'` PASS | `document_deletion_test.go:132` | PASS - carried |
| C8 | two deletes at once answer `204` once and `404` once and leave one job, told apart by the row one of them removed | `-run 'TestDeleteDocument/race'` and `-run 'TestDocumentDeleteUnderInterleavedTransactions'` PASS | `document_deletion_test.go:168`, `:171`; `documents_test.go:251-253` the real interleaving, `:266` `results[0] == results[1]` fails the test, `:274` the row is gone | PASS - carried |
| C9 | a PDF is deleted from `processing`, `ready` and `rejected` | `-run 'TestDeleteDocument/every_status'` PASS, three subtests | `document_deletion_test.go:182-189`, `:197`, `:200`, `:203` | PASS - carried |
| C10 | deleting frees the name | `-run 'TestDeleteDocument/frees_the_name'` PASS | `document_deletion_test.go:216`, `:222` | PASS - carried |
| C11 | the job removes `documents/<id>.pdf`, deriving the key from the id | `-run 'TestDeleteObject/removes_the_object'` PASS | `api/internal/adapters/in/jobs/document_deletion_test.go:74`, `:81`, `:58` | PASS - carried |
| C12 | a job whose object is already gone finishes as done | `-run 'TestDeleteObject/object_already_gone'` PASS | `jobs/document_deletion_test.go:106` | PASS - carried |
| C13 | a storage that refuses makes the job fail so River retries, and the rows stay deleted | `-run 'TestRemoveObject/storage_refuses'` PASS and the DEV retry proof | `jobs/document_deletion_test.go:128`, `:113-117`; `tests/dev/dev_env_test.sh:1542`, `:1552` | PASS - carried |
| C14 | the s3 `Delete` removes a key that is there and answers no error for one that is not | `-run 'TestStoreDelete'` PASS against the real storage | `api/internal/adapters/out/s3/s3_test.go:67`, `:70`, `:75` | PASS - carried |
| C15 | the worker registers the kind in `documents`, in the one config both assemblies build | `-run 'TestConfigRegistersDeleteObjectWorker'` PASS (carried from `3dde3db`); `tests/dev/dev_env_test.sh worker_serves_documents_queue` at `2699cde`: `PASS` and **exit 0** | `jobs/document_deletion_test.go:146`, `:149`, `:152`, `:168`; `jobs.go:54`, `:69`, `cmd/worker/main.go:61` | PASS - carried |
| C16 | the `⋯` offers "Apagar PDF" and opens M-03, Cancelar focused, destructive to its right | `-t "T-06 asks before deleting a PDF"` PASS | `page.test.ts:998`, `:1002`, `:1003` | PASS - carried |
| C17 | confirming takes the row out, drops the count and shows "PDF apagado" | `-t "T-06 removes the PDF it deleted"` PASS | `page.test.ts:1024`, `:1030`, `:1032`, `:1035`, `:1038` | PASS - carried |
| C18 | a failed delete leaves M-03 open with the message and a retry that resends | `-t "T-06 reports a delete that failed"` PASS | `page.test.ts:1085`, `:1086`, `:1087`, `:1091`, `:1093` | PASS - carried |
| C21 | deleting the last PDF leaves the invitation with no heading and no search | `-t "T-06 invites the first PDF after the last one goes"` PASS | `page.test.ts:1132`, `:1134`, `:1135`, `:1136`, `:1137` | PASS - carried |
| C22 | the removal reaches a row on any loaded page, and answers that it found none otherwise | four proofs PASS | `paginated-list.test.ts:130`, `:132`, `:143`, `:145`, `:153`, `:155`; `page.test.ts:1159` | PASS - carried |
| C29 | while a delete is in flight M-03's destructive button is disabled and busy | `-t "T-06 disables the delete while it is in flight"` PASS | `page.test.ts:1059`, `:1060`, `:1063` | PASS - carried |
| C23 | in DEV, the row and the object go and the name is free again | `tests/dev/dev_env_test.sh document_delete_removes_object` at `2699cde`: `PASS` and **exit 0** | `tests/dev/dev_env_test.sh:1507`, `:1510`, `:1512`, `:1514`, `:1519` | PASS - carried |
| C24 | in DEV, with the storage down the PDF leaves at once and the job retries | `tests/dev/dev_env_test.sh document_delete_retries_without_storage` at `2699cde`: `PASS` and **exit 0** | `tests/dev/dev_env_test.sh:1540`, `:1542`, `:1552`, `:1554`-`:1555` | PASS - carried |
| C25 | in DEV, the browser walks the `⋯` into M-03, the row goes, and the screenshots are written | `tests/dev/dev_env_test.sh web_subject_delete_screens` at `2699cde`: `PASS` and **exit 0**. At `3dde3db` the same proof printed `PASS` and exited 1 twice; `2699cde` fixed the teardown and I re-ran it by exit code - see `## The DEV harness exit status` | `tests/dev/dev_env_test.sh:1609` the menu reads `Apagar PDF`, `:1614` the focus is `Cancelar`, `:1622` two rows before, `:1631` one fewer with no new navigation entry, `:1645`-`:1648` the empty screen | PASS |
| C26 | an account with PDFs enqueues one job per PDF in the same transaction | `-run '.../with_documents'` PASS | `document_deletion_test.go:283`, `:287`, `:290` | PASS - carried |
| C27 | an account with no PDF enqueues no job | `-run '.../no_documents'` PASS | `document_deletion_test.go:303` | PASS - carried |
| C28 | in DEV, deleting an account holding two PDFs leaves neither object | `tests/dev/dev_env_test.sh account_deletion_removes_objects` at `2699cde`: `PASS` and **exit 0** | `tests/dev/dev_env_test.sh:1569`, `:1575`, `:1577`-`:1578` | PASS - carried |

**Proof runs this round.** Web, whole suite with `--reporter=verbose`: **17 files, 139 tests, exit
0**, with `PdfRow draws Fechar as the design draws it` shown by name. Go, whole tree
`./internal/... ./cmd/...`: **22 packages `ok` and 5 with no test files, exit 0, no `FAIL` line** - this commit touches no Go file, and it was re-run rather than
carried because green is a property of a commit. DEV: `web_subject_delete_screens`, the one DEV
proof that renders this component in a real browser, run twice, both runs printing `PASS` (and both
exiting 1 from their teardown - the section below). `document_delete_removes_object`,
`document_delete_retries_without_storage`, `account_deletion_removes_objects` and
`worker_serves_documents_queue` are carried: no Go file, no shell and no job wiring changed, and
the component this commit edits is not reached by any of them.

## Coverage

*The two rows whose authority the fix touched are recomputed from the design's own render; the
rest carry from `3f8ea05`.*

| Set (size) | Recomputed from | Member -> proof | Unproven |
| --- | --- | --- | --- |
| what the design draws for "Fechar" (3) | the component `6:135` and the frame `9:334`, both read as PNGs this round | the borderless accent variant C30 (`pdf-row.test.ts:70`, `:71`) · the ✕ glyph C30 (`:73`, `:77`, `:78`) · the label still reading Fechar C30 (`:83`) | - |
| row actions per state of `PdfRow` (4) | the component `6:135`, not the code | `ready` the `⋯` C19 · `rejected` the "Fechar" C19 and C30 · `uploading` neither C19 · `processing` neither C19 | - |
| what the row count of the delete decides (4) | `queries/documents.sql:75-78` | a row was there C6 · another student's id C5 and C6 · already gone C6 · an id nobody has C6 · the loser of a real race C8 | - |
| `DELETE /api/documents/{document_id}` statuses (4) | `openapi.yaml:489-505` and the plan's Surface | 204 C2 · 400 C7 · 401 C1 · 404 C5 and C6 | - |
| M-03 states (4) | `docs/wireframes.md` M-03 state table | asking C16 · deleting C29 · failed C18 · succeeded C17 | - |
| document status at the delete (3) | `api/internal/domain/document/document.go:18` | all three C9 | - |
| what the delete must leave behind (3) | the delete's writes and the `pages` cascade | C2 · C2 · C3 | - |
| the job's outcomes (3) | `document.go:177-179` and `jobs/documents.go:43-46` | C11 · C12 · C13 | - |
| `ObjectStore.Delete` against the real storage (2) | `ports.go:201-203` and `s3.go:65-70` | C14 · C14 | - |
| T-06 after a delete (4) | the screen's branches | C17 · C18 · C21 · C22 | - |
| `remove` decisions, at its own layer (3) | `paginated-list.svelte:72-80` | the three rows C22 | - |
| the two ways a student deletes (2) | `docs/wireframes.md` T-06 Ações and the plan's Assumptions row | C16 and C17 · C20 | - |
| account deletion object removals (2) | `account.go:227-237` | C26 · C27 | - |
| startup config: the new job kind (2 assemblies) | each assembly read directly | `jobs.go:54` built by `NewClient` at `:69` and by `cmd/worker/main.go:61` · the DEV worker serving `documents` | - |

## Test policy rows

*The row for `pdf-row.svelte` is re-judged; the rest carry from `3f8ea05`.*

| Row | Files it classifies | Required proof | Expectation met |
| --- | --- | --- | --- |
| Decides, not reached across a boundary | `web/src/lib/components/pdf-row.svelte` | one at its own layer, one asserted case per row of the mapping table | yes - the rewritten evidence adds what each action is drawn as, and C30 asserts it at the component's own layer, where C19 already asserted which action each of the four states carries. The line also states what round 3 found, so the artifact carries its own history rather than only its conclusion |
| Decides, reached across a boundary | `api/internal/app/document/document.go:156-172` | boundary and own layer, one case per row | yes - C2, C5, C6 at both levels (carried from `3f8ea05`) |
| Decides, not reached across a boundary | `api/internal/adapters/out/postgres/documents.go:135-140` | one at its own layer, one case per row | yes - all four outcomes plus the race (carried from `3f8ea05`) |
| Instrumentation, pass-throughs | `api/internal/adapters/out/s3/s3.go:65-70` | covered by its consumer's proof | yes - the reclassification is right and C14 asserts both halves against the real storage (carried from `3f8ea05`) |
| Decides, reached across a boundary | `api/internal/app/account/account.go:227-237` | the boundary | yes - C26 and C27 (carried from `71cf386`) |
| Decides, not reached across a boundary | `paginated-list.svelte` `remove`, T-06's delete handling | one at its own layer, one case per row | yes - C22 all three rows, C16 to C21 and C29 the screen's rows (carried from `71cf386`) |
| Entry point that decides nothing | `api/internal/adapters/in/http/documents.go:196-206`, `delete-pdf-modal.svelte` | one at the boundary, each input and error path | yes - C2, C5, C6, C7 and M-03's three live states (carried from `71cf386`) |
| Instrumentation, pass-throughs | `api/internal/adapters/in/jobs/documents.go:38-46` | covered by its consumer's proof | yes - C11, C12 and C13 (carried from `71cf386`) |

## Faults injected

Isolated in `git worktree add /tmp/dd-fault5 HEAD --detach` this round, and in `/tmp/dd-fault4` at `3dde3db`. The real tree's
`git status --porcelain` before this round was the two `.specs` lessons files, and it matched
after; the scratch worktree was removed. Two faults this round, both on the surface the fix
created; the rest carry.

| Mutation | Location | Killed |
| --- | --- | --- |
| R5-F1: an assertion of the DEV browser proof made impossible - the row count the screen must hold before the delete, `before !== 2` becomes `before !== 3` | `tests/dev/dev_env_test.sh:1622`, in a scratch worktree | yes - `FAIL: T-06 after the delete` and **exit 1**, with the trap `2699cde` rewrote installed and running. The fix did not silence the failure path |
| R4-F1: the ✕ removed from the button, the label left alone - the exact shape of the defect round 3 found | `web/src/lib/components/pdf-row.svelte:85` | yes - C30's proof FAIL: "the ✕ before the label: expected null not to be null" at `pdf-row.test.ts:73`. **And the same mutant left the arrangement proof green**: `follows the wireframe drawing` passed in all three of its files with the glyph gone, which is the coverage C30 claims to add, measured rather than argued |
| R4-F2: the variant swapped back, `button-ghost` becomes `button-secondary` | `web/src/lib/components/pdf-row.svelte:84` | yes - C30's proof FAIL: "expected [ 'button', 'button-secondary', …(1) ] to include 'button-ghost'" at `pdf-row.test.ts:70` |
| R3-F1 (carried from `3f8ea05`): the `404` branch of the service neutralised | `api/internal/app/document/document.go:166-168` | yes - `TestDeleteDocumentService/another` FAIL at `deletes_test.go:90` |
| R3-F2 (carried from `3f8ea05`): the owner clause of the statement neutralised | `api/internal/adapters/out/postgres/db/documents.sql.go:41` | yes - `TestDocumentDeleteReportsWhetherARowWentAway` FAIL at `documents_test.go:218` and `:221` |
| R2-F1 (carried from `71cf386`): the row count ignored | `api/internal/adapters/out/postgres/documents.go:139` | yes - FAIL on two assertions |
| R2-F4 (carried from `71cf386`): M-03's `disabled={pending}` removed | `web/src/lib/components/delete-pdf-modal.svelte:81` | yes - FAIL at `page.test.ts:1060` |
| F2 (carried from `bbc00bf`): the enqueue removed | `api/internal/app/document/document.go:171` | yes - FAIL at `document_deletion_test.go:78` |
| F5 (carried from `bbc00bf`): `remove`'s not-found branch flipped | `web/src/lib/components/paginated-list.svelte:74` | yes - FAIL |

Two earlier faults are not re-injectable and are not counted as killed: round 1's F4, whose
`errors.As` branch was removed at `71cf386`, and round 1's F1, whose owner read was removed at
`3f8ea05`. R3-F2 is the fault that covers what F1 used to.

## Open, not failing

The row's `⋯` is drawn muted in the design and accent in the code, as the Binding sources section
sets out with the evidence. I am not failing the feature on it: the structure matches, the colour
came from a token, and the only borderless variant this design system has is the accent one, so
honouring the design means adding a variant or overriding one - a decision about the design system
rather than a defect in this item. It is the plan's open question 2. **One Figma call settles it**:
read the layer's variant property on the `⋯` of `6:135`. If it names a muted or neutral variant,
the design system owes one, and both this row and the title row's `⋯` follow it; if it names the
ghost the code already uses, the renders were showing a value and there is nothing to do.

## Gate

`python3 .claude/skills/tlc-spec-lean/scripts/validate_verification.py delete-document --root .` - **exit 0, 0 errors, 0 warnings**. No warning, so the profile matches the one `checks.md` was approved under and the `Round:` line is read.

## Ranked gaps

None. The one thing round 4 carried out of this feature - the DEV proofs exiting 1 on a passing
run - is fixed at `2699cde` and verified here by exit code, on all five of them, with an injected
failure to show the signal still works. Every check has a located assertion that settles its claim, every coverage member has a
proof, every Test policy row is met, and every mutant injected across four rounds was killed on
the surface that owns it. The four rounds closed, in order: a check whose proof named a test that
did not exist; a surviving mutant on the row count; a dead branch in the s3 adapter removed rather
than proven; a Test policy row with no own-layer proof; M-03's loading state; two files classified
nowhere; a status member mapped to a contract-reading proof; a second surviving mutant, closed by
deleting the read that made the branch unreachable; and the composition of the refused row's
action, which took opening the component of the design to see at all.
