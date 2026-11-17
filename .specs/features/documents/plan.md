# 0011 Documents

## Problem

A student can create a subject, find it and rename it, and then the product stops. T-06
delivers a heading, a rename and nothing else: its own comment says the PDF list "arrives with
item 0011". There is no way to put material into the system, so there is nothing to generate a
question from, and every item after this one waits on the same data — a session is prepared from
PDFs that are `ready` (0017), a citation points at a page (0018), and T-07 lists the PDFs that
can enter a session.

`documents` and `pages` are drawn in `docs/data-model.md`, named in `docs/architecture.md` and
created by no migration. The `documents` queue is declared in ADR-0008 with four slots and has no
job, no worker and no entry in `WORKER_QUEUES`; the `email` queue is the only one a DEV worker
serves today. The S3 adapter exists and is read by `/readyz` only — nothing has ever written an
object. ADR-0023 chose `pdftotext` three days ago and the image already carries `poppler-utils`,
with no port and no adapter calling it.

Three structural firsts land here, and each is copied afterwards: the first `multipart/form-data`
route, the first write to the object storage, and the first job whose failure has to become a
domain state instead of a retry.

Evidence: `docs/backlog/0011-enviar-e-listar-pdfs.md` names the entry points and the three
"Pronto quando" lines. This is construction, not measured pain — the pilot has not started.

When this ships, a student opens a subject, drops the semester's PDFs on it, watches each one
turn into a page count or into a refusal with its reason, and finds any of them by typing part of
the name.

## Flow

This reuses the `UnitOfWork` and its `Jobs()` enqueue in the same transaction, the `Constraints`
map that turns a unique-index violation into a domain error, the `authenticate` middleware and
`currentUserID`, the keyset cursor of `app/subject` (ADR-0014), the River client and its traced
middleware of the `jobs` adapter, the `s3.NewClient` already configured for the bucket, the
`immutable_unaccent` function of migration `00005`, and the typed web client with its problem
codes. It adds no dependency: `pdftotext` is already in the image (ADR-0023).

```mermaid
flowchart TD
    T06["T-06 /disciplinas/[subject_id] (exists, no PDF list)"] -->|"POST multipart file"| H["http adapter (exists)"]
    T06 -->|"GET list q/cursor/limit"| H
    H -->|"authenticate (exists), 20 MB cap, buffer the part to a temp file"| S["document.Service (new, app/document)"]
    S -->|"name rules, scanned rule"| D["domain/document (new)"]
    S -->|"PutObject documents/<id>.pdf (door 3)"| S3[("object storage (exists)")]
    S -->|"UnitOfWork.Do (exists)"| TX["Tx.Documents() (new port method)"]
    TX --> PG[("documents + pages (door 1, door 2)")]
    TX -->|"Jobs().Enqueue document.process (door 4)"| Q[("documents queue (exists, no job yet)")]
    PG -->|"documents_subject_id_name_key_key"| C["Constraints map (exists) - ErrNameTaken 409"]
    H --> OUT1["out: 201 Document processing · 415 · 413 · 409 · 404"]
    Q --> W["documents worker (new worker in the jobs adapter)"]
    W -->|"GetObject"| S3
    W -->|"pdfinfo, then pdftotext (new, adapters/out/pdftotext)"| X["TextExtractor (new port)"]
    X -->|"pages with text"| R1["ready: pages rows + page_count in one transaction (door 1)"]
    X -->|"scanned, too_many_pages, password_protected, corrupted"| R2["rejected: rejection_reason, no pages row (door 2)"]
    X -->|"third attempt failed for another reason"| R3["rejected: processing_failed on the third attempt (door 2)"]
    R1 --> M["out: document.processing.duration histogram (door 5)"]
    R2 --> M
    R3 --> M
```

The upload answers before the job runs, and nothing pushes the result to the screen until item
0012: T-06 shows the new state on its next read.

## Impact

| Front | What changes |
| --- | --- |
| domain | new term: `Document` (`docs/glossary.md`, "PDF") becomes an aggregate in the code — `domain/document`, holding invariants 4 and 19, as `docs/architecture.md` lists |
| domain | new term: `Page` (`docs/glossary.md`, "Página") joins the same aggregate; its text is what 0017 and 0018 read, never the object |
| domain | existing term: `Subject` gains two counts and keeps its meaning. `docs/api-map.md` already declares `Subject.document_count` and `SubjectSummary.ready_document_count`, and the web list and T-06 are the only callers |
| stored data | nothing to migrate: `documents` and `pages` are new and empty, and `subjects` is untouched. The counts are computed, not stored |
| config | `WORKER_QUEUES` in `.env.example` becomes `documents=4,email=4` (ADR-0008). A DEV worker started from an existing `.env` serves no document job, and every upload stays `processing` until that file is updated — the readme's DEV section says so |
| tests | the account-deletion cascade test of 0008 gains `documents` and `pages`; the RNF-18 isolation test gains the three routes of `Surface` |
| CI | the `Testes Go` job installs `poppler-utils`, because the extraction tests run the binary the image carries, and `qpdf`, which builds the password-protected PDF of one refusal |
| front-end | `PaginatedList` gains an optional `order`, which T-06 uses to lift the rejected PDFs; T-05 and T-11 keep the order the API answered |
| contract | `openapi.yaml` gains the three routes, the `Document` schema and the two count fields; `web/src/lib/api/errors.ts` gains `not_a_pdf`, `file_too_large` and `document_name_taken` |

## Relations

```mermaid
erDiagram
    subjects ||--o{ documents : "holds"
    documents ||--o{ pages : "extracted into"
```

One-way constraints: a document's name key is unique within its subject only while the document
is `processing` or `ready`, so a rejected one frees the name (invariant 4, door 1); a page's
number is unique within its document (invariant 19, door 1); the refusal reason is one of five
values and exists exactly when the status is `rejected` (door 2). Both tables hang off the
student through their owner, so the account deletion cascade reaches them.

## Surface

| Route | In | Out | Status |
| --- | --- | --- | --- |
| `POST /api/subjects/{subject_id}/documents` | `multipart/form-data` with `file` | `Document` | `201`, `404`, `409`, `413`, `415` |
| `GET /api/subjects/{subject_id}/documents?q=&cursor=&limit=` | `q`, `cursor`, `limit` | `items` of `Document` · `next_cursor` | `200`, `400`, `404` |
| `GET /api/documents/{document_id}` | — | `Document` | `200`, `404` |
| `GET /api/subjects/{subject_id}` (signature changes) | — | `Subject` with `document_count` | `200`, `404` |
| `GET /api/subjects` (signature changes) | `q`, `cursor`, `limit` | `SubjectSummary` with `ready_document_count` | `200`, `400` |

## Landing

| One-way door | Literal shape | Alternative rejected |
| --- | --- | --- |
| 1. The two tables and their uniqueness | `CREATE UNIQUE INDEX documents_subject_id_name_key_key ON documents (subject_id, name_key) WHERE status IN ('processing', 'ready')` and `UNIQUE (document_id, number)` on `pages` | A plain unique index over every status: it keeps a rejected PDF's name occupied, which invariant 4 and US-10 forbid — the student has to be able to send a fixed file under the same name |
| 2. The refusal reason as a checked text column | `CHECK (rejection_reason IN ('scanned', 'corrupted', 'password_protected', 'too_many_pages', 'processing_failed'))` plus `CHECK ((status = 'rejected') = (rejection_reason IS NOT NULL))` | A PostgreSQL `enum` type: adding a value later cannot run inside a transaction, which `docs/data-model.md` already decided against for every state column |
| 3. The object key | `documents/<document_id>.pdf`, the id being the UUIDv7 primary key | A key carrying the subject id or the filename: both change (rename, re-upload) and the object would have to be moved, and the filename is text the student typed |
| 4. The job identity | River job kind `document.process` in queue `documents`, args `{"document_id": "<uuid>"}` | One kind per outcome: the kind is stored in `river_job` rows and is in flight across a deploy, so splitting it later leaves queued jobs no worker claims |
| 5. The processing metric | Histogram `document.processing.duration`, unit `s`, attribute `status` with `ready` or `rejected`, recorded from `documents.created_at` to the terminal write | A counter per outcome plus a mean: RNF-05 is a p95 and a mean cannot be turned into one afterwards |
| 6. The status-to-field equivalences | `CHECK ((status = 'ready') = (page_count IS NOT NULL))` and `CHECK ((status = 'rejected') = (rejection_reason IS NOT NULL))`, with `CHECK (page_count BETWEEN 1 AND 300)` | Leaving the pairing to the application: both tables outlive this feature's code, and the generator of item 0017 reads `page_count` to pick pages from a `ready` PDF, so a row that is `ready` with no count becomes a nil dereference in an item that cannot see this one |

- The `TextExtractor` port, the service and the adapter packages are placement: the repo's
  conventions already answer where they go, and a refactor moves them.

## Criteria

### S1: an upload is accepted or refused on the spot (P1)

The student sends a file and gets a row, or a refusal with its reason, before any processing.

**Acceptance Criteria**

1. WHEN a student uploads a PDF of at most 20 MB to a subject of theirs THEN the system SHALL answer `201` with `status: processing`, a null `page_count`, and `name` equal to the uploaded filename.
2. WHEN an upload is accepted THEN the system SHALL write the object under `documents/<document_id>.pdf` before inserting the `documents` row, and insert that row and its `document.process` job in one transaction.
3. IF the uploaded file is not a PDF THEN the system SHALL answer `415 not_a_pdf`, write no object and insert no row.
4. IF the uploaded file is larger than 20 MB THEN the system SHALL answer `413 file_too_large`, write no object and insert no row.
5. IF the subject already holds a `processing` or `ready` PDF whose name matches the uploaded filename ignoring case and accents THEN the system SHALL answer `409 document_name_taken`, write no object and insert no row.
6. IF the request body ends before the file part is complete THEN the system SHALL write no object and insert no row.
7. IF the `subject_id` is another student's or does not exist THEN the system SHALL answer `404 not_found`.
8. WHEN two uploads of the same filename reach the same subject at once THEN the system SHALL answer `201` to one of them and `409 document_name_taken` to the other.

**Independent test:** `curl -F file=@aula.pdf` twice against a subject, then with a `.txt`, a 21 MB file, and another student's subject id.

### S2: processing takes a PDF to ready or rejected (P1)

The worker turns the object into pages, or into a refusal the student can read.

**Acceptance Criteria**

9. WHEN the worker runs `document.process` for a PDF whose pages carry text THEN the system SHALL insert one `pages` row per page numbered from 1 and set the document to `ready` with `page_count` equal to that number of pages, in one transaction.
10. IF fewer than half of the pages hold at least 50 characters that are not whitespace THEN the system SHALL set the document to `rejected` with `rejection_reason: scanned` and insert no `pages` row.
11. IF the PDF has more than 300 pages THEN the system SHALL set the document to `rejected` with `too_many_pages` and run no text extraction.
12. IF the extraction exits non-zero with `Incorrect password` on its standard error THEN the system SHALL set the document to `rejected` with `password_protected`.
13. IF the extraction exits non-zero without `Incorrect password` on its standard error THEN the system SHALL set the document to `rejected` with `corrupted`.
14. IF the third attempt of a job fails for a reason that is not the PDF itself THEN the system SHALL set the document to `rejected` with `processing_failed`.
15. WHILE the extraction runs past 30 seconds the system SHALL kill the process and fail the attempt.
16. IF the document no longer exists when the job runs THEN the system SHALL finish the job without writing anything.
17. WHEN a job reaches `ready` or `rejected` THEN the system SHALL record one observation in the histogram `document.processing.duration`, in seconds, with the reached status as an attribute.
18. WHEN a 300-page PDF of at most 20 MB is uploaded in DEV THEN the system SHALL have it `ready` within 10 seconds of the upload's answer.

**Independent test:** upload the sample set of the 0010 spike (`tmp/samples/`) and read `status` and `rejection_reason` of each one.

### S3: the API lists, searches and reads a PDF (P1)

**Acceptance Criteria**

19. WHEN the student asks for a subject's documents THEN the system SHALL answer `200` with one page of documents in every status, ordered by name ignoring case and accents with the id as the tie-breaker, and a `next_cursor` only when a further page exists.
20. WHEN `q` is sent THEN the system SHALL answer only the documents whose name contains every term of `q`, ignoring case and accents, in any order of the terms.
21. IF `cursor` is not a cursor this route issued THEN the system SHALL answer `400 invalid_cursor`.
22. WHEN the student reads one document by id THEN the system SHALL answer `200` with that document, and `404 not_found` for another student's id or an id that never existed.
23. WHEN the student reads one subject THEN the system SHALL answer `document_count` counting that subject's documents in every status.
24. WHEN the student lists subjects THEN the system SHALL answer `ready_document_count` counting only that subject's `ready` documents.

**Independent test:** upload three PDFs, reject one, then `GET` the collection with and without `q`, and `GET` the subject.

### S4: T-06 shows and sends the PDFs (P2)

**Acceptance Criteria**

25. WHEN T-06 loads a subject that has documents THEN the screen SHALL show each one's name, its page count while `ready`, "processando..." while `processing`, and the reason while `rejected`.
26. WHILE the subject has no document the screen SHALL show the "Envie o primeiro PDF da disciplina" area with "Escolher PDFs", and show no search field.
27. WHILE the document list is loading the screen SHALL show waiting lines in place of it.
28. IF the document list request fails THEN the screen SHALL show "não foi possível carregar" with "Tentar de novo".
29. WHEN the student picks or drops files THEN the screen SHALL show one line per file with its upload progress, and replace that line with the document's row in `processing` when the upload answers `201`.
30. IF an upload answers `415`, `413` or `409` THEN the screen SHALL remove that file's line and show the reason of that status.
31. IF an upload fails before any answer THEN the screen SHALL remove that file's line and show "o envio falhou, tente de novo".
32. WHEN a search matches no document THEN the screen SHALL show "Nada encontrado para" with the term and a "Limpar busca" action.
33. WHILE rejected documents are among the pages already loaded the screen SHALL show them above the alphabetical list.

**Independent test:** open T-06 of an empty subject, drop four files on it including a `.txt`, then search for a term that matches nothing.

## Out of scope

| Excluded | Why |
| --- | --- |
| The live state on T-06 (`document.updated` over SSE) | Item 0012. Until then T-06 shows the new state on its next read, which the item's own "Fora do escopo" states |
| "Fechar" of a rejected document, and `DELETE /api/documents/{document_id}` | Item 0013 |
| The hourly cleanup of objects left without a row | Item 0015. Until then an object orphaned by a database failure stays in the bucket, as ADR-0007 accepts |
| Deleting the storage objects when an account is deleted | Item 0013, per the US-05 coverage row of `docs/backlog/README.md` |
| T-07, the session block and the "Praticar" actions of T-06 | Items 0017 and later, which create the data they show |
| A download URL for a stored PDF | ADR-0007: the bucket is private and the MVP has none |

## Assumptions

| Assumption | Chosen default | Rationale | Confirmed? |
| --- | --- | --- | --- |
| Where a rejected document appears when the list is paginated | The screen lifts the rejected ones it has already loaded; one on a later page rises when that page loads | The route's order is by name (`docs/api-map.md`), and ordering by status in the API would change a shape T-05, T-06 and T-11 share; user approved the default | y |
| How many uploads run at the same time | At most three requests in flight, the rest queued in the browser | Ten files of 20 MB in parallel saturate the student's upload and hold four worker slots' worth of memory in the API; three keeps each progress line moving; user approved the default | y |
| How the file reaches the storage | The file part is buffered to a temp file capped at 20 MB, uploaded from it, and deleted afterwards | Criterion 6 needs the whole file before the first storage call, and buffering 20 MB per concurrent upload in memory does not fit | n |
| The page size of the document list | The default and maximum of the subject list | The three lists share one cursor and one page shape (ADR-0014) | n |
| What the student reads for each refusal reason | The five messages of `docs/wireframes.md` T-06, mapped from `rejection_reason` in the front-end | The wireframe is the only place that writes them, and the API answers a code, not a sentence (ADR-0013) | n |

**Open questions:** none — all resolved or logged above.

## Observable

| Surface | Decision | Landing |
| --- | --- | --- |
| screen T-06 | empty state | AC 26 |
| screen T-06 | loading state | AC 27 |
| screen T-06 | error state | AC 28, AC 31 |
| screen T-06 | unauthorised state | existing - the typed client sends a `401` to the login (RF-05), as the subject screen already does |
| screen T-06 | density and ordering | AC 19, AC 33 |
| screen T-06 | destructive action confirms | n/a - the only destructive action here is "Apagar PDF" (M-03), which is item 0013 |
| API `POST /api/subjects/{subject_id}/documents` | response shape | AC 1 |
| API `POST /api/subjects/{subject_id}/documents` | error shape and codes | AC 3, AC 4, AC 5, AC 7 |
| API `GET /api/subjects/{subject_id}/documents` | response shape, error shape | AC 19, AC 21 |
| API `GET /api/documents/{document_id}` | response shape, error shape | AC 22 |
| all three new routes | who may call | existing - the `authenticate` middleware, plus the owner rule answering `404` (RF-39, RNF-18) |
| all three new routes | versioning, rate limits | n/a - the contract has no version and this only adds routes; no RNF sets an upload rate limit, and RNF-27 covers `POST /api/client_errors` alone |
| job `document.process` | output format and verbosity | existing - the `slog` logger and the span the `jobs` middleware opens per kind (ADR-0015) |
| job `document.process` | flags and defaults, exit codes | n/a - a job takes arguments, not flags, and the worker process already has its exit codes (item 0001) |
| job `document.process` | what happens when it fails halfway | AC 14, AC 16 |
| copy the student reads | the five refusal messages | AC 25, and the assumption row that maps them |
| collection "PDFs of a subject" | grouping, the exception that does not fit | AC 33 |
| collection "PDFs of a subject" | ordering | AC 19 |
| collection "PDFs of a subject" | duplicates | AC 5, AC 8 |
| collection "PDFs of a subject" | naming | existing - the name is the uploaded filename, which `docs/data-model.md` fixes and the upload has no field for |

## Sources

- `docs/backlog/0011-enviar-e-listar-pdfs.md` - the entry points, what is out of scope, and the three "Pronto quando" lines
- `docs/sequence-diagrams.md#enviar-pdf-us-10` - the order of the writes and every branch of the worker
- `docs/api-map.md#pdfs` and `docs/wireframes.md#t-06-disciplina` - the route signatures and the screen's states
- ADR-0007 (object before row, private bucket), ADR-0008 (queue rules and retries), ADR-0023 (the extraction and the scanned rule)
