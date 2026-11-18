# T-06 design fidelity verification

**Verdict**: FAIL
**Profile**: ui
**Diff range**: f11bf9e..96ee2ae (`feature/t-06-figma`)
**Round**: 1 - full
**Verifier**: independent sub-agent (author != verifier)

## Binding sources

The Figma MCP server answered `create_session` and then refused every read with
"You've reached the Figma MCP tool call limit on the Starter plan" (`get_screenshot`
on `9:334` and `31:1333`, `get_metadata`, retried once later in the run). The four
binding nodes were therefore read from PNG exports of those same nodes sitting in
`/tmp/verify-figma/` (rendered 2026-11-18 16:20, before this run, provenance not
established by me), and every colour claim below was sampled out of those pixels
rather than taken from the author's prose. **This is a degraded step 1**: the live
file was not reached from this session.

| Source | Opened | Contradiction | Uncovered |
| --- | --- | --- | --- |
| Figma `31:1333` - T-06 with no PDF | yes - `/tmp/verify-figma/frame-31-1333.png` (MCP rate-limited) | none | - |
| Figma `9:334` - T-06 with PDFs | yes - `/tmp/verify-figma/frame-9-334.png` (MCP rate-limited) | B1 "Enviar PDFs" tone · B2 row order | B3 button icon · B4 search field contents · B5 compact dropzone copy |
| Figma `6:135` - `PdfRow` | yes - `/tmp/verify-figma/pdfrow-6-135.png` (MCP rate-limited) | none | B6 upload percentage · B7 processing spinner |
| Figma `31:1239` - `Dropzone` | yes - `/tmp/verify-figma/dropzone-31-1239.png` (MCP rate-limited) | none | B5 (compact copy and icon) |
| `.specs/features/documents/verification.md` | yes - not binding, read as background | none | - |

**B1 (contradiction, composition).** Frame `9:334` draws "Enviar PDFs" as a white
bordered button carrying an upload icon: the fill sampled inside it is `#ffffff`
(`frame-9-334.png` at 740,364), against `#2b47b0` for the primary "Escolher PDFs" of
`31:1333` (480,272). The screen renders it `class="button button-primary"`
(`web/src/routes/(app)/disciplinas/[subject_id]/+page.svelte:294`), and the rendered
shot is solid ink (`/tmp/ia-study-shots/T-06-list.png` at 1104,218 = `#2b47b0`). The
design system already carries the variant the design draws
(`web/src/lib/styles/app.css:194` `.button-secondary`), so this is hierarchy, not a
token the mock lacks. No check names the tone: C3 says only "the 'Enviar PDFs'
button".

**B2 (contradiction, arrangement).** Frame `9:334` draws the list in the order
rejected, uploading, then the rest alphabetically (`aula-04` recusado, `aula-05`
enviando, `aula-01`, `aula-02`, `aula-03` processando), and the wireframe this change
corrected to the frame draws the same order (`docs/wireframes.md:395-401`). The code
renders the uploads as `lead`, which `paginated-list.svelte:78` emits **before** every
page row, so an upload always sits above a rejected PDF. The proof of C5 asserts that
inverted order as the design's own - `page.test.ts:392` "One list on the screen, with
the uploads as its first rows (frame 9:334)" followed by
`expect([...]).toEqual(['aula-02.pdf','aula-03.pdf','aula-01.pdf'])` at
`page.test.ts:395`. A check that cites a frame for the opposite of what the frame
draws outranks a red test.

**B3 (uncovered).** The upload icon inside "Enviar PDFs" (visible in
`frame-9-334.png`) is drawn and not rendered; no check mentions it.

**B4 (uncovered).** The search field of `9:334` carries a magnifier icon inside the
control, the placeholder "Buscar PDF" and about 40% of the content width. The screen
renders no icon, the placeholder "Buscar PDF…"
(`+page.svelte:331`) and `.search { width: 100% }` (`+page.svelte:466`). C3 reaches
the field only as the string `'field'` in a list of child class names
(`page.test.ts:528`); nothing asserts what is inside it.

**B5 (uncovered).** The `Compact` variant draws an upload icon and the sentence
"Solte os PDFs aqui. Só PDFs com texto selecionável." The `Coverage` table of
`checks.md` maps `Dropzone/Compact -> C3`, but C3 proves only that a `.dropzone`
element sits between the field and the list (`page.test.ts:529`); the copy and the
icon of that variant are asserted nowhere. The `Empty` variant, by contrast, is
enumerated in full by C2.

**B6 (uncovered).** `6:135` draws the uploading row with the percentage already sent
("70%") beside the bar, AC 5 and C5 both claim it, and `pdf-row.svelte:42` renders it -
but `rg -n "percent|[0-9]+%|mono-s"` over `web/src/**/*.test.ts` and
`tests/dev/dev_env_test.sh` returns nothing. No assertion anywhere reads that text.

**B7 (uncovered).** `6:135` draws a spinner on the processing row, `pdf-row.svelte:44`
renders it; `rg -n "spinner|loader"` over the tests returns nothing.

**Exemption, judged.** The plan excludes the `⋯` of a ready row and the "Fechar" of a
rejected one to item 0013. Both are named individually, both are drawn in `9:334` and
`6:135`, and both act on a delete route that does not exist yet, so the exemption is
enumerated and honest - not a blanket "visual fidelity is unproven". It is the only
exemption in the artifacts; the checks claim no spacing/colour exemption at all.

**Confirmed faithful** (so the step is not only negative): the empty state of `31:1333`
(back link, title row with `⋯`, dropzone alone, no `PDFs` heading); the five parts of
the `Empty` dropzone in order; the `PDFs` heading with the count beside it; the search
field above the compact dropzone above one list; the four row states with their
subtitles, badges and the danger file mark; and the three design-system values, sampled
from the exports - `#f3f0e9` (`pdfrow-6-135.png` 50,55), `#fbf3e2` (795,233) and
`#9a6210` (badge text) match `--color-bg-subtle`, `--color-bg-warning-subtle` and
`--color-text-warning`.

## Checks

| Check | Claim | Proof run | Evidence | Result |
| --- | --- | --- | --- | --- |
| C1 | empty state is back link, title, `⋯`, dropzone, no `PDFs` heading | `npm --prefix web test -- -t "T-06 draws a subject with no PDF as the design does"` - 1 passed | `web/src/routes/(app)/disciplinas/[subject_id]/page.test.ts:503` - `expect(blocks).toEqual(['a.back','header.title-row','section.documents'])`; `:505` - `.documents` children `['visually-hidden','dropzone']`; `:510` - `expect(screen.queryByRole('heading',{level:2})).toBeNull()` | PASS |
| C2 | the five parts of the empty dropzone, in order | `npm --prefix web test -- -t "T-06 invites the first PDF"` - 1 passed | `page.test.ts:314` - `expect([...zone.children].map(tag)).toEqual(['img','h3','p','button','p'])`; `:321` - the two `p` texts; `:325` - `expect(zone.querySelector('button')?.textContent?.trim()).toBe('Escolher PDFs')` | PASS |
| C3 | list state: heading, count, button, field, dropzone, list in order | `npm --prefix web test -- -t "T-06 draws a subject with PDFs as the design does"` - 1 passed | `page.test.ts:525` - `toEqual(['title-row','visually-hidden','field','dropzone','list'])`; `:533` - header children `['PDFs','2','Enviar PDFs']` | PASS |
| C4 | ready row: file icon, name, page count, no badge | `npm --prefix web test -- -t "T-06 shows each PDF by status"` - 1 passed | `page.test.ts:258` - `{ name:'aula-01.pdf', detail:'24 páginas', badge: undefined, danger: false }` | PASS (precision gap: the row maps `li.querySelector('.file-icon')?.classList.contains('danger') ?? false`, `page.test.ts:249`, which reads `false` both when the icon is absent and when it is present without the danger tone - the claimed "file icon" is not distinguishable from no icon) |
| C5 | upload is a row of the same list: "Enviando…", bar, percentage, no second list | `npm --prefix web test -- -t "T-06 shows one progress line per file"` - 1 passed | `page.test.ts:393` - `expect(screen.getAllByRole('list',{name:'PDFs'})).toHaveLength(1)`; `:400` - `toEqual(['Enviando…','Enviando…'])`; `:412` - `expect(bars[0].value).toBeCloseTo(0.7)` | **FAIL** - the percentage has no assertion in the tree (B6), and the proof's own ordering assertion (`:395`) contradicts frame `9:334` (B2) |
| C6 | processing row: "Extraindo o texto do PDF" + badge "processando" | `npm --prefix web test -- -t "T-06 shows each PDF by status"` - 1 passed | `page.test.ts:260` - `{ name:'aula-03.pdf', detail:'Extraindo o texto do PDF', badge:'processando', danger:false }` | PASS (spinner uncovered, B7) |
| C7 | rejected row: danger file icon, the reason, badge "recusado" | `npm --prefix web test -- -t "T-06 names every refusal reason"` - 1 passed | `page.test.ts:284` - `expect(states).toEqual(reasons.map(([,message]) => \`Recusado: ${message}\`))` - subtitles only; the badge and the danger mark appear only in another test (`page.test.ts:255`, `:256`), which this check does not name | **FAIL** - two thirds of the claim is unproven by its own proof; fault 5 removed the badge and this proof stayed green |
| C8 | T-06 and the two components write only tokens | `npm --prefix web test -- -t "subject screens use only tokens"` - 1 passed | `web/src/lib/styles/tokens.test.ts:118` - `expect(rules.match(COLOUR)?.[0], ...).toBeUndefined()`; `:119` - same for `LENGTH`, over `dropzone.svelte` and `pdf-row.svelte` (`:110`, `:112`) | PASS (the `conventions()` helper was widened to forgive `1.5px` borders, `tokens.test.ts:39`; the Figma stroke it cites could not be read, MCP rate-limited) |
| C9 | the three design-system values and `.badge` in both tones | `npm --prefix web test -- -t "the tokens of the design system page"` - 1 passed | `tokens.test.ts:63` - `expect(hex, ...).toBe(value)` over `['--color-bg-subtle','#f3f0e9'], ['--color-bg-warning-subtle','#fbf3e2'], ['--color-text-warning','#9a6210']`; `:67` - `expect(css, tone).toMatch(/\.badge-(danger\|warning)\s*\{[^}]*background:[^}]*color:/s)` | PASS - the three values independently re-sampled from the design exports and they match |
| C10 | the screenshot proof captures the list with a ready, a processing and a rejected row | `tests/dev/dev_env_test.sh web_subject_detail_screens` - **exit 1** | `tests/dev/dev_env_test.sh:1150` - `UPDATE documents SET status='rejected', rejection_reason='scanned' WHERE name='aula-02-qualidade.pdf'` aborts with `violates check constraint "documents_page_count_with_status"`; the shot then fails at `:1164` `if (!rejected ...)`. `/tmp/ia-study-shots/T-06-list.png` was not rewritten (still 2026-11-17 20:19) while `T-06-ready.png` was | **FAIL** |
| C11 | the arrangement assertion of T-06 covers the list state | `npm --prefix web test -- -t "T-06 draws a subject with PDFs as the design does"` - 1 passed | `page.test.ts:525` and `:533` (same assertions as C3) | PASS (precision gap: AC 10 and the plan's Impact say `arrangement()` gains the list state; `web/src/lib/testing/arrangement.ts` is untouched by the diff and the test that calls it, `page.test.ts:546-588`, still covers only loading, empty, not-found and error) |

**C10, diagnosed.** The failure is not a flake and not my machine's alone: the script's
two `psql_dev` updates match on `name` only, with no `subject_id`, so they hit the rows
every earlier run of the same script left in the DEV database. The database now holds
nine older `aula-0*.pdf` rows, three of them named `aula-02-qualidade.pdf` with
`status='ready', page_count=24` (read with
`SELECT name,status,page_count,subject_id,created_at FROM documents WHERE name LIKE 'aula-0%'`),
and a single UPDATE that would violate the constraint on any one row rolls the whole
statement back - so the PDF of the run under test stays `processing`, the list has no
rejected row, and `fail "T-06 list"` fires. The proof passes only on a database no
previous run has touched, which is the one state it will never be in again.

## Coverage

Recomputed from the authority over each set: the Figma exports for the screen sets, the
component source for the state sets, the design exports for the values.

| Set (size) | Recomputed from | Member -> proof | Unproven |
| --- | --- | --- | --- |
| elements of frame `31:1333` (6) | Figma export | back link C1 · title C1 · `⋯` C1 (reached only as `header.title-row`, `page.test.ts:503`; the glyph itself is asserted at `page.test.ts:104` and `:562`, outside this check) · dropzone C1 · its five parts C2 · absent `PDFs` heading C1 | - |
| elements of frame `9:334` in scope (9) | Figma export | heading C3 · count C3 · button label C3 · field presence C3 · dropzone presence C3 · list C3 · rows C4-C7 | **button tone (B1)** · **button icon (B3)** · **field icon, placeholder, width (B4)** · **row order (B2)** |
| `PdfRow` states (4) | `web/src/lib/components/pdf-row.svelte:25-49` | `Ready` C4 · `Uploading` C5 · `Processing` C6 · `Rejected` C7 | **percentage `.percent` (B6)** · **processing spinner (B7)** · **`badge-danger` + `.file-icon.danger` under C7's own proof** · ready-row file icon not distinguishable (C4 precision gap) |
| `Dropzone` variants (2) | `web/src/lib/components/dropzone.svelte:20-33` | `Empty` C2 (five parts, in order) · `Compact` C3 (placement only) | **compact copy and icon (B5)** |
| tokens the design adds (3) | design export pixels, not the code | `--color-bg-subtle` C9 (`#f3f0e9` sampled) · `--color-bg-warning-subtle` C9 (`#fbf3e2` sampled) · `--color-text-warning` C9 (`#9a6210` sampled) | - |
| screenshot states this item adds (1) | `tests/dev/dev_env_test.sh:1152-1166` | the list with a ready, a processing and a rejected row C10 | **the proof exits 1 at HEAD** |
| `Swept` rows resolving to existing (5) | the screen source | failure modes + dependency failure: `+page.svelte:252` and `:312` alerts, untouched by the diff · authorization: the route lives under `(app)/` · concurrency: `MAX_IN_FLIGHT` at `+page.svelte:30` and `pump()` at `:161` · state transitions C4-C7 | - |

## Test policy rows

| Row | Files it classifies | Required proof | Expectation met |
| --- | --- | --- | --- |
| Instrumentation, pass-throughs | `web/src/lib/components/pdf-row.svelte`, `web/src/lib/components/dropzone.svelte` | none of its own; covered by its consumer's proof (C1-C7) | **no** - three branches of `pdf-row.svelte` reach markup no consumer proof asserts: `.percent` (`:42`), the processing spinner (`:44`) and, under the proof C7 names, `badge-danger` (`:47`); `dropzone.svelte`'s compact branch (`:29-32`) is asserted only as a class name |

## Faults injected

Baseline `git status --porcelain` of the real tree: one line, ` D .claude/skills/write-swift`
(pre-existing). All five faults were applied in `git worktree add /tmp/verify-wt HEAD`,
never in the real tree and never with `git stash`; the worktree was removed and the
porcelain compared equal to the baseline afterwards.

| Mutation | Location | Narrowest covering proof | Killed |
| --- | --- | --- | --- |
| `chrome` derived as `documents === 'ready'`, so the empty state renders the `PDFs` header | `+page.svelte:224` | `-t "T-06 draws a subject with no PDF as the design does"` | yes |
| the closing note moved above the "Escolher PDFs" button in the empty dropzone | `dropzone.svelte:26-27` | `-t "T-06 invites the first PDF"` | yes |
| the count beside the heading removed | `+page.svelte:293` | `-t "T-06 draws a subject with PDFs as the design does"` | yes |
| badge text `processando` -> `processado` | `pdf-row.svelte:45` | `-t "T-06 shows each PDF by status"` | yes |
| the `recusado` badge removed from the rejected row | `pdf-row.svelte:47` | `-t "T-06 names every refusal reason"` (the proof C7 names) | **no** - survived; a different test, `-t "T-06 shows each PDF by status"`, does kill it |

## Gate

`npm --prefix web test` - 101 passed, 0 failed (15 files); no regression outside the
named checks.
`npm --prefix web test -- --reporter=verbose -t "<the eight named tests, alternated>"` -
8 passed, 93 skipped; each of the eight appears individually as run and passed.
`tests/dev/dev_env_test.sh web_subject_detail_screens` - **exit 1**.
