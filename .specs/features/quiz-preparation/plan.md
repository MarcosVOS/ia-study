# Preparar sessão (item 0017)

Profile for this feature: `ui` (it creates and changes screens, per `CLAUDE.md`).

## Problem

A student can send PDFs to a subject and watch them become `ready`, and then nothing turns
them into practice. T-06 draws a session block, a "Praticar" block and a history link; the
screen the repository ships has none of them, and its own comment says they arrive with items
0017, 0019 and 0023. The product's main operation - the one the PRD names "a operação
principal" - does not exist, so the pilot cannot start and the risk the PRD calls principal
("se o gabarito errar com frequência... nada mais no produto importa") cannot be measured at
all.

The evidence the sources give: every item from 0018 to 0023 depends on a session existing, the
pilot begins only after 0020, and the `quiz_preparation` queue ADR-0008 declared has no worker
behind it today - `.env.example` sets `WORKER_QUEUES=documents=4,email=4`. ADR-0024 measured
the provider and left one number for this item to arbitrate.

When this ships, a student chooses PDFs and a question count, leaves the screen if they want,
and comes back to a subject that holds a session of unseen questions - or a notice saying the
material is exhausted or the generation failed.

## Flow

This reuses the unit of work, the River adapter, the events hub and the `Notice` and
`PaginatedList` components already in place: no second transaction helper, no second channel,
no second job runner, and no second place where a job is enqueued.

The generation call carries at most 400.000 characters of page text, walked round-robin by page
across the chosen PDFs, which is ~115k input tokens at the ~3,5 characters per token ADR-0024
measured - inside both providers' context with the 32.000-token output reserve that ADR needs,
and an order of magnitude under RNF-14 at the price it measured.

```mermaid
flowchart TD
    REQ[in: POST quiz_preparations] --> HTTP["http (exists)"]
    HTTP --> QUIZ["app/quiz (new, no door - placement per conventions)"]
    QUIZ -->|"locks subjects, reads quizzes and quiz_preparations"| GATE{"one already in progress? RF-25"}
    GATE -->|yes| C409["out: 409 quiz_in_progress or quiz_preparation_running, screen opens M-04"]
    GATE -->|no| DOCS{"chosen PDFs all ready and of the subject?"}
    DOCS -->|no| C422["out: 422 validation_failed"]
    DOCS -->|yes| WRITE["postgres (exists) - deletes the old notice, writes quiz_preparations and its documents, door 1"]
    WRITE --> C202["out: 202 QuizPreparation running, screen goes to T-08"]
    WRITE -.->|"job in the same transaction, ADR-0008 rule 1"| JOB["jobs (exists)"]
    JOB --> PREP["app/quiz Prepare (new, no door - placement per conventions)"]
    PREP -->|"reuses the unseen questions the chosen PDFs already have"| SHORT{"fewer than requested?"}
    SHORT -->|no| TX
    SHORT -->|yes| GEN["QuestionGenerator port (door 3)"]
    GEN --> PRIM["anthropic adapter (door 3) - primary, one call per chosen PDF (door 7), deadline of the requested count"]
    PRIM -->|"questions"| VAL["response validation (new, no door - placement per conventions)"]
    PRIM -->|"deadline or error"| FALL["openai adapter (door 3) - fallback"]
    FALL -->|"questions"| VAL
    FALL -->|"both failed, attempts spent"| FAIL["postgres (exists) - preparation failed"]
    VAL -->|"none survives and none was reused"| EXH["postgres (exists) - preparation exhausted"]
    VAL -->|"at least one"| TX["postgres (exists) - one transaction: questions and options, quizzes with the AI usage (door 4), quiz_questions by position (door 2), preparation deleted"]
    TX --> EV["events hub (exists) - NOTIFY quiz_preparation.updated (door 5)"]
    EXH --> EV
    FAIL --> EV
    EV --> OUT["out: T-08 and T-06 read the subject again and show the session or the notice"]
```

## Impact

| Front | What changes |
| --- | --- |
| domain | new terms in the code: `quiz_preparation`, `quiz`, `question`, `option`, `quiz_question`. All five are already defined in `docs/glossary.md` and `docs/domain-model.md`, so no vocabulary is invented; this is their first appearance in Go, in SQL and in the contract |
| domain | existing term `Subject`: it meant a name and two counts of PDFs, and now also carries the session state. Who branches on it today: T-05's list rows and T-06's header, plus M-02's sentence, which deliberately omits the session count waiting for this item |
| contract | `Subject` gains `quiz_count`, `quiz_in_progress` and `quiz_preparation`; `SubjectSummary` gains `has_quiz_in_progress`. All four are additive and the front-end is the only consumer; the `required` list grows, so a client that validates the schema must be regenerated in the same change |
| stored data | nothing to migrate: all five tables are new and start empty, and the partial unique index of `quizzes` is created with no row to violate it. The AI columns live on `quizzes`, which this change creates |
| dev environment | ADR-0008's second worker process stops being hypothetical: `WORKER_QUEUES` gains `quiz_preparation=10`, Compose gains the questions worker beside the PDFs worker, and the worker of questions needs `ANTHROPIC_API_KEY` and `OPENAI_API_KEY` to start |
| docs | `docs/sequence-diagrams.md#preparar-sessão-us-13` loses its three "em aberto" lines, which this item answers; ADR-0024's open bullet gains the pointer to where the give-up deadline was arbitrated |

## Relations

```mermaid
erDiagram
    subjects ||--o| quiz_preparations : "at most one, in any state"
    quiz_preparations ||--|{ quiz_preparation_documents : "chosen PDFs"
    documents ||--o{ quiz_preparation_documents : "chosen in"
    subjects ||--o{ quizzes : "sessions, at most one in_progress"
    quizzes ||--|{ quiz_questions : "questions, in order"
    documents ||--o{ questions : "generated from"
    pages ||--o{ questions : "cited by"
    questions ||--|{ options : "4 options, 1 answer key"
    questions ||--o{ quiz_questions : "presented in"
```

One-way constraints: `quiz_preparations.subject_id` unique (door 1); `quizzes.subject_id`
unique among `in_progress` only (door 1); `quiz_questions (quiz_id, position)` unique and
deferred to the end of the transaction (door 2); `quiz_questions (quiz_id, question_id)`
unique; `options (question_id, label)` unique and `options.question_id` unique where the row is
the answer key (door 4); `questions (document_id, cited_page_number)` referencing `pages`
(door 4). The "or" of invariant 8 crosses two tables and no index reaches it, so both writes
lock the `subjects` row first. No columns and no types here.

## Surface

Only routes this adds or whose signature changes.

| Route | In | Out | Status |
| --- | --- | --- | --- |
| `POST /api/subjects/{subject_id}/quiz_preparations` | `document_ids`, `requested_count` | `QuizPreparation`: `id` · `status` · `requested_count` · `document_ids` | `202`, `401`, `404`, `409`, `422` |
| `DELETE /api/quiz_preparations/{quiz_preparation_id}` | — | empty body | `204`, `401`, `404`, `409` |
| `GET /api/subjects/{subject_id}` | — | `Subject` gains `quiz_count` · `quiz_in_progress` · `quiz_preparation` | `200`, `401`, `404` |
| `GET /api/subjects` | — | `SubjectSummary` gains `has_quiz_in_progress` | `200`, `400`, `401` |
| `GET /api/events` | — | the new frame name `quiz_preparation.updated` on the existing channel, with the subject id as data | `200`, `401` |

## Landing

| One-way door | Literal shape | Alternative rejected |
| --- | --- | --- |
| 1. The two unique indexes that carry invariant 8 | `CREATE UNIQUE INDEX ON quiz_preparations (subject_id)` and `CREATE UNIQUE INDEX ON quizzes (subject_id) WHERE status = 'in_progress'` | One `quiz_sessions` table with a status covering `preparing` and `in_progress`: a preparation has no questions and a session has all of them, so every read would branch on the status before trusting its rows, and the deferred position index could not exist on a table that holds rows with no position |
| 2. Positions checked only at the end of the transaction | `UNIQUE (quiz_id, position) DEFERRABLE INITIALLY DEFERRED` | Checking the index immediately: it cannot express the renumbering item 0021 needs, which moves two rows through the same position inside one transaction |
| 3. The `QuestionGenerator` port with one adapter per provider and a composite that fails over | `Generate(ctx, GenerationRequest) (GenerationResult, error)`, with `adapters/out/anthropic` and `adapters/out/openai` behind it and a `failover` composite that tries the primary and then the fallback | One adapter holding both SDKs behind a provider switch: it cannot report which provider answered without reaching inside itself, and ADR-0024 requires the cost row to record that; it also cannot be swapped per provider in a test |
| 4. The AI usage columns of `quizzes` | `ai_model text`, `ai_input_tokens integer`, `ai_output_tokens integer`, `ai_cost_usd numeric(10,6)`, all nullable, plus `CHECK (num_nulls(…) IN (0, 4))` and `CHECK (kind = 'new' OR ai_model IS NULL)` - the four move together, and only a `new` session carries them. Corrected during the build, with the user's decision: the shape first approved required the four on every `new` session, which forbids the session criterion 10 creates out of reused questions alone, with no provider called | A separate `ai_usage` table keyed by preparation: the preparation row is deleted the moment the session is born, so the cost of a failed preparation still has nowhere to live, and the table buys a join and answers nothing new |
| 5. The event name on the existing channel | `const QuizPreparationUpdated = "quiz_preparation.updated"`, carried by the `events` channel payload `{event, user_id, data}` the hub already decodes | A second PostgreSQL channel for session events: item 0012 door 1 fixed one channel for every kind precisely so a new kind needs no second `LISTEN`, and the front-end would need a second subscription |
| 6. The give-up deadline of the primary provider | one deadline per attempt, by requested count: `5: 30s, 10: 60s, 20: 120s` - the RNF-03 ceiling of that count | Twice the worst case ADR-0024 measured (30/75/95 s): at 10 questions the 75 s deadline sits past the 60 s the requirement allows, so the primary would still be trying after RNF-03 had already been missed |
| 7. One provider call per chosen PDF, run in parallel, with the 400.000-character budget split between them | `Generate(ctx, GenerationRequest)` carries exactly one `DocumentID` with that PDF's pages, and the worker fans out one call per chosen PDF and joins the answers. Found during the build: the schema ADR-0024 measured (`enunciado`, `alternativas`, `gabarito`, `explicacao`, `pagina_citada`) names no document, because the spike measured one PDF per call | One call carrying every chosen PDF, with a document field added to the schema: it asks the model to attribute each page to the right PDF among several, which is a failure mode the spike never measured, and it changes the schema whose numbers chose the provider - ADR-0024 fixes the prompt and the schema as measured, so a question whose `pagina_citada` cannot be tied to one PDF makes invariant 6 unverifiable |

- Nothing else in this change is hard to reverse: the prompt, the reuse ordering, the module
  layout and the Svelte component split are all settled in the diff.

## Criteria

### S1: O aluno pede a preparação e ela fica registrada (P1)

The POST exists, the gate of RF-25 holds, and the preparation and its job are born together.

**Acceptance Criteria**

1. WHEN the student posts `document_ids` of `ready` PDFs of the subject with `requested_count` 10 THEN the system SHALL answer `202` with the preparation in `running`, its `requested_count` and its `document_ids`, and SHALL leave exactly one `quiz_preparations` row and one job of the `quiz_preparation` queue, both written by the same transaction.
2. IF the subject already has a quiz in `in_progress` THEN the system SHALL answer `409 quiz_in_progress` and SHALL leave no new `quiz_preparations` row and no job.
3. IF the subject already has a preparation in `running` THEN the system SHALL answer `409 quiz_preparation_running` and SHALL leave no new `quiz_preparations` row and no job.
4. WHILE the subject holds a preparation in `failed` or in `exhausted` the system SHALL answer `202` to a new preparation and SHALL delete the old row in the same transaction.
5. IF any id of `document_ids` names a PDF that is not `ready`, or one of another subject, THEN the system SHALL answer `422 validation_failed` with the field `document_ids`.
6. IF `document_ids` is empty THEN the system SHALL answer `422 validation_failed` with the field `document_ids`.
7. IF `requested_count` is not 5, 10 or 20 THEN the system SHALL answer `422 validation_failed` with the field `requested_count`.
8. IF the `subject_id` is another student's, or nobody's, THEN the system SHALL answer `404 not_found`.
9. WHEN two preparations of the same subject arrive at the same time THEN the system SHALL create exactly one and SHALL answer `409 quiz_preparation_running` to the other.

**Independent test:** post a preparation over two ready PDFs and read the row and the job in the database; post a second one and read the `409`.

### S2: As questões são geradas e a sessão nasce inteira (P1)

The worker turns the preparation into a session of unseen questions, or into a notice.

**Acceptance Criteria**

10. WHEN the job runs and the chosen PDFs already hold at least `requested_count` unseen questions THEN the worker SHALL build the session from those questions and SHALL call no provider.
11. WHEN the chosen PDFs hold fewer unseen questions than `requested_count` THEN the worker SHALL ask the provider only for the difference and SHALL send it the statements of the questions those PDFs already have.
12. The generation calls of one preparation SHALL carry at most 400.000 characters of page text in total, taken round-robin by page across the chosen PDFs so every chosen PDF contributes, with one call per chosen PDF (door 7).
13. WHEN the provider answers THEN the worker SHALL discard every question that does not carry exactly 4 options, exactly one answer key, a non-empty explanation and a cited page number that exists in the PDF it was generated from.
14. WHEN the worker creates the session THEN it SHALL write the session, its questions and options, and its `quiz_questions` at positions 1 to n with no gap and no repetition, and SHALL delete the preparation and its chosen documents, all inside one transaction.
15. IF the material yields at least one unseen question but fewer than `requested_count` THEN the worker SHALL create the session with the ones that remain and SHALL keep `requested_count` as the student asked it.
16. IF the material yields no unseen question at all THEN the worker SHALL leave the preparation in `exhausted` and SHALL create no session.
17. IF a provider call reaches the deadline of its requested count - 30 s for 5 questions, 60 s for 10, 120 s for 20 - THEN the worker SHALL abandon that provider and SHALL ask the fallback.
18. IF the primary provider answers an error THEN the worker SHALL ask the fallback in the same attempt.
19. IF both providers fail THEN the job SHALL be retried up to 3 times and, with the attempts spent, the worker SHALL leave the preparation in `failed` and SHALL create no session.
20. IF the preparation no longer exists, or is no longer `running`, when the generation ends THEN the worker SHALL discard what it generated and SHALL finish the job writing no session.
21. WHEN a chosen PDF is deleted while the generation runs THEN the worker SHALL discard the questions of that PDF before creating the session.
22. WHILE a provider call is in flight the worker SHALL hold no database transaction open.
23. WHEN the worker creates the session of a `new` preparation THEN it SHALL record on that session the model that answered, the input tokens, the output tokens and the cost in dollars.
24. The system SHALL hold at most one session in `in_progress` per subject, and SHALL refuse the second with the partial unique index on `subject_id`.
25. WHEN the preparation produces a session, reaches `exhausted` or reaches `failed` THEN the worker SHALL emit `quiz_preparation.updated` on the `events` channel, inside the transaction that wrote that state.

**Independent test:** run the job with the fake generator (ADR-0017) over a subject with no question, and read the session, its 10 questions and the deleted preparation; then the same with a generator that fails, and read `failed`.

### S3: A disciplina responde o estado da sessão (P1)

The two reads T-06, T-07, T-08, M-02 and M-04 are built from.

**Acceptance Criteria**

26. WHEN the student reads a subject that has a preparation THEN `Subject.quiz_preparation` SHALL carry its `id`, `status`, `requested_count` and `document_ids`.
27. WHEN the student reads a subject that has a session in `in_progress` THEN `Subject.quiz_in_progress` SHALL carry its `id`, `kind`, `question_count`, `answered_count` and `remaining_count`.
28. WHILE a subject has neither a session in `in_progress` nor a preparation, `Subject.quiz_in_progress` and `Subject.quiz_preparation` SHALL both be null.
29. WHEN the student reads a subject THEN `Subject.quiz_count` SHALL count its sessions in every status.
30. WHEN the student lists subjects THEN `SubjectSummary.has_quiz_in_progress` SHALL be true for a subject with a session in `in_progress` or a preparation in `running`, and false for every other subject.
31. WHEN the student closes the notice of a preparation THEN the system SHALL answer `204` and SHALL remove that row.
32. IF the preparation is `running` when its removal is asked THEN the system SHALL answer `409 quiz_preparation_running` and SHALL keep the row.
33. IF the `quiz_preparation_id` is another student's, or nobody's, THEN the system SHALL answer `404 not_found`.

**Independent test:** read the subject in each of the four states (nothing, `running`, `failed`, session in progress) and compare the two fields.

### S4: T-07 Nova sessão (P2)

The student chooses the PDFs and the count, as frame `10:501` draws it.

**Acceptance Criteria**

34. WHEN the student opens T-07 of a subject with ready PDFs THEN the screen SHALL show every `ready` PDF checked with its page count, the counter "n de n PDFs", and the count 10 chosen among 5, 10 and 20, composed as frame `10:501` draws it.
35. WHILE T-07 is reading the subject's PDFs the screen SHALL hold waiting rows in place of the list, composed as frame `78:1083` draws it.
36. IF the subject has no `ready` PDF THEN T-07 SHALL show "Envie um PDF antes de criar uma sessão" with the shortcut to T-06, composed as frame `79:1134` draws it, and SHALL say to wait for the processing when at least one PDF is `processing`.
37. WHILE no PDF is checked T-07 SHALL keep "Criar sessão" disabled with "marque pelo menos um PDF" beside it, composed as frame `75:1041` draws it.
38. IF the subject's PDFs cannot be read THEN T-07 SHALL show "não foi possível carregar" and a "Tentar de novo" that reads them again, composed as frame `80:1168` draws it.
39. WHILE no PDF is checked the control frame `10:501` draws beside "De quais PDFs?" SHALL read "Marcar todos", and it SHALL read "Desmarcar todos" while at least one is checked.
40. WHEN the student confirms THEN "Criar sessão" SHALL carry the chosen count in its label and the screen SHALL go to T-08.
41. WHILE the subject has a PDF in `processing` or in `rejected` T-07 SHALL leave it out of the list.

**Independent test:** open T-07 for a subject with three ready PDFs and one processing, and read the list, the counter and the label.

### S5: T-08 Preparando a sessão (P2)

The screen the student waits on, and may leave.

**Acceptance Criteria**

42. WHILE the preparation is `running` T-08 SHALL show "Preparando n questões" with the loader, the progress bar and the note that the student may leave the screen, composed as frame `10:588` draws it.
43. WHEN the event says the preparation produced a session THEN T-08 SHALL go to T-06 of that subject.
44. WHEN the preparation reaches `exhausted` THEN T-08 SHALL show "Você já respondeu tudo o que estes PDFs rendem" with the three exits composed as frame `10:638` draws them, and SHALL keep "Refazer as que errei" disabled carrying "nenhuma questão a refazer".
45. IF the preparation reaches `failed` THEN T-08 SHALL show "não foi possível preparar a sessão" and a "Tentar de novo" that posts the same `document_ids` and `requested_count`, composed as frame `74:1008` draws it.
46. WHEN the student chooses "Escolher outros PDFs" THEN T-08 SHALL go to T-07 of that subject.
47. WHEN the student chooses "Enviar mais material" THEN T-08 SHALL go to T-06 of that subject.
48. WHEN T-08 opens its connection to the event channel THEN it SHALL read the subject once on that connection, so a preparation that finished while the channel was down is still shown.

**Independent test:** open T-08 with a `running` preparation and drive it to each of the three endings through the event channel.

### S6: T-06 mostra a preparação, e M-04 barra a segunda (P2)

The subject screen gains the preparation notices and the gate of RF-25.

**Acceptance Criteria**

49. WHILE the subject has a preparation in `running` T-06 SHALL show, in the session block frame `9:334` draws, "preparando a sessão" with the shortcut to T-08.
50. WHEN the preparation of an open T-06 reaches `failed` THEN the session block SHALL show "não foi possível preparar a sessão" with "Tentar de novo" and a "Fechar" that removes the preparation and the notice with it.
51. WHEN the preparation of an open T-06 reaches `exhausted` THEN the session block SHALL show the same three exits of T-08 and a "Fechar" that removes the preparation and the notice with it.
52. WHEN the student chooses "Nova sessão" on T-06 and the subject has neither a session in `in_progress` nor a preparation THEN the screen SHALL go to T-07.
53. WHEN the student chooses "Nova sessão" on T-06 and the subject has a preparation in `running` THEN M-04 SHALL open saying the session is being prepared, offering "Acompanhar", which goes to T-08, and "Cancelar", as `docs/wireframes.md` M-04 describes that variant.
54. WHEN the student chooses "Nova sessão" on T-06 and the subject has a session in `in_progress` THEN M-04 SHALL open naming how many of how many questions are left, composed as frame `16:908` draws it: the title, the sentence of what is left, "Retomar sessão" as the primary action, "Encerrar e criar outra" beneath it, and "Cancelar" as a link.
55. WHEN the student opens M-02 THEN its sentence SHALL count the subject's sessions from `Subject.quiz_count`.
56. WHILE the subject has no PDF at all T-06 SHALL keep the "Praticar" block out of the screen, as frame `31:1333` draws it.

**Independent test:** open T-06 with a `running` preparation, then with a `failed` one, then with a session in progress, and open "Nova sessão" in each.

### S7: A preparação é medida (P3)

What RNF-03, RNF-12 and RNF-14 are read from.

**Acceptance Criteria**

57. WHEN a preparation finishes THEN the worker SHALL record its duration labelled by requested count, and its result labelled session created, `failed` or `exhausted`.
58. WHEN the worker calls a provider THEN it SHALL record the input tokens, the output tokens and the cost of that call, and SHALL open a span for the call inside the job's trace.
59. The system SHALL keep the text of the pages and the content of the provider calls out of every log line and every span attribute.

**Independent test:** run one preparation with the fake generator and read the three metrics and the span from the test exporter.

## Out of scope

| Excluded | Why |
| --- | --- |
| Responder a questão (T-09, US-14 and US-15) | Item 0018. The backlog defers it there in so many words, so criterion 43 sends T-08 to T-06 and item 0018 replaces that transition with the automatic opening of T-09 |
| Retomar e encerrar a sessão (M-05, US-16 and US-17) | Item 0019. M-04's "Retomar sessão" and "Encerrar e criar outra" have no destination until it lands, so this item ships M-04's in-progress variant with its message and "Cancelar" only. Between the two items a session that was born can only be left, never ended |
| A sessão em andamento no bloco da T-06 | Item 0019, which owns "Retomar" and "Encerrar sessão". This item draws the session block only for the three preparation states |
| Refazer as que errei (M-07, `retry_question_count`, US-20) | Item 0023. T-08's third exit ships disabled, which is the behaviour the wireframe already prescribes for a student with nothing to refazer |
| Histórico de sessões (T-11, US-19) | Item 0022, which owns the link T-06 draws and the screen behind it |
| Apagar um PDF com sessão em andamento | Item 0021. This item only has to leave a deleted PDF out of a preparation's choice, which criterion 21 covers |
| Cancelar uma preparação em andamento | No criterion of US-13 offers it, and `docs/api-map.md` fixes `409 quiz_preparation_running` as the answer for the attempt |

## Assumptions

| Assumption | Chosen default | Rationale | Confirmed? |
| --- | --- | --- | --- |
| Where the cost of a preparation that failed is kept | nowhere in the database; only in the metrics | there is no session to hold it and the preparation row is deleted or closed by the student, which is what `docs/data-model.md` already records; ADR-0024 moved the provider, not the location | n |
| Which unseen questions are reused when the chosen PDFs hold more than `requested_count` | the oldest first, by `created_at` with the id as the tie-breaker | no requirement orders them, and an unordered read leaves the reuse count as the only thing a test can assert; it is the order the lists of RF-19 already use | n |
| Whether `quizzes.kind` accepts `retry` from the first migration | yes: both values and the `CHECK` of the AI columns are created now | `docs/data-model.md` fixes the enum, and adding a value later is a second migration over a table the pilot has already filled | n |
| Whether the questions worker is a Compose service of its own | yes, beside the PDFs worker | ADR-0008 fixed two worker processes and the reason (a burst of 60 s preparations must never delay the PDF a student is waiting for); its consequences already say the DEV environment raises both | n |

**Open questions:** none - the one below was answered while building, and is kept for the record.

| # | Kind | Question | Until answered |
| --- | --- | --- | --- |
| 1 | answered | Five states had no frame: T-07's loading, empty, nothing-checked and read-failed, and T-08's `failed`, and the `SessionCard` set had no `Status=Exhausted` variant. Drawing them needs MCP calls the Figma Starter plan does not grant, so the user asked for the browser to be used instead, and they were drawn there by hand: `78:1083`, `79:1134`, `75:1041`, `80:1168`, `74:1008` and the variant `83:1276`. M-04 needed nothing: the file does have a "Modais" page with all eight modals drawn, M-04 among them (`16:908`), so what this question first claimed - that no modal has a frame, which item 0013 recorded too - was wrong; only M-04's "sendo preparada" variant is undrawn, and it follows `docs/wireframes.md`. | Criteria 35, 36, 37, 38 and 45 now name their frame, so the `ui` profile compares every state of T-07 and T-08 with the design. Drawing them exposed four divergences, corrected in the code: `Acompanhar` is secondary, the `Failed` variant carries a line under its title, ghost actions come before the primary one, and T-07's loading state shows the waiting rows alone |

## Observable

| Surface | Decision | Landing |
| --- | --- | --- |
| screen T-07 | empty state | AC 36 |
| screen T-07 | loading state | AC 35 |
| screen T-07 | error state | AC 37, AC 38 |
| screen T-07 | unauthorised state | existing - the `(app)` layout already sends a student with no login session to T-02 |
| screen T-07 | density and ordering | AC 34, AC 41 - the ready PDFs in the order of RF-19, which the list already uses |
| screen T-07 | destructive action confirms | n/a - T-07 destroys nothing; it only posts a preparation |
| screen T-08 | empty state | AC 44 - the material exhausted is this screen's empty state |
| screen T-08 | loading state | AC 42 |
| screen T-08 | error state | AC 45 |
| screen T-08 | unauthorised state, density and ordering | n/a - one message and up to three buttons, with no list to order, behind the same `(app)` layout |
| screen T-08 | destructive action confirms | n/a - "Tentar de novo" creates a preparation; nothing on this screen destroys |
| screen T-06 | loading, error and empty states of the session block | AC 49, AC 50, AC 51, AC 56 |
| screen T-06 | destructive action confirms | AC 50, AC 51 - "Fechar" removes a notice with nothing behind it to lose, the same answer item 0013 gave for a refused PDF |
| modal M-04 | what it says and which actions it offers in each variant | AC 53, AC 54 |
| modal M-02 | the count its sentence carries | AC 55 |
| API `POST /api/subjects/{subject_id}/quiz_preparations` | error shape and codes | AC 2, AC 3, AC 5, AC 6, AC 7, AC 8 |
| API `DELETE /api/quiz_preparations/{quiz_preparation_id}` | error shape and codes | AC 32, AC 33 |
| API both new routes | who may call them | AC 8, AC 33 - the id of another student answers `404`, and the isolation test of RNF-18 picks a new route up from the contract |
| API both new routes | versioning, rate limits | n/a - ADR-0002 versions the whole contract at once, and no route of the product is throttled; only the login and the error capture are |
| job `quiz_preparation` | output format and verbosity | AC 57, AC 58 - a job writes no console output; what it reports are the metrics and the span |
| job `quiz_preparation` | every flag and its default | n/a - the job carries one argument, the preparation id, like every other job of ADR-0008 |
| job `quiz_preparation` | exit codes, and what it prints when it fails halfway | AC 19, AC 20 - River decides the retry and the discarded job, and the preparation's state is what the student sees |
| event `quiz_preparation.updated` | the payload shape and who receives it | AC 25 and door 5 - the channel payload the hub already decodes, delivered to the connections of one student |
| document someone reads | the three "em aberto" lines of the sequence diagram, and ADR-0024's open bullet | the `Impact` row "docs" - both are answered by this item, in the same change |
| collection being organised | grouping, naming, ordering, duplicates | n/a - nothing is regrouped; the PDF list and the subject list keep the grouping and the order of RF-19 |

## Sources

- `docs/backlog/0017-preparar-sessao.md` - the delivery, what it defers to 0018, and the four "Pronto quando" lines.
- US-13 in `docs/user-stories.md` - the twelve acceptance criteria, including the one this item cannot close alone (the first question, which is 0018).
- `docs/sequence-diagrams.md#preparar-sessão-us-13` - the order of the writes, the two transactions, and the three lines it left open for the AI provider's ADR.
- `docs/domain-model.md` - the preparation's state machine and invariants 5, 6, 8, 9, 10, 11 and 12, which the indexes of doors 1, 2 and 4 carry.
- `docs/data-model.md` - the dictionary of the five tables, and the sentence that keeps the AI cost on `quizzes`.
- `docs/api-map.md#sessão-de-questões`, `#recursos` and `#estados-das-telas` - the two routes, the fields each resource gains, and the response behind every unhappy state.
- ADR-0024 - the primary and the fallback, the 32.000-token output reserve, the 10 queue slots, and the give-up deadline it delegates to this item (door 6).
- ADR-0008 (rules 1, 2 and 5, and the two worker processes), ADR-0015 (the metrics, and what never reaches a log), ADR-0017 (the fake generator; the AI is never called in a test), ADR-0018 with item 0012 door 1 (one channel for every event).
- Figma `XDERoAhkZwIy6XKTCa31Tk`, frames `10:501` (T-07), `10:588` and `10:638` (T-08), `9:334` and `31:1333` (T-06) on the "Telas" page, and `16:908` (M-04) on the "Modais" page, which `CLAUDE.md`'s frame list does not mention because it indexes only the "Telas" page - **binding**: how each screen is composed. Read as the page structure of `4:2` in one call; the component variants behind the instances are read at the checks step (L-001).
