# Responder questão (0018) verification

**Verdict**: FAIL
**Profile**: ui
**Diff range**: `9fb133b..cc6e6a5` (7 commits, branch `feature/answer-question`)
**Round**: 1 - full
**Verifier**: independent sub-agent (author != verifier)

Every proof was run at `HEAD` by the Verifier. All 41 checks have a located `file:line`
and every named test was shown to exist and to have run individually. The feature fails
on step 1: the binding frames decide two things the screens do not do, one of which the
checks themselves encode the wrong way; and on step 4: two mutants survived, both on
claims the checks make in words and no assertion reaches.

Paths below are relative to the worktree root
`/Users/marck/Developer/projects/IA_STUDY_/.claude/worktrees/feature+quiz-preparation`.

## Binding sources

| Source | Opened | Contradiction | Uncovered |
| --- | --- | --- | --- |
| `docs/api-map.md#sessão-de-questões` | yes - read in full | none - both routes, their codes and the "primeira sem `answer` e sem `reported`" rule match `openapi.yaml` and C5/C13 | - |
| `docs/api-map.md#recursos` | yes - read in full | none - `Quiz`, `QuizSummary`, `QuizQuestion`, `QuizOption`, `Answer`, `AnswerResult` and `Citation` in `openapi.yaml` carry exactly the declared fields | `400 malformed_request`, declared for both routes by the contract and handled at `api/internal/adapters/in/http/quizzes.go:32`, has no check (F6) |
| `docs/data-model.md#answers` | yes - read in full | none - the six columns, the unique `quiz_question_id`, both composite FKs and the `(question_id, answered_at)` index are in `api/migrations/00008_answers.sql` and asserted by C1-C3 | - |
| Figma `XDERoAhkZwIy6XKTCa31Tk` frame `10:709` (T-09 before answering) | yes - rendered in Chrome, tab on the file; labels re-read and confirmed | **yes** - the frame draws a `⋯` menu at the right of the back row; C10's arrangement at `web/src/routes/(app)/sessoes/[quiz_id]/page.test.ts:100` asserts the screen **without** it, and the screen has none (F1) | the `⋯` menu and its two disabled entries (F1) |
| Figma frame `10:791` (T-09 **after a wrong answer** - label confirmed, the caller's reading is right) | yes - rendered | the same missing `⋯` (F1) | arrangement: C27 claims "no arranjo da frame" and asserts only texts and `data-state`, never order or structure (F7) |
| Figma frame `10:896` (T-09 **after a correct answer** - label confirmed) | yes - rendered | the same missing `⋯` (F1) | arrangement: same as `10:791` (F7) |
| Figma frame `10:980` (T-10) | yes - rendered and zoomed | **yes** - the frame draws the counts line as three pills reading `7 acertos`, `2 erros`, `1 reportada (não conta)`, with **no** ✓ or ✗; C34 asserts `p ✓ 2 acertos ✗ 1 erro 1 reportada (não conta)` at `web/src/routes/(app)/sessoes/[quiz_id]/resultado/page.test.ts:71` and the screen renders the glyphs at `resultado/+page.svelte:92` (F3) | the three counts are chips with their own background in the frame and plain coloured text in the code (part of F3) |
| Figma `AnswerOption` component set, node `6:229` (design system) | yes - rendered | none - the five variants (default, selected, "gabarito", "sua resposta", muted) map one to one onto `data-state` `open`/`chosen`/`key`/`wrong`/`other` at `web/src/routes/(app)/sessoes/[quiz_id]/+page.svelte:159` | `open` and `other` are never asserted; no Coverage row names this set (F8) |
| Figma `Primitives` and `Color` variable collections (read for the new success tokens) | yes - Variables panel | none - `color/bg/success` -> `green/600` = `2E7D4F`, `color/bg/success-subtle` -> `green/50` = `E9F5EE`, matching `web/src/lib/styles/app.css:29` and `:30` exactly | no check covers the four new success tokens; nothing in the repo would catch a wrong hex (F9) |
| `docs/wireframes.md` T-09 / T-10 (not binding, read to enumerate) | yes | the T-10 counts line and the `⋯` menu diverge from the Figma; `CLAUDE.md` requires the wireframe to be corrected in the same change and it was not (part of F1, F3) | - |

**Enumeration of what the frames decide, per screen.**

T-09 (`10:709`, `10:791`, `10:896`): back link with "(progresso salvo)" ✓ C10/C14 ·
**`⋯` menu ✗ missing, no check (F1)** · "Questão N de M" ✓ C13 · progress bar ✓ C13 ·
statement ✓ C10 · four options with letter + text ✓ C10 · selected state ✓ C15/C16 ·
key state with "Você acertou" / "Resposta certa" + ✓ ✓ C26/C27 · wrong state with
"Sua resposta" + ✗ ✓ C27 · muted leftovers ✓ rendered, not asserted (F8) · explanation
panel with "POR QUE É B", body and "Fonte: … · página n" ✓ C27 (the "Fonte:" prefix
itself is not asserted, F10) · "Confirmar" ✓ C15 · "Próxima →" / "Ver resultado" ✓
C30/C33 · document order asserted only for `10:709` (F7).

T-10 (`10:980`): back link ✓ C34 · one card holding the result ✓ structurally present,
the card itself is not asserted · "Sessão concluída" ✓ C34 · "N de M" score ✓ C34/C35 ·
"acertos nas questões respondidas" ✓ C34 · **counts line - labels contradict the frame
(F3)** · "Refazer as que errei" with icon, disabled ✓ C34 + the extra T-10 test ·
"Ver respostas" disabled ✓ · "Voltar à disciplina" ✓ · "Nova sessão" replacing the first
action without errors ✓ C38.

The checks carry **no blanket visual-fidelity exemption**, so there is nothing to
enumerate behind one.

## Checks

| Check | Claim | Proof run | Evidence | Result |
| --- | --- | --- | --- | --- |
| C1 | `answers` unique on `quiz_question_id`, second answer refused by the database | `go -C api test ./migrations -v -count=1`, `TestAnswersMigrationIndexes/one_answer_per_quiz_question` PASS | `api/migrations/answers_test.go:105` - `refusedBy(t, "a second answer to the same question of the session", answer(...), "answers_quiz_question_id_key")` | PASS |
| C2 | both composite keys refuse an option of another question and a question mismatch | same run, `TestAnswersMigrationConstraints/option_of_another_question` and `/question_mismatch` PASS | `api/migrations/answers_test.go:134` - `refusedBy(..., "answers_question_id_option_id_fkey")`; `:150` - `refusedBy(..., "answers_quiz_question_id_question_id_fkey")` | PASS |
| C3 | `is_correct` and `answered_at` NOT NULL; deleting the PDF cascades the answer | same run, `TestAnswersMigrationSchema` and `TestAnswersMigrationConstraints/cascade` PASS | `api/migrations/answers_test.go:61` - `"answers.is_correct boolean NO"`, `:59` - `"answers.answered_at timestamp with time zone NO"`, compared with `slices.Equal` at `:69`; `api/migrations/answers_test.go:169` - `if left != 0` after `DELETE FROM documents` | PASS |
| C4 | down then up drops and recreates `answers`, leaving 0017's tables standing | same run, `TestDownOneThenUp` PASS | `api/migrations/migrations_test.go` (diff adds `answers` to the walked set); test ran and passed at `HEAD` | PASS |
| C5 | `200` with every question in `position` order, no cursor | `go -C api test ./internal/adapters/in/http -v -count=1`, `TestGetQuiz/in_position_order` PASS | `api/internal/adapters/in/http/quizzes_test.go:99` - `if len(got.Questions) != 3`; `:103` - `if q.Position != i+1` | PASS |
| C6 | the payload carries no `is_answer_key`, `explanation` or `citation` before an answer | same run, `TestGetQuiz/hides_the_answer_key` PASS | `api/internal/adapters/in/http/quizzes_test.go:134` - `for _, forbidden := range []string{"is_answer_key", "answer_key_option_id", "explanation", "citation"} { if strings.Contains(body, forbidden) ...` (asserted on the raw bytes) | PASS |
| C7 | an answered question carries the full `Answer`, correct answers included | same run, `TestGetQuiz/answered_question_carries_the_explanation` PASS | `api/internal/adapters/in/http/quizzes_test.go:166` - `answered.Answer.AnswerKeyOptionId.String() != key`; `:169` - explanation non-empty; `:172` - `Citation.DocumentName != "aula-01.pdf" \|\| PageNumber != 1` | PASS |
| C8 | both routes answer `404 not_found` for another student's id, walked from the contract | same run, `TestContractIsolation` PASS | `api/internal/adapters/in/http/subjects_test.go:870` - `checkProblem(t, key+" with another student's id", r, 404, NotFound)`, over `operations(t)`; the two new path params are registered at `:827-:828` | PASS |
| C9 | both routes answer `401 unauthenticated` with no session, walked from the contract | same run, `TestContractSecurity` PASS | `api/internal/adapters/in/http/accounts_test.go:483` - `unauthenticated := r.code == 401 && r.problem.Code == Unauthenticated`; `:487` - `if !op.public && !unauthenticated` | PASS |
| C10 | T-09 opens on the first unanswered question, arranged as `10:709` | `npm --prefix web test -- --run`, both named tests PASS | `web/src/routes/(app)/sessoes/[quiz_id]/page.test.ts:87` - `getByRole('heading', { name: 'Pergunta 2?' })` and `:88` `queryByRole(... 'Pergunta 1?')).toBeNull()`; arrangement at `:100` - `expect(arrangement(...)).toEqual([...])` | **FAIL** - the asserted arrangement omits the `⋯` menu that frame `10:709` draws, and the screen omits it too (F1) |
| C11 | while reading, waiting rows and no option | same run, `T-09 waits for the session` PASS | `web/src/routes/(app)/sessoes/[quiz_id]/page.test.ts:119` - `getByRole('status').textContent).toContain('Carregando')`; `:120` - `.waiting-row` count `toBeGreaterThan(0)`; `:121` - no `Confirmar` | PASS (precision: "nenhuma alternativa" is asserted only through the absence of `Confirmar`, F10) |
| C12 | a failed read shows "não foi possível carregar" and a "Tentar de novo" that re-reads | same run, `T-09 reports a read that failed` PASS | `web/src/routes/(app)/sessoes/[quiz_id]/page.test.ts:129` - `alert.textContent).toContain('Não foi possível carregar')`; `:131-:132` - click "Tentar de novo" then `findByRole('heading', { name: 'Pergunta 1?' })` | PASS |
| C13 | "Questão N de M" counts among the non-reported, bar in proportion | same run, `T-09 says which question of how many` PASS | `web/src/routes/(app)/sessoes/[quiz_id]/page.test.ts:153` - `getByText('Questão 2 de 2')`; `:155-:156` - `bar.max).toBe(2)`, `bar.value).toBe(1)` | PASS (precision: the check spells "Questão 3 de 10", which no assertion carries, and AC 7's "mesma proporção" is not what either the code or the frame does, F10) |
| C14 | the way back says "(progresso salvo)" and leads to T-06 | same run, `T-09 goes back without ending the session` PASS | `web/src/routes/(app)/sessoes/[quiz_id]/page.test.ts:163` - `back.getAttribute('href')).toBe('/disciplinas/'+subjectId)`; `:164` - `toContain('(progresso salvo)')` | PASS |
| C15 | "Confirmar" disabled with nothing chosen, enabled once one is | same run, `T-09 refuses to confirm with nothing chosen` PASS | `web/src/routes/(app)/sessoes/[quiz_id]/page.test.ts:170` - `confirm.disabled).toBe(true)`; `:173` - after a click, `toBe(false)` | PASS |
| C16 | 1-4 and A-D choose that option, Enter confirms | same run, `T-09 answers from the keyboard` PASS | `web/src/routes/(app)/sessoes/[quiz_id]/page.test.ts:183` - `aria-pressed` true after `key: '2'`; `:187` - after `key: 'c'` | **FAIL** - "Enter confirma" has no assertion (mutant 5 survived); and only 2 of the 8 keys are exercised although the Coverage row says "table-driven sobre as duas" (F5) |
| C17 | `201` with `is_correct` equal to the chosen option's `is_answer_key`, written in the transaction | `go -C api test ./internal/adapters/in/http -v -count=1`, `TestAnswerQuizQuestion/correct` and `/wrong` PASS | `api/internal/adapters/in/http/quizzes_test.go:206` - `if !got.IsCorrect`; `:213` - `count(*) FROM answers WHERE quiz_question_id = $1 AND is_correct` == 1; `:228` - `if got.IsCorrect` on the wrong one | PASS |
| C18 | a correct answer carries `answer_key_option_id` and no explanation or citation | same run, `/correct_carries_no_explanation` PASS | `api/internal/adapters/in/http/quizzes_test.go:244` - `if got.Explanation != nil`; `:247` - `if got.Citation != nil`; `:250` - `AnswerKeyOptionId.String() != key` | PASS |
| C19 | a wrong answer carries the key, the explanation and the citation | same run, `/wrong_carries_the_citation` PASS | `api/internal/adapters/in/http/quizzes_test.go:262` - key; `:271` - `Citation.DocumentName != "aula-01.pdf" \|\| PageNumber != 1` | PASS |
| C20 | confirming twice answers `409 answer_exists` and leaves the first answer | same run, `/answer_exists` PASS | `api/internal/adapters/in/http/quizzes_test.go:285` - `r.code != 409 \|\| r.problem.Code != AnswerExists`; `:289` and `:292` - exactly one answer, still the first option | PASS |
| C21 | a question that is not the first unanswered answers `409 question_out_of_order` | same run, `/question_out_of_order` PASS | `api/internal/adapters/in/http/quizzes_test.go:304` - `r.code != 409 \|\| r.problem.Code != QuestionOutOfOrder`; `:307` - nothing written | PASS |
| C22 | answering a `completed` session answers `409 quiz_not_in_progress` | same run, `/quiz_not_in_progress` PASS | `api/internal/adapters/in/http/quizzes_test.go:321` - `r.code != 409 \|\| r.problem.Code != QuizNotInProgress` | PASS |
| C23 | an option of another question answers `422` with `invalid_option` | same run, `/invalid_option` PASS | `api/internal/adapters/in/http/quizzes_test.go:333` - `r.code != 422`; `:336` - `checkPreparationFields(t, "invalid option", r, FieldError{Field: "option_id", Code: InvalidOption})` | PASS |
| C24 | the session's row is locked before the state and the order are read | `go -C api test ./internal/app/quiz -v -count=1`, `TestAnswer/locks_the_quiz_before_checking` PASS | `api/internal/app/quiz/answer_test.go:122` - no answer landed while the row was held `FOR UPDATE`; `:133` - `errors.Is(err, domain.ErrQuizNotInProgress)` once released | PASS |
| C25 | two simultaneous confirmations write one answer, the second gets `answer_exists` | same run, `TestAnswerRaces/same_question_twice` PASS | `api/internal/app/quiz/answer_test.go:174` - `accepted != 1 \|\| refused != 1`; `:177` - exactly one row | PASS |
| C26 | a correct answer marks ✓ with "Você acertou", no explanation, as `10:896` | `npm --prefix web test -- --run`, `T-09 shows a correct answer as the design draws it` PASS | `web/src/routes/(app)/sessoes/[quiz_id]/page.test.ts:211` - `getByText(/Você acertou/)`; `:212` - `container.querySelector('.why')).toBeNull()`; `:213` - `dataset.state).toBe('key')` | PASS (the "arranjo da frame" half of the claim has no structural assertion, F7) |
| C27 | a wrong answer marks ✗ "Sua resposta", ✓ "Resposta certa" and the source line, as `10:791` | same run, `T-09 shows a wrong answer as the design draws it` PASS | `web/src/routes/(app)/sessoes/[quiz_id]/page.test.ts:238`-`:243` - `getByText(/Sua resposta/)`, `/Resposta certa/`, `/A manutenibilidade reúne/`, `/aula-02-qualidade\.pdf · página 14/`, `dataset.state` `wrong` then `key` | PASS (the "Fonte:" prefix the check spells is not asserted, and the arrangement half has no structural assertion, F7/F10) |
| C28 | "Confirmar" stays disabled while the answer is written | same run, `T-09 holds the confirmation while it is written` PASS | `web/src/routes/(app)/sessoes/[quiz_id]/page.test.ts:256` - `waitFor(() => expect(confirm.disabled).toBe(true))` after the click, with the write deferred | PASS |
| C29 | a failed write shows "não foi possível gravar a resposta" and "Tentar de novo", keeping the chosen option | same run, `T-09 reports an answer it could not write` PASS | `web/src/routes/(app)/sessoes/[quiz_id]/page.test.ts:272` - `expect(alert.textContent).toBeTruthy()`; `:274` - `aria-pressed` still `true`; `:275` - `getByRole('button', { name: 'Confirmar' })` | **FAIL** - the screen shows neither string. `web/src/routes/(app)/sessoes/[quiz_id]/+page.svelte:192` renders the generic mapped message (`web/src/lib/api/errors.ts:26`, "Algo deu errado…") and the branch has **no "Tentar de novo"**; the proof asserts only that some text exists (F2) |
| C30 | after answering the options lock, focus goes to "Próxima" and Enter advances | same run, `T-09 locks the options once they are answered` PASS | `web/src/routes/(app)/sessoes/[quiz_id]/page.test.ts:293` - every option `.disabled).toBe(true)`; `:295` - `document.activeElement).toBe(next)`; `:298-:299` - Enter then `findByRole('heading', { name: 'Pergunta 2?' })` | PASS |
| C31 | the last answer completes the session in the same transaction; the one before keeps it | `go -C api test ./internal/app/quiz -v -count=1`, `TestAnswer/completes_the_quiz` and `/keeps_the_quiz_in_progress` PASS | `api/internal/app/quiz/answer_test.go:71` - `out.QuizStatus != domain.Completed`; `:74` - `status = 'completed' AND completed_at IS NOT NULL`; `:88` - `out.QuizStatus != domain.InProgress`; `:91` - `status = 'in_progress' AND completed_at IS NULL` | PASS |
| C32 | `AnswerResult.quiz_status` carries the state after the write | `go -C api test ./internal/adapters/in/http -v -count=1`, `/carries_the_quiz_status` PASS | `api/internal/adapters/in/http/quizzes_test.go:347` - `first.QuizStatus != "in_progress"`; `:354` - `last.QuizStatus != "completed"` | PASS |
| C33 | on the last question "Próxima" becomes "Ver resultado" and leads to T-10 | `npm --prefix web test -- --run`, `T-09 leads to the result on the last question` PASS | `web/src/routes/(app)/sessoes/[quiz_id]/page.test.ts:315` - `findByRole('button', { name: 'Ver resultado' })`; `:317` - `goto` called with `/sessoes/${quizId}/resultado` | PASS |
| C34 | T-10 shows the score and the counts line, arranged as `10:980` | same run, `T-10 is arranged as the design draws it` PASS | `web/src/routes/(app)/sessoes/[quiz_id]/resultado/page.test.ts:66` - `expect(arrangement(...)).toEqual([...])`, including `:71` `'p ✓ 2 acertos ✗ 1 erro 1 reportada (não conta)'` | **FAIL** - frame `10:980` draws that line as three pills with no ✓ and no ✗; the check spells the labels differently from the binding source and the code follows the check (`resultado/+page.svelte:92`) (F3) |
| C35 | the denominator is the answered questions, reported left out of it and of the line | same run, `T-10 counts only the questions that were answered` PASS | `web/src/routes/(app)/sessoes/[quiz_id]/resultado/page.test.ts:86` - `getByRole('heading', { level: 1 }).textContent…toContain('1 de 2')`; `:87` - `getByText(/1 reportada \(não conta\)/)` | PASS |
| C36 | while reading, T-10 shows waiting rows | same run, `T-10 waits for the result` PASS | `web/src/routes/(app)/sessoes/[quiz_id]/resultado/page.test.ts:95` - `getByRole('status').textContent).toContain('Carregando')`; `:96` - `.waiting-row` count `toBeGreaterThan(0)` | PASS |
| C37 | a failed read shows "não foi possível carregar" and a "Tentar de novo" that re-reads | same run, `T-10 reports a read that failed` PASS | `web/src/routes/(app)/sessoes/[quiz_id]/resultado/page.test.ts:104` - `toContain('Não foi possível carregar')`; `:106-:107` - click then `findByText(/Você acertou todas/)` | PASS |
| C38 | with no errors T-10 says "Você acertou todas", drops "Refazer as que errei", makes "Nova sessão" the main action | same run, `T-10 says the student got them all right` PASS | `web/src/routes/(app)/sessoes/[quiz_id]/resultado/page.test.ts:117` - `queryByRole('button', { name: /Refazer as que errei/ })).toBeNull()`; `:119` - `action.className).toContain('button-primary')`; `:120` - href `/disciplinas/${subjectId}/nova-sessao` | PASS |
| C39 | the generated Go and TypeScript match `openapi.yaml`, and the contract passes Redocly | `make check-generated` exit 0; `npx --yes @redocly/cli@2.71.0 lint openapi.yaml` - "Your API description is valid" | `scripts/check-generated.sh` (whole-tree diff after regeneration, exit 0); `openapi.yaml:1` validated with 0 problems | PASS |
| C40 | with answers stored, `Subject.quiz_in_progress` reports `answered_count` and `remaining_count` from the rows | `go -C api test ./internal/adapters/out/postgres -v -count=1`, `TestQuizInProgressCountsTheAnswers` PASS | `api/internal/adapters/out/postgres/answers_test.go:41` - `row.QuestionCount != 3 \|\| row.AnsweredCount != 0`; `:67` - `!= 3 \|\| != 2` after two answers | **FAIL** - `remaining_count` is computed at `api/internal/app/subject/subject.go:89` and no assertion anywhere reads it with answers present; mutant 1 (`RemainingCount: row.QuestionCount`) survived every covering proof (F4) |
| C41 | an answered question stops being unseen, even once its session is completed | same run, `TestUnseenQuestionsLeavesOutTheAnswered` PASS | `api/internal/adapters/out/postgres/answers_test.go:100` - both unseen before; `:123` - `len(after) != 1`; `:126` - `after[0].ID.Bytes != questions[1]` | PASS |

## Coverage

Recomputed from the authority of each set, not read back from `checks.md`.

| Set (size) | Recomputed from | Member -> proof | Unproven |
| --- | --- | --- | --- |
| `GET /api/quizzes/{quiz_id}` statuses (4) | `openapi.yaml` (the contract, which is the authority; `docs/api-map.md#recursos` agrees) | 200 C5 · 401 C9 · 404 C8 · 400 — | **`400 malformed_request`** - declared by the contract, no check, no test (F6) |
| `POST /api/quiz_questions/{quiz_question_id}/answer` statuses (6) | `openapi.yaml` | 201 C17 · 401 C9 · 404 C8 · 409 C20/C21/C22 · 422 C23 · 400 — | **`400 malformed_request`** - the handler has an explicit new branch at `api/internal/adapters/in/http/quizzes.go:32` and nothing exercises it (F6) |
| the three `409` codes of answering (3) | `docs/api-map.md#códigos-de-erro` | `answer_exists` C20 · `question_out_of_order` C21 · `quiz_not_in_progress` C22 | - |
| one-way doors (5) | `plan.md#landing` | 1 C1 and C25 · 2 C2 (and the FK text at `api/migrations/answers_test.go:78`) · 3 C3 · 4 C6 · 5 C7 and C18 | - |
| new entities (1) | `docs/data-model.md#answers` | `answers` C1, C2, C3 | - |
| `answers` columns (6) | `docs/data-model.md#answers` | all six, by name, type and nullability, at `api/migrations/answers_test.go:58-65` | - |
| `quizzes.status` transitions (2) | `plan.md#impact`, AC 24 | to `completed` C31 · stays `in_progress` C31 | - |
| correction outcomes (2) | AC 11-13 | correct C17/C18 · wrong C17/C19 | - |
| T-09 states (6) | the frames + `docs/api-map.md#estados-das-telas` | antes C10 · acerto C26 · erro C27 · carregando C11 · falha ao carregar C12 · falha ao gravar C29 | **falha ao gravar** - the state the screen renders is not the one AC 22 and C29 describe (F2) |
| T-10 states (4) | frame `10:980` + the wireframe's state table | com erro C34 · sem erro C38 · carregando C36 · falha ao carregar C37 | - |
| screens compared with a binding frame (4) | the Figma file | `10:709` C10 · `10:791` C27 · `10:896` C26 · `10:980` C34 | **`10:709` (F1) and `10:980` (F3)** contradict their frame; `10:791` and `10:896` have no structural assertion (F7) |
| `AnswerOption` variants (5) | Figma node `6:229` (the design system, which is the authority) | default `open` — · selected `chosen` C15/C16 (via `aria-pressed`) · gabarito `key` C26/C27 · sua resposta `wrong` C27 · muted `other` — | **`open` and `other`** - rendered at `web/src/routes/(app)/sessoes/[quiz_id]/+page.svelte:159`, never asserted, and `checks.md` gives the set no row (F8) |
| semantic success tokens (4) | Figma `Color` collection (`color/bg/success`, `bg/success-subtle`, `text/success`, `border/success`) | — | **all four** - `web/src/lib/styles/app.css:46`, `:47`, `:58`, `:65`; I confirmed the primitives match the file (`green/600` `2E7D4F`, `green/50` `E9F5EE`), but no check would catch a wrong one, and the Handoff names them in prose (F9) |
| `Subject.quiz_in_progress` counts (3) | `docs/api-map.md#recursos` | `question_count` C40 · `answered_count` C40 · `remaining_count` — | **`remaining_count`** - `api/internal/app/subject/subject.go:89`, mutant survived (F4) |
| keys that choose an option (8) | AC 10 | `1`,`2`,`3`,`4`,`A`,`B`,`C`,`D` - only `2` and `c` exercised at `web/src/routes/(app)/sessoes/[quiz_id]/page.test.ts:181` and `:185` | **6 of 8**, and the `Coverage` row in `checks.md` calls it "table-driven sobre as duas", which it is not (F5) |
| keyboard actions (2) | AC 10, AC 23 | Enter advances C30 · Enter confirms — | **Enter confirms** - `web/src/routes/(app)/sessoes/[quiz_id]/+page.svelte:90`, mutant 5 survived (F5) |

## Test policy rows

| Row | Files it classifies | Required proof | Expectation met |
| --- | --- | --- | --- |
| Decide, alcançado por uma borda | `api/internal/app/quiz/answer.go` (5 branch points) | one at the HTTP boundary **and** one in its own layer, a case per row of the decision table | **no** - at the boundary all five have a case (C20-C23, C32); in its own layer only three do: `ErrQuizNotInProgress` C24, `ErrAnswerExists` C25, complete/not C31. `ErrQuestionOutOfOrder` (`answer.go:81`) and `ErrInvalidOption` (`answer.go:89`) have no own-layer case (F11) |
| Decide, alcançado por uma borda | `api/internal/adapters/in/http/quizzes.go` (the error table) | one at the boundary, a case per row | **no** - the four domain errors are covered (C20-C23), the fifth row, the nil-body `400` at `quizzes.go:32`, has none (F6/F11) |
| Decide, alcançado por uma borda | `api/internal/adapters/out/postgres/quizzes.go` + `queries/quizzes.sql` | one at the boundary and one in its own layer | yes - order at the boundary C5, the counts and the unseen filter at the db layer C40/C41 (`api/internal/adapters/out/postgres/answers_test.go:41`, `:123`) |
| Decide, na sua própria camada | `web/src/routes/(app)/sessoes/[quiz_id]/+page.svelte` (six states, correct vs wrong) | one case per state in its own layer | partially - six states each have a test (C10, C11, C12, C26, C27, C29), but the write-failure case asserts a state the screen does not render (F2) and the keyboard table is 2 of 8 (F5) |
| Decide, na sua própria camada | `web/src/routes/(app)/sessoes/[quiz_id]/resultado/+page.svelte` (four states, with/without errors) | one case per state in its own layer | yes - C34, C35, C36, C37, C38, plus the extra `T-10 leaves the two ways out for items 0022 and 0023` |
| Decide, na sua própria camada | `web/src/lib/components/question-card.svelte` "(new, se existir)" | 4 decision rows | n/a - the component was not created; the option markup is inline at `web/src/routes/(app)/sessoes/[quiz_id]/+page.svelte:148`. Two of its four marks are asserted (F8) |
| Entrada que não decide nada | the `AnswerQuizQuestion` request body | the accepted entry, every refused entry, every error path | **no** - accepted C17, refused `invalid_option` C23, but the malformed/absent body path has no proof (F6) |
| Instrumentação, repasses | `api/internal/domain/quiz/answer.go` | none of its own, covered by its consumer | yes - C17 at `api/internal/adapters/in/http/quizzes_test.go:206` |

## Swept

| Row | Resolves to | Verified against the code |
| --- | --- | --- |
| data lifecycle | existing | the cascade is there, but it comes from the **two FKs this item's migration adds** (`api/migrations/00008_answers.sql:27` and `:30`), not "as FKs que o item 0017 criou" as the row says; 0017 left only the composite unique keys those FKs point at. The constraint cited is real and C3 asserts it (`api/migrations/answers_test.go:169`); the attribution in the row is wrong |
| observability | existing | `request_id` and span are applied by the shared middleware, unchanged by this diff; nothing in this item opts out |
| dependency failure | n/a | correct - the correction is a comparison with the key, no external call in the path |

## Faults injected

Isolated in a scratch worktree at `/tmp/verify-0018/scratch` (`git worktree add … HEAD
--detach`), removed afterwards. The real tree's `git status --porcelain` was empty before
and empty after, `HEAD` still `cc6e6a5`; `git worktree list` shows only the two real
worktrees. No `git stash` was used.

| # | Mutation | Location | Narrowest covering proof | Killed |
| --- | --- | --- | --- | --- |
| 1 | `RemainingCount: row.QuestionCount - row.AnsweredCount` -> `row.QuestionCount` | `api/internal/app/subject/subject.go:89` | C40 `TestQuizInProgressCountsTheAnswers`; also `./internal/adapters/in/http -run TestGetSubject/with_a_session` and the whole `./internal/app/subject` package | **no** |
| 2 | `IsCorrect: isKey` -> `!isKey` | `api/internal/app/quiz/answer.go:97` | C17 `TestAnswerQuizQuestion/correct` and `/wrong` | yes - `quizzes_test.go:207` and `:229` both failed |
| 3 | the RF-29 guard `if !out.Answer.IsCorrect` -> `if true` (explanation sent on a correct answer) | `api/internal/adapters/in/http/quizzes.go:60` | C18 `TestAnswerQuizQuestion/correct_carries_no_explanation` | yes - `quizzes_test.go:245` and `:248` failed |
| 4 | `q.answer && !q.reported` -> `q.answer \|\| q.reported` in the result's denominator | `web/src/routes/(app)/sessoes/[quiz_id]/resultado/+page.svelte:27` | C34/C35 | yes - both T-10 tests failed (2 failed, 202 passed) |
| 5 | Enter no longer confirms: `else void confirm();` removed | `web/src/routes/(app)/sessoes/[quiz_id]/+page.svelte:90` | C16 `T-09 answers from the keyboard`, and the whole 204-test front-end suite | **no** - 23 files, 204 tests, all green |

Five faults, one per distinct assertion surface (Go service state, Go domain correction,
Go HTTP serialisation, Svelte result counting, Svelte keyboard). Two surviving mutants.

## Gate

- `go -C api test ./migrations ./internal/adapters/in/http ./internal/app/quiz ./internal/adapters/out/postgres ./internal/domain/quiz ./internal/app/subject -v -count=1` - exit 0, 0 failures; all 26 named tests shown individually as PASS
- `npm --prefix web test -- --run` - 23 files, 204 passed, 0 failed; all 19 named tests shown individually
- `make check-generated` - exit 0
- `npx --yes @redocly/cli@2.71.0 lint openapi.yaml` - valid, 0 problems
- `npm --prefix web run lint` - exit 0
- `npm --prefix web run check` - 392 files, 0 errors, 0 warnings
- `cd api && go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.15.0 run ./...` - exit 0, **0 issues**

## Ranked gaps

1. **F1 - T-09 has no "⋯" menu.** Frames `10:709`, `10:791` and `10:896` all draw it at the right of the back row, and the plan requires its two entries "desenhadas e desabilitadas, não ausentes" (`plan.md` Out of scope, Assumptions). The screen renders only the back link - `web/src/routes/(app)/sessoes/[quiz_id]/+page.svelte:113`. C10's arrangement encodes the composition without it - `web/src/routes/(app)/sessoes/[quiz_id]/page.test.ts:100`. A composition finding, and the check contradicts the binding source. **C10.**
2. **F2 - the write-failure state is not the one AC 22 describes.** No "não foi possível gravar a resposta" (the string is nowhere in the repo; the screen shows the generic `internal_error` message from `web/src/lib/api/errors.ts:26`) and no "Tentar de novo" control - `web/src/routes/(app)/sessoes/[quiz_id]/+page.svelte:190`. The proof asserts only `expect(alert.textContent).toBeTruthy()` - `web/src/routes/(app)/sessoes/[quiz_id]/page.test.ts:272`. **C29.**
3. **F3 - T-10's counts line contradicts frame `10:980`.** The frame draws three pills, `7 acertos` / `2 erros` / `1 reportada (não conta)`, with no ✓ and no ✗; the check asserts the glyphs - `web/src/routes/(app)/sessoes/[quiz_id]/resultado/page.test.ts:71` - and the code renders them - `web/src/routes/(app)/sessoes/[quiz_id]/resultado/+page.svelte:92`. `docs/wireframes.md` still carries the old drawing and was not corrected in this change, as `CLAUDE.md` requires. **C34.**
4. **F4 - surviving mutant: `remaining_count`.** `api/internal/app/subject/subject.go:89` can be regressed to the pre-0018 value and every proof stays green. **C40.**
5. **F5 - surviving mutant: Enter no longer confirms.** `web/src/routes/(app)/sessoes/[quiz_id]/+page.svelte:90` can drop the confirmation and all 204 tests pass. The same check exercises 2 of the 8 keys while its Coverage row claims a table over both groups - `web/src/routes/(app)/sessoes/[quiz_id]/page.test.ts:181`. **C16.**
6. **F6 - `400 malformed_request` has no check on either new route.** The contract declares it for both and the handler has a new branch at `api/internal/adapters/in/http/quizzes.go:32`; every other route in the repo has such a test (e.g. `api/internal/adapters/in/http/subjects_test.go:242`). Leaves two Test policy rows unmet. **no check id.**
7. **F7 - C26 and C27 claim "no arranjo da frame" with no structural assertion.** Only texts and `data-state` are asserted - `web/src/routes/(app)/sessoes/[quiz_id]/page.test.ts:209` and `:236`. The explanation panel's place in the screen is not fixed by any proof. **C26, C27.**
8. **F8 - two of the `AnswerOption` set's five states are never asserted.** `open` and `other` at `web/src/routes/(app)/sessoes/[quiz_id]/+page.svelte:159`; `checks.md` gives the binding component set no Coverage row. **C26, C27.**
9. **F9 - the four new success tokens have no check.** `web/src/lib/styles/app.css:46`, `:47`, `:58`, `:65`. I verified them against the Figma `Color` and `Primitives` collections and they are exact (`green/600` = `2E7D4F`, `green/50` = `E9F5EE`), so this is a gap in the gate rather than a defect - but the Handoff names them in prose and nothing proves them. **no check id.**
10. **F10 - precision gaps in three checks.** C13 spells "Questão 3 de 10" and the proof asserts "Questão 2 de 2" (`web/src/routes/(app)/sessoes/[quiz_id]/page.test.ts:153`); C34 spells "7 de 9" and the proof asserts "2 de 3"; C27 spells the "Fonte:" prefix and the proof asserts only the tail (`:241`). Separately, AC 7's "barra de progresso na mesma proporção" describes neither the code (`answered/total`) nor the frame, which draws the bar less filled than the counter's position - the plan's wording is what is wrong here, not the code. **C13, C27, C34.**
11. **F11 - Test policy row 1 unmet for `api/internal/app/quiz/answer.go`.** `ErrQuestionOutOfOrder` (`answer.go:81`) and `ErrInvalidOption` (`answer.go:89`) are proven only across the HTTP boundary, and the row demands a case per decision row in the file's own layer. **no check id.**
12. **F12 - rendered states with no check and no plan row.** The `not-found` view of both screens (`web/src/routes/(app)/sessoes/[quiz_id]/+page.svelte:132`, `web/src/routes/(app)/sessoes/[quiz_id]/resultado/+page.svelte:67`) and the redirect of a `completed` session from T-09 to T-10 (`web/src/routes/(app)/sessoes/[quiz_id]/+page.svelte:51`). The plan's Observable table names neither. **no check id.**
13. **F13 - the contract walk's lower bound was not raised.** `api/internal/adapters/in/http/subjects_test.go:883` still reads `if found < 7`, which this item's two routes should have taken to 9. The walk itself is contract-driven, so the risk is small. **C8.**

## Note on the six states with no frame

T-09 loading / read failure / write failure and T-10 loading / read failure / "no wrong
answer" have no frame of their own, by the user's recorded decision (`plan.md`
Assumptions, `Confirmed? y`), owed as backlog item 0027. The gap is declared honestly:
`checks.md`'s preamble names all six, the Coverage table gives them a row of their own,
`docs/backlog/0027-frames-dos-estados-sem-desenho.md` exists, and `docs/backlog/README.md`
lists it. Four of the six are built on the shared `.waiting-row` and alert that T-07 uses
(`web/src/lib/styles/app.css:475`, also used by `web/src/routes/(app)/disciplinas/[subject_id]/nova-sessao/+page.svelte:123`),
which is the analogue the decision names, and their checks assert what the analogue fixes.
The absence of the frames is not counted as a finding here. **F2 is not about the missing
frame** - it is about the text and the control that AC 22, `docs/api-map.md#estados-das-telas`
and `docs/wireframes.md` all fix for that state regardless of any frame.
