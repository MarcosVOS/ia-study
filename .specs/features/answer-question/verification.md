# Responder questão (0018) verification

**Verdict**: FAIL
**Profile**: ui
**Diff range**: `9fb133b..d9280c0` · round 2 scoped to the fix `cc6e6a5..d9280c0` and to every
round-1 verdict that was not PASS
**Round**: 2 - scoped
**Verifier**: independent sub-agent (author != verifier)

Round 1 (`cc6e6a5`) was FAIL with 13 findings. Eleven are closed, two are closed as "not a
gap" with the reasoning written down below, and the fix introduced **two new composition
findings and one new surviving mutant**. All 45 checks have a located `file:line`, every
named test was shown to exist and to have run, and every gate is green.

Paths are relative to the worktree root
`/Users/marck/Developer/projects/IA_STUDY_/.claude/worktrees/feature+quiz-preparation`.

## Round 1 findings - disposition

*verified at `d9280c0`*

| # | Round-1 finding | Disposition |
| --- | --- | --- |
| F1 | T-09 had no `⋯` menu | **closed on presence, reopened on form** - the menu is there (`web/src/routes/(app)/sessoes/[quiz_id]/+page.svelte:137`) with both entries disabled (`:150`, `:153`), and C10 requires it (`web/src/routes/(app)/sessoes/[quiz_id]/page.test.ts:102`). But it is drawn as a boxed secondary button and the frames draw bare dots - see **G1** |
| F2 | the write-failure state was not AC 22's | **closed** - `+page.svelte:76` sets "Não foi possível gravar a resposta", `:229` adds the "Tentar de novo" that re-sends the same confirmation, and `page.test.ts:331` asserts the sentence, `:333` the kept option, `:345` that the retry lands on "Próxima" |
| F3 | T-10's counts line contradicted `10:980` | **closed** - the glyphs are gone from `resultado/+page.svelte:92`, from C34 (`resultado/page.test.ts:71`) and from `docs/wireframes.md:733`, corrected in the same commit as `CLAUDE.md` requires; `docs/wireframes.md:746` now cites the frame |
| F4 | surviving mutant: `remaining_count` | **closed** - C42 at the HTTP boundary; mutant re-injected and killed (fault 1) |
| F5 | surviving mutant: Enter confirms; 2 of 8 keys | **closed** - C43 (`page.test.ts:204`) and C16 now walks all eight keys (`page.test.ts:184`); mutant re-injected and killed (fault 2) |
| F6 | `400 malformed_request` unproven on both routes | **mostly closed** - C44 proves three forms (`quizzes_test.go:347`, `:349`, `:352`). The handler's own nil-body branch is still unreached - see **G3** |
| F7 | C26/C27 claimed an arrangement they did not assert | **closed** - both now assert the full arrangement (`page.test.ts:243` and `:285`), including the explanation panel's place |
| F8 | two `AnswerOption` states never asserted | **closed** - `other` asserted at `page.test.ts:258` and `:302`; the set has a Coverage row in `checks.md` |
| F9 | the four success tokens have no check | **closed as not a gap** - the authority for a token's value is the design system, the values were read from it rather than guessed, and I confirmed them exactly against the file in round 1 (`green/600` `2E7D4F`, `green/50` `E9F5EE`). No token in `web/src/lib/styles/app.css` carries a test, so a check here would be a new repo-wide convention and not this item's debt. Leaving it is the right call |
| F10 | literals in C13, C27, C34 their proofs never assert | **closed as not a gap** - C27's "Fonte:" is now asserted verbatim (`page.test.ts:299`), which was the only one of the three that named a string the design fixes. "Questão 3 de 10" and "7 de 9" are illustrative magnitudes, and their proofs assert the same shape at a different size. Not re-spelling them is fine |
| F11 | Test policy row unmet for `answer.go` | **closed** - C45 gives both refusals an own-layer case (`api/internal/app/quiz/answer_test.go:106` and `:127`) |
| F12 | `not-found` and the completed→T-10 redirect had no check | **closed as not a gap** - both have tests now (`page.test.ts:349`, `:356`). No binding source decides them: the plan marks only `#sessão-de-questões` and `#recursos` binding, and the `not_found` row lives in `#estados-das-telas`. Evidence exists, so nothing is unproven; a check id would be tidier and is not owed |
| F13 | the isolation walk's lower bound | **closed** - `api/internal/adapters/in/http/subjects_test.go:898` reads `if found < 9` |

The fix also found, through the new arrangement assertion, a defect round 1 missed: the
counter used to jump to the next question while the answered one was still on screen.
That is fixed at `+page.svelte:43` and the mutant that reverts it is killed (fault 4).
Good catch, and it is the reason G2 below matters: the same reasoning was applied to the
counter and not to the bar beside it.

## Binding sources

*re-opened and re-read at `d9280c0` for T-09 and T-10, the two screens the fix touched;
the document sources are carried from `cc6e6a5`, where the fix changed nothing they decide*

| Source | Opened | Contradiction | Uncovered |
| --- | --- | --- | --- |
| `docs/api-map.md#sessão-de-questões` | carried from `cc6e6a5` - read in full | none | - |
| `docs/api-map.md#recursos` | carried from `cc6e6a5` - read in full | none | - |
| `docs/data-model.md#answers` | carried from `cc6e6a5` - read in full | none | - |
| Figma frame `10:709` (T-09 before answering) | yes - re-rendered in Chrome at `d9280c0`, zoomed on the back row and on the progress bar | **yes** - the `⋯` is drawn as bare dots with no box; the code renders `class="button button-secondary menu-button"` (`+page.svelte:139`) and C10 asserts `'button-secondary ⋯'` (`page.test.ts:102`) (**G1**) | the progress bar's value: `arrangement()` records `progress` with no value, so no check sees the fill (**G2**) |
| Figma frame `10:791` (T-09 after a wrong answer) | yes - re-rendered, counter and bar zoomed | **yes** - the same bare `⋯` against C27's `'button-secondary ⋯'` (`page.test.ts:287`) (**G1**); and the frame draws the **same** counter and the **same** bar fill as `10:709`, while the code advances the bar on confirm (**G2**) | as above |
| Figma frame `10:896` (T-09 after a correct answer) | yes - re-rendered, `⋯` and bar zoomed at the same scale as the T-06 control | **yes** - same two (**G1**, **G2**); C26 asserts `'button-secondary ⋯'` at `page.test.ts:245` | as above |
| Figma frame `10:980` (T-10) | yes - re-rendered | none - the counts line now matches: three labels, no ✓, no ✗ | the three counts are chips with their own background in the frame and plain coloured text in the code (`resultado/+page.svelte:92`); unchanged since round 1 and below the bar for a finding |
| Figma frame `9:334` (T-06) - **control**, not binding here | yes - zoomed at the identical scale | n/a - used only to establish that this design system does draw a boxed `⋯` where it means one, and that item 0017 pinned exactly that (`web/src/routes/(app)/disciplinas/[subject_id]/page.test.ts:1532`) | - |
| Figma `AnswerOption` set `6:229` | carried from `cc6e6a5` | none | - |
| Figma `Color` / `Primitives` collections | carried from `cc6e6a5` | none - values confirmed exact | - |

**Measurements behind G2.** The three T-09 frames render at identical canvas coordinates
when each is opened by `node-id`. The progress track runs x=531→1070; in all three the
blue fill ends at x≈620, i.e. ≈16.5% of the track, beside the identical counter "Questão
3 de 10". `10:896` and `10:791` are the same screen *after* an answer and neither moves
the bar. The code moves it: `confirm()` writes the answer into `quiz` (`+page.svelte:81`),
so `answered` (`+page.svelte:34`) goes up at once and `progress value` (`+page.svelte:179`)
advances while the counter beside it stays put - the one thing this round deliberately
stopped the counter from doing.

**Measurements behind G1.** At the same 1.6× zoom, frame `9:334`'s `⋯` shows a rounded
square with a visible border, and `10:709`'s and `10:896`'s show three dots on bare
canvas. The same frames draw a bare `⋯` on a PDF row and a boxed one on the title row, so
the distinction is one the file makes on purpose.

## Checks

*Proofs re-run in full at `d9280c0`. Rows marked "carried" keep a round-1 verdict the fix
could not reach; their proof still re-ran and still passed, and their citation was
re-checked where the fix touched the file.*

| Check | Claim | Proof run | Evidence | Result |
| --- | --- | --- | --- | --- |
| C1 | unique `quiz_question_id`, second answer refused by the database | `go -C api test ./migrations … -v -count=1` PASS | `api/migrations/answers_test.go:105` - `refusedBy(…, "answers_quiz_question_id_key")` | PASS (carried from `cc6e6a5`) |
| C2 | both composite keys refuse a foreign option and a question mismatch | same run, both subtests PASS | `api/migrations/answers_test.go:134`, `:150` | PASS (carried from `cc6e6a5`) |
| C3 | `is_correct` / `answered_at` NOT NULL, cascade from the PDF | same run PASS | `api/migrations/answers_test.go:61`, `:59`, `:169` | PASS (carried from `cc6e6a5`) |
| C4 | down then up drops and recreates `answers` | same run, `TestDownOneThenUp` PASS | `api/migrations/migrations_test.go` - ran and passed at `d9280c0` | PASS (carried from `cc6e6a5`) |
| C5 | `200`, every question in `position` order, no cursor | `go -C api test ./internal/adapters/in/http -v -count=1` PASS | `api/internal/adapters/in/http/quizzes_test.go:99`, `:103` | PASS (carried from `cc6e6a5`) |
| C6 | no key, explanation or citation before an answer | same run PASS | `api/internal/adapters/in/http/quizzes_test.go:134` - asserted on the raw bytes | PASS (carried from `cc6e6a5`) |
| C7 | an answered question carries the full `Answer` | same run PASS | `api/internal/adapters/in/http/quizzes_test.go:166`, `:169`, `:172` | PASS (carried from `cc6e6a5`) |
| C8 | both routes `404` for another student, walked from the contract | same run PASS | `api/internal/adapters/in/http/subjects_test.go:885` - `checkProblem(…, 404, NotFound)`; bound raised at `:898` - `if found < 9` | PASS (verified at `d9280c0`) |
| C9 | both routes `401` with no session, walked from the contract | same run PASS | `api/internal/adapters/in/http/accounts_test.go:483`, `:487` | PASS (carried from `cc6e6a5`) |
| C10 | T-09 opens on the first unanswered question, arranged as `10:709` | `npm --prefix web test -- --run` PASS | `web/src/routes/(app)/sessoes/[quiz_id]/page.test.ts:87`, `:88`; arrangement at `:100`, including `:102` `'button-secondary ⋯'` | **FAIL** - the `⋯` is now present, which closes F1, but the asserted form contradicts the frame (G1) |
| C11 | waiting rows while the session is read, no option | same run PASS | `page.test.ts:120`, `:121` | PASS (carried from `cc6e6a5`) |
| C12 | a failed read shows the sentence and a working "Tentar de novo" | same run PASS | `page.test.ts:130`, `:132`-`:133` | PASS (carried from `cc6e6a5`) |
| C13 | "Questão N de M" among the non-reported, bar in the frame's proportion | same run PASS | `page.test.ts:154` - `getByText('Questão 2 de 2')`; `:156`-`:157` - `bar.max` 2, `bar.value` 1 | PASS - AC 7 was corrected in the plan to describe what the frame draws, and the assertion matches it for the *unanswered* state. The *answered* state is G2 and no check reaches it |
| C14 | the way back says "(progresso salvo)" and leads to T-06 | same run PASS | `page.test.ts:164`, `:165` | PASS (carried from `cc6e6a5`) |
| C15 | "Confirmar" disabled with nothing chosen | same run PASS | `page.test.ts:171`, `:174` | PASS (carried from `cc6e6a5`) |
| C16 | 1-4 and A-D each choose their option | same run PASS | `page.test.ts:184`-`:201` - a loop over all eight keys, each asserting `aria-pressed` `'true'` with `` `a tecla ${key}` `` as the message | PASS (verified at `d9280c0`) |
| C17 | `201` with `is_correct` from the key, written in the transaction | Go http run PASS | `api/internal/adapters/in/http/quizzes_test.go:206`, `:213`, `:228` | PASS (carried from `cc6e6a5`) |
| C18 | a correct answer carries no explanation or citation | same run PASS | `quizzes_test.go:244`, `:247`, `:250` | PASS (carried from `cc6e6a5`) |
| C19 | a wrong answer carries key, explanation and citation | same run PASS | `quizzes_test.go:262`, `:271` | PASS (carried from `cc6e6a5`) |
| C20 | confirming twice is `409 answer_exists`, first answer kept | same run PASS | `quizzes_test.go:285`, `:289`, `:292` | PASS (carried from `cc6e6a5`) |
| C21 | out of order is `409 question_out_of_order` | same run PASS | `quizzes_test.go:304`, `:307` | PASS (carried from `cc6e6a5`) |
| C22 | a completed session is `409 quiz_not_in_progress` | same run PASS | `quizzes_test.go:321` | PASS (carried from `cc6e6a5`) |
| C23 | a foreign option is `422` with `invalid_option` | same run PASS | `quizzes_test.go:333`, `:336` | PASS (carried from `cc6e6a5`) |
| C24 | the session's row is locked before state and order are read | `go -C api test ./internal/app/quiz -v -count=1` PASS | `api/internal/app/quiz/answer_test.go:159`, `:170` | PASS (carried from `cc6e6a5`, citation refreshed - the file grew) |
| C25 | two simultaneous confirmations write one answer | same run PASS | `api/internal/app/quiz/answer_test.go:211`, `:214` | PASS (carried from `cc6e6a5`, citation refreshed) |
| C26 | a correct answer, arranged as `10:896` | web run PASS | `page.test.ts:243` - full `arrangement(...)` `toEqual`, with `'button A Usabilidade Você acertou ✓'` at `:248`; `:240` `.why` null; `:257`-`:259` the leftovers in `other` | **FAIL** - the arrangement it asserts carries `'button-secondary ⋯'` (`:245`), which the frame does not draw (G1) |
| C27 | a wrong answer, arranged as `10:791` | same run PASS | `page.test.ts:285` - full `arrangement(...)`, with `'button A Usabilidade Resposta certa ✓'`, `'button B Manutenibilidade Sua resposta ✗'`, `'h2 Por que é A'` and `'p Fonte: aula-02-qualidade.pdf · página 14 [file-text]'` at `:299`; `:301`-`:302` the states | **FAIL** - same `'button-secondary ⋯'` at `:287` (G1) |
| C28 | "Confirmar" disabled while the answer is written | same run PASS | `page.test.ts:315` | PASS (carried from `cc6e6a5`, citation refreshed) |
| C29 | a failed write shows the sentence and a "Tentar de novo" that re-sends | same run PASS | `page.test.ts:331` - `toContain('Não foi possível gravar a resposta')`; `:333` - option still `aria-pressed`; `:334` + `:345` - the retry is clicked and lands on "Próxima" | PASS (verified at `d9280c0`) |
| C30 | options lock, focus to "Próxima", Enter advances | same run PASS | `page.test.ts:379`, `:381`, `:384`-`:385` | PASS (carried from `cc6e6a5`, citation refreshed) |
| C31 | the last answer completes the session in the same transaction | Go quiz run PASS | `api/internal/app/quiz/answer_test.go:71`, `:74`, `:88`, `:91` | PASS (carried from `cc6e6a5`) |
| C32 | `quiz_status` carries the state after the write | Go http run PASS | `quizzes_test.go:361`, `:368` | PASS (carried from `cc6e6a5`, citation refreshed) |
| C33 | "Ver resultado" on the last question leads to T-10 | web run PASS | `page.test.ts:401`, `:403` | PASS (carried from `cc6e6a5`, citation refreshed) |
| C34 | T-10's score and counts line, arranged as `10:980` | same run PASS | `resultado/page.test.ts:66` - `arrangement(...)` `toEqual`, with `:71` `'p 2 acertos 1 erro 1 reportada (não conta)'` | PASS (verified at `d9280c0`) - matches the frame now |
| C35 | the denominator is the answered questions | same run PASS | `resultado/page.test.ts:86`, `:87` | PASS (carried from `cc6e6a5`) |
| C36 | waiting rows while the result is read | same run PASS | `resultado/page.test.ts:95`, `:96` | PASS (carried from `cc6e6a5`) |
| C37 | a failed read shows the sentence and a working retry | same run PASS | `resultado/page.test.ts:104`, `:106`-`:107` | PASS (carried from `cc6e6a5`) |
| C38 | with no errors, "Você acertou todas" and "Nova sessão" | same run PASS | `resultado/page.test.ts:117`, `:119`, `:120` | PASS (carried from `cc6e6a5`) |
| C39 | generated code matches the contract; Redocly clean | `make check-generated` exit 0; Redocly 2.71.0 valid | `scripts/check-generated.sh`; `openapi.yaml:1` | PASS (verified at `d9280c0`) |
| C40 | `answered_count` from the rows, not zero | `go -C api test ./internal/adapters/out/postgres -v -count=1` PASS | `api/internal/adapters/out/postgres/answers_test.go:41`, `:67` | PASS (verified at `d9280c0` - C42 now carries the `remaining_count` half, which is what round 1 found missing) |
| C41 | an answered question stops being unseen | same run PASS | `answers_test.go:100`, `:123`, `:126` | PASS (carried from `cc6e6a5`) |
| C42 | with two of three answered, `remaining_count` is 1 | Go http run, `TestGetSubject/with_a_session` PASS | `api/internal/adapters/in/http/subjects_test.go:699` - `if p.QuestionCount != 3 \|\| p.AnsweredCount != 2 \|\| p.RemainingCount != 1`, at the HTTP boundary | PASS (new, verified at `d9280c0`) |
| C43 | Enter confirms an option chosen from the keyboard | web run, `T-09 confirms with Enter` PASS | `page.test.ts:216` - `findByRole('button', { name: /Próxima/ })` after `key: 'Enter'`; `:217`-`:218` - `sent` has 2 requests and `sent[1].method` is `POST` | PASS (new, verified at `d9280c0`) |
| C44 | `400 malformed_request` for a non-uuid id on both routes and a non-JSON body | Go http run, `TestAnswerQuizQuestion/malformed` PASS | `api/internal/adapters/in/http/quizzes_test.go:347`, `:349`, `:352` - three `checkProblem(…, 400, MalformedRequest)` | PASS for the three forms it names (new, verified at `d9280c0`). The handler's own nil-body branch is a fourth form it does not reach - G3 |
| C45 | out of order and a foreign option are refused at the service layer, writing nothing | Go quiz run, both subtests PASS | `api/internal/app/quiz/answer_test.go:106` - `errors.Is(err, domain.ErrQuestionOutOfOrder)`, `:109` nothing written, `:114` the first question still accepted; `:127` - `errors.Is(err, domain.ErrInvalidOption)`, `:130` nothing written | PASS (new, verified at `d9280c0`) |

## Coverage

*recomputed at `d9280c0`; rows whose authority the fix did not touch are marked carried*

| Set (size) | Recomputed from | Member -> proof | Unproven |
| --- | --- | --- | --- |
| `GET /api/quizzes/{quiz_id}` statuses (4) | `openapi.yaml` | 200 C5 · 400 C44 · 401 C9 · 404 C8 | - (closed this round) |
| `POST /api/quiz_questions/{quiz_question_id}/answer` statuses (6) | `openapi.yaml` | 201 C17 · 400 C44 · 401 C9 · 404 C8 · 409 C20/C21/C22 · 422 C23 | - for the statuses. `checks.md` still sizes these rows 3 and 5 and puts `400` in a row of its own, which is bookkeeping, not a gap |
| ways a request is malformed on these routes (4) | the handler and the generated decoder | non-uuid quiz id C44 · non-uuid quiz_question id C44 · non-JSON body C44 · **absent/`null` body** — | **the nil-body branch** at `api/internal/adapters/in/http/quizzes.go:32`; mutant 3 survived (G3) |
| the three `409` codes (3) | `docs/api-map.md#códigos-de-erro` | C20 · C21 · C22 | - (carried) |
| one-way doors (5) | `plan.md#landing` | 1 C1/C25 · 2 C2 · 3 C3 · 4 C6 · 5 C7/C18 | - (carried) |
| new entities (1) | `docs/data-model.md#answers` | `answers` C1, C2, C3 | - (carried) |
| `answers` columns (6) | `docs/data-model.md#answers` | all six at `api/migrations/answers_test.go:58`-`:65` | - (carried) |
| `quizzes.status` transitions (2) | AC 24 | C31 both | - (carried) |
| correction outcomes (2) | AC 11-13 | C17/C18 · C17/C19 | - (carried) |
| service-layer refusals (5) | `api/internal/app/quiz/answer.go` | not in progress C24 · answer exists C25 · out of order C45 · foreign option C45 · complete-or-not C31 | - (closed this round) |
| T-09 states (8) | the frames, the wireframe's state table and the screen | antes C10 · acerto C26 · erro C27 · carregando C11 · falha ao carregar C12 · falha ao gravar C29 · não encontrado `page.test.ts:349` · sessão concluída -> T-10 `page.test.ts:356` | - (the last two have tests but no check id; judged not owed) |
| T-10 states (4) | frame `10:980` | C34 · C38 · C36 · C37 | - (carried) |
| screens compared with a binding frame (4) | the Figma file | `10:709` C10 · `10:791` C27 · `10:896` C26 · `10:980` C34 | **`10:709`, `10:791` and `10:896`** - all three assert a `⋯` the frame does not draw that way (G1), and none of them reaches the progress bar's value (G2) |
| what the `progress` element shows (2) | the three T-09 frames | before an answer C13 · **after an answer** — | **after an answer** - `arrangement()` prints `progress` without its value (`web/src/lib/testing/arrangement.ts:14`), and no other assertion reads `value` in an answered state (G2) |
| `AnswerOption` variants (5) | Figma `6:229` | neutra C10 · escolhida C16 (`aria-pressed`) · gabarito C26/C27 · sua resposta C27 · as que sobram C26 `page.test.ts:258` and C27 `:302` | - (closed this round) |
| semantic success tokens (4) | Figma `Color` collection | n/a - design-system values, confirmed exact against the file in round 1; no token in `web/src/lib/styles/app.css` carries a repo test | - (judged not owed; see F9) |
| `Subject.quiz_in_progress` counts (3) | `docs/api-map.md#recursos` | `question_count` C40/C42 · `answered_count` C40/C42 · `remaining_count` C42 | - (closed this round) |
| keys that choose an option (8) | AC 10 | all eight, looped at `page.test.ts:184` | - (closed this round) |
| keyboard actions (2) | AC 10, AC 23 | Enter advances C30 · Enter confirms C43 | - (closed this round) |

## Test policy rows

*re-judged at `d9280c0` for every row round 1 left unmet and every row classifying a file
the fix touched; the rest carried from `cc6e6a5`*

| Row | Files it classifies | Required proof | Expectation met |
| --- | --- | --- | --- |
| Decide, alcançado por uma borda | `api/internal/app/quiz/answer.go` (5 branch points) | one at the boundary **and** one in its own layer, a case per row | **yes** (was no) - boundary C20-C23/C32; own layer C24, C25, C31 and now C45 for `ErrQuestionOutOfOrder` (`answer_test.go:106`) and `ErrInvalidOption` (`:127`) |
| Decide, alcançado por uma borda | `api/internal/adapters/in/http/quizzes.go` (the error table) | one at the boundary, a case per row | **no** - the four domain errors are covered and three forms of `400` are now proven, but the file's own `req.Body == nil` row (`quizzes.go:32`) has no case and its code is unproven (G3) |
| Decide, alcançado por uma borda | `api/internal/adapters/out/postgres/quizzes.go` | boundary + own layer | yes (carried from `cc6e6a5`) |
| Decide, na sua própria camada | `web/src/routes/(app)/sessoes/[quiz_id]/+page.svelte` | a case per state in its own layer | **yes** on coverage - all eight rendered states have a test, and the three drawn ones now assert their arrangement. The arrangement they assert is not the frame's, which is G1, a step-1 finding rather than an unmet policy row |
| Decide, na sua própria camada | `web/src/routes/(app)/sessoes/[quiz_id]/resultado/+page.svelte` | a case per state | yes (verified at `d9280c0`) |
| Decide, na sua própria camada | `web/src/lib/components/question-card.svelte` "(se existir)" | 4 rows | n/a - not created; the markup is inline at `+page.svelte:183` and all four marks are now asserted |
| Entrada que não decide nada | the `AnswerQuizQuestion` body | the accepted entry, each refused entry, each error path | **no** - accepted C17, `invalid_option` C23, non-JSON C44; the absent/`null` body path is still unproven (G3) |
| Instrumentação, repasses | `api/internal/domain/quiz/answer.go` | none of its own | yes (carried from `cc6e6a5`) |

## Swept

*carried from `cc6e6a5`; the fix touched none of these rows*

| Row | Resolves to | Verified against the code |
| --- | --- | --- |
| data lifecycle | existing | the cascade is real (`api/migrations/00008_answers.sql:27`, `:30`) and C3 asserts it; the row still credits it to item 0017, which created only the composite unique keys the FKs point at |
| observability | existing | unchanged by this diff |
| dependency failure | n/a | correct |

## Faults injected

Isolated in a scratch worktree at `/tmp/verify-0018-r2/scratch`
(`git worktree add … HEAD --detach`), removed afterwards. The real tree's
`git status --porcelain` was empty before and empty after; `HEAD` is still `d9280c0` and
`git worktree list` shows only the two real worktrees. No `git stash`.

Re-injected on the surfaces the fix touched (faults 1, 2) and on the surfaces it created
(faults 3, 4, 5), per the re-verification rules.

| # | Mutation | Location | Narrowest covering proof | Killed |
| --- | --- | --- | --- | --- |
| 1 | `RemainingCount: row.QuestionCount - row.AnsweredCount` -> `row.QuestionCount` (round 1's survivor) | `api/internal/app/subject/subject.go:89` | C42 `TestGetSubject/with_a_session` | **yes** - `subjects_test.go:700`: "counts 3/2/3 after two answers, want 3 questions, 2 answered and 1 left" |
| 2 | `else void confirm();` removed from the Enter branch (round 1's survivor) | `web/src/routes/(app)/sessoes/[quiz_id]/+page.svelte:98` | C43 `T-09 confirms with Enter` | **yes** - 1 failed, 206 passed |
| 3 | the nil-body `400`: `MalformedRequest` -> `ValidationFailed` | `api/internal/adapters/in/http/quizzes.go:34` | C44 `TestAnswerQuizQuestion/malformed`, then the whole `./internal/adapters/in/http` package | **no** - package green in 159 s (G3) |
| 4 | `position` reverted to the pre-fix `current`-based form | `web/src/routes/(app)/sessoes/[quiz_id]/+page.svelte:43` | C26 and C27 | **yes** - both arrangement assertions failed (2 failed, 205 passed) |
| 5 | `if !ofQuestion {` -> `if false && !ofQuestion {` | `api/internal/app/quiz/answer.go:88` | C45 `TestAnswer/refuses_an_option_of_another_question` | **yes** - `answer_test.go:127` got the FK violation instead of `ErrInvalidOption` |

Five faults, one per distinct assertion surface. Four killed, one survived.

## Gate

- `go -C api test ./migrations ./internal/adapters/in/http ./internal/app/quiz ./internal/adapters/out/postgres ./internal/domain/quiz ./internal/app/subject -v -count=1` - all 30 named Go tests PASS individually. The run exited 1 on one **unrelated, pre-existing** test, `TestAccountsMigrationDown`, which failed to connect to its testcontainer ("unexpected EOF" after the container reported ready). It is untouched by this feature; re-running it alone and then the whole `migrations` package was green (`ok … 32.396s`). Recorded as an infrastructure flake, not a feature failure - but it is a container-readiness race in the shared harness and it will do this in CI.
- `npm --prefix web test -- --run` - 23 files, **207 passed, 0 failed**; all 20 named front-end tests shown individually
- `make check-generated` - exit 0
- `npx --yes @redocly/cli@2.71.0 lint openapi.yaml` - valid, 0 problems
- `npm --prefix web run lint` - exit 0
- `npm --prefix web run check` - 392 files, 0 errors, 0 warnings
- `cd api && go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.15.0 run ./...` - **0 issues**

## Ranked gaps

1. **G1 - the `⋯` is a boxed secondary button; the frames draw bare dots.** Code: `web/src/routes/(app)/sessoes/[quiz_id]/+page.svelte:139` (`class="button button-secondary menu-button"`). Checks: `web/src/routes/(app)/sessoes/[quiz_id]/page.test.ts:102`, `:245`, `:287` all assert `'button-secondary ⋯'`. Frames `10:709`, `10:791` and `10:896` draw three dots with no box, and the control proves the file distinguishes the two deliberately: `9:334` draws T-06's boxed one, which item 0017 pinned at `web/src/routes/(app)/disciplinas/[subject_id]/page.test.ts:1532` as "a square with the surface fill and the border of a secondary action, not a transparent ghost". Three checks now contradict their binding frame. **C10, C26, C27.**
2. **G2 - the progress bar advances on confirm; the frames freeze it.** `10:709`, `10:791` and `10:896` draw the identical counter *and* the identical fill (edge at x≈620 of a 531→1070 track in all three). The code advances it the moment the answer lands - `web/src/routes/(app)/sessoes/[quiz_id]/+page.svelte:81` updates `quiz`, so `answered` (`:34`) feeds `progress value` (`:179`) one step ahead of the counter the fix just froze. No check sees it: `arrangement()` records `progress` with no value (`web/src/lib/testing/arrangement.ts:14`) and C13 only reads the bar before an answer (`page.test.ts:156`). An element of the design with no check, and a composition difference after answering. **C13, C26, C27.**
3. **G3 - surviving mutant: the nil-body `400`.** `api/internal/adapters/in/http/quizzes.go:32` can return any code and the whole `in/http` package stays green. C44's three forms are a non-uuid quiz id, a non-uuid quiz_question id and `"{"`; none reaches the handler's own branch, which fires on a body that decodes to `null`. Leaves the `quizzes.go` Test policy row and the "entrada que não decide nada" row unmet. **C44.**

### Answers to the three questions you asked

- **F10, the unre-spelled literals:** not a gap. The only one that named a string the design
  fixes was C27's "Fonte:", and it is asserted verbatim now. "Questão 3 de 10" and "7 de 9"
  are sizes, not labels; their proofs assert the same shape at a different size.
- **F9, the success tokens:** not a gap, and leaving them is the right call. The design
  system owns a token's value, the values came from `get_variable_defs` rather than a guess,
  and I confirmed them exactly. No token in `app.css` has a test; adding one only here would
  be a convention this item did not create.
- **F12, the two tests with no check id:** not a gap. Both behaviours are proven, and no
  binding source decides them - the plan marks only `#sessão-de-questões` and `#recursos`
  binding, and `not_found` for T-06..T-12 lives in `#estados-das-telas`. I counted them as
  members of the "T-09 states" set with their tests as evidence.
