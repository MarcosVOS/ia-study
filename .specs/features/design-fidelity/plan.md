# T-06 design fidelity

## Problem

The PDF block of T-06 that item 0011 shipped is a different composition from the one the
Figma file draws. The design has one `List` of `PdfRow`s with four states, each row
carrying a 36 px file icon, a title and a subtitle; the code has a two-column row with a
name and a sentence, and it puts the uploads in a second list above the first. A student
looking at the two does not see the same screen.

Nobody caught it because of a decision in that item's own plan: it marked no source as
`binding` and declared profile `standard`, so step 1 of the verification - the one that
opens the design and compares the screen against it, including how many regions it has
and what sits inside what - never ran. The item passed with 51 proven checks and a
composition nobody compared. Item 0009 shipped T-05 the same way.

Evidence, read from `XDERoAhkZwIy6XKTCa31Tk` on 2026-11-17: frame `31:1333` draws the
subject with no PDF as the back link, the title row and **only** the `Dropzone` in its
`Empty` variant; the code adds a `PDFs (0)` heading above it and writes the dropzone as a
section of its own. Frame `9:334` draws the `PDFs` header with the count as a separate
text, a `SearchField`, the same `Dropzone` in its `Compact` variant, and a `List` whose
rows are `PdfRow` instances in `Rejected`, `Uploading`, `Ready` and `Processing`.

When this ships, T-06 is the screen the design draws, and every later item that touches a
screen is held to the same source, because `CLAUDE.md` now names the Figma as the
authority and requires profile `ui`.

## Flow

This reuses the screen, the service calls and the state machine item 0011 built: nothing
about what T-06 does changes, only what it is made of. The `PaginatedList` of item 0009
(door 5) keeps owning the pages and their order.

1. T-06 `/disciplinas/[subject_id]` (exists) - the PDF block stops rendering two lists and
   renders one, whose rows come from the loaded page and from the uploads in flight.
2. `PdfRow` (new, `lib/components`, no door - placement per conventions) - one row, four
   states, as the Figma component of the same name: file icon, name, subtitle, and the
   right-hand side each state carries.
3. `Dropzone` (new, `lib/components`, no door - placement) - one component, two variants,
   where the screen has a bespoke section and a bespoke dashed button today.
4. out: the same screen states as item 0011, drawn as the design draws them.

## Impact

| Front | What changes |
| --- | --- |
| design | new standing rule in `CLAUDE.md`: the Figma file is the authority of every screen, an item that touches one marks its frames binding and runs at profile `ui`. The frame ids of all thirteen screens are listed there |
| front-end | the PDF block of T-06 is rebuilt from two bespoke blocks into `PdfRow` and `Dropzone`; the uploads move from a list of their own into the one list, as the `Uploading` state of a row |
| docs | `docs/wireframes.md` T-06: the drawing says "processando…" and a plain row, which the design replaced with a badge and a subtitle. The text is corrected to match the Figma, as the new rule requires |
| tests | the screen tests of item 0011 keep their claims and change their selectors; `arrangement()` gains the list state, which only had the empty one |
| out of scope | the `⋯` menu of a ready row and the "Fechar" of a rejected one are drawn in the design and belong to item 0013, which creates the route behind them |

## Relations

`None - no stored-data shape change`

## Surface

`None - nothing consumed outside`

## Landing

| One-way door | Literal shape | Alternative rejected |
| --- | --- | --- |
| 1. The design authority and the profile it forces | The `CLAUDE.md` rule: "o Figma ... é a fonte da verdade de toda tela ... roda o `tlc-spec-lean` no perfil `ui`", with the frame id of every screen | Leaving it to each item's judgement: items 0009 and 0011 both chose `standard` and both shipped a screen nobody compared, which is the evidence that judgement is not the mechanism |

| 2. The monospace face of the design system | `@fontsource-variable/geist-mono` as a dependency of `web`, imported by `app.css` as `--font-mono: 'Geist Mono Variable', ui-monospace, monospace` | The sans with `font-variant-numeric: tabular-nums`: it stops the percentage jiggling, which is the mechanical reason, but the design system defines a `Mono/S` style and T-09's "Questão 3 de 10" and T-10's score read in it too, so the face would be missing the moment a later screen asks for it |

- The two components are placement: a refactor moves them, and no item outside this one
  consumes them yet.

## Criteria

### S1: T-06 is the screen the design draws (P1)

**Acceptance Criteria**

1. WHEN T-06 shows a subject with no PDF THEN the screen SHALL render the back link, the title row and the dropzone of frame `31:1333`, and no `PDFs` heading above it.
2. The dropzone of a subject with no PDF SHALL carry, in this order, the upload icon, "Envie o primeiro PDF da disciplina", "As questões são tiradas dele. Arraste os arquivos para cá ou", the primary button "Escolher PDFs" and "Só PDFs com texto selecionável (não escaneados)." (frame `31:1333`).
3. WHEN T-06 shows a subject that holds PDFs THEN the screen SHALL render the `PDFs` header with the count beside it, the search field, the compact dropzone and one list, in the order of frame `9:334`.
4. WHILE a PDF is ready its row SHALL carry the file icon, the name, the page count as its subtitle and nothing else (state `Ready` of `PdfRow`).
5. WHILE a PDF is being uploaded its row SHALL carry the name, "Enviando…" as its subtitle, a progress bar and the percentage already sent, in the one list and not in a list of its own (state `Uploading`).
6. WHILE a PDF is processing its row SHALL carry "Extraindo o texto do PDF" as its subtitle and the badge "processando" (state `Processing`).
7. WHILE a PDF is rejected its row SHALL carry the danger file icon, the reason as its subtitle and the badge "recusado" (state `Rejected`).
8. The screen SHALL write no colour, size or spacing outside the tokens of `web/src/lib/styles/app.css`.

**Independent test:** open T-06 in DEV with one PDF of each state and put the screenshot next to frame `9:334`.

### S2: the comparison runs by itself from now on (P1)

**Acceptance Criteria**

9. The screenshot proof of T-06 SHALL capture the list state with a ready, a processing and a rejected row, on top of the states item 0009 captures.
10. WHEN a screen test asserts the arrangement of T-06 THEN it SHALL assert the list state as well as the empty one.

**Independent test:** `tests/dev/dev_env_test.sh web_screenshots` and read the new files.

## Out of scope

| Excluded | Why |
| --- | --- |
| The `⋯` menu of a row and the "Fechar" of a rejected PDF | Item 0013 creates the route both act on |
| T-05 against frames `9:195` and `9:292` | Item 0009's screen has the same gap; it is its own change, and this one proves the mechanism on the screen that is fresh |
| The session block and "Praticar" of frame `9:334` | Items 0017 and later create their data |

## Assumptions

| Assumption | Chosen default | Rationale | Confirmed? |
| --- | --- | --- | --- |
| What to do where the wireframe text and the Figma disagree | The Figma wins and `docs/wireframes.md` is corrected in this change | It is the rule this item writes into `CLAUDE.md`; two sources that disagree make every later item pick one by accident | n |
| Whether to fix T-05 here too | No: this item proves the mechanism on T-06 and leaves T-05 to its own change | A second screen doubles the diff of a change whose point is the rule | n |

**Open questions:** none - all resolved or logged above.

## Observable

| Surface | Decision | Landing |
| --- | --- | --- |
| screen T-06 | empty state | AC 1, AC 2 |
| screen T-06 | loading state | existing - the waiting rows of item 0011, which the design does not draw |
| screen T-06 | error state | existing - the alert of item 0011, which the design does not draw |
| screen T-06 | unauthorised state | existing - the typed client sends a 401 to the login (RF-05) |
| screen T-06 | density and ordering | AC 3, AC 4 to AC 7 |
| screen T-06 | destructive action confirms | n/a - the only destructive action of the row is item 0013's |
| collection "PDFs of a subject" | grouping, ordering, duplicates, naming | existing - item 0011 decided them and this item does not touch them |

## Sources

- Figma file "IA Study — Design System & Telas" (https://www.figma.com/design/XDERoAhkZwIy6XKTCa31Tk), page "Telas" (`4:2`), frames `9:334` (T-06 with PDFs) and `31:1333` (T-06 with none), and the `PdfRow` (`6:135`) and `Dropzone` (`31:1239`) components of the design system page (`0:1`) - **binding**: the look, the structure and the texts of the screen (read on 2026-11-17)
- `.specs/features/documents/verification.md` - the round-1 report that records step 1 as not run, which is how this gap reached production
