# 0011 Documents checks

Profile: standard
Plan: `.specs/features/documents/plan.md`

51 checks in 4 slices · 6 one-way doors · 0 open, of which 0 block

Round 2 of the verification added C47 to C51: the five gaps the Verifier found had no
proof, and each one's claim was already named in the plan or in a Swept row.

## Checks

Grouped by the plan's slices; numbering runs across the whole feature.

### S1 - an upload is accepted or refused on the spot · 19 files · 126 KB · ~32k

**C46** - `openapi.yaml` declares `listDocuments`, `createDocument` and `getDocument` with exactly the statuses of the plan's `Surface`, the upload as `multipart/form-data` with a required binary `file`, `Document` requiring all six of its fields, and none of the three overriding the global security (Surface, door 2)
Proof: `go -C api test ./internal/adapters/in/http -run 'TestContractDocuments' -count=1`
Proof: `go -C api test ./internal/adapters/in/http -run 'TestContractSecurity' -count=1`

**C1** - A PDF of at most 20 MB answers `201` with `status: processing`, a null `page_count` and `name` equal to the uploaded filename (AC 1)
Proof: `go -C api test ./internal/adapters/in/http -run 'TestCreateDocument/accepted' -count=1`

**C2** - The object exists under `documents/<document_id>.pdf` before the row, and the row and its `document.process` job are inserted in one transaction: a failure after the object leaves the object with no row and no job (AC 2)
Proof: `go -C api test ./internal/app/document -run 'TestUploadWritesObjectBeforeRow' -count=1`
Proof: `go -C api test ./internal/app/document -run 'TestUploadRowAndJobAreOneTransaction' -count=1`

**C3** - A file whose content is not a PDF answers `415 not_a_pdf`, and the bucket and both tables are untouched (AC 3)
Proof: `go -C api test ./internal/adapters/in/http -run 'TestCreateDocument/not_a_pdf' -count=1`

**C4** - A file over 20 MB answers `413 file_too_large`, and the bucket and both tables are untouched (AC 4)
Proof: `go -C api test ./internal/adapters/in/http -run 'TestCreateDocument/file_too_large' -count=1`

**C5** - A filename matching a `processing` or `ready` PDF of the subject, ignoring case and accents, answers `409 document_name_taken`, and the bucket and both tables are untouched (AC 5)
Proof: `go -C api test ./internal/adapters/in/http -run 'TestCreateDocument/name_taken' -count=1`

**C6** - A filename matching only a `rejected` PDF of the subject answers `201` (invariant 4)
Proof: `go -C api test ./internal/adapters/in/http -run 'TestCreateDocument/rejected_name_is_free' -count=1`

**C7** - A request body that ends before the file part is complete leaves no object and no row (AC 6)
Proof: `go -C api test ./internal/adapters/in/http -run 'TestCreateDocument/body_cut_short' -count=1`

**C8** - A `subject_id` of another student answers `404 not_found` on the upload and on the collection, with the same body as an id that never existed (AC 7)
Proof: `go -C api test ./internal/adapters/in/http -run 'TestCreateDocument/other_student' -count=1`
Proof: `go -C api test ./internal/adapters/in/http -run 'TestListDocuments/other_student' -count=1`

**C9** - Two uploads of the same filename into the same subject at the same time answer `201` once and `409 document_name_taken` once (AC 8)
Proof: `go -C api test ./internal/adapters/out/postgres -run 'TestDocumentNameRace' -count=1`

**C10** - The migration creates the partial unique index over `(subject_id, name_key)` for `processing` and `ready` only, the five-value check on the refusal reason, and the equivalence between `rejected` and a non-null reason (door 1, door 2)
Proof: `go -C api test ./migrations -run 'TestDocumentsMigrationConstraints' -count=1`
Proof: `go -C api test ./migrations -run 'TestDocumentsMigrationDown' -count=1`

**C47** - The migration pairs each status with the field only it fills: `ready` with a page count of 1 to 300 and nothing else, `rejected` with one of the five reasons and nothing else (door 6)
Proof: `go -C api test ./migrations -run 'TestDocumentsMigrationConstraints' -count=1`

### S2 - processing takes a PDF to ready or rejected · 9 files · 118 KB · ~30k

**C11** - A 15-page PDF whose pages carry text becomes `ready` with `page_count` 15 and exactly 15 `pages` rows numbered 1 to 15, written in one transaction (AC 9)
Proof: `go -C api test ./internal/adapters/in/jobs -run 'TestProcessDocument/ready' -count=1`

**C12** - A 15-page PDF yields 15 page texts and not 16: the form feed after the last page creates no row (AC 9)
Proof: `go -C api test ./internal/adapters/out/pdftotext -run 'TestExtractSplitsPages' -count=1`

**C13** - A PDF whose 15 pages are all image becomes `rejected` with `scanned` and inserts no `pages` row (AC 10)
Proof: `go -C api test ./internal/adapters/in/jobs -run 'TestProcessDocument/scanned' -count=1`

**C14** - A 15-page PDF with 5 image-only pages becomes `ready`, because 10 of 15 pages are significant (AC 10)
Proof: `go -C api test ./internal/domain/document -run 'TestScannedRule/mixed_is_accepted' -count=1`

**C15** - A page of 49 non-space characters is not significant and one of 50 is, and a document with exactly half its pages significant is accepted (AC 10)
Proof: `go -C api test ./internal/domain/document -run 'TestScannedRule' -count=1`

**C16** - A 301-page PDF becomes `rejected` with `too_many_pages` and runs no extraction; a 300-page one is extracted (AC 11)
Proof: `go -C api test ./internal/adapters/in/jobs -run 'TestProcessDocument/too_many_pages' -count=1`
Proof: `go -C api test ./internal/adapters/in/jobs -run 'TestProcessDocument/at_the_page_limit' -count=1`

**C17** - A PDF with an open password becomes `rejected` with `password_protected` (AC 12)
Proof: `go -C api test ./internal/adapters/in/jobs -run 'TestProcessDocument/password_protected' -count=1`

**C18** - A truncated PDF becomes `rejected` with `corrupted` (AC 13)
Proof: `go -C api test ./internal/adapters/in/jobs -run 'TestProcessDocument/corrupted' -count=1`

**C19** - A job whose third attempt fails for a reason that is not the PDF sets the document to `rejected` with `processing_failed`; the first and second failures leave it `processing` (AC 14)
Proof: `go -C api test ./internal/adapters/in/jobs -run 'TestProcessDocument/processing_failed_on_last_attempt' -count=1`

**C20** - An extraction still running after 30 seconds is killed and the attempt fails (AC 15)
Proof: `go -C api test ./internal/adapters/out/pdftotext -run 'TestExtractTimeout' -count=1`

**C21** - A job whose document no longer exists finishes without writing a row (AC 16)
Proof: `go -C api test ./internal/adapters/in/jobs -run 'TestProcessDocument/document_gone' -count=1`

**C22** - Reaching `ready` and reaching `rejected` each record one observation in `document.processing.duration`, in seconds, with the reached status as an attribute (AC 17, door 5)
Proof: `go -C api test ./internal/adapters/in/jobs -run 'TestProcessDocumentRecordsDuration' -count=1`

**C23** - Running the job twice for the same document leaves exactly `page_count` pages
Proof: `go -C api test ./internal/adapters/in/jobs -run 'TestProcessDocument/rerun_is_idempotent' -count=1`

**C48** - Every row of the refusal dispatch has an asserted case at its own layer: no page at all and fewer texts than pages are `corrupted`, over 300 pages is `too_many_pages` without the text being extracted, pages with text are `ready`, and an extraction that keeps failing on the last attempt is `processing_failed` (Test policy: the dispatch decides)
Proof: `go -C api test ./internal/app/document -run 'TestProcessRefusalDispatch' -count=1`

**C49** - A storage that refuses the object leaves no `documents` row and no job, because the object is written first (ADR-0007)
Proof: `go -C api test ./internal/adapters/in/http -run 'TestCreateDocument/storage_unreachable' -count=1`

**C50** - The extraction's timeout is 30 seconds (ADR-0023)
Proof: `go -C api test ./internal/adapters/out/pdftotext -run 'TestExtractTimeout' -count=1`

**C24** - In DEV, a 300-page PDF of at most 20 MB is `ready` within 10 seconds of the upload's answer (AC 18, RNF-05)
Proof: `tests/dev/dev_env_test.sh document_ready_under_10s`

**C25** - The `documents` queue is served in both assemblies: `WORKER_QUEUES` in `.env.example` carries it, and the worker's River config registers `document.process` (door 4)
Proof: `go -C api test ./internal/adapters/in/jobs -run 'TestConfigRegistersDocumentWorker' -count=1`
Proof: `tests/dev/dev_env_test.sh worker_serves_documents_queue`

### S3 - the API lists, searches and reads a PDF · 12 files · 94 KB · ~24k

**C26** - The collection answers `200` with documents in every status, ordered by name ignoring case and accents with the id as the tie-breaker, and `next_cursor` only when a further page exists (AC 19)
Proof: `go -C api test ./internal/adapters/in/http -run 'TestListDocuments/order_and_pagination' -count=1`

**C27** - `q` returns only the documents whose name contains every term, ignoring case and accents, in any order of the terms (AC 20)
Proof: `go -C api test ./internal/adapters/in/http -run 'TestListDocuments/search' -count=1`

**C28** - A `cursor` this route did not issue answers `400 invalid_cursor` (AC 21)
Proof: `go -C api test ./internal/adapters/in/http -run 'TestListDocuments/invalid_cursor' -count=1`

**C29** - Reading one document by id answers `200` with its fields (AC 22)
Proof: `go -C api test ./internal/adapters/in/http -run 'TestGetDocument/found' -count=1`

**C30** - Every contract route taking an id answers `404` for another student's row, the three new routes included, and the contract-driven list is what enumerates them (AC 7, AC 22, RNF-18)
Proof: `go -C api test ./internal/adapters/in/http -run 'TestContractIsolation' -count=1`

**C31** - A subject answers `document_count` counting its documents in every status (AC 23)
Proof: `go -C api test ./internal/adapters/in/http -run 'TestGetSubject/document_count' -count=1`

**C32** - The subject list answers `ready_document_count` counting only the `ready` ones (AC 24)
Proof: `go -C api test ./internal/adapters/in/http -run 'TestListSubjects/ready_document_count' -count=1`

**C33** - Deleting the account removes the student's `documents` and `pages` rows, and the row-count assertion fails if a new table of the student is left out
Proof: `go -C api test ./internal/adapters/in/http -run 'TestAccountDeletionLeavesNoRow' -count=1`

**C51** - Each of the five reasons of RF-14 reads on T-06 as the sentence of `docs/wireframes.md`, and not as the code of the API (ADR-0013)
Proof: `npm --prefix web test -- -t "T-06 names every refusal reason"`

**C45** - Adding `ready_document_count` keeps the subject list answering exactly `items` and `next_cursor`, with an item's key set extended to exactly `id`, `name` and `ready_document_count`, and keeps `400 invalid_cursor` on a foreign cursor (AC 24)
Proof: `go -C api test ./internal/adapters/in/http -run 'TestListSubjects/ordered' -count=1`
Proof: `go -C api test ./internal/adapters/in/http -run 'TestListSubjects/invalid_cursor' -count=1`

**C34** - The collection's query uses the `(subject_id, name_key, id)` index instead of a sequential scan
Proof: `go -C api test ./internal/adapters/out/postgres -run 'TestDocumentListUsesIndex' -count=1`

### S4 - T-06 shows and sends the PDFs · 11 files · 69 KB · ~18k

**C35** - A row shows the page count while `ready`, "processando..." while `processing`, and the reason while `rejected` (AC 25)
Proof: `npm --prefix web test -- -t "T-06 shows each PDF by status"`

**C36** - A subject with no document shows the "Envie o primeiro PDF da disciplina" area with "Escolher PDFs" and no search field (AC 26)
Proof: `npm --prefix web test -- -t "T-06 invites the first PDF"`

**C37** - While the document list is loading the screen shows waiting lines in place of it (AC 27)
Proof: `npm --prefix web test -- -t "T-06 shows waiting lines while the PDFs load"`

**C38** - A failed list request shows "não foi possível carregar" and a "Tentar de novo" that repeats it (AC 28)
Proof: `npm --prefix web test -- -t "T-06 offers a retry when the PDFs fail to load"`

**C39** - Each picked file gets its own progress line, replaced by that document's `processing` row when the upload answers `201` (AC 29)
Proof: `npm --prefix web test -- -t "T-06 shows one progress line per file"`

**C40** - An upload answering `415`, `413` or `409` removes that file's line and shows the message of that status (AC 30)
Proof: `npm --prefix web test -- -t "T-06 reports why an upload was refused"`

**C41** - An upload that fails before any answer removes the line and shows "o envio falhou, tente de novo" (AC 31)
Proof: `npm --prefix web test -- -t "T-06 reports an interrupted upload"`

**C42** - A search matching no document shows "Nada encontrado para" with the term and a "Limpar busca" that clears it (AC 32)
Proof: `npm --prefix web test -- -t "T-06 reports an empty search"`

**C43** - Rejected documents among the loaded pages are shown above the alphabetical list (AC 33)
Proof: `npm --prefix web test -- -t "T-06 lifts the rejected PDFs"`

**C44** - Picking six files keeps at most three uploads in flight and starts the fourth when one finishes (plan assumption)
Proof: `npm --prefix web test -- -t "T-06 uploads at most three files at a time"`

## Coverage

| Set (size) | Member -> proof | Unproven |
| --- | --- | --- |
| `POST /api/subjects/{subject_id}/documents` statuses (5) | 201 C1 · 404 C8 · 409 C5 · 413 C4 · 415 C3 | - |
| `GET /api/subjects/{subject_id}/documents` statuses (3) | 200 C26 · 400 C28 · 404 C8 | - |
| `GET /api/documents/{document_id}` statuses (2) | 200 C29 · 404 C30 | - |
| `GET /api/subjects/{subject_id}` statuses (2) | 200 C31 · 404 C30 | - |
| `GET /api/subjects` statuses (2) | 200 C32 · 400 C45 | - |
| `rejection_reason` values (5) | `scanned` C13 · `corrupted` C18 · `password_protected` C17 · `too_many_pages` C16 · `processing_failed` C19 | - |
| refusal messages on T-06 (5) | C51, table-driven over all 5 | - |
| refusal dispatch rows at its own layer (5) | C48, table-driven over all 5 | - |
| status-to-field equivalences (2) | `ready` to `page_count` C47 · `rejected` to `rejection_reason` C47 | - |
| scanned rule edges (4) | 0 of 15 significant C13 · 10 of 15 C14 · exactly half C15 · 49 against 50 characters C15 | - |
| page-count bound of RNF-07 (2 edges) | 300 C16 · 301 C16 | - |
| document status transitions (3) | `processing` to `ready` C11 · `processing` to `rejected` C13 · `processing` to nothing, the row is gone C21 | - |
| upload refusals (4) | not a PDF C3 · over 20 MB C4 · name taken C5 · body cut short C7 | - |
| search term shapes (3) | C27, table-driven over all 3: one term, two terms in either order, accents and case | - |
| T-06 states (5) | empty C36 · loading C37 · error C38 · list with the three statuses C35 · search with no result C42 | - |
| upload refusal on the screen (3) | C40, table-driven over all 3: 415, 413, 409 | - |
| pages numbering edges (2) | first page is number 1 C11 · the trailing form feed creates no page C12 | - |
| startup config: the `documents` queue (2 assemblies) | worker executable and `.env.example` C25 · the in-process worker of the integration tests C11 | - |

- Claims naming a status code, a route or a response shape: C1, C3, C4, C5, C6, C7, C8, C26, C27, C28, C29, C30, C31, C32, C45 - each has a proof that goes through the HTTP boundary against the contract
- Claims about the stored shape: C9, C10, C33, C34 - each has a proof against a real PostgreSQL (ADR-0017)
- No other check claims more than the single case its proof exercises

## Test policy

ADR-0017 answers which level proves this code - pure rules as unit tests, anything touching
PostgreSQL, the storage, the queue or HTTP as integration tests against real services. It does
not answer how much of a decision table's input space a proof must assert, which is what these
rows add.

| Code | Required proofs | Coverage expectation |
| --- | --- | --- |
| Decides, reached across a boundary | one at the boundary **and** one at its own layer | the contract at the boundary; one asserted case per row of the decision table at its own layer |
| Decides, not reached across a boundary | one at its own layer | one asserted case per row of the decision table |
| Entry point that decides nothing | one at the boundary | the accepted input, each rejected input, each error path |
| Instrumentation, pass-throughs | none of its own | covered by its consumer's proof |

Evidence:

- `internal/domain/document`: the scanned rule has 2 branch points and 4 interesting edges (none significant, half, over half, the 50-character threshold) -> decides
- `internal/app/document`: the refusal dispatch lives here, not in the jobs adapter that runs it - it decides over 6 outcomes (ready, scanned, too_many_pages, password_protected, corrupted, processing_failed) plus the missing-document guard and the attempt-number guard, 8 branch points -> decides. The worker itself forwards the outcome to the metric -> instrumentation
- `internal/adapters/out/pdftotext`: maps exit status and standard error onto 3 outcomes and splits pages on the form feed, 4 branch points -> decides
- `internal/adapters/in/http/documents.go`: an entry point that rejects 4 inputs and maps 5 statuses, no rule of its own -> entry point that decides nothing
- `internal/adapters/out/postgres/documents.go`: forwards to generated queries with no conditional -> instrumentation, covered by C26, C34 and the migration checks
- closest analogue in the repo: `internal/app/account/password_reset.go` with `internal/adapters/in/jobs/jobs_test.go`, the same shape of a job whose failure becomes a domain state, already proven at both levels

Cost: 7 proofs at their own layer (C12, C14, C15, C19, C20, C23, C48) across 4 files, on top of
the boundary proofs. Without these rows, the scanned rule and the refusal dispatch are proven only by
the end-to-end path that happens to traverse them, and a second branch being wrong cannot fail
those tests.

## Swept

- validation: C3, C4, C5
- failure modes: C19, C20
- idempotency: C23
- authorization: C30, over the existing `authenticate` middleware of item 0006
- concurrency: C9
- data lifecycle: C33; an object orphaned by a database failure is n/a - item 0015 owns the hourly cleanup, which ADR-0007 accepts
- dependency failure: C49 for a storage write that fails before any row, C19 and C48 for a storage read that keeps failing
- state transitions: C11, C13, C21
- observability: C22

## Handoff

Arithmetic, from `wc -c` of the files each slice touches, divided by four:

- S1 = 32k (126 KB of API context: the contract, the http and postgres adapters with the subject
  pattern, the ports, the unit of work, the s3 client, the config, migration `00005` and the three
  test files it copies)
- S2 enters the worker and the extraction at 62k total (`api.gen.go` regenerated and grepped,
  the jobs adapter and its test, the telemetry setup)
- S3 stays inside the same API files at 77k total
- S4 enters the front-end at 95k total (45 KB of web sources plus the 24 KB generated
  `schema.d.ts`)
- 95k is under the 150k budget - one builder, no cut
- Mechanism: one builder
