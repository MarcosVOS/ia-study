# Preparar sessão (item 0017) verification

**Verdict**: FAIL
**Profile**: ui
**Diff range**: `cffd335ae3c8cc3bc1f3dad6e306eb52ace19f60..0e4e013` · fix range of this round `db24fd8..0e4e013`
**Round**: 3 - scoped (the last of the three-round bound - this report is the escalation to the user)
**Verifier**: independent sub-agent (author != verifier)

Round 1 ran at `fd25f2b` (11 failing checks), round 2 at `db24fd8` (2 failing checks). This round
is scoped by the fix's diff - `web/src/lib/components/session-card.svelte`,
`web/src/lib/components/session-card.test.ts`, `web/src/lib/testing/arrangement.ts` and
`api/internal/adapters/out/postgres/listener_test.go` - and by the two verdicts that were not
PASS, C61 and C31. **Both are now PASS.** Everything else carries forward and says from where.

**One finding remains, and it is new to this round.** It was not introduced by the fix; my own
rounds 1 and 2 enumerated labels, counts, order, icons and arrangement and did not enumerate
type, and measuring the card this round made it visible. It is stated in full under *Ranked
gaps*.

**Proof runs at `0e4e013`**, batched per target:

- `go -C api test ./... -v -count=1` - exit 0, 26 packages `ok`, 551 `--- PASS`, 0 `--- FAIL`
- `npm --prefix web test -- --run --reporter=verbose` - exit 0, 21 files, 182 tests passed
- `npm --prefix web run lint` - exit 0 · `npm --prefix web run check` - 388 files, 0 errors
- `make check-generated` - "Generated code is up to date."
- `npx --yes @redocly/cli@2.71.0 lint openapi.yaml` - exit 0
- `tests/dev/dev_env_test.sh worker_serves_quiz_preparation_queue` - PASS (Docker stack raised)
- `tests/dev/dev_env_test.sh worker_questions_refuses_without_a_key` - PASS

All **64** named Go proofs and all **31** named front-end proofs were shown to exist and to have
run individually at `0e4e013`. The proof added this round passes:
`--- PASS: TestNotifyQuizPreparation/commit`, `--- PASS: TestNotifyQuizPreparation/rollback`.

## Binding sources

*Step 1 re-ran only where the fix touched the interface, which this round is the `SessionCard`
alone. The eleven frames are carried from the rounds that opened and enumerated them.*

| Source | Opened | Contradiction | Uncovered |
| --- | --- | --- | --- |
| Figma `0:1` `SessionCard` set - all four variants, and node `6:179` (the `Failed` title) re-read at `0e4e013` | yes - verified at `0e4e013` | none of composition or copy: the card is now the row the variants draw, the `Failed` primary carries its rotate icon, and the `Preparing` line is the variant's own | **the title's type. Node `6:179`'s Typography panel reads `Heading/H3 · 17/24`; the code writes `class="heading-h3"`, which `web/src/lib/styles/app.css` never defines - it stops at `.heading-h2` (`:131`). Measured in Chromium: `h2.heading-h3` computes to 24px / 700 / `normal`. No check covers it** |
| Figma `74:1008` T-08 falha na geração | carried from `db24fd8` - re-opened and compared there after the author edited it | none | - |
| Figma `10:588`, `10:638`, `9:334`, `78:1083` | carried from `db24fd8` | none | **the same undefined `.heading-h3` on `9:334`'s "Praticar" (`[subject_id]/+page.svelte:481`)** |
| Figma `10:501`, `75:1041`, `79:1134`, `80:1168`, `31:1333`, `16:908` | carried from `fd25f2b` - opened and enumerated element by element there | none | **the same undefined `.heading-h3` on `10:501`'s two card headings (`nova-sessao/+page.svelte:181` and `:206`), which the frame draws alike and which render at 24px/700 and 16px/400** |

### The composition finding of rounds 1 and 2 is closed, measured rather than argued

I rebuilt the card from the final declarations of `session-card.svelte:128-173` and the real
token values of `app.css` (`--space-1: 4px`, `--space-2: 8px`, `--space-4: 16px`,
`--space-6: 24px`, `--size-control-md: 40px`), held it at the design frame's 880px, and measured
each region against the card's own box in Chromium:

| Variant | text region | actions region | same row? | actions right-aligned? |
| --- | --- | --- | --- | --- |
| `running` | top 25, left 25, w 696 | top 33, left 737, **right 855** | **yes** | yes - against a card edge of 880 less 24 padding and 1 border |
| `failed` | top 25, left 25, w 571 | top 33, left 612, **right 855** | **yes** | yes |
| `exhausted` | top 25, left 25, w 374 | top 45, left 415, **right 855** | **yes** | yes |

Against round 2's measurement of the same three cards - `sameRow: false`, the actions 64px below
the text - this is the composition the set draws: a text block at the left, the actions at the
right end of the same row. The `flex: 1 1 100%` that forced the wrap is gone, and `.text`
(`session-card.svelte:144` - `flex: 1 1 320px`) now takes the space the actions do not.

The residual height - 106px for `running` and `failed`, 130px for `exhausted`, against the set's
92px - is the type finding above, not the layout: re-measuring the `exhausted` card with
`.heading-h3` defined as the variant's 17/24 drops it from 130px to 122px, and the rest is the
title wrapping to two lines inside a 374px text region.

### Is `regions()` enough? - the judgement asked for

`web/src/lib/testing/arrangement.ts:24-29` returns the direct children of an element named by
their own class, with Svelte's scoped class filtered out, and
`web/src/lib/components/session-card.test.ts:75` asserts `['text', 'actions']` for all three
variants. **It closes the part of the gap that a test can close, and I verified that by
injecting the round-2 regression's shape:** flattening one variant's `.text` wrapper makes the
assertion report `['heading-h3', 'body-m', 'actions']` and the check fails (fault 1 below).

It does not assert that the two regions share a *row* - `flex-direction: column` on the card
would still yield `['text', 'actions']`. That property is not reachable from any jsdom test,
because jsdom performs no layout; it is a limit of the stack, not an exemption that skipped
enumerating something. What stands behind it is the region assertion, which catches the shape
the defect actually took twice, plus the browser measurements above. **I record that as a named
limitation of C61's proof, not as an uncovered element**, and the honest way to remove it would
be a browser-driven check, which is a bigger decision than this item.

## Checks

*Seven rows re-judged at `0e4e013` - the two that failed in round 2, and every check whose file
the fix touched. Sixty-nine carried, each marked with the round that verified it; every one of
their proofs re-ran green at `0e4e013` and every named subtest was shown in that run's output.*

### Re-judged - verified at `0e4e013`

| Check | Claim | Proof run | Evidence | Result |
| --- | --- | --- | --- | --- |
| C31 | the three endings each emit `quiz_preparation.updated`, **and a transaction that rolls back emits nothing** | `go -C api test ./internal/app/quiz -run 'TestRun/notifies_each_ending'`, `./internal/app/events -run 'TestNotifyQuizPreparationUpdated'`, `./internal/adapters/out/postgres -run 'TestNotifyQuizPreparation/rollback'` exit 0 | `api/internal/app/quiz/generation_test.go:605` - the payload carries the name and the subject over created/exhausted/failed; `api/internal/app/events/events_test.go:157` - the owner's connection receives the frame and `:174` another student's does not; **`api/internal/adapters/out/postgres/listener_test.go:238` - `a transaction that rolled back delivered %+v` against a real PostgreSQL, with the commit half at `:205` and `:217`**. Both halves of the claim are now located | PASS |
| C44 | T-07's arrangement is `10:501`'s, including the icon of every action | `npm --prefix web test -- -t "T-07 is arranged as the design draws it"` passed | `nova-sessao/page.test.ts:95` - `'a Gestão e Qualidade de Software [chevron-left]'`, the three actions with no icon bracket. `arrangement()` is unchanged by this fix - `regions()` was added beside it | PASS |
| C53 | T-08's arrangement is `10:588` and `10:638`, each with its icons | `-t "T-08 is arranged as the design draws it"` passed | `preparando/page.test.ts:78-84` and `:93-98`, carrying `'progress'`, `[chevron-left]`, `[rotate-ccw]` and `[upload]` | PASS |
| C60 | `running` shows "preparando a sessão" with the shortcut to T-08 | `-t "T-06 shows the preparation under way"` passed | `[subject_id]/page.test.ts:1357`, `:1358`, `:1359`. The count that used to sit in this line now sits on T-08, where `preparando/page.test.ts:63` asserts "Preparando 10 questões"; neither AC 49 nor C60 asks the block for it | PASS |
| C61 | the block uses the `SessionCard` variant of each state, **as the design draws it** | `-t "SessionCard draws each state as the design draws it"` passed | `web/src/lib/components/session-card.test.ts:71` - `arrangement(block)` over the three states, now carrying `'p As questões estão sendo geradas a partir dos seus PDFs.'` (`:41`, the variant's own line) and `'button-primary Tentar de novo [rotate-ccw]'` (`:52`, rendered at `session-card.svelte:89`); `:75` - `regions(block)).toEqual(['text','actions'])` for all three. The composition is the set's, measured above | PASS |
| C66 | M-04's "sendo preparada" variant offers "Acompanhar" and "Cancelar", route never called | `-t "M-04 offers to follow the preparation"` passed | `[subject_id]/page.test.ts:1475-1480`, `:1482` | PASS |
| C67 | M-04's in-progress variant is composed as `16:908` draws it | `-t "M-04 names what is left of the session"` passed | `[subject_id]/page.test.ts:1499-1505`, `:1506` | PASS |

### Carried forward

| Checks | Verified at | Result | Evidence of record |
| --- | --- | --- | --- |
| C22, C23, C25, C43, C45, C46, C47, C48, C49, C50, C51, C52, C54, C55, C56, C57, C58, C59, C62, C63, C64, C65, C68, C69, C70, C71, C72, C73, C74, C76 | `db24fd8` | PASS | the round-2 citations, unchanged at `0e4e013`: `failover_test.go:99`; `generation_test.go:688`; `quizzes_test.go:412`, `:288`, `:296`, `:308`, `:268`, `:313-369`, `:471`; `nova-sessao/page.test.ts:73`-`:226`; `preparando/page.test.ts:66`-`:220`; `[subject_id]/page.test.ts:1381`-`:1521`; `events_test.go:106`, `:118`; `accounts_test.go:483` |
| C1, C3, C4, C6, C7, C8, C9, C39, C40, C41 | `fd25f2b` | PASS | `api/internal/adapters/in/http/quiz_preparations_test.go:134`, `:162`, `:179`, `:210`, `:224`, `:234`, `:265`, `:288`, `:306`, `:320` |
| C2, C5, C10 | `fd25f2b` | PASS | `api/internal/app/quiz/quiz_test.go:143`, `:157`, `:193`, `:209-211` |
| C11, C19, C30 | `fd25f2b` | PASS | `api/migrations/quizzes_test.go:168`, `:190`, `:253`, `:298`, `:303`, `:337` |
| C12 | `fd25f2b` | PASS | `api/internal/adapters/in/http/subjects_test.go:874`, `:830`, `:878` |
| C13, C14, C15, C16, C17, C18, C20, C21, C24, C26, C27, C28, C29 | `fd25f2b` | PASS | `api/internal/app/quiz/generation_test.go:216`, `:264`, `:245`, `:710`, `:639`, `:441`, `:296`, `:321`, `:477`, `:523`, `:552`, `:361`; `api/internal/adapters/out/ai/failover_test.go:88` |
| C32 | `fd25f2b` | PASS | `tests/dev/dev_env_test.sh:1322`, `:1328`, `:1339`; `api/internal/config/config_test.go:171` |
| C33, C34, C36, C38, C75 | `fd25f2b` | PASS | `api/internal/adapters/in/http/subjects_test.go:648`, `:681`, `:617`, `:413`, `:430` |
| C35, C37 | `fd25f2b` | PASS | `api/internal/adapters/out/postgres/quizzes_test.go:83`, `:87-120` |
| C42 | `fd25f2b` | PASS | `scripts/check-generated.sh`; redocly 2.71.0 |

**76 of 76 checks PASS.** The verdict is FAIL on an element the binding sources decide that no
check covers, which is its own row in *What fails the feature*.

## Coverage

*The three rows whose authority the fix touched are recomputed at `0e4e013`. The other
twenty-six are carried from the round that recomputed them, and none of their authorities
changed.*

| Set (size) | Recomputed from | Member -> proof | Unproven |
| --- | --- | --- | --- |
| T-06 session block states (4) | the `SessionCard` set on `0:1` | `running` C60 · `failed` C62 · `exhausted` C63 · absent C65 - **and the card's arrangement, which round 2 left unproven, is now implemented and its region structure asserted at `session-card.test.ts:75`** | - |
| `SessionCard` variants this item uses (3) | the set's four variants | `Preparing` C61 (title, the variant's own meta line, the secondary action) · `Failed` C61 (title, meta, ghost then primary with `[rotate-ccw]`) · `Exhausted` C61 | **the title's type style, `Heading/H3 · 17/24`, in all three** |
| screens compared with a binding frame (6 frames) | the frames themselves | `10:501` C44 · `10:588` C53 · `10:638` C53 · `9:334` C60 and C61 · `31:1333` C69 · `16:908` C67 | **`10:501` and `9:334`: the type of the headings they draw as `Heading/H3`** |
| `GET /api/events` frame names (2) · the hub's dispatch (3) · one-way doors (7) · the result counter's values (3) · the job's attempts · the four routes' `401` · T-07 states (5) · T-08 states (4) | carried from `db24fd8` | unchanged - door 5 is proven end to end: declared at `events.go:22`, carried at `:30`, delivered by C74 and C31, and bound to its transaction by `listener_test.go:238` | - |
| the other 20 rows - route statuses, the two `409` codes, the `422` fields, the refusal reasons, the `requested_count` bound, the preparation states and transitions, the worker's endings, the reuse split, the malformed question rows, the failover paths, the deadlines, the new entities, the `Subject` fields, M-04's variants, the drawn states, the startup assemblies | carried from `fd25f2b` | unchanged | - |

**2 members unproven**, one root cause: the `Heading/H3` the frames fix for six elements has no
rule behind it and no check.

## Test policy rows

*The one row that was unmet at `db24fd8` is re-judged, plus the row classifying the file the fix
touched - they are the same row. The other nine are carried from `db24fd8`, where they were met.*

| Row | Files it classifies | Required proof | Expectation met |
| --- | --- | --- | --- |
| Decides, not reached across a boundary | `web/src/lib/components/session-card.svelte`, 3 states | own layer over all 3 (C61) and through T-06 (C60, C62, C63) | **yes** - re-judged: all three states are asserted for their copy, their action kinds, their order and their icons, and `regions()` now asserts the two regions each variant is composed of, which is what a flat list could not tell apart. The row/column property beneath it is not reachable in jsdom; it is covered by the region assertion and by the browser measurement recorded above |
| the other nine rows - the gate, the generation step, the response validation, the deadline table, the two provider adapters, the postgres quiz queries, the jobs quiz worker, `events.Notify`, the two HTTP handlers | carried from `db24fd8` | unchanged | yes |

**10 of 10 rows met.**

## Faults injected

*Re-injected on the surfaces the fix touched and on the two it created - the region assertion,
the icon recording in the arrangement, and the two halves of the new rollback proof. None of
these had ever been made to fail.*

Real tree `git status --porcelain` before: empty. Scratch worktree `git worktree add
/tmp/qp3-mutant HEAD --detach`, removed with `git worktree remove --force`. Real tree
`git status --porcelain` after: empty - baseline matched.

| Mutation | Location | Narrowest covering proof | Killed |
| --- | --- | --- | --- |
| remove the `.text` wrapper from the `Failed` variant, stacking its children as round 2 had them | `web/src/lib/components/session-card.svelte:70-73` | `npm --prefix web test -- --run session-card` | yes - `session-card.test.ts:75`, expected `['text','actions']`, received `['heading-h3','body-m','actions']` |
| drop the rotate icon from the `Failed` variant's primary | `web/src/lib/components/session-card.svelte:89` | `npm --prefix web test -- --run session-card` | yes - `session-card.test.ts:71`, expected `'button-primary Tentar de novo [rotate-ccw]'`, received `'button-primary Tentar de novo'` |
| commit a transaction whose body returned an error (`tx.Rollback` -> `tx.Commit`) | `api/internal/adapters/out/postgres/unit_of_work.go:80` | `go -C api test ./internal/adapters/out/postgres -run 'TestNotifyQuizPreparation/rollback'` | yes - `listener_test.go:238: a transaction that rolled back delivered {Name:quiz_preparation.updated …}` |
| the notify payload carries the owner's id where the subject's belongs | `api/internal/adapters/out/postgres/db/quizzes.sql.go:329` | `… -run 'TestNotifyQuizPreparation/commit'` | yes - `listener_test.go:218: the event carries the subject … want …` |

**4 injected, 4 killed, 0 survivors** - one per distinct assertion surface; the fix created no
fifth surface to make fail.

## Ranked gaps

1. **`.heading-h3` is referenced on six elements this item ships and is defined nowhere, so the
   design system's `Heading/H3` never reaches the screen.** `web/src/lib/styles/app.css` defines
   `.heading-h1, h1` (`:126`) and `.heading-h2` (`:131`) and stops; `grep -rn "\.heading-h3"` over
   `web/` finds no rule, and `app.css` is the only stylesheet. The class is used at
   `web/src/lib/components/session-card.svelte:56`, `:71`, `:95`,
   `web/src/routes/(app)/disciplinas/[subject_id]/+page.svelte:481`,
   `web/src/routes/(app)/disciplinas/[subject_id]/nova-sessao/+page.svelte:181` and `:206` -
   **every one of them introduced by this feature** (`git grep heading-h3 cffd335 -- web/src`
   finds nothing).

   What the design decides: node `6:179`, the `SessionCard` `Failed` title, carries the published
   text style `Heading/H3 · 17/24`, and frame `10:501` draws "De quais PDFs?" and "Quantas
   questões?" as one and the same style (both 24px tall in the frame's metadata).

   What ships, measured in Chromium with the real `app.css`: `h2.heading-h3` computes to
   **24px / 700 / `normal`** and `legend.heading-h3` to **16px / 400 / `normal`**. So the
   `SessionCard`'s three titles and T-06's "Praticar" render at 24px where the frames draw 17px -
   the same size as `.heading-h2`, one step below the screen's own `h1` - and on T-07 the two
   headings the frame draws alike render at 24px bold and 16px regular. It is also why the card
   still measures 106-130px against the set's 92px once the row is correct.

   No check covers it: C44 and C61 compare kind, text, icons and regions, `tokens.test.ts`
   asserts that screens style themselves through tokens rather than that the classes they name
   exist, and `npm run check` and `eslint` cannot see an unmatched class name.

   **This is new to round 3 and was not introduced by the fix.** Rounds 1 and 2 enumerated
   labels, counts, order, icons and arrangement and did not enumerate type; measuring the card
   this round is what made the computed values visible. The remedy is small - one rule in
   `app.css` for `Heading/H3 · 17/24`, and a check that the classes a screen names resolve - but
   it is an element the binding sources decide that nothing covers, which fails the feature.

Everything else from rounds 1 and 2 is closed. The hub carries both event names and the frame
reaches an open tab, bound to its transaction; the four phantom proofs exist and assert their
claims; T-08 draws the bar and no "Fechar"; every icon the frames fix is rendered and asserted;
"Nova sessão" is secondary with the plus; C22/C23 name what their proofs assert; the `exhausted`
counter value is asserted; C54 is event-driven; the session block is the row the variants draw,
with its two regions asserted; the `Failed` primary carries its rotate icon; the `Preparing` line
is the variant's own; and C31's rollback half is proven against a real PostgreSQL.

## Escalation

This is round 3 of the three-round bound, so the finding above goes to the user rather than to a
fourth round. Three things are worth having in front of that decision:

- **It is one rule and one check**, not a redesign: `Heading/H3 · 17/24` in `app.css`, and
  something that fails when a screen names a class the system does not define.
- **Nothing is wrong behaviourally.** Every acceptance criterion of the plan is proven, all 76
  checks pass with located evidence, all four mutants were killed, and the one composition defect
  that survived two rounds is closed and measured.
- **The same gap reaches two screens outside this item's blast radius if it is left**: any later
  item that writes `heading-h3` inherits it, and items 0019 to 0023 all extend T-06 and T-08.

## Gate

`python3 .claude/skills/tlc-spec-lean/scripts/validate_verification.py quiz-preparation` -
exit 1 (the verdict is FAIL, which is the row the gate reads).
