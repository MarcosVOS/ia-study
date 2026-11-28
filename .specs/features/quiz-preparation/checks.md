# 0017 Preparar sessão checks

Profile: ui
Plan: `.specs/features/quiz-preparation/plan.md`

77 checks in 7 slices · 7 one-way doors · 0 open

The open question of the plan is closed: the five states with no frame were drawn in the
browser, and each check below names its frame by node id. They are `75:1041` (T-07 · nada
marcado), `78:1083` (T-07 · carregando), `79:1134` (T-07 · sem PDF pronto), `80:1168` (T-07 ·
falha ao carregar) and `74:1008` (T-08 · falha na geração), plus the `Status=Exhausted`
variant (`83:1276`) the `SessionCard` set did not have. M-04 needed no frame: the file's
"Modais" page already draws it (see below). Drawing them found four places where the screens
did not compose as the design system draws them, and the code was corrected to the frames:
`Acompanhar` is a secondary action, the `Failed` variant carries the line "Nenhuma questão
foi gerada. Tente de novo." under its title, every variant puts its ghost actions before the
primary one, and T-07's loading state shows the waiting rows alone, without the rest of the
card.

Round 1 of the verification failed, and these were corrected after it, with its findings:

- The hub refused every name but `document.updated`, so `quiz_preparation.updated` never
  reached a browser: door 5 was unproven and AC 25's delivery half did not hold. The hub now
  carries both names.
- Four proofs named tests that do not exist, and `go test -run` on a pattern matching nothing
  exits 0, so C25, C31 and C74 were green over nothing: `TestNotify/document_updated`,
  `TestNotify/unknown_event`, `TestNotifyQuizPreparationUpdated` and
  `TestQuizPreparationJob/last_attempt` are written now.
- C22 claimed the three deadline values its proof never asserts; the values are C23's claim
  and are named there, and the coverage row points at C23.
- C65 asserted the opposite of frame `9:334`: "Nova sessão" is secondary and carries the plus.
- The coverage table gained the two sets it never had a row for - the result counter's three
  values and the job's attempt bound - and both are proven now.
- The `401` of all four routes was mapped to C12, which claims the `404` of another student's
  id. C76 is the check that names what proves it: the contract's own security test.

Round 3 passed all 76 checks and found one thing none of the three rounds' enumerations
covered, because they swept labels, counts, order, icons and arrangement but never type:
`.heading-h3` was named on six elements of this item and defined nowhere, so three
`SessionCard` titles, T-06's "Praticar" and T-07's two headings rendered the browser's
default instead of `Heading/H3 · 17/24`. The rule is in `app.css` now, read from the Figma
style itself, and C77 is the check that fails when a screen names a text style the system
does not define.

Round 2 failed on four findings, all corrected here:

- The `SessionCard` was still a column: `flex: 1 1 100%` on the line under the title gave it
  a whole flex line at every width, so the actions could never sit beside the text. The card
  is now a text region and an actions region, measured in a browser at the design's 880 px as
  one row with the actions at the right end. `regions()` joins `arrangement()` in the testing
  helper, because a flat document-order list cannot tell one row from the same elements
  stacked, and C61 asserts it for all three variants.
- The `Failed` variant's primary carries the rotate icon, which the code did not render.
- The `Preparing` variant writes "As questões estão sendo geradas a partir dos seus PDFs.",
  with no count. The code wrote the count and the test fixed that wording as the expectation;
  nothing required it, so the design decides and the count stays on T-08, which the block's
  own "Acompanhar" leads to.
- C31 claimed that a transaction which rolls back emits nothing, and only the other event
  name was ever exercised under a rollback. `TestNotifyQuizPreparation` settles both halves
  against a real PostgreSQL.

Four findings were corrections to the screens, not to the checks: T-08 draws a progress bar
while running, no state of T-08 draws a "Fechar", the arrangement helper could not see an icon
while two checks claim to compare them, and the `SessionCard` variants are rows, not columns.

C30 was corrected before the code that closes it, with the user's decision: it asked the
database to refuse a `new` session with the four AI columns null, which forbids the session
criterion 10 creates out of reused questions alone, with no provider called. The four now move
together and only a `new` session carries them, and `docs/data-model.md` and door 4 say so.

C11, C19 and C30 were corrected before the code that closes them: their proofs named the
postgres adapter's package, and what they claim is a constraint the migration creates, settled
where `docs/data-model.md`'s other tables are settled - the migrations package.

C68's proof was corrected to the test that settles it: M-02's sentence counts the PDFs
and the sessions in one line, so the count this item adds is asserted by the test item
0014 already wrote for that sentence, extended with the session cases, rather than by a
second test asserting the same line.

C66 and C67 were corrected before the code that closes them, and so was the plan's open
question: the Figma file does have a "Modais" page with all eight modals drawn, M-04 among
them (`16:908`), which `CLAUDE.md`'s frame list does not mention because it indexes only
the "Telas" page. So C67 compares the in-progress variant with that frame, and only the
"sendo preparada" variant, which the frame does not draw, stays on the wireframe.

C70 to C73 were corrected before the code that closes them: their proofs named the
service's package, and the metrics and the span of a job are the worker's, recorded where
the job runs - `adapters/in/jobs`, beside the duration metric of item 0011.

C32 was corrected before the code that closes it: it asked the DEV environment to
prepare a session end to end, which would call a real provider over the network - and
ADR-0017 fixes that the AI is never called in a test. What a job does with a preparation
is proven with the fake generator (C13 to C21, C25 to C31); what the DEV proof keeps is
the half only the real environment can settle: that the second worker process of ADR-0008
exists, serves that queue with the slots of ADR-0024, and refuses to start without the
provider configuration.

C22 and C24 were corrected before the code that closes them: their proofs named the
service's package, and what they claim is the composite's behaviour - the deadline of door
6 and the switch to the reserve - which door 3 puts in `adapters/out/ai`. The deadline is
proven there twice: that it ends the primary's turn, and that it is per provider and not
for the pair.

C34 and C35 were corrected before the code that closes them: they asked `remaining_count` to
leave out a reported question and to sit beside an `answered_count` above zero, and neither
`answers` nor `reports` exists until items 0018 and 0020 create them - the plan's `Out of
scope` defers answering to 0018. So C34 now states the counts this item can reach, and C35
keeps the mutation the pair was reaching for, at the same place: the counts are the session's
own and not the subject's. **Leaving a reported question out of `remaining_count` is item
0020's obligation**, and the count is written here so that item has one place to change.

## Checks

Grouped by the plan's slices; numbering runs across the whole feature.

### S1 - o aluno pede a preparação e ela fica registrada · 9 files · 118 KB · ~30k

**C1** - A preparation over two `ready` PDFs answers `202` with `status` `running`, the `requested_count` asked and the two `document_ids` (AC 1)
Proof: `go -C api test ./internal/adapters/in/http -run 'TestCreateQuizPreparation/accepted' -count=1`

**C2** - That same request leaves exactly one `quiz_preparations` row, two `quiz_preparation_documents` rows and one `river_job` of the `quiz_preparation` queue, and a transaction that fails leaves none of the four (AC 1, ADR-0008 rule 1)
Proof: `go -C api test ./internal/app/quiz -run 'TestPrepare/writes_the_row_and_the_job' -count=1`
Proof: `go -C api test ./internal/app/quiz -run 'TestPrepare/a_failed_transaction_leaves_nothing' -count=1`

**C3** - A subject that already holds a quiz in `in_progress` answers `409 quiz_in_progress`, and the attempt leaves no new row and no job (AC 2, RF-25)
Proof: `go -C api test ./internal/adapters/in/http -run 'TestCreateQuizPreparation/quiz_in_progress' -count=1`

**C4** - A subject that already holds a preparation in `running` answers `409 quiz_preparation_running`, and the attempt leaves no new row and no job (AC 3, RF-25)
Proof: `go -C api test ./internal/adapters/in/http -run 'TestCreateQuizPreparation/preparation_running' -count=1`

**C5** - A preparation in `failed`, and one in `exhausted`, each answer `202` to a new preparation and the old row is gone after the commit (AC 4, invariant 8)
Proof: `go -C api test ./internal/app/quiz -run 'TestPrepare/replaces_the_old_notice' -count=1`

**C6** - A `document_id` of a PDF in `processing`, one of a `rejected` PDF, one of another subject of the same student and one nobody has each answer `422 validation_failed` with the field `document_ids` (AC 5, invariant 2)
Proof: `go -C api test ./internal/adapters/in/http -run 'TestCreateQuizPreparation/document_ids_refused' -count=1`

**C7** - An empty `document_ids` answers `422 validation_failed` with the field `document_ids` (AC 6)
Proof: `go -C api test ./internal/adapters/in/http -run 'TestCreateQuizPreparation/no_document' -count=1`

**C8** - A `requested_count` of 0, 1, 7, 15 and 21 each answer `422 validation_failed` with the field `requested_count`, and 5, 10 and 20 are accepted (AC 7, RF-20, invariant 10)
Proof: `go -C api test ./internal/adapters/in/http -run 'TestCreateQuizPreparation/requested_count' -count=1`

**C9** - The `subject_id` of another student, and one nobody has, both answer `404 not_found` (AC 8, RF-39)
Proof: `go -C api test ./internal/adapters/in/http -run 'TestCreateQuizPreparation/not_found' -count=1`

**C10** - Two preparations of the same subject sent at the same time leave exactly one row: one answers `202`, the other `409 quiz_preparation_running`, with the two requests forced to interleave between the read and the write (AC 9, concurrency, L-020)
Proof: `go -C api test ./internal/app/quiz -run 'TestPrepareRaces' -count=1`

**C11** - `quiz_preparations` refuses a second row for the same `subject_id` with the unique index, and `quizzes` refuses a second `in_progress` for the same `subject_id` with the partial one, both asserted against the database (door 1, AC 24, invariant 8)
Proof: `go -C api test ./migrations -run 'TestQuizzesMigrationIndexes/invariant_8' -count=1`
Proof: `go -C api test ./migrations -run 'TestQuizzesMigrationConstraints/preparation' -count=1`
Proof: `go -C api test ./migrations -run 'TestQuizzesMigrationConstraints/session' -count=1`

**C12** - The two new operations answer `404 not_found` for an id of another student in the contract's own isolation test, which builds their requests from the contract (AC 8, AC 33, RNF-18)
Proof: `go -C api test ./internal/adapters/in/http -run 'TestContractIsolation' -count=1`

**C76** - The two new operations and the two that grew answer `401 unauthenticated` without a session, in the contract's own security test, which builds a request for every operation the contract declares (AC 8, RNF-18)
Proof: `go -C api test ./internal/adapters/in/http -run 'TestContractSecurity' -count=1`

**C77** - Every text style a screen names is a class `app.css` defines, and the three published headings carry the values of the Figma styles, `Heading/H3` among them: `600 17px/24px` in the sans, which the six elements of this item name (L-030)
Proof: `npm --prefix web test -- -t "every text style a screen names is defined by the design system"`
Proof: `npm --prefix web test -- -t "the headings carry the size the design system gives them"`

### S2 - as questões são geradas e a sessão nasce inteira · 13 files · 104 KB · ~26k

**C13** - With the chosen PDFs already holding 12 unseen questions and 10 asked, the worker creates the session from 10 of them and the fake generator is never called (AC 10)
Proof: `go -C api test ./internal/app/quiz -run 'TestRun/reuses_without_generating' -count=1`

**C14** - With 4 unseen questions held and 10 asked, the generator is asked for 6 and receives the statements of every question those PDFs already have (AC 11)
Proof: `go -C api test ./internal/app/quiz -run 'TestRun/asks_only_for_the_difference' -count=1`

**C15** - The reuse takes the oldest unseen questions first, by `created_at` with the id as the tie-breaker (plan assumption)
Proof: `go -C api test ./internal/app/quiz -run 'TestRun/reuses_the_oldest_first' -count=1`

**C16** - The page text sent is cut at 400.000 characters in total, each chosen PDF contributes pages of its own, and each is asked for in its own call, so the page a question cites belongs to a known PDF (AC 12, door 7)
Proof: `go -C api test ./internal/app/quiz -run 'TestGenerationInput/cuts_at_the_budget' -count=1`
Proof: `go -C api test ./internal/app/quiz -run 'TestGenerationInput/every_document_contributes' -count=1`
Proof: `go -C api test ./internal/app/quiz -run 'TestGenerationInput/one_call_per_document' -count=1`

**C17** - A generated question with 3 options, one with 5, one with no answer key, one with two answer keys, one with an empty explanation and one citing a page the PDF does not have are each discarded, and a well-formed one is kept (AC 13, invariants 5 and 6)
Proof: `go -C api test ./internal/app/quiz -run 'TestValidate' -count=1`

**C18** - The session, its questions, its options and its `quiz_questions` are written and the preparation and its chosen documents are deleted by one transaction: a failure at the last write leaves no session and the preparation still `running` (AC 14, invariant 9)
Proof: `go -C api test ./internal/app/quiz -run 'TestRun/creates_the_session_in_one_transaction' -count=1`
Proof: `go -C api test ./internal/app/quiz -run 'TestRun/a_failed_write_leaves_the_preparation_running' -count=1`

**C19** - The `quiz_questions` of a new session hold positions 1 to n with no gap and no repetition, and the database refuses a repeated position inside the same session (AC 14, invariant 11, door 2)
Proof: `go -C api test ./internal/app/quiz -run 'TestRun/positions_are_dense' -count=1`
Proof: `go -C api test ./migrations -run 'TestQuizzesMigrationIndexes/positions_are_deferred' -count=1`

**C20** - With 4 questions available and 10 asked, the session is created with 4 `quiz_questions` and `requested_count` stays 10 (AC 15, RF-23)
Proof: `go -C api test ./internal/app/quiz -run 'TestRun/fewer_than_asked' -count=1`

**C21** - With no unseen question available and none generated, the preparation ends `exhausted` and no `quizzes` row exists (AC 16, RF-23)
Proof: `go -C api test ./internal/app/quiz -run 'TestRun/exhausted' -count=1`

**C22** - A primary that has not answered when the deadline passes is abandoned and the fallback is asked, with the deadline given to the call by the test; the three values that deadline takes are C23's claim, asserted over the table itself (AC 17, door 6)
Proof: `go -C api test ./internal/adapters/out/ai -run 'TestFailover/deadline' -count=1`
Proof: `go -C api test ./internal/adapters/out/ai -run 'TestFailover/deadline_applies_to_each_provider' -count=1`

**C23** - The three deadlines come from one table keyed by requested count - 30 s for 5 questions, 60 s for 10 and 120 s for 20 - and a count with no entry is refused instead of silently falling back to a default (door 6)
Proof: `go -C api test ./internal/app/quiz -run 'TestDeadlines' -count=1`

**C24** - A primary that answers an error is followed by the fallback inside the same attempt, and the questions the fallback answers are the ones written (AC 18, L-021)
Proof: `go -C api test ./internal/adapters/out/ai -run 'TestFailover/primary_error' -count=1`

**C25** - With both providers failing, the job is retried and the third attempt leaves the preparation `failed` with no session; the first two attempts leave it `running` (AC 19, ADR-0008 rule 5, RF-24)
Proof: `go -C api test ./internal/app/quiz -run 'TestRun/both_providers_fail' -count=1`
Proof: `go -C api test ./internal/adapters/in/jobs -run 'TestQuizPreparationJob/last_attempt' -count=1`

**C26** - A preparation deleted while the generation ran, and one already moved out of `running`, each leave the job finished with no session written and the generated questions discarded (AC 20)
Proof: `go -C api test ./internal/app/quiz -run 'TestRun/preparation_gone' -count=1`
Proof: `go -C api test ./internal/app/quiz -run 'TestRun/preparation_not_running' -count=1`

**C27** - A chosen PDF deleted while the generation ran has its generated questions discarded, and the session is created from the questions of the PDFs that remain (AC 21, US-12)
Proof: `go -C api test ./internal/app/quiz -run 'TestRun/a_chosen_pdf_was_deleted' -count=1`

**C28** - No database transaction is open while the generator runs: the generator records that its call saw no transaction holding the preparation's row, and a second connection can read and write the subject during the call (AC 22, ADR-0008 rule 2)
Proof: `go -C api test ./internal/app/quiz -run 'TestRun/holds_no_transaction_while_generating' -count=1`

**C29** - The session of a `new` preparation carries `ai_model` naming the provider that answered, the input and output tokens and `ai_cost_usd`, with the fallback's model written when the fallback answered (AC 23, ADR-0024)
Proof: `go -C api test ./internal/app/quiz -run 'TestRun/records_the_ai_usage' -count=1`
Proof: `go -C api test ./internal/app/quiz -run 'TestRun/records_the_fallback_model' -count=1`

**C30** - The database refuses a session carrying some but not all of the four AI columns, and refuses a `retry` session carrying any of them; it accepts a `new` session with the four filled and a `new` session with the four null, which is the one born of reused questions alone (door 4, AC 10)
Proof: `go -C api test ./migrations -run 'TestQuizzesMigrationConstraints/ai_usage' -count=1`

**C31** - A session created, a preparation left `exhausted` and one left `failed` each emit `quiz_preparation.updated` on the `events` channel, and a transaction that rolls back emits nothing (AC 25, ADR-0018)
Proof: `go -C api test ./internal/app/quiz -run 'TestRun/notifies_each_ending' -count=1`
Proof: `go -C api test ./internal/app/events -run 'TestNotifyQuizPreparationUpdated' -count=1`
Proof: `go -C api test ./internal/adapters/out/postgres -run 'TestNotifyQuizPreparation/rollback' -count=1`

**C32** - The DEV environment raises the worker of questions as a process of its own, serving only the `quiz_preparation` queue with the 10 slots of ADR-0024, and a worker that serves that queue with no provider configuration refuses to start instead of taking a job it cannot finish (door 3, ADR-0008, ADR-0024)
Proof: `tests/dev/dev_env_test.sh worker_serves_quiz_preparation_queue`
Proof: `tests/dev/dev_env_test.sh worker_questions_refuses_without_a_key`
Proof: `go -C api test ./internal/config -run 'TestLoadWorker/quiz_preparation_needs_a_provider_key' -count=1`

**C74** - With the second event name added, the hub still delivers `document.updated` to the student's open connections, delivers `quiz_preparation.updated`, and still refuses a name it does not know without taking the next event down (door 5, item 0012 door 1)
Proof: `go -C api test ./internal/app/events -run 'TestNotify/document_updated' -count=1`
Proof: `go -C api test ./internal/app/events -run 'TestNotify/unknown_event' -count=1`

### S3 - a disciplina responde o estado da sessão · 8 files · 136 KB · ~34k

**C33** - A subject with a preparation answers `Subject.quiz_preparation` with its id, `status`, `requested_count` and `document_ids` (AC 26)
Proof: `go -C api test ./internal/adapters/in/http -run 'TestGetSubject/with_a_preparation' -count=1`

**C34** - A subject with a session in `in_progress` answers `Subject.quiz_in_progress` with its id, `kind`, `question_count`, `answered_count` and `remaining_count`, counted from the rows and never stored; while no answer and no report can exist, `answered_count` is 0 and `remaining_count` equals `question_count` (AC 27)
Proof: `go -C api test ./internal/adapters/in/http -run 'TestGetSubject/with_a_session' -count=1`

**C35** - The counts of `quiz_in_progress` are the session's own: with two sessions of different sizes in the same subject, each answers the number of its own `quiz_questions`, so a count that reached the subject's questions instead of the session's fails (AC 27)
Proof: `go -C api test ./internal/adapters/out/postgres -run 'TestSubjectQuizCounts/counts_the_session_not_the_subject' -count=1`

**C36** - A subject with neither answers both fields null (AC 28)
Proof: `go -C api test ./internal/adapters/in/http -run 'TestGetSubject/with_neither' -count=1`

**C37** - `Subject.quiz_count` counts the subject's sessions in `in_progress` and in `completed`, and counts no session of another subject (AC 29)
Proof: `go -C api test ./internal/adapters/out/postgres -run 'TestSubjectQuizCounts/counts_every_status' -count=1`

**C38** - `SubjectSummary.has_quiz_in_progress` is true with a session in `in_progress`, true with a preparation in `running`, and false with a preparation in `failed`, in `exhausted` and with neither (AC 30)
Proof: `go -C api test ./internal/adapters/in/http -run 'TestListSubjects/has_quiz_in_progress' -count=1`

**C39** - Closing the notice of a `failed` preparation answers `204` and removes the row, and a second close answers `404 not_found` (AC 31, idempotency)
Proof: `go -C api test ./internal/adapters/in/http -run 'TestDeleteQuizPreparation/closes_the_notice' -count=1`

**C40** - Closing a preparation in `running` answers `409 quiz_preparation_running` and the row is still there afterwards (AC 32)
Proof: `go -C api test ./internal/adapters/in/http -run 'TestDeleteQuizPreparation/running' -count=1`

**C41** - The `quiz_preparation_id` of another student, and one nobody has, both answer `404 not_found` (AC 33, RF-39)
Proof: `go -C api test ./internal/adapters/in/http -run 'TestDeleteQuizPreparation/not_found' -count=1`

**C75** - With `has_quiz_in_progress` added to the summary, the subject list still answers `400 invalid_cursor` for a cursor it cannot read, and still answers `200` with the page for a valid one (AC 30, ADR-0014)
Proof: `go -C api test ./internal/adapters/in/http -run 'TestListSubjects/invalid_cursor' -count=1`

**C42** - The generated Go server and the TypeScript types match `openapi.yaml` after the two routes and the four fields are added, and the contract lints (plan `Surface`, ADR-0010)
Proof: `make check-generated`
Proof: `npx --yes @redocly/cli@2.71.0 lint openapi.yaml`

### S4 - T-07 Nova sessão · 6 files · 76 KB · ~19k

**C43** - T-07 of a subject with three `ready` PDFs shows the three checked, each with its page count, the counter "3 de 3 PDFs", and 10 selected among 5, 10 and 20 (AC 34)
Proof: `npm --prefix web test -- -t "T-07 opens with every ready PDF chosen and 10 questions"`

**C44** - T-07's arrangement, in document order with each control's kind and visible text, is the one frame `10:501` draws, including the icon of every action (AC 34, L-025)
Proof: `npm --prefix web test -- -t "T-07 is arranged as the design draws it"`

**C45** - While the PDFs are being read T-07 shows waiting rows and no PDF list (AC 35, frame `78:1083`)
Proof: `npm --prefix web test -- -t "T-07 waits for the PDFs"`

**C46** - A subject with no `ready` PDF shows "Envie um PDF antes de criar uma sessão" with the shortcut to T-06, and with a PDF in `processing` it also says to wait for the processing (AC 36, frame `79:1134`)
Proof: `npm --prefix web test -- -t "T-07 asks for a PDF before a session"`
Proof: `npm --prefix web test -- -t "T-07 says to wait for the processing"`

**C47** - With no PDF checked, "Criar sessão" is disabled and "marque pelo menos um PDF" is beside it; checking one enables it again (AC 37, frame `75:1041`)
Proof: `npm --prefix web test -- -t "T-07 refuses to create a session with no PDF"`

**C48** - A read that fails shows "não foi possível carregar" and a "Tentar de novo" that reads the PDFs again (AC 38, frame `80:1168`)
Proof: `npm --prefix web test -- -t "T-07 reports a read that failed"`

**C49** - The control reads "Desmarcar todos" while at least one PDF is checked and "Marcar todos" while none is, and each press switches every row (AC 39)
Proof: `npm --prefix web test -- -t "T-07 marks and unmarks every PDF"`

**C50** - "Criar sessão (10)" carries the chosen count, it changes to "Criar sessão (20)" when 20 is chosen, and confirming posts the chosen ids and count and goes to T-08 (AC 40)
Proof: `npm --prefix web test -- -t "T-07 carries the chosen count into the button"`
Proof: `npm --prefix web test -- -t "T-07 creates the preparation and goes to T-08"`

**C51** - A PDF in `processing` and one in `rejected` are both absent from T-07's list, while a `ready` one is there (AC 41, US-13)
Proof: `npm --prefix web test -- -t "T-07 lists only the ready PDFs"`

### S5 - T-08 Preparando a sessão · 4 files · 28 KB · ~7k

**C52** - While `running`, T-08 shows "Preparando 10 questões", the loader, the progress bar and the note that the student may leave the screen (AC 42)
Proof: `npm --prefix web test -- -t "T-08 says what is being prepared"`

**C53** - T-08's arrangement in `running` is the one frame `10:588` draws, and in `exhausted` the one frame `10:638` draws, each in document order with its icons (AC 42, AC 44, L-025)
Proof: `npm --prefix web test -- -t "T-08 is arranged as the design draws it"`

**C54** - When the event says a session was created, T-08 goes to T-06 of that subject (AC 43)
Proof: `npm --prefix web test -- -t "T-08 follows the session that was created"`

**C55** - In `exhausted`, T-08 shows "Você já respondeu tudo o que estes PDFs rendem" and the three exits, with "Refazer as que errei" disabled carrying "nenhuma questão a refazer" (AC 44)
Proof: `npm --prefix web test -- -t "T-08 offers three ways out of exhausted material"`

**C56** - In `failed`, T-08 shows "não foi possível preparar a sessão" and a "Tentar de novo" that posts the same ids and count (AC 45, frame `74:1008`)
Proof: `npm --prefix web test -- -t "T-08 reports a generation that failed"`
Proof: `npm --prefix web test -- -t "T-08 tries the same preparation again"`

**C57** - "Escolher outros PDFs" goes to T-07 of that subject (AC 46)
Proof: `npm --prefix web test -- -t "T-08 goes back to choosing PDFs"`

**C58** - "Enviar mais material" goes to T-06 of that subject (AC 47)
Proof: `npm --prefix web test -- -t "T-08 goes back to the subject for more material"`

**C59** - T-08 reads the subject once on each connection it opens to the event channel, so a preparation that ended while the channel was down is shown on the next connection (AC 48, ADR-0018)
Proof: `npm --prefix web test -- -t "T-08 reads the subject on every connection"`

### S6 - T-06 mostra a preparação, e M-04 barra a segunda · 7 files · 70 KB · ~18k

**C60** - With a preparation in `running`, T-06's session block shows "preparando a sessão" and a shortcut to T-08 (AC 49, frame `9:334` instance `9:388`, `SessionCard` `Status=Preparing`, L-001)
Proof: `npm --prefix web test -- -t "T-06 shows the preparation under way"`

**C61** - The session block uses the `SessionCard` variant of each state: `Status=Preparing` while `running`, `Status=Failed` on `failed` and `Status=Exhausted` on `exhausted` (AC 49, AC 50, AC 51, L-001)
Proof: `npm --prefix web test -- -t "SessionCard draws each state as the design draws it"`

**C62** - A preparation that reaches `failed` while T-06 is open shows "não foi possível preparar a sessão" with "Tentar de novo", without the screen being reloaded (AC 50)
Proof: `npm --prefix web test -- -t "T-06 hears the preparation fail"`

**C63** - A preparation that reaches `exhausted` while T-06 is open shows the same three exits of T-08 (AC 51)
Proof: `npm --prefix web test -- -t "T-06 hears the material run out"`

**C64** - "Fechar" on a `failed` notice and on an `exhausted` one each delete the preparation and take the block off the screen, and a delete that fails leaves the notice with "não foi possível" (AC 50, AC 51, L-022)
Proof: `npm --prefix web test -- -t "T-06 closes the preparation notice"`
Proof: `npm --prefix web test -- -t "T-06 reports a notice it could not close"`

**C65** - With neither a session nor a preparation, "Nova sessão" goes to T-07, drawn as frame `9:334` draws it: a secondary action carrying the plus, beside "Refazer as que errei" (AC 52)
Proof: `npm --prefix web test -- -t "T-06 leads to a new session"`

**C66** - With a preparation in `running`, "Nova sessão" opens M-04 saying the session is being prepared, offering "Acompanhar", which goes to T-08, and "Cancelar", and the route is never called (AC 53; the variant frame `16:908` does not draw, described by `docs/wireframes.md` M-04)
Proof: `npm --prefix web test -- -t "M-04 offers to follow the preparation"`

**C67** - With a session in `in_progress`, "Nova sessão" opens M-04 naming how many of how many questions are left, with "Retomar sessão" as the primary action, "Encerrar e criar outra" beneath it and "Cancelar" as a link holding the initial focus, composed as frame `16:908` draws it (AC 54, L-001)
Proof: `npm --prefix web test -- -t "M-04 names what is left of the session"`

**C68** - M-02's sentence counts the subject's sessions from `quiz_count`, reading "5 PDFs e 8 sessões" where the counts are 5 and 8, and keeping its waiting line while the count is unknown (AC 55)
Proof: `npm --prefix web test -- -t "M-02 counts what the delete takes"`

**C69** - A subject with no PDF shows no "Praticar" block, and the block appears once a PDF is there (AC 56, frame `31:1333`)
Proof: `npm --prefix web test -- -t "T-06 holds back Praticar until a PDF is there"`

### S7 - a preparação é medida · 4 files · 32 KB · ~8k

**C70** - A preparation that ends records its duration labelled by requested count, with one observation per run (AC 57, RNF-03)
Proof: `go -C api test ./internal/adapters/in/jobs -run 'TestMetrics/duration' -count=1`

**C71** - The result counter records `created` for a session, `failed` for a failure and `exhausted` for exhausted material, each by value and not only by label name (AC 57, RNF-12, L-029)
Proof: `go -C api test ./internal/adapters/in/jobs -run 'TestMetrics/result' -count=1`

**C72** - A provider call records its input tokens, its output tokens and its cost, and runs inside a span whose parent is the job's span (AC 58, RNF-14, ADR-0015)
Proof: `go -C api test ./internal/adapters/in/jobs -run 'TestMetrics/tokens_and_cost' -count=1`
Proof: `go -C api test ./internal/adapters/in/jobs -run 'TestMetrics/span_is_a_child_of_the_job' -count=1`

**C73** - No log line and no span attribute of a preparation carries the text of a page, the prompt or the provider's answer (AC 59, ADR-0015)
Proof: `go -C api test ./internal/adapters/in/http -run 'TestSecretsNotInTelemetry' -count=1`
Proof: `go -C api test ./internal/adapters/in/jobs -run 'TestPreparationKeepsTheMaterialOutOfTelemetry' -count=1`

## Coverage

| Set (size) | Member -> proof | Unproven |
| --- | --- | --- |
| `POST /api/subjects/{subject_id}/quiz_preparations` statuses (5) | 202 C1 · 401 C76 · 404 C9 · 409 C3 and C4 · 422 C6, C7 and C8 | - |
| `DELETE /api/quiz_preparations/{quiz_preparation_id}` statuses (4) | 204 C39 · 401 C76 · 404 C41 · 409 C40 | - |
| `GET /api/subjects/{subject_id}` statuses (3) | 200 C33 and C34 · 401 C76 · 404 C9 | - |
| `GET /api/subjects` statuses (3) | 200 C38 · 400 C75 · 401 C76 | - |
| `GET /api/events` frame names (2) | `document.updated` C74 · `quiz_preparation.updated` C31 and C74 | - |
| the hub's dispatch over a notification's name (3) | `document.updated` C74 · `quiz_preparation.updated` C31 and C74 · a name it does not know C74 | - |
| the two `409` codes of the gate (2) | `quiz_in_progress` C3 · `quiz_preparation_running` C4 | - |
| `422` fields of the new route (2) | `document_ids` C6 and C7 · `requested_count` C8 | - |
| `document_ids` refusal reasons (4) | `processing` C6 · `rejected` C6 · another subject's C6 · nobody's C6, table-driven over all 4 | - |
| `requested_count` bound (8 values) | 0 C8 · 1 C8 · 5 C8 · 7 C8 · 10 C8 · 15 C8 · 20 C8 · 21 C8, table-driven | - |
| preparation states (3) | `running` C1 · `failed` C25 · `exhausted` C21 | - |
| preparation state transitions (5) | into `running` C1 · `running` to session C18 · `running` to `failed` C25 · `running` to `exhausted` C21 · `failed` to `running` again C5 | - |
| the result counter's values (3) | `created` C71 · `failed` C71 · `exhausted` C71, each asserted by value | - |
| the job's attempts (1 bound) | `max_attempts` = 3, read from the queue's own row C25 | - |
| the worker's endings (4) | session created C18 · `exhausted` C21 · `failed` C25 · preparation gone or moved C26 | - |
| reuse and generation split (3) | enough held, no call C13 · some held, asks the difference C14 · none held, asks all C21 and C20 | - |
| malformed generated question (6) | 3 options C17 · 5 options C17 · no answer key C17 · two answer keys C17 · empty explanation C17 · page outside the PDF C17, table-driven over all 6 | - |
| failover paths (4) | primary answers C13 and C29 · primary times out C22 · primary errors C24 · both fail C25 | - |
| the deadlines (3) | 5 questions 30 s C23 · 10 questions 60 s C23 · 20 questions 120 s C23, table-driven over all 3; C22 proves what the deadline does, not its values | - |
| one-way doors (7) | door 1 C11 · door 2 C19 · door 3 C32 · door 4 C30 · door 5 C31 · door 6 C22 and C23 · door 7 C16 | - |
| new entities (5) | `quiz_preparations` C2 and C11 · `quiz_preparation_documents` C2 and C27 · `quizzes` C18 and C30 · `quiz_questions` C19 · `questions` with `options` C17 and C18 | - |
| `Subject` fields this item adds (4) | `quiz_preparation` C33 · `quiz_in_progress` C34 · `quiz_count` C37 · `has_quiz_in_progress` on the summary C38 | - |
| T-07 states (5) | success C43 and C44 · loading C45 · empty C46 · nothing checked C47 · read failed C48 | - |
| T-08 states (4) | `running` C52 and C53 · session created C54 · `exhausted` C55 · `failed` C56 | - |
| T-06 session block states (4) | `running` C60 · `failed` C62 · `exhausted` C63 · absent with neither C65 | - |
| M-04 variants (2) | preparation running C66 · session in progress C67 | - |
| `SessionCard` variants this item uses (3) | `Status=Preparing` C61 · `Status=Failed` C61 · `Status=Exhausted` C61, each read from the instance's Variant property | - |
| screens compared with a binding frame (6 frames) | `10:501` C44 · `10:588` C53 · `10:638` C53 · `9:334` C60 and C61 · `31:1333` C69 · `16:908` C67 | - |
| text styles the screens of this item name (6) | `heading-h3` C77 · `heading-h2` C77 · `body-m` C77 · `body-s` C77 · `label-m` C77 · `body-m-strong` C77, swept from the sources themselves | - |
| headings the design system publishes (3) | H1 32/38 C77 · H2 24/30 C77 · H3 17/24 C77, each with its tracking | - |
| `SessionCard` variant this item drew (1) | `Status=Exhausted` `83:1276` C61 | - |
| states whose frame this item drew (5 states) | T-07 loading C45 `78:1083` · T-07 no ready PDF C46 `79:1134` · T-07 nothing checked C47 `75:1041` · T-07 read failed C48 `80:1168` · T-08 `failed` C56 `74:1008` | - |
| startup config: the `quiz_preparation` queue and the provider keys (3 assemblies) | the River config the worker executable and the tests both build C25 · the worker process serving it in DEV C32 · the configuration refusing to start with no key C32 | - |

- Claims naming a status code, route or response shape: C1, C3, C4, C6, C7, C8, C9, C12, C33, C34, C36, C38, C39, C40, C41 - each has a proof that sends a request over HTTP, never one that reads the contract document (L-023)
- Claims about what the database refuses: C11, C19, C30 - each asserted against a real PostgreSQL with the accepted row named beside the refused one (ADR-0017)
- Claims about a provider's behaviour: C13 to C29 - each against the fake generator, never a real provider (ADR-0017)
- Every `go test -run` pattern above names a subtest that exists and runs, read from the test's own output and not from the pattern (L-012)
- No check claims more than the single case its proof exercises, except where the row says table-driven

## Test policy

ADR-0017 answers which level proves this code - pure rules as unit tests, anything touching
PostgreSQL, the storage or the queue as integration tests against real services, the AI always
behind a fake. It does not answer how much of a decision table's input space a proof must
assert, which is what these rows add. They are the same four rows items 0011 to 0015 built
under.

| Code | Required proofs | Coverage expectation |
| --- | --- | --- |
| Decides, reached across a boundary | one at the boundary **and** one at its own layer | the contract at the boundary; one asserted case per row of the decision table at its own layer |
| Decides, not reached across a boundary | one at its own layer | one asserted case per row of the decision table |
| Entry point that decides nothing | one at the boundary | accepted input, each rejected input, each error path |
| Instrumentation, pass-throughs | none of its own | covered by its consumer's proof |

Evidence:

- `internal/app/quiz`'s gate: it decides over 4 rows - a session in progress, a preparation
  running, a notice to replace, nothing - and it is reached across the HTTP boundary, so it owes
  a proof at the boundary (C3, C4) and one at its own layer (C5, C10). The concurrent pair is
  its own row, because two requests arriving together is the case the index decides and the read
  cannot (C10, L-020)
- `internal/app/quiz`'s generation step: per run it decides over 6 rows - enough questions held,
  some held, none held, the primary answered, the primary failed, both failed - and it is not
  reached across a boundary, so it owes a proof at its own layer with one asserted case per row
  (C13, C14, C20, C21, C24, C25). This is the file where a wrong decision charges the student's
  provider twice or loses a prepared session
- `internal/app/quiz`'s response validation: a guard over 6 rejection rows and one accepted row,
  pure, no I/O -> decides, proven at its own layer table-driven over all 6 (C17). Each row must
  be rejectable by that guard alone, never by an earlier one (L-027)
- `internal/app/quiz`'s deadline table: 3 rows keyed by requested count, plus the refusal of a
  count with no entry -> decides, proven at its own layer (C23), with the effect asserted
  through the failover (C22)
- `internal/adapters/out/anthropic` and `internal/adapters/out/openai`: each maps the port's
  request onto its SDK and the SDK's answer back -> instrumentation, covered by the failover's
  proofs, except each one's error mapping, which is a branch a real provider never produces in a
  test and so is proven against a double that returns it (C24, L-021)
- `internal/adapters/out/postgres`'s quiz queries: the counts of `quiz_in_progress` filter by
  status and leave out reported questions - a boundary rule over 3 rows -> decides, proven at
  its own layer against the real database (C35, C37), with a row of another status in the same
  subject so dropping the filter fails (L-013)
- `internal/adapters/in/jobs`'s quiz worker: it calls `Run` and returns its error, passing the
  last-attempt flag -> entry point that decides nothing, proven at the boundary over its
  accepted path and its last attempt (C25)
- `internal/app/events`'s `Notify`: it dispatches over a notification's name, and this item takes
  it from 2 rows to 3 - the two known names and the unknown one -> decides, proven at its own
  layer over all 3 (C74). The row it gains is why an existing name needs a check here and not
  only in item 0012
- `internal/adapters/in/http`'s two handlers: they map the service's errors onto the contract's
  codes - a mapping table of 5 rows -> decides, proven at the boundary over every row (C3, C4,
  C6, C7, C8, C9, C40, C41). Named from the file that decides, not the one that runs it (L-014)
- `web/src/lib/components/session-card.svelte`: it dispatches over 3 states, each with its own
  copy and actions -> decides, proven at its own layer over all 3 (C61), and through T-06 (C60,
  C62, C63). Every file this item touches in the front-end is classified here, including the
  shared modal that only gains a variant (L-018)
- closest analogue in the repo: `internal/app/document`'s refusal dispatch, proven at its own
  layer over every reason after a verification found the end-to-end path standing in for it

Cost: 14 proofs at their own layer across 6 files, on top of the boundary proofs. Without these
rows, the six-row decision that spends money on a provider and the six-row guard that decides
which generated question a student is asked would be proven only by the paths that happen to
traverse them.

## Swept

- validation: C6, C7 and C8 for the request; C17 for what the provider answers
- failure modes: C25 for both providers failing, C18 for a write that fails half way, C48 and C56 for what the two screens then show
- idempotency: C39 for closing the same notice twice; C26 for a job that runs again after the preparation is gone, which is what makes River's retry safe
- authorization: C12 - both new operations join the contract's isolation test of RNF-18, and the job runs for no student, inside the application (ADR-0008)
- concurrency: C10 - two preparations of the same subject forced to interleave between the read and the write, which is the case the unique index decides and the read cannot
- data lifecycle: C5 - a notice is replaced by the next preparation; C27 - a deleted PDF leaves the choice. The sessions themselves are kept, and their removal is the cascade of items 0008 and 0014, already proven there
- dependency failure: C22 for a provider that stops answering, C24 for one that errors, C25 for both
- state transitions: C1, C18, C21, C25 and C5 over the five transitions of the preparation's state machine, and C30 over the session's AI columns, which may never be filled in `retry`
- observability: C70, C71 and C72 for the three metrics RNF-03, RNF-12 and RNF-14 are read from, and C73 for what must never reach a log or a span

## Handoff

Arithmetic, from `wc -c` of the files each slice touches, divided by four, counting a file once
across the slices that share it:

- S1 = 30k (118 KB: `openapi.yaml`, `ports.go`, the new migration and queries, the new
  `app/quiz` and its test, the new HTTP handler, and `subjects_test.go`)
- S2 adds the jobs adapter, the port's two adapters and the failover, the worker's wiring,
  Compose, `.env.example` and the DEV harness at 56k
- S3 adds the subject reads, the postgres adapter and `schema.d.ts` at 76k
- S4 and S5 add the two new screens and their tests at 92k
- S6 adds T-06, the session card and the two modals at 103k
- S7 adds the telemetry at 108k
- 108k is under the 150k budget - one builder, no cut. The margin is thinner than in items 0011
  to 0015, so the cut to use if the build overruns is after S3, where the surface changes from
  the API to the screens
- Mechanism: one builder

- **Boundary:** C1 to C75 closed, from `968772a` (the plan) to the commit that marks the
  backlog item done. One builder throughout, as the arithmetic said; no handoff.
- **Settled mid-build:** the user arbitrated the give-up deadline of the primary provider
  (door 6, the RNF-03 ceiling of each requested count); that the AI columns move together
  and only a `new` session carries them, after the build proved the documented `CHECK`
  forbids the session criterion 10 creates; and that T-08 draws the three ways out with
  "Refazer as que errei" disabled until item 0023.
- **Drawn after the code, at the user's word:** the Figma Starter plan's MCP allowance does
  not cover write calls, so the user asked for the browser to be used instead, and the five
  states and the `SessionCard` variant were drawn there by hand (`75:1041`, `78:1083`,
  `79:1134`, `80:1168`, `74:1008`, `83:1276`). Each one was drawn from the frame of the state
  it belongs to, and the four divergences the drawing exposed were corrected in the code, not
  in the frames.
- **Abandoned:** nothing.

The three screen slices waited on those frames; they are drawn, and every check that compares a
screen with the design now names a node id.
