# Documents verification

**Verdict**: FAIL
**Profile**: standard
**Diff range**: f9912ce..577c409 (`feature/documents`: d6812c5, a708411, e17e332, 214578a, 577c409)
**Round**: 1 - full
**Verifier**: independent sub-agent (author != verifier)

Step 1 (`ui`) does not apply: `plan.md` marks no source as `binding`, so there is nothing to
compare the checks against and no `## Binding sources` section is owed at profile `standard`.
Step 5 (walk the flow with the user) was not run: this session has no user to present the S4
screen flow to; S4 is covered here by its ten screen proofs only.

Proofs were run at `HEAD` (577c409), batched one invocation per Go package, one vitest
invocation for the screen, and the two DEV scripts:

- `go -C api test -v <pkg> -run '<alternation>' -count=1` over 7 packages - 21 tests and 44
  subtests passed, 0 failed (full log: `scratchpad/go_proofs.log`)
- `npm --prefix web test -- -t "T-06" --reporter=verbose` - the 10 named screen tests passed
- `tests/dev/dev_env_test.sh document_ready_under_10s` - `ready in 301 ms`, exit 0
- `tests/dev/dev_env_test.sh worker_serves_documents_queue` - exit 0

## Checks

| Check | Claim | Proof run | Evidence | Result |
| --- | --- | --- | --- | --- |
| C46 | the contract declares the three operations, the multipart file, `Document`'s six required fields, no security override | `-run 'TestContractDocuments'` PASS · `-run 'TestContractSecurity'` PASS | `http/documents_test.go:660` - `if !slices.Equal(got, c.statuses)` over the three routes; `:663` - `op.Security != nil`; `:674` - `Document requires %v, want [created_at id name page_count rejection_reason status]`; `:629` - `multipart/form-data:`, `format: binary`; `http/accounts_test.go:475` - every non-public contract operation answers `401` | PASS (precision gap: the claim says "exactly the statuses of the plan's `Surface`", the assertion pins `201,400,401,403,404,409,413,415` on the POST - three statuses the `Surface` never names) |
| C1 | `201` with `status: processing`, null `page_count`, `name` = the filename | `-run 'TestCreateDocument/accepted'` PASS | `http/documents_test.go:160` - `want processing`; `:166` - `page_count %v and rejection_reason %v ... want both null`; `:163` - `name %q, want the filename trimmed at both ends`; `:121` - body keys exactly the six of `Document` | PASS (precision gap: the check says `name` equals the uploaded filename; the assertion settles the **trimmed** filename - `"  aula-01.pdf  "` -> `"aula-01.pdf"`) |
| C2 | the object under `documents/<id>.pdf` before the row; row and job in one transaction | `-run 'TestUploadWritesObjectBeforeRow'` PASS · `-run 'TestUploadRowAndJobAreOneTransaction'` PASS | `app/document/document_test.go:58` - `store.Get(ctx, appdocument.ObjectKey(doc.ID))` succeeds; literal key at `http/documents_test.go:174` - `want one under documents/<id>.pdf`; `app/document/document_test.go:153` - `%d documents rows after the enqueue failed, want 0`; `:160` - `%d jobs after the enqueue failed, want 0` | PASS |
| C3 | not a PDF -> `415 not_a_pdf`, no object, no row | `-run 'TestCreateDocument/not_a_pdf'` PASS | `http/documents_test.go:190` - `want 415 not_a_pdf`; `:193` - `%d documents rows after a refused upload, want 0`; `:196` - `objects %v after a refused upload, want none` | PASS |
| C4 | over 20 MB -> `413 file_too_large`, no object, no row | `-run 'TestCreateDocument/file_too_large'` PASS | `http/documents_test.go:209` - `want 413 file_too_large`; `:212` - no row · `:215` - no object | PASS |
| C5 | name match ignoring case and accents -> `409 document_name_taken`, nothing written | `-run 'TestCreateDocument/name_taken'` PASS | `http/documents_test.go:230` - `want 409 document_name_taken` for `AULA-01.PDF` after `aula-01.pdf`; `:233` - `want only the first` row · `:236` - only the first upload's object | PASS |
| C6 | the name of a `rejected` PDF is free | `-run 'TestCreateDocument/rejected_name_is_free'` PASS | `http/documents_test.go:255` - `the name of a rejected PDF: status %d` (wants `201`); `:258` - `%d documents rows, want the rejected one and the new one` | PASS |
| C7 | a body cut short leaves no object and no row | `-run 'TestCreateDocument/body_cut_short'` PASS | `http/documents_test.go:271` - `an upload cut in the middle answered 201`; `:274` - `%d documents rows after an upload cut short, want 0 (RF-15)`; `:277` - `objects %v after an upload cut short, want none (RF-15)` | PASS |
| C8 | another student's `subject_id` -> `404 not_found` on upload and collection, same body as an unknown id | `-run 'TestCreateDocument/other_student'` PASS · `-run 'TestListDocuments/other_student'` PASS | `http/documents_test.go:289` - `want 404 not_found`; `:299` - an id nobody has answers `404`; `:527` - the collection answers `404 not_found` | PASS |
| C9 | two uploads of one name -> `201` once, `409` once | `-run 'TestDocumentNameRace'` PASS | `postgres/documents_test.go:69` - `%d refusals as a taken name of 20 inserts, want 19`; `:76` - `%d documents rows, want exactly 1` | PASS |
| C10 | the partial unique index, the five-value reason check, the `rejected`/reason equivalence | `-run 'TestDocumentsMigrationConstraints'` PASS · `-run 'TestDocumentsMigrationDown'` PASS | `migrations/documents_test.go:184` - a second `AULA-01.PDF` while `processing` is refused; `:163` - `documents_rejection_reason` refuses `unreadable`; `:164`/`:165` - `documents_rejection_reason_with_status` both ways; `:111` - after `down` neither table exists | PASS |
| C11 | 15 pages of text -> `ready`, `page_count` = pages, rows numbered from 1 | `-run 'TestProcessDocument/ready'` PASS | `jobs/documents_test.go:143` - `want ready with 3 pages and no reason`; `:146` - `%d pages rows, want 3`; `:163` - `page number %d, want %d` from 1 | PASS (precision gap: the claim's "in one transaction" is not asserted; the proof asserts the end state, and the claim's "15-page" PDF is a 3-page one) |
| C12 | 15 page texts and not 16: the trailing form feed creates no row | `-run 'TestExtractSplitsPages'` PASS | `pdftotext/pdftotext_test.go:54` - `%d pages, want 2`; `:66` - `%d pages of a 15-page scanned PDF, want 15`; `:57` - each page's own text in order | PASS |
| C13 | all-image pages -> `rejected` `scanned`, no `pages` row | `-run 'TestProcessDocument/scanned'` PASS | `jobs/documents_test.go:180` - `want rejected as scanned`; `:183` - `page_count %v on a rejected PDF, want null`; `:186` - `%d pages rows of a scanned PDF, want 0` | PASS |
| C14 | 5 image pages in 15 -> `ready` (10 of 15 significant) | `-run 'TestScannedRule/mixed_is_accepted'` PASS | `domain/document/document_test.go:100` - `IsScanned(pages(10, 5))` is false; `:104` - 37 of 54 accepted | PASS |
| C15 | 49 characters not significant, 50 significant, exactly half accepted | `-run 'TestScannedRule'` PASS | `domain/document/document_test.go:88` - table `{0,false},{49,false},{50,true},{51,true}`; `:110` - `IsScanned(pages(1, 1))` is false; `:113` - 1 of 3 is scanned | PASS |
| C16 | 301 pages -> `too_many_pages` with no extraction; 300 extracted | `-run 'TestProcessDocument/too_many_pages'` PASS · `-run 'TestProcessDocument/at_the_page_limit'` PASS | `jobs/documents_test.go:198` - `want rejected as too_many_pages`; `:201` - `%d pages rows ... its text must not be extracted`; `:213` - `want ready with 300 pages` | PASS |
| C17 | an open password -> `password_protected` | `-run 'TestProcessDocument/password_protected'` PASS (ran, not skipped: `qpdf` present) | `jobs/documents_test.go:225` - `want rejected as password_protected` | PASS |
| C18 | a truncated PDF -> `corrupted` | `-run 'TestProcessDocument/corrupted'` PASS | `jobs/documents_test.go:238` - `want rejected as corrupted` | PASS |
| C19 | third attempt failing for a non-PDF reason -> `processing_failed`; the first two leave it `processing` | `-run 'TestProcessDocument/processing_failed_on_last_attempt'` PASS | `jobs/documents_test.go:285` - `status %q after a failure with attempts left, want processing`; `:303` - `reason %q after the last attempt, want processing_failed` | PASS |
| C20 | an extraction past 30 s is killed and the attempt fails | `-run 'TestExtractTimeout'` PASS | `pdftotext/pdftotext_test.go:118` - `Pages with a 1 ms timeout = %v, want a deadline exceeded`; `:121` - the failure is not the PDF's | PASS (precision gap: the check's 30 s is never asserted - `DefaultTimeout` at `pdftotext/pdftotext.go:21` has no proof; the mechanism is proven with a 1 ms timeout) |
| C21 | a job whose document is gone finishes without writing | `-run 'TestProcessDocument/document_gone'` PASS | `jobs/documents_test.go:247` - `s.waitForDocumentJobs(t, 1)`, which asserts `river_job ... state = 'completed'` at `:439` | PASS (precision gap: "without writing a row" is settled only by the job completing) |
| C22 | one observation in `document.processing.duration`, seconds, status attribute | `-run 'TestProcessDocumentRecordsDuration'` PASS | `jobs/documents_test.go:357` - `observations %v, want one ready and one rejected`; `:353-354` - `unit %q, want s`; `:341` - a float histogram; `:348` - `point.Sum > 0` | PASS |
| C23 | running the job twice leaves exactly `page_count` pages | `-run 'TestProcessDocument/rerun_is_idempotent'` PASS | `jobs/documents_test.go:266` - `%d pages rows after running the job twice, want 4`; `:269` - `page_count` still 4 | PASS |
| C24 | DEV: a 300-page PDF is `ready` within 10 s of the upload's answer | `tests/dev/dev_env_test.sh document_ready_under_10s` exit 0, printed `ready in 301 ms` | `tests/dev/dev_env_test.sh:1228` - `[ "$elapsed" -le 10000 ] \|\| fail`; `:1227` - `[ "$status" = ready ]`; `:1231` - `page_count` is 300 | PASS |
| C25 | the `documents` queue is served in both assemblies | `-run 'TestConfigRegistersDocumentWorker'` PASS · `tests/dev/dev_env_test.sh worker_serves_documents_queue` exit 0 | `jobs/documents_test.go:369` - `queues %v, want the documents queue`; `:389` - `WORKER_QUEUES in .env.example ... want the documents queue in it`; the real worker assembly read directly at `api/cmd/worker/main.go:61-66` (`Queues: cfg.Queues`, `Documents: document.New(...)`), and the DEV proof reads `river_queue` from the started binary (`tests/dev/dev_env_test.sh:1242-1248`) | PASS |
| C26 | `200`, every status, ordered by name without case/accents, id tie-breaker, `next_cursor` only when a page follows | `-run 'TestListDocuments/order_and_pagination'` PASS | `http/documents_test.go:437` - `order %v, want [ácido.pdf Banco.pdf Zebra.pdf]`; `:447` - the three statuses present; `:440` - no cursor on the only page; `:457` - second page and null cursor | PASS (precision gap: the id tie-breaker is not exercised by a tie; it is only in the statement, `postgres/queries/documents.sql:25-30`) |
| C27 | `q` matches every term, ignoring case and accents, in any order | `-run 'TestListDocuments/search'` PASS | `http/documents_test.go:492` - table over `?q=aula`, `?q=GESTAO`, `?q=qualidade%20gestao`, `?q=gestao%20qualidade`, `?q=metricas`, `?q=nada` | PASS |
| C28 | a foreign cursor -> `400 invalid_cursor` | `-run 'TestListDocuments/invalid_cursor'` PASS | `http/documents_test.go:514` - `want 400 invalid_cursor` for "not base64" and for a cursor of another search | PASS |
| C29 | reading one document answers `200` with its fields | `-run 'TestGetDocument/found'` PASS | `http/documents_test.go:344` - `want the PDF the upload created`; `:351` - ready: `page_count` 2, reason null; `:357` - rejected: `scanned`, count null; `:121` - exactly the six keys | PASS |
| C30 | every contract route taking an id answers `404` for another student's row, the three new ones included | `-run 'TestContractIsolation'` PASS | `http/subjects_test.go:676`/`:685` - `checkProblem(..., 404, NotFound)` per contract operation; `:687-688` - `found < 5` fails the walk; the multipart sender at `:650-655` | PASS |
| C31 | a subject answers `document_count` over every status | `go -C api test ./internal/adapters/in/http -run 'TestGetSubject/document_count' -count=1` -> `ok ... [no tests to run]` | no assertion: `TestGetSubject` has only `own`, `not_found`, `bad_id` (`http/subjects_test.go:484,497,515`). The behaviour is asserted at `http/documents_test.go:558` - `document_count = %d, want 3: it counts every status` - by `TestSubjectDocumentCounts`, which no check names | **FAIL** - the cited proof matches no test and exits 0 |
| C32 | the subject list answers `ready_document_count` over the `ready` ones only | `go -C api test ./internal/adapters/in/http -run 'TestListSubjects/ready_document_count' -count=1` -> `ok ... [no tests to run]` | no assertion: `TestListSubjects` has no such subtest (`http/subjects_test.go:250-474`). The behaviour is asserted at `http/documents_test.go:561` - `ready_document_count = %d, want 2: only the ready ones` | **FAIL** - the cited proof matches no test and exits 0 |
| C33 | deleting the account removes `documents` and `pages`, and fails if a new table is left out | `-run 'TestAccountDeletionLeavesNoRow'` PASS | `http/account_deletion_test.go:183` - `%s rows of the student after the deletion: %d, want 0` over the catalogue walk; `:167` - fatals if a table had no row before (non-vacuous); `testsupport/owned.go:70` - a table the walk finds and `OwnershipPath` misses fatals; `owned.go:60-62` - the `documents` and `pages` predicates | PASS |
| C45 | the subject list keeps exactly `items`/`next_cursor` and items of exactly `id`, `name`, `ready_document_count`, and keeps `400 invalid_cursor` | `-run 'TestListSubjects/ordered'` PASS · `-run 'TestListSubjects/invalid_cursor'` PASS | `http/subjects_test.go:112` - `body keys %v, want exactly items and next_cursor`; `:124` - `item %d keys %v, want exactly id, name and ready_document_count`; `:368` - `400 invalid_cursor` | PASS |
| C34 | the collection uses the `(subject_id, name_key, id)` index, not a sequential scan | `-run 'TestDocumentListUsesIndex'` PASS | `postgres/documents_test.go:152` - `falls back to a sequential scan of documents`; `:161` - `uses none of [documents_subject_id_name_key_id_idx documents_subject_id_name_key_key]`, for the list and the search | PASS |
| C35 | the row shows the page count, "processando…", or the reason | `npm --prefix web test -- -t "T-06 shows each PDF by status"` PASS | `page.test.ts:246` - `expect(rows).toEqual(['aula-04.pdf Recusado: PDF escaneado. Só PDFs com texto selecionável.', 'aula-01.pdf 24 páginas', 'aula-02-uma.pdf 1 página', 'aula-03.pdf processando…'])` | PASS (coverage gap: only the `scanned` message of the five is asserted - see Coverage) |
| C36 | an empty subject invites the first PDF, with no search field | `-t "T-06 invites the first PDF"` PASS | `page.test.ts:274` - the "Envie o primeiro PDF da disciplina" heading; `:275` - the "Escolher PDFs" button; `:278` - `queryByLabelText('Buscar PDF')` is null; `:280` - no PDF list | PASS |
| C37 | waiting lines in place of the list while it loads | `-t "T-06 shows waiting lines while the PDFs load"` PASS | `page.test.ts:289-290` - the `Carregando os PDFs` list with 3 items; `:291` - no `PDFs` list; `:295` - the waiting lines go away | PASS |
| C38 | a failed list shows "não foi possível carregar" and a working "Tentar de novo" | `-t "T-06 offers a retry when the PDFs fail to load"` PASS | `page.test.ts:307` - `alert.textContent` is `'Não foi possível carregar'`; `:313` - `expect(requests).toHaveLength(3)` after the retry; `:309` - the subject itself stays on screen | PASS |
| C39 | one progress line per file, replaced by the `processing` row on `201` | `-t "T-06 shows one progress line per file"` PASS | `page.test.ts:345-348` - `['enviando aula-02.pdf', 'enviando aula-03.pdf']`; `:355-359` - each bar follows its own upload; `:363-370` - the answered line becomes `['aula-01.pdf', 'aula-02.pdf']` in the list and one line is left | PASS |
| C40 | `415`, `413`, `409` remove the line and show that status's message | `-t "T-06 reports why an upload was refused"` PASS | `page.test.ts:396` - `expect(notice.text, refusal.code).toBe(refusal.message)` over the table at `:373-377` (`not_a_pdf`, `file_too_large`, `document_name_taken`); `:397` - the line is gone | PASS |
| C41 | an upload that fails before any answer shows "o envio falhou, tente de novo" | `-t "T-06 reports an interrupted upload"` PASS | `page.test.ts:413` - `notice.text` is `'O envio falhou, tente de novo.'`; `:414` - the line is gone | PASS |
| C42 | an empty search shows "Nada encontrado para" with the term and a working "Limpar busca" | `-t "T-06 reports an empty search"` PASS | `page.test.ts:328` - `findByText("Nada encontrado para 'prova'")`; `:329` - no list; `:331-333` - "Limpar busca" restores the list and empties the field | PASS |
| C43 | rejected documents are lifted above the alphabetical list | `-t "T-06 lifts the rejected PDFs"` PASS | `page.test.ts:267` - `expect(names).toEqual(['b-recusado.pdf', 'a-pronto.pdf', 'c-processando.pdf'])` | PASS |
| C44 | six files keep at most three uploads in flight, the fourth starts when one finishes | `-t "T-06 uploads at most three files at a time"` PASS | `page.test.ts:427` - six lines; `:428` - `expect(uploads).toHaveLength(3)`; `:432-433` - the fourth starts on the first answer and is `aula-04.pdf` | PASS |

## Coverage

Recomputed from the authority over each set, not read back from `checks.md`. Route statuses come
from `openapi.yaml` (the contract declares what each route answers), parsed at `HEAD`; the refusal
reasons from the contract enum and the migration's `CHECK`; the screen's states and copy from the
plan's `Observable` and `docs/wireframes.md`; the dispatch rows from `internal/app/document`; the
assemblies by opening each constructing file.

| Set (size) | Recomputed from | Member -> proof | Unproven |
| --- | --- | --- | --- |
| `POST /api/subjects/{subject_id}/documents` statuses (8) | `openapi.yaml` (the plan's `Surface` names only 5) | 201 C1 · 404 C8 · 409 C5 · 413 C4 · 415 C3 · 401 C46/`TestContractSecurity` (`accounts_test.go:475`) · 400 `TestCreateDocument/no_file_part` (`documents_test.go:311`) and `/name_too_long` (`:322`), **no check claims it** · 403 the global `cop.Handler(mux)` read directly at `http/http.go:97-101`, mechanism asserted by `TestCrossOrigin` (`accounts_test.go:619`) on other routes | - |
| `GET /api/subjects/{subject_id}/documents` statuses (4) | `openapi.yaml` | 200 C26 · 400 C28 · 404 C8 · 401 C46/`TestContractSecurity` | - |
| `GET /api/documents/{document_id}` statuses (3) | `openapi.yaml` | 200 C29 · 404 C30 (+ `documents_test.go:371`) · 401 C46/`TestContractSecurity` | - |
| `GET /api/subjects/{subject_id}` statuses (3) | `openapi.yaml` | 404 C30 · 401 `TestContractSecurity` · 200 C31 -> **no test** | 200: C31's proof `-run 'TestGetSubject/document_count'` matches nothing; the member is asserted only by `TestSubjectDocumentCounts` (`documents_test.go:558`), which no check cites |
| `GET /api/subjects` statuses (3) | `openapi.yaml` | 400 C45 · 401 `TestListSubjects/unauthenticated` (`subjects_test.go:477`) · 200 C32 -> **no test** | 200: C32's proof `-run 'TestListSubjects/ready_document_count'` matches nothing; the member is asserted only by `TestSubjectDocumentCounts` (`documents_test.go:561`) |
| `rejection_reason` values (5) | contract enum + `migrations/00006_documents.sql:21-24` | `scanned` C13 · `corrupted` C18 · `password_protected` C17 · `too_many_pages` C16 · `processing_failed` C19 | - |
| `status` values (3) | contract enum + `00006_documents.sql:19` | `processing` C1 · `ready` C11 · `rejected` C13 | - |
| `Document` response fields (6) | `openapi.yaml` `Document.required` | all six, exactly, `documents_test.go:119-122`; contract side C46 (`:674`) | - |
| `Subject` / `SubjectSummary` fields (3 + 3) | `openapi.yaml` | key sets `subjects_test.go:44` and `:124` (C45); the two count **values** only via `TestSubjectDocumentCounts` | the values' only proof is the test C31/C32 fail to name (same gap as the two rows above) |
| the five refusal messages the student reads (5) | plan `Observable` ("copy the student reads - the five refusal messages", AC 25) + `docs/wireframes.md:395,427` | `scanned` C35 (`page.test.ts:247`) · the other four exist only in `+page.svelte:32-36` | `corrupted`, `password_protected`, `too_many_pages`, `processing_failed`: no test asserts their sentences (C40's table covers the three **upload** refusals, not these) |
| extraction dispatch rows (10) | `internal/app/document/document.go` (`Process`, `extract`, `refusal`) | ready C11 · scanned C13 · too_many_pages C16 · password_protected C17 · corrupted-from-unreadable C18 · processing_failed C19 · missing row C21 · attempt guard C19 (`jobs/documents_test.go:285`) | `count < 1` -> corrupted (`document.go:296`) and `len(texts) != count` -> corrupted (`document.go:308`): no asserted case anywhere (searched `rg` over `*_test.go` for a zero-page or mismatched-count fixture - none) |
| scanned rule edges (4) | `domain/document/document.go:85,130-138` | 0 of 15 C13 · 10 of 15 C14 · exactly half C15 (`document_test.go:110`) · 49 against 50 C15 (`:88`) | - |
| processing bounds (3) | plan AC 11, AC 15, RNF-07 | 300/301 pages C16 · 20 MB C4 (`:209`) · 30 s extraction timeout -> only the mechanism, with a 1 ms timeout | the 30 s bound itself (`pdftotext/pdftotext.go:21`): no proof pins it, so a wrong default survives every check |
| upload refusals (4) | plan AC 3-6 | not a PDF C3 · over 20 MB C4 · name taken C5 · body cut short C7 | - |
| search term shapes (3) | plan AC 20 | one term, two terms either order, accents and case: C27's table (`documents_test.go:484-491`) | - |
| pages numbering edges (2) | invariant 19, `00006_documents.sql:43-44` | first page is 1 C11 (`:163`) · trailing form feed creates no page C12 (`:54`) | - |
| document status transitions (3) | plan `Flow` | `processing`->`ready` C11 · `processing`->`rejected` C13 · `processing`->nothing C21 | - |
| T-06 states (5) | plan `Observable` rows for screen T-06 | empty C36 · loading C37 · error C38/C41 · list with three statuses C35 · empty search C42; unauthorised is existing (`page.test.ts:151`) | - |
| upload refusal on the screen (3) | plan AC 30 | 415, 413, 409: C40's table (`page.test.ts:373-377`) | - |
| one-way doors (6) | plan `Landing` (`checks.md` counts 5) | 1 C10 · 2 C10 · 3 C1 (`:174`) + C2 · 4 C25 + `documents_test.go:179` (`kind`/`queue`/`args`) · 5 C22 | - (door 6, the status-to-field equivalences, has **no check**; its constraints are asserted incidentally by C10's proof at `migrations/documents_test.go:166-171`) |
| startup config: the `documents` queue (3 assemblies) | the files that construct them | worker executable `api/cmd/worker/main.go:61-66` -> the DEV proof of C25 · `.env.example:20` -> C25 (`:389`) · the in-process worker of the integration tests `jobs/jobs_test.go:99-104` -> C11; the api assembly `api/cmd/api/main.go:62` -> `main_test.go:131-155` (`Validate` names a missing `documents`), named by no check | - |
| `Swept` dimensions (9) | `checks.md` `Swept` | validation C3/C4/C5 · failure modes C19/C20 · idempotency C23 · authorization C30 over `authenticate(...)` which is there at `http/http.go:88` · concurrency C9 · data lifecycle C33 (the orphan-object `n/a` matches the code's own note, `app/document/document.go:102-103`) · state transitions C11/C13/C21 · observability C22 · dependency failure: the **read** half C19 (`jobs/documents_test.go:279` seeds a row with no object) | dependency failure, the **write** half: the row cites C2 for "a storage write that fails before any row", but C2's proofs break the queue, not the store; `memoryStore.fail` (`documents_test.go:31`) is never set by any test | 

## Test policy rows

| Row | Files it classifies | Required proof | Expectation met |
| --- | --- | --- | --- |
| Decides, reached across a boundary | `internal/adapters/out/pdftotext` | boundary C13/C16/C17/C18 · own layer `TestExtractSplitsPages`, `TestPageCount`, `TestPasswordAndUnreadable`, `TestExtractTimeout`, `TestMissingBinary` - all 4 branch points asserted (`pdftotext_test.go:54,66,88-104,118`) | yes |
| Decides, reached across a boundary | the extraction dispatch - the row's evidence names `internal/adapters/in/jobs`, but the dispatch is in `internal/app/document/document.go` (`jobs/documents.go` holds only the metric and the two guards) | boundary + own layer, one asserted case per row of the decision table | **no** - 8 of the 10 dispatch rows have a case; `count < 1` -> corrupted (`document.go:296`) and `len(texts) != count` -> corrupted (`:308`) have none, and `app/document` has no own-layer test of `Process` at all (its only tests cover `Upload`), so the dispatch is proven solely by the integration path the row calls the boundary |
| Decides, not reached across a boundary | `internal/domain/document` | own layer `TestScannedRule` (+ `TestNormalizeName`, `TestValidateName`, `TestIsPDF`) - one case per edge: `document_test.go:88,100,110,113,122` | yes |
| Entry point that decides nothing | `internal/adapters/in/http/documents.go` | one at the boundary, covering the accepted input, each rejected input and each error path: `accepted`, `not_a_pdf`, `file_too_large`, `name_taken`, `rejected_name_is_free`, `body_cut_short`, `other_student`, `no_file_part`, `name_too_long`, plus `invalid_cursor` and `GetDocument/other_student` | yes |
| Instrumentation, pass-throughs | `internal/adapters/out/postgres/documents.go` | none of its own; covered by C26, C34 and the migration checks | yes - though the row's "no conditional" is loose: the file maps `pgx.ErrNoRows` (`:31`, `:49`), normalises `terms == nil` (`:69`) and replaces the pages instead of adding (`:102-105`); each is covered by a consumer's proof (C21, C27, C23) |

The policy's own `Evidence` block classifies no row for `internal/app/document/document.go`, which
is the file that holds both the upload order and the dispatch - that omission is what the second
row's verdict is about.

## Faults injected

Isolated in `git worktree add` at `HEAD` (never `git stash`). Real tree baseline
`git status --porcelain` recorded empty before the first fault and verified empty after the
worktrees were removed - the tree is unchanged.

| Mutation | Location | Narrowest covering proof | Killed |
| --- | --- | --- | --- |
| `significantChars` 50 -> 40 | `api/internal/domain/document/document.go:85` | `-run 'TestScannedRule'` | yes - `document_test.go:88: 49 characters: IsSignificant = true, want false` |
| the trailing form feed is kept as a page (the `pages[:len(pages)-1]` trim removed) | `api/internal/adapters/out/pdftotext/pdftotext.go:64-66` | `-run 'TestExtractSplitsPages'` | yes - `pdftotext_test.go:54: 3 pages, want 2` |
| a file that is not a PDF answers `413 file_too_large` instead of `415 not_a_pdf` | `api/internal/adapters/in/http/documents.go:71` | `-run 'TestCreateDocument/not_a_pdf'` | yes - `documents_test.go:190: status 413 code "file_too_large", want 415 not_a_pdf` |
| a scanned PDF is rejected as `corrupted` (`domain.Scanned` -> `domain.Corrupted`) | `api/internal/app/document/document.go:316` | `-run 'TestProcessDocument/scanned'` | yes - `documents_test.go:180: ... want rejected as scanned` |
| `ready_document_count` counts every status (`AND d.status = 'ready'` removed) | `api/internal/adapters/out/postgres/db/subjects.sql.go:63` | C32's own proof, `-run 'TestListSubjects/ready_document_count'` | **no** - it exits 0 with `[no tests to run]` under the mutant; the regression is caught only by `TestSubjectDocumentCounts` (`documents_test.go:561: ready_document_count = 3, want 2`), which no check names |

## Gate

- `go -C api test -v <pkg> -run '<alternation>' -count=1`, 7 package invocations - 21 tests and 44 subtests passed, 0 failed
- `npm --prefix web test` - 97 passed, 0 failed (the 10 named T-06 proofs among them)
- `tests/dev/dev_env_test.sh document_ready_under_10s` and `worker_serves_documents_queue` - 2 passed, 0 failed
- 44 of 46 checks PASS; **C31 and C32 FAIL**; 5 faults injected, 4 killed, 1 survived

## Ranked gaps

1. C31's and C32's proofs name subtests that do not exist (`TestGetSubject/document_count`,
   `TestListSubjects/ready_document_count`) and exit 0 with `[no tests to run]` - two green checks
   with no test behind them. `api/internal/adapters/in/http/subjects_test.go:483` and `:249`; the
   behaviour lives in `TestSubjectDocumentCounts`, `api/internal/adapters/in/http/documents_test.go:533`.
   Fix: point both proofs at `TestSubjectDocumentCounts` (or split it into the two named subtests).
2. The surviving mutant of the same cause: `ready_document_count` counting every status is not
   caught by C32's proof - `api/internal/adapters/out/postgres/db/subjects.sql.go:63`.
3. Unmet `Test policy` row: the extraction dispatch has no asserted case for two of its rows -
   `api/internal/app/document/document.go:296` and `:308` - and no own-layer test of `Process`.
4. Coverage gap: four of the five refusal messages the student reads are asserted nowhere -
   `web/src/routes/(app)/disciplinas/[subject_id]/+page.svelte:33-36`.
5. Coverage gap: the `Swept` "dependency failure" row's write half has no asserted case - the
   failing-store hook `api/internal/adapters/in/http/documents_test.go:30` is never used.
6. Precision gap: the 30 s extraction timeout is pinned by no proof -
   `api/internal/adapters/out/pdftotext/pdftotext.go:21`.
7. Precision gaps in the checks' wording, no code change implied: C46 ("exactly the statuses of
   the plan's `Surface`" against a contract that declares three more), C1 (`name` is the **trimmed**
   filename), C11 ("in one transaction" unasserted; the PDF is 3 pages, not 15), C21 ("without
   writing a row" settled by the job completing), C26 (the id tie-breaker is never tied), and
   `checks.md`'s header counting 5 one-way doors where the plan lands 6 (door 6 has no check).
