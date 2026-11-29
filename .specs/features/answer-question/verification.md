# Responder questão (0018) verification

**Verdict**: PASS
**Profile**: ui
**Diff range**: `9fb133b..005b560` · round 3 scoped to the fixes `d9280c0..c0d1d62` (C10,
C13, C26, C27, C44) and `c0d1d62..005b560` (C13 alone, the close-out)
**Round**: 3 - scoped
**Verifier**: independent sub-agent (author != verifier)

G1 and G3 were closed at `c0d1d62`. G2 was closed on the code there too, and left behind a
smaller finding of a different kind: in chasing the bar I measured the frames properly and
found that they do not fix a fill ratio at all, which means part of my own round-2 evidence
was weaker than I presented it. That correction is written out below, and it is what H1 came
out of - the bar's rule was left stated three incompatible ways. The user chose to keep the
code and align both texts to it, and `005b560` does exactly that. **H1 is closed and nothing
is outstanding.**

All 45 checks are PASS with a located `file:line`, every named test was shown to exist and
to have run, every gate is green, and no mutant survived.

Paths are relative to the worktree root
`/Users/marck/Developer/projects/IA_STUDY_/.claude/worktrees/feature+quiz-preparation`.

## Round 2 findings - disposition

*verified at `c0d1d62`*

| # | Round-2 finding | Disposition |
| --- | --- | --- |
| G1 | the `⋯` was a boxed secondary button; the frames draw bare dots | **closed** - `web/src/routes/(app)/sessoes/[quiz_id]/+page.svelte:138` is `button button-ghost menu-button`, and the three arrangements assert `'button-ghost ⋯'` (`page.test.ts:102`, `:251`, `:293`). Checked against the CSS rather than the class name: `.button` sets `border: 0` (`web/src/lib/styles/app.css:191`), `.button-ghost` sets `background: transparent` and nothing else that paints (`:225`-`:228`), so nothing draws a box - which is what the frames show. The accent colour `.button-ghost` would give the glyph is overridden by `.menu-button`'s `--color-text-muted`, matching the grey dots in the frames. And it is the same class the T-06 PDF row uses for its bare dots (`web/src/lib/components/pdf-row.svelte:60`), which was the control. **Nothing in the frames still differs here.** |
| G2 | the bar advanced on confirm | **closed on the code** - `+page.svelte:178` is `value={position - 1}` and the `answered` derived is gone; `page.test.ts:239`/`:245` read `progress.value` either side of the confirmation and assert it is unchanged; the mutant is killed (fault 1). But see the correction below and **H1** |
| G3 | surviving mutant on the nil-body `400` | **closed, and the resolution is the honest one** - see the judgement below |

## Correction to my own round-2 evidence

*verified at `c0d1d62`* - you asked me to re-measure the fill, and the answer changes
what round 2 was entitled to claim.

I took the geometry out of Figma instead of off a screenshot. In frame `10:709` the
`ProgressBar` instance is **W 880** and its `Fill` child is **W 144** - 16.36%. The
component's own description reads "Progresso: envio de PDF e questões respondidas. Ajuste
a largura do Fill." So the fill is set by hand per use, and 144 is what it is when nobody
sets it.

Then the control: in T-06's frame `9:334`, the SessionCard's `ProgressBar > Fill` is
**also W 144**, beside a label reading "4 de 10 respondidas, faltam 6". Two screens, two
different stated progresses, the same 144 px.

Two consequences, and I would rather say both plainly than keep the tidier version:

1. **The frames do not decide a fill ratio.** 144/880 is not `2/10`, not `3/10`, not any
   clean fraction, and it is identical on a screen that claims 40%. So your open question -
   "if the ratio the frame draws is not `(position-1)/total`, that is still open" - resolves
   as *the frames do not draw a ratio*. `(position - 1) / shown.length` is not contradicted
   by the binding source; it is simply not decided by it. Nothing to fix in the code.
2. **Round 2's G2 evidence was weaker than I wrote it.** I argued the bar should freeze
   because all three T-09 frames draw the identical fill. That is equally consistent with
   all three inheriting an unadjusted default, which is what I now think happened. The
   conclusion still holds, but on the other half of the argument, which does survive: the
   **counter** is identical in all three frames, and that is text a designer typed, not a
   component default. A bar directly under a counter that stays put should not jump. So
   freezing the bar is right, and the frames are not what proves it.

That is why H1 below is about the written rule rather than about the pixels.

## Judgement on G3, as you asked

Declaring the line uncovered is the honest resolution. **The line should stay.** My
reasoning:

- Your diagnosis checks out. The 422 comes from the contract's own validation, and C44
  asserts what a client actually receives (`api/internal/adapters/in/http/quizzes_test.go:359`
  - `checkProblem(t, "a body that decodes to null", …, 422, ValidationFailed)`).
- The convention claim checks out too: `api/internal/adapters/in/http/documents.go:55` and
  `api/internal/adapters/in/http/quiz_preparations.go:44` carry the identical guard. This
  item did not introduce it.
- The guard sits immediately before `req.Body.OptionId` is dereferenced
  (`api/internal/adapters/in/http/quizzes.go:38`). Removing it trades an unreachable branch
  for a nil dereference if the generated validation ever stops rejecting `null` - a panic
  and a 500 instead of a 400. An unreachable nil check before a pointer dereference is
  ordinary defensive Go, and deleting it here while two other handlers keep it would make
  the codebase less consistent, not more.

So: no finding against this item, and I am not asking for the line to go. Declaring it as
covered by nothing, in the preamble, is exactly right - it is the rare case where "no check
claims this" is the true statement rather than a gap.

I also tried to kill C44's new case and could not, for a reason worth recording: dropping
`required: [option_id]` from `AnswerRequest` in `openapi.yaml` and regenerating makes the
package **fail to compile** (`quizzes.go:38:44: cannot convert req.Body.OptionId`). The
422 is owned entirely by the contract plus generated validation, so no hand-written line of
this item can be mutated to change it. That is not a surviving mutant - the mutation was
invalid - but it does mean C44's new case documents a contract behaviour rather than
guarding this item's code.

## Binding sources

*T-09's three frames and the T-06 control re-opened and measured at `c0d1d62`; the
document sources carried from `cc6e6a5`. The close-out `005b560` changed only `plan.md`,
`checks.md` and one test comment, so it reaches no source here and the whole section is
carried forward unchanged.*

| Source | Opened | Contradiction | Uncovered |
| --- | --- | --- | --- |
| `docs/api-map.md#sessão-de-questões` | carried from `cc6e6a5` | none | - |
| `docs/api-map.md#recursos` | carried from `cc6e6a5` | none | - |
| `docs/data-model.md#answers` | carried from `cc6e6a5` | none | - |
| Figma `10:709` | yes - re-opened at `c0d1d62`; `ProgressBar` and its `Fill` selected and their widths read from the Design panel (880 and 144) | none - the bare `⋯` now matches (`+page.svelte:138`), and the fill is an unadjusted component default, so the frame decides no ratio | - |
| Figma `10:791` | yes - re-opened | none | - |
| Figma `10:896` | yes - re-opened | none | - |
| Figma `10:980` | carried from `d9280c0` - matched there | none | - |
| Figma `9:334` (T-06) - control | yes - `SessionCard > ProgressBar > Fill` selected, also **W 144** beside "4 de 10 respondidas" | n/a - the control that shows the 144 is a default, not a decision | - |
| Figma `AnswerOption` set `6:229` | carried from `cc6e6a5` | none | - |
| Figma `Color` / `Primitives` | carried from `cc6e6a5` | none | - |

## Checks

*Proofs re-run in full at `c0d1d62` and again in full at the close-out `005b560`. Rows
marked "carried" keep a verdict the fix could not reach; their proof still re-ran at
`005b560` and still passed. Only C13's claim changed at the close-out, so only its row was
re-judged.*

| Check | Claim | Proof run | Evidence | Result |
| --- | --- | --- | --- | --- |
| C1 | unique `quiz_question_id` | `go -C api test ./migrations … -v -count=1` PASS | `api/migrations/answers_test.go:105` | PASS (carried from `cc6e6a5`) |
| C2 | both composite keys refuse | same run PASS | `api/migrations/answers_test.go:134`, `:150` | PASS (carried from `cc6e6a5`) |
| C3 | NOT NULL columns, cascade | same run PASS | `api/migrations/answers_test.go:61`, `:59`, `:169` | PASS (carried from `cc6e6a5`) |
| C4 | down then up | same run PASS | `api/migrations/migrations_test.go` - ran and passed at `c0d1d62` | PASS (carried from `cc6e6a5`) |
| C5 | `200` in position order | `go -C api test ./internal/adapters/in/http -v -count=1` PASS | `api/internal/adapters/in/http/quizzes_test.go:99`, `:103` | PASS (carried from `cc6e6a5`) |
| C6 | no key before an answer | same run PASS | `quizzes_test.go:134` | PASS (carried from `cc6e6a5`) |
| C7 | an answered question carries the `Answer` | same run PASS | `quizzes_test.go:166`, `:169`, `:172` | PASS (carried from `cc6e6a5`) |
| C8 | `404` for another student, contract walk | same run PASS | `api/internal/adapters/in/http/subjects_test.go:885`; bound `:898` | PASS (carried from `d9280c0`) |
| C9 | `401` with no session, contract walk | same run PASS | `api/internal/adapters/in/http/accounts_test.go:483`, `:487` | PASS (carried from `cc6e6a5`) |
| C10 | T-09 opens on the first unanswered question, arranged as `10:709` | `npm --prefix web test -- --run` PASS | `web/src/routes/(app)/sessoes/[quiz_id]/page.test.ts:100` - `arrangement(...)` `toEqual`, with `:102` `'button-ghost ⋯'` | PASS (verified at `c0d1d62`) - the asserted form now matches the frame |
| C11 | waiting rows while reading | same run PASS | `page.test.ts:120`, `:121` | PASS (carried from `cc6e6a5`) |
| C12 | a failed read and its retry | same run PASS | `page.test.ts:130`, `:132` | PASS (carried from `cc6e6a5`) |
| C13 | "Questão N de M" with the position among the non-reported, and the bar at **`value` N-1 over `max` M - one behind the counter** (AC 7, reworded at `005b560`) | same run PASS | `page.test.ts:154` - `getByText('Questão 2 de 2')` (N=2, M=2, the reported question excluded from both); `:158` - `bar.max).toBe(2)` (= M); `:159` - `bar.value).toBe(1)` (= N-1) | PASS (verified at `005b560`) - the assertion targets the check-defined value exactly, and fault 5 shows it is the only thing that catches an off-by-one in the bar |
| C14 | "(progresso salvo)" leads to T-06 | same run PASS | `page.test.ts:164`, `:165` | PASS (carried from `cc6e6a5`) |
| C15 | "Confirmar" disabled with nothing chosen | same run PASS | `page.test.ts:171`, `:174` | PASS (carried from `cc6e6a5`) |
| C16 | all eight keys choose their option | same run PASS | `page.test.ts:184`-`:201` - a loop over the eight keys | PASS (carried from `d9280c0`) |
| C17 | `201` with `is_correct` from the key | Go http run PASS | `quizzes_test.go:206`, `:213`, `:228` | PASS (carried from `cc6e6a5`) |
| C18 | a correct answer carries no explanation | same run PASS | `quizzes_test.go:244`, `:247`, `:250` | PASS (carried from `cc6e6a5`) |
| C19 | a wrong answer carries the citation | same run PASS | `quizzes_test.go:262`, `:271` | PASS (carried from `cc6e6a5`) |
| C20 | `409 answer_exists`, first answer kept | same run PASS | `quizzes_test.go:285`, `:289`, `:292` | PASS (carried from `cc6e6a5`) |
| C21 | `409 question_out_of_order` | same run PASS | `quizzes_test.go:304`, `:307` | PASS (carried from `cc6e6a5`) |
| C22 | `409 quiz_not_in_progress` | same run PASS | `quizzes_test.go:321` | PASS (carried from `cc6e6a5`) |
| C23 | `422` with `invalid_option` | same run PASS | `quizzes_test.go:333`, `:336` | PASS (carried from `cc6e6a5`) |
| C24 | the lock precedes the checks | `go -C api test ./internal/app/quiz -v -count=1` PASS | `api/internal/app/quiz/answer_test.go:159`, `:170` | PASS (carried from `cc6e6a5`) |
| C25 | two confirmations, one answer | same run PASS | `api/internal/app/quiz/answer_test.go:211`, `:214` | PASS (carried from `cc6e6a5`) |
| C26 | a correct answer, arranged as `10:896` | web run PASS | `page.test.ts:249` - full `arrangement(...)` with `:251` `'button-ghost ⋯'`; `:239`/`:245` - `const before = bar.value` … `expect(bar.value).toBe(before)` across the confirmation; `:243` `.why` null; `:263`-`:265` the leftovers in `other` | PASS (verified at `c0d1d62`) |
| C27 | a wrong answer, arranged as `10:791` | same run PASS | `page.test.ts:291` - full `arrangement(...)` with `:293` `'button-ghost ⋯'`, the two marks, `'h2 Por que é A'` and `'p Fonte: aula-02-qualidade.pdf · página 14 [file-text]'` | PASS (verified at `c0d1d62`) |
| C28 | "Confirmar" held while writing | same run PASS | `page.test.ts:321` | PASS (carried from `d9280c0`) |
| C29 | the write failure and its retry | same run PASS | `page.test.ts:337`, `:339`, `:351` | PASS (carried from `d9280c0`) |
| C30 | options lock, focus, Enter advances | same run PASS | `page.test.ts:385`, `:387`, `:390` | PASS (carried from `d9280c0`) |
| C31 | the last answer completes the session | Go quiz run PASS | `api/internal/app/quiz/answer_test.go:71`, `:74`, `:88`, `:91` | PASS (carried from `cc6e6a5`) |
| C32 | `quiz_status` after the write | Go http run PASS | `quizzes_test.go:368`, `:375` | PASS (carried from `cc6e6a5`) |
| C33 | "Ver resultado" leads to T-10 | web run PASS | `page.test.ts:407`, `:409` | PASS (carried from `cc6e6a5`) |
| C34 | T-10's score and counts line | same run PASS | `web/src/routes/(app)/sessoes/[quiz_id]/resultado/page.test.ts:66`, `:71` | PASS (carried from `d9280c0`) |
| C35 | only answered questions counted | same run PASS | `resultado/page.test.ts:86`, `:87` | PASS (carried from `cc6e6a5`) |
| C36 | T-10 waiting rows | same run PASS | `resultado/page.test.ts:95`, `:96` | PASS (carried from `cc6e6a5`) |
| C37 | T-10 read failure and retry | same run PASS | `resultado/page.test.ts:104`, `:106` | PASS (carried from `cc6e6a5`) |
| C38 | "Você acertou todas" and "Nova sessão" | same run PASS | `resultado/page.test.ts:117`, `:119`, `:120` | PASS (carried from `cc6e6a5`) |
| C39 | generated code matches the contract | `make check-generated` exit 0; Redocly valid | `scripts/check-generated.sh`; `openapi.yaml:1` | PASS (verified at `c0d1d62`) |
| C40 | `answered_count` from the rows | `go -C api test ./internal/adapters/out/postgres -v -count=1` PASS | `api/internal/adapters/out/postgres/answers_test.go:41`, `:67` | PASS (carried from `d9280c0`) |
| C41 | an answered question is no longer unseen | same run PASS | `answers_test.go:100`, `:123`, `:126` | PASS (carried from `cc6e6a5`) |
| C42 | `remaining_count` is 1 with two of three answered | Go http run PASS | `api/internal/adapters/in/http/subjects_test.go:699` | PASS (carried from `d9280c0`) |
| C43 | Enter confirms | web run PASS | `page.test.ts:216`, `:217`-`:218` | PASS (carried from `d9280c0`) |
| C44 | `400` for a non-uuid id and a non-JSON body, `422` for a body with no option | Go http run, `TestAnswerQuizQuestion/malformed` PASS | `quizzes_test.go:347`, `:349`, `:352` - three `checkProblem(…, 400, MalformedRequest)`; `:359` - `checkProblem(t, "a body that decodes to null", …, 422, ValidationFailed)` | PASS (verified at `c0d1d62`) |
| C45 | both refusals at the service layer | Go quiz run PASS | `api/internal/app/quiz/answer_test.go:106`, `:109`, `:114`, `:127`, `:130` | PASS (carried from `d9280c0`) |

## Coverage

*recomputed at `c0d1d62` for the rows the fix touched; the rest carried from `d9280c0`*

| Set (size) | Recomputed from | Member -> proof | Unproven |
| --- | --- | --- | --- |
| `GET /api/quizzes/{quiz_id}` statuses (4) | `openapi.yaml` | 200 C5 · 400 C44 · 401 C9 · 404 C8 | - |
| `POST …/answer` statuses (6) | `openapi.yaml` | 201 C17 · 400 C44 · 401 C9 · 404 C8 · 409 C20/C21/C22 · 422 C23 and C44 | - |
| ways a request is refused on these routes (4) | the handler, the generated validator and the contract | non-uuid quiz id C44 · non-uuid quiz_question id C44 · non-JSON body C44 · `null` body C44 (`quizzes_test.go:359`) | - (closed this round; the handler's unreachable nil guard is declared as claimed by nothing, which is the correct statement rather than a gap) |
| the three `409` codes (3) | `docs/api-map.md#códigos-de-erro` | C20 · C21 · C22 | - (carried) |
| one-way doors (5) | `plan.md#landing` | 1 C1/C25 · 2 C2 · 3 C3 · 4 C6 · 5 C7/C18 | - (carried) |
| new entities (1) | `docs/data-model.md#answers` | C1, C2, C3 | - (carried) |
| `answers` columns (6) | `docs/data-model.md#answers` | all six at `api/migrations/answers_test.go:58`-`:65` | - (carried) |
| `quizzes.status` transitions (2) | AC 24 | C31 both | - (carried) |
| correction outcomes (2) | AC 11-13 | C17/C18 · C17/C19 | - (carried) |
| service-layer refusals (5) | `api/internal/app/quiz/answer.go` | C24 · C25 · C45 · C45 · C31 | - (carried) |
| T-09 states (8) | the frames, the wireframe, the screen | C10 · C26 · C27 · C11 · C12 · C29 · `page.test.ts:355` · `page.test.ts:362` | - (carried) |
| T-10 states (4) | frame `10:980` | C34 · C38 · C36 · C37 | - (carried) |
| screens compared with a binding frame (4) | the Figma file | `10:709` C10 · `10:791` C27 · `10:896` C26 · `10:980` C34 | - (closed this round) |
| what the `progress` element shows (2) | the three T-09 frames **do not decide this** - see the correction above; the authority is AC 7, which `005b560` rewrote to state the rule the code implements and to record why the frames cannot settle it | before an answer C13 (`page.test.ts:159`) · after an answer C26 (`page.test.ts:245`) | - (closed at `005b560`: one rule, stated the same way in AC 7, in C13 and in the code) |
| `AnswerOption` variants (5) | Figma `6:229` | neutra C10 · escolhida C16 · gabarito C26/C27 · sua resposta C27 · as que sobram C26/C27 | - (carried) |
| semantic success tokens (4) | Figma `Color` collection | n/a - design-system values, judged not owed in round 2 | - (carried) |
| `Subject.quiz_in_progress` counts (3) | `docs/api-map.md#recursos` | C40/C42 · C40/C42 · C42 | - (carried) |
| keys that choose an option (8) | AC 10 | all eight at `page.test.ts:184` | - (carried) |
| keyboard actions (2) | AC 10, AC 23 | C30 · C43 | - (carried) |

## Test policy rows

*re-judged at `c0d1d62` for the row round 2 left unmet and for every row classifying a
file the fix touched; the rest carried from `d9280c0`. The close-out `005b560` touched no
file any row classifies - it changed `plan.md`, `checks.md` and one comment - so every row
is carried forward unchanged.*

| Row | Files it classifies | Required proof | Expectation met |
| --- | --- | --- | --- |
| Decide, alcançado por uma borda | `api/internal/app/quiz/answer.go` | boundary **and** own layer, a case per row | yes (carried from `d9280c0`) |
| Decide, alcançado por uma borda | `api/internal/adapters/in/http/quizzes.go` | one at the boundary, a case per row | **yes** (was no) - the four domain errors plus four forms of a refused request (C44). The file's `req.Body == nil` row is unreachable over HTTP and is declared as claimed by nothing; a row that cannot be exercised through the boundary cannot owe a boundary case |
| Decide, alcançado por uma borda | `api/internal/adapters/out/postgres/quizzes.go` | boundary + own layer | yes (carried from `cc6e6a5`) |
| Decide, na sua própria camada | `web/src/routes/(app)/sessoes/[quiz_id]/+page.svelte` | a case per state in its own layer | yes - all eight states, and the three drawn ones assert an arrangement that now matches the frames |
| Decide, na sua própria camada | `web/src/routes/(app)/sessoes/[quiz_id]/resultado/+page.svelte` | a case per state | yes (carried from `d9280c0`) |
| Decide, na sua própria camada | `web/src/lib/components/question-card.svelte` "(se existir)" | 4 rows | n/a (carried from `d9280c0`) |
| Entrada que não decide nada | the `AnswerQuizQuestion` body | the accepted entry, each refused entry, each error path | **yes** (was no) - accepted C17, `invalid_option` C23, non-JSON C44, `null` C44 |
| Instrumentação, repasses | `api/internal/domain/quiz/answer.go` | none of its own | yes (carried from `cc6e6a5`) |

## Swept

*carried from `cc6e6a5`; the fix touched none of these rows*

| Row | Resolves to | Verified against the code |
| --- | --- | --- |
| data lifecycle | existing | the cascade is real (`api/migrations/00008_answers.sql:27`, `:30`) and C3 asserts it; the row still credits it to item 0017, which created only the composite unique keys the FKs point at |
| observability | existing | unchanged by this diff |
| dependency failure | n/a | correct |

## Faults injected

Isolated in a scratch worktree (`git worktree add … HEAD --detach`), removed afterwards:
`/tmp/v18r3/scratch` at `c0d1d62` for faults 1-4, `/tmp/v18r3c/scratch` at `005b560` for
fault 5. The real tree's `git status --porcelain` was empty before and after each run;
`HEAD` is `005b560` and `git worktree list` shows only the two real worktrees. No
`git stash`.

Scoped to the surfaces each fix touched: the menu's class, the bar's value and C44's new
case at `c0d1d62`, and C13's reworded assertion at `005b560`.

| # | Mutation | Location | Narrowest covering proof | Killed |
| --- | --- | --- | --- | --- |
| 1 | `value={position - 1}` -> `value={shown.filter((q) => q.answer).length}` (the bar advances again) | `web/src/routes/(app)/sessoes/[quiz_id]/+page.svelte:178` | C26 | **yes** - 1 failed, 206 passed |
| 2 | `button-ghost` -> `button-secondary` on the menu | `web/src/routes/(app)/sessoes/[quiz_id]/+page.svelte:138` | C10, C26, C27 | **yes** - 3 failed, 204 passed |
| 3 | `required: [option_id]` dropped from `AnswerRequest`, regenerated | `openapi.yaml:917` | C44's `null`-body case | **invalid, not a survivor** - the package stops compiling (`quizzes.go:38:44: cannot convert req.Body.OptionId`). Recorded because it is the evidence that no hand-written line of this item owns the 422 |
| 4 | `position` reverted to the `current`-based form (the bar now depends on `position`, so this is a new coupling) | `web/src/routes/(app)/sessoes/[quiz_id]/+page.svelte:42` | C26, C27 | **yes** - 2 failed, 205 passed |
| 5 | `value={position - 1}` -> `value={position}` (the bar one step too far) | `web/src/routes/(app)/sessoes/[quiz_id]/+page.svelte:178` | C13 | **yes** - and **only** C13: 1 failed, 206 passed. Injected at `005b560` to confirm the reworded check bites, since no earlier fault had ever made C13 fail (round 3's fault 1 moved the bar in a scenario where N-1 and `answered` coincide, so C26 caught it and C13 did not) |

Four valid faults, four killed. No surviving mutant.

## Gate

- `go -C api test ./migrations ./internal/adapters/in/http ./internal/app/quiz ./internal/adapters/out/postgres ./internal/domain/quiz ./internal/app/subject -v -count=1` - all **30** named Go tests PASS individually. The run exited 1 on one **unrelated, pre-existing** test: `TestCreateSession` (item 0007), same signature as last round - the testcontainer reported ready and then `failed to receive message: unexpected EOF`, 76 s, on the same host port `55175`. Re-run alone it is green (`ok … 3.181s`). Recorded as a flake; see the note below.
- `npm --prefix web test -- --run` - 23 files, **207 passed, 0 failed**; all 20 named front-end tests shown individually
- `make check-generated` - exit 0
- `npx --yes @redocly/cli@2.71.0 lint openapi.yaml` - valid, 0 problems
- `npm --prefix web run lint` - exit 0
- `npm --prefix web run check` - 392 files, 0 errors, 0 warnings
- `cd api && go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.15.0 run ./...` - **0 issues**

**On the flake you deferred:** deferring it is the right call and I am not widening this
item's scope either. But it has now hit **two verification rounds running**, in a different
test each time (`TestAccountsMigrationDown` in the `migrations` package at `d9280c0`,
`TestCreateSession` in `in/http` here), with the same message and the **same host port
55175** both times. That it moves between tests and packages while the port stays fixed
points at the harness's container/port handling rather than at any one test, and it will
fail CI on a random job. Worth a backlog item of its own.

## Ranked gaps

**None.** Every finding from rounds 1, 2 and 3 is closed.

H1 was the last one, and `005b560` resolved it the way the user chose - keep the code,
align both texts to it:

- **AC 7** (`.specs/features/answer-question/plan.md:100`) now states the rule the code
  implements ("nas questões atrás da que está na tela sobre essas mesmas M - uma atrás do
  contador, e parada enquanto o contador está parado") and records why the frames cannot
  settle it: the fill they draw is the component's default, 144 of 880 on both screens that
  use it, so what decides is the counter they draw identically before and after. The clause
  that cited `10:709` as the authority for the proportion is gone, which is correct - it was
  the one part of the earlier wording that the measurement contradicted.
- **C13** (`.specs/features/answer-question/checks.md:106`) now states `value` N-1 over
  `max` M, one behind the counter. Its proof already asserted `max 2` and `value 1` beside
  "Questão 2 de 2"; under the new wording those are exactly the check-defined values, and
  fault 5 confirms the check is the only thing that catches the bar being one step off.
- **The code is unchanged** (`web/src/routes/(app)/sessoes/[quiz_id]/+page.svelte:178`),
  which is what makes this a wording change rather than a fourth behavioural round.

One leftover, not a finding and not worth a round of its own: the comment at
`web/src/routes/(app)/sessoes/[quiz_id]/page.test.ts:137` still read "a barra anda com as
respondidas (AC 7)", the rule as it was two commits ago, eighteen lines above the new
comment that says the opposite. It was a comment, so no assertion depended on it and no
check was weakened by it. The stale clause is deleted in the commit that records this
verdict; the comment now says only that the position is among the non-reported, and the
bar's rule stays stated once, beside its own assertion.
