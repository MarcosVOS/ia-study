# Retomar e encerrar sessão (0019) verification

**Verdict**: FAIL
**Profile**: ui
**Diff range**: `0170564..22e2a11`
**Round**: 1 - full
**Verifier**: independent sub-agent (author != verifier)

All 29 checks are proven at `HEAD` with a located `file:line`; every named test was shown
to exist and to have run individually; every gate is green, including the full Go suite
(`go -C api test ./...`, exit 0 - the flake the author reported in `internal/app/quiz` did
**not** reproduce here, so nothing in the new code is implicated); 5 faults injected, 5
killed.

The feature fails on what is **not** checked, not on what is. The code this item wrote is
faithful to the frames I opened. The checks are not: not one of them asserts the *region
composition* of the three surfaces this item draws, although the repo built a helper for
exactly that and uses it on every sibling state. Two decision-table rows - one in Go, one
in Svelte - have no case where the `Test policy` section says a case must be.

Paths are relative to the worktree root
`/Users/marck/Developer/projects/IA_STUDY_/.claude/worktrees/feature+quiz-preparation`.

## Ranked gaps

| # | Gap | Check | Where |
| --- | --- | --- | --- |
| G1 | **Composition is unasserted on all three new surfaces.** `arrangement()` is a flat list in document order and, by its own doc comment, "cannot tell one row of two regions from the same elements stacked; a frame decides that, and this is what asserts it" (`regions()`). C22, C16 and C27 use `arrangement()` alone. Frame `9:334`/`9:388` draws the session block as one row of two regions - the title, the counts line and the bar on the left, the two actions pushed right - and `session-card.test.ts:75` asserts precisely that (`['text','actions']`) for `Preparing`, `Failed` and `Exhausted`. The variant this item added was never added to that loop. Likewise `16:890` draws M-05's actions as one right-aligned row and `16:908` draws M-04's as a stacked full-width column; the code is right (`modal-actions` vs `modal-actions stacked`) and nothing asserts which is which | C22, C16, C27 | `web/src/lib/testing/arrangement.ts:21`, `web/src/lib/components/session-card.test.ts:35`, `web/src/routes/(app)/disciplinas/[subject_id]/page.test.ts:1578`, `web/src/routes/(app)/sessoes/[quiz_id]/page.test.ts:476` |
| G2 | **Where the session block sits on T-06 is unasserted.** Frame `9:334` draws it above "Praticar", and the plan's `Observable` makes that a decision ("densidade e ordenação - AC 18 - um bloco por sessão, acima de 'Praticar', como a frame desenha"). C22 looks only inside the block; C26 only asserts its absence. The screen already has the precedent for the assertion at `page.test.ts:567` (`.documents` children in frame order) | C22 | `web/src/routes/(app)/disciplinas/[subject_id]/+page.svelte:505` - no check |
| G3 | **`Test policy` row unmet (Go).** The row "Decide, alcançado por uma borda" demands "um caso afirmado por linha da tabela de decisão na própria camada". `end.go` has four branch points; the one that matters most - no answer at all, so the whole session is deleted (door 2) - has **no** case in `end_test.go`. All four subtests answer at least one question first. It is proven only at the HTTP boundary (C3) | C3 / policy | `api/internal/app/quiz/end.go:42`, `api/internal/app/quiz/end_test.go:40` |
| G4 | **`Test policy` row unmet (Svelte).** The row for `session-card.svelte` reads "ganha a variante `In progress`, que é uma quinta linha da tabela que ele já decide -> decide, na sua própria camada (C22)". `session-card.test.ts` - the file where the other rows' cases live - was not touched by this diff; C22's two proofs run at the page. Same root as G1's first instance | C22 / policy | `web/src/lib/components/session-card.test.ts:32` |

None of these is a defect in the shipped behaviour. All four are checks that do not reach
something a binding source decides, which is the failure this step exists to catch.

## Binding sources

| Source | Opened | Contradiction | Uncovered |
| --- | --- | --- | --- |
| `docs/api-map.md#sessão-de-questões` | yes - read at `docs/api-map.md:71` plus the `## Convenções` block at `:12`-`:14` and the code table at `:143`-`:163` | none. The row gives `204` (also for the deleted session) and `409 quiz_not_in_progress`; the conventions add `401`, `404`, `400 malformed_request` and `422 validation_failed` to every route with ids and a body, which is exactly the plan's `Surface` and the contract. The post-approval correction of AC 9 is **right**: an enum violation is not "tipo diferente do contrato" (`:163`), and `validation_failed` is "Todas com corpo" (`:160`), so `422` with a field error is the convention and `400` is left to the non-uuid id and the non-JSON body | - |
| `docs/domain-model.md#conceitos-derivados` | yes - `:206`-`:220` | none. "Encerrar uma sessão retira dela as questões sem resposta (RF-32). Por isso elas voltam sozinhas a ser inéditas" is door 2 and AC 5 verbatim; "Questão inédita" = no answer, no report, outside any session in progress, which is what C6 asserts through `UnseenQuestions` | - |
| `docs/domain-model.md#exclusões` | yes - `:222`-`:232` | none. "Sessão (encerrar sem resposta, US-17) → apaga Questões da sessão → As questões voltam a ser inéditas" is AC 3 / C3. The `### Sessão` state diagram at `:146`-`:152` names both of this item's transitions and nothing else | - |
| Figma `9:334` with instance `9:388` (T-06, "Telas") | yes - opened in Chrome (MCP figma tools are rate-limited to zero on this account), screenshot + zoom | none. The frame draws "Sessão em andamento · nova", "4 de 10 respondidas, faltam 6", a short bar under that line and, at the right, "Encerrar sessão" as a bare action then "Retomar" primary with a play glyph, on the accent surface, above "Praticar" - which is what C22/C23/C24 claim and what the code renders | **yes** - the two-region row and the bar's place inside the text region (G1); the block's position above "Praticar" (G2) |
| Figma `10:709` (T-09, "Telas") | yes - same route | none, but the attribution overclaims: `10:709` draws the "⋯" closed, at the end of the subject line. It draws **no** open menu, so it does not decide the two entries or their order; `docs/wireframes.md:652` does ("Questão com problema" (M-06) e "Encerrar sessão" (M-05)), and C15 matches it | - |
| Figma `16:890` (M-05, "Modais") | yes - same route | none. Title "Encerrar a sessão?", the two paragraphs, and "Cancelar" then "Encerrar sessão" in one right-aligned row. C16's asserted strings are the frame's, word for word | **yes** - that the actions are one row and not a column (G1) |
| Figma `16:908` (M-04, "Modais") | yes - same route | none. "Já existe uma sessão em andamento", "Faltam 6 de 10 questões. Retome ou encerre antes de criar outra.", then three full-width stacked actions: "Retomar sessão" primary, "Encerrar e criar outra" secondary, "Cancelar" as a link. C27's list matches | **yes** - that the actions are stacked and not a row (G1) |
| `docs/wireframes.md` (not marked binding) | yes | the M-05 state table at `:718` still prescribes "Tentar de novo" for the failure, while AC 16, C20 and the code keep "Encerrar sessão" (reasoned at `end-session-modal.svelte:15`). The approved plan decides it and the wireframe is not binding, so this is a stale line, not a contradiction - but it was not corrected in the same change | - |

**Enumeration, per surface** (what the design decides that a selector can reach):

- *T-06 session block* (`9:334`/`9:388`): present - title with the kind after a dot (C22),
  counts line (C22), progress bar with its ratio (C23), "Encerrar sessão" ghost (C22, C25),
  "Retomar" primary with the play glyph (C22, C24); order - C22; count - two actions, C22;
  variant - `data-status="in_progress"`, C22; absent when there is no session - C26.
  **Not reached: the two regions and what sits inside which (G1), and the block's place
  among the screen's own regions (G2).**
- *T-09 menu*: present - two entries, their order, "Encerrar sessão" enabled and "Questão
  com problema" still disabled (C15). The "⋯" button itself is item 0018's.
- *M-05* (`16:890`): title, both paragraph variants, the reminder line, two actions with
  their kinds and order, initial focus (C16, C17, C21). Spacing, colour and type weight are
  out of reach and named against this modal; the two states with no frame (`encerrando`,
  `falha ao encerrar`) enumerate what a selector *can* reach - `disabled` + `aria-busy` +
  no second request (C19), the alert's text + the action still enabled + the dialog still
  open + the retry succeeding (C20) - so the no-frame exemption is enumerated, not blanket.
  **Not reached: row vs column (G1).**
- *M-04* (`16:908`): title, line, three actions with kinds and order, both destinations
  (C27, C28, C29). **Not reached: stacked vs row (G1).**

## Checks

Every proof below was run by me at `22e2a11`. Go: three package invocations
(`-run 'TestUpdateQuiz|TestContractIsolation|TestContractSecurity'`,
`-run 'TestEndQuiz|TestEndQuizRaces'`, `-run 'TestDeleteUnansweredQuizQuestions'`, all
`-count=1 -v`), each named test and subtest shown individually as `--- PASS`. Web: one
`npm --prefix web test -- --run --reporter=verbose`, all 15 named tests printed
individually.

| Check | Claim | Proof run | Evidence | Result |
| --- | --- | --- | --- | --- |
| C1 | `204`, then `completed` + `completed_at` | `TestUpdateQuiz/ends_a_session_with_answers` PASS 0.15s | `api/internal/adapters/in/http/quizzes_test.go:416` - `t.Fatalf("status %d body %s, want 204"…)`; `:421` - `SELECT count(*) … status = 'completed' AND completed_at IS NOT NULL` must be `1`; `:418` asserts the body is empty | PASS |
| C2 | unanswered leave, answered stay with their answers | `TestUpdateQuiz/removes_the_questions_with_no_answer` PASS 0.08s | `quizzes_test.go:436` - `count(*) FROM quiz_questions WHERE quiz_id = $1` must be `4`; `:440` - each kept question still has `1` row in `answers`; `:445` - each of the six is gone | PASS |
| C3 | no answers at all: the session is deleted, `204` | `TestUpdateQuiz/deletes_a_session_with_no_answers` PASS 0.03s | `quizzes_test.go:455` - `want 204`; `:457` - `count(*) FROM quizzes WHERE id = $1` must be `0`; `:460` - its `quiz_questions` gone too | PASS |
| C4 | the row is locked before anything is read | `TestEndQuiz/locks_the_quiz_before_reading` PASS 1.79s | `api/internal/app/quiz/end_test.go:133` - while another tx holds the row, `count(*) FROM quiz_questions` is still `2`; `:145` - once released, `!errors.Is(err, domain.ErrQuizNotInProgress)` fails, i.e. the end reads what the holder wrote | PASS |
| C5 | two simultaneous ends: one accepts, one is refused | `TestEndQuizRaces/same_quiz_twice` PASS 1.93s | `end_test.go:186` - `if accepted != 1 \|\| refused != 1`; `:189` - one question left | PASS |
| C6 | the unanswered become unseen again, the answered do not | `TestEndQuiz/unanswered_questions_become_unseen_again` PASS 1.48s | `end_test.go:86` - none unseen while it runs; `:97` - `len(ids) != 2` after; `:106` - the answered id must not be among them | PASS |
| C7 | the subject takes a new preparation afterwards | `TestUpdateQuiz/frees_the_subject_for_a_new_session` PASS 0.08s | `quizzes_test.go:474` - `checkProblem(…, 409, QuizInProgress)` before; `:482` - `202` after | PASS |
| C8 | `409 quiz_not_in_progress` | `TestUpdateQuiz/quiz_not_in_progress` PASS 0.05s | `quizzes_test.go:492` - `checkProblem(t, "a session already completed", …, 409, QuizNotInProgress)` | PASS |
| C9 | `404 not_found` for another student's id, from the contract | `TestContractIsolation` PASS 2.16s | `api/internal/adapters/in/http/subjects_test.go:899` - `checkProblem(t, key+" with another student's id", r, 404, NotFound)`, run over every operation with a path parameter; the new route registers its body at `:858` (`"PATCH /quizzes/{quiz_id}": quizUpdateBody("completed")`), and an unregistered one fails the test by name (`:894`) | PASS |
| C10 | `401 unauthenticated` with no login | `TestContractSecurity` PASS 2.20s | `api/internal/adapters/in/http/accounts_test.go:484` - `unauthenticated := r.code == 401 && r.problem.Code == Unauthenticated`; `:488` errors for any non-public operation that answers otherwise, over the whole contract | PASS |
| C11 | no `status`, or outside the enum: `422 validation_failed`, `field: status` | `TestUpdateQuiz/refuses_a_status_it_does_not_implement` PASS 0.07s | `quizzes_test.go:502` - `checkProblem(t, "body "+body, r, 422, ValidationFailed)` over `{}`, `{"status":"in_progress"}` and `null`; `:503` - `strings.Contains(string(r.body), "\"status\"")`; `:508` - the session is still `in_progress` | PASS |
| C12 | non-uuid id, non-JSON body: `400 malformed_request` | `TestUpdateQuiz/malformed` PASS 0.06s | `quizzes_test.go:515` and `:518` - two `checkProblem(…, 400, MalformedRequest)` | PASS |
| C13 | the refusals in its own layer, writing nothing | `TestEndQuiz/refuses_a_session_that_is_not_in_progress` PASS 1.93s · `TestEndQuiz/refuses_a_session_of_another_student` PASS 1.48s | `end_test.go:53` - `!errors.Is(err, domain.ErrQuizNotInProgress)`; `:57` - the answered question still there. `:66` - `!errors.Is(err, domain.ErrQuizNotFound)`; `:71` - still `in_progress`; `:74` - both questions kept | PASS |
| C14 | the `NOT EXISTS` removes only this session's unanswered | `TestDeleteUnansweredQuizQuestions` PASS 1.83s | `api/internal/adapters/out/postgres/quiz_end_test.go:72` - `removed != 2`; `:77` - one left; `:80`/`:83` - the answered row and its answer kept; `:86` - the other session's question untouched | PASS |
| C15 | T-09's "⋯" offers "Encerrar sessão" enabled | `-t "T-09 offers Encerrar sessão in the menu"` PASS 28ms | `web/src/routes/(app)/sessoes/[quiz_id]/page.test.ts:460` - `toEqual(['Questão com problema','Encerrar sessão'])`; `:464`/`:465` - `disabled` `true` then `false` | PASS |
| C16 | M-05's arrangement, focus, and no call on open | `-t "M-05 is arranged as the design draws it"` PASS 36ms | `page.test.ts:476` - `arrangement(dialog)` equals the five lines, title / both paragraphs / `button-secondary Cancelar` / `button-primary Encerrar sessão`; `:483` - `document.activeElement` is Cancelar; `:485` - `requests` still length 1 | PASS |
| C17 | with nothing answered, M-05 says the session is deleted | `-t "M-05 says the session goes away when nothing was answered"` PASS 49ms | `page.test.ts:496` - `toContain('a sessão vai ser apagada')`; `:497` - `not.toContain('ficam no histórico')` | PASS |
| C18 | T-09 confirms: one `PATCH`, then T-06 with the notice | `-t "T-09 ends the session and lands on T-06"` PASS 23ms | `page.test.ts:510` - `goto` called with `/disciplinas/${subjectId}`; `:513` - path `/api/quizzes/${quizId}`; `:514` - body `{ status: 'completed' }`; `:516` - `notice.text` is `'Sessão encerrada'` | PASS |
| C19 | in flight: disabled, and no second request | `-t "M-05 disables the end while it is in flight"` PASS 93ms | `page.test.ts:527` - `aria-busy` `'true'`; `:528` - `disabled` `true`; `:531` - `requests.filter(PATCH)` still length 1 after a second click | PASS |
| C20 | a failure keeps the modal open and the action usable | `-t "M-05 reports an end that failed"` PASS 43ms | `page.test.ts:550` - alert contains `'Não foi possível encerrar'`; `:551` - `dialog.open` true; `:553` - no `goto`; `:558` - `disabled` false; `:560` - a second `PATCH` goes and succeeds | PASS |
| C21 | Cancelar and Esc close without calling | `-t "M-05 closes without ending"` PASS 52ms | `page.test.ts:570` - `dialog.open` false; `:571` and `:578` - `requests.some(PATCH)` is `false` after Cancelar and after Esc | PASS |
| C22 | T-06 shows the block in the `In progress` variant | `-t "T-06 shows the session in progress"` PASS 5ms · `-t "T-06 arranges the session block as the design draws it"` PASS 5ms | `web/src/routes/(app)/disciplinas/[subject_id]/page.test.ts:1567` - `block.dataset.status` is `'in_progress'`; `:1568`/`:1569` - the title and the counts line; `:1578` - `arrangement(block)` equals title / line / `progress` / `button-ghost Encerrar sessão` / `button-primary Retomar [play]` | PASS (see G1, G2) |
| C23 | the bar is `answered_count` over `question_count` | `-t "T-06 draws the session bar on what is answered"` PASS 4ms | `page.test.ts:1593` - `bar.max` is `10`; `:1594` - `bar.value` is `4` | PASS |
| C24 | "Retomar" leads to `/sessoes/{quiz_id}` | `-t "T-06 resumes the session"` PASS 6ms | `page.test.ts:1602` - `href` is `/sessoes/${inProgress.id}`; `:1603` - it is the primary | PASS |
| C25 | ending from the block: block gone, notice shown, stays on T-06 | `-t "T-06 ends the session from the block"` PASS 13ms | `page.test.ts:1617` - the region is `null` afterwards; `:1621`/`:1622` - path and `{ status: 'completed' }`; `:1623` - the notice; `:1625` - `goto` not called | PASS |
| C26 | no session, no block; "Nova sessão" still goes to T-07 | `-t "T-06 shows no session block without a session"` PASS 8ms | `page.test.ts:1634` - `queryByRole('region', …)` is `null`; `:1635` - the link is `/disciplinas/${subject.id}/nova-sessao` | PASS |
| C27 | M-04 opens with both ways out enabled | `-t "M-04 offers both ways out of the session"` PASS 8ms | `page.test.ts:1648` - `arrangement(dialog)` equals title / line / `button-primary Retomar sessão` / `button-secondary Encerrar e criar outra` / `button-ghost Cancelar` (a disabled button would not be reachable as a link/enabled button in C28/C29) | PASS (see G1) |
| C28 | "Retomar sessão" leads to `/sessoes/{quiz_id}` | `-t "M-04 resumes the session"` PASS 8ms | `page.test.ts:1665` - `href` is `/sessoes/${inProgress.id}` | PASS |
| C29 | "Encerrar e criar outra" hands over to M-05, then T-07 | `-t "M-04 ends the session and goes on to T-07"` PASS 12ms | `page.test.ts:1678` - the gate's `open` is false; `:1683` - `goto` with `/disciplinas/${subject.id}/nova-sessao`; `:1685` - a `PATCH` went; `:1686` - the notice | PASS |

Level: every claim naming a status code, a route or a response shape (C1, C2, C3, C7, C8,
C9, C10, C11, C12) has a proof that crosses the HTTP boundary, and C2, C3, C7 and C14 read
the database afterwards. No level gap.

## Coverage

Recomputed from the authority over each set, not read back from `checks.md`.

| Set (size) | Recomputed from | Member -> proof | Unproven |
| --- | --- | --- | --- |
| `PATCH /api/quizzes/{quiz_id}` statuses (6) | `openapi.yaml:643`-`:676` (the declared responses) cross-read against `docs/api-map.md:14` conventions | `204` C1 · `400` C12 · `401` C10 · `404` C9 · `409` C8 · `422` C11 | - |
| one-way doors (2) | the plan's `Landing` | door 1 - `QuizUpdate` with `required:[status]`, `enum:[completed]`, `204` with no body: contract at `openapi.yaml:907`-`:917`, asserted by C1 (`204`, empty body) and C11 (the enum is enforced) · door 2 - C2, C3, C14 | - |
| what ending does to the rows (3) | `docs/domain-model.md:220` and `#exclusões:230` | unanswered leave C2, C14 · answered stay with their answers C2, C14 · a session with no answer disappears whole C3 | - |
| `quizzes.status` transitions this item adds (2) | the state diagram at `docs/domain-model.md:146`-`:152` | `in_progress -> completed` (ended with at least one answer) C1 · `in_progress -> [*]` (ended with none) C3. The diagram's other four transitions belong to RF-30 and to item 0021 and are untouched by this diff | - |
| the three doors into ending (3) | the plan's `Flow` and `docs/wireframes.md:81`/`:96` | T-09 C18 · T-06 block C25 · M-04 C29 | - |
| destinations after ending (2) | `docs/wireframes.md:97`-`:98` | T-06 with "Sessão encerrada" C18, C25 · T-07 when M-04 opened it C29 | - |
| M-05 states (5) | the `docs/wireframes.md:714`-`:719` state table plus the frame | sucesso C16/C18 · nenhuma resposta C17 · encerrando C19 · falha C20 · fechada sem agir C21 | - |
| T-06 states this item adds (2) | frame `9:334` | with a session C22 · without one C26 | - |
| M-04 states this item changes (1) | frame `16:908` | in progress, both ways out enabled and leading somewhere C27, C28, C29 | - |
| screens compared with a binding frame (4) | the four frames, opened | `9:334`/`9:388` C22 · `10:709` C15 · `16:890` C16 · `16:908` C27 | **yes** - each comparison is flat order only; the region composition the frames decide has no proof (G1), and the block's place on T-06 has none (G2) |
| states with no frame (2) | the plan's `Assumptions`, M-02 as the analogue | encerrando C19 · falha C20 - both enumerate reachable attributes rather than exempting "visual fidelity" | - |
| refusals in the service's own layer (2) | `end.go:30`-`:36` | not `in_progress` C13 · another student C13 | - |
| `end.go` decision table (4 branches) | `api/internal/app/quiz/end.go:30`, `:33`, `:42`, `:45`-`:48` | not found C13 · not in progress C13, C4 · answers -> complete + remove C6, C5 · **no answers -> delete the session: no case in `end_test.go`**, only C3 at the boundary | **yes** - the delete-whole-session branch has no own-layer proof (G3) |
| `SessionCard` variant set (4) | the design system's `SessionCard` set, as frame `9:334` instantiates it | `Preparing`, `Failed`, `Exhausted` - `session-card.test.ts:32` · **`In progress` - no case in that file**, only the page tests C22/C23 | **yes** - the new variant has no own-layer case (G4) |

Sweep for sets with no row at all: the plan's `Surface` has one route and it has its row;
`Relations` is `None - no stored-data shape change`, and the diff confirms no migration;
`Observable`'s rows all resolve to an AC that has a check, except the "densidade e
ordenação" row, whose "acima de 'Praticar'" is G2. One member named in prose with no proof
anywhere: the `kind === 'retry'` title branch (`session-card.svelte:44`, "· refazer") -
unreachable until item 0023 creates retry sessions, so it is recorded as a note, not a gap.

## Test policy rows

| Row | Files it classifies | Required proof | Expectation met |
| --- | --- | --- | --- |
| Decide, alcançado por uma borda | `api/internal/app/quiz/end.go` | boundary C1, C8, C9, C11 · own layer C13, C4, C5, C6 | **no** - the `!answered -> DeleteQuiz` row of the decision table (`end.go:42`) has no case in `end_test.go`; every subtest answers first (G3) |
| Decide, alcançado por uma borda | `api/internal/adapters/in/http/quizzes.go` | boundary, the contract | yes - `204` C1, `409` C8, `404` C9, `422` C11, plus `400` C12 and `401` C10 from the contract-wide tests |
| Decide, alcançado por uma borda | `api/internal/adapters/out/postgres/quizzes.go` + `queries/quizzes.sql` | the layer that decides which rows go | yes - C14 asserts the kept, the removed, the answer and the other session |
| Decide, na sua própria camada | `web/src/lib/components/end-session-modal.svelte` | one case per state | yes - C16, C17, C19, C20 give the four states a case each (they live in the screen's test file rather than a component file; the repo does both, cf. `delete-subject-modal.test.ts` vs M-04's cases) |
| Decide, na sua própria camada | `web/src/lib/components/session-card.svelte` | one case per row of its table | **no** - `session-card.test.ts` was not extended with the `In progress` row, so the new variant never meets the per-variant composition assertion the other three get at `:75` (G4) |
| Decide, na sua própria camada | `web/src/lib/components/quiz-in-progress-modal.svelte` | one case per action | yes - C27 (both enabled, in order), C28 (destination), C29 (hand-over to M-05 and on to T-07) |
| Instrumentação, repasses | `api/internal/adapters/out/postgres/quiz_end.go`, `api/internal/app/ports.go` | none of their own | yes - covered by C14 and C4/C5/C6 |

## Swept rows resolving to `existing` or `n/a`

- *observability: existing* - the cited constraint is there: the new `PATCH` is mounted on
  the same `HandlerWithOptions` stack as every other route
  (`api/internal/adapters/in/http/http.go:103`-`:113`), so it inherits the `request_id` and
  the span, and the same `authenticate` middleware; it also inherits
  `CrossOriginProtection`, which refuses a cross-origin `PATCH` (`http.go:117`).
- *dependency failure: n/a* - confirmed against `end.go`: the transaction touches only the
  `Quizzes` port; no AI, PDF or object-store call on this path.

## Faults injected

Baseline `git status --porcelain` of the real tree: **empty**, recorded before the first
injection. Every fault was applied in a scratch worktree
(`git worktree add /tmp/verify-019/scratch HEAD --detach`), never with `git stash`. The
scratch was removed with `git worktree remove --force`, and the real tree's porcelain after
the last fault is **empty** again - identical to the baseline.

| Mutation | Location | Narrowest covering proof | Killed |
| --- | --- | --- | --- |
| `if !answered` -> `if false && !answered`: a session nobody answered is completed instead of deleted | `api/internal/app/quiz/end.go:42` | `TestUpdateQuiz/deletes_a_session_with_no_answers` | yes - `quizzes_test.go:458: the session nobody answered was kept, want it deleted (RF-32)` |
| the `NOT EXISTS` filter replaced by `AND TRUE`: every question leaves the session | `api/internal/adapters/out/postgres/db/quizzes.sql.go:246` | `TestDeleteUnansweredQuizQuestions` | yes - 4 assertions failed, incl. `questions removed: 3, want the 2 with no answer` and `the answer of the question that stayed was lost` |
| the enum guard dropped (`!req.Body.Status.Valid()` removed) | `api/internal/adapters/in/http/quizzes.go:33` | `TestUpdateQuiz/refuses_a_status_it_does_not_implement` | yes - `body {}: status 204 … want 422`, plus `409` for `in_progress` and `null`, plus `a refused end left the session out of in_progress` |
| `FOR UPDATE OF z` removed from `LockQuiz`: the status is read without the lock | `api/internal/adapters/out/postgres/db/quizzes.sql.go:391` | `TestEndQuiz/locks_the_quiz_before_reading` | yes - `end_test.go:146: end: <nil>, want ErrQuizNotInProgress` |
| the bar drawn on `remaining_count` instead of `answered_count` | `web/src/lib/components/session-card.svelte:69` | `-t "T-06 draws the session bar on what is answered"` | yes - `page.test.ts:1594 expected 6 to be 4` |

Five distinct assertion surfaces (the service's decision table, the SQL that removes rows,
the HTTP boundary's validation, the lock, and a component value), capped at five as the
procedure requires.

## Gate

- `go -C api test ./internal/adapters/in/http -run 'TestUpdateQuiz|TestContractIsolation|TestContractSecurity' -count=1 -v` - exit 0; `TestUpdateQuiz` and its 7 subtests, `TestContractIsolation`, `TestContractSecurity` all `--- PASS`
- `go -C api test ./internal/app/quiz -run 'TestEndQuiz|TestEndQuizRaces' -count=1 -v` - exit 0; 4 + 1 subtests all `--- PASS`
- `go -C api test ./internal/adapters/out/postgres -run 'TestDeleteUnansweredQuizQuestions' -count=1 -v` - exit 0
- `go -C api test ./... -count=1` - **exit 0, every package `ok`**, `internal/app/quiz` included (87.8s) and `internal/adapters/in/http` (213.7s). The container-harness flake the author reported did not reproduce in this round
- `npm --prefix web test -- --run --reporter=verbose` - 23 files, **223 passed, 0 failed**; all 15 named front-end tests printed individually
- `make check-generated` - exit 0, "Generated code is up to date"
- `npm --prefix web run check` - 393 files, 0 errors, 0 warnings
- `npm --prefix web run lint` - exit 0
- `gofmt -l api` - empty · `go -C api vet ./...` - exit 0
- `go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.15.0 run ./...` - 0 issues
- `npx --yes @redocly/cli@2.71.0 lint openapi.yaml` - valid, 0 problems

## Notes that are not gaps

- **C15 attributes to a frame what the frame does not draw.** `10:709` draws the "⋯"
  closed; the two entries and their order come from `docs/wireframes.md:652`. The content
  C15 asserts is right; the citation is not.
- **`docs/wireframes.md:718` still says "Tentar de novo"** for M-05's failure, while AC 16,
  C20 and `end-session-modal.svelte:15` keep "Encerrar sessão" and give a reason. The plan
  decides it and the wireframe is not binding, but the line is now stale.
- **Broken agreement in a reachable sentence.** `end-session-modal.svelte:42` builds
  "1 questão" and both branches then write "voltam": with exactly one unanswered question
  M-05 reads "as 1 questão sem resposta voltam a ser inéditas". C16 freezes that template
  (`page.test.ts:478`), so the check agrees with the defect. The frames draw only the plural
  case, so no binding source is contradicted - it is a precision gap in the checks.
- **C11 does not claim the error `code`.** The handler sends `InvalidFormat`
  (`quizzes.go:34`) and the test asserts only that `status` is named. The plan asks for no
  more, so this is a note about how precisely the check was written.
- **`docs/backlog/0027` cites "os critérios 14 e 15"** where the plan, after AC 10 was
  inserted, numbers the two frameless M-05 states 15 and 16.
- **Delivery obligations from `CLAUDE.md` are met**: `docs/backlog/README.md:29` marks 0019
  `[x]` in this same range, and `docs/backlog/0027` gained the two M-05 states.
