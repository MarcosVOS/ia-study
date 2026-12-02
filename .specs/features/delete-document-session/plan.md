# 0021 Delete a PDF with a session in progress

## Problem

Deleting a PDF today takes the PDF and its pages and nothing else. Item 0013 built that half
and said so in its own plan: "The quiz side of US-12 — the questions generated from the PDF, the
answers to them, the session being adjusted — is not here: those tables do not exist yet, and
the item defers them to 0021." The tables exist now: items 0017 to 0020 created `questions`,
`options`, `quizzes`, `quiz_questions`, `answers` and `reports`.

The database cascade already takes the rows down, which is what makes the gap invisible and
dangerous. `questions` hangs off `documents` with `ON DELETE CASCADE`, so deleting a PDF today
removes its questions, their options, their reports, the `quiz_questions` rows that presented
them and the answers to those — and leaves the session they belonged to as the cascade left it.
A student answering a 10-question session who deletes one of the two PDFs it was drawn from gets
a session whose positions jump from 3 to 7, which is invariant 11 broken in the one place
`docs/data-model.md` says it is not guarded in the database but in this transaction. If the
deletion takes every question the student had not answered yet, the session stays `in_progress`
for ever: nothing is left to answer, and `in_progress` is the state that blocks the subject from
starting another one (invariant 8), so the student cannot practise that subject again. If it
takes every question, an empty session stays in the history.

Evidence: the item names the three outcomes and the three integration tests it wants
(`docs/backlog/0021-apagar-pdf-com-sessao-em-andamento.md`). This is construction, not measured
pain — the pilot starts after 0020, which merged on 2026-11-30, and nobody has hit it yet.

When this ships, deleting a PDF leaves every session that used it in a state a student can read:
one with questions still to answer carries on, renumbered from 1; one with nothing left to
answer is concluded; one with nothing left at all, or with nothing answered left, is gone and out
of the history. A preparation that was choosing that PDF loses it, and one left with no PDF at
all says so instead of offering a "Tentar de novo" that cannot work.

## Flow

This reuses the `UnitOfWork` of ADR-0021 rule 2 (which names apagar PDF as a transaction that
crosses aggregates), the `documents` → `questions` → `options`/`reports` and
`quiz_questions` → `answers` cascades of migrations `00007` to `00009`, the
`quiz_questions_quiz_id_position_key` index that migration `00007` already left
`DEFERRABLE INITIALLY DEFERRED` "so apagar PDF can renumber (item 0021)", `LockSubject`,
`FindPreparation`, `PreparationDocumentIDs`, `LockPreparation`, `SetPreparationStatus`,
`NotifyPreparationUpdated`, `CompleteQuizIfAnswered` and `DeleteQuiz` on
`app.Quizzes`, the `keepChosen` filter of item 0017 that already drops a question whose PDF left
the choice, the `quiz_preparation.updated` event of ADR-0018, the `readSubject()` T-06 already
runs after a deletion, and the `Status=Exhausted` variant's "Escolher outros PDFs" link that
`session-card.svelte` already draws. It adds no dependency and no table.

```mermaid
flowchart TD
    DEL["DELETE /api/documents/{document_id} (exists)"] --> S["document.Service.Delete (exists, gains the adjustment)"]
    S -->|"FindByID: the owner and the subject id, or 404 (exists)"| L1["Quizzes().LockSubject (exists)"]
    L1 -->|"serialises against criar preparação and criar sessão retry"| R["Quizzes().QuizzesOfDocument (new, no door - placement)"]
    R -->|"the sessions that present a question of this PDF"| L2["Quizzes().LockQuizzes (new, no door - placement)"]
    L2 -->|"serialises against responder, reportar and encerrar"| L3["Quizzes().LockPreparation (exists, door 5)"]
    L3 -->|"serialises against the worker of questions"| D["Documents().Delete (exists)"]
    D --> PG[("documents, cascading to pages, questions, options, reports, quiz_questions, answers, quiz_preparation_documents (exists)")]
    D --> C["Quizzes().QuizAftermath per session (new, no door - placement)"]
    C -->|"remaining, left to answer, answered"| RULE["quiz.AfterDocumentDeleted (new, no door - placement)"]
    RULE -->|"deleted"| DQ["Quizzes().DeleteQuiz (exists)"]
    RULE -->|"completed"| CQ["Quizzes().CompleteQuizIfAnswered (exists)"]
    RULE -->|"kept"| RN["Quizzes().RenumberQuizQuestions (new, no door - placement)"]
    CQ --> RN
    D --> P["Quizzes().PreparationDocumentIDs (exists)"]
    P -->|"running and no chosen PDF left"| PF["SetPreparationStatus failed + NotifyPreparationUpdated (exists)"]
    S -->|"Jobs().Enqueue DeleteObject, last, in the same transaction (exists)"| Q[("documents queue (exists)")]
    S --> OUT["out: 204"]
    OUT --> T06["T-06 re-reads the subject (exists)"]
    T06 -->|"failed preparation with no chosen PDF"| CARD["session-card.svelte Failed variant (exists, gains the no-PDF arrangement)"]
    PF -->|"quiz_preparation.updated (exists)"| T08["T-08 re-reads the subject (exists)"]
    T08 --> P08["preparando/+page.svelte failed state (exists, gains the no-PDF arrangement)"]
    W["worker of questions (exists)"] -->|"keepChosen under the second lock (exists)"| PG
```

The worker that is generating questions for that preparation is not interrupted. It already
re-reads the chosen PDFs under the lock of the transaction that writes, and discards what came
from a PDF that left the choice (item 0017, `writeSession`); a preparation this transaction left
`failed` is no longer `running`, so that same transaction writes no session.

## Impact

| Front | What changes |
| --- | --- |
| domain | no new term: `sessão`, `preparação` and `questão que falta` keep the meanings of `docs/glossary.md`. The three outcomes are the "PDF apagado" transitions `docs/domain-model.md` already draws |
| domain | existing rule made real: invariant 11 (positions from 1 with no gap) is listed in `docs/data-model.md` as guarded by this transaction and by nothing else. Nobody branches on it today because no transaction has ever removed a question from a session that survives |
| stored data | nothing to migrate and no migration: every cascade this needs exists since `00007`, and the deferred unique index was left deferred for this item |
| contract | no route and no signature changes. `QuizPreparation.document_ids` already documents the empty case ("A PDF deleted while the preparation ran is no longer here (US-12)"); its description gains the sentence that an empty array is a preparation with nothing left to retry, so `api.gen.go` and `web/src/lib/api/schema.d.ts` are regenerated with the new comment only |
| app layer | the deletion takes four locks and not three: the preparation's row joins them, before the delete (door 5). `docs/sequence-diagrams.md` prescribed it after, which deadlocks against the worker of questions, and is corrected here |
| app layer | `document.Service.Delete` stops being one statement and becomes the transaction of `docs/sequence-diagrams.md#apagar-pdf-us-12`, calling `tx.Quizzes()`. It is the second use case to cross aggregates, after the session being born from a preparation, and ADR-0021 rule 2 names this one by name |
| app ports | `app.Quizzes` gains four reads and writes (`QuizzesOfDocument`, `LockQuizzes`, `QuizAftermath`, `RenumberQuizQuestions`); `app.QuizAftermathRow` is the counts the rule decides on |
| front-end | `session-card.svelte` (T-06) and `preparando/+page.svelte` (T-08) gain the arrangement of a `failed` preparation with no chosen PDF. Both already hold the pieces: the Failed title and line, and the "Escolher outros PDFs" link of the Exhausted variant |
| screens with no frame | T-06's session block and T-08 with a `failed` preparation and no chosen PDF are two states the Figma file does not draw. They are built from the drawn analogues, as items 0018, 0019 and 0020 did, and join the debt of item 0027 |
| wireframes | the `Erro` row of T-06 and of T-08 in `docs/wireframes.md` gains the state, in the same change (`CLAUDE.md`) |
| sequence diagram | `docs/sequence-diagrams.md#apagar-pdf-us-12` has "trava quizzes em andamento e quiz_preparations da disciplina"; the lock is taken on the sessions that hold a question of this PDF, which is the set that gets adjusted, and on the subject's row. The step is corrected to say that, in the same change |
| tests | the isolation walk of `TestContractIsolation` already covers the route and does not change. The cascade test of excluir conta (0008) needs nothing new: no table is added |

## Relations

`None - no stored-data shape change`

Every relation this uses is already drawn in `docs/data-model.md#erd`: `questions` hangs off
`documents`, `options` and `reports` off `questions`, `quiz_questions` off `quizzes` and off
`questions`, `answers` off `quiz_questions`, and `quiz_preparation_documents` off both
`quiz_preparations` and `documents`. The cascades are what this transaction leans on; what it
adds is the adjustment of the rows that survive them.

## Surface

`None - nothing consumed outside`

`DELETE /api/documents/{document_id}` keeps the signature item 0013 gave it: the id in the path,
no body, `204` · `400` · `401` · `404`. What changes is what the `204` means underneath, which
`docs/api-map.md` already describes ("A tela relê a disciplina, cujo bloco da sessão pode ter
mudado").

## Landing

| One-way door | Literal shape | Alternative rejected |
| --- | --- | --- |
| 1. A session left with nothing answered is deleted, not left as an empty `completed` | after the cascade, `AfterDocumentDeleted(remaining, left, answered)` answers `QuizDeleted` whenever `answered == 0 && left == 0`, including a session that was `in_progress` with only reported questions left | Leaving it `completed` with zero answers: it would be a row in the history of item 0022 with no result to show, and "as respostas a uma questão reportada não contam no histórico" (RF-36, invariant 18) means the row could never gain one. The user chose this reading of US-12 on 2026-11-30, composing its second and third criteria |
| 2. The transaction locks the subject's row before it reads anything | `tx.Quizzes().LockSubject(ctx, userID, subjectID)` first, then the sessions, then the delete — the same order `quiz.Service.Prepare` uses, so the two never deadlock | Locking only the sessions: `Prepare` holds the subject's row while it inserts `quiz_preparation_documents`, so a deletion that did not take that lock would make the insert fail on the foreign key and answer `500` to a student who did nothing wrong, instead of the `422 validation_failed` on `document_ids` that an unusable PDF already answers |
| 3. Renumbering is one statement over the window function, leaning on the deferred index | `UPDATE quiz_questions SET position = r.rn FROM (SELECT id, row_number() OVER (ORDER BY position) AS rn FROM quiz_questions WHERE quiz_id = $1) r WHERE qq.id = r.id AND qq.position <> r.rn`, which passes through positions still occupied and is checked at `COMMIT` | One `UPDATE` per row, in order: it is n round trips, and it only avoids a collision while the order of the updates is exactly right, which is a property of the code and not of the schema. Migration `00007` deferred the index for this |
| 5. The preparation's row is locked before the PDF is deleted, not after | `lockPreparation` between `LockQuizzes` and `Documents().Delete`, so the four locks are taken `subjects` -> the affected `quizzes` -> `quiz_preparations` -> the delete | Taking it where the adjustment needs it, after the cascade, which is what `docs/sequence-diagrams.md` prescribed and what the build first did: the worker of questions locks that row and then writes a session whose `quiz_questions` take a key share of the chosen PDFs' `questions` rows, so a deletion holding those rows and waiting for the preparation deadlocks against it. Reproduced at `0b44d10` with no mutation: `delete: ERROR: deadlock detected (SQLSTATE 40P01)`, which is a `500`. The sequence diagram is corrected in the same change |
| 4. The rule that decides the outcome is a pure function in `domain/quiz` | `func AfterDocumentDeleted(remaining, left, answered int) Aftermath`, with `QuizKept`, `QuizCompleted` and `QuizDeleted` | Three SQL statements, each with its own `WHERE NOT EXISTS`, like `CompleteQuizIfAnswered`: the three outcomes are one decision over three counts, and split across statements no test can show the decision is total — a count nobody covered falls through all three and the session keeps a state nobody chose (L-014) |

- Door 2 and door 5 are the same decision seen twice, and the order they fix is the whole
  of it: `subjects` first and before the read that decides which sessions get adjusted,
  then those sessions, then the preparation, then the delete. Each of those positions has
  a proof that fails when the step is moved past the next one.
- Door 4 is about where the decision lives, not about which statement writes it: the
  `completed` branch writes through the existing `CompleteQuizIfAnswered`, whose `WHERE
  status = 'in_progress'` keeps a session that was already completed from being stamped
  with the instant a PDF was deleted (AC 10). The rule still decides; that clause is a
  guard.
- The four port methods, where the counts are read, and whether the adjustment loop lives in
  `document.Service` or in a function beside it are placement: ADR-0021 answers them and a
  refactor moves them.
- A `failed` preparation with an empty `document_ids` is not a door: the contract already allows
  the array to be empty and already says why.

## Criteria

### S1: the PDF takes its questions, answers and reports with it (P1)

What US-12's first criterion promises, which the cascade already does and no test asserts.

**Acceptance Criteria**

1. WHEN a student deletes a PDF of theirs THEN the API SHALL answer `204` with no body, and every `questions` row of that PDF, their `options`, their `reports`, the `quiz_questions` rows that presented them and the `answers` to those SHALL be gone from the database.
2. The system SHALL delete the PDF, adjust every session that held its questions, adjust the preparation that chose it and enqueue the object removal in one transaction, so a transaction that does not commit leaves every row as it was and creates no job.
3. IF the `document_id` belongs to another student THEN the API SHALL answer `404 not_found`, and SHALL delete no row, adjust no session and create no job.
4. WHEN a PDF with no question is deleted THEN the API SHALL answer `204` and SHALL adjust no session, which is the refused PDF of US-10 and the `processing` one.

**Independent test:** in DEV, answer two questions of a session drawn from two PDFs, delete one of them, and read `questions`, `answers` and `reports` of that PDF — all gone.

### S2: the session that held those questions stays coherent (P1)

The three outcomes of the item, and the renumbering that invariant 11 needs.

**Acceptance Criteria**

5. WHILE a session that held questions of the deleted PDF still has at least one question left to answer (no answer and no report), the system SHALL leave it `in_progress`.
6. WHEN the deletion leaves a session with fewer questions than it had THEN the system SHALL renumber its remaining `quiz_questions.position` from 1 upwards with no gap and no repetition, keeping the order the positions had (invariant 11).
7. WHEN the deletion leaves a session with no question left to answer and at least one answered question THEN the system SHALL leave it `completed` with `completed_at` set.
8. WHEN the deletion leaves a session with no `quiz_questions` row at all THEN the system SHALL delete the session, and its row SHALL be gone from `quizzes`.
9. WHEN the deletion leaves a session with no answered question and no question left to answer THEN the system SHALL delete the session, so it leaves the history (US-12, door 1).
10. The system SHALL leave `completed_at` as it was on a session that was already `completed` and survives the deletion.
11. WHEN a session is deleted or concluded by a deletion THEN the subject SHALL have no session `in_progress` holding it, so the student can start another one (invariant 8).
12. IF an answer arrives for a question that the deletion took out of its session THEN the API SHALL answer `404 not_found`.
13. IF an answer to a session and the deletion of a PDF of that same session arrive at the same time THEN the system SHALL serialise them on the session's row, so the counts the outcome is decided on never read a half-written answer.
14. IF a session holds questions of two PDFs and one of them is deleted THEN the questions of the other SHALL stay in the session, with their answers and their reports.

**Independent test:** in DEV, run the three outcomes in a row — a 4-question session drawn from two PDFs with one answered (survives, renumbered 1 to 2), the same with every unanswered question coming from the deleted PDF (concluded), and one drawn from a single PDF (deleted).

### S3: the preparation that chose the PDF (P1)

What US-12's fourth criterion promises: the preparation carries on without it, and says so when nothing is left.

**Acceptance Criteria**

15. WHEN a PDF is deleted THEN it SHALL be gone from the chosen PDFs of the subject's preparation, in every state the preparation can be in.
16. WHEN the deletion leaves a `running` preparation with no chosen PDF THEN the system SHALL leave it `failed` and SHALL publish `quiz_preparation.updated` for that subject in the same transaction.
17. WHILE a `running` preparation still has at least one chosen PDF after the deletion, the system SHALL leave it `running`.
18. WHEN the worker of questions writes the session of a preparation that lost a PDF while it ran THEN the session SHALL be born with no question of that PDF.
19. IF the worker of questions finishes a generation whose preparation this transaction left `failed` THEN it SHALL write no session and SHALL leave the preparation `failed`.
20. IF a student creates a preparation choosing a PDF that is being deleted at the same time THEN the system SHALL serialise the two on the subject's row and SHALL answer `422 validation_failed` on `document_ids`, never `500` (door 2).

**Independent test:** in DEV, start a preparation over one PDF, delete that PDF while it runs, and watch T-08 turn into the notice without "Tentar de novo".

### S4: the notice of a preparation with nothing left to retry (P2)

"Tentar de novo" sends the chosen PDFs again; with none left it can only fail, so it is not offered.

**Acceptance Criteria**

21. WHILE the subject carries a `failed` preparation with no chosen PDF, the session block of T-06 SHALL show the title "Não foi possível preparar a sessão" in the danger colour, the line "Os PDFs escolhidos foram apagados", and exactly two actions — "Fechar" as ghost and "Escolher outros PDFs" as secondary, in that order — and SHALL NOT show "Tentar de novo". It is the `Status=Failed` composition of the `SessionCard` set in frame `9:334` with the "Escolher outros PDFs" action its `Status=Exhausted` variant draws; the state has no frame of its own and joins item 0027.
22. WHILE the subject carries a `failed` preparation that still has a chosen PDF, the session block of T-06 SHALL show "Tentar de novo" as the primary action, which is the `Status=Failed` variant of frame `9:334` unchanged.
23. WHILE T-08 is open on a `failed` preparation with no chosen PDF, the screen SHALL show "Não foi possível preparar a sessão" with "Escolher outros PDFs" as the primary action and "Voltar à disciplina" as the secondary one, and SHALL NOT show "Tentar de novo". It is the composition of frame `74:1008` with the ways out frames `10:638` and `10:588` draw; the state has no frame of its own and joins item 0027.
24. WHEN the last chosen PDF of a `running` preparation is deleted in another tab THEN T-08 SHALL re-read the subject on `quiz_preparation.updated` and show the state of AC 23.
25. WHEN a deletion concludes or deletes the session in progress THEN T-06 SHALL re-read the subject and its session block SHALL show the new state: the `Status=In progress` variant of frame `9:334` with the new counts, or no session block at all once there is no session and no preparation (frame `9:334`, "Vazio" of `docs/wireframes.md`).
26. IF the deletion of the PDF fails THEN M-03 SHALL stay open with "não foi possível apagar" and "Tentar de novo", and no session SHALL have been adjusted.

**Independent test:** in DEV, prepare a session over a single PDF, let it fail, delete that PDF, and read T-06's notice and T-08 — neither offers "Tentar de novo".

## Out of scope

| Excluded | Why |
| --- | --- |
| An event telling the other tabs that a PDF was deleted, or that a session was concluded or deleted by one | ADR-0018 enumerates the events the channel carries and neither is one of them. The tab that deleted it has the `204` and re-reads the subject; another tab catches up on its next read, which every connection forces (item 0012, AC 14) |
| The student sitting on T-09 when the question in front of them is deleted in another tab | the same reason: no event covers it, and the screen already handles the `404` the next write answers. Making T-09 notice it live is a capability nobody has asked for |
| Showing in the history that a session lost questions to a deleted PDF | item 0022 owns the history, and `docs/domain-model.md` keeps no record of what a session once held: the questions are gone, which is what US-12 promises |
| Refazer as que errei over a question whose PDF was deleted | item 0023, and the question is gone with its answers, so there is nothing to redo |
| The Figma frames of the two states this item builds from the drawn analogues | item 0027, which already collects eleven of them with the same reason |
| Keeping a `running` preparation alive by re-choosing another PDF of the subject | the student chose those PDFs (RF-20); picking a different one for them is a product decision nobody has taken, and "Escolher outros PDFs" is the exit the design already draws |

## Assumptions

| Assumption | Chosen default | Rationale | Confirmed? |
| --- | --- | --- | --- |
| What the line under T-06's title says when there is no PDF left to retry | "Os PDFs escolhidos foram apagados" | the Failed variant's line says what happened and what to do ("Nenhuma questão foi gerada. Tente de novo."); here the second half is not true, so the line keeps the first half only, in the plural the `document_ids` array always allowed | n |
| Which actions T-08 offers in that state | "Escolher outros PDFs" as primary and "Voltar à disciplina" as secondary | the Exhausted state of T-08 (frame `10:638`) already draws "Escolher outros PDFs", and the `running` state already draws "Voltar à disciplina"; every other state of T-08 offers a way back, so the new one does too | n |
| Whether the subject's row is locked for a deletion with no session and no preparation | it is, always | the lock is one statement and the transaction cannot know whether there is anything to adjust before it reads, which is the read the lock exists to protect (door 2) | n |
| Whether a session of another subject could hold a question of this PDF | it cannot, and the loop does not special-case it | invariant 2: a session only contains questions of PDFs of its own subject. The loop adjusts whatever `QuizzesOfDocument` returns, so a violation would be adjusted rather than ignored | n |
| Whether `completed_at` is set when a deletion concludes a session | it is, to the instant of the transaction | `quizzes_completed_at_with_status` makes the two move together, and the deletion is when the session ended for the student | n |

**Open questions:**

| # | Kind | Question | Until answered |
| --- | --- | --- | --- |
| 2 | open | The deletion still closes a lock cycle with the worker of questions through `subjects`, which round 6 of the verification reproduced at `HEAD` with no mutation: the worker holds the preparation's row and its `INSERT INTO quizzes` takes `FOR KEY SHARE` on `subjects`, which this transaction holds `FOR UPDATE` while it waits for that same preparation. Door 5 closed the half that ran through `questions`; this half predates it. The fix is two changes, not one - the lock's mode and the preparation's position relative to the read of the sessions - and it changes a query `quiz.Service.Prepare` and item 0023 also use, so the user chose to record it rather than patch it inside this item | nothing a student can do loses data: the session is born whole or not at all (invariant 9), and the loser of the race answers `500` on the deletion, which repeating succeeds, or fails the job, which River retries (ADR-0008). What stays unproven is the overlapped race through `subjects`; the sequential one is C22 and C23 and the overlapped one through `questions` is C32. Item [0028](../../../docs/backlog/0028-ordem-das-travas-do-agregado-quiz.md) owns it, with the measured trap written down |
| 1 | open | The binding Figma frames could not be opened: the account's Starter plan had no MCP tool call left today, and `create_session` spent the last one (the same wall item 0013 hit, lesson L-019). What `9:334`, `74:1008`, `10:638` and `10:588` draw is read from `docs/wireframes.md`, from the `SessionCard` variant description `session-card.svelte` carries from item 0017, and from the two components' own code | ACs 21, 22, 23 and 25 name the frames but describe the arrangement from those three sources. The `ui` step that opens a binding frame and compares it needs one call per frame in the next quota window; until then the comparison is against the analogous state in code, which is what items 0018, 0019 and 0020 recorded as the debt of item 0027 |

## Observable

| Surface | Decision | Landing |
| --- | --- | --- |
| screen T-06 (session block) | the state of a `failed` preparation with no chosen PDF | AC 21 |
| screen T-06 (session block) | the state of a `failed` preparation that kept a PDF | AC 22 |
| screen T-06 (session block) | the state after a deletion concluded or deleted the session | AC 25 |
| screen T-06 | loading state while the deletion is in flight | existing - M-03's own button is disabled while it runs (item 0013, AC 12) |
| screen T-06 | error state of the deletion | AC 26 |
| screen T-06 | empty state | existing - the invitation of frame `31:1333` when no PDF is left (item 0013, AC 14); a deletion that changes the session changes no PDF count |
| screen T-06 | destructive action confirms before doing it | existing - M-03, which this item does not change: it confirms the PDF, and what goes with it is what US-12 always promised |
| screen T-06 | density and ordering after a row leaves | existing - the rows keep the order of RF-19 (item 0013, AC 15) |
| screen T-06 | unauthorised | existing - the API client sends the browser to the login on `401 unauthenticated` (RF-05) |
| screen T-08 | the state of a `failed` preparation with no chosen PDF | AC 23, AC 24 |
| screen T-08 | loading, error and unauthorised states | existing - frames `10:501` and `74:1008` and the API client's `401`, unchanged by this item |
| screen T-08 | empty state | existing - "Nenhuma sessão sendo preparada", which a deletion does not reach: a `running` preparation becomes `failed` and not absent (AC 16) |
| modal M-03 | what it names and what it warns | existing - item 0013, AC 10. The questions and answers it takes are what US-12 always said it takes |
| API `DELETE /api/documents/{document_id}` | response shape, error shape and codes, who may call it | existing - item 0013, ACs 1, 4 and 5; this item changes none of them, and AC 3 keeps the `404` |
| API `DELETE /api/documents/{document_id}` | what happens when a write it depends on races it | AC 13, AC 20 |
| API `DELETE /api/documents/{document_id}` | versioning, rate limits | n/a - the API carries no version (ADR-0010) and the IP limiter of ADR-0015 covers `POST /api/client_errors` only |
| API `POST /api/subjects/{subject_id}/quiz_preparations` | what it answers for a PDF deleted at the same time | AC 20 |
| API `GET /api/subjects/{subject_id}` | the shape of a preparation with no chosen PDF | existing - `QuizPreparation.document_ids` already allows the empty array and already names US-12 as the reason |
| event `quiz_preparation.updated` | when it is published and what it carries | AC 16 - the subject's id, as ADR-0018 and item 0017 already define it |
| job `document.delete_object` | what it carries and what it does when it fails halfway | existing - item 0013, ACs 2, 6, 7 and 8; the adjustment happens in the transaction before it, so a retried job never re-adjusts a session |
| command or scheduled task | — | n/a - this item adds none |
| document or copy someone reads | the two new screen states and the corrected lock step | the `Erro` rows of T-06 and T-08 in `docs/wireframes.md` and the lock step of `docs/sequence-diagrams.md#apagar-pdf-us-12`, both in the Impact table |
| collection being organised | the positions of a session after questions leave it | AC 6 - from 1 upwards, in the order they had, which is invariant 11 |

## Sources

- `docs/backlog/0021-apagar-pdf-com-sessao-em-andamento.md` — the three session outcomes, the preparation still running, and the three integration tests it asks for.
- US-12 in `docs/user-stories.md` — the four acceptance criteria, including the completed session that leaves the history.
- `docs/sequence-diagrams.md#apagar-pdf-us-12` — the order of the writes inside the transaction, and the `failed` preparation with its notify. Its lock step is corrected by this item.
- `docs/domain-model.md` — the session state machine's three "PDF apagado" transitions, the `## Exclusões` table, and invariants 8, 11 and 18.
- `docs/data-model.md#onde-cada-invariante-é-garantida` — invariant 11 is guarded by this transaction and by nothing else, and the deferred index is what lets it renumber.
- ADR-0021 rule 2 — a transaction that crosses aggregates goes through `UnitOfWork`, and apagar PDF is the example it names.
- Figma `XDERoAhkZwIy6XKTCa31Tk`, page "Telas", frames `9:334` (T-06, the `SessionCard` set and its `Failed` and `Exhausted` variants), `74:1008` (T-08, falha na geração), `10:638` (T-08, material esgotado) and `10:588` (T-08, preparando) (**binding**) — the composition the two new states are built from. See open question 1: none of them was opened.
