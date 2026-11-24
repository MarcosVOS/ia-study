# 0013 Delete a PDF verification

**Verdict**: FAIL
**Profile**: ui
**Diff range**: 32badb5..3f8ea05
**Round**: 3 - scoped
**Verifier**: independent sub-agent (author != verifier)

Round 2 (at `71cf386`) left one gap of substance - a surviving mutant on the branch that turns a
delete which removed no row into a `404` - and one gap nobody here could close, the three binding
Figma nodes. `3f8ea05` closes the first by removing its cause rather than by adding a test, and I
confirmed that myself. **The second gap changed shape this round: the Figma quota let one call
through, the `PdfRow` component `6:135` was opened for the first time, and it contradicts what the
code draws for the "Fechar" of a refused PDF.** A check contradicting a binding source outranks a
failing one, so the verdict is FAIL on that, and on nothing else - see `## Ranked gaps`.

## Binding sources

*The two frame rows are carried from `bbc00bf`; the component row is **new evidence this round**.*
The quota had reset: `get_screenshot` of `6:135` returned the component, and the very next call
(`9:334`) was refused again with "You've reached the Figma MCP tool call limit on the Starter
plan". Nothing below is recorded as seen that was not seen.

| Source | Opened | Contradiction | Uncovered |
| --- | --- | --- | --- |
| Figma `PdfRow` component `6:135` | **yes - opened this round**, rendered at 928x380, all four states on one canvas | **yes - the "Fechar" of a refused row.** The component draws it as a borderless accent-coloured action with an ✕ glyph before the word, at the end of the row after the `recusado` badge. `web/src/lib/components/pdf-row.svelte:83` renders `<button class="button button-secondary" type="button" onclick={close}>Fechar</button>`: no glyph, and `button-secondary` is the bordered neutral variant (`web/src/lib/styles/app.css:194-200` - surface background, `box-shadow: inset 0 0 0 1px var(--color-border-strong)`, `--color-text-primary`), which is what the same screen uses for "Enviar PDFs". The borderless accent variant this design system already has is `button-ghost` (`app.css:212-215` - transparent background and `--color-text-accent`). `web/src/routes/(app)/disciplinas/[subject_id]/page.test.ts:639` asserts the contradicted class, `'button-secondary Fechar'` | the ✕ glyph: no check names it, no code renders it, and `web/src/lib/assets/icons/` holds no `x.svg` to render. And the emphasis of the two actions: the component draws the `⋯` neutral and the "Fechar" accent, while the code does the opposite |
| Figma `XDERoAhkZwIy6XKTCa31Tk` frame `9:334` (T-06 with PDFs) | no - refused again this round, immediately after the component call | not determinable without the frame | how the row sits inside the list and the block around it |
| Figma frame `31:1333` (T-06 with no PDF) | no - refused in every round | not determinable without the frame | the composition of the invitation the screen becomes; only its texts and the absent heading and search are checked (C21) |
| `docs/wireframes.md` T-06 section (lines 368-470) | yes - read in full, round 1 | none | - |
| `docs/wireframes.md` `### M-03 Apagar PDF` (lines 476-493) | yes - read in full, round 1 | none | - |
| `web/src/lib/components/pdf-row.svelte` documented contract (lines 2-23) | yes - read in full, round 1 | none | - |

**What `6:135` decides, enumerated per state, and where each has a check.** The component draws
one row in each of its four states:

- `ready`: file glyph on a neutral tile, the name, "24 páginas" under it, and a plain `⋯` at the
  end of the row, with no badge. The presence of the `⋯` is checked (C19). Its composition agrees
  with the code: a borderless action, which is `button-ghost`'s structure
  (`pdf-row.svelte:60-69`).
- `uploading`: the name, "Enviando…", a filled progress bar and "70%" at the end, **no action**.
  Checked (C19); the bar and the percentage belong to item 0011's checks.
- `processing`: the name, "Extraindo o texto do PDF", a spinner and the `processando` badge at the
  end, **no action**. Checked (C19).
- `rejected`: a danger-tinted file glyph, the name, the reason in the danger colour, the `recusado`
  badge, and then `✕ Fechar`. The presence of "Fechar" and its position after the badge are
  checked (C19, and `page.test.ts:639-640` for the order); **its composition is not, and what the
  code renders contradicts the component** - that is the row above and gap 1 below.

**The `⋯` is the same finding facing the other way.** Cropped and enlarged four times from the
same render, the component draws the `⋯` in a neutral near-black while the "Fechar" two rows below
it is drawn in the accent blue - both in one render, so the difference is the design’s and not the
raster’s. The code has them the other way round: the `⋯` is `button-ghost`, which paints
`--color-text-accent` (`app.css:212-215`), and the "Fechar" is `button-secondary`, which paints
`--color-text-primary`. A colour that came from a token is normally correct against a mock, but
which token each of the two actions gets is the design’s decision about their emphasis, and here
the two are inverted. I could not read either layer’s named variant property: the call after the
screenshot was refused. The `⋯`’s structure - borderless, no background - does match.

## Checks

Rows marked *carried* were verified at an earlier commit and their files are untouched by
`3f8ea05`; every proof below was nevertheless **re-run at `3f8ea05`**. Citations into the five Go
files this commit touched are refreshed.

| Check | Claim | Proof run | Evidence | Result |
| --- | --- | --- | --- | --- |
| C1 | the contract declares `deleteDocument` with exactly four statuses, no body, no security override | the two contract proofs plus `-run 'TestContractSecurity'`, all PASS | `api/internal/adapters/in/http/document_deletion_test.go:254` - `if want := []string{"204", "400", "401", "404"}; !slices.Equal(got, want)`; `:257`; `:260`. Boundary: `accounts_test.go:481` `unauthenticated := r.code == 401 && r.problem.Code == Unauthenticated`, `:485` every non-public operation must answer it | PASS - carried |
| C2 | `204` with no body, the `documents` row and its `pages` rows gone | `-run 'TestDeleteDocument/deleted'` PASS; `-run 'TestDeleteDocumentService/deletes'` run alone, PASS | `document_deletion_test.go:55`, `:58`, `:61`, `:65`. Own layer: `api/internal/app/document/deletes_test.go:69` `svc.Delete(ctx, userID, doc.ID)`, `:73` documents 0, `:76` one job for that id | PASS |
| C3 | exactly one job in `documents`, carrying the id and no key | `-run 'TestDeleteDocument/enqueues_the_object_removal'` PASS | `document_deletion_test.go:77`, `:86`, `:89` | PASS - carried |
| C4 | rows and job are one transaction: a rollback leaves the row and no job | `-run 'TestDocumentDeleteAndJobAreOneTransaction'` PASS | `api/internal/adapters/out/postgres/documents_test.go:333` documents 1 after the rollback, `:336` pages 1, `:339` jobs 0, `:353`/`:356`/`:360` the committed case 0, 0, 1 | PASS - lines refreshed |
| C5 | another student's id answers `404 not_found` and leaves its row, pages and queue untouched | `-run 'TestDeleteDocument/other_student'` and `-run 'TestContractIsolation'` PASS; `-run 'TestDeleteDocumentService/another'` PASS | `document_deletion_test.go:103` `checkProblem(..., 404, NotFound)`, `:104`/`:107`/`:110`. Own layer: `deletes_test.go:89` `!errors.Is(err, document.ErrNotFound)`, `:92`, `:95`. Adapter layer, new this round: `documents_test.go:217-218` another student's delete, with the row still there, must report no deletion | PASS - now decided by the statement itself |
| C6 | an id already deleted answers `404 not_found` and enqueues nothing | `-run 'TestDeleteDocument/already_deleted'`, `-run 'TestDeleteDocumentService/a_PDF_already_deleted'` and `-run 'TestDocumentDeleteReportsWhetherARowWentAway'` all PASS | `document_deletion_test.go:122`, `:123`. Service: `deletes_test.go:109`, `:112`. Row count at its own layer over all four outcomes: `documents_test.go:218` another student's, `:221` the row that was there, `:224` the second delete of the same id, `:227` an id nobody has | PASS |
| C7 | an id that is not a UUID answers `400 malformed_request` | `-run 'TestDeleteDocument/malformed_id'` PASS | `document_deletion_test.go:132` `checkProblem(..., 400, MalformedRequest)` | PASS - carried |
| C8 | two deletes at once answer `204` once and `404` once and leave one job: **the delete is one statement with no read in front of it, so what tells the two apart is the row one of them removed** | `-run 'TestDeleteDocument/race'` and `-run 'TestDocumentDeleteUnderInterleavedTransactions'` PASS | `document_deletion_test.go:168` one 204 and seven 404, `:171` one job. The interleaving is now real: both transactions are open and inside the unit of work before either runs the statement (`documents_test.go:251-253`, `ready` then `<-go_` then the statement, with the main goroutine draining both at `:261-263`), and the assertions are `:266` `results[0] == results[1]` fails the test and `:274` the row is gone afterwards | PASS - round 2's finding answered, and fault R3-F1 confirms the branch is now reachable |
| C9 | a PDF is deleted from `processing`, `ready` and `rejected` | `-run 'TestDeleteDocument/every_status'` PASS, three subtests shown | `document_deletion_test.go:182-189`, `:197`, `:200`, `:203` | PASS - carried |
| C10 | deleting frees the name | `-run 'TestDeleteDocument/frees_the_name'` PASS | `document_deletion_test.go:216` `409` before, `:222` `201` after | PASS - carried |
| C11 | the job removes `documents/<id>.pdf`, deriving the key from the id | `-run 'TestDeleteObject/removes_the_object'` PASS | `api/internal/adapters/in/jobs/document_deletion_test.go:74`, `:81`, with `stored` reading `document.ObjectKey(id)` at `:58` | PASS - carried |
| C12 | a job whose object is already gone finishes as done | `-run 'TestDeleteObject/object_already_gone'` PASS | `jobs/document_deletion_test.go:106` `if state != "completed"` | PASS - carried |
| C13 | a storage that refuses makes the job fail so River retries, and the rows stay deleted | `-run 'TestRemoveObject/storage_refuses'` run alone: `--- PASS`, no "[no tests to run]"; and `tests/dev/dev_env_test.sh document_delete_retries_without_storage` exit 0, `PASS: document_delete_retries_without_storage` | `jobs/document_deletion_test.go:128` `!errors.Is(err, refused)`, `refusingStore` at `:113-117`. Second clause: `tests/dev/dev_env_test.sh:1542` documents 0 with the storage stopped, `:1552` the job `retryable` | PASS - carried |
| C14 | the s3 `Delete` removes a key that is there and answers no error for one that is not | `-run 'TestStoreDelete'` PASS against the real storage | `api/internal/adapters/out/s3/s3_test.go:67`, `:70`, `:75` | PASS - carried |
| C15 | the worker registers the kind in `documents`, in the one config both assemblies build, and the DEV worker serves it | `-run 'TestConfigRegistersDeleteObjectWorker'` PASS; `worker_serves_documents_queue` exit 0 at `bbc00bf` | `jobs/document_deletion_test.go:146`/`:149`/`:152`/`:168`; assembly read at `api/internal/adapters/in/jobs/jobs.go:54`, built by `NewClient` (`:69`) and `api/cmd/worker/main.go:61` | PASS - carried |
| C16 | the `⋯` offers "Apagar PDF" and opens M-03 naming the PDF, Cancelar focused, destructive to its right | `-t "T-06 asks before deleting a PDF"` PASS | `page.test.ts:998`, `:1002` `expect(buttons).toEqual(['Cancelar', 'Apagar PDF'])`, `:1003` the active element is `Cancelar` | PASS - carried |
| C17 | confirming takes the row out, drops the count and shows "PDF apagado" | `-t "T-06 removes the PDF it deleted"` PASS | `page.test.ts:1024`, `:1030`, `:1032`, `:1035`, `:1038` `expect(notice.text).toBe('PDF apagado')` | PASS - carried |
| C18 | a failed delete leaves M-03 open with the message and a "Tentar de novo" that resends | `-t "T-06 reports a delete that failed"` PASS | `page.test.ts:1085`, `:1086`, `:1087`, `:1091`, `:1093` | PASS - carried |
| C19 | each state carries the actions the design gives it and no others | `-t "PdfRow carries the actions of each state"` PASS | `web/src/lib/components/pdf-row.test.ts:29` `expect(menu() !== null).toBe(c.menu)` and `:30` `expect(closeButton() !== null).toBe(c.close)` over the four-row table at `:22-27` | PASS for what it claims - presence and absence per state match `6:135`. It does not reach the composition of the "Fechar", which the component contradicts: gap 1 |
| C20 | "Fechar" deletes with no confirmation and the row leaves | `-t "T-06 closes a refused PDF without asking"` PASS | `page.test.ts:1110` `expect(modals).toHaveLength(0)`, `:1112`, `:1113`, `:1114` | PASS - carried |
| C21 | deleting the last PDF leaves the invitation with no heading and no search | `-t "T-06 invites the first PDF after the last one goes"` PASS | `page.test.ts:1132`, `:1134`, `:1135`, `:1136`, `:1137` | PASS - carried |
| C22 | the removal reaches a row on any loaded page, and answers that it found none otherwise | the three `paginated-list` tests and the screen one, all PASS | `paginated-list.test.ts:130`/`:132`, `:143`/`:145`, `:153` `.toBe(false)` and `:155`; `page.test.ts:1159` | PASS - carried |
| C29 | while a delete is in flight M-03's destructive button is disabled and busy, so a second click sends nothing | `-t "T-06 disables the delete while it is in flight"` PASS | `page.test.ts:1059` `aria-busy` is `'true'`, `:1060` `disabled` is true, `:1063` `expect(requests).toHaveLength(3)` after the second click | PASS - carried |
| C23 | in DEV, the row and the object go and the name is free again | `tests/dev/dev_env_test.sh document_delete_removes_object` exit 0, `PASS: document_delete_removes_object` | `tests/dev/dev_env_test.sh:1507`, `:1510`, `:1512`, `:1514`, `:1519` | PASS |
| C24 | in DEV, with the storage down the PDF leaves at once and the job retries until the object is gone | `tests/dev/dev_env_test.sh document_delete_retries_without_storage` exit 0, `PASS: document_delete_retries_without_storage` | `tests/dev/dev_env_test.sh:1540`, `:1542`, `:1552`, `:1554`-`:1555` | PASS |
| C25 | in DEV, the browser walks the `⋯` into M-03, the row goes, and the screenshots are written | `web_subject_delete_screens` exit 0 at `bbc00bf` | `tests/dev/dev_env_test.sh:1609`, `:1614`, `:1622`, `:1631`, `:1645`-`:1648` | PASS - carried |
| C26 | an account with PDFs enqueues one job per PDF in the same transaction | `-run '.../with_documents'` PASS | `document_deletion_test.go:283`, `:287`, `:290` | PASS - carried |
| C27 | an account with no PDF enqueues no job | `-run '.../no_documents'` PASS | `document_deletion_test.go:303` | PASS - carried |
| C28 | in DEV, deleting an account holding two PDFs leaves neither object | `account_deletion_removes_objects` exit 0 at `bbc00bf` | `tests/dev/dev_env_test.sh:1569`, `:1575`, `:1577`-`:1578` | PASS - carried |

**Proof runs this round.** Go whole tree `./internal/... ./cmd/...` - 22 packages `ok` and 5 with no test files, exit 0, no `FAIL` line. Go `-v` across the
five packages this commit touches plus the two it does not: every named test on its own
`--- PASS` line, including all four `TestDeleteDocumentService` subtests,
`TestDocumentDeleteReportsWhetherARowWentAway`, `TestDocumentDeleteUnderInterleavedTransactions`,
`TestRemoveObject/storage_refuses` and `TestContractSecurity`. Web whole suite
`--reporter=verbose`: 17 files, 138 tests, exit 0. DEV: `document_delete_removes_object` and
`document_delete_retries_without_storage` re-run here, because the statement they exercise end to
end is the one this commit replaced. `web_subject_delete_screens`,
`account_deletion_removes_objects` and `worker_serves_documents_queue` are **carried from
`bbc00bf`**: this commit touches no shell, no screen source and no job wiring, and the account
deletion reaches the storage through `Users().Delete` and `IDsOfUser`, neither of which changed.

## Coverage

*Recomputed this round for the two sets whose authority the fix touched; the rest carried.*

| Set (size) | Recomputed from | Member -> proof | Unproven |
| --- | --- | --- | --- |
| what the row count of the delete decides (4) | `api/internal/adapters/out/postgres/queries/documents.sql:75-78` - the statement is now `DELETE ... USING subjects s WHERE d.subject_id = s.id AND s.user_id = $1 AND d.id = $2`, so every way there is no row is one of its outcomes | a row was there C6 (`documents_test.go:221`) · another student's id C5 and C6 (`:218`) · already gone C6 (`:224`) · an id nobody has C6 (`:227`) · the loser of a real race C8 (`:266`) | - |
| `DELETE /api/documents/{document_id}` statuses (4) | `openapi.yaml:489-505` and the plan's Surface | 204 C2 · 400 C7 · 401 C1 at the boundary · **404 C5 and C6, now over all four ways the row count is zero, at the boundary, at the service's layer and at the adapter's** | - |
| M-03 states (4) | `docs/wireframes.md` M-03 state table, lines 486-492 | asking C16 · deleting C29 · failed C18 · succeeded C17 | - carried |
| document status at the delete (3) | `api/internal/domain/document/document.go:18` | `processing`, `ready`, `rejected`, all C9 | - carried |
| what the delete must leave behind (3) | the delete's writes and the `pages` cascade | C2 · C2 · C3 | - carried |
| the job's outcomes (3) | `api/internal/app/document/document.go:177-179` and `jobs/documents.go:43-46` | removed C11 · already gone C12 · the storage refuses C13 | - carried |
| `ObjectStore.Delete` against the real storage (2) | `api/internal/app/ports.go:201-203` and `s3.go:65-70` | the key exists C14 · the key does not C14 | - carried |
| row actions per state of `PdfRow` (4) | **the component `6:135`, opened this round**, not the code | `ready` the `⋯` C19 · `rejected` the "Fechar" C19 · `uploading` neither C19 · `processing` neither C19 - all four present-or-absent members hold against the frame | the **composition** of the `rejected` row's action: the ✕ glyph and the borderless accent variant the component draws. No check reaches it and the code contradicts it |
| T-06 after a delete (4) | the screen's branches, `+page.svelte:113-141` | C17 · C18 · C21 · C22 | - carried |
| `remove` decisions, at its own layer (3) | `paginated-list.svelte:72-80` | the three rows C22 | - carried |
| the two ways a student deletes (2) | `docs/wireframes.md` T-06 Ações and the plan's Assumptions row | C16 and C17 · C20 | - carried |
| account deletion object removals (2) | `api/internal/app/account/account.go:227-237` | C26 · C27 | - carried |
| startup config: the new job kind (2 assemblies) | each assembly read directly | `jobs.go:54` inside `Config`, built by `NewClient` at `:69` and by `cmd/worker/main.go:61` · the DEV worker serving `documents` | - carried |

## Test policy rows

*The three rows the commit rewrote are re-judged; the rest carried from `71cf386`.*

| Row | Files it classifies | Required proof | Expectation met |
| --- | --- | --- | --- |
| Decides, reached across a boundary | `api/internal/app/document/document.go:156-172` (`Service.Delete`) | one at the boundary and one at its own layer, one asserted case per row of the table at its own layer | yes - the rewritten evidence describes the code as it now is, and both its rows are asserted at the service's own layer: the enqueue row at `deletes_test.go:69-78`, the `ErrNotFound` row three times over (`:89`, `:109`, `:122`). Round 2's finding was that this last row was unreachable; fault R3-F1 shows it is now the only decision and that the proofs catch its removal |
| Decides, not reached across a boundary | `api/internal/adapters/out/postgres/documents.go:135-140` | one at its own layer, one asserted case per row | yes - `TestDocumentDeleteReportsWhetherARowWentAway` asserts all four outcomes of the row count (`documents_test.go:218`, `:221`, `:224`, `:227`) and `TestDocumentDeleteUnderInterleavedTransactions` the fifth, the loser of a real race (`:266`). Faults R3-F1 and R3-F2 both die here or at the service |
| Instrumentation, pass-throughs | `api/internal/adapters/out/s3/s3.go:65-70` (reclassified this round) | none of its own, covered by its consumer's proof | yes - the reclassification is right: the adapter forwards one call and maps nothing, and the line now says so instead of describing the branch that was removed. What door 3 relies on is asserted against the real storage anyway (C14) |
| Decides, reached across a boundary | `api/internal/app/account/account.go:227-237` | the boundary, which the evidence argues is the only place it can be driven from | yes - C26 and C27 assert both rows (carried from `71cf386`) |
| Decides, not reached across a boundary | `paginated-list.svelte` `remove`, `pdf-row.svelte`, T-06's delete handling | one at its own layer, one asserted case per row | yes - C22 all three rows, C19 all four states, C16 to C21 and C29 the screen's rows (carried from `71cf386`) |
| Entry point that decides nothing | `api/internal/adapters/in/http/documents.go:196-206`, `delete-pdf-modal.svelte` | one at the boundary, accepted input and each rejected input and error path | yes - C2, C5, C6, C7 and M-03's three live states C16, C29, C18 (carried from `71cf386`) |
| Instrumentation, pass-throughs | `api/internal/adapters/in/jobs/documents.go:38-46` | covered by its consumer's proof | yes - C11, C12 and C13 (carried from `71cf386`) |

## Faults injected

Isolated in `git worktree add /tmp/dd-fault3 HEAD --detach`. The real tree's
`git status --porcelain` before this round was the three `.specs` entries this verification
writes, and it matched after; the scratch worktree was removed. R3-F1 and R3-F2 were injected this
round, on the surface the fix rewrote and on the one it created. The earlier rows are carried.

| Mutation | Location | Killed |
| --- | --- | --- |
| R3-F1: round 2's surviving mutant re-injected - the branch that turns a delete which removed nothing into a `404` neutralised (`if !deleted { return domain.ErrNotFound }` removed, `_ = deleted` in its place, which is what the compiler leaves possible) | `api/internal/app/document/document.go:166-168` | yes - `TestDeleteDocumentService/another` FAIL at `deletes_test.go:90`: "Delete for another student answered <nil>, want ErrNotFound". In round 2 this same mutation left that exact subtest green, because the read answered before the branch; it is now the only decision |
| R3-F2: the owner clause of the new statement neutralised - `s.user_id = $1` becomes `(s.user_id = $1 OR true)` in the generated query, which is the text that runs | `api/internal/adapters/out/postgres/db/documents.sql.go:41` | yes - `TestDocumentDeleteReportsWhetherARowWentAway` FAIL on two assertions: `documents_test.go:218` "another student's delete reported a deletion" and `:221` "the delete of the row that was there reported no deletion" |
| R2-F1 (carried from `71cf386`): the row count ignored, `return rows > 0, err` becomes `return true, err` | `api/internal/adapters/out/postgres/documents.go:139` | yes - `TestDocumentDeleteReportsWhetherARowWentAway` FAIL on two assertions |
| R2-F4 (carried from `71cf386`): M-03's `disabled={pending}` removed | `web/src/lib/components/delete-pdf-modal.svelte:81` | yes - "T-06 disables the delete while it is in flight" FAIL at `page.test.ts:1060` |
| F1 (carried from `bbc00bf`): the owner read's `!found` branch dropped | the read this commit deleted | yes at the time - the surface no longer exists, and R3-F2 replaces it: the owner is now decided inside the statement |
| F2 (carried from `bbc00bf`): the enqueue removed | `api/internal/app/document/document.go:171` | yes - `TestDeleteDocument/enqueues_the_object_removal` FAIL at `document_deletion_test.go:78` |
| F5 (carried from `bbc00bf`): `remove`'s not-found branch flipped | `web/src/lib/components/paginated-list.svelte:74` | yes - "changes nothing when the row to take out is not loaded" FAIL |

Round 1's F4 is still not re-injectable: the `errors.As` branch it targeted was removed at
`71cf386` and nothing replaced it. Round 1's F1 is in the same position as of this commit, and
R3-F2 is the fault that now covers what it used to: the owner check moved out of Go and into the
one statement.

## Gate

`python3 .claude/skills/tlc-spec-lean/scripts/validate_verification.py delete-document --root .` - exit 1, 1 error, 0 warnings: "verdict is FAIL - route the ranked gaps back as fixes, then re-verify". No warning, so the profile matches the one `checks.md` was approved under and the `Round:` line is read.

## Ranked gaps

1. **The "Fechar" of a refused row is not what the design draws** (binding source `6:135`, opened
   this round). The component draws `✕ Fechar` as a borderless accent-coloured action; the code
   renders a bordered neutral `button-secondary` with no glyph
   (`web/src/lib/components/pdf-row.svelte:83`), and the arrangement test asserts that class
   (`web/src/routes/(app)/disciplinas/[subject_id]/page.test.ts:639`), so every copy, order and
   arrangement proof passes on a composition the design contradicts. This is lesson L-001 happening
   for real: the look-alike variant passed everything. The repo's own mechanism for catching
   exactly this is the one that encodes it - `web/src/lib/testing/arrangement.ts:17-23` derives
   each entry's kind from the variant class, so that expectation would read `'button-ghost Fechar'`
   if the component drew what the design draws; and because the entry's text is `textContent`
   (`:25-28`), no arrangement expectation can ever catch the missing glyph. Two concrete differences, both
   selector-reachable: the missing ✕ glyph (no `x.svg` exists in `web/src/lib/assets/icons/`), and
   the variant - `button-ghost` is the borderless accent variant this design system already has
   (`app.css:212-215`), and `button-secondary` is the bordered one the same screen uses for "Enviar
   PDFs" (`app.css:194-200`). The `⋯` carries the inverse of the same mistake: the component draws
   it neutral and the code paints it with the accent token through `button-ghost`, so within one
   component the emphasis of the two actions is swapped. The fix is in three places: the component,
   the arrangement expectation, and a check under C19 or AC 16 that names what the component draws
   rather than only which control is present. Both C19 and the whole suite stay green through the change, which is
   exactly why this needed the frame.
2. **Two binding Figma nodes are still not opened** - `9:334` and `31:1333`, refused again this
   round one call after the component came through. Carried: how the row sits inside the list, and
   the composition of the empty screen, remain unverified. The quota does reset, and one call per
   window is enough to clear one of them.

**If gap 1 is fixed, this is a PASS but for gap 2.** Everything else in this feature is proven with
located evidence and every mutant is killed: round 2's surviving mutant is dead at its cause
(R3-F1), the statement's new owner clause is proven to be load-bearing (R3-F2), all 29 checks have
located assertions, no coverage member is unproven apart from the composition in gap 1, and every
Test policy row is met. Gap 2 alone would not be fixable here - it needs the Figma quota, not code.

Closed in earlier rounds and still holding at `3f8ea05`: C13's proof names a test that exists,
the dead `errors.As` branch is gone, `Service.Delete` is called directly at its own layer, M-03's
loading state is covered (C29), `adapters/out/postgres/documents.go` and `app/account/account.go`
are classified, and C1 cites a proof that sends a request with no session.
