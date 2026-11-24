# 0013 Delete a PDF

## Problem

T-06 draws a `⋯` on a ready PDF and a "Fechar" on a refused one, and both are dead. The
component says so itself: "The `⋯` of a ready row and the `Fechar` of a rejected one are drawn
in the design and belong to item 0013, which creates the route behind them"
(`web/src/lib/components/pdf-row.svelte`). There is no route behind either, so a student who
sent the wrong file, or whose PDF came back refused, has no way to take it off the list.

Three things follow from that, and all three are already written down as promises. US-10's last
criterion — "quando fecho o aviso, então ele some da lista" — cannot be met, so a refused PDF
stays in the list for ever, under the name the student wanted to reuse. US-12 has no
implementation at all. And RNF-23 requires that deleting a PDF take the rows out of the database
at once and the object out of the storage soon after; today the object stays in the bucket with
nothing able to remove it, for every file a student ever regretted sending.

Evidence: `docs/backlog/0013-apagar-pdf.md` names the three "Pronto quando" lines. This is
construction, not measured pain — the pilot starts after item 0020.

The quiz side of US-12 — the questions generated from the PDF, the answers to them, the session
being adjusted — is not here: those tables do not exist yet, and the item defers them to 0021.
This is the half that can be built today, and it is the half the student sees.

When this ships, a student opens the `⋯` of a PDF, confirms, and it is gone from the disciplina
and from the storage; a refused PDF goes with one click on "Fechar"; and deleting the last one
leaves the invitation to send the first.

## Flow

This reuses the `UnitOfWork` with `Jobs().Enqueue` in the same transaction (ADR-0008 rule 1), the
`documents` queue and the River worker pattern of `document.process`, the cascade from
`documents` to `pages` that migration `00006` already created, the `authenticate` middleware and
`currentUserID`, the `ObjectKey` that derives a key from the PDF's id (item 0011 door 3), the s3
client, the `PaginatedList` that item 0012 taught to replace a loaded row, the `notice` store,
and the native `<dialog>` of M-08 and M-01. It adds no dependency.

```mermaid
flowchart TD
    T06["T-06 row actions (exists, drawn and dead)"] -->|"⋯ then Apagar PDF"| M03["M-03 confirmation (new, no door - placement)"]
    T06 -->|"Fechar on a refused row, no confirmation"| H
    M03 -->|"DELETE /api/documents/{document_id}"| H["http adapter (exists)"]
    H -->|"authenticate (exists), owner or 404"| S["document.Service (exists)"]
    S -->|"UnitOfWork.Do (exists)"| TX["Tx.Documents() Delete (new port method)"]
    TX --> PG[("documents, cascading to pages (exists)")]
    TX -->|"Jobs().Enqueue in the same transaction (door 1, door 2)"| Q[("documents queue (exists)")]
    H --> OUT["out: 204 · 404 for another student's id"]
    OUT -->|"the row leaves the list, the count drops"| T06B["T-06 re-reads the subject (exists)"]
    T06B -->|"no PDF left"| EMPTY["out: the invitation of frame 31:1333"]
    Q --> W["documents worker (exists, gains one kind)"]
    W -->|"Delete (new port method, door 3)"| S3[("object storage (exists)")]
    ACC["account deletion of item 0008 (exists)"] -->|"one job per PDF, in its transaction"| Q
```

The worker that is processing that PDF right now is not interrupted: it already checks, in the
transaction that writes its result, whether the row still exists (item 0011, C21).

## Impact

| Front | What changes |
| --- | --- |
| domain | no new term: "apagar" is the action US-12 already names, and `PDF` keeps its meaning and its three states. A PDF that was deleted is gone, not a fourth state |
| stored data | nothing to migrate and no migration: the delete uses the `pages` cascade that item 0011 created, and no row changes shape |
| contract | `openapi.yaml` gains `DELETE /documents/{document_id}`, so `api.gen.go` and `web/src/lib/api/schema.d.ts` are regenerated |
| storage | the `ObjectStore` port gains `Delete`, and the s3 adapter implements it. It is the first time this product removes an object |
| jobs | one new River kind in the existing `documents` queue. `WORKER_QUEUES` does not change, so no `.env` of anyone's needs touching |
| account deletion | the transaction of item 0008 gains the enqueue of one job per PDF of the student, which is what RNF-23 asks of US-05; its cascade test gains that assertion |
| front-end | `PaginatedList` gains the removal counterpart of the replacement item 0012 added; `PdfRow` gains the `⋯` and the "Fechar" its own comment is waiting for; T-06 gains M-03 and the transition into the empty state |
| tests | the contract walk of `TestContractIsolation` picks the new route up by itself, because it carries an id — it will fail until the route answers `404` for another student |

## Relations

`None - no stored-data shape change`

The delete leans on what is already there: `pages` hangs off `documents` with the cascade of
migration `00006`, and `documents` hangs off the student through `subjects`, which is what makes
the account deletion reach them.

## Surface

| Route | In | Out | Status |
| --- | --- | --- | --- |
| `DELETE /api/documents/{document_id}` | the id in the path, no body | no body | `204`, `400`, `401`, `404` |

## Landing

| One-way door | Literal shape | Alternative rejected |
| --- | --- | --- |
| 1. The job identity | River kind `document.delete_object` in queue `documents`, args `{"document_id": "<uuid>"}`, with the key derived by `ObjectKey` when the job runs | Carrying the key as text (`{"key": "documents/<uuid>.pdf"}`): two places would then know how a key is built, and a job already in `river_job` across a deploy would outlive a change to that rule, which item 0011 door 3 made a single decision |
| 2. One job per object, enqueued in the transaction that deletes the rows | `uow.Do` with `tx.Documents().Delete(ctx, id)` and then `tx.Jobs().Enqueue(document.DeleteObject{DocumentID: id})`, the account deletion enqueueing one per PDF | One job carrying every key of a deletion: a single key the storage refuses would hold back every other object of the same request, and the args would grow with the student's library. Deleting the object first was rejected by ADR-0007, which forbids a PDF in the database with no object |
| 3. A delete of an absent object is a success | the s3 adapter's `Delete` treating `DeleteObject` of a key that is not there as done, which is what S3 answers, so a retried job completes instead of failing for ever | Checking existence first: a `HEAD` then a `DELETE` is two calls and still races with another worker, and it would turn the one safe retry into a failure |

- The modal, the port method's placement and the component's props are placement: the repo's
  conventions answer them and a refactor moves them.
- The route answering `404` for an id that is already gone is the rule of RF-39 that every id
  route in this product already follows, not a decision of this item.

## Criteria

### S1: the student takes a PDF off the disciplina (P1)

The `⋯` and the "Fechar" the design draws start working, and what they remove goes from the
database at once and from the storage right after.

**Acceptance Criteria**

1. WHEN a student deletes a PDF of theirs THEN the API SHALL answer `204` with no body, and that `documents` row and its `pages` rows SHALL be gone from the database.
2. WHEN that transaction commits THEN exactly one `document.delete_object` job SHALL exist in the `documents` queue carrying that PDF's id.
3. IF the transaction that deletes the rows does not commit THEN the system SHALL leave the rows in place and create no job.
4. IF the `document_id` belongs to another student THEN the API SHALL answer `404 not_found`, with the same body as an id that never existed, and SHALL delete no row and create no job.
5. IF the `document_id` is one already deleted THEN the API SHALL answer `404 not_found`.
6. WHEN the worker runs a `document.delete_object` job THEN the object `documents/<document_id>.pdf` SHALL no longer be in the bucket.
7. IF the object is already absent when the job runs THEN the job SHALL finish as done, so a retry of a job that half ran is safe.
8. IF the storage refuses the delete THEN the job SHALL fail and be retried by the policy of ADR-0008, and the rows SHALL stay deleted.
9. WHEN a PDF is deleted THEN its name SHALL be free for a new upload into the same subject (invariant 4, US-10).
10. WHEN the student opens the `⋯` of a PDF and chooses "Apagar PDF" THEN M-03 SHALL open naming that PDF, with "Cancelar" holding the initial focus and the destructive action to its right, as `docs/wireframes.md` M-03 draws it.
11. WHEN M-03 is confirmed and the API answers `204` THEN the row SHALL leave the list, the count beside the "PDFs" heading SHALL drop by one, and the screen SHALL show "PDF apagado".
12. IF the delete fails THEN M-03 SHALL stay open showing "não foi possível apagar" with a "Tentar de novo" that sends it again.
13. WHEN the student clicks "Fechar" on a refused row THEN that PDF SHALL be deleted with no confirmation asked, and the row SHALL leave the list.
14. WHEN the last PDF of a subject is deleted THEN T-06 SHALL show the invitation that frame `31:1333` draws, with no "PDFs" heading and no search field.
15. WHEN a deleted PDF's row is on any page the list has loaded THEN that row SHALL leave the list, and a PDF the list never loaded SHALL leave it unchanged.
16. The `⋯` of a ready row and the "Fechar" of a refused one SHALL be what the `PdfRow` component of the design (`6:135`) draws for those two states, and SHALL be absent while a row is uploading or processing.

**Independent test:** in DEV, delete a PDF through the `⋯` of T-06 and watch the row and the object go; then send a file with the same name and watch it be accepted.

### S2: deleting an account takes the objects with it (P2)

RNF-23 for US-05: the rows already go, and now the files do too.

**Acceptance Criteria**

17. WHEN an account with PDFs is deleted THEN the system SHALL enqueue one `document.delete_object` job per PDF of that student, in the same transaction that deletes the rows.
18. IF the account has no PDF THEN the deletion SHALL enqueue no job.

**Independent test:** in DEV, create an account with two PDFs, delete the account, and watch both objects leave the bucket.

## Out of scope

| Excluded | Why |
| --- | --- |
| The questions, answers and reports generated from the PDF, and adjusting a session that used it (RF-17) | the item defers them to 0021; `quizzes`, `questions` and `answers` do not exist yet, so there is nothing to cascade into |
| An event telling the other tabs that a PDF was deleted | ADR-0018 enumerates the events the channel carries and a deletion is not one of them. The tab that deleted it has the `204`; another tab catches up on its next read, which the channel already forces on every connection (item 0012, AC 14) |
| Apagar disciplina (M-02) | item 0014, which deletes the subject and every PDF under it; this item is what gives it the job to enqueue |
| The periodic cleanup of objects whose job was discarded after every retry | item 0015 owns it, and ADR-0007 already accepts the window |
| A download or a preview of the PDF before deleting | the MVP has no download URL at all (ADR-0007) |

## Assumptions

| Assumption | Chosen default | Rationale | Confirmed? |
| --- | --- | --- | --- |
| Whether "Fechar" on a refused row asks for confirmation | it does not: it deletes at once | a refused PDF has no pages, no questions and no answers, so there is nothing for the student to lose, and `docs/wireframes.md` draws M-03 as the modal of the `⋯` menu only. US-10 phrases it as closing a notice, not as a deletion | n |
| What the success notice reads | "PDF apagado" | the convention of `docs/wireframes.md` ("Disciplina criada", "Questão reportada"): the verb and the object, in the same shape | n |
| Whether M-03 lives in its own component or inside T-06 | its own component, like M-01 | T-06 is already the largest screen of the product, and M-02 of item 0014 is the same shape of confirmation. Placement, so the diff decides it in the end | n |

**Open questions:**

| # | Kind | Question | Until answered |
| --- | --- | --- | --- |
| 2 | open | The `⋯` of a ready row: round 3 of the verification opened the `PdfRow` component and read, from the render, the `⋯` as neutral and the "Fechar" as accent, while the code draws the `⋯` with the accent variant the same screen's title row uses. The named variant property of neither layer could be read - the call after the screenshot was refused by the plan's limit - so the `⋯` was left as it is rather than inverted on an inference | nothing in the behaviour; what stays undecided is which variant the row's `⋯` is, until one call reads the layer's variant property. The "Fechar" half of the same finding was concrete and is fixed (C30) |
| 1 | open | The three binding Figma nodes could not be opened: the account's Starter plan allowed two MCP calls today and refused the third. I read the page structure (which is how I know the file has no frame for any modal) but not `9:334`'s row area, `31:1333` or the `PdfRow` component `6:135` | AC 16 and AC 14 are written from `docs/wireframes.md` and from `PdfRow`'s own comment, which name the `⋯` and the "Fechar" but not their composition. The checks that name a selector of those two controls wait for one frame read, which is one call in the next quota window |

## Observable

| Surface | Decision | Landing |
| --- | --- | --- |
| screen T-06 | the `⋯` menu of a row and what it offers | AC 10, AC 16 |
| screen T-06 | the "Fechar" of a refused row | AC 13, AC 16 |
| screen T-06 | destructive action confirms before doing it | AC 10 for the `⋯`, and the Assumptions row for "Fechar" |
| screen T-06 | loading state while the delete is in flight | AC 12 — the modal's own button is disabled, as M-03 of `docs/wireframes.md` says and M-08 already does |
| screen T-06 | error state of the delete | AC 12 |
| screen T-06 | empty state after the last PDF goes | AC 14 |
| screen T-06 | ordering and density after a row leaves | AC 15 — the rows keep the order of RF-19; nothing is re-sorted by a deletion |
| screen T-06 | unauthorised | existing - the API client sends the browser to the login on a `401 unauthenticated` (RF-05) |
| modal M-03 | what it names, and which button holds the focus | AC 10 |
| API `DELETE /api/documents/{document_id}` | response shape | AC 1 |
| API `DELETE /api/documents/{document_id}` | error shape and codes | AC 4, AC 5 |
| API `DELETE /api/documents/{document_id}` | who may call it | AC 4 |
| API `DELETE /api/documents/{document_id}` | what happens at the rate limit | n/a - the IP limiter of ADR-0015 covers `POST /api/client_errors` only, and a student deletes one PDF at a time from a screen |
| API `DELETE /api/documents/{document_id}` | versioning | n/a - the API carries no version (ADR-0010) and the only client ships with it |
| job `document.delete_object` | output and verbosity | existing - the traced middleware of the jobs adapter logs and spans every job by kind (ADR-0015) |
| job `document.delete_object` | what it does when it fails halfway | AC 7, AC 8 |
| command or scheduled task | — | n/a - this item adds none; the periodic cleanup is item 0015 |
| document or copy someone reads | — | n/a - no term joins the glossary and no document changes; the wireframe already draws M-03 |
| collection being organised | — | n/a - nothing is grouped, named or deduplicated here |

## Sources

- `docs/backlog/0013-apagar-pdf.md` - the entry points, the three "Pronto quando" lines and what it defers to 0021.
- US-10 (last criterion) and US-12 in `docs/user-stories.md` - what the student is promised; US-12's session clauses are the part 0021 owns.
- `docs/sequence-diagrams.md#apagar-pdf-us-12` - the order of the writes: rows and job in one transaction, the worker deleting the object after the commit. Its quiz steps belong to 0021.
- ADR-0007 - the deletion rule ("apaga as linhas no banco na mesma transação e cria um job que apaga os objetos em seguida") and the prohibition this item must not break: never a PDF in the database with no object.
- `docs/api-map.md#pdfs` - the route, the `204`, and that the screen re-reads the disciplina afterwards.
- `docs/wireframes.md#m-03-apagar-pdf` and the T-06 section - what M-03 says and which states carry the `⋯` and the "Fechar".
- Figma `XDERoAhkZwIy6XKTCa31Tk`, frames `9:334` and `31:1333` and the `PdfRow` component `6:135` (**binding**) - how the row draws those two controls and what the screen becomes with no PDF left. See the open question: two of the three were not opened.
