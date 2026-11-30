# Retomar e encerrar sessão (0019) verification

**Verdict**: PASS
**Profile**: ui
**Diff range**: `0170564..2b5c995`
**Round**: 2 - scoped
**Verifier**: independent sub-agent (author != verifier)

Round 1 was verified at `22e2a11` and returned four ranked gaps. The fix to re-verify is
`22e2a11..2b5c995` (`216ad54` and `2b5c995`). All four gaps are closed, with the closing
assertion of each made to fail once in a scratch worktree. 29 checks proven at `2b5c995`
with a located `file:line`; 15 sets recomputed, none leaving a member unproven; 7
`Test policy` rows, all met; 5 faults injected, 5 killed, covering 6 distinct proofs.

**What this round re-ran, and what it carried.** Proofs re-ran **in full at `2b5c995`**,
as the procedure requires: three Go package invocations and one web suite run. Step 1
re-ran for the two surfaces the fix touched the interface of, by opening their frames
again in Chrome. `Coverage` rows were recomputed wherever the fix touched the authority
over the set or added a member; the rest carry from `22e2a11`. Citations were refreshed in
the four files the fix touched (`end_test.go`, `session-card.test.ts`, the two
`page.test.ts`); line numbers in files the fix did not touch carry from `22e2a11`. Every
section below marks itself.

Paths are relative to the worktree root
`/Users/marck/Developer/projects/IA_STUDY_/.claude/worktrees/feature+quiz-preparation`.

## The four gaps of round 1

| # | Gap at `22e2a11` | Closed by | Evidence at `2b5c995` |
| --- | --- | --- | --- |
| G1 | Composition unasserted on all three new surfaces | `regions()` on each | `web/src/lib/components/session-card.test.ts:124` and `:126` (T-06 block) · `web/src/routes/(app)/sessoes/[quiz_id]/page.test.ts:487`, `:489`, `:490` (M-05) · `web/src/routes/(app)/disciplinas/[subject_id]/page.test.ts:1664`, `:1665` (M-04) |
| G2 | Where the block sits on T-06 unasserted | the screen's own first four regions | `web/src/routes/(app)/disciplinas/[subject_id]/page.test.ts:1575` - `expect(screenRegions.slice(0, 4)).toEqual(['back', 'title-row', 'session-card', 'practice'])` |
| G3 | `Test policy` row unmet (Go): the delete-whole-session branch had no own-layer case | a new subtest, and a second proof on C3 | `api/internal/app/quiz/end_test.go:89` - `count(*) FROM quizzes WHERE id = $1` must be `0` |
| G4 | `Test policy` row unmet (Svelte): the `In progress` variant had no case in `session-card.test.ts` | two cases in that file | `web/src/lib/components/session-card.test.ts:113`-`:130` and `:136`-`:144` |

The smaller notes of round 1 were also answered, and each is judged in **Notes** below:
C15's citation, M-05's broken number agreement, `docs/backlog/0027`'s criterion numbers,
and the post-approval change to AC 16 and C20.

## The criterion that changed after approval

Round 1 recorded that `docs/wireframes.md` M-05 prescribes "Tentar de novo" for the
failure while AC 16, C20 and the code kept "Encerrar sessão". The fix judged the code
wrong and rewrote the criterion. I checked the four ends of that change independently:

- **The wireframe** (`docs/wireframes.md:718`): `Erro | Falha ao encerrar: "não foi
  possível encerrar" e "Tentar de novo".`
- **AC 16** (`plan.md:113`): "SHALL oferecer 'Tentar de novo' no lugar de 'Encerrar
  sessão', sem fechar", citing `docs/wireframes.md` M-05.
- **C20** (`checks.md:115`): "troca a ação por 'Tentar de novo', habilitada e sem fechar a
  modal".
- **The code** (`web/src/lib/components/end-session-modal.svelte:117`): `{message ?
  'Tentar de novo' : 'Encerrar sessão'}`, with the reasoning comment at `:11`-`:15`
  rewritten to match.

The four now say the same thing, and it is the thing the analogue says: the two sibling
confirmations swap the same label at `delete-subject-modal.svelte:115` and
`delete-pdf-modal.svelte:88`. The binding frame `16:890` cannot contradict it, because
I opened it this round and it draws only the success state - the failure state is one of
the two the plan records as having no frame, owed to item 0027.

**Nothing else depended on the old wording.** The only reader of that label was C20's
test, rewritten with it (`page.test.ts:578`-`:579`). The success-state label is unchanged
and still asserted verbatim by C16 (`page.test.ts:481`), and T-06's and M-04's own ends
never read the modal's primary label (`page.test.ts:1612`-`:1631`, `:1679`-`:1697`).
`docs/backlog/0027` names AC 15 and AC 16 by number and needed the renumber it got.

## Binding sources

Step 1 re-ran only where the fix touched the interface, per the scoping rule. The fix
changed `end-session-modal.svelte` (M-05) and added assertions naming frames `9:334`,
`16:890` and `16:908`; it changed no markup on T-06 or M-04.

| Source | Opened | Contradiction | Uncovered |
| --- | --- | --- | --- |
| Figma `16:890` (M-05, "Modais") | yes - **verified at `2b5c995`**, re-opened in Chrome (the Figma MCP is rate-limited to zero on this Starter account), screenshot at 100% | none. The frame draws the title "Encerrar a sessão?", "Você respondeu 4 de 10. As respostas ficam no histórico; as 6 questões sem resposta voltam a ser inéditas.", the "só saia da tela" line, and **two actions in one right-aligned row**, "Cancelar" outlined then "Encerrar sessão" filled. The fix's plural branch reproduces that sentence word for word (`end-session-modal.svelte:48`, `:85`), and the drawn state's primary label is still "Encerrar sessão". The swapped label belongs to the failure state, which this frame does not draw | - |
| Figma `9:334` with instance `9:388` (T-06, "Telas") | yes - **verified at `2b5c995`**, re-opened in Chrome, zoomed on the block | none. One row of two regions: on the left the title "Sessão em andamento · nova", the line "4 de 10 respondidas, faltam 6" and **the bar beneath that line, inside the left column**; on the right "Encerrar sessão" bare then "Retomar" filled with a play glyph. The block sits after the back link and the title row and **directly above "Praticar"**. That is exactly what `session-card.test.ts:124`/`:126` and `page.test.ts:1575` now assert | - |
| Figma `16:908` (M-04, "Modais") | yes - **verified at `2b5c995`**, seen beside `16:890` in the same canvas view | none. Three full-width **stacked** actions, widest first: "Retomar sessão" filled, "Encerrar e criar outra" outlined, "Cancelar" as a link. `page.test.ts:1664`/`:1665` assert the stack and the three members | - |
| Figma `10:709` (T-09, "Telas") | **carried from `22e2a11`** - opened there; the fix changed no T-09 markup | none. Round 1 found the attribution overclaimed, and the fix corrected it: `checks.md:141` now says the frame draws the "⋯" closed and names `docs/wireframes.md` T-09 as the authority for the two entries. I read that authority directly at `docs/wireframes.md:655` - "Questão com problema" (M-06) e "Encerrar sessão" (M-05) - and it is the order C15 asserts | - |
| `docs/api-map.md#sessão-de-questões` | **carried from `22e2a11`** - read there (`:71`, `:12`-`:14`, `:143`-`:163`); untouched by this fix | none | - |
| `docs/domain-model.md#conceitos-derivados` and `#exclusões` | **carried from `22e2a11`** - read there (`:206`-`:232`, `:146`-`:152`); untouched by this fix | none | - |
| `docs/wireframes.md` (not marked binding) | yes - **verified at `2b5c995`**, M-05 at `:695`-`:719`, T-09 at `:655` | none. Round 1's stale line is gone: the code now says what the M-05 state table at `:718` prescribes | - |

**Enumeration, per surface** (what the design decides that a selector can reach). Only the
three surfaces this round re-opened are re-enumerated; T-09's menu carries from `22e2a11`.

- *T-06 session block* (`9:334`/`9:388`): present - title with the kind after a dot (C22,
  and the kind itself now in both values at `session-card.test.ts:136`/`:142`), counts line
  (C22), bar with its ratio (C23), "Encerrar sessão" ghost (C22, C25), "Retomar" primary
  with the play glyph (C22, C24); order - C22; count - two actions, C22; variant -
  `data-status="in_progress"`, C22; absent with no session - C26; **arrangement - one row
  of two regions, and the bar inside the text region, `session-card.test.ts:124`/`:126`;
  the block's place among the screen's own regions, `page.test.ts:1575`**. Spacing, colour
  and type weight are out of reach and named against this block.
- *M-05* (`16:890`): title, both paragraph variants, the reminder line, two actions with
  their kinds and order, initial focus (C16, C17, C21); **arrangement - the body's four
  regions and the actions as a row that is not `stacked`, `page.test.ts:487`-`:490`**. The
  two states with no frame (`encerrando`, `falha ao encerrar`) enumerate what a selector
  can reach - `disabled` + `aria-busy` + no second request (C19); the alert's text, the
  label swapped to "Tentar de novo", the action still enabled, the dialog still open and
  the retry succeeding (C20) - so the no-frame exemption is enumerated, not blanket.
- *M-04* (`16:908`): title, line, three actions with kinds and order, both destinations
  (C27, C28, C29); **arrangement - `stacked`, three buttons, `page.test.ts:1664`/`:1665`**.

Every element and every arrangement these three frames decide now has a check. No element
the code renders is absent from the frames.

## Checks

**Verified at `2b5c995`.** Every proof re-ran at this `HEAD`, batched by target: three Go
package invocations (`-run 'TestUpdateQuiz|TestContractIsolation|TestContractSecurity'`,
`-run 'TestEndQuiz|TestEndQuizRaces'`, `-run 'TestDeleteUnansweredQuizQuestions'`, all
`-count=1 -v`) and one `npm --prefix web test -- --run --reporter=verbose`. Each named
test and subtest appears individually in the output as having run and passed; the 17 named
front-end tests were each printed by the verbose reporter. Citations in `end_test.go`,
`session-card.test.ts` and the two `page.test.ts` are refreshed at `2b5c995`; citations in
`quizzes_test.go`, `subjects_test.go`, `accounts_test.go` and `quiz_end_test.go` carry from
`22e2a11`, where they were located - the fix touched none of those files.

| Check | Claim | Proof run | Evidence | Result |
| --- | --- | --- | --- | --- |
| C1 | `204`, then `completed` + `completed_at` | `TestUpdateQuiz/ends_a_session_with_answers` PASS | `api/internal/adapters/in/http/quizzes_test.go:416` - `t.Fatalf("status %d body %s, want 204"…)`; `:421` - `SELECT count(*) … status = 'completed' AND completed_at IS NOT NULL` must be `1`; `:418` asserts the body is empty | PASS |
| C2 | unanswered leave, answered stay with their answers | `TestUpdateQuiz/removes_the_questions_with_no_answer` PASS | `quizzes_test.go:436` - `count(*) FROM quiz_questions WHERE quiz_id = $1` must be `4`; `:440` - each kept question still has `1` row in `answers`; `:445` - each of the six is gone | PASS |
| C3 | no answers at all: the session is deleted, `204` - at the boundary **and in its own layer** | `TestUpdateQuiz/deletes_a_session_with_no_answers` PASS · `TestEndQuiz/deletes_a_session_nobody_answered` PASS 1.43s | `quizzes_test.go:455` - `want 204`; `:457` - `count(*) FROM quizzes WHERE id = $1` must be `0`; `:460` - its `quiz_questions` gone too. **New:** `api/internal/app/quiz/end_test.go:89` - `count(*) FROM quizzes WHERE id = $1` must be `0`; `:92` - `count(*) FROM quiz_questions WHERE quiz_id = $1` must be `0`; `:97` - `len(ids) != len(questions)`, all three unseen again | PASS |
| C4 | the row is locked before anything is read | `TestEndQuiz/locks_the_quiz_before_reading` PASS 1.69s | `end_test.go:156` - while another tx holds the row, `count(*) FROM quiz_questions` is still `2`; `:168` - once released, `!errors.Is(err, domain.ErrQuizNotInProgress)` fails, i.e. the end reads what the holder wrote | PASS |
| C5 | two simultaneous ends: one accepts, one is refused | `TestEndQuizRaces/same_quiz_twice` PASS 1.37s | `end_test.go:209` - errors unless `accepted` is `1` and `refused` is `1` ("want exactly one of each"); `:212` - one question left | PASS |
| C6 | the unanswered become unseen again, the answered do not | `TestEndQuiz/unanswered_questions_become_unseen_again` PASS 1.41s | `end_test.go:109` - none unseen while it runs; `:120` - `len(ids) != 2` after; `:129` - the answered id must not be among them | PASS |
| C7 | the subject takes a new preparation afterwards | `TestUpdateQuiz/frees_the_subject_for_a_new_session` PASS | `quizzes_test.go:474` - `checkProblem(…, 409, QuizInProgress)` before; `:482` - `202` after | PASS |
| C8 | `409 quiz_not_in_progress` | `TestUpdateQuiz/quiz_not_in_progress` PASS | `quizzes_test.go:492` - `checkProblem(t, "a session already completed", …, 409, QuizNotInProgress)` | PASS |
| C9 | `404 not_found` for another student's id, from the contract | `TestContractIsolation` PASS 1.53s | `api/internal/adapters/in/http/subjects_test.go:899` - `checkProblem(t, key+" with another student's id", r, 404, NotFound)`, over every operation with a path parameter; the new route registers its body at `:858`, and an unregistered one fails by name (`:894`) | PASS |
| C10 | `401 unauthenticated` with no login | `TestContractSecurity` PASS 5.37s | `api/internal/adapters/in/http/accounts_test.go:484` - `unauthenticated := r.code == 401 && r.problem.Code == Unauthenticated`; `:488` errors for any non-public operation that answers otherwise | PASS |
| C11 | no `status`, or outside the enum: `422 validation_failed`, `field: status` | `TestUpdateQuiz/refuses_a_status_it_does_not_implement` PASS | `quizzes_test.go:502` - `checkProblem(t, "body "+body, r, 422, ValidationFailed)` over `{}`, `{"status":"in_progress"}` and `null`; `:503` - `strings.Contains(string(r.body), "\"status\"")`; `:508` - the session is still `in_progress` | PASS |
| C12 | non-uuid id, non-JSON body: `400 malformed_request` | `TestUpdateQuiz/malformed` PASS | `quizzes_test.go:515` and `:518` - two `checkProblem(…, 400, MalformedRequest)` | PASS |
| C13 | the refusals in its own layer, writing nothing | `TestEndQuiz/refuses_a_session_that_is_not_in_progress` PASS 6.49s · `TestEndQuiz/refuses_a_session_of_another_student` PASS 2.71s | `end_test.go:53` - `!errors.Is(err, domain.ErrQuizNotInProgress)`; `:57` - the answered question still there. `:66` - `!errors.Is(err, domain.ErrQuizNotFound)`; `:71` - still `in_progress`; `:74` - both questions kept | PASS |
| C14 | the `NOT EXISTS` removes only this session's unanswered | `TestDeleteUnansweredQuizQuestions` PASS 6.00s | `api/internal/adapters/out/postgres/quiz_end_test.go:72` - `removed != 2`; `:77` - one left; `:80`/`:83` - the answered row and its answer kept; `:86` - the other session's question untouched | PASS |
| C15 | T-09's "⋯" offers "Encerrar sessão" enabled, in the order `docs/wireframes.md` lists | `-t "T-09 offers Encerrar sessão in the menu"` PASS 26ms | `web/src/routes/(app)/sessoes/[quiz_id]/page.test.ts:460` - `toEqual(['Questão com problema','Encerrar sessão'])`; `:464`/`:465` - `disabled` `true` then `false`. The order matches `docs/wireframes.md:655`, which the corrected C15 now cites | PASS |
| C16 | M-05's arrangement, its composition, focus, and no call on open | `-t "M-05 is arranged as the design draws it"` PASS 40ms · `-t "M-05 agrees with how many questions are left"` PASS 22ms | `page.test.ts:476`-`:482` - `arrangement(dialog)` equals title / the sentence / the reminder / `button-secondary Cancelar` / `button-primary Encerrar sessão`; **`:487` - `regions(body)` equals `['heading-h2','body-m','body-m','modal-actions']`; `:489` - `actions.className` `not.toContain('stacked')`; `:490` - `regions(actions)` equals `['button','button']`**; `:483` - `document.activeElement` is Cancelar; `:492` - `requests` still length 1. The second proof repeats the singular sentence at `:501` | PASS |
| C17 | with nothing answered, M-05 says the session is deleted | `-t "M-05 says the session goes away when nothing was answered"` PASS 28ms | `page.test.ts:514` - `toContain('a sessão vai ser apagada')`; `:515` - `not.toContain('ficam no histórico')`; `:517` - `toContain('as 2 questões sem resposta voltam a ser inéditas')`, the plural side of the agreement | PASS |
| C18 | T-09 confirms: one `PATCH`, then T-06 with the notice | `-t "T-09 ends the session and lands on T-06"` PASS 30ms | `page.test.ts:530` - `goto` with `/disciplinas/${subjectId}`; `:533` - path `/api/quizzes/${quizId}`; `:534` - body `{ status: 'completed' }`; `:536` - `notice.text` is `'Sessão encerrada'` | PASS |
| C19 | in flight: disabled, and no second request | `-t "M-05 disables the end while it is in flight"` PASS 22ms | `page.test.ts:547` - `aria-busy` `'true'`; `:548` - `disabled` `true`; `:551` - `requests.filter(PATCH)` still length 1 after a second click | PASS |
| C20 | a failure keeps the modal open and swaps the action to "Tentar de novo" | `-t "M-05 reports an end that failed"` PASS 31ms | `page.test.ts:570` - alert contains `'Não foi possível encerrar'`; `:571` - `dialog.open` true; `:573` - no `goto`; **`:578` - `queryByRole('button', { name: 'Encerrar sessão' })` is `null`; `:579` - `getByRole('button', { name: 'Tentar de novo' })`**; `:580` - `disabled` false; `:582` - a second `PATCH` goes and succeeds | PASS |
| C21 | Cancelar and Esc close without calling | `-t "M-05 closes without ending"` PASS 58ms | `page.test.ts:592` - `dialog.open` false; `:593` and `:600` - `requests.some(PATCH)` is `false` after Cancelar and after Esc | PASS |
| C22 | T-06 shows the block in the `In progress` variant, in the frame's composition and in the frame's place | `-t "T-06 shows the session in progress"` PASS 8ms · `-t "T-06 arranges the session block as the design draws it"` PASS 6ms · `-t "SessionCard draws the session in progress as the design draws it"` PASS 22ms · `-t "SessionCard names the kind of session it is"` PASS 9ms | `web/src/routes/(app)/disciplinas/[subject_id]/page.test.ts:1567` - `block.dataset.status` is `'in_progress'`; `:1568`/`:1569` - the title and the counts line; **`:1575` - the screen's first four regions are `['back','title-row','session-card','practice']`**; `:1584` - `arrangement(block)` equals title / line / `progress` / `button-ghost Encerrar sessão` / `button-primary Retomar [play]`. **`web/src/lib/components/session-card.test.ts:124` - `regions(block)` equals `['text','actions']`; `:126` - `regions(block.querySelector('.text'))` equals `['heading-h3','body-s','progress']`**; `:136`/`:142` - the title in both kinds | PASS |
| C23 | the bar is `answered_count` over `question_count` | `-t "T-06 draws the session bar on what is answered"` PASS 5ms | `page.test.ts:1599` - `bar.max` is `10`; `:1600` - `bar.value` is `4` | PASS |
| C24 | "Retomar" leads to `/sessoes/{quiz_id}` | `-t "T-06 resumes the session"` PASS 6ms | `page.test.ts:1608` - `href` is `/sessoes/${inProgress.id}`; `:1609` - it is the primary | PASS |
| C25 | ending from the block: block gone, notice shown, stays on T-06 | `-t "T-06 ends the session from the block"` PASS 13ms | `page.test.ts:1624` - the region is `null` afterwards; `:1627`/`:1628` - path and `{ status: 'completed' }`; `:1629` - the notice; `:1631` - `goto` not called | PASS |
| C26 | no session, no block; "Nova sessão" still goes to T-07 | `-t "T-06 shows no session block without a session"` PASS 8ms | `page.test.ts:1640` - `queryByRole('region', …)` is `null`; `:1641` - the link is `/disciplinas/${subject.id}/nova-sessao` | PASS |
| C27 | M-04 opens with both ways out enabled, in the frame's stacked composition | `-t "M-04 offers both ways out of the session"` PASS 8ms | `page.test.ts:1654` - `arrangement(dialog)` equals title / line / `button-primary Retomar sessão` / `button-secondary Encerrar e criar outra` / `button-ghost Cancelar`; **`:1664` - `actions.className` `toContain('stacked')`; `:1665` - `regions(actions)` equals `['button','button','button']`** | PASS |
| C28 | "Retomar sessão" leads to `/sessoes/{quiz_id}` | `-t "M-04 resumes the session"` PASS 9ms | `page.test.ts:1676` - `href` is `/sessoes/${inProgress.id}` | PASS |
| C29 | "Encerrar e criar outra" hands over to M-05, then T-07 | `-t "M-04 ends the session and goes on to T-07"` PASS 11ms | `page.test.ts:1689` - the gate's `open` is false; `:1694` - `goto` with `/disciplinas/${subject.id}/nova-sessao`; `:1696` - a `PATCH` went; `:1697` - the notice | PASS |

Level: every claim naming a status code, a route or a response shape (C1, C2, C3, C7, C8,
C9, C10, C11, C12) has a proof that crosses the HTTP boundary, and C2, C3, C7 and C14 read
the database afterwards. C3 now also has a proof below that boundary. No level gap.

## Coverage

Recomputed from the authority over each set, not read back from `checks.md`. The three
rows the fix added, and the three whose authority or membership it touched, are
**recomputed at `2b5c995`**; the rest are marked carried.

| Set (size) | Recomputed from | Member -> proof | Unproven |
| --- | --- | --- | --- |
| composition of the new surfaces (3) - **recomputed at `2b5c995`** | the three frames, re-opened this round | T-06 block, one row of two regions with the bar inside the text side - `session-card.test.ts:124`, `:126` (C22) · M-05, a row that is not `stacked` - `page.test.ts:487`-`:490` (C16) · M-04, `stacked` with three buttons - `page.test.ts:1664`, `:1665` (C27) | - |
| where the session block sits on T-06 (1) - **recomputed at `2b5c995`** | frame `9:334`, which draws it after the title row and above "Praticar" | the screen's first four regions - `page.test.ts:1575` (C22). The markup it reads is `+page.svelte:450`-`:516`, whose direct children are `back`, `title-row`, the two `SessionCard`s and `practice` | - |
| own-layer branches of the end (2) - **recomputed at `2b5c995`** | `api/internal/app/quiz/end.go:38`-`:48` | with at least one answer, complete and remove the unanswered - `end_test.go:120` (C6) · with none, delete the session - `end_test.go:89` (C3) | - |
| `end.go` decision table (4 branches) - **recomputed at `2b5c995`** | `end.go:31`, `:34`, `:42`, `:45`-`:48` | not found - `end_test.go:66` (C13) · not in progress - `:53` (C13), `:168` (C4) · answers -> complete + remove - `:120` (C6), `:212` (C5) · no answers -> delete - `:89` (C3) | - |
| `SessionCard` variant set (4) - **recomputed at `2b5c995`** | the design system's `SessionCard` set, as frame `9:334` instantiates it | `Preparing`, `Failed`, `Exhausted` - `session-card.test.ts:90`, the loop's `regions` assertion · `In progress` - `session-card.test.ts:124` | - |
| M-05 states (5) - **recomputed at `2b5c995`**, the failure state's content changed | the `docs/wireframes.md:714`-`:719` state table plus frame `16:890` | sucesso C16/C18 · nenhuma resposta C17 · encerrando C19 · falha, now with the label the table prescribes, C20 (`page.test.ts:578`/`:579`) · fechada sem agir C21 | - |
| `PATCH /api/quizzes/{quiz_id}` statuses (6) - carried from `22e2a11` | `openapi.yaml:643`-`:676` cross-read against `docs/api-map.md:14` | `204` C1 · `400` C12 · `401` C10 · `404` C9 · `409` C8 · `422` C11 | - |
| one-way doors (2) - carried from `22e2a11` | the plan's `Landing` | door 1 - C1 (`204`, empty body) and C11 (the enum is enforced) · door 2 - C2, C3, C14 | - |
| what ending does to the rows (3) - carried from `22e2a11` | `docs/domain-model.md:220` and `#exclusões:230` | unanswered leave C2, C14 · answered stay with their answers C2, C14 · a session with no answer disappears whole C3 | - |
| `quizzes.status` transitions this item adds (2) - carried from `22e2a11` | the state diagram at `docs/domain-model.md:146`-`:152` | `in_progress -> completed` C1 · `in_progress -> [*]` C3 | - |
| the three doors into ending (3) - carried from `22e2a11` | the plan's `Flow` and `docs/wireframes.md:81`/`:96` | T-09 C18 · T-06 block C25 · M-04 C29 | - |
| destinations after ending (2) - carried from `22e2a11` | `docs/wireframes.md:97`-`:98` | T-06 with "Sessão encerrada" C18, C25 · T-07 when M-04 opened it C29 | - |
| T-06 states this item adds (2) - carried from `22e2a11` | frame `9:334` | with a session C22 · without one C26 | - |
| M-04 states this item changes (1) - carried from `22e2a11` | frame `16:908` | in progress, both ways out enabled and leading somewhere C27, C28, C29 | - |
| states with no frame (2) - carried from `22e2a11` | the plan's `Assumptions`, M-02 as the analogue | encerrando C19 · falha C20 - both enumerate reachable attributes rather than exempting "visual fidelity", and the second now follows M-02's label too | - |
| refusals in the service's own layer (2) - carried from `22e2a11` | `end.go:31`-`:36` | not `in_progress` C13 · another student C13 | - |

**Sweep for sets with no row at all.** The plan's `Surface` has one route and it has its
row. `Relations` is `None - no stored-data shape change`, and the full range confirms no
migration. `Observable`'s rows all resolve to an AC with a check, including the "densidade
e ordenação" row whose "acima de 'Praticar'" was round 1's G2 and now has
`page.test.ts:1575`. One member named in prose with no proof at `22e2a11` - the
`kind === 'retry'` title branch (`session-card.svelte:44`, "· refazer") - **gained one in
this fix**: `session-card.test.ts:136` asserts "Sessão em andamento · refazer". No member
is left unproven.

## Test policy rows

**Re-judged at `2b5c995`** for the two rows round 1 found unmet and for every row
classifying a file the fix touched; the rest carry from `22e2a11` and are marked.

| Row | Files it classifies | Required proof | Expectation met |
| --- | --- | --- | --- |
| Decide, alcançado por uma borda (re-judged) | `api/internal/app/quiz/end.go` | boundary C1, C8, C9, C11 · own layer one case per decision-table row: C13 twice, C4, C5, C6, **C3 for the delete branch (`end_test.go:89`)** | yes |
| Decide, alcançado por uma borda (carried from `22e2a11`) | `api/internal/adapters/in/http/quizzes.go` | boundary, the contract | yes |
| Decide, alcançado por uma borda (carried from `22e2a11`) | `api/internal/adapters/out/postgres/quizzes.go` + `queries/quizzes.sql` | the layer that decides which rows go | yes |
| Decide, na sua própria camada (re-judged) | `web/src/lib/components/end-session-modal.svelte` | one case per state | yes - C16, C17, C19, C20 give the four states a case each, and C20 was rewritten with the state's new label |
| Decide, na sua própria camada (re-judged) | `web/src/lib/components/session-card.svelte` | one case per row of its table | yes - `session-card.test.ts` carries the `In progress` variant at `:108` and `:133`, with the same per-variant `regions` assertion the other three get at `:90` |
| Decide, na sua própria camada (carried from `22e2a11`) | `web/src/lib/components/quiz-in-progress-modal.svelte` | one case per action | yes - C27, C28, C29, and C27 now asserts the stacked composition too |
| Instrumentação, repasses (carried from `22e2a11`) | `api/internal/adapters/out/postgres/quiz_end.go`, `api/internal/app/ports.go` | none of their own | yes - covered by C14 and C4/C5/C6 |

## Swept rows resolving to `existing` or `n/a`

**Carried from `22e2a11`** - the fix touched neither path.

- *observability: existing* - the cited constraint is there: the new `PATCH` is mounted on
  the same `HandlerWithOptions` stack as every other route
  (`api/internal/adapters/in/http/http.go:103`-`:113`), inheriting the `request_id`, the
  span, `authenticate` and `CrossOriginProtection` (`http.go:117`).
- *dependency failure: n/a* - confirmed against `end.go`: the transaction touches only the
  `Quizzes` port; no AI, PDF or object-store call on this path.

## Faults injected

Baseline `git status --porcelain` of the real tree: **empty**, recorded before the first
injection. Every fault was applied in a scratch worktree
(`git worktree add /tmp/verify-019r2/scratch HEAD --detach`), never with `git stash`. The
scratch was removed with `git worktree remove --force`, and the real tree's porcelain after
the last fault is **empty** again - identical to the baseline.

Scoped as the procedure requires: on the surfaces the fix **created**, because an added
assertion has never been made to fail once. Five faults, the cap, covering six proofs.

| Mutation | Location | Narrowest covering proof | Killed |
| --- | --- | --- | --- |
| the bar moved out of `.text`, so the block becomes three regions instead of a row of two - the flat arrangement is unchanged | `web/src/lib/components/session-card.svelte:69` | `-t "SessionCard draws the session in progress as the design draws it"` | yes - `session-card.test.ts:124: expected [ 'text', 'progress', 'actions' ] to deeply equal [ 'text', 'actions' ]`. The pre-fix proof `-t "T-06 arranges the session block as the design draws it"` **passed** under the same mutation, which is what makes this a surface only the new assertion reaches |
| the session block moved below "Praticar" on T-06 | `web/src/routes/(app)/disciplinas/[subject_id]/+page.svelte:505` | `-t "T-06 shows the session in progress"` | yes - `page.test.ts:1575`, the fourth region came back `session-card` instead of `practice` |
| `if !answered` -> `if false && !answered`: a session nobody answered is completed instead of deleted | `api/internal/app/quiz/end.go:42` | `go -C api test ./internal/app/quiz -run 'TestEndQuiz/deletes_a_session_nobody_answered'` | yes - `end_test.go:90: the session nobody answered was kept, want it deleted`, `--- FAIL: TestEndQuiz/deletes_a_session_nobody_answered` |
| the two modals' action composition swapped: M-05's row made `stacked`, M-04's stack made a row | `end-session-modal.svelte:98` and `quiz-in-progress-modal.svelte:55`/`:84` | `-t "M-05 is arranged as the design draws it"` and `-t "M-04 offers both ways out of the session"` | yes, both - `page.test.ts:489: expected 'modal-actions stacked' not to contain 'stacked'` and `page.test.ts:1664: expected 'modal-actions' to contain 'stacked'` |
| the failure label reverted to "Encerrar sessão" | `web/src/lib/components/end-session-modal.svelte:117` | `-t "M-05 reports an end that failed"` | yes - `page.test.ts:578: expected <button …> to be null` |

Six proofs made to fail across five mutations, on five distinct assertion surfaces: the
block's internal composition, the block's place on the screen, the service's delete branch
in its own layer, the two modals' action compositions, and the failure label. The one new
proof not injected against, `-t "M-05 agrees with how many questions are left"`, is a
second covering proof of the very string the M-05 arrangement test asserts verbatim at
`page.test.ts:478` from the same fixture - a proof the fourth fault already made to fail -
so a sixth mutation would have added a run and no information, and the cap is five.

## Gate

All run by me at `2b5c995`.

- `go -C api test ./internal/adapters/in/http -run 'TestUpdateQuiz|TestContractIsolation|TestContractSecurity' -count=1 -v` - exit 0; `TestUpdateQuiz` with its 7 subtests, `TestContractIsolation`, `TestContractSecurity` all `--- PASS`; `ok … 11.287s`
- `go -C api test ./internal/app/quiz -run 'TestEndQuiz|TestEndQuizRaces' -count=1 -v` - exit 0; `TestEndQuiz` with **5** subtests (the new `deletes_a_session_nobody_answered` among them) and `TestEndQuizRaces/same_quiz_twice`, all `--- PASS`; `ok … 15.813s`
- `go -C api test ./internal/adapters/out/postgres -run 'TestDeleteUnansweredQuizQuestions' -count=1 -v` - exit 0; `ok … 7.138s`
- `npm --prefix web test -- --run --reporter=verbose` - 23 files, **226 passed, 0 failed** (223 at `22e2a11`; the fix adds three tests); all 17 named front-end tests printed individually
- `make check-generated` - exit 0, "Generated code is up to date"
- `npm --prefix web run check` - 393 files, 0 errors, 0 warnings
- `npm --prefix web run lint` - exit 0
- `gofmt -l api` - empty · `go -C api vet ./...` - exit 0
- Carried from `22e2a11`, where I could run them in full: `go -C api test ./... -count=1` exit 0 every package; `golangci-lint v2.15.0 run ./...` 0 issues; `@redocly/cli@2.71.0 lint openapi.yaml` valid, 0 problems. The fix changed no Go production code, no `openapi.yaml` and no generated file - its only Go change is one subtest in `end_test.go`, in a package I ran here

## Notes that are not gaps

- **"O bloco da sessão entrou no laço do set"** (`checks.md:27`, repeated in the
  `session-card.svelte` row of `Test policy` at `checks.md:190`) is imprecise: the
  `In progress` case is a **sibling test**
  (`session-card.test.ts:108`), not a fifth entry in the loop at `:50`-`:92`. It makes the
  same `regions(block)` assertion the loop makes, in the same file, so the obligation the
  row prices is met; only the sentence describing where it lives is off.
- **"Agora o singular concorda, e os dois lados têm proof"** (`checks.md:37`) is right
  about the outcome and loose about where: both of
  C16's proofs use `halfAnswered()` and assert the **singular**
  (`page.test.ts:478` and `:501`). The plural is asserted in C17's test at `:517`. Both
  sides of the agreement are proven; the prose names the wrong pair.
- **C11 still does not claim the error `code`.** The handler sends `InvalidFormat`
  (`quizzes.go:34`) and the test asserts only that `status` is named. The plan asks for no
  more. Carried from `22e2a11` as a note about precision, not a gap.
- **The label does not stay swapped during a retry.** `end()` clears `message` before
  awaiting (`end-session-modal.svelte:61`), so while the retry is in flight the button
  reads "Encerrar sessão" with the spinner. AC 15 and AC 16 describe two different states
  and neither decides this intermediate frame, and M-02 behaves the same way
  (`delete-subject-modal.svelte:115`), so it is consistency, not a defect.
- **Delivery obligations from `CLAUDE.md` are met**: `docs/backlog/README.md:29` marks 0019
  `[x]` inside this range, `docs/backlog/0027` gained the two M-05 states and now cites the
  right criterion numbers (`0027-frames-dos-estados-sem-desenho.md:38`), and
  `docs/wireframes.md` needed no correction this time - the code was moved to it, not the
  other way round, because no frame draws the state in question.
