# Documents verification

**Verdict**: PASS
**Profile**: standard
**Diff range**: f9912ce..b2fa140 (`feature/documents`); round 2 is scoped to 577c409..b2fa140
**Round**: 2 - scoped
**Verifier**: independent sub-agent (author != verifier)

Round 1 (at 577c409) returned FAIL with six grounded gaps and one group of accepted precision
gaps. The fix commit b2fa140 touches tests and the artifact only - no production code
(`git diff --stat 577c409..HEAD`: six `*_test.go` / `page.test.ts` files, `checks.md`,
`verification.md`). This round is scoped to that diff plus every round-1 verdict that was not
PASS; everything else is marked `carried from 577c409`.

Step 1 (`ui`) does not apply: `plan.md` marks no source as `binding`, so no `## Binding sources`
section is owed at profile `standard`. Step 5 (walk the flow with the user) was not run: this
session has no user to present the S4 screen flow to.

**Proofs were re-run in full at the new HEAD (b2fa140), not only the fix's:**

- `go -C api test -v ./... -count=1` - one invocation over every package: 149 tests and 163
  subtests passed, 0 skipped, and **one** failure: `TestCreateDocument/not_a_pdf` took 60.5 s and
  failed inside Testcontainers' readiness wait (`wait until ready: external check: ... context
  deadline exceeded` on the Docker socket), because the DEV stack of C24/C25 was starting
  containers at the same time. Re-run with nothing else on Docker it passes alone
  (`-run 'TestCreateDocument/not_a_pdf'` -> `--- PASS (1.82s)`) and so does its whole package
  (`go -C api test -v ./internal/adapters/in/http -count=1` -> `ok ... 109.533s`, every test PASS).
  The product is not implicated: the subtest never reached its assertions.
- `npm --prefix web test -- -t "T-06" --reporter=verbose` - 19 passed, the 11 named screen proofs
  among them
- `tests/dev/dev_env_test.sh document_ready_under_10s` - `ready in 296 ms`, exit 0
- `tests/dev/dev_env_test.sh worker_serves_documents_queue` - exit 0

Citations below are at b2fa140. The six files the fix touched moved their line numbers, and every
citation into them was refreshed; the files it did not touch keep the numbers verified at 577c409.

## Checks

51 checks. Rows whose Result says `carried from 577c409` were proven in round 1 and their proof
re-ran green at b2fa140; rows marked `verified at b2fa140` were (re-)settled this round.

| Check | Claim | Proof run | Evidence | Result |
| --- | --- | --- | --- | --- |
| C46 | the contract declares the three operations, the multipart file, `Document`'s six required fields, no security override | `-run 'TestContractDocuments'` PASS · `-run 'TestContractSecurity'` PASS | `http/documents_test.go:643` - `if !slices.Equal(got, c.statuses)` over the three routes; `:646` - `op.Security != nil`; `:657` - `Document requires %v, want [created_at id name page_count rejection_reason status]`; `:612` - `multipart/form-data:`, `format: binary`; `http/accounts_test.go:475` - every non-public contract operation answers `401` | PASS - carried from 577c409, citations refreshed (accepted precision gap: the claim says "exactly the statuses of the plan's `Surface`", the assertion pins `201,400,401,403,404,409,413,415` on the POST) |
| C1 | `201` with `status: processing`, null `page_count`, `name` = the filename | `-run 'TestCreateDocument/accepted'` PASS | `http/documents_test.go:160` - `want processing`; `:166` - `page_count %v and rejection_reason %v ... want both null`; `:163` - `name %q, want the filename trimmed at both ends`; `:123` - body keys exactly the six of `Document` | PASS - carried from 577c409 (accepted precision gap: the assertion settles the **trimmed** filename) |
| C2 | the object under `documents/<id>.pdf` before the row; row and job in one transaction | `-run 'TestUploadWritesObjectBeforeRow'` PASS · `-run 'TestUploadRowAndJobAreOneTransaction'` PASS | `app/document/document_test.go:58` - `store.Get(ctx, appdocument.ObjectKey(doc.ID))` succeeds; literal key at `http/documents_test.go:174`; `app/document/document_test.go:153` - `%d documents rows after the enqueue failed, want 0`; `:160` - `%d jobs after the enqueue failed, want 0` | PASS - carried from 577c409 |
| C3 | not a PDF -> `415 not_a_pdf`, no object, no row | `-run 'TestCreateDocument/not_a_pdf'` PASS (re-run alone and in its clean package after the Docker flake above) | `http/documents_test.go:191` - `want 415 not_a_pdf`; `:194` - `%d documents rows after a refused upload, want 0`; `:197` - `objects %v after a refused upload, want none` | PASS - verified at b2fa140 |
| C4 | over 20 MB -> `413 file_too_large`, no object, no row | `-run 'TestCreateDocument/file_too_large'` PASS | `http/documents_test.go:210` - `want 413 file_too_large`; `:213` - no row · `:216` - no object | PASS - carried from 577c409 |
| C5 | name match ignoring case and accents -> `409 document_name_taken`, nothing written | `-run 'TestCreateDocument/name_taken'` PASS | `http/documents_test.go:231` - `want 409 document_name_taken` for `AULA-01.PDF` after `aula-01.pdf`; `:234` - only the first row · `:237` - only the first object | PASS - carried from 577c409 |
| C6 | the name of a `rejected` PDF is free | `-run 'TestCreateDocument/rejected_name_is_free'` PASS | `http/documents_test.go:256` - the name of a rejected PDF answers `201`; `:259` - `want the rejected one and the new one` | PASS - carried from 577c409 |
| C7 | a body cut short leaves no object and no row | `-run 'TestCreateDocument/body_cut_short'` PASS | `http/documents_test.go:272` - `an upload cut in the middle answered 201`; `:275` - `0 documents rows (RF-15)`; `:278` - `objects ... want none (RF-15)` | PASS - carried from 577c409 |
| C8 | another student's `subject_id` -> `404 not_found` on upload and collection, same body as an unknown id | `-run 'TestCreateDocument/other_student'` PASS · `-run 'TestListDocuments/other_student'` PASS | `http/documents_test.go:290` - `want 404 not_found`; `:300` - an id nobody has answers `404`; `:548` - the collection answers `404 not_found` | PASS - carried from 577c409 |
| C9 | two uploads of one name -> `201` once, `409` once | `-run 'TestDocumentNameRace'` PASS | `postgres/documents_test.go:69` - `%d refusals as a taken name of 20 inserts, want 19`; `:76` - `%d documents rows, want exactly 1` | PASS - carried from 577c409 |
| C10 | the partial unique index, the five-value reason check, the `rejected`/reason equivalence | `-run 'TestDocumentsMigrationConstraints'` PASS · `-run 'TestDocumentsMigrationDown'` PASS | `migrations/documents_test.go:184` - a second `AULA-01.PDF` while `processing` is refused; `:163` - `documents_rejection_reason` refuses `unreadable`; `:164`/`:165` - the equivalence both ways; `:111` - after `down` neither table exists | PASS - carried from 577c409 |
| C47 | the migration pairs each status with the field only it fills (door 6) | `-run 'TestDocumentsMigrationConstraints'` PASS | `migrations/documents_test.go:166` - `a ready PDF with no page count` is refused by `documents_page_count_with_status`; `:167` - a `processing` PDF with a count is refused by the same; `:168`/`:169` - 301 and 0 pages refused by `documents_page_count`; `:172` - 300 accepted; `:164`/`:165` - the `rejected`/reason pair; `:175` - a rejected PDF with a reason accepted | PASS - verified at b2fa140 (door 6 now has a check; the constraint text itself at `migrations/00006_documents.sql:23-28`) |
| C11 | 15 pages of text -> `ready`, `page_count` = pages, rows numbered from 1 | `-run 'TestProcessDocument/ready'` PASS | `jobs/documents_test.go:143` - `want ready with 3 pages and no reason`; `:146` - `%d pages rows, want 3`; `:163` - `page number %d, want %d` from 1 | PASS - carried from 577c409 (accepted precision gap: "in one transaction" unasserted, and the fixture is 3 pages) |
| C12 | 15 page texts and not 16: the trailing form feed creates no row | `-run 'TestExtractSplitsPages'` PASS | `pdftotext/pdftotext_test.go:54` - `%d pages, want 2`; `:66` - `%d pages of a 15-page scanned PDF, want 15`; `:57` - each page's own text in order | PASS - carried from 577c409 |
| C13 | all-image pages -> `rejected` `scanned`, no `pages` row | `-run 'TestProcessDocument/scanned'` PASS | `jobs/documents_test.go:180` - `want rejected as scanned`; `:183` - `page_count` null; `:186` - `%d pages rows of a scanned PDF, want 0` | PASS - carried from 577c409 |
| C14 | 5 image pages in 15 -> `ready` (10 of 15 significant) | `-run 'TestScannedRule/mixed_is_accepted'` PASS | `domain/document/document_test.go:100` - `IsScanned(pages(10, 5))` is false; `:104` - 37 of 54 accepted | PASS - carried from 577c409 |
| C15 | 49 characters not significant, 50 significant, exactly half accepted | `-run 'TestScannedRule'` PASS | `domain/document/document_test.go:88` - table `{0,false},{49,false},{50,true},{51,true}`; `:110` - `IsScanned(pages(1, 1))` is false; `:113` - 1 of 3 is scanned | PASS - carried from 577c409 |
| C16 | 301 pages -> `too_many_pages` with no extraction; 300 extracted | `-run 'TestProcessDocument/too_many_pages'` PASS · `-run 'TestProcessDocument/at_the_page_limit'` PASS | `jobs/documents_test.go:198` - `want rejected as too_many_pages`; `:201` - `its text must not be extracted`; `:213` - `want ready with 300 pages` | PASS - carried from 577c409 |
| C17 | an open password -> `password_protected` | `-run 'TestProcessDocument/password_protected'` PASS (ran, 0 skips in the suite: `qpdf` present) | `jobs/documents_test.go:225` - `want rejected as password_protected` | PASS - carried from 577c409 |
| C18 | a truncated PDF -> `corrupted` | `-run 'TestProcessDocument/corrupted'` PASS | `jobs/documents_test.go:238` - `want rejected as corrupted` | PASS - carried from 577c409 |
| C19 | third attempt failing for a non-PDF reason -> `processing_failed`; the first two leave it `processing` | `-run 'TestProcessDocument/processing_failed_on_last_attempt'` PASS | `jobs/documents_test.go:285` - `status %q after a failure with attempts left, want processing`; `:303` - `reason %q after the last attempt, want processing_failed` | PASS - carried from 577c409 |
| C20 | an extraction past 30 s is killed and the attempt fails | `-run 'TestExtractTimeout'` PASS | `pdftotext/pdftotext_test.go:123` - `Pages with a 1 ms timeout = %v, want a deadline exceeded`; `:126` - the failure is not the PDF's | PASS - verified at b2fa140; the 30 s value itself is now C50 |
| C50 | the extraction's timeout is 30 seconds | `-run 'TestExtractTimeout'` PASS | `pdftotext/pdftotext_test.go:115` - `if pdftotext.DefaultTimeout != 30*time.Second` / `DefaultTimeout is %v, want 30s (ADR-0023)`, against `pdftotext/pdftotext.go:21` | PASS - verified at b2fa140 (round-1 gap 6 closed) |
| C21 | a job whose document is gone finishes without writing | `-run 'TestProcessDocument/document_gone'` PASS | `jobs/documents_test.go:247` - `s.waitForDocumentJobs(t, 1)`, which asserts `river_job ... state = 'completed'` at `:439` | PASS - carried from 577c409 (accepted precision gap: "without writing a row" settled by the job completing) |
| C22 | one observation in `document.processing.duration`, seconds, status attribute | `-run 'TestProcessDocumentRecordsDuration'` PASS | `jobs/documents_test.go:357` - `observations %v, want one ready and one rejected`; `:353-354` - `unit %q, want s`; `:341` - the status attribute; `:348` - a positive duration | PASS - carried from 577c409 |
| C23 | running the job twice leaves exactly `page_count` pages | `-run 'TestProcessDocument/rerun_is_idempotent'` PASS | `jobs/documents_test.go:266` - `%d pages rows after running the job twice, want 4`; `:269` - `page_count` still 4 | PASS - carried from 577c409 |
| C48 | every row of the refusal dispatch has an asserted case at its own layer | `go -C api test ./internal/app/document -run 'TestProcessRefusalDispatch' -count=1` PASS, all five subtests individually | `app/document/document_test.go:256` - `Process answered %s/%s, want %s/%s` and `:269` - `the row is %s/%s`, over the table at `:216` (no page -> `corrupted`), `:221` (fewer texts than pages -> `corrupted`), `:226` (301 pages -> `too_many_pages`), `:231` (text -> `ready`), `:238` (failing extraction on the last attempt -> `processing_failed`); `:272` - `%d pages rows, want %d`; `:277` - `the extraction ran %d times, want %d` | PASS - verified at b2fa140 (round-1 gap 3 closed) |
| C49 | a storage that refuses the object leaves no row and no job | `-run 'TestCreateDocument/storage_unreachable'` PASS | `http/documents_test.go:310` - `h.store.fail = errors.New("the bucket is unreachable")`; `:314` - `status %d body %s, want 500`; `:317` - `%d documents rows after the storage failed, want 0`; `:320` - `%d jobs after the storage failed, want 0` | PASS - verified at b2fa140 (round-1 gap 5 closed) |
| C24 | DEV: a 300-page PDF is `ready` within 10 s of the upload's answer | `tests/dev/dev_env_test.sh document_ready_under_10s` exit 0, printed `ready in 296 ms` | `tests/dev/dev_env_test.sh:1228` - the guard `[ "$elapsed" -le 10000 ]`, otherwise `fail`; `:1227` - `[ "$status" = ready ]`; `:1231` - `page_count` is 300 | PASS - verified at b2fa140 |
| C25 | the `documents` queue is served in both assemblies | `-run 'TestConfigRegistersDocumentWorker'` PASS · `tests/dev/dev_env_test.sh worker_serves_documents_queue` exit 0 | `jobs/documents_test.go:369` - `queues %v, want the documents queue`; `:389` - `WORKER_QUEUES in .env.example ... want the documents queue in it`; the real worker assembly read directly at `api/cmd/worker/main.go:61-66`; the DEV proof reads `river_queue` from the started binary (`tests/dev/dev_env_test.sh:1242-1248`) | PASS - verified at b2fa140 |
| C26 | `200`, every status, ordered by name without case/accents, id tie-breaker, `next_cursor` only when a page follows | `-run 'TestListDocuments/order_and_pagination'` PASS | `http/documents_test.go:458` - `order %v, want [ácido.pdf Banco.pdf Zebra.pdf]`; `:468` - the three statuses present; `:461` - no cursor on the only page; `:478` - second page and null cursor | PASS - carried from 577c409 (accepted precision gap: the id tie-breaker is never tied; it is in the statement, `postgres/queries/documents.sql:25-30`) |
| C27 | `q` matches every term, ignoring case and accents, in any order | `-run 'TestListDocuments/search'` PASS | `http/documents_test.go:513` - table over `?q=aula`, `?q=GESTAO`, `?q=qualidade%20gestao`, `?q=gestao%20qualidade`, `?q=metricas`, `?q=nada` | PASS - carried from 577c409 |
| C28 | a foreign cursor -> `400 invalid_cursor` | `-run 'TestListDocuments/invalid_cursor'` PASS | `http/documents_test.go:535` - `want 400 invalid_cursor` for "not base64" and for a cursor of another search | PASS - carried from 577c409 |
| C29 | reading one document answers `200` with its fields | `-run 'TestGetDocument/found'` PASS | `http/documents_test.go:365` - `want the PDF the upload created`; `:372` - ready: count 2, reason null; `:378` - rejected: `scanned`, count null; `:123` - exactly the six keys | PASS - carried from 577c409 |
| C30 | every contract route taking an id answers `404` for another student's row, the three new ones included | `-run 'TestContractIsolation'` PASS | `http/subjects_test.go:725` - the multipart sender's `404 NotFound` (sender at `:699`); `:734` - the generic per-operation `404 NotFound`; `:736` - `found < 5` fails the walk | PASS - carried from 577c409, citations refreshed |
| C31 | a subject answers `document_count` over every status | `go -C api test ./internal/adapters/in/http -run 'TestGetSubject/document_count' -count=1` -> `--- PASS: TestGetSubject/document_count (1.43s)` | `http/subjects_test.go:537` - `document_count = %d, want 3: it counts every status` (two `ready`, one `rejected`); `:526` - 0 on a subject with no PDF; `:542` - the rename answers the same count | PASS - verified at b2fa140 (round-1 gap 1 closed: the subtest the proof names now exists and runs) |
| C32 | the subject list answers `ready_document_count` over the `ready` ones only | `go -C api test ./internal/adapters/in/http -run 'TestListSubjects/ready_document_count' -count=1` -> `--- PASS: TestListSubjects/ready_document_count (1.44s)` | `http/subjects_test.go:373` - `ready_document_count = %d, want 2: only the ready ones` (three PDFs, two `ready`, one `rejected`); `:362` - 0 with no PDF | PASS - verified at b2fa140 (round-1 gap 1 closed) |
| C33 | deleting the account removes `documents` and `pages`, and fails if a new table is left out | `-run 'TestAccountDeletionLeavesNoRow'` PASS | `http/account_deletion_test.go:183` - `%s rows of the student after the deletion: %d, want 0` over the catalogue walk; `:167` - fatals if a table had no row before; `testsupport/owned.go:70` - a table the walk finds and `OwnershipPath` misses fatals; `owned.go:60-62` - the `documents` and `pages` predicates | PASS - carried from 577c409 |
| C51 | each of the five reasons reads on T-06 as its sentence | `npm --prefix web test -- -t "T-06 names every refusal reason"` PASS | `page.test.ts:274` - `expect(states).toEqual(reasons.map(([, message]) => ` + "`Recusado: ${message}`" + `))` over the five pairs at `:257-263`, against `+page.svelte:32-36` | PASS - verified at b2fa140 (round-1 gap 4 closed; precision note below) |
| C45 | the subject list keeps exactly `items`/`next_cursor` and items of exactly `id`, `name`, `ready_document_count`, and keeps `400 invalid_cursor` | `-run 'TestListSubjects/ordered'` PASS · `-run 'TestListSubjects/invalid_cursor'` PASS | `http/subjects_test.go:112` - `body keys %v, want exactly items and next_cursor`; `:124` - `item %d keys %v, want exactly id, name and ready_document_count`; `:389` - `400 InvalidCursor` | PASS - carried from 577c409, citations refreshed |
| C34 | the collection uses the `(subject_id, name_key, id)` index, not a sequential scan | `-run 'TestDocumentListUsesIndex'` PASS | `postgres/documents_test.go:152` - `falls back to a sequential scan of documents`; `:161` - `uses none of [documents_subject_id_name_key_id_idx documents_subject_id_name_key_key]`, for the list and the search | PASS - carried from 577c409 |
| C35 | the row shows the page count, "processando…", or the reason | `-t "T-06 shows each PDF by status"` PASS | `page.test.ts:246` - `expect(rows).toEqual(['aula-04.pdf Recusado: PDF escaneado. Só PDFs com texto selecionável.', 'aula-01.pdf 24 páginas', 'aula-02-uma.pdf 1 página', 'aula-03.pdf processando…'])` | PASS - carried from 577c409 (the other four reasons are now C51) |
| C36 | an empty subject invites the first PDF, with no search field | `-t "T-06 invites the first PDF"` PASS | `page.test.ts:297` - the "Envie o primeiro PDF da disciplina" heading; `:298` - the "Escolher PDFs" button; `:301` - `queryByLabelText('Buscar PDF')` is null; `:303` - no PDF list | PASS - carried from 577c409, citations refreshed |
| C37 | waiting lines in place of the list while it loads | `-t "T-06 shows waiting lines while the PDFs load"` PASS | `page.test.ts:312-313` - the `Carregando os PDFs` list with 3 items; `:314` - no `PDFs` list; `:318` - the waiting lines go away | PASS - carried from 577c409, citations refreshed |
| C38 | a failed list shows "não foi possível carregar" and a working "Tentar de novo" | `-t "T-06 offers a retry when the PDFs fail to load"` PASS | `page.test.ts:330` - `alert.textContent` is `'Não foi possível carregar'`; `:336` - `expect(requests).toHaveLength(3)` after the retry | PASS - carried from 577c409, citations refreshed |
| C39 | one progress line per file, replaced by the `processing` row on `201` | `-t "T-06 shows one progress line per file"` PASS | `page.test.ts:369` - `['enviando aula-02.pdf', 'enviando aula-03.pdf']`; `:380` - each bar follows its own upload; `:390` - the answered line becomes `['aula-01.pdf', 'aula-02.pdf']` in the list | PASS - carried from 577c409, citations refreshed |
| C40 | `415`, `413`, `409` remove the line and show that status's message | `-t "T-06 reports why an upload was refused"` PASS | `page.test.ts:419` - `expect(notice.text, refusal.code).toBe(refusal.message)` over the table of the three statuses; `:420` - the line is gone | PASS - carried from 577c409, citations refreshed |
| C41 | an upload that fails before any answer shows "o envio falhou, tente de novo" | `-t "T-06 reports an interrupted upload"` PASS | `page.test.ts:436` - `notice.text` is `'O envio falhou, tente de novo.'`; `:437` - the line is gone | PASS - carried from 577c409, citations refreshed |
| C42 | an empty search shows "Nada encontrado para" with the term and a working "Limpar busca" | `-t "T-06 reports an empty search"` PASS | `page.test.ts:351` - `findByText("Nada encontrado para 'prova'")`; `:352` - no list; `:354-356` - "Limpar busca" restores the list and empties the field | PASS - carried from 577c409, citations refreshed |
| C43 | rejected documents are lifted above the alphabetical list | `-t "T-06 lifts the rejected PDFs"` PASS | `page.test.ts:290` - `expect(names).toEqual(['b-recusado.pdf', 'a-pronto.pdf', 'c-processando.pdf'])` | PASS - carried from 577c409, citations refreshed |
| C44 | six files keep at most three uploads in flight, the fourth starts when one finishes | `-t "T-06 uploads at most three files at a time"` PASS | `page.test.ts:450` - six lines; `:451` - `expect(uploads).toHaveLength(3)`; `:455-456` - the fourth starts on the first answer and is `aula-04.pdf` | PASS - carried from 577c409, citations refreshed |

## Coverage

Recomputed from the authority over each set, not read back from `checks.md`: route statuses from
`openapi.yaml` parsed at b2fa140, the refusal reasons from the contract enum and the migration's
`CHECK`, the screen's states and copy from the plan's `Observable` and `docs/wireframes.md`, the
dispatch rows from `internal/app/document`, the assemblies by opening each constructing file.

| Set (size) | Recomputed from | Member -> proof | Unproven |
| --- | --- | --- | --- |
| `POST /api/subjects/{subject_id}/documents` statuses (8) | `openapi.yaml`, verified at b2fa140 (the plan's `Surface` names 5 of them) | 201 C1 · 404 C8 · 409 C5 · 413 C4 · 415 C3 · 401 C46/`TestContractSecurity` (`accounts_test.go:475`) · 400 `TestCreateDocument/no_file_part` (`documents_test.go:332`) and `/name_too_long` (`:343`) · 403 the global `cop.Handler(mux)` read at `http/http.go:97-101`, mechanism asserted by `TestCrossOrigin` (`accounts_test.go:619`) | - |
| `GET /api/subjects/{subject_id}/documents` statuses (4) | `openapi.yaml`, carried from 577c409 | 200 C26 · 400 C28 · 404 C8 · 401 C46/`TestContractSecurity` | - |
| `GET /api/documents/{document_id}` statuses (3) | `openapi.yaml`, carried from 577c409 | 200 C29 · 404 C30 (+ `documents_test.go:392`) · 401 C46/`TestContractSecurity` | - |
| `GET /api/subjects/{subject_id}` statuses (3) | `openapi.yaml`, verified at b2fa140 | 200 C31 (`subjects_test.go:537`) · 404 C30 · 401 `TestContractSecurity` | - |
| `GET /api/subjects` statuses (3) | `openapi.yaml`, verified at b2fa140 | 200 C32 (`subjects_test.go:373`) · 400 C45 · 401 `TestListSubjects/unauthenticated` (`subjects_test.go:499`) | - |
| `Subject` / `SubjectSummary` fields and count values (3 + 3) | `openapi.yaml`, verified at b2fa140 | key sets `subjects_test.go:44` and `:124` (C45); `document_count` value C31 · `ready_document_count` value C32 | - |
| `rejection_reason` values (5) | contract enum + `00006_documents.sql:21-22`, carried from 577c409 | `scanned` C13 · `corrupted` C18 · `password_protected` C17 · `too_many_pages` C16 · `processing_failed` C19 | - |
| the five refusal messages the student reads (5) | plan `Observable` + `docs/wireframes.md:395,427`, verified at b2fa140 | all five, table-driven: C51 (`page.test.ts:274`), against `+page.svelte:32-36`; the `scanned` row also C35 | - |
| extraction dispatch rows (10) | `internal/app/document/document.go`, verified at b2fa140 | ready C11/C48 · scanned C13 · too_many_pages C16/C48 · password_protected C17 · corrupted-from-unreadable C18 · `count < 1` -> corrupted C48 (`document.go:296`) · `len(texts) != count` -> corrupted C48 (`:308`) · processing_failed C19/C48 · missing row C21 · attempt guard C19 (`jobs/documents_test.go:285`) | - |
| status-to-field equivalences (2) | plan `Landing` door 6 + the migration, verified at b2fa140 | `ready` <-> `page_count` C47 (`migrations/documents_test.go:166-167`) · `rejected` <-> `rejection_reason` C47 (`:164-165`) | - |
| processing bounds (3) | plan AC 11, AC 15, RNF-07, verified at b2fa140 | 300/301 pages C16 · 20 MB C4 · the 30 s extraction timeout C50 (`pdftotext_test.go:115`) | - |
| `status` values (3) | contract enum + `00006_documents.sql:19`, carried from 577c409 | `processing` C1 · `ready` C11 · `rejected` C13 | - |
| `Document` response fields (6) | `openapi.yaml` `Document.required`, carried from 577c409 | all six, exactly, `documents_test.go:121-123`; contract side C46 (`:657`) | - |
| scanned rule edges (4) | `domain/document/document.go:85,130-138`, carried from 577c409 | 0 of 15 C13 · 10 of 15 C14 · exactly half C15 · 49 against 50 C15 | - |
| upload refusals (4) | plan AC 3-6, carried from 577c409 | not a PDF C3 · over 20 MB C4 · name taken C5 · body cut short C7 | - |
| search term shapes (3) | plan AC 20, carried from 577c409 | one term, two terms either order, accents and case: C27's table (`documents_test.go:505-512`) | - |
| pages numbering edges (2) | invariant 19, `00006_documents.sql:43-44`, carried from 577c409 | first page is 1 C11 (`:163`) · trailing form feed creates no page C12 (`:54`) | - |
| document status transitions (3) | plan `Flow`, carried from 577c409 | `processing`->`ready` C11 · `processing`->`rejected` C13 · `processing`->nothing C21 | - |
| T-06 states (5) | plan `Observable`, carried from 577c409 | empty C36 · loading C37 · error C38/C41 · list with three statuses C35 · empty search C42; unauthorised is existing (`page.test.ts:151`) | - |
| upload refusal on the screen (3) | plan AC 30, carried from 577c409 | 415, 413, 409: C40's table (`page.test.ts:396-400`) | - |
| one-way doors (6) | plan `Landing`, verified at b2fa140 (`checks.md` now counts 6) | 1 C10 · 2 C10 · 3 C1 (`:174`) + C2 · 4 C25 + `documents_test.go:179` · 5 C22 · 6 C47 | - |
| startup config: the `documents` queue (3 assemblies) | the files that construct them, carried from 577c409 | worker executable `api/cmd/worker/main.go:61-66` -> C25's DEV proof · `.env.example:20` -> C25 (`:389`) · the in-process worker of the integration tests `jobs/jobs_test.go:99-104` -> C11; the api assembly `api/cmd/api/main.go:62` -> `main_test.go:131-155` | - |
| `Swept` dimensions (9) | `checks.md` `Swept`, verified at b2fa140 | validation C3/C4/C5 · failure modes C19/C20 · idempotency C23 · authorization C30 over `authenticate(...)` at `http/http.go:88` · concurrency C9 · data lifecycle C33 (the orphan-object `n/a` matches `app/document/document.go:102-103`) · dependency failure: the write half C49, the read half C19 + C48 · state transitions C11/C13/C21 · observability C22 | - |

Two observations that are not coverage gaps:

- C49 asserts a `500`, which `openapi.yaml` declares for no route at all - the contract carries no
  5xx anywhere, so this is the repo's standing convention and not something this feature changed.
- C51's claim says the sentences are "the sentence of `docs/wireframes.md`"; the wireframe writes
  the `scanned` sentence literally (`docs/wireframes.md:395`) and names the other four reasons in
  prose (`:427`), so for those four the test and the page share one author's copy. The coverage
  gap is closed either way - a changed sentence now fails a test - and the plan's own assumption
  row carries the same looseness.

## Test policy rows

| Row | Files it classifies | Required proof | Expectation met |
| --- | --- | --- | --- |
| Decides, reached across a boundary | `internal/app/document` - the refusal dispatch, which `checks.md` now places here instead of in the jobs adapter | boundary C11/C13/C16/C17/C18/C19/C21 · own layer C48, one asserted case per row of the dispatch table (`document_test.go:216,221,226,231,238`) | yes - verified at b2fa140 |
| Decides, reached across a boundary | `internal/adapters/out/pdftotext` | boundary C13/C16/C17/C18 · own layer `TestExtractSplitsPages`, `TestPageCount`, `TestPasswordAndUnreadable`, `TestExtractTimeout` (+ C50), `TestMissingBinary` - all 4 branch points asserted (`pdftotext_test.go:54,66,88-104,123`) | yes - carried from 577c409 |
| Decides, not reached across a boundary | `internal/domain/document` | own layer `TestScannedRule` (+ `TestNormalizeName`, `TestValidateName`, `TestIsPDF`) - one case per edge (`document_test.go:88,100,110,113,122`) | yes - carried from 577c409 |
| Entry point that decides nothing | `internal/adapters/in/http/documents.go` | one at the boundary for the accepted input, each rejected input and each error path: `accepted`, `not_a_pdf`, `file_too_large`, `name_taken`, `rejected_name_is_free`, `body_cut_short`, `other_student`, `storage_unreachable`, `no_file_part`, `name_too_long`, plus `invalid_cursor` and `GetDocument/other_student` | yes - verified at b2fa140 (the storage path was the one input with nothing at the boundary) |
| Instrumentation, pass-throughs | `internal/adapters/out/postgres/documents.go`; the jobs worker, which the evidence now classifies here too | none of its own; covered by C26, C34, C22 and the migration checks | yes - verified at b2fa140 |

The round-1 finding on the first row is closed two ways: C48 gives the dispatch an own-layer proof
with one case per row, and `checks.md`'s evidence now names `internal/app/document` as the file
that decides, with the jobs worker as instrumentation - which is what the code reads like
(`jobs/documents.go:36-54` forwards the outcome to the metric). One wording caveat survives, and
it is a note rather than a verdict: the row for `postgres/documents.go` still says "no
conditional", while the file maps `pgx.ErrNoRows` (`:31`, `:49`), normalises `terms == nil`
(`:69`) and replaces the pages instead of adding (`:102-105`); each is covered by a consumer's
proof (C21, C27, C23), so the expectation itself holds.

## Faults injected

Isolated in `git worktree add` at b2fa140 (never `git stash`). Real tree baseline
`git status --porcelain` recorded **empty** before the first fault and **empty** after both
worktrees were removed; `git worktree list` shows only the repository. Round 2 re-injects on the
surfaces the fix touched and on every surface it created, five in all, which is the cap.

| Mutation | Location | Narrowest covering proof | Killed |
| --- | --- | --- | --- |
| `ready_document_count` counts every status (`AND d.status = 'ready'` removed) - the round-1 survivor, re-injected | `api/internal/adapters/out/postgres/db/subjects.sql.go:63` | C32's own proof, `-run 'TestListSubjects/ready_document_count'` | yes - `subjects_test.go:373: ready_document_count = 3, want 2: only the ready ones` |
| `document_count` counts only the `ready` ones | `api/internal/adapters/out/postgres/db/subjects.sql.go:31` | C31's own proof, `-run 'TestGetSubject/document_count'` | yes - `subjects_test.go:537: document_count = 2, want 3: it counts every status` |
| the page-count disagreement stops being `corrupted` (`len(texts) != count` -> `len(texts) > count`) | `api/internal/app/document/document.go:308` | C48, `-run 'TestProcessRefusalDispatch'` | yes - `document_test.go:256: Process answered rejected/scanned, want rejected/corrupted` and `:269` on the row, in the `fewer_texts_than_pages` case |
| the upload ignores a storage that refuses the object (the `Put` error dropped) | `api/internal/app/document/document.go:92-94` | C49, `-run 'TestCreateDocument/storage_unreachable'` | yes - `documents_test.go:314: status 201 body {...,"status":"processing"}` where `500` was due |
| `DefaultTimeout` 30 s -> 60 s | `api/internal/adapters/out/pdftotext/pdftotext.go:21` | C50, `-run 'TestExtractTimeout'` | yes - `pdftotext_test.go:115: DefaultTimeout is 1m0s, want 30s (ADR-0023)` |

Round 1's four kills carry forward unchanged, because no production code moved between 577c409 and
b2fa140: the significance threshold (`domain/document/document.go:85`) killed by `TestScannedRule`,
the form-feed trim (`pdftotext.go:64-66`) by `TestExtractSplitsPages`, `415` -> `413`
(`http/documents.go:71`) by `TestCreateDocument/not_a_pdf`, and `scanned` -> `corrupted`
(`app/document/document.go:316`) by `TestProcessDocument/scanned`.

The cap of five left two new surfaces without a fault, and they are ranked last on purpose: C47
shares C10's migration test, whose every case names the constraint it expects
(`migrations/documents_test.go:166-169`, asserted through `refused(...)`), and C51 is a `toEqual`
over five literal sentences read from the rendered list, which cannot pass while a sentence
differs or while the selector matches nothing.

## Gate

- `go -C api test -v ./... -count=1` - 149 tests and 163 subtests passed, 0 skipped; 1 failure,
  `TestCreateDocument/not_a_pdf`, from a Testcontainers readiness timeout under the Docker load of
  the concurrent DEV proofs, green on re-run alone and in its clean package
  (`go -C api test -v ./internal/adapters/in/http -count=1` -> `ok ... 109.533s`)
- `npm --prefix web test -- -t "T-06"` - 19 passed, 0 failed
- `tests/dev/dev_env_test.sh document_ready_under_10s` / `worker_serves_documents_queue` - 2
  passed, 0 failed
- 51 of 51 checks PASS · 22 coverage sets recomputed, 0 members unproven · 5 faults injected, 5
  killed · 5 of 5 `Test policy` rows met

## Round-2 notes

**The migration regression the author flagged, confirmed.** `TestDownOneThenUp` expected the last
migration's `down` to drop `subjects`; migration `00006` made the documents migration the last
one. Run at 577c409 in a worktree, it fails: `migrations_test.go:110: after down: subjects still
exists, want the last migration undone`. At b2fa140 the whole `./migrations` package is green
(`ok ... 27.857s`, `TestDownOneThenUp` PASS). The fix is the right one - the assertion now names
`documents` and `pages` as the undone tables and keeps `subjects` among the ones that survive -
and I agree with it. It is also a gap in my round 1: I ran the named proofs only, and this test is
named by no check, so a regression the feature caused inside an existing test went unreported for
one round. The full-suite run is what catches that class, which is why this round ran `./...`.

**Accepted precision gaps (round-1 gap 7), recorded and not holding the verdict.** Each is
imprecision in an approved check's wording, not a contradiction with the code or the plan:
C46 ("exactly the statuses of the plan's `Surface`" against a contract that declares `400`, `401`
and `403` as well), C1 (`name` is the trimmed filename), C11 ("in one transaction" unasserted and
a 3-page fixture for a 15-page claim), C21 ("without writing a row" settled by the job
completing), C26 (the id tie-breaker is never tied). Changing an approved check's wording is the
user's call; none of them lets a wrong implementation through, and each has a proof that settles
the behaviour the plan's criterion states.
