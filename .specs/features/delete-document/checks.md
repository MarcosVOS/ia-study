# 0013 Delete a PDF checks

Profile: ui
Plan: `.specs/features/delete-document/plan.md`

30 checks in 2 slices · 3 one-way doors · 1 open, of which 0 block

Round 1 of the verification failed this set, and the fixes are in it: C13's proof named a
test that does not exist (`TestDeleteObject/storage_refuses` for what is
`TestRemoveObject/storage_refuses`) and left "the rows stay deleted" to no proof at all;
C6 and C8 now carry the own-layer proofs of the row count that decides a `204` from a
`404`, which a surviving mutant showed nobody asserted; C2, C5 and C6 carry the
own-layer proof of the service the Test policy row demanded; C1 carries the proof that
actually sends a request with no session; and C29 is the loading state of M-03 that the
wireframe decides and nothing covered. The `errors.As` branch of the s3 adapter is gone
rather than proven: the storage itself answers success for a key that is not there, so
the branch decided nothing and a mutation of it could not fail a test.

The open question is the plan's: two of the three binding Figma nodes could not be opened on the
account's plan. C19 therefore claims what a selector reaches without them — which control each
state carries and which it does not — and the comparison of those controls against the `PdfRow`
component is the Verifier's step 1, with one frame read in the next quota window.

## Checks

Grouped by the plan's slices; numbering runs across the whole feature.

### S1 - the student takes a PDF off the disciplina · 24 files · 190 KB · ~48k

**C1** - `openapi.yaml` declares `deleteDocument` at `/documents/{document_id}` answering exactly `204`, `400`, `401` and `404`, with no request body and without overriding the global session security (Surface)
Proof: `go -C api test ./internal/adapters/in/http -run 'TestContractDeleteDocument' -count=1`
Proof: `go -C api test ./internal/adapters/in/http -run 'TestPublicOperations' -count=1`
Proof: `go -C api test ./internal/adapters/in/http -run 'TestContractSecurity' -count=1`

**C2** - Deleting a PDF of the student answers `204` with no body, and that `documents` row and its `pages` rows are gone (AC 1)
Proof: `go -C api test ./internal/adapters/in/http -run 'TestDeleteDocument/deleted' -count=1`
Proof: `go -C api test ./internal/app/document -run 'TestDeleteDocumentService/deletes' -count=1`

**C3** - The same transaction leaves exactly one `document.delete_object` job in the `documents` queue, carrying that PDF's id and no key (AC 2, door 1)
Proof: `go -C api test ./internal/adapters/in/http -run 'TestDeleteDocument/enqueues_the_object_removal' -count=1`

**C4** - The rows and the job are one transaction: a transaction that deletes the row, enqueues the job and then fails leaves the row in place and no job behind (AC 3, door 2)
Proof: `go -C api test ./internal/adapters/out/postgres -run 'TestDocumentDeleteAndJobAreOneTransaction' -count=1`

**C5** - A `document_id` of another student answers `404 not_found`, with the same body as an id that never existed, and leaves its row, its pages and the queue untouched (AC 4, RNF-18)
Proof: `go -C api test ./internal/adapters/in/http -run 'TestDeleteDocument/other_student' -count=1`
Proof: `go -C api test ./internal/adapters/in/http -run 'TestContractIsolation' -count=1`
Proof: `go -C api test ./internal/app/document -run 'TestDeleteDocumentService/another' -count=1`

**C6** - A `document_id` that was already deleted answers `404 not_found` and enqueues nothing (AC 5)
Proof: `go -C api test ./internal/adapters/in/http -run 'TestDeleteDocument/already_deleted' -count=1`
Proof: `go -C api test ./internal/app/document -run 'TestDeleteDocumentService/a_PDF_already_deleted' -count=1`
Proof: `go -C api test ./internal/adapters/out/postgres -run 'TestDocumentDeleteReportsWhetherARowWentAway' -count=1`

**C7** - A `document_id` that is not a UUID answers `400 malformed_request` (validation)
Proof: `go -C api test ./internal/adapters/in/http -run 'TestDeleteDocument/malformed_id' -count=1`

**C8** - Two deletes of the same PDF at the same time answer `204` once and `404` once, and leave exactly one job: the delete is one statement with no read in front of it, so what tells the two apart is the row one of them removed (concurrency)
Proof: `go -C api test ./internal/adapters/in/http -run 'TestDeleteDocument/race' -count=1`
Proof: `go -C api test ./internal/adapters/out/postgres -run 'TestDocumentDeleteUnderInterleavedTransactions' -count=1`

**C9** - A PDF is deleted from each of its three states - `processing`, `ready` and `rejected` - and each leaves its rows gone and one job (state transitions)
Proof: `go -C api test ./internal/adapters/in/http -run 'TestDeleteDocument/every_status' -count=1`

**C10** - Deleting a PDF frees its name: a new upload of the same filename into the same subject answers `201` (AC 9, invariant 4)
Proof: `go -C api test ./internal/adapters/in/http -run 'TestDeleteDocument/frees_the_name' -count=1`

**C11** - The job removes `documents/<document_id>.pdf` from the bucket, and derives that key from the id it carries (AC 6, door 1)
Proof: `go -C api test ./internal/adapters/in/jobs -run 'TestDeleteObject/removes_the_object' -count=1`

**C12** - A job whose object is already absent finishes as done, so the retry of a job that half ran is safe (AC 7, door 3)
Proof: `go -C api test ./internal/adapters/in/jobs -run 'TestDeleteObject/object_already_gone' -count=1`

**C13** - A storage that refuses the delete makes the job fail, so River retries it, and the rows stay deleted (AC 8)
Proof: `go -C api test ./internal/adapters/in/jobs -run 'TestRemoveObject/storage_refuses' -count=1`
Proof: `tests/dev/dev_env_test.sh document_delete_retries_without_storage`

**C14** - The s3 adapter's `Delete` removes a key that is there and answers no error for a key that is not, against the real storage (door 3)
Proof: `go -C api test ./internal/adapters/out/s3 -run 'TestStoreDelete' -count=1`

**C15** - The worker registers `document.delete_object` in the `documents` queue, in the one River config both the worker executable and the integration tests build, and the DEV worker is serving that queue (door 1)
Proof: `go -C api test ./internal/adapters/in/jobs -run 'TestConfigRegistersDeleteObjectWorker' -count=1`
Proof: `tests/dev/dev_env_test.sh worker_serves_documents_queue`

**C16** - The `⋯` of a PDF row offers "Apagar PDF", and choosing it opens M-03 naming that PDF, with "Cancelar" holding the initial focus and the destructive action to its right (AC 10)
Proof: `npm --prefix web test -- -t "T-06 asks before deleting a PDF"`

**C17** - Confirming M-03 takes the row out of the list, drops the count beside the "PDFs" heading by one, and shows "PDF apagado" (AC 11)
Proof: `npm --prefix web test -- -t "T-06 removes the PDF it deleted"`

**C18** - A delete that fails leaves M-03 open with "não foi possível apagar" and a "Tentar de novo" that sends it again, and the row stays in the list (AC 12)
Proof: `npm --prefix web test -- -t "T-06 reports a delete that failed"`

**C19** - Each state of a row carries the actions the design gives it and no others: `ready` the `⋯`, `rejected` the "Fechar", `uploading` and `processing` neither (AC 16)
Proof: `npm --prefix web test -- -t "PdfRow carries the actions of each state"`

**C30** - "Fechar" is drawn as the `PdfRow` component of the design draws it: borderless, in the accent, with the ✕ before the label, which is two strokes crossing and not merely some icon (AC 16, Figma `6:135`)
Proof: `npm --prefix web test -- -t "PdfRow draws Fechar as the design draws it"`

**C20** - "Fechar" on a refused row deletes that PDF with no confirmation asked, and the row leaves the list (AC 13, plan assumption)
Proof: `npm --prefix web test -- -t "T-06 closes a refused PDF without asking"`

**C21** - Deleting the last PDF of a subject leaves the invitation to send the first, with no "PDFs" heading and no search field (AC 14)
Proof: `npm --prefix web test -- -t "T-06 invites the first PDF after the last one goes"`

**C22** - The removal reaches a row wherever the list loaded it, and a row the list never loaded leaves it unchanged: the list answers that it found none (AC 15)
Proof: `npm --prefix web test -- -t "takes one loaded row out"`
Proof: `npm --prefix web test -- -t "takes out a row of a page it appended"`
Proof: `npm --prefix web test -- -t "changes nothing when the row to take out is not loaded"`
Proof: `npm --prefix web test -- -t "T-06 removes a row from a page it has scrolled to"`

**C29** - While a delete is in flight, M-03's destructive button is disabled and marked busy, so a second click sends no second delete (`docs/wireframes.md` M-03, "Botão desabilitado enquanto apaga")
Proof: `npm --prefix web test -- -t "T-06 disables the delete while it is in flight"`

**C23** - In DEV, deleting a PDF on T-06 takes the row out of the list and the object out of the bucket, and a new upload of the same filename is accepted (backlog "Pronto quando" 1)
Proof: `tests/dev/dev_env_test.sh document_delete_removes_object`

**C24** - In DEV, with the storage unreachable, the PDF leaves the list at once and the job keeps retrying until the object is gone once the storage is back (backlog "Pronto quando" 2)
Proof: `tests/dev/dev_env_test.sh document_delete_retries_without_storage`

**C25** - In DEV, the browser walks the `⋯` into M-03 and the row goes, and the screenshots of M-03 and of T-06 with no PDF left are written for the comparison with the design (AC 10, AC 14)
Proof: `tests/dev/dev_env_test.sh web_subject_delete_screens`

### S2 - deleting an account takes the objects with it · 6 files · 58 KB · ~15k

**C26** - Deleting an account with PDFs enqueues one `document.delete_object` job per PDF of that student, in the transaction that deletes the rows (AC 17)
Proof: `go -C api test ./internal/adapters/in/http -run 'TestAccountDeletionEnqueuesObjectRemovals/with_documents' -count=1`

**C27** - Deleting an account with no PDF enqueues no job (AC 18)
Proof: `go -C api test ./internal/adapters/in/http -run 'TestAccountDeletionEnqueuesObjectRemovals/no_documents' -count=1`

**C28** - In DEV, deleting an account that holds two PDFs leaves neither object in the bucket (backlog "Pronto quando" 3)
Proof: `tests/dev/dev_env_test.sh account_deletion_removes_objects`

## Coverage

| Set (size) | Member -> proof | Unproven |
| --- | --- | --- |
| `DELETE /api/documents/{document_id}` statuses (4) | 204 C2 · 400 C7 · 401 C1 · 404 C5 and C6 | - |
| document status at the moment of the delete (3) | `processing` C9 · `ready` C9 · `rejected` C9, table-driven over all 3 | - |
| what the delete must leave behind (3) | no `documents` row C2 · no `pages` row C2 · exactly one job C3 | - |
| the job's outcomes (3) | the object is removed C11 · the object was already gone C12 · the storage refuses C13 | - |
| `ObjectStore.Delete` against the real storage (2) | the key exists C14 · the key does not C14 | - |
| what the design draws for "Fechar" (3) | the borderless accent variant C30 · the ✕ glyph C30 · the label still reading Fechar C30 | - |
| row actions per state of `PdfRow` (4) | `ready` carries the `⋯` C19 · `rejected` carries "Fechar" C19 · `uploading` carries neither C19 · `processing` carries neither C19 | - |
| T-06 after a delete (4) | the row leaves and the count drops C17 · the delete failed C18 · it was the last PDF C21 · the row was on a page scrolled to C22 | - |
| `remove` decisions, at its own layer (3) | the row is on the first page C22 · on a page it appended C22 · no row matches C22 | - |
| what the row count of the delete decides (3) | a row was there C6 and C8 · it was already gone C6 · an id nobody has C6 | - |
| M-03 states (4) | asking C16 · deleting C29 · failed C18 · succeeded C17 | - |
| the two ways a student deletes (2) | `⋯` then M-03 confirmed C16 and C17 · "Fechar" with no confirmation C20 | - |
| account deletion object removals (2) | the student has PDFs C26 · the student has none C27 | - |
| startup config: the new job kind (2 assemblies) | the River config the worker executable and the tests both build C15 · the DEV worker process serving the `documents` queue C15 | - |

- Claims naming a status code, a route or a response shape: C1, C2, C5, C6, C7, C8, C10 - each has a proof that crosses the HTTP boundary against the contract
- Claims about what the storage holds: C11, C12, C13, C14, C23, C24, C28 - each has a proof against the real object storage (ADR-0017)
- No other check claims more than the single case its proof exercises

## Test policy

ADR-0017 answers which level proves this code - pure rules as unit tests, anything touching
PostgreSQL, the storage, the queue or HTTP as integration tests against real services. It does
not answer how much of a decision table's input space a proof must assert, which is what these
rows add. They are the same four rows items 0011 and 0012 built under.

| Code | Required proofs | Coverage expectation |
| --- | --- | --- |
| Decides, reached across a boundary | one at the boundary **and** one at its own layer | the contract at the boundary; one asserted case per row of the decision table at its own layer |
| Decides, not reached across a boundary | one at its own layer | one asserted case per row of the decision table |
| Entry point that decides nothing | one at the boundary | accepted input, each rejected input, each error path |
| Instrumentation, pass-throughs | none of its own | covered by its consumer's proof |

Evidence:

- `internal/app/document`'s delete: one row removed means the enqueue, none means `ErrNotFound` - 2 rows, reached across the HTTP boundary -> decides, proven at the boundary (C2, C5, C6) **and** at its own layer, where the service itself is called (C2, C5 and C6 each carry a `TestDeleteDocumentService` proof). Round 1 found this row unmet, and round 2 found the `ErrNotFound` row unreachable in every proof: the service read the owner before deleting, and that read answered first in every case a test could produce. The read is gone - the statement is scoped to the owner - so the branch is now the only decision and every not-found case exercises it
- `internal/adapters/out/postgres/documents.go`: `Delete` is one statement scoped to the owner, and the row count it reports is what decides a `204` from a `404` - 2 rows -> decides, proven at its own layer over all four ways there is no row (another student's, nobody's, already deleted, lost the race) in C6 and C8. A mutation that always reported a deletion survived round 1 because only the boundary tests covered it
- `internal/app/account`'s deletion: it reads the student's PDFs and enqueues one removal each, in the transaction that deletes the rows - 2 rows, zero PDFs and some -> decides, proven at the boundary (C26, C27), which is the only place the account deletion can be driven from
- `internal/adapters/out/s3`: `Delete` forwards one call and maps nothing - the storage itself answers success for a key that is not there -> instrumentation, and what door 3 relies on is asserted against the real storage anyway (C14). Round 1 found the mapping branch this line used to describe unreachable, and it was removed rather than proven
- `internal/adapters/in/jobs`'s delete worker: forwards the id to the store and lets the error through -> instrumentation, covered by C11, C12 and C13
- `web/src/lib/components/paginated-list.svelte`: `remove` decides over 3 rows - the row is on the first page, on a page the list appended, or on none of them - and is not reached across a boundary, so it owes a proof at its own layer with one case per row (C22). Item 0012's verification found exactly this file classified nowhere, and a mutation of its sibling `replace` survived the whole suite
- `web/src/lib/components/pdf-row.svelte`: which actions each of its four states carries is a mapping table with 4 rows -> decides, proven at its own layer (C19), and what each action is drawn as is proven there too (C30). Round 3 of the verification opened the component of the design and found "Fechar" drawn with the bordered neutral variant and no ✕: the arrangement expectation compares `textContent` and the variant class, so it could see neither the missing glyph nor the wrong variant, which is lesson L-001 happening to this item
- T-06's delete handling: the `⋯` asks and "Fechar" does not, the API answers or fails, the list empties or not - 3 rows -> decides, proven at the screen's layer, which is where the repo proves T-06 (C16 to C21)
- M-03: a dialog whose buttons call what the screen handed it, with no rule of its own -> entry point that decides nothing, proven at the screen's layer (C16, C18)
- closest analogue in the repo: `internal/app/document`'s refusal dispatch and `PaginatedList.replace`, both of which ended up needing their own layer after a verification found the end-to-end path standing in for them

Cost: 8 proofs at their own layer (C2, C4, C5, C6, C8, C14, C19, C22) across 6 files, on top of the boundary
proofs. Without these rows, the storage's not-found mapping and the list's removal are proven
only by the path that happens to traverse them, which is how item 0012's surviving mutant lived.

## Swept

- validation: C7 for an id that is not a UUID; there is no body to validate
- failure modes: C4 for the transaction, C13 for the storage, C18 for the screen
- idempotency: C6 for a second delete of the same PDF, C12 for a job that runs twice
- authorization: C5, over the existing `authenticate` middleware of item 0006
- concurrency: C8 for two deletes at once; a delete during the processing of that same PDF is existing - the worker's terminal transaction already checks the row exists (item 0011, C21)
- data lifecycle: C23 and C28 for RNF-23 - rows at once, object right after. An object whose job was discarded after every retry is n/a here: item 0015 owns the periodic cleanup, which ADR-0007 accepts
- dependency failure: C13 and C24 when the storage is unreachable
- state transitions: C9 over the three states a PDF can be deleted from
- observability: existing - the traced middleware of the jobs adapter spans and logs every job by kind, and the access log covers the route (ADR-0015); this item adds no metric

## Handoff

Arithmetic, from `wc -c` of the files each slice touches, divided by four:

- S1 = 48k (190 KB: `openapi.yaml`, the http adapter's documents and accounts handlers with the
  two test files whose harness every new test reuses, the document service, the ports, the
  postgres adapter and its document queries, the jobs adapter and its test, the s3 adapter, plus
  65 KB of web sources - T-06 and its test, `PaginatedList`, `PdfRow`, the two modal precedents)
- S2 adds the account deletion path and its cascade test at 63k total
- 63k is under the 150k budget - one builder, no cut
- Mechanism: one builder
