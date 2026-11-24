# Delete a subject verification

**Verdict**: PASS
**Profile**: ui
**Diff range**: bad6977..a1de232
**Round**: 1 - full
**Verifier**: independent sub-agent (author != verifier)

## Binding sources

| Source | Opened | Contradiction | Uncovered |
| --- | --- | --- | --- |
| `docs/wireframes.md` "### M-02 Apagar disciplina" (drawing + 4-state table) | yes - read in full, lines 447-471 | none | - |
| `docs/wireframes.md` "### T-06 Disciplina" (drawing, state table, "Ações") | yes - read in full, lines 368-446 | none | - |
| `docs/wireframes.md` "## Convenções de interface" | yes - lines 46-57 | none | - |
| `docs/wireframes.md` "## Estados" | yes - lines 115-127 | none | - |
| `docs/api-map.md#disciplinas` | yes - lines 36-47 | none | - |
| `docs/api-map.md#estados-das-telas` | yes - lines 113-136 | none | - |
| Figma `XDERoAhkZwIy6XKTCa31Tk`, frame `9:334` (T-06 with PDFs) | yes - the cached PNG `/tmp/figma_verify_0012/t06_9_334.png`, read whole and re-read cropped/enlarged with `sips` at the title row and at a PDF row. **The MCP server itself was not called: the brief records the Starter-plan quota as exhausted this session.** Provenance of the PNG: `.specs/features/events-channel/verification.md:27` | none | - |
| Figma `XDERoAhkZwIy6XKTCa31Tk`, frames `9:195` / `9:292` (T-05) | **no - no cached render exists and the MCP server is unavailable.** Recorded as not seen, never as checked. Judged below | none found - see the judgment | - |
| Figma, any frame for M-02 or for an open `⋯` menu | **does not exist** - item 0013 established from the file's page structure that this file draws no modal. `docs/wireframes.md` is the binding source for M-02, and it was opened | n/a | - |

**C23 re-derived from the PNG, not taken from the author.** Cropped `9:334` at the title row
(`sips -c 70 90 --cropOffset 90 770`, enlarged 6x) and at a PDF row. The title-row `⋯` is drawn as a
rounded **square with a light surface fill, a visible 1px border and a muted-grey glyph**, clearly
separated from the page background; the PDF-row `⋯` next to it is **bare dots with no fill and no
border**. The author's claim holds. The code matches through tokens, not literals:
`web/src/routes/(app)/disciplinas/[subject_id]/+page.svelte:384` is `button button-secondary
menu-button`, `.button-secondary` is `background: var(--color-bg-surface)` +
`box-shadow: inset 0 0 0 1px var(--color-border-strong)` (`web/src/lib/styles/app.css:194-198`), and
`.menu-button` sets `width: var(--size-control-md)` against the `.button` height of the same token
(`app.css:176`), which is what makes it square, with `color: var(--color-text-muted)`. The PDF row's
button is untouched by this diff and stays `button-ghost` (`web/src/lib/components/pdf-row.svelte:60`),
which is the right half of the same design decision.

**Enumerated per screen - what the sources decide that a selector reaches.**

*T-06 title row (frame `9:334` + wireframe drawing)*: back link "Disciplinas" · `h1` with the subject
name · `⋯` at the trailing end, square/bordered. Order and **arrangement** are asserted, not only the
labels, by the existing drawing test at `page.test.ts:609-613` and `:638-646`
(`arrangement(document.body)` -> `['a Disciplinas', 'h1 <name>', 'button-secondary ⋯', …]`), which this
diff updated from `button-ghost` to `button-secondary`. The `⋯` menu's own dropdown composition is
drawn by no source in this project (open question 1); its two items, their text and their order are
covered by C16.

*T-06 `⋯` menu ("Ações", wireframe line 471)*: exactly "Renomear" and "Apagar disciplina", in that
order -> C16, asserted as a full `toEqual` over the rendered items, so a third item would fail it.

*M-02 (wireframe drawing + 4-state table; no Figma frame exists)*: title `Apagar "<nome>"?` · the
sentence counting what goes + "Não pode ser desfeito" · the "Para só corrigir o nome, use Renomear"
sentence · a `.modal-actions` footer with "Cancelar" left and holding focus, destructive action right ·
states Carregando (counting, then button disabled), Vazio "—", Erro, Sucesso. Every one has a check:
C17, C18, C19, C20, C21, C22. The footer's **arrangement** (two buttons, that order, focus on the
first) is asserted at `page.test.ts:1216-1218`, and the modal is the shared `.modal` /`.modal-actions`
of `app.css` that M-03 and M-08 already use, which the plan's `Observable` records as existing.

*Convenções*: "Cancelar à esquerda, destrutiva à direita, foco inicial em Cancelar" -> C17. "Esc fecha
o modal" -> comes from the native `<dialog>` + `showModal()`
(`web/src/lib/components/delete-subject-modal.svelte:39`), the same mechanism M-03/M-01/M-08 already
use; it is browser behaviour this item does not implement, not an uncovered element. "Confirmação de
sucesso ... aviso curto no rodapé" -> C20 (`notice.text === 'Disciplina apagada'`). "Ações destrutivas
fora do caminho, num menu ⋯" -> C16.

*`docs/api-map.md`*: M-02 "Apagar disciplina" -> `DELETE /api/subjects/{subject_id}` -> `204` (C2);
M-02 listed among the screens that read `GET /api/subjects/{subject_id}` (C17 asserts that exact
request fires when the modal opens, `page.test.ts:1211-1213`); `#estados-das-telas` "T-06 a T-12: não
encontrado, inclusive de outro aluno -> `404 not_found`" (C7, C8).

**Two declared deviations, both judged `none` rather than softened.**

1. The M-02 drawing reads "Vão sumir 5 PDFs **e 8 sessões**"; the build writes "e as sessões", without a
   number. This is not a check quietly disagreeing with the design: `plan.md:142` (Out of scope) and
   `plan.md:152` (Assumptions) name the deferral, `quizzes` does not exist in the schema at this commit,
   and item 0014's own backlog entry defers `Subject.quiz_count` to 0017. The thing the wireframe decides
   that the system *can* know - the PDF count, the "questões, respostas e reportes" clause, "Não pode ser
   desfeito" - is asserted in all three count cases by C18.
2. T-05's composition against frames `9:195`/`9:292` is explicitly out of scope (`plan.md:144`); those
   frames are binding here only for AC 13's *landing*, which is what C20 and C24 prove (the browser
   reaches `/`, T-05 no longer lists that subject, the notice is on screen). No composition claim about
   T-05 was made, so the frame I could not open decides nothing this round rests on.

**One precision note, below the bar for a finding.** C17 asserts M-02's two paragraphs by
`toContain` against the dialog's flattened text, so their *relative* order (count sentence above the
"use Renomear" sentence, as the drawing stacks them) would survive a swap. Both paragraphs are proven
present, in the right region, and the action footer's order and focus are asserted structurally. I
record this as an imprecision in C17's wording rather than an uncovered element.

## Checks

| Check | Claim | Proof run | Evidence | Result |
| --- | --- | --- | --- | --- |
| C1 | `deleteSubject` answers exactly 204/400/401/404, no body, global security | `go -C api test ./internal/adapters/in/http -run 'TestContractDeleteSubject&#124;TestPublicOperations&#124;TestContractSecurity' -count=1 -v` exit 0, all three `--- PASS` | `api/internal/adapters/in/http/subject_deletion_test.go:312` - `if want := []string{"204", "400", "401", "404"}; !slices.Equal(got, want)`; `:315` `if op.RequestBody != nil`; `:318` `if op.Security != nil`; `:321` `if r := op.Responses.Status(204); r == nil &#124;&#124; len(r.Value.Content) != 0`; `api/internal/adapters/in/http/accounts_test.go:485` - `if !op.public && !unauthenticated` over every operation of the contract, and `:517` `if !slices.Equal(public, want)` with the delete absent from `want` | PASS |
| C2 | 204, no body, and the `subjects`/`documents`/`pages` rows are gone | `-run 'TestDeleteSubject/deleted'` `--- PASS`; `go -C api test ./internal/app/subject -run 'TestDelete/deletes'` `--- PASS` | `subject_deletion_test.go:35` - `if r.code != 204`; `:38` `if len(r.body) != 0`; `:41` `count(... FROM subjects WHERE id = $1) != 0`; `:46` `... FROM documents WHERE subject_id = $1) != 0`; `:50` `... FROM pages WHERE document_id = $1) != 0`; `api/internal/app/subject/deletes_test.go:49`, `:52`, `:55` the same three counts at the service layer | PASS |
| C3 | exactly one `document.delete_object` per PDF, carrying the PDF's id | `-run 'TestDeleteSubject/enqueues_one_removal_per_document'` `--- PASS` | `subject_deletion_test.go:64` - `if n := h.removals(t, document); n != 1`; `:68` `count(... river_job WHERE kind = 'document.delete_object') != len(documents)`; `:77` `if strings.Contains(args, "documents/") &#124;&#124; strings.Contains(args, ".pdf")` - the args carry ids, not keys | PASS |
| C4 | only that subject: another subject keeps rows, PDFs, pages, and gets no job | `-run 'TestDeleteSubject/leaves_the_other_subject'` `--- PASS` | `subject_deletion_test.go:101` subjects of `other` == 1; `:104` its documents == 1; `:107` its pages == 2; `:110` `if n := h.removals(t, kept.ID); n != 0` | PASS |
| C5 | a subject with no PDF: 204 and no job | `-run 'TestDeleteSubject/no_documents'` `--- PASS` | `subject_deletion_test.go:120` - `if r := h.send(...); r.code != 204`; `:123` subjects == 0; `:126` `count(... kind = 'document.delete_object') != 0` | PASS |
| C6 | rows and jobs are one transaction: a rollback leaves every row and no job | `go -C api test ./internal/adapters/out/postgres -run 'TestSubjectDeleteAndJobsAreOneTransaction' -count=1` `--- PASS` | `api/internal/adapters/out/postgres/subject_deletion_test.go:168` subjects == 1 after the rollback; `:171` documents == 2; `:174` pages == 2; `:177` removal jobs == 0 | PASS |
| C7 | another student's id -> `404 not_found`, same body, no row and no job touched | `-run 'TestDeleteSubject/other_student'`, `-run 'TestContractIsolation'`, `-run 'TestDelete/another_student'` all `--- PASS` | `subject_deletion_test.go:136` - `checkProblem(t, "another student's subject", h.send(...), 404, NotFound)`; `:137` her subject still there; `:140` her documents untouched; `:143` jobs == 0; `api/internal/adapters/in/http/subjects_test.go:734` - the contract walk asserts `404, NotFound` for **every** operation carrying an id, which now includes the delete; `deletes_test.go:76` `!errors.Is(err, subject.ErrNotFound)` and `:80` the same for an id nobody has, `:90` jobs == 0 | PASS |
| C8 | an already-deleted id -> `404 not_found`, nothing enqueued | `-run 'TestDeleteSubject/already_deleted'`, `-run 'TestDelete/already_deleted'`, `-run 'TestSubjectDeleteReportsWhetherARowWentAway'` all `--- PASS` | `subject_deletion_test.go:155` - `checkProblem(t, "a subject already deleted", ..., 404, NotFound)`; `:156` jobs still == the 2 of the first delete; `deletes_test.go:107` second `Delete` is `subject.ErrNotFound`; `postgres/subject_deletion_test.go:91` - `if deleted(t, userID, subjectID)` after the first delete, "a 404 would answer 204" | PASS |
| C9 | an id that is not a UUID -> `400 malformed_request` | `-run 'TestDeleteSubject/malformed_id'` `--- PASS` | `subject_deletion_test.go:165` - `checkProblem(t, "an id that is not a uuid", h.send(t, "DELETE", "/api/subjects/not-a-uuid", ...), 400, MalformedRequest)` | PASS |
| C10 | two deletes at once -> one 204, one 404, one set of jobs | `-run 'TestDeleteSubject/race'`, `-run 'TestSubjectDeleteUnderInterleavedTransactions'` both `--- PASS` | `subject_deletion_test.go:200` - `if deleted != 1 &#124;&#124; missing != n-1` over 8 concurrent requests, with `:197` rejecting any other status; `:203` jobs == len(documents); `postgres/subject_deletion_test.go:132` - `if results[0] == results[1]` for two interleaved transactions, `:135` the row is gone once | PASS |
| C11 | `processing`, `ready`, `rejected` all go, one job each | `-run 'TestDeleteSubject/every_document_status'` `--- PASS` | `subject_deletion_test.go:236` - per status, `count(... FROM documents WHERE id = $1) != 0`; `:239` `if n := h.removals(t, id); n != 1`, both inside the loop over the three statuses built at `:215-230` | PASS |
| C12 | the name is free again: a new subject with it answers 201 | `-run 'TestDeleteSubject/frees_the_name'` `--- PASS` | `subject_deletion_test.go:251` - the same name answers `409` **before** the delete; `:258` `if r.code != 201` for the same name after it | PASS |
| C13 | an upload racing the delete -> `404 not_found`, no `documents` row | `-run 'TestDeleteSubject/upload_racing_the_delete'` `--- PASS` | `subject_deletion_test.go:278` - `checkProblem(t, "an upload into a subject deleted meanwhile", h.upload(...), 404, NotFound)` with the subject deleted inside `beforePut` at `:272-277`; `:280` `count(... FROM documents) != 0` | PASS |
| C14 | `Constraints` maps `documents_subject_id_fkey` -> `subject.ErrNotFound`, and the database raises that name | `go -C api test ./internal/adapters/out/postgres -run 'TestConstraints/documents_subject_id_fkey'` `--- PASS` | `api/internal/adapters/out/postgres/constraints_test.go:74` - `if got := postgres.Constraints["documents_subject_id_fkey"]; got != subject.ErrNotFound`; `:87` `if !errors.Is(err, subject.ErrNotFound)` for a real insert under a missing subject through the real unit of work; `:90` documents == 0 | PASS |
| C15 | DEV: two PDFs' rows and both objects go, the name comes back | `tests/dev/dev_env_test.sh subject_delete_removes_objects` -> `PASS: subject_delete_removes_objects`, **exit code 0** | `tests/dev/dev_env_test.sh:1671` - `[ "$code" = 204 ] &#124;&#124; fail "the delete answered $code, want 204"`; `:1673` the subject reads `404` after; `:1675`/`:1677` documents and pages counts are 0 in the real database; `:1681`-`:1682` `wait_object_gone` for both objects in the real storage; `:1688` `[ -n "$again" ] ... &#124;&#124; fail "the name was not free after the delete"` | PASS |
| C16 | the `⋯` offers "Renomear" then "Apagar disciplina" | `npm --prefix web test -- -t "T-06 offers Apagar disciplina in the menu"` - **Tests 1 passed**, 147 skipped, exit 0 | `web/src/routes/(app)/disciplinas/[subject_id]/page.test.ts:1190` - `expect(items).toEqual(['Renomear', 'Apagar disciplina'])` over `.menu-items button`; also asserted in the screen's own drawing test at `:111-115` | PASS |
| C17 | M-02 quotes the name, the count, "não pode ser desfeito", the Renomear way out, Cancelar focused and left, and re-reads the subject | `... -t "T-06 asks before deleting the subject"` - **Tests 1 passed**, exit 0 | `page.test.ts:1206` - ``toContain(`Apagar "${subject.name}"?`)``; `:1205` `toContain('5 PDFs')`; `:1207` `'questões, respostas e reportes'`; `:1208` `'Não pode ser desfeito'`; `:1209` `'Para só corrigir o nome, use Renomear'`; `:1211` ``expect(`${requests[2].method} ${new URL(requests[2].url).pathname}`).toBe(`GET /api/subjects/${subject.id}`)`` - the read happens on opening M-02, as the wireframe puts it; `:1217` `expect(buttons).toEqual(['Cancelar', 'Apagar disciplina'])` over `.modal-actions button`; `:1218` `expect(document.activeElement?.textContent?.trim()).toBe('Cancelar')` | PASS |
| C18 | the sentence follows the count: plural, singular, clause dropped at zero | `... -t "M-02 counts what the delete takes"` - **Tests 1 passed**, exit 0 | `web/src/lib/components/delete-subject-modal.test.ts:35` - `expect(said(), ...).toContain(c.says)` table-driven over `{5 -> 'Vão sumir 5 PDFs e as sessões'}`, `{1 -> 'Vão sumir 1 PDF e as sessões'}`, `{0 -> 'Vão sumir as sessões'}` (`:28-32`); `:38` `if (c.count === 0) expect(said()).not.toContain('PDFs e')` | PASS |
| C19 | the count waits while the re-read is in flight; a failed re-read keeps the count already held | `... -t "M-02 waits for the count"` and `... -t "T-06 keeps the count when the re-read fails"` - **Tests 1 passed** each, exit 0 | `delete-subject-modal.test.ts:48` - `expect(document.querySelector('.waiting-count')).toBeTruthy()`; `:50` `expect(said()).not.toMatch(/Vão sumir \d/)`; `page.test.ts:1239` - `toContain('3 PDFs')` after the re-read answered `problem(500, ...)` (`:1232`); `:1240` `expect(document.querySelector('.waiting-count')).toBeNull()` | PASS |
| C20 | 204 -> T-05 and "Disciplina apagada" | `... -t "T-06 lands on T-05 after deleting the subject"` - **Tests 1 passed**, exit 0 | `page.test.ts:1256` - the 4th request is ``DELETE /api/subjects/${subject.id}``; `:1261` `expect(vi.mocked(goto)).toHaveBeenCalledWith('/')`; `:1262` `expect(notice.text).toBe('Disciplina apagada')`; `:1263` the modal closed | PASS |
| C21 | a failed delete keeps M-02 open with "não foi possível apagar" and a working "Tentar de novo", and does not navigate | `... -t "T-06 reports a subject delete that failed"` - **Tests 1 passed**, exit 0 | `page.test.ts:1280` - `await screen.findByText('Não foi possível apagar')`; `:1281` `expect(modals[0].open).toBe(true)`; `:1283` `expect(vi.mocked(goto)).not.toHaveBeenCalled()`; `:1287`-`:1289` clicking "Tentar de novo" sends a 5th request and *then* `goto` is called with `'/'` | PASS |
| C22 | the destructive button is disabled and busy in flight; a second Enter sends nothing | `... -t "T-06 disables the subject delete while it is in flight"` - **Tests 1 passed**, exit 0 | `page.test.ts:1308` - `expect(confirm.getAttribute('aria-busy')).toBe('true')`; `:1309` `expect((confirm as HTMLButtonElement).disabled).toBe(true)`; `:1312` `expect(requests).toHaveLength(4)` after a second click | PASS |
| C23 | the title-row `⋯` is `button-secondary`, not `button-ghost`, as frame `9:334` draws it | `... -t "T-06 draws the subject menu button as the design draws it"` - **Tests 1 passed**, exit 0 | `page.test.ts:1326` - `expect(button.className).toContain('button-secondary')`; `:1327` `expect(button.className).not.toContain('button-ghost')`; `:1328` the glyph is `⋯`; the arrangement tests at `:611` and `:640` carry `'button-secondary ⋯'` in the title row's ordered list. Re-derived against the PNG above | PASS |
| C24 | DEV: the browser walks `⋯` -> M-02 -> T-05 without the subject, screenshot written | `tests/dev/dev_env_test.sh web_subject_removal_screens` -> `PASS: web_subject_removal_screens`, **exit code 0**, `screenshots in /tmp/ia-study-shots` | `tests/dev/dev_env_test.sh:1721` - the real browser asserts the menu reads `'Renomear &#124; Apagar disciplina'`; `:1727` `'Vão sumir 2 PDFs'` in the open dialog; `:1729` the focus is on "Cancelar"; `:1750` `throw new Error('T-05 still lists the deleted disciplina')`; `:1752` the notice is on T-05; `:1746` the page did **not** reload; `:1761` subjects == 0 in the real database; `:1763`-`:1764` both objects gone from the real storage | PASS |

## Coverage

Recomputed from the authority over each set, not read back from `checks.md`.

| Set (size) | Recomputed from | Member -> proof | Unproven |
| --- | --- | --- | --- |
| `DELETE /api/subjects/{subject_id}` statuses (4) | the contract, `openapi.yaml:210-229` (which the plan's `Surface` matches) | 204 C2 (`subject_deletion_test.go:35`) · 400 C9 (`:166`) · 401 C1 (`accounts_test.go:485`, the walk over every non-public operation) · 404 C7 (`:136`) and C8 (`:155`) | - |
| what the delete must leave behind (4) | the cascade in `api/migrations/00006_documents.sql` + ADR-0007's rule | no `subjects` row C2 (`:41`) · no `documents` row C2 (`:46`) · no `pages` row C2 (`:50`) · one job per PDF C3 (`:64`, `:68`) | - |
| ways there is no row to delete (4) | the statement `DELETE FROM subjects WHERE user_id = $1 AND id = $2` (`queries/subjects.sql:80`) - the owner scope and the row count are the only discriminators | another student's C7 (`:136`, `deletes_test.go:76`) · an id nobody has C7 (`deletes_test.go:80`, `postgres/subject_deletion_test.go:94`) · already deleted C8 (`:155`, `postgres:91`) · lost the race C10 (`:200`, `postgres:132`) | - |
| document status when its subject goes (3) | the `documents.status` domain (`processing`, `ready`, `rejected`) | all three C11, table-driven at `subject_deletion_test.go:215-230`, asserted per member at `:236` and `:239` | - |
| how many PDFs the subject held (3) | the branch structure of `subject.Service.Delete` over `IDsOfSubject` | several C3 · none C5 (`:126`) · another subject's, untouched C4 (`:110`) | - |
| `Constraints` entries this item adds (1) | `git diff` of `postgres/unit_of_work.go` - exactly one key added | `documents_subject_id_fkey` C14 (`constraints_test.go:74` for the map, `:87` for the name the database actually raises) | - |
| the upload racing the delete (2) | `document.Service.Upload`'s error path through `isNotFound` (`http/documents.go:47-49`, unchanged by this diff) | the API's answer C13 (`:278`) · the constraint name C14 (`:87`) | - |
| M-02 states (5) | `docs/wireframes.md` M-02 state table (Carregando splits into counting / deleting; Vazio is "—") | counting C19 (`modal.test.ts:48`) · asking C17 (`page.test.ts:1206`) · deleting C22 (`:1308`) · failed C21 (`:1280`) · succeeded C20 (`:1261`) | - |
| the count M-02 quotes (3) | `docs/wireframes.md` M-02 sentence + the plan's assumption row | several / one / none, C18 table-driven over all 3 (`modal.test.ts:28-38`) | - |
| T-06 `⋯` menu items (2) | `docs/wireframes.md` T-06 "Ações" line 471 - exactly two | "Renomear" and "Apagar disciplina" C16, asserted as a whole-list `toEqual` (`page.test.ts:1190`) | - |
| when M-02's count is read (1) | `docs/wireframes.md` M-02 "Busca as contagens ao abrir" + `docs/api-map.md#disciplinas` | on M-02 opening C17 (`page.test.ts:1211`, the 3rd request of the screen) | - |

**Sets swept for and found already rowed or genuinely absent.** The plan's `Relations` and `Landing`
are both `None`, so neither owes a row. The `Observable` table's `n/a` rows (T-06 empty state,
versioning/rate limits, command, glossary term, collection) are policy the plan states, with nothing in
the code to be wrong about. **Startup configuration gains no member and I read the assemblies rather
than the claim**: `git diff --stat bad6977..a1de232` touches no `cmd/`, no worker config and no
container wiring, so the `document.delete_object` kind and the `documents` queue registered by item
0013 are unchanged; the new route needs no assembly of its own because it is mounted by the generated
`StrictServerInterface` (`api.gen.go`) and the proofs go through the **production** constructor -
`accounts_test.go:71` builds the harness as `tel.Middleware(NewPublicHandler(Options{…}))`, which is
the same handler and the same `authenticate` middleware the binary builds, so `TestContractSecurity`'s
401 is evidence about the real assembly.

**`Swept` rows that resolve to `existing`, read against the code.** Item 0013's C12, C13, C15 and C24
all exist in `.specs/features/delete-document/checks.md:71`, `:74`, `:81` and `:118` and say what this
item cites them for. The access log is the `tel.Middleware` wrapper around the whole handler, so it
covers the new route without a change. The `authenticate` middleware's coverage of the route is not
taken on trust: `TestContractSecurity` sends the delete with no session and requires `401
unauthenticated`.

## Test policy rows

| Row | Files it classifies | Required proof | Expectation met |
| --- | --- | --- | --- |
| Decides, reached across a boundary | `internal/app/subject/subject.go` `Delete` (2 rows: a row went / none did); `postgres/unit_of_work.go` `Constraints` (the 1 entry added) | boundary **and** own layer; one asserted case per decision-table row at its own layer | yes - `Delete`: boundary C2/C7/C8 (`subject_deletion_test.go:35`, `:136`, `:155`), own layer both rows at `deletes_test.go:46` and `:76`/`:107`. `Constraints`: own layer `constraints_test.go:74`+`:87` against the real database, boundary C13 `subject_deletion_test.go:278` |
| Decides, not reached across a boundary | `postgres/subjects.go` `Delete` (2 rows); `web/src/lib/components/delete-subject-modal.svelte`'s sentence (3 rows) | own layer, one asserted case per row | yes - `postgres/subject_deletion_test.go:85`-`:95` asserts all four ways the boolean can be wrong; `delete-subject-modal.test.ts:28-38` asserts all three count rows |
| Entry point that decides nothing | the modal's two buttons | one at the boundary (here: the screen's layer, which is where this repo proves T-06) | yes - C17 `page.test.ts:1217`, C21 `:1287`, C22 `:1308` |
| Instrumentation, pass-throughs | `postgres/documents.go` `IDsOfSubject` (one statement, no conditional) | none of its own; covered by its consumer | yes - what it must not do, reach another subject's PDFs, is asserted by C4 at `subject_deletion_test.go:110` |

Also checked the screen's own row from the `Evidence` prose: T-06's deletion decides over 3 rows
(delete answered, delete failed, re-read failed) and each has a proof at the screen's layer - C20
(`page.test.ts:1261`), C21 (`:1280`), C19 (`:1239`).

## Faults injected

Isolated in `git worktree add /tmp/verify0014_scratch HEAD`. Real tree `git status --porcelain` was
**empty before and empty after**, and the scratch was removed with `git worktree remove --force`. No
`git stash` was used. A control run with no fault applied confirmed the scratch's web environment is
green on its own (`Tests 1 passed`), so F4/F5's red is the mutation and not the sandbox.

| Mutation | Location | Narrowest covering proof | Killed |
| --- | --- | --- | --- |
| `return rows > 0, err` -> `return true, err` (the delete always claims a row went away) | `api/internal/adapters/out/postgres/subjects.go:92` | `TestSubjectDeleteReportsWhetherARowWentAway` | yes - exit 1, `subject_deletion_test.go:86`, `:92`, `:95` all fired |
| `for _, pdf := range pdfs` -> `range pdfs[:0]` (the transaction enqueues no object removal) | `api/internal/app/subject/subject.go:190` | `TestDelete/deletes` | yes - exit 1, `deletes_test.go:61` "0 removal jobs … want 1" twice |
| the `subject.ErrNotFound` branch returns `DeleteSubject204Response{}` instead of the 404 problem | `api/internal/adapters/in/http/subjects.go:113` | `TestDeleteSubject/other_student` | yes - exit 1, `subject_deletion_test.go:136` "status 204 … want 404 problem+json" |
| `documentCount === 1` -> `documentCount === -1` (M-02 always writes the plural) | `web/src/lib/components/delete-subject-modal.svelte:36` | `-t "M-02 counts what the delete takes"` | yes - exit 1, `expected … to contain 'Vão sumir 1 PDF e as sessões'` |
| `if (!response.ok) return { ok: false }` -> a condition that is never true (a refused delete is treated as a success) | `web/src/routes/(app)/disciplinas/[subject_id]/+page.svelte:335` | `-t "T-06 reports a subject delete that failed"` | yes - exit 1, `Tests 1 failed` |

Five is the cap `verify.md` sets, and it was reached. The five cover the five proof files that carry 23
of the 24 checks (the http suite, the service suite, the postgres deletion suite, `page.test.ts` and
`delete-subject-modal.test.ts`). `constraints_test.go`, which carries C14 alone, was not mutated for
that reason; its assertion is a direct equality on the map entry plus a real foreign-key violation, so
it is not of the shape that passes vacuously. The two DEV harness proofs were not mutated either: each
costs 2-6 minutes a run and both are end-to-end assertions against the real storage.

## Gate

- `go -C api test ./internal/adapters/in/http/ -run 'TestDeleteSubject|TestContractDeleteSubject|TestContractIsolation|TestPublicOperations|TestContractSecurity' -count=1 -v` - **exit 0**, `ok … 19.389s`, 11 `TestDeleteSubject` subtests individually `--- PASS`
- `go -C api test ./internal/app/subject/ -run 'TestDelete' -count=1 -v` - **exit 0**, 3 subtests `--- PASS`
- `go -C api test ./internal/adapters/out/postgres/ -run 'TestSubjectDelete|TestConstraints' -count=1 -v` - **exit 0**, 4 top-level tests and 3 `TestConstraints` subtests `--- PASS`
- `npm --prefix web test` - **exit 0**, 18 files, **148 passed, 0 failed**
- 9 per-name runs, one per named web proof - each **Tests 1 passed**, exit 0, so no selector matched nothing
- `tests/dev/dev_env_test.sh subject_delete_removes_objects` - `PASS`, **exit 0**
- `tests/dev/dev_env_test.sh web_subject_removal_screens` - `PASS`, **exit 0**
