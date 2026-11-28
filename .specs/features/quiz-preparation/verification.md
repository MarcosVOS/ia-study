# Preparar sessão (item 0017) verification

**Verdict**: PASS
**Profile**: ui
**Diff range**: `cffd335ae3c8cc3bc1f3dad6e306eb52ace19f60..b6e7947` · fix range of this round `0e4e013..b6e7947`
**Round**: 4 - scoped
**Verifier**: independent sub-agent (author != verifier)

Round 1 ran at `fd25f2b` (11 failing checks), round 2 at `db24fd8` (2), round 3 at `0e4e013`
(0 failing checks and one uncovered element: `.heading-h3` was named on six elements of this
item and defined nowhere). This round is scoped to that one finding and to the single commit
that closes it, which touches `web/src/lib/styles/app.css`, `web/src/lib/styles/tokens.test.ts`
and `checks.md`. **The finding is closed.** Everything else carries forward with the round that
verified it.

This round was asked for past the three-round bound. It was the right call: the fix is one rule
and one check, the scope held to the finding, and nothing new surfaced that changes the verdict.
Two residuals are named with their numbers under *Named residuals* rather than rounded off -
neither is a finding, and the reasoning for each is given so the user can disagree with it.

**Proof runs at `b6e7947`**, batched per target:

- `go -C api test ./... -v -count=1` - exit 0, 26 packages `ok`, 551 `--- PASS`, 0 `--- FAIL`
  (re-run in full although the fix is CSS and a test file, because green is a property of a commit)
- `npm --prefix web test -- --run --reporter=verbose` - exit 0, 21 files, **184** tests passed
- `npm --prefix web run lint` - exit 0 · `npm --prefix web run check` - 388 files, 0 errors
- `make check-generated` - "Generated code is up to date."
- `npx --yes @redocly/cli@2.71.0 lint openapi.yaml` - exit 0
- `tests/dev/dev_env_test.sh worker_serves_quiz_preparation_queue` - PASS (Docker stack raised)
- `tests/dev/dev_env_test.sh worker_questions_refuses_without_a_key` - PASS

All **64** named Go proofs and all **33** named front-end proofs were shown to exist and to have
run individually at `b6e7947`. The two added this round:
`✓ tokens.test.ts > text styles > every text style a screen names is defined by the design system`
and `✓ … > the headings carry the size the design system gives them`.

## Binding sources

*Step 1 re-ran on the one source the fix is answerable to - the design system's `Heading/H3`
text style. The twelve frames are carried from the rounds that opened and enumerated them.*

| Source | Opened | Contradiction | Uncovered |
| --- | --- | --- | --- |
| Figma `Heading/H3` text style - read at `b6e7947` from the Fundamentos type specimen (node `7:244`) and from the `SessionCard` `Status=Exhausted` title (node `83:1278`) | yes - verified at `b6e7947` | none - the specimen reads **`Heading/H3 — Geist SemiBold · 17/24`**, and `web/src/lib/styles/app.css:137-140` writes `font: 600 17px/24px var(--font-sans); letter-spacing: -0.1px` with `--font-sans: 'Geist Variable', system-ui, sans-serif` (`:95`). Family, weight (SemiBold = 600), size and line height all match | - |
| Figma `0:1` `SessionCard` set, `74:1008`, `10:588`, `10:638`, `9:334`, `78:1083` | carried from `0e4e013` / `db24fd8` | none | - |
| Figma `10:501`, `75:1041`, `79:1134`, `80:1168`, `31:1333`, `16:908` | carried from `fd25f2b` | none | - |

**The Figma file is untouched**, as asked. Node `83:1278` still carries `Heading/H3 · 17/24`;
the Text styles picker still lists `Display L · 40/46`, `XL · 88/92`, `Heading H1 · 32/38`,
`H2 · 24/30`, `H3 · 17/24` with H3 the applied one; and the specimen still reads
`Geist SemiBold · 17/24`. I opened the style picker to read the list and closed it with Escape,
and changed nothing.

**One value I could not confirm independently.** The specimen publishes family, weight, size and
line height, not letter spacing, and reading `-0.1px` would mean opening the style's edit dialog
on the user's file, which I will not do to confirm a number. It is consistent with the ramp the
file already carries (`.heading-h1` `-0.5px`, `.heading-h2` `-0.25px`), and C77's second proof
pins the `font` shorthand but not `letter-spacing`, so that one value rests on the author's
reading. Worth one line in the check rather than a finding.

### The whole type scale, recomputed against the specimen

| Figma style | `app.css` | matches |
| --- | --- | --- |
| `Display/L — Newsreader SemiBold · 40/46` | `.display-l` `600 40px/46px var(--font-serif)` (`:122`) | yes |
| `Heading/H1 — Newsreader SemiBold · 32/38` | `.heading-h1, h1` (`:126`) | yes |
| `Heading/H2 — Newsreader SemiBold · 24/30` | `.heading-h2` (`:131`) | yes |
| `Heading/H3 — Geist SemiBold · 17/24` | `.heading-h3` (`:137`) - **new this round** | yes |
| `Body/M — Geist Regular · 15/24` | `.body-m` (`:141`) | yes |
| `Body/M Strong — Geist Medium · 15/24` | `.body-m-strong` `500` (`:144`) | yes |
| `Body/S — Geist Regular · 13/20` | `.body-s` (`:147`) | yes |
| `Label/M — Geist Medium · 14/20` | `.label-m` (`:154`) | yes |

## Checks

*One row added and judged at `b6e7947`. Seventy-six carried, each marked with the round that
verified it; every one of their proofs re-ran green at `b6e7947` and every named test was shown
individually in that run's output.*

### New - verified at `b6e7947`

| Check | Claim | Proof run | Evidence | Result |
| --- | --- | --- | --- | --- |
| C77 | every text style a screen names is a class `app.css` defines, and the three published headings carry the values of the Figma styles, `Heading/H3` among them | `npm --prefix web test -- -t "every text style a screen names is defined by the design system"` and `-t "the headings carry the size the design system gives them"` - both passed | `web/src/lib/styles/tokens.test.ts:207` - `expect(rules, \`.${name} is named by a screen and defined nowhere\`).toMatch(new RegExp(\`\\.${name}\\s*[,{]\`))` over every class the `.svelte` sources name under the five text-style prefixes, with `:205` - `expect(used.size, 'no text style found in the sources').toBeGreaterThan(5)` guarding a sweep that finds nothing; `:224` - `expect(block.replace(/\s+/g,' '), \`.${name}\`).toContain(\`font: ${font}\`)` pinning H1 `600 32px/38px var(--font-serif)`, H2 `600 24px/30px var(--font-serif)` and H3 `600 17px/24px var(--font-sans)`. The rule it requires is at `web/src/lib/styles/app.css:137-140` | PASS |

### Carried forward

| Checks | Verified at | Result | Evidence of record |
| --- | --- | --- | --- |
| C31, C44, C53, C60, C61, C66, C67 | `0e4e013` | PASS | `listener_test.go:238` and `:205`; `nova-sessao/page.test.ts:95`; `preparando/page.test.ts:78-98`; `[subject_id]/page.test.ts:1357`, `:1475-1480`, `:1499-1506`; `session-card.test.ts:71`, `:75` |
| C22, C23, C25, C43, C45-C52, C54-C59, C62-C65, C68-C74, C76 | `db24fd8` | PASS | the round-2 citations, unchanged: `failover_test.go:99`; `generation_test.go:688`; `quizzes_test.go:412`, `:288`, `:296`, `:308`, `:268`, `:313-369`, `:471`; `nova-sessao/page.test.ts:73`-`:226`; `preparando/page.test.ts:66`-`:220`; `[subject_id]/page.test.ts:1381`-`:1521`; `events_test.go:106`, `:118`; `accounts_test.go:483` |
| C1-C21, C24, C26-C30, C32-C42, C75 | `fd25f2b` | PASS | the round-1 citations, unchanged: `quiz_preparations_test.go:134`-`:320`; `quiz_test.go:143`-`:209`; `quizzes_test.go` (migrations) `:168`-`:337`; `subjects_test.go:413`-`:874`; `generation_test.go:216`-`:710`; `failover_test.go:88`; `postgres/quizzes_test.go:83`, `:87-120`; `dev_env_test.sh:1322`-`:1339`; `config_test.go:171`; `scripts/check-generated.sh`; redocly 2.71.0 |

**77 of 77 checks PASS**, each with a located `file:line`.

## Coverage

*One row recomputed at `b6e7947` - the set the fix creates. The twenty-nine rows of earlier
rounds are carried; none of their authorities changed.*

| Set (size) | Recomputed from | Member -> proof | Unproven |
| --- | --- | --- | --- |
| text styles the screens name (9) | the `.svelte` sources under `web/src`, walked independently of the test: `body-m`, `body-m-strong`, `body-s`, `display-l`, `heading-h2`, `heading-h3`, `label-m`, `label-s`, `mono-s` | all nine have a rule in `app.css` - C77's first proof, which I re-derived by my own walk and matched member for member | - |
| the published headings pinned to a value (3) | the Fundamentos specimen (`7:244`) | H1 `:126` · H2 `:131` · H3 `:137` - C77's second proof | - |
| T-06 session block states (4) · `SessionCard` variants (3) · screens compared with a binding frame (6) | carried from `0e4e013` | unchanged - round 3's two unproven members were the `Heading/H3` type, now proven by C77 | - |
| `GET /api/events` frame names · the hub's dispatch · one-way doors · the result counter's values · the job's attempts · the four routes' `401` · T-07 states · T-08 states | carried from `db24fd8` | unchanged | - |
| the other 20 rows - route statuses, the two `409` codes, the `422` fields, the refusal reasons, the `requested_count` bound, the preparation states and transitions, the worker's endings, the reuse split, the malformed question rows, the failover paths, the deadlines, the new entities, the `Subject` fields, M-04's variants, the drawn states, the startup assemblies | carried from `fd25f2b` | unchanged | - |

**0 members unproven.** One bookkeeping note, not a gap: `checks.md`'s own Coverage table gained
no row for the text styles, so the two rows above exist only in this recompute. Every member is
proven, which is why it is a note.

## Test policy rows

*No row classifies a file the fix touched - `app.css` is the design system and `tokens.test.ts`
is its proof, neither of which the rows cover. All ten are carried from `0e4e013`, where they
were met.*

| Row | Verified at | Expectation met |
| --- | --- | --- |
| the gate · the generation step · the response validation · the deadline table · the two provider adapters · the postgres quiz queries · the jobs quiz worker · `events.Notify` · the two HTTP handlers · `session-card.svelte` | `0e4e013` (the last of them re-judged there) | yes - **10 of 10** |

## Faults injected

*Three experiments on the one surface the fix creates, each a different question about it. Real
tree `git status --porcelain` before: empty. Scratch worktree `git worktree add /tmp/qp4-mutant
HEAD --detach`, removed with `git worktree remove --force`. Real tree after: empty - baseline
matched.*

| Mutation | Location | Narrowest covering proof | Killed |
| --- | --- | --- | --- |
| delete the `.heading-h3` block - the defect round 3 found, put back | `web/src/lib/styles/app.css:137-140` | `npm --prefix web test -- --run tokens` | yes - **both** proofs fail: `.heading-h3 is named by a screen and defined nowhere` and `no .heading-h3 rule` |
| shift the H3 size by one pixel (`17px` -> `16px`) | `web/src/lib/styles/app.css:138` | `… --run tokens` | yes - `.heading-h3: expected '.heading-h3 { font: 600 16px/24px var…' to contain 'font: 600 17px/24px var(--font-sans)'`. The existence sweep still passes, which is the right split between the two proofs |
| have a screen name a style the system does not define (`heading-h3` -> `heading-h4` on one title) | `web/src/lib/components/session-card.svelte:95` | `… --run tokens` | yes - `.heading-h4 is named by a screen and defined nowhere`. **This is the experiment that answers whether the check has the right shape**: it reproduces the defect's actual shape, not just the absence of one known rule |

**3 injected, 3 killed, 0 survivors.**

## The two judgements asked for

### Is C77's first proof the right shape?

**Yes, with one limitation worth a comment in the test and not a finding.**

It is the right shape for three reasons. It reproduces the defect's actual shape, not a proxy:
fault 3 above adds a *new* unmatched class to a screen and the proof fails on it, so it would
have caught `.heading-h3` the day it was written rather than only the rule's later removal. It
walks the sources rather than a list someone must remember to extend, so the next screen is
covered without anyone doing anything. And `tokens.test.ts:205` -
`expect(used.size, 'no text style found in the sources').toBeGreaterThan(5)` - closes the trap
that let four phantom proofs through in round 1: a sweep that silently finds nothing would
otherwise pass.

The limitation: it reads only static `class="…"` attributes in `.svelte` files, so a text style
applied through `class={…}`, a `class:` directive or an interpolation inside `class="a {b}"`
would be invisible to it. I checked whether that is a present gap or a latent one - every
`class:` directive in the tree applies a state class (`dropzone.svelte:21`, `:29`,
`pdf-row.svelte:34`, `:45`, `(app)/+page.svelte:162`,
`[subject_id]/+page.svelte:506`: `over`, `highlighted`, `danger`), there is no whole-attribute
`class={…}` binding anywhere, and no interpolation inside a `class="…"`. So the sweep reaches
every text style the codebase names today. **Latent, not present** - the honest remedy is a line
in the test saying so, so that whoever first writes a dynamic class knows the sweep does not see
it.

### Do the measured heights now sit where the set draws them?

**The composition does; the height does not, by 10px on the one-line variants and 30px on the
exhausted one. I am naming it rather than rounding it off, and I am not failing the feature on
it - the reasoning is below and the user may disagree with it.**

Measured at `b6e7947` from the real rules: the text styles verbatim from `app.css`, the real
tokens, the card declarations verbatim from `session-card.svelte:128-173`, and the actual
**Geist Variable** `woff2` the build ships, with `document.fonts.check('600 17px "Geist
Variable"')` returning `true` so the metrics are the shipped font's. Held at the design frame's
880px:

| Variant | height | the set draws | same row | actions' right edge | title lines |
| --- | --- | --- | --- | --- | --- |
| `running` | **102px** | 92px | yes | 855 | 1 |
| `failed` | **102px** | 92px | yes | 855 | 1 |
| `exhausted` | **122px** | 92px | yes | 855 | 2 |

Round 3 predicted 122 for `exhausted` with H3 at 17/24 and that is what it measures, so the type
fix landed exactly where it was expected to.

**Where the 10px on the one-line variants comes from.** The arithmetic closes on both sides:
the code is `24 (padding) + 52 (text block) + 24 (padding) + 2 (the 1px border, top and bottom)
= 102`; the frame is `20 + 52 + 20 = 92`. So 8px of it is the card's vertical padding -
`session-card.svelte:134` writes `padding: var(--space-6)`, 24px on all four sides, where frame
`83:1276` has horizontal 24 and vertical 20 - and 2px is the border, which Figma draws as a
stroke rather than as box height. **`--space-5: 20px` exists** (`app.css:68`), so this is not a
case of the scale having no such step: `padding: var(--space-5) var(--space-6)` would match the
frame exactly.

**Where the further 20px on `exhausted` comes from.** Its title wraps to a second line (+24px,
less the gap bookkeeping) because the three buttons take 438px of the 832px content row, leaving
the text region 376px; the frame leaves its title roughly 440-450px and keeps it on one line.
The widths come from the shared `.button` (`app.css:171-183`, `padding: 0 var(--space-4)`) and
the labels, not from this component.

**Why this is a residual and not a finding.** Everything the frames decide that step 1 is for is
implemented and asserted: the two regions and their order (`session-card.test.ts:75`), the
alignment of the actions at the row's right end (measured, 855 against a card edge of 880), the
controls, their kinds, their order, their icons and their copy (`:71`), and now their type. What
differs is one spacing value one step along the system's own scale, and a wrap that follows from
the shared control's padding - neither changes which elements exist, what they read, or how the
card is composed, and a responsive card must be allowed to wrap where a fixed 1440 frame does
not. No check covers the card's padding or height, and none of the four rounds' enumerations
treated spacing as in reach; failing a fourth round on an 8px padding after accepting that scope
for three would be the loop the three-round bound exists to stop.

**If the user wants the card at 92px**, the two concrete edits are
`session-card.svelte:134` - `padding: var(--space-5) var(--space-6)` - and more room for the
text region so the `exhausted` title keeps one line. Both are a decision about the design
system's card, not about this item, and neither is covered by a check today.

## Named residuals

1. **The card measures 102/102/122px against the set's 92px** - `session-card.svelte:134` and
   the shared `.button`'s width, as measured and attributed above. Not a finding; named with its
   numbers and its fix.
2. **`.heading-h3`'s `letter-spacing: -0.1px`** (`app.css:139`) rests on the author's reading of
   the style's edit dialog; the published specimen does not carry letter spacing and C77's second
   proof pins the `font` shorthand only. Consistent with the H1/H2 ramp. Not a finding.

Nothing else surfaced. Every finding of rounds 1, 2 and 3 is closed: the hub carries both event
names and the frame reaches an open tab bound to its transaction; the four phantom proofs exist
and assert their claims; T-08 draws the bar and no "Fechar"; every icon the frames fix is
rendered and asserted; "Nova sessão" is secondary with the plus; C22/C23 name what their proofs
assert; the `exhausted` counter value is asserted; C54 is event-driven; the session block is the
row the variants draw, with its two regions asserted; the `Failed` primary carries its rotate
icon; the `Preparing` line is the variant's own; C31's rollback half is proven against a real
PostgreSQL; and the design system's `Heading/H3` reaches the screen, with a check that fails when
a screen names a style the system does not define.

## Gate

`python3 .claude/skills/tlc-spec-lean/scripts/validate_verification.py quiz-preparation` -
0 errors, 0 warnings, exit 0.
