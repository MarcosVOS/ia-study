# T-06 design fidelity checks

Profile: ui
Plan: `.specs/features/design-fidelity/plan.md`

13 checks in 2 slices · 2 one-way doors · 0 open, of which 0 block

Round 1 of the verification failed and is recorded in `verification.md`. C12 and C13 are
the two claims it found the frames decide and no check covered; C3 to C7 gained the
assertions their own proofs were missing. Round 2 has not run: the Figma quota ran out
during round 1, which left its step 1 degraded.

## Checks

### S1 - T-06 is the screen the design draws · 8 files · 72 KB · ~18k

**C1** - A subject with no PDF renders, in document order, the back link, the title, the `⋯` menu and the dropzone, and no `PDFs` heading (frame `31:1333`, AC 1)
Proof: `npm --prefix web test -- -t "T-06 draws a subject with no PDF as the design does"`

**C2** - The dropzone of a subject with no PDF carries, in order, the upload icon, "Envie o primeiro PDF da disciplina", "As questões são tiradas dele. Arraste os arquivos para cá ou", the primary button "Escolher PDFs" and "Só PDFs com texto selecionável (não escaneados)." (frame `31:1333`, AC 2)
Proof: `npm --prefix web test -- -t "T-06 invites the first PDF"`

**C3** - A subject that holds PDFs renders, in document order, the `PDFs` heading with the count beside it, the "Enviar PDFs" button bordered and carrying the upload icon, the search field, the compact dropzone with its own icon and sentence, and one list (frame `9:334`, AC 3)
Proof: `npm --prefix web test -- -t "T-06 draws a subject with PDFs as the design does"`

**C4** - A ready row carries the file icon, the name and the page count as its subtitle, and no badge (state `Ready` of `PdfRow`, AC 4)
Proof: `npm --prefix web test -- -t "T-06 shows each PDF by status"`

**C5** - An upload in flight is a row of the same list, with "Enviando…" as its subtitle, a progress bar and the percentage already sent written beside it, and there is no second list on the screen (state `Uploading`, AC 5)
Proof: `npm --prefix web test -- -t "T-06 shows one progress line per file"`

**C6** - A processing row carries "Extraindo o texto do PDF" as its subtitle and the badge "processando" (state `Processing`, AC 6)
Proof: `npm --prefix web test -- -t "T-06 shows each PDF by status"`

**C7** - A rejected row carries the danger file icon, the reason as its subtitle and the badge "recusado", whatever the reason is (state `Rejected`, AC 7)
Proof: `npm --prefix web test -- -t "T-06 names every refusal reason"`

**C8** - T-06 and the two components it is built from write no colour, length or font size outside the tokens of `app.css` (AC 8)
Proof: `npm --prefix web test -- -t "subject screens use only tokens"`

**C9** - `app.css` declares `--color-bg-subtle` as `#f3f0e9`, `--color-bg-warning-subtle` as `#fbf3e2` and `--color-text-warning` as `#9a6210`, the values of the design system page, and a `.badge` class in both tones
Proof: `npm --prefix web test -- -t "the tokens of the design system page"`

**C12** - The list draws a refused PDF first, then what is being sent, then the rest in the order of RF-19 (frame `9:334`)
Proof: `npm --prefix web test -- -t "T-06 draws a subject with PDFs as the design does"`
Proof: `npm --prefix web test -- -t "T-06 shows one progress line per file"`

**C13** - A processing row turns the loader beside its badge (state `Processing`, frame `9:334`)
Proof: `npm --prefix web test -- -t "T-06 shows each PDF by status"`

### S2 - the comparison runs by itself from now on · 3 files · 38 KB · ~10k

**C10** - The screenshot proof of T-06 captures the list with a ready, a processing and a rejected row, and the file is a picture of its own (AC 9)
Proof: `tests/dev/dev_env_test.sh web_subject_detail_screens`

**C11** - The arrangement assertion of T-06 covers the state with a list, not only the empty one (AC 10)
Proof: `npm --prefix web test -- -t "T-06 draws a subject with PDFs as the design does"`

## Coverage

| Set (size) | Member -> proof | Unproven |
| --- | --- | --- |
| `PdfRow` states (4) | `Ready` C4 · `Uploading` C5 · `Processing` C6, C13 · `Rejected` C7 | - |
| row order of frame `9:334` (3) | refused first C12 · being sent second C12 · the rest by name C12 | - |
| the parts of a `Compact` dropzone (2) | its icon C3 · its sentence C3 | - |
| `Dropzone` variants (2) | `Empty` C2 · `Compact` C3 | - |
| the button of the PDFs header (2) | its tone C3 · its icon C3 | - |
| T-06 compositions the design draws (2) | frame `31:1333` C1 · frame `9:334` C3 | - |
| tokens the design adds (3) | `--color-bg-subtle` C9 · `--color-bg-warning-subtle` C9 · `--color-text-warning` C9 | - |
| screenshot states of T-06 this item adds (1) | the list with a ready, a processing and a rejected row C10; the four states of item 0009 are captured by its own proof and untouched | - |

- Claims about what the screen renders: C1 to C7 - each has a proof that queries the rendered DOM
- The values of the three tokens are read from the design system page, which is their authority, and not from the code that uses them

## Test policy

The rows of `.specs/features/documents/checks.md` still hold and are not restated: this
change adds no decision, it moves presentation. The two new components are
instrumentation by that table - they map props onto markup with no rule of their own -
so they are covered by their consumer's proofs, which are C1 to C7.

| Row | Required proofs | Coverage expectation |
| --- | --- | --- |
| Instrumentation, pass-throughs | none of its own | covered by its consumer's proof |

Evidence:

- `web/src/lib/components/pdf-row.svelte`: one `{#if}` per state over the same markup, no conditional deciding an outcome -> instrumentation
- `web/src/lib/components/dropzone.svelte`: one variant flag -> instrumentation

Cost: none beyond C1 to C7, which assert what both render.

## Swept

- validation: n/a - this change adds no input
- failure modes: existing - the failure states of T-06 are item 0011's and are untouched
- idempotency: n/a - nothing is written
- authorization: existing - the screen is behind the `(app)` layout
- concurrency: existing - the upload queue of item 0011 is untouched
- data lifecycle: n/a - nothing is stored
- dependency failure: existing - the list's failure state is item 0011's
- state transitions: C4, C5, C6, C7 - the four states a row moves through
- observability: n/a - a presentation change logs nothing

## Handoff

- S1 = 18k (the screen, the two new components, `app.css`, the token test and the screen test)
- S2 enters the DEV proofs at 28k total
- 28k is under the 150k budget - one builder, no cut
- Mechanism: one builder
