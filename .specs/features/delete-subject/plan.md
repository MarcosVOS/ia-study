# 0014 Delete a subject

## Problem

The `⋯` of T-06 opens one item, "Renomear", and the screen's own comment says what is
missing: "'Apagar disciplina' joins the `⋯` menu with item 0014"
(`web/src/routes/(app)/disciplinas/[subject_id]/+page.svelte`). A student who created a
subject by mistake, finished a matéria, or wants the name free for another one has no way
to take it off T-05: every subject they ever typed stays in the list, and the only way out
of it today is deleting the whole account.

US-09 is written and has no implementation: neither of its two acceptance criteria can be
met, because `DELETE /api/subjects/{subject_id}` is in `docs/api-map.md` and not in
`openapi.yaml`. The PDFs under such a subject keep their objects in the storage for ever,
which is the same RNF-23 debt item 0013 just paid for a single PDF.

Evidence: `docs/backlog/0014-apagar-disciplina.md` names the route, the M-02 modal with the
PDF count, and the job that removes the objects. This is construction, not measured pain -
the pilot starts after item 0020.

The session count M-02 draws ("5 PDFs e 8 sessões") is not here: `quizzes` does not exist
yet, and the item defers `Subject.quiz_count` to 0017. The PDF count is real today, and it
is the half the student can act on.

When this ships, a student opens the `⋯` of T-06, reads how many PDFs are about to go,
confirms, and lands on T-05 without that subject; its PDFs leave the database at once and
their files leave the storage right after.

## Flow

This reuses the cascade from `subjects` that migration `00006` already created, the
`document.DeleteObject` job and the `documents` queue of item 0013, the
read-ids-then-enqueue shape the account deletion of item 0008 already runs
(`api/internal/app/account/account.go`), the `UnitOfWork` with `Jobs().Enqueue` in the same
transaction (ADR-0008 rule 1), the `authenticate` middleware with `currentUserID`, the
native `<dialog>` of M-03, M-01 and M-08, and the `notice` store. It adds no dependency and
no table.

```mermaid
flowchart TD
    T06["T-06 ⋯ menu (exists, holds Renomear only)"] -->|"Apagar disciplina"| M02["M-02 confirmation (new, no door - placement per conventions)"]
    T06 -->|"the menu opens: GET /api/subjects/{subject_id} (exists)"| COUNT["out: the PDF count M-02 quotes"]
    M02 -->|"DELETE /api/subjects/{subject_id}"| H["http adapter (exists)"]
    H -->|"authenticate (exists), owner or 404"| S["subject.Service (exists)"]
    S -->|"UnitOfWork.Do (exists)"| TX["Tx: Documents().IDsOfSubject then Subjects().Delete (new port methods)"]
    TX --> PG[("subjects, cascading to documents and pages (exists)")]
    TX -->|"one document.DeleteObject per PDF, same transaction (exists, item 0013 door 1)"| Q[("documents queue (exists)")]
    H --> OUT["out: 204 · 404 for another student's id"]
    OUT -->|"goto T-05 with 'Disciplina apagada'"| T05["T-05 (exists), re-read without the subject"]
    Q --> W["documents worker (exists)"]
    W --> S3[("object storage (exists)")]
    UP["an upload in flight into that subject (exists)"] -->|"foreign key violation on documents.subject_id"| H404["out: 404 not_found, no row, no object owner"]
```

The worker that is processing a PDF of that subject right now is not interrupted: it
already checks, in the transaction that writes its result, whether the row still exists
(item 0011, C21), and the cascade took it.

## Impact

| Front | What changes |
| --- | --- |
| domain | no new term: "apagar" is the action US-09 already names, and `Disciplina` keeps its meaning. A deleted subject is gone, not a state |
| stored data | nothing to migrate and no migration: the delete uses the `documents` cascade of migration `00006` and the `pages` cascade under it, and no row changes shape |
| contract | `openapi.yaml` gains `DELETE /subjects/{subject_id}`, so `api.gen.go` and `web/src/lib/api/schema.d.ts` are regenerated |
| jobs | no new kind: the `document.delete_object` of item 0013 is enqueued once per PDF of the subject, as the account deletion already does per PDF of the student |
| upload | `Documents().Create` gains the reading of one more database error: the foreign key violation a subject deleted meanwhile produces becomes `subject.ErrNotFound`, where today it reaches the student as a `500`. Who branches on it: only `document.Service.Upload`, through the `isNotFound` of the http adapter |
| front-end | T-06's `⋯` gains its second item and M-02; the menu's trigger is brought to the shape frame `9:334` draws (see Criteria 15); T-05 is unchanged and only re-read |
| tests | the contract walk of `TestContractIsolation` picks the new route up by itself, because it carries an id - it will fail until the route answers `404` for another student |

## Relations

`None - no stored-data shape change`

The delete leans on what is there: `documents` hangs off `subjects` with
`ON DELETE CASCADE` (`api/migrations/00006_documents.sql:9`), `pages` hangs off `documents`
the same way (`:39`), and `subjects` hangs off the student, which is what already makes the
account deletion reach all of it.

## Surface

| Route | In | Out | Status |
| --- | --- | --- | --- |
| `DELETE /api/subjects/{subject_id}` | the id in the path, no body | no body | `204`, `400`, `401`, `404` |

## Landing

`None - nothing in this change is one-way.` The three decisions that would be doors were
taken by earlier items and are being conformed to, not retaken: the job identity
`document.delete_object` with the id and not the key (item 0013 door 1), one job per object
enqueued in the transaction that deletes the rows (item 0013 door 2), and the cascade from
`subjects` (migration `00006`). What this item adds on top of them is reversible by a
refactor: two port methods, one modal component, one menu item, and one error mapped in an
adapter.

- The number of jobs one delete enqueues is the subject's PDF count, which is bounded by
  the same rule the account deletion already lives under - and that one is strictly larger,
  since it covers every subject of the student.

## Criteria

### S1: the subject and everything under it goes (P1)

`DELETE /api/subjects/{subject_id}` exists, takes the PDFs and pages with it, and leaves
the objects to the worker.

**Acceptance Criteria**

1. WHEN a student deletes a subject of theirs THEN the API SHALL answer `204` with no body, and that `subjects` row, its `documents` rows and their `pages` rows SHALL be gone from the database.
2. WHEN that transaction commits THEN exactly one `document.delete_object` job SHALL exist in the `documents` queue for each PDF the subject held, carrying that PDF's id.
3. WHEN a subject with no PDF is deleted THEN the API SHALL answer `204` and SHALL create no job.
4. IF the transaction that deletes the rows does not commit THEN the system SHALL leave every row in place and create no job.
5. IF the `subject_id` belongs to another student THEN the API SHALL answer `404 not_found`, with the same body as an id that never existed, and SHALL delete no row and create no job.
6. IF the `subject_id` is one already deleted THEN the API SHALL answer `404 not_found`.
7. WHEN the worker runs each `document.delete_object` job of that delete THEN the object `documents/<document_id>.pdf` of every PDF the subject held SHALL no longer be in the bucket.
8. WHEN a subject is deleted THEN its name SHALL be free for a new subject of the same student (invariant 3, US-06).
9. IF a PDF is uploaded into a subject that was deleted after the upload's ownership read and before its row was written THEN the API SHALL answer `404 not_found` and SHALL write no `documents` row.

**Independent test:** in DEV, create a subject with two PDFs, delete it through the route, and watch both rows and both objects go; then create a subject with the same name and watch it be accepted.

### S2: the student reads what goes before confirming (P1)

T-06's `⋯` gains "Apagar disciplina", M-02 says how much disappears, and a confirmed delete
lands on T-05.

**Acceptance Criteria**

10. WHEN the student opens the `⋯` of T-06 THEN the menu SHALL offer "Renomear" and "Apagar disciplina", in that order.
11. WHEN the student chooses "Apagar disciplina" THEN M-02 SHALL open quoting that subject's name, saying how many PDFs go, that it cannot be undone, and that "Renomear" is the way to only correct the name, with "Cancelar" holding the initial focus and the destructive action to its right, as `docs/wireframes.md` M-02 draws it, and the screen SHALL read `GET /api/subjects/{subject_id}` again so the count it quotes is the current one ("Busca as contagens ao abrir").
12. WHILE the re-read of criterion 10 is in flight M-02 SHALL show the count as a waiting line instead of a number, and SHALL keep the count the screen already held if that read fails.
13. WHEN M-02 is confirmed and the API answers `204` THEN the browser SHALL go to T-05, which SHALL list the student's subjects without that one, and the screen SHALL show "Disciplina apagada".
14. IF the delete fails THEN M-02 SHALL stay open showing "não foi possível apagar" with a "Tentar de novo" that sends it again, and the student SHALL stay on T-06.
15. The `⋯` of T-06's title row SHALL be the square button frame `9:334` draws - the surface fill and the border of `button-secondary`, with the glyph in the muted text token - and not the transparent `button-ghost` it renders today.
16. WHILE the delete is in flight M-02's destructive button SHALL be disabled, so a second Enter cannot send it twice.

**Independent test:** in DEV, open T-06 of a subject with two PDFs, read the count in M-02, confirm, and watch the browser land on T-05 without it and with the notice.

## Out of scope

| Excluded | Why |
| --- | --- |
| The session count of M-02 ("8 sessões") and the sessions, questions, answers and reports the cascade will take | `quizzes` and the tables under it do not exist; item 0014's own entry defers `Subject.quiz_count` to 0017, where the cascade already covers the rows through the foreign key |
| An event telling the other tabs that a subject was deleted | ADR-0018 enumerates the events the channel carries and a deletion is not one of them. Another tab of T-06 catches up on its next read, which answers `404` and shows "Não encontrado" |
| Bringing T-05's composition to frames `9:195` and `9:292` | T-05 was built in item 0009, before the Figma became the authority (PR #34 covered T-06 only). This item lands on T-05 and changes nothing in it; the comparison is a screen-fidelity change of its own |
| An undo, or a trash the subject waits in | US-09 says it cannot be undone, and no requirement asks for a recovery window |
| The periodic cleanup of objects whose job was discarded after every retry | item 0015 owns it, and ADR-0007 already accepts the window |

## Assumptions

| Assumption | Chosen default | Rationale | Confirmed? |
| --- | --- | --- | --- |
| What M-02 says while `quiz_count` does not exist | the sentence of `docs/wireframes.md` with the PDF count real and the sessions named without a number: "Vão sumir 5 PDFs e as sessões, com as questões, respostas e reportes. Não pode ser desfeito." With no PDF, the count clause is dropped | M-03 of item 0013 kept the wireframe's sentence about questions that do not exist yet for the same reason: the modal tells the student what the delete takes, and the tables arriving later do not change that. Writing "0 sessões" would be a number the system cannot know | n |
| Who owns the route M-02 calls | T-06, which already owns `remove` for M-03; M-02 receives the name, the count and a `confirm` callback | the screen is what re-reads the subject and navigates afterwards, and M-03 established the split in the same file | n |
| Where M-02 lives | its own component, like M-03 and M-01 | T-06 is already the largest screen of the product; placement, so the diff decides it in the end | n |
| What the success notice reads | "Disciplina apagada" | the convention of `docs/wireframes.md` ("Disciplina criada", "PDF apagado"): the verb and the object | n |
| Whether the `⋯` menu item for a destructive action is styled apart | it is not: it is the `menu-item` the "Renomear" already uses | the Figma draws no open menu, and `docs/wireframes.md` only says the destructive actions live behind the `⋯`, away from the study actions - which the menu already satisfies | n |

**Open questions:**

| # | Kind | Question | Until answered |
| --- | --- | --- | --- |
| 1 | open | How the Figma file draws an open `⋯` menu and a confirmation modal: the account's Starter plan refused every MCP call today, before the first read of this item. The one binding frame I could read is `9:334`, from the PNG the item 0012 verification downloaded and recorded (`/tmp/figma_verify_0012/t06_9_334.png`, provenance in `.specs/features/events-channel/verification.md:27`), and item 0013 established, from the page structure, that the file has no frame for any modal | criterion 11's composition is written from `docs/wireframes.md` M-02 and from M-03, which is the same confirmation shape; criterion 15 is written from the frame I did read. What stays undecided is the menu's own dropdown composition, which no source in this project draws |

## Observable

| Surface | Decision | Landing |
| --- | --- | --- |
| screen T-06 | the `⋯` menu and what it offers | AC 10, AC 15 |
| modal M-02 | when the count it quotes is read | AC 11 - on opening, which is where `docs/wireframes.md` puts it ("Busca as contagens ao abrir"), and not on opening the menu, which would read the subject to rename it too |
| screen T-06 | destructive action confirms before doing it | AC 11 |
| screen T-06 | loading state while the count is read and while the delete is in flight | AC 12, AC 16 |
| screen T-06 | error state of the delete | AC 14 |
| screen T-06 | empty state | n/a - this item adds no list and no data to T-06; the subject that is deleted leaves the screen entirely (AC 13) |
| screen T-06 | unauthorised | existing - the API client sends the browser to the login on a `401 unauthenticated` (RF-05) |
| screen T-05 | what it shows after the landing | AC 13 |
| screen T-05 | empty, loading, error states | existing - item 0009 built all three, and this item only navigates to the screen |
| modal M-02 | what it names and quotes, and which button holds the focus | AC 11 |
| modal M-02 | density and ordering | existing - the `.modal` and `.modal-actions` of `app.css`, as M-03 and M-08 use them |
| API `DELETE /api/subjects/{subject_id}` | response shape | AC 1 |
| API `DELETE /api/subjects/{subject_id}` | error shape and codes | AC 5, AC 6 |
| API `DELETE /api/subjects/{subject_id}` | who may call it | AC 5 |
| API `DELETE /api/subjects/{subject_id}` | versioning, rate limits | n/a - the API carries no version (ADR-0010), the only client ships with it, and the IP limiter of ADR-0015 covers `POST /api/client_errors` only |
| job `document.delete_object` | output, verbosity, halfway failure | existing - item 0013 created the kind and its retry behaviour; this item only enqueues more of them |
| command or scheduled task | — | n/a - this item adds none; the periodic cleanup is item 0015 |
| document or copy someone reads | — | n/a - no term joins the glossary; `docs/wireframes.md` already draws M-02 and `docs/api-map.md` already lists the route |
| collection being organised | — | n/a - nothing is grouped, named or deduplicated here |

## Sources

- `docs/backlog/0014-apagar-disciplina.md` - the route, the M-02 count, the cascade and the job, and what it defers to 0017.
- US-09 in `docs/user-stories.md` - the two acceptance criteria the student is promised.
- `docs/sequence-diagrams.md#fluxos-sem-diagrama` and `#apagar-pdf-us-12` - "Apagar disciplina ... apaga `subjects` em cascata e cria um job com as chaves de todos os PDFs dela".
- ADR-0007 - the deletion rule (rows in one transaction, objects by job) and the prohibition this item must not break: never a PDF in the database with no object.
- `docs/api-map.md#disciplinas` - the route, the `204`, and that M-02 reads `GET /api/subjects/{subject_id}`.
- `docs/wireframes.md#m-02-apagar-disciplina` and the T-06 section - what M-02 says, its four states, and that the `⋯` holds "Renomear" and "Apagar disciplina".
- `docs/domain-model.md#exclusões` - what deleting a subject takes with it.
- Figma `XDERoAhkZwIy6XKTCa31Tk`, frame `9:334` (T-06 with PDFs, **binding**) - the title row and its `⋯`. Frames `9:195` and `9:292` (T-05) are the screen this item lands on and are **binding** for AC 13's landing only. See open question 1: the Figma MCP refused every call today.
