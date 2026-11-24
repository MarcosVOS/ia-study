# 0014 Delete a subject checks

Profile: ui
Plan: `.specs/features/delete-subject/plan.md`

24 checks in 2 slices · 0 one-way doors · 1 open, of which 0 block

AC 10 and C16 were corrected before the code that closes them: both said the subject was
read again when the `⋯` menu opened, which contradicts the binding `docs/wireframes.md`
("M-02 ... Busca as contagens ao abrir") and would have read the subject to rename it too.
The read moved to AC 11 and C17, where the wireframe puts it.

The open question is the plan's: the Figma MCP refused every call today, so no frame of this
item was opened in this session. C23 claims what the one frame I could read decides - the
title row's `⋯` as frame `9:334` draws it, from the PNG recorded in
`.specs/features/events-channel/verification.md:27` - and the Figma file draws no open menu
and no modal at all (item 0013 established that from the page structure). The comparison of
M-02 and of the open menu against a frame is therefore not the Verifier's step 1 for a
drawing that does not exist; what step 1 owes is the `⋯` of C23 and the T-06 title row
around it.

## Checks

Grouped by the plan's slices; numbering runs across the whole feature.

### S1 - the subject and everything under it goes · 13 files · 187 KB · ~47k

**C1** - `openapi.yaml` declares `deleteSubject` at `/subjects/{subject_id}` answering exactly `204`, `400`, `401` and `404`, with no request body and without overriding the global session security (Surface)
Proof: `go -C api test ./internal/adapters/in/http -run 'TestContractDeleteSubject' -count=1`
Proof: `go -C api test ./internal/adapters/in/http -run 'TestPublicOperations' -count=1`
Proof: `go -C api test ./internal/adapters/in/http -run 'TestContractSecurity' -count=1`

**C2** - Deleting a subject of the student answers `204` with no body, and that `subjects` row, every `documents` row under it and every `pages` row under those are gone (AC 1)
Proof: `go -C api test ./internal/adapters/in/http -run 'TestDeleteSubject/deleted' -count=1`
Proof: `go -C api test ./internal/app/subject -run 'TestDelete/deletes' -count=1`

**C3** - The same transaction leaves exactly one `document.delete_object` job in the `documents` queue per PDF the subject held, each carrying that PDF's id (AC 2)
Proof: `go -C api test ./internal/adapters/in/http -run 'TestDeleteSubject/enqueues_one_removal_per_document' -count=1`

**C4** - The delete reaches only that subject: another subject of the same student keeps its rows, its PDFs and its pages, and no job is enqueued for them (AC 2, RF-39)
Proof: `go -C api test ./internal/adapters/in/http -run 'TestDeleteSubject/leaves_the_other_subject' -count=1`

**C5** - Deleting a subject that holds no PDF answers `204` and leaves no job in the queue (AC 3)
Proof: `go -C api test ./internal/adapters/in/http -run 'TestDeleteSubject/no_documents' -count=1`

**C6** - The rows and the jobs are one transaction: a transaction that deletes the subject, enqueues the removals and then fails leaves every row in place and no job behind (AC 4)
Proof: `go -C api test ./internal/adapters/out/postgres -run 'TestSubjectDeleteAndJobsAreOneTransaction' -count=1`

**C7** - A `subject_id` of another student answers `404 not_found`, with the same body as an id that never existed, and leaves its rows, its PDFs and the queue untouched (AC 5, RNF-18)
Proof: `go -C api test ./internal/adapters/in/http -run 'TestDeleteSubject/other_student' -count=1`
Proof: `go -C api test ./internal/adapters/in/http -run 'TestContractIsolation' -count=1`
Proof: `go -C api test ./internal/app/subject -run 'TestDelete/another_student' -count=1`

**C8** - A `subject_id` that was already deleted answers `404 not_found` and enqueues nothing (AC 6)
Proof: `go -C api test ./internal/adapters/in/http -run 'TestDeleteSubject/already_deleted' -count=1`
Proof: `go -C api test ./internal/app/subject -run 'TestDelete/already_deleted' -count=1`
Proof: `go -C api test ./internal/adapters/out/postgres -run 'TestSubjectDeleteReportsWhetherARowWentAway' -count=1`

**C9** - A `subject_id` that is not a UUID answers `400 malformed_request` (validation)
Proof: `go -C api test ./internal/adapters/in/http -run 'TestDeleteSubject/malformed_id' -count=1`

**C10** - Two deletes of the same subject at the same time answer `204` once and `404` once, and leave one set of jobs: the delete is one statement scoped to the owner, so what tells them apart is the row one of them removed (concurrency)
Proof: `go -C api test ./internal/adapters/in/http -run 'TestDeleteSubject/race' -count=1`
Proof: `go -C api test ./internal/adapters/out/postgres -run 'TestSubjectDeleteUnderInterleavedTransactions' -count=1`

**C11** - A subject holding a `processing`, a `ready` and a `rejected` PDF is deleted with all three rows gone and one job for each (state coverage)
Proof: `go -C api test ./internal/adapters/in/http -run 'TestDeleteSubject/every_document_status' -count=1`

**C12** - Deleting a subject frees its name: creating a subject with the same name answers `201` (AC 8, invariant 3)
Proof: `go -C api test ./internal/adapters/in/http -run 'TestDeleteSubject/frees_the_name' -count=1`

**C13** - An upload whose subject was deleted after the upload's ownership read answers `404 not_found` and writes no `documents` row (AC 9, concurrency)
Proof: `go -C api test ./internal/adapters/in/http -run 'TestDeleteSubject/upload_racing_the_delete' -count=1`

**C14** - `Constraints` maps `documents_subject_id_fkey` to `subject.ErrNotFound`, and the database raises exactly that constraint name when a PDF is inserted under a subject that is gone (AC 9, ADR-0021 rule 4)
Proof: `go -C api test ./internal/adapters/out/postgres -run 'TestConstraints/documents_subject_id_fkey' -count=1`

**C15** - In DEV, deleting a subject that holds two PDFs takes both rows and both objects away, and the storage is left with neither key (AC 7, backlog "Pronto quando" 2)
Proof: `tests/dev/dev_env_test.sh subject_delete_removes_objects`

### S2 - the student reads what goes before confirming · 3 files · 70 KB · ~18k

**C16** - The `⋯` of T-06 offers "Renomear" and "Apagar disciplina", in that order (AC 10)
Proof: `npm --prefix web test -- -t "T-06 offers Apagar disciplina in the menu"`

**C17** - Choosing "Apagar disciplina" opens M-02 quoting that subject's name, saying how many PDFs go, that it cannot be undone and that "Renomear" corrects only the name, with "Cancelar" holding the initial focus and the destructive action to its right, and reads `GET /api/subjects/{subject_id}` again for the count it quotes (AC 11)
Proof: `npm --prefix web test -- -t "T-06 asks before deleting the subject"`

**C18** - The count M-02 quotes follows the subject: several PDFs in the plural, one in the singular, and none with the count clause dropped (AC 11, plan assumption)
Proof: `npm --prefix web test -- -t "M-02 counts what the delete takes"`

**C19** - While the re-read of the subject is in flight M-02 shows the count as a waiting line instead of a number, and a re-read that fails leaves the count the screen already held (AC 12)
Proof: `npm --prefix web test -- -t "M-02 waits for the count"`
Proof: `npm --prefix web test -- -t "T-06 keeps the count when the re-read fails"`

**C20** - M-02 confirmed and answered `204` sends the browser to T-05 and shows "Disciplina apagada" (AC 13)
Proof: `npm --prefix web test -- -t "T-06 lands on T-05 after deleting the subject"`

**C21** - A delete that fails leaves M-02 open with "não foi possível apagar" and a "Tentar de novo" that sends it again, and the browser does not navigate (AC 14)
Proof: `npm --prefix web test -- -t "T-06 reports a subject delete that failed"`

**C22** - While the delete is in flight M-02's destructive button is disabled and marked busy, so a second Enter sends no second delete (AC 16)
Proof: `npm --prefix web test -- -t "T-06 disables the subject delete while it is in flight"`

**C23** - The `⋯` of T-06's title row is drawn as frame `9:334` draws it: the surface fill and the inset border of `button-secondary`, with no `button-ghost` on it (AC 15, Figma `9:334`)
Proof: `npm --prefix web test -- -t "T-06 draws the subject menu button as the design draws it"`

**C24** - In DEV, the browser walks the `⋯` into M-02, confirms, and lands on T-05 without that subject, and the screenshot of M-02 is written for the comparison with the design (AC 10, AC 11, AC 13, backlog "Pronto quando" 1)
Proof: `tests/dev/dev_env_test.sh web_subject_removal_screens`

## Coverage

| Set (size) | Member -> proof | Unproven |
| --- | --- | --- |
| `DELETE /api/subjects/{subject_id}` statuses (4) | 204 C2 · 400 C9 · 401 C1 · 404 C7 and C8 | - |
| what the delete must leave behind (4) | no `subjects` row C2 · no `documents` row C2 · no `pages` row C2 · one job per PDF C3 | - |
| ways there is no row to delete (4) | another student's C7 · nobody's C8 · already deleted C8 · lost the race C10 | - |
| document status when its subject goes (3) | `processing` C11 · `ready` C11 · `rejected` C11, table-driven over all 3 | - |
| how many PDFs the subject held (3) | several C3 · none C5 · another subject's, untouched C4 | - |
| `Constraints` entries this item adds (1) | `documents_subject_id_fkey` C14 | - |
| the upload racing the delete (2) | the API's answer C13 · the constraint name the database raises C14 | - |
| M-02 states (5) | counting C19 · asking C17 · deleting C22 · failed C21 · succeeded C20 | - |
| the count M-02 quotes (3) | several PDFs C18 · one PDF C18 · no PDF C18, table-driven over all 3 | - |
| T-06 `⋯` menu items (2) | "Renomear" C16 · "Apagar disciplina" C16 | - |
| when M-02's count is read (1) | on M-02 opening C17 | - |

- Claims naming a status code, a route or a response shape: C1, C2, C5, C7, C8, C9, C10, C12, C13 - each has a proof that crosses the HTTP boundary against the contract
- Claims about what the storage holds: C15 - proven against the real object storage in DEV (ADR-0017)
- Startup configuration gains no member: the `document.delete_object` kind and the `documents` queue were registered by item 0013 and are proven there (its C15); this item only enqueues more of them
- No other check claims more than the single case its proof exercises

## Test policy

ADR-0017 answers which level proves this code - pure rules as unit tests, anything touching
PostgreSQL, the storage, the queue or HTTP as integration tests against real services. It does
not answer how much of a decision table's input space a proof must assert, which is what these
rows add. They are the same four rows items 0011, 0012 and 0013 built under.

| Code | Required proofs | Coverage expectation |
| --- | --- | --- |
| Decides, reached across a boundary | one at the boundary **and** one at its own layer | the contract at the boundary; one asserted case per row of the decision table at its own layer |
| Decides, not reached across a boundary | one at its own layer | one asserted case per row of the decision table |
| Entry point that decides nothing | one at the boundary | accepted input, each rejected input, each error path |
| Instrumentation, pass-throughs | none of its own | covered by its consumer's proof |

Evidence:

- `internal/app/subject`'s `Delete`: one row removed means the enqueues, none means `ErrNotFound` - 2 rows, reached across the HTTP boundary -> decides, proven at the boundary (C2, C7, C8) **and** at its own layer, where the service itself is called (C2, C7 and C8 each carry a `TestDelete` proof). The same shape item 0013's verification had to repair twice: the delete is scoped to the owner with no read in front of it, so the not-found branch is the only decision and every not-found case exercises it
- `internal/adapters/out/postgres/subjects.go`: `Delete` is one statement scoped to the owner, and the row count it reports is what decides a `204` from a `404` - 2 rows -> decides, proven at its own layer over the ways there is no row (C8, C10). The sibling `DeleteUserDocument` of item 0013 needed exactly this after a mutation that always reported a deletion survived round 1
- `internal/adapters/out/postgres/unit_of_work.go`: `Constraints` is a mapping table, 4 rows with the one this item adds -> decides, and its key is a name only the database knows, so the new row is proven at its own layer against the real database (C14) and at the boundary (C13). The two rows item 0009 added carry the same `TestConstraints` subtest each
- `internal/adapters/out/postgres/documents.go`'s `IDsOfSubject`: one statement, no conditional -> instrumentation; what it must not do - reach another subject's PDFs - is asserted by its consumer (C4)
- `web/src/routes/(app)/disciplinas/[subject_id]/+page.svelte`'s subject deletion: the delete answered, the delete failed, and the re-read failed - 3 rows -> decides, proven at the screen's layer, which is where the repo proves T-06 (C19, C20, C21)
- `web/src/lib/components/delete-subject-modal.svelte`: the sentence it writes is a mapping over the PDF count - several, one, none - 3 rows -> decides, proven at its own layer (C18). Its buttons call what the screen handed it, with no rule of their own -> entry point that decides nothing, proven at the screen's layer (C17, C21, C22)
- closest analogue in the repo: `internal/app/document`'s delete and M-03 of item 0013, both the same shape, both proven at their own layer after a verification found an end-to-end path standing in for them

Cost: 7 proofs at their own layer (C2, C6, C7, C8, C10, C14, C18) across 5 files, on top of the
boundary proofs. Without these rows, the row count that decides the status and the sentence M-02
writes are proven only by the path that happens to traverse them, which is how item 0012's
surviving mutant lived.

## Swept

- validation: C9 for an id that is not a UUID; the route has no body to validate
- failure modes: C6 for the transaction, C21 for the screen, C19 for the count's read
- idempotency: C8 for a second delete of the same subject; the job that runs twice is existing - item 0013's C12 proves an absent object is a success
- authorization: C7, over the existing `authenticate` middleware of item 0006 and the owner-scoped statement
- concurrency: C10 for two deletes at once, C13 and C14 for an upload racing the delete
- data lifecycle: C15 for RNF-23 - the rows at once, the objects right after. An object whose job was discarded after every retry is n/a here: item 0015 owns the periodic cleanup, which ADR-0007 accepts
- dependency failure: existing - the storage refusing the removal is item 0013's C13 and C24, and this item enqueues that same kind
- state transitions: C11 over the three statuses a PDF can hold when its subject goes; a subject itself has no state to transition
- observability: existing - the access log covers the route and the jobs adapter spans and logs every job by kind (ADR-0015); this item adds no metric

## Handoff

Arithmetic, from `wc -c` of the files each slice touches, divided by four:

- S1 = 47k (187 KB: `openapi.yaml`, the http adapter's subjects handler and its test file whose
  harness every new test reuses, the subject service and its test, the ports, the postgres
  subjects and documents adapters with their queries and tests, the unit of work's constraints,
  plus the DEV harness)
- S2 adds T-06, its test file and the new modal at 65k total
- 65k is under the 150k budget - one builder, no cut
- Mechanism: one builder
