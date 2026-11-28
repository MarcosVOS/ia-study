# Preparar sessão (item 0017) verification

**Verdict**: FAIL
**Profile**: ui
**Diff range**: `cffd335ae3c8cc3bc1f3dad6e306eb52ace19f60..db24fd8` · fix range of this round `fd25f2b..db24fd8` (3 commits)
**Round**: 2 - scoped
**Verifier**: independent sub-agent (author != verifier)

Round 1 ran at `fd25f2b` and returned 11 failing checks, 5 unproven coverage members and 4
unmet `Test policy` rows. This round is scoped by the fix's diff and by every round-1 verdict
that was not PASS; everything else is carried forward and says so. **Proofs re-ran in full at
`db24fd8`.**

**Proof runs at `db24fd8`**, batched per target:

- `go -C api test ./... -v -count=1` - exit 0, 26 packages `ok`, 548 `--- PASS`, 0 `--- FAIL`
- `npm --prefix web test -- --run --reporter=verbose` - exit 0, 21 files, 182 tests passed
- `npm --prefix web run lint` - exit 0 · `npm --prefix web run check` - 388 files, 0 errors
- `make check-generated` - "Generated code is up to date."
- `npx --yes @redocly/cli@2.71.0 lint openapi.yaml` - exit 0
- `tests/dev/dev_env_test.sh worker_serves_quiz_preparation_queue` - PASS (Docker stack raised)
- `tests/dev/dev_env_test.sh worker_questions_refuses_without_a_key` - PASS

**All 63 named Go proofs and all 31 named front-end proofs were shown to exist and to have run
individually at `db24fd8`.** The four that matched no test in round 1 now exist and pass:
`--- PASS: TestNotify/document_updated`, `--- PASS: TestNotify/unknown_event`,
`--- PASS: TestNotifyQuizPreparationUpdated`, `--- PASS: TestQuizPreparationJob/last_attempt`.

## Binding sources

*Step 1 re-ran only where the fix touched the interface - T-06, T-07, T-08 and the frame the
author edited. The rest is carried from `fd25f2b`.*

Re-opened at `db24fd8` in the user's Chrome (the Figma MCP's Starter-plan allowance was spent
in round 1): each frame zoomed to selection and screenshotted, and the `SessionCard` variant
properties read from the Design panel's `Content` / `Variant` / `State` / `Show icon` fields.

| Source | Opened | Contradiction | Uncovered |
| --- | --- | --- | --- |
| Figma `74:1008` T-08 falha na geração - **edited by the author this round** | yes - verified at `db24fd8` | none - the frame now draws the mark, "Não foi possível preparar a sessão" and only Primary "Tentar de novo" with its rotate icon, and `preparando/+page.svelte:157-167` renders exactly that | - |
| Figma `10:588` T-08 running | yes - verified at `db24fd8`; unchanged | none - the bar is drawn and is now rendered | - (the frame draws the bar part-filled and the code renders it indeterminate, which is the honest reading: the generation reports no fraction, and the code says so at `preparando/+page.svelte:116-119`. Recorded as an accepted deviation, not a gap) |
| Figma `10:638` T-08 material esgotado | yes - verified at `db24fd8`; unchanged | none - three controls, no "Fechar", and the rotate and upload icons are now rendered | the "(12)" the frame puts in the primary's label, which item 0023 owns (plan `Out of scope`) |
| Figma `9:334` T-06 Disciplina | yes - verified at `db24fd8`; unchanged | none - "Nova sessão" is now secondary with the plus | **the session block the frame draws as one row: title, line and bar at the left, the actions at the right end of the same row** |
| Figma `78:1083` T-07 carregando | yes - verified at `db24fd8`; unchanged | none - each waiting row now has the name, the shorter line beneath it and the page-count stub at the right (`nova-sessao/+page.svelte:342-372`) | - |
| Figma `0:1` `SessionCard` set - `Status=Failed` primary button, node `6:188` | yes - verified at `db24fd8`: `Variant: Primary`, `State: Default`, `Label: Tentar de novo`, **`Show icon: on`, `Icon: rotate-ccw`** | **C61's expected arrangement records that button with no icon (`web/src/lib/components/session-card.test.ts:52` - `'button-primary Tentar de novo'`), and `session-card.svelte:76-83` renders none** | **the card's arrangement in every variant**; **the `Preparing` meta line, which the variant fixes as "As questões estão sendo geradas a partir dos seus PDFs."** |
| Figma `10:501`, `75:1041`, `79:1134`, `80:1168`, `31:1333`, `16:908`, and the `In progress` / `Preparing` / `Exhausted` variants | carried from `fd25f2b` - opened and enumerated element by element there | none | - |

**The one composition finding that survives, measured rather than argued.** The design draws
every `SessionCard` variant as a single 880x92 row: the text block at the left, a `Spacer`, the
actions right-aligned at the end of that row - visible in `9:334` and in all four variants on
`0:1`. The fix replaced `flex-direction: column` with a wrapping row, but
`session-card.svelte:130-133` gives the meta line `flex: 1 1 100%`, so it can never share a
line, and `.actions` at `order: 2` is pushed below it. Rendering the exact rules of
`session-card.svelte:119-168` at the design's 880px width in Chromium and measuring each child
against the card's own box:

| Variant | card height | `h2` / `.head` | `p` | `.actions` |
| --- | --- | --- | --- | --- |
| `exhausted` | **154px** (design: 92px) | top 25, left 25, w 830 | top 57, left 25, w 830 | **top 89**, left 411, w 444 |
| `running` | **154px** (design: 92px) | top 25, left 25, w 830 | top 57, left 25, w 830 | **top 89**, left 729, w 126 |

Three flex lines, not one. `margin-left: auto` right-aligns the actions *within their own
line*, which is why they sit at left 411 / 729 - and 64px below the text rather than beside it.
The component's own comment says "the card growing taller only when it must wrap"; the
`flex-basis: 100%` makes it wrap unconditionally, at every width.

## Checks

*Thirty-seven rows re-judged at `db24fd8` - the eleven that failed in round 1, the new C76, and
every check whose file the fix touched. Thirty-nine carried from `fd25f2b` with their round-1
citations; every one of their proofs re-ran green at `db24fd8`.*

### Re-judged - verified at `db24fd8`

| Check | Claim | Proof run | Evidence | Result |
| --- | --- | --- | --- | --- |
| C22 | the primary is abandoned at the deadline given to the call; the three values are C23's claim | `go -C api test ./internal/adapters/out/ai -run 'TestFailover/deadline'`, `/deadline_applies_to_each_provider` exit 0 | `api/internal/adapters/out/ai/failover_test.go:99` - `deadline := 50 * time.Millisecond`; `:114` - `elapsed > 2*time.Second`; `:121`,`:131` - the fallback answers inside its own deadline. The claim was corrected to the mechanism, which is what these assert | PASS |
| C23 | the table holds 30 s / 60 s / 120 s and refuses an unknown count | `go -C api test ./internal/app/quiz -run 'TestDeadlines'` exit 0 | `api/internal/app/quiz/generation_test.go:688` - `Deadline(c.count) … want %v` over `{5,30s} {10,60s} {20,120s}`; `:695` - an error for 0/1/7/15/21 | PASS |
| C25 | the job is retried and the third attempt leaves it `failed` with no session | `go -C api test ./internal/app/quiz -run 'TestRun/both_providers_fail'` and `./internal/adapters/in/jobs -run 'TestQuizPreparationJob/last_attempt'` exit 0 | `api/internal/adapters/in/jobs/quizzes_test.go:412` - `max != 3` read from `river_job.max_attempts`; `:415` - it stayed `running` while an attempt was left; `:419` - `status != string(domain.Failed)`; `:422` - `attempt != max`; `:430` - `sessions != 0` | PASS |
| C31 | the three endings each emit `quiz_preparation.updated`, **and a transaction that rolls back emits nothing** | `go -C api test ./internal/app/quiz -run 'TestRun/notifies_each_ending'` and `./internal/app/events -run 'TestNotifyQuizPreparationUpdated'` exit 0 | `api/internal/app/quiz/generation_test.go:605` - the payload carries the name and the subject, over created/exhausted/failed; `api/internal/app/events/events_test.go:157` - the owner's connection receives `events.QuizPreparationUpdated`; `:166` - its `subject_id` survives; `:174` - another student's connection receives nothing. **Nothing asserts the rollback half for this event: `rg 'roll(s|ed)? back' api/internal/app/quiz/` finds only `quiz_test.go:168`, which is about the gate. The mechanism is proven once in the repo, for the other event, at `api/internal/adapters/out/postgres/listener_test.go:158`** | FAIL - coverage gap, the second half of the claim |
| C43 | three ready PDFs checked, page counts, "3 de 3 PDFs", 10 among 5/10/20 | `npm --prefix web test -- -t "T-07 opens with every ready PDF chosen and 10 questions"` passed | `nova-sessao/page.test.ts:73`,`:78`,`:82`,`:83` | PASS |
| C44 | T-07's arrangement is `10:501`'s, **including the icon of every action** | `-t "T-07 is arranged as the design draws it"` passed | `nova-sessao/page.test.ts:95` - `'a Gestão e Qualidade de Software [chevron-left]'`, and the three actions recorded with **no** icon bracket, which is what `10:501` draws. `web/src/lib/testing/arrangement.ts:23-27` now reads `data-icon` | PASS |
| C45 | waiting rows and no PDF list while reading | `-t "T-07 waits for the PDFs"` passed | `nova-sessao/page.test.ts:113` - three `.waiting-row`; `:114` - no checkbox. The row now has the frame's shape (`nova-sessao/+page.svelte:121-137`) | PASS |
| C46 | the empty state and the processing line | `-t "T-07 asks for a PDF before a session"`, `-t "T-07 says to wait for the processing"` passed | `nova-sessao/page.test.ts:123`, `:132` | PASS |
| C47 | "Criar sessão" disabled with the hint; checking one enables it | `-t "T-07 refuses to create a session with no PDF"` passed | `nova-sessao/page.test.ts:142`, `:143`, `:148` | PASS |
| C48 | a failed read shows the notice and a retry that re-reads | `-t "T-07 reports a read that failed"` passed | `nova-sessao/page.test.ts:158`, `:161` | PASS |
| C49 | "Desmarcar todos" / "Marcar todos", each press switching every row | `-t "T-07 marks and unmarks every PDF"` passed | `nova-sessao/page.test.ts:169`, `:173` | PASS |
| C50 | the count in the label; confirming posts and goes to T-08 | `-t "T-07 carries the chosen count into the button"`, `-t "T-07 creates the preparation and goes to T-08"` passed | `nova-sessao/page.test.ts:180`, `:210`, `:213` | PASS |
| C51 | processing and rejected PDFs absent | `-t "T-07 lists only the ready PDFs"` passed | `nova-sessao/page.test.ts:224`, `:225-226` | PASS |
| C52 | `running` shows the title, the loader, **the progress bar** and the leave note | `-t "T-08 says what is being prepared"` passed | `preparando/page.test.ts:66` - `querySelector('progress')`; `:67` - `expect(bar).toBeTruthy()`; `:68` - `expect(bar.hasAttribute('value')).toBe(false)`; `:69`,`:70` - the note and the link. The element is at `preparando/+page.svelte:119` | PASS |
| C53 | T-08's arrangement is `10:588` and `10:638`, each with its icons | `-t "T-08 is arranged as the design draws it"` passed | `preparando/page.test.ts:78-84` - the `running` list now carries `'progress'` and `'button-secondary Voltar à disciplina [chevron-left]'`; `:93-98` - the `exhausted` list carries `[rotate-ccw]` and `[upload]` and **no longer ends in `button-ghost Fechar`** | PASS |
| C54 | **when the event says** a session was created, T-08 goes to T-06 | `-t "T-08 follows the session that was created"` passed | `preparando/page.test.ts:114` - `expect(vi.mocked(goto)).not.toHaveBeenCalled()` before the event; `:116` - `source.send('quiz_preparation.updated', …)`; `:118` - `goto` with `/disciplinas/${subjectId}` after it | PASS |
| C55 | `exhausted` shows the three exits, the first disabled with its line | `-t "T-08 offers three ways out of exhausted material"` passed | `preparando/page.test.ts:130`, `:131`, `:132`, `:135` | PASS |
| C56 | `failed` shows the sentence and a retry posting the same ids and count | `-t "T-08 reports a generation that failed"`, `-t "T-08 tries the same preparation again"` passed | `preparando/page.test.ts:147` - `retry.querySelector('img')?.dataset.icon` is `'rotate-ccw'`; `:148` - no "Fechar"; `:166`,`:167` - the same ids and count | PASS |
| C57 | "Escolher outros PDFs" goes to T-07 | `-t "T-08 goes back to choosing PDFs"` passed | `preparando/page.test.ts:179` | PASS |
| C58 | "Enviar mais material" goes to T-06 | `-t "T-08 goes back to the subject for more material"` passed | `preparando/page.test.ts:188` | PASS |
| C59 | T-08 reads the subject once on every connection | `-t "T-08 reads the subject on every connection"` passed | `preparando/page.test.ts:218-220` | PASS |
| C60 | `running` shows "preparando a sessão" with the shortcut to T-08 | `-t "T-06 shows the preparation under way"` passed | `[subject_id]/page.test.ts:1357` - `block.dataset.status` is `'running'`; `:1358` - the text contains "Preparando a sessão"; `:1359` - the "Acompanhar" href | PASS |
| C61 | the block uses the `SessionCard` variant of each state, **as the design draws it** | `-t "SessionCard draws each state as the design draws it"` passed | `web/src/lib/components/session-card.test.ts:69`,`:70`,`:71` - `arrangement(block)` over the three states. **Three divergences from the set remain, and the expectation encodes all three: (a) the card is three stacked lines where every variant is one row - measured 154px against the design's 92px, actions 64px below the text, from `session-card.svelte:119-168`; (b) `session-card.test.ts:41` fixes `'p 10 questões estão sendo geradas…'` where the `Preparing` variant draws "As questões estão sendo geradas a partir dos seus PDFs."; (c) `session-card.test.ts:52` fixes `'button-primary Tentar de novo'` with no icon where node `6:188` has `Show icon: on, Icon: rotate-ccw`, and `session-card.svelte:76-83` renders none** | FAIL - composition and two labels contradict the binding source |
| C62 | a `failed` preparation reaches an open T-06 without a reload | `-t "T-06 hears the preparation fail"` passed | `[subject_id]/page.test.ts:1381`, `:1386`. The frame now really arrives: the hub carries the name (`api/internal/app/events/events.go:30-33`) | PASS |
| C63 | an `exhausted` preparation shows the same exits | `-t "T-06 hears the material run out"` passed | `[subject_id]/page.test.ts:1403`, `:1405-1406` | PASS |
| C64 | "Fechar" deletes the preparation; a failed delete keeps the notice | `-t "T-06 closes the preparation notice"`, `-t "T-06 reports a notice it could not close"` passed | `[subject_id]/page.test.ts:1420`, `:1425`, `:1440`, `:1442`. The `Failed` and `Exhausted` variants both draw "Fechar", so T-06 keeps it while T-08 no longer does | PASS |
| C65 | "Nova sessão" goes to T-07, **secondary and carrying the plus**, as `9:334` draws it | `-t "T-06 leads to a new session"` passed | `[subject_id]/page.test.ts:1458` - `action.className).toContain('button-secondary')`; `:1459` - `action.querySelector('img')?.dataset.icon).toBe('plus')`; `:1460` - the href. Also in the screen's arrangement at `:648` - `'button-secondary Nova sessão [plus]'` | PASS |
| C66 | M-04's "sendo preparada" variant offers "Acompanhar" and "Cancelar", route never called | `-t "M-04 offers to follow the preparation"` passed | `[subject_id]/page.test.ts:1475-1480`, `:1482` | PASS |
| C67 | M-04's in-progress variant is composed as `16:908` draws it | `-t "M-04 names what is left of the session"` passed | `[subject_id]/page.test.ts:1499-1505`, `:1506` - "Cancelar" holds focus | PASS |
| C68 | M-02's sentence counts the sessions from `quiz_count` | `-t "M-02 counts what the delete takes"` passed | `web/src/lib/components/delete-subject-modal.test.ts:39` | PASS |
| C69 | no PDF -> no "Praticar" block | `-t "T-06 holds back Praticar until a PDF is there"` passed | `[subject_id]/page.test.ts:1515`, `:1521` | PASS |
| C70 | the duration is recorded labelled by requested count | `go -C api test ./internal/adapters/in/jobs -run 'TestMetrics/duration'` exit 0 | `api/internal/adapters/in/jobs/quizzes_test.go:268`,`:271`, unit `"s"` at `:263` | PASS |
| C71 | the counter records `created`, `failed` **and `exhausted`**, by value | `… -run 'TestMetrics/result'` exit 0 | `quizzes_test.go:288` - `got["created"] != 1`; `:296` - `got["failed"] != 1 \|\| got["created"] != 0`; `:308` - `got["exhausted"] != 1`, driven by `quizFake{empty: true}` at `:47-49` | PASS |
| C72 | tokens and cost inside a child span of the job | `… -run 'TestMetrics/tokens_and_cost'`, `/span_is_a_child_of_the_job` exit 0 | `quizzes_test.go:313-369` | PASS |
| C73 | no log line or span attribute carries page text, prompt or answer | `… -run 'TestPreparationKeepsTheMaterialOutOfTelemetry'` and `./internal/adapters/in/http -run 'TestSecretsNotInTelemetry'` exit 0 | `quizzes_test.go:471`, `:475` | PASS |
| C74 | the hub still delivers `document.updated`, **delivers `quiz_preparation.updated`**, and refuses a name it does not know | `go -C api test ./internal/app/events -run 'TestNotify/document_updated'`, `/unknown_event` exit 0 - **both now exist** | `api/internal/app/events/events.go:30-33` - `carried` holds both names; `:94` - `if _, ok := carried[n.Event]; !ok`. `events_test.go:106` - the known name is delivered; `:118` - `Notify` errors on `subject.renamed`; `:122` - no frame reached the connection; `:131` - the next one still arrives | PASS |
| C76 | the two new operations and the two that grew answer `401` without a session, from the contract | `go -C api test ./internal/adapters/in/http -run 'TestContractSecurity'` exit 0 | `api/internal/adapters/in/http/accounts_test.go:483` - `unauthenticated := r.code == 401 && r.problem.Code == Unauthenticated`; `:487` - every non-public operation of `operations(t)` must answer it, so the four routes are walked from `openapi.yaml` | PASS |

### Carried from `fd25f2b`

Their files were untouched by `fd25f2b..db24fd8`; every proof below re-ran green at `db24fd8`
and every named subtest was shown in that run's output.

| Checks | Result | Evidence of record (round 1 citations, unchanged at `db24fd8`) |
| --- | --- | --- |
| C1, C3, C4, C6, C7, C8, C9 | PASS | `api/internal/adapters/in/http/quiz_preparations_test.go:134`, `:162`, `:179`, `:210`, `:224`, `:234`, `:265` |
| C2, C5, C10 | PASS | `api/internal/app/quiz/quiz_test.go:143`, `:157`, `:193`, `:196`, `:209-211` |
| C11, C19, C30 | PASS | `api/migrations/quizzes_test.go:168`, `:190`, `:253`, `:298`, `:303`, `:337` |
| C12 | PASS | `api/internal/adapters/in/http/subjects_test.go:874`, `:830`, `:878` |
| C13, C14, C15, C16, C17, C18, C20, C21 | PASS | `api/internal/app/quiz/generation_test.go:216`, `:264`, `:245`, `:710`, `:639`, `:441`, `:296`, `:321` |
| C24, C26, C27, C28, C29 | PASS | `api/internal/adapters/out/ai/failover_test.go:88`; `api/internal/app/quiz/generation_test.go:477`, `:523`, `:552`, `:361` |
| C32 | PASS | `tests/dev/dev_env_test.sh:1322`, `:1328`, `:1339`; `api/internal/config/config_test.go:171` |
| C33, C34, C36, C38, C75 | PASS | `api/internal/adapters/in/http/subjects_test.go:648`, `:681`, `:617`, `:413`, `:430` |
| C35, C37 | PASS | `api/internal/adapters/out/postgres/quizzes_test.go:83`, `:87-120` |
| C39, C40, C41 | PASS | `api/internal/adapters/in/http/quiz_preparations_test.go:288`, `:306`, `:320` |
| C42 | PASS | `scripts/check-generated.sh` - "Generated code is up to date."; redocly 2.71.0 - valid |

**75 PASS · 1 FAIL re-judged (C61) + 1 FAIL carried forward in substance (C31)** = 74 PASS, 2 FAIL.

## Coverage

*Rows whose authority the fix touched - the hub's dispatch, the event names, door 5, the result
counter, the job's attempts, and the three screen rows - recomputed at `db24fd8`. The other
twenty rows are carried from `fd25f2b`, where they were recomputed from the contract, the Go
source and the frames, and none of their authorities changed.*

| Set (size) | Recomputed from | Member -> proof | Unproven |
| --- | --- | --- | --- |
| `GET /api/events` frame names (2) | `api/internal/app/events/events.go:21-23` | `document.updated` `events_test.go:106` · `quiz_preparation.updated` `events_test.go:157` | - |
| the hub's dispatch over a notification's name (3) | `events.go:94` reading `carried` (2 entries) | known name 1 `events_test.go:106` · known name 2 `events_test.go:157` · a name outside the set `events_test.go:118` and `:74` | - |
| one-way doors (7) | `plan.md` `Landing` | 1 C11 · 2 C19 · 3 C32 · 4 C30 · 5 **now real**: `events.go:22` declares `QuizPreparationUpdated`, `events.go:30` carries it, C31 and C74 assert delivery · 6 C22 and C23 · 7 C16 | - |
| the result counter's values (3) | `jobs/quizzes.go:61`, fed by `Outcome.Result` | `created` `quizzes_test.go:288` · `failed` `:296` · `exhausted` `:308` | - |
| the job's attempts (1 bound) | `api/internal/adapters/out/postgres/unit_of_work.go:106` - `maxAttempts = 3` | read from the queue's own row: `quizzes_test.go:412` - `max != 3` from `SELECT attempt, max_attempts FROM river_job` | - |
| the four routes' `401` (4) | `openapi.yaml` security | all four C76, contract-driven at `accounts_test.go:487` | - |
| T-07 states (5) | `10:501`, `78:1083`, `79:1134`, `75:1041`, `80:1168` | success C43, C44 · loading C45 · empty C46 · nothing checked C47 · read failed C48 | the POST-refused notice (`nova-sessao/+page.svelte:218`) is a sixth state with no frame and no check - carried, unchanged |
| T-08 states (4) | `10:588`, `10:638`, `74:1008` | `running` C52, C53 · session created C54 · `exhausted` C55 · `failed` C56 - **all four now compared element for element, icons included** | the "no preparation at all" state at `preparando/+page.svelte:170-175` has no frame and no check - carried, unchanged |
| T-06 session block states (4) | the `SessionCard` set on `0:1` | `running` C60 · `failed` C62 · `exhausted` C63 · absent C65 | **the card's arrangement in every state: one row in the set, three stacked lines in the code** |
| `SessionCard` variants this item uses (3) | the set's four variants | `Preparing` C61 · `Failed` C61 · `Exhausted` C61 | **`Preparing`'s meta line and `Failed`'s rotate icon, both fixed by the variant and both encoded otherwise in C61's expectation** |
| screens compared with a binding frame (6 frames) | the frames themselves | `10:501` C44 · `10:588` C53 · `10:638` C53 · `9:334` C60 and C61 · `31:1333` C69 · `16:908` C67 | **`9:334`'s session block: its arrangement is still not reached by any check** |
| the other 20 rows - route statuses, the two `409` codes, the `422` fields, the refusal reasons, the `requested_count` bound, the preparation states and transitions, the worker's endings, the reuse split, the malformed question rows, the failover paths, the deadlines, the new entities, the `Subject` fields, M-04's variants, the drawn states, the startup assemblies | carried from `fd25f2b` - recomputed there from `openapi.yaml`, the migration, `domain/quiz/quiz.go`, `generation.go` and the frames | unchanged | - |

**3 members unproven**, all one root cause: nothing asserts how the `SessionCard` is composed,
and two of its labels differ from the variant.

## Test policy rows

*The four rows that were unmet at `fd25f2b` are re-judged, plus every row classifying a file the
fix touched. The other five are carried from `fd25f2b`, where they were met.*

| Row | Files it classifies | Required proof | Expectation met |
| --- | --- | --- | --- |
| Decides, not reached across a boundary | `internal/app/quiz`'s deadline table (3 rows + the refusal) | own layer C23, effect through C22 | **yes** - re-judged: `generation_test.go:688` asserts all three values and `:695` the refusal; C22 now claims the mechanism, which `failover_test.go:99` and `:121` assert |
| Entry point that decides nothing | `internal/adapters/in/jobs`'s quiz worker | boundary, accepted path and its last attempt (C25) | **yes** - re-judged: `quizzes_test.go:386-433` drives the real queue through all three attempts and asserts the bound, the intermediate state and the ending |
| Decides, not reached across a boundary | `internal/app/events`'s `Notify`, 3 rows | own layer over all 3 (C74) | **yes** - re-judged: `events.go:94` now dispatches over a 2-entry set, and `events_test.go:98`, `:114`, `:140` assert the three rows |
| Decides, not reached across a boundary | `web/src/lib/components/session-card.svelte`, 3 states | own layer over all 3 (C61) and through T-06 (C60, C62, C63) | **no** - re-judged: all three states are asserted, and `arrangement()` can now see icons, but it still returns a flat document-order list (`web/src/lib/testing/arrangement.ts:8-16`), so the row arrangement the three variants fix is reached by nothing; and two of the values it does record contradict the variant |
| Decides, reached across a boundary · Decides, not reached (generation step, response validation) · Instrumentation (the two provider adapters) · Decides, reached (the postgres quiz queries) · Decides, reached (the two HTTP handlers) | carried from `fd25f2b` | unchanged | yes |

**9 of 10 rows met, 1 unmet.**

## Faults injected

*Re-injected on the surfaces the fix touched and on the three it created - the carried set, the
last-attempt flag, the result attribute, the progress bar and the icon recording. None of these
five surfaces had ever been made to fail.*

Real tree `git status --porcelain` before: empty. Scratch worktree `git worktree add
/tmp/qp2-mutant HEAD --detach`, removed with `git worktree remove --force`. Real tree
`git status --porcelain` after: empty - baseline matched.

| Mutation | Location | Narrowest covering proof | Killed |
| --- | --- | --- | --- |
| drop `QuizPreparationUpdated` from the `carried` set | `api/internal/app/events/events.go:30-33` | `go -C api test ./internal/app/events -run 'TestNotifyQuizPreparationUpdated'` | yes - `events_test.go:152: the notification carries the unknown event "quiz_preparation.updated"` |
| `job.Attempt >= job.MaxAttempts` -> `false` | `api/internal/adapters/in/jobs/quizzes.go:51` | `go -C api test ./internal/adapters/in/jobs -run 'TestQuizPreparationJob/last_attempt'` | yes - `quizzes_test.go:419: the preparation is "running" after the last attempt, want "failed"` |
| `attribute.String("result", string(out.Result))` -> the constant `"failed"` | `api/internal/adapters/in/jobs/quizzes.go:61` | `… -run 'TestMetrics/result'` | yes - `quizzes_test.go:288: results map[failed:1], want one created`; `:309: … want one exhausted` |
| the progress bar made determinate (`value="0.4"`) | `web/.../preparando/+page.svelte:119` | `npm --prefix web test -- --run preparando` | yes - `preparando/page.test.ts:68`, expected `false`, received `true` |
| remove the plus icon from T-06's "Nova sessão" link | `web/.../[subject_id]/+page.svelte:490` | `npm --prefix web test -- --run subject_id` | yes - `page.test.ts:1459`, expected `'plus'`, received `undefined`; and the screen's arrangement at `:648` failed with it |

**5 injected, 5 killed, 0 survivors** - one per distinct assertion surface, capped at five.

## Ranked gaps

1. **The `SessionCard` is still three stacked lines where the design draws one row.**
   `web/src/lib/components/session-card.svelte:130-133` - `.session-card > p { flex: 1 1 100%; order: 1 }` - gives the meta line a whole flex line at every width, so `.actions` (`:160-166`, `order: 2`) can never sit beside the text. Measured from those exact rules at the design's 880px: card 154px tall against the set's 92px, with the actions at top 89, 64px below the text, in both the `running` and `exhausted` variants. `9:334` and all four variants on `0:1` draw the text block at the left and the actions right-aligned on the same row. C61's proof cannot see it: `web/src/lib/testing/arrangement.ts:8-16` returns a flat document-order list, so no check reaches nesting or line breaks. **C61**, and the `Test policy` row for this file.
2. **The `SessionCard` `Status=Failed` primary carries the rotate icon in the design and none in the code.** Node `6:188`: `Variant: Primary`, `Label: Tentar de novo`, `Show icon: on`, `Icon: rotate-ccw`. `web/src/lib/components/session-card.svelte:76-83` renders the button with no `<img>`, and now that `arrangement()` reads `data-icon`, `web/src/lib/components/session-card.test.ts:52` actively fixes its absence as the expectation - the same shape of finding the icons fix closed everywhere else. **C61.**
3. **The `Preparing` variant's line under the title differs from the one the design fixes.** The variant draws "As questões estão sendo geradas a partir dos seus PDFs."; `web/src/lib/components/session-card.svelte:57` writes "{n} questões estão sendo geradas a partir dos seus PDFs.", and `web/src/lib/components/session-card.test.ts:41` encodes the code's wording. The author asked whether keeping the count is acceptable: **it is a finding as it stands.** Neither AC 49 nor C60 asks for the count - C60 requires "preparando a sessão" and the shortcut to T-08, and the only assertion that names the count is `session-card.test.ts:82`, which is not a named proof of any check. `CLAUDE.md` makes the Figma file authority and says the divergence is settled by correcting the other side in the same change; the frame was already edited once this round, so if the count is wanted, the variant is where to put it. **C61.**
4. **C31's second half is asserted for the other event only.** The claim ends "and a transaction that rolls back emits nothing", which is what proves AC 25's "inside the transaction that wrote that state". `TestRun/notifies_each_ending` (`api/internal/app/quiz/generation_test.go:567-612`) would pass just as well if the notify sat outside the transaction, and `api/internal/adapters/out/postgres/quizzes.go:227` is never exercised under a rollback. The mechanism is proven once in the repo, for `document.updated`, at `api/internal/adapters/out/postgres/listener_test.go:158`. Narrow, and the last of the four. **C31.**

Everything else from round 1 is closed: the hub carries both names and the event reaches an open
tab, the four phantom proofs exist and assert what their checks claim, T-08 draws the bar and no
"Fechar", the four missing icons are rendered and asserted, "Nova sessão" is secondary with the
plus, C22/C23 name what their proofs assert, the `exhausted` counter value is asserted, C54 is
driven by the event, the skeleton has the frame's shape, `.waiting-title` has a rule in the
component that writes it, the stale comments are gone, and the `401` mapping is C76's.

## Gate

`python3 .claude/skills/tlc-spec-lean/scripts/validate_verification.py quiz-preparation` -
exit 1 (the verdict is FAIL, which is the row the gate reads).
