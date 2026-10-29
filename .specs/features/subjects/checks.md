# 0009 Subjects checks

Profile: standard
Plan: `.specs/features/subjects/plan.md`

64 checks in 5 slices · 6 one-way doors · 0 open, of which 0 block

Profile `standard`, the project's declared floor (`CLAUDE.md`). The binding visual source for
T-05, M-01 and T-06 is the drawings in `docs/wireframes.md` and the design system already in
`web/src/lib/styles/app.css`, not Figma (user decision, 2026-10-29, carried from 0008), so the
per-screen comparison of `ui` does not run and no Figma frame is cited.

Proof conventions: as in 0006 to 0008. Go proofs run from the repository root against
PostgreSQL 18 from Testcontainers wherever they touch the database (`testsupport.Postgres`,
`testsupport.EmptyPostgres` for the migration), because ADR-0017 forbids a simulated one. The
HTTP tests extend the 0006 harness (`newAccountHarness`), which gains the subject service in the
same `Options` the api builds. Pure rules - the name validation and the cursor codec, both named
by ADR-0017 - are unit tests with no database. Front-end proofs run with Node.js 24
(`source ~/.nvm/nvm.sh && nvm use 24`), Vitest selected by file and test name. The DEV proofs are
functions of `tests/dev/dev_env_test.sh`, run as `tests/dev/dev_env_test.sh <name>`. Concurrency
checks release their requests from goroutines with one closed channel, never by sleeping.

## Checks

### S1 - Create a subject through the API · ~15 files · ~200 KB · ~50k

**C1** - `openapi.yaml` declares the four operations with `operationId` `listSubjects`, `createSubject`, `getSubject` and `updateSubject`, none with a `security: []` override, the two bodies as exactly `{ name }` required, and exactly the statuses of the plan's `Surface`: `GET /subjects` `200`/`400`/`401`, `POST /subjects` `201`/`400`/`401`/`403`/`409`/`422`, `GET /subjects/{subject_id}` `200`/`401`/`404`, `PATCH /subjects/{subject_id}` `200`/`400`/`401`/`403`/`404`/`409`/`422`; none of the four appears in the list of public operations (Surface, doors 1 and 2)
Proof: `go -C api test ./internal/adapters/in/http -run '^TestPublicOperations$'`

**C2** - The Go server and the TypeScript types regenerated from the changed `openapi.yaml` match what is committed
Proof: `tests/dev/dev_env_test.sh generated_code_up_to_date`

**C3** - After the migrations, `subjects` has exactly the columns `id uuid NO`, `user_id uuid NO`, `name text NO`, `name_key text NO`, `created_at timestamptz NO`; `name_key` is `GENERATED ALWAYS ... STORED` over `immutable_unaccent(lower(name))`; `immutable_unaccent` is declared `IMMUTABLE`; the unique constraint `subjects_user_id_name_key_key` is over `(user_id, name_key)`; the index `subjects_user_id_name_key_id_idx` is over `(user_id, name_key, id)`; `user_id` references `users` with `ON DELETE CASCADE` (door 1, Relations)
Proof: `go -C api test ./migrations -run '^TestSubjectsMigrationSchema$'`

**C4** - Undoing the subjects migration drops `subjects` and `immutable_unaccent` and leaves the account tables standing, and applying it again rebuilds the schema C3 asserts (door 1)
Proof: `go -C api test ./migrations -run '^TestSubjectsMigrationDown$'`

**C5** - An `INSERT` of `name` `'  Gestão  '` is refused by `subjects_name_trimmed`, one of `''` and one of 101 characters by `subjects_name_length`, and one of exactly 100 characters is accepted; `name_key` is never accepted as a write (door 1)
Proof: `go -C api test ./migrations -run '^TestSubjectsMigrationConstraints$'`

**C6** - `subject.ValidateName` returns `ErrRequired` for `""`, for `"   "` and for `"\t\n"`, `ErrTooLong` for 101 code points, and nil for 1 and for 100 code points, including 100 accented characters, counted as code points and not as bytes; `subject.NormalizeName` trims both ends and changes nothing inside (AC 3, AC 4, the whitespace assumption)
Proof: `go -C api test ./internal/domain/subject -run '^TestValidateName$'`

**C7** - `POST /api/subjects` with `{"name":"  Gestão e Qualidade de Software  "}` answers `201` with a body of exactly the keys `id` (a UUIDv7) and `name`, whose `name` is the trimmed text, and the stored `name_key` read back from PostgreSQL is `gestao e qualidade de software` (AC 1, AC 2, doors 1 and 5)
Proof: `go -C api test ./internal/adapters/in/http -run '^TestCreateSubject/created$'`

**C8** - `POST /api/subjects` with `{}`, with `{"name":""}` and with `{"name":"   "}` answers `422` with `code` `validation_failed` and `errors` exactly `[{ field: "name", code: "required" }]`, and creates no row (AC 3)
Proof: `go -C api test ./internal/adapters/in/http -run '^TestCreateSubject/name_required$'`

**C9** - `POST /api/subjects` with 101 characters answers `422` with `errors` exactly `[{ field: "name", code: "too_long" }]` and creates no row, while 100 accented characters answer `201` (AC 4)
Proof: `go -C api test ./internal/adapters/in/http -run '^TestCreateSubject/name_too_long$'`

**C10** - With _Gestão e Qualidade de Software_ already created, `POST /api/subjects` with `gestao e qualidade de software`, with `GESTÃO E QUALIDADE DE SOFTWARE` and with the same text decomposed (NFD) each answer `409` with `code` `subject_name_taken` and leave the student with exactly one subject (AC 5, the Unicode assumption)
Proof: `go -C api test ./internal/adapters/in/http -run '^TestCreateSubject/name_taken$'`

**C11** - `postgres.Constraints["subjects_user_id_name_key_key"]` is `subject.ErrNameTaken`, and two inserts of the same `(user_id, name_key)` through the `UnitOfWork` return an error that `errors.Is` matches to it (door 1)
Proof: `go -C api test ./internal/adapters/out/postgres -run '^TestConstraints/subjects_user_id_name_key_key$'`

**C12** - Twenty `subject.Service.Create` calls with the same name for the same student, released from goroutines by one closed channel, leave exactly one row and return `subject.ErrNameTaken` nineteen times (AC 6)
Proof: `go -C api test ./internal/app/subject -run '^TestCreate/concurrent$'`

**C13** - Two different students creating the same `name` both get `201`, and each sees exactly their own subject in `GET /api/subjects` (AC 7, AC 21)
Proof: `go -C api test ./internal/adapters/in/http -run '^TestCreateSubject/per_student$'`

**C14** - `POST /api/subjects` with no cookie and with a cookie matching no session answers `401 unauthenticated` and creates no row; the contract-driven walk classifies all four new operations as needing a session (AC 8, AC 22, Surface `401`)
Proof: `go -C api test ./internal/adapters/in/http -run '^TestContractSecurity$'`
Proof: `go -C api test ./internal/adapters/in/http -run '^TestCreateSubject/unauthenticated$'`

**C15** - `POST /api/subjects` with a body that is not valid JSON, and with `{"name":42}`, answers `400 malformed_request` and creates no row (AC 9, Surface `400`)
Proof: `go -C api test ./internal/adapters/in/http -run '^TestCreateSubject/malformed$'`

**C16** - `POST /api/subjects` and `PATCH /api/subjects/{subject_id}` with `Sec-Fetch-Site: cross-site`, and with a foreign `Origin`, answer `403 cross_origin_request` and write nothing (Surface `403`)
Proof: `go -C api test ./internal/adapters/in/http -run '^TestCrossOrigin$'`

**C17** - The subject service is built once and reached by both assemblies: `cmd/api` passes it in `http.Options`, and the HTTP test harness builds the same `Options`; starting the api with no subject service configured fails at startup instead of serving a route that panics (startup configuration)
Proof: `go -C api test ./cmd/api -run '^TestOptionsCarrySubjects$'`
Proof: `go -C api test ./internal/adapters/in/http -run '^TestCreateSubject/created$'`

### S2 - List, search and page through subjects · shares S1's files

**C18** - `GET /api/subjects` answers `200` with a body of exactly the keys `items` and `next_cursor`, each item holding exactly `id` and `name`, ordered by `name_key` then `id` - asserted with the student's subjects created out of order, including two whose names differ only by accents - and `next_cursor` null on the last page (AC 10, door 2)
Proof: `go -C api test ./internal/adapters/in/http -run '^TestListSubjects/ordered$'`

**C19** - A student with no subject gets `200` with `items` an empty array - not null - and `next_cursor` null (AC 11)
Proof: `go -C api test ./internal/adapters/in/http -run '^TestListSubjects/empty$'`

**C20** - With 3 subjects, `limit=2` answers 2 items and a non-null `next_cursor`, and `limit=3` answers 3 items and a null `next_cursor`, so `next_cursor` is non-null exactly when a further item exists (AC 12)
Proof: `go -C api test ./internal/adapters/in/http -run '^TestListSubjects/limit$'`

**C21** - With 51 subjects and no `limit`, the first page holds 50 items; `limit=0`, `limit=-1` and `limit=101` answer 1, 1 and at most 100 items respectively, never a `422` (AC 13, the clamp assumption)
Proof: `go -C api test ./internal/adapters/in/http -run '^TestListSubjects/limit_bounds$'`

**C22** - Following `next_cursor` from the first page to the last over 51 subjects, with `limit=10`, returns each subject exactly once in alphabetical order, with none repeated and none skipped, and the walk is asserted to have taken 6 pages; the fixture includes two subjects with the same `name_key` prefix and two differing only after the 50th character (AC 14, door 2)
Proof: `go -C api test ./internal/adapters/in/http -run '^TestListSubjects/pages$'`

**C23** - The cursor codec round-trips a `(name_key, id)` pair, and `Decode` returns an error for text that is not base64url, for base64url that is not the cursor object, for an object whose `i` is not a uuid, for an empty string, and for an object whose `q` differs from the request's normalised `q`; a cursor issued with no `q` is refused for a request that sends one, and the reverse (AC 15, AC 16, door 2, ADR-0017's "montagem do cursor")
Proof: `go -C api test ./internal/app/subject -run '^TestCursor$'`

**C24** - `GET /api/subjects?cursor=` with `not-base64url!`, with base64url of `{"x":1}`, and with base64url of a cursor whose `i` is `"abc"`, each answer `400` with `code` `invalid_cursor` (AC 15)
Proof: `go -C api test ./internal/adapters/in/http -run '^TestListSubjects/invalid_cursor$'`

**C25** - A `next_cursor` taken from a page requested with `q=gestao` answers `400 invalid_cursor` when replayed without `q` or with `q=redes`, and answers `200` when replayed with `q=gestao` (AC 16, door 2)
Proof: `go -C api test ./internal/adapters/in/http -run '^TestListSubjects/cursor_bound_to_q$'`

**C26** - With _Gestão e Qualidade de Software_, _Banco de Dados_ and _Redes de Computadores_ created, `q=gestao qualidade` and `q=qualidade` each return only the first; `q=QUALIDADE gestao` returns it too, so term order does not matter; `q=dados` returns only _Banco de Dados_, matching part of a name; `q=gestao redes` returns nothing, so every term is required (AC 17, AC 18, door 3)
Proof: `go -C api test ./internal/adapters/in/http -run '^TestListSubjects/search$'`

**C27** - `q=zzz` answers `200` with `items` empty and `next_cursor` null, and `q=%20%20` answers exactly what no `q` answers, including the same `next_cursor` (AC 19, AC 20)
Proof: `go -C api test ./internal/adapters/in/http -run '^TestListSubjects/search_edges$'`

**C28** - A subject of another student whose name matches `q` is absent from `items`, and the whole list of a student holding 2 subjects is 2 items while the database holds 4 (AC 21)
Proof: `go -C api test ./internal/adapters/in/http -run '^TestListSubjects/per_student$'`

**C29** - `GET /api/subjects` with no cookie answers `401 unauthenticated` (AC 22, Surface `401`)
Proof: `go -C api test ./internal/adapters/in/http -run '^TestListSubjects/unauthenticated$'`

**C30** - The list query and the search query both run over `subjects_user_id_name_key_id_idx` or `subjects_user_id_name_key_key`, never as a sequential scan of the table, asserted by `EXPLAIN` on the statement `sqlc` generates, with the planner's sequential-scan fallback disabled for the assertion (door 1, door 3)
Proof: `go -C api test ./internal/adapters/out/postgres -run '^TestSubjectListUsesIndex$'`

### S3 - Read, rename, isolation and cascade · shares S1's files

**C31** - `GET /api/subjects/{subject_id}` with the student's own id answers `200` with a body of exactly `id` and `name` (AC 23)
Proof: `go -C api test ./internal/adapters/in/http -run '^TestGetSubject/own$'`

**C32** - `GET /api/subjects/{subject_id}` with another student's id and with a uuid no subject has answer `404` with `code: not_found`, with byte-identical bodies apart from `request_id` (AC 24)
Proof: `go -C api test ./internal/adapters/in/http -run '^TestGetSubject/not_found$'`

**C33** - `GET /api/subjects/not-a-uuid` answers `400 malformed_request` (AC 25, Surface `400`)
Proof: `go -C api test ./internal/adapters/in/http -run '^TestGetSubject/bad_id$'`

**C34** - `PATCH /api/subjects/{subject_id}` with `{"name":"Qualidade de Software"}` answers `200` with the updated body, and the row keeps its `id` and `created_at` while `name` and the generated `name_key` change (AC 26)
Proof: `go -C api test ./internal/adapters/in/http -run '^TestUpdateSubject/renamed$'`

**C35** - Renaming _gestao_ to _Gestão_ - the same `name_key` as itself - answers `200` and stores the new `name`, and renaming to the exact same text answers `200` too (AC 27)
Proof: `go -C api test ./internal/adapters/in/http -run '^TestUpdateSubject/own_name_key$'`

**C36** - Renaming one subject to the `name_key` of another subject of the same student answers `409 subject_name_taken` and leaves both names unchanged (AC 28)
Proof: `go -C api test ./internal/adapters/in/http -run '^TestUpdateSubject/name_taken$'`

**C37** - `PATCH` with `{}`, with `{"name":"   "}` and with 101 characters answers the same `422` bodies as C8 and C9 and changes nothing (AC 29)
Proof: `go -C api test ./internal/adapters/in/http -run '^TestUpdateSubject/validation$'`

**C38** - `PATCH /api/subjects/{subject_id}` with another student's id answers `404 not_found` and leaves that subject's name unchanged, both with a valid body and with an invalid one, so ownership is decided before validation (AC 30)
Proof: `go -C api test ./internal/adapters/in/http -run '^TestUpdateSubject/other_student$'`

**C39** - A test reads the embedded contract, selects every operation whose path holds a `{*_id}` parameter, and for each asserts the answer is `404` with `code: not_found` when the id is another student's; it asserts it found at least 2 such operations, and it fails naming the operation when one is not registered in its request builder, so a route added by a later item cannot pass by being forgotten (AC 31, door 4, RNF-18)
Proof: `go -C api test ./internal/adapters/in/http -run '^TestContractIsolation$'`

**C40** - `testsupport.OwnershipPath` holds `subjects` with `user_id = $1::uuid`, the account-deletion fixture creates a subject for the student, and after the deletion the `subjects` count for the `user_id` captured before it is 0 while a second student's subject is still there (AC 32, `docs/backlog/README.md`)
Proof: `go -C api test ./internal/adapters/in/http -run '^TestAccountDeletionLeavesNoRow$'`

**C41** - In DEV, against the stack `make dev` starts, a student creates two subjects, gets `409` for a duplicate ignoring case and accents, finds one by part of its name without accents, pages through the list with `limit=1` following `next_cursor` until it is null with no item repeated, renames one, reads it back, and gets `404` for the other student's subject id (AC 1, AC 5, AC 14, AC 17, AC 23, AC 24, AC 26)
Proof: `tests/dev/dev_env_test.sh exec_subjects_api`

**C42** - The name the student typed, their session token and the search term appear in no span attribute and in no log record of these four routes beyond the statement text `otelpgx` records, and the assertion fails when the log output is empty (observability, ADR-0015)
Proof: `go -C api test ./internal/adapters/in/http -run '^TestSecretsNotInTelemetry$'`

### S4 - Screen T-05 and modal M-01 · ~11 files · ~150 KB · ~38k

**C43** - While `GET /api/subjects` is pending, T-05 shows its waiting rows and no subject row, and the request is sent exactly once (AC 33)
Proof: `npm --prefix web test -- 'src/routes/(app)/page.test.ts' -t 'shows the loading state'`

**C44** - When `GET /api/subjects` answers `500`, and when `fetch` rejects, T-05 shows "Não foi possível carregar" and a "Tentar de novo" button whose activation sends the request again and then shows the list (AC 34)
Proof: `npm --prefix web test -- 'src/routes/(app)/page.test.ts' -t 'retries after a failure'`

**C45** - With `items: []` and no search typed, T-05 shows the three steps "1. Crie uma disciplina", "2. Envie os PDFs da matéria" and "3. Pratique com questões tiradas deles", a "+ Criar primeira disciplina" button, and renders no search field (AC 35)
Proof: `npm --prefix web test -- 'src/routes/(app)/page.test.ts' -t 'invites the first subject'`

**C46** - With items, T-05 shows the heading "Disciplinas", a "+ Nova disciplina" button, the search field, and one row per subject whose whole row is a link to `/disciplinas/{id}` carrying the subject's name; no row renders a PDF count or a session mark, which arrive with items 0011 and 0017 (AC 36, the T-05 row decision)
Proof: `npm --prefix web test -- 'src/routes/(app)/page.test.ts' -t 'lists the subjects'`

**C47** - Typing in the search field sends `GET /api/subjects` with that `q` and no `cursor`; when the answer is empty, T-05 shows "Nada encontrado para 'redes'" and a "Limpar busca" action that empties the field, sends a request with no `q`, and shows the full list again (AC 37)
Proof: `npm --prefix web test -- 'src/routes/(app)/page.test.ts' -t 'searches and clears the search'`

**C48** - When the sentinel after the last row becomes visible and `next_cursor` is not null, the paginated list piece requests exactly one next page with that cursor and the same `q`, shows waiting rows while it is pending, appends its items below the first page, and requests nothing more once `next_cursor` is null - including when the sentinel reports visible twice (AC 38, door 5)
Proof: `npm --prefix web test -- 'src/lib/components/paginated-list.test.ts' -t 'asks for the next page once'`
Proof: `npm --prefix web test -- 'src/routes/(app)/page.test.ts' -t 'appends the next page'`

**C49** - Activating "+ Nova disciplina", and activating "+ Criar primeira disciplina", each open a `dialog` that is modal (reached by `showModal`), titled "Nova disciplina", holding a field labelled "Nome" that is empty and holds the focus, and, in document order, "Cancelar" then "Salvar"; "Salvar" is `disabled` while the field is empty and enabled after a character is typed; it is `disabled` while the request is pending and a second activation sends no second request (AC 39, AC 40, AC 41, door 5)
Proof: `npm --prefix web test -- 'src/lib/components/subject-name-modal.test.ts' -t 'opens to create'`
Proof: `npm --prefix web test -- 'src/lib/components/subject-name-modal.test.ts' -t 'keeps Salvar disabled'`

**C50** - "Cancelar" and the Esc key each close M-01, send no request, and leave the field empty the next time it is opened to create (AC 42, door 5)
Proof: `npm --prefix web test -- 'src/lib/components/subject-name-modal.test.ts' -t 'cancelling changes nothing'`

**C51** - When the create answers `422` with `[{ field: "name", code: "required" }]` M-01 shows "Preencha este campo.", when it answers `422` with `too_long` it shows "Texto longo demais.", and when it answers `409 subject_name_taken` it shows "Você já tem uma disciplina com este nome."; in all three the dialog stays open, the message is in the element the field's `aria-describedby` points to, the input is `aria-invalid="true"`, and no request follows (AC 43, AC 44)
Proof: `npm --prefix web test -- 'src/lib/components/subject-name-modal.test.ts' -t 'shows the refusals'`

**C52** - When the create answers `500`, and when `fetch` rejects, M-01 shows a non-empty alert inside the dialog, stays open, shows no message on the field, and re-enables "Salvar" (the `Observable` error state of M-01 that is not the field)
Proof: `npm --prefix web test -- 'src/lib/components/subject-name-modal.test.ts' -t 'shows a failure that is not the field'`

**C53** - When the create answers `201`, the front-end closes M-01, shows the created subject's row, marks that row as highlighted and drops the mark afterwards, and writes "Disciplina criada" into the layout's single `role="status"` `aria-live="polite"` region, which is empty again after its timer; the notice region exists in the layout before any action and is announced without moving focus (AC 45, door 6)
Proof: `npm --prefix web test -- 'src/routes/(app)/page.test.ts' -t 'creates a subject'`
Proof: `npm --prefix web test -- 'src/routes/(app)/layout.test.ts' -t 'carries one polite notice region'`

**C54** - The arrangement of T-05 in each of its four states, and of M-01, read in document order by `arrangement()`, is exactly the sequence drawn in `docs/wireframes.md`; every declaration of colour, font size, font weight, radius and spacing added to `app.css` for the list, the search field and the notice, and in T-05, T-06 and the three new components, is a `var(--…)` token with no literal value, and the row actions take the full width on a narrow screen (AC 46, AC 55, "Tela estreita")
Proof: `npm --prefix web test -- 'src/routes/(app)/page.test.ts' -t 'follows the wireframe drawing'`
Proof: `npm --prefix web test -- 'src/lib/styles/tokens.test.ts' -t 'subject screens use only tokens'`
Proof: `npm --prefix web test -- 'src/lib/styles/tokens.test.ts' -t 'the list and notice blocks declare only tokens'`

**C55** - T-05, M-01 and T-06 pass the front-end's own gates and the `web-design-guidelines` review recorded in `verification.md` leaves no finding open; no bordered variant added to `app.css` hides its own `:focus-visible` ring (AC 47, AC 56, lesson L-002)
Proof: `npm --prefix web run lint`
Proof: `npm --prefix web run check`
Proof: `npm --prefix web test -- src/lib/styles/tokens.test.ts -t 'button variants keep the focus ring'`

**C56** - Screenshots at 1440 x 900 of all nine states the checks above name - T-05 loading, T-05 empty, T-05 list, T-05 failure, T-05 search without result, M-01 create empty, M-01 saving, M-01 name taken, T-05 with the notice - are captured in DEV, each a non-empty PNG, all nine different from one another, the transient ones held by a preload script that stubs `fetch`; each shot ends by requiring a selector only its own state renders (AC 46, lessons L-004, L-005)
Proof: `tests/dev/dev_env_test.sh web_subject_screens`

### S5 - Screen T-06 · shares S4's files

**C57** - While `GET /api/subjects/{subject_id}` is pending, T-06 shows its loading state and no name, and the request is sent exactly once (AC 48)
Proof: `npm --prefix web test -- 'src/routes/(app)/disciplinas/[subject_id]/page.test.ts' -t 'shows the loading state'`

**C58** - When the route answers `200`, T-06 shows "< Disciplinas" linking to `/`, the subject's name as the page heading, and a "⋯" menu whose only entry is "Renomear"; no PDF, session, "Praticar" or history block is rendered, since those arrive with items 0011, 0014, 0017, 0019 and 0023 (AC 49)
Proof: `npm --prefix web test -- 'src/routes/(app)/disciplinas/[subject_id]/page.test.ts' -t 'shows the subject'`

**C59** - When the route answers `404 not_found`, T-06 shows "Não encontrado" and a link back to `/`, renders no name and no "⋯" menu, and shows nothing that distinguishes a subject of another student from one that never existed (AC 50)
Proof: `npm --prefix web test -- 'src/routes/(app)/disciplinas/[subject_id]/page.test.ts' -t 'shows not found'`

**C60** - When the route answers `500`, and when `fetch` rejects, T-06 shows "Não foi possível carregar" and a "Tentar de novo" button whose activation sends the request again and then shows the name; a `401` renders neither name nor actions and calls `loadPage` with `/entrar?next=%2Fdisciplinas%2F<id>` (AC 51, `Observable`: unauthorised)
Proof: `npm --prefix web test -- 'src/routes/(app)/disciplinas/[subject_id]/page.test.ts' -t 'retries after a failure'`
Proof: `npm --prefix web test -- 'src/routes/(app)/disciplinas/[subject_id]/page.test.ts' -t 'renders nothing when unauthenticated'`

**C61** - Choosing "Renomear" opens M-01 titled "Renomear" with the "Nome" field holding the current name and the focus, so the same component serves both screens (AC 52, door 5)
Proof: `npm --prefix web test -- 'src/routes/(app)/disciplinas/[subject_id]/page.test.ts' -t 'opens M-01 to rename'`

**C62** - When the rename answers `200`, T-06 closes M-01, shows the new name in the heading, and writes "Disciplina renomeada" into the layout's notice region; when it answers `409` or `422`, M-01 stays open with the message of C51 and the heading still shows the old name (AC 53, AC 54, door 6)
Proof: `npm --prefix web test -- 'src/routes/(app)/disciplinas/[subject_id]/page.test.ts' -t 'renames the subject'`

**C63** - The arrangement of T-06 in each of its four states, read by `arrangement()`, is exactly what `docs/wireframes.md` draws for the blocks this item delivers (AC 55)
Proof: `npm --prefix web test -- 'src/routes/(app)/disciplinas/[subject_id]/page.test.ts' -t 'follows the wireframe drawing'`

**C64** - Screenshots at 1440 x 900 of the four states of T-06 - loading, ready, not found, failure - and of M-01 opened to rename are captured in DEV, each a non-empty PNG, all five different, each requiring a selector only its own state renders (AC 55, lessons L-004, L-005)
Proof: `tests/dev/dev_env_test.sh web_subject_detail_screens`

## Coverage

| Set (size) | Member -> proof | Unproven |
| --- | --- | --- |
| `GET /api/subjects` statuses (3) | `200` C18 · `400` C24 · `401` C29 | - |
| `POST /api/subjects` statuses (6) | `201` C7 · `400` C15 · `401` C14 · `403` C16 · `409` C10 · `422` C8 C9 | - |
| `GET /api/subjects/{subject_id}` statuses (3) | `200` C31 · `401` C14 · `404` C32 | - |
| `PATCH /api/subjects/{subject_id}` statuses (7) | `200` C34 · `400` C37 · `401` C14 · `403` C16 · `404` C38 · `409` C36 · `422` C37 | - |
| Landing doors (6) | 1 C3 C4 C5 C11 C30 · 2 C18 C22 C23 C25 · 3 C26 C30 · 4 C39 · 5 C48 C49 C50 C61 · 6 C53 C62 | - |
| `Relations` constraints relied on (3) | `subjects.user_id` cascade to `users` C3 C40 · `(user_id, name_key)` unique C3 C10 C11 · `name_key` generated, never written C3 C5 C7 | - |
| name validation outcomes (5) | empty C6 C8 · whitespace only C6 C8 · 1 character C6 · 100 code points C6 C9 · 101 code points C6 C9 | - |
| name duplicate forms (4) | same text C10 · different case C10 · without accents C10 · decomposed (NFD) C10 | - |
| cursor rejection reasons (5) | not base64url C23 C24 · not the cursor object C23 C24 · id not a uuid C23 C24 · empty string C23 · `q` mismatch C23 C25 | - |
| `limit` values (6) | absent -> 50 C21 · 2 C20 · 3 C20 · 0 -> 1 C21 · -1 -> 1 C21 · 101 -> 100 C21 | - |
| search cases (8) | one term C26 · two terms C26 · reversed order C26 · without accents C26 · different case C26 · part of a word C26 · a term that excludes C26 · no match C27 | - |
| `q` edge values (2) | only whitespace C27 · another student's match C28 | - |
| rename outcomes (5) | a new free name C34 · its own `name_key` C35 · another subject's `name_key` C36 · an invalid name C37 · another student's id C38 | - |
| contract operations with an id (2) | `GET /subjects/{subject_id}` C39 · `PATCH /subjects/{subject_id}` C39, both from the contract walk that fails on an unregistered one | - |
| tables the account deletion empties (5) | `users` C40 · `sessions` C40 · `password_resets` C40 · `login_attempts` by email C40 · `subjects` C40 | - |
| T-05 states (6) | loading C43 · empty C45 · list C46 · failure C44 · search without result C47 · next page loading C48 | - |
| M-01 states (7) | empty, action disabled C49 · in flight C49 · field error C51 · name taken C51 · failure that is not the field C52 · success C53 C62 · cancelled C50 | - |
| T-06 states (5) | loading C57 · ready C58 · not found C59 · failure C60 · unauthorised C60 | - |
| screen states with a screenshot (14) | T-05 loading C56 · T-05 empty C56 · T-05 list C56 · T-05 failure C56 · T-05 search empty C56 · M-01 create empty C56 · M-01 saving C56 · M-01 name taken C56 · T-05 notice C56 · T-06 loading C64 · T-06 ready C64 · T-06 not found C64 · T-06 failure C64 · M-01 rename C64 | - |
| interface review (3) | the wireframe arrangements and the tokens C54 C63 · `web-design-guidelines`, lint and types C55 · the notice as a live region C53 | - |
| startup config: the subject service (2 assemblies) | `cmd/api` C17 · the HTTP test harness C17 | - |
| secrets this feature must not log (3) | the typed name C42 · the search term C42 · the session token C42 | - |

- Claims naming a status code, route or response shape: C1, C7, C8, C9, C10, C13, C14, C15, C16,
  C18 to C22, C24 to C29, C31 to C38, C41 - each has a proof that crosses the HTTP boundary
- The pure rules are proven at their own layer and crossed at the boundary: the name rules C6 and
  C8/C9, the cursor codec C23 and C24/C25, the duplicate C12 and C10
- The index use of C30 is asserted at the database, which is the only level where a plan is
  observable; the behaviour it protects is C18 and C26

## Test policy

ADR-0017 answers the first question for this feature - the name normalisation and the cursor are
unit-tested, everything that touches PostgreSQL runs against a real one - and leaves the second
open: how much of a decision's input space a proof must assert. These are 0008's rows, unchanged,
plus one for the paginated list, which is the first decision this repository has in a front-end
component rather than in a screen.

| Code | Required proofs | Coverage expectation |
| --- | --- | --- |
| Pure rule (`domain/subject`, the cursor codec) | one unit test, no database | one asserted case per rule and per boundary value |
| Decides, against the database (`app/subject`) | one integration test against PostgreSQL 18 **and**, where a route reaches it, one crossing the HTTP boundary | one asserted case per outcome at the use case; the boundary proves the status and body once per outcome a request can reach |
| Entry point that decides nothing (the four handlers) | one at the boundary | accepted input, each rejected input, each error path |
| A constraint or an index the database enforces | one integration test that exercises it, plus a schema test asserting its definition | every constraint of the door's literal shape; for an index, the plan of the statement that must use it |
| Screen | one Vitest + `jsdom` test per screen, plus the DEV screenshots | one asserted case per state of the plan's `Observable`, one arrangement test per drawing |
| Front-end component that decides (the paginated list) | one test of its own, independent of any screen, plus one through the screen that uses it | one asserted case per branch: a page to fetch, no page left, a repeated visibility report |

Evidence:

- `domain/subject`: trim, empty, whitespace-only, 100 and 101 code points -> 5 cases, 4 branch
  points -> pure rule
- the cursor codec: encode, decode, 5 rejection reasons -> 7 cases, 6 branch points -> pure rule
- `app/subject`: create free name, create duplicate, create race, list first page, list with a
  cursor, list with `q`, get own, get another's, rename to a free name, rename to its own key,
  rename to another's key -> 11 outcomes, 9 branch points -> decides, reached across a boundary
- the four handlers: map a domain error to a status and a resource to a body, no conditional of
  their own -> entry points
- `postgres/subjects.go`: forwards the `sqlc` calls, with the keyset predicate and the search
  predicate in SQL -> instrumentation in Go, but its SQL decides, which is why C22, C26 and C30
  assert at the database
- the paginated list piece: fetch or not, append, stop at a null cursor, ignore a second
  visibility report -> 4 branches -> decides
- closest analogue in the repo: `app/account` login limit and redemption (0006 C17, 0007 C19),
  proven case by case at the use case and once at the boundary; `web/src/lib/api/errors.ts` and
  `auth/next.ts` are the precedent for a `lib` unit proven on its own

Cost: 2 unit test files, 11 subtests at the use case, 24 at the HTTP boundary, 3 migration and
constraint tests, 4 screen and component test files, 3 DEV functions. Without the last row, the
paging of three screens would be proven only by whichever screen happened to scroll.

## Swept

- validation: C6, C8, C9 (the name), C21 (`limit`), C23, C24 (the cursor), C33 (the path id)
- failure modes: C44, C52, C60 (the screens when a request fails), C15 (a malformed body); a PostgreSQL failure rolls back and answers `500`, already proven by `TestUnitOfWorkErrorRollsBack`
- idempotency: C35 - renaming to the same name answers `200` and changes nothing else; a repeated create is not idempotent by design and answers `409` (C10), which C12 proves under a race
- authorization: C14, C29 (no session, and the contract-driven walk), C16 (cross-origin), C32, C38, C39 (another student's id is `404`); existing - the `authenticate` middleware of 0006
- concurrency: C12 - twenty creates of the same name leave one row; the unique index decides, not the application's prior read
- data lifecycle: C40 - a subject leaves with the account through the cascade; deleting one subject on its own is item 0014, and no subject expires (RNF-23 has no TTL for it)
- dependency failure: n/a - this path touches only PostgreSQL. There is no second dependency in it: no storage, no queue, no mail, no AI
- state transitions: n/a - a subject has no status column. It exists or it does not, and its only mutation is the name (C34, C35, C36)
- observability: C42 - the typed name, the search term and the session token stay out of the logs and spans; every request is already a span and every query a span through `otelpgx` (ADR-0015), and this item adds no metric

## Handoff

- S1 to S3 = ~200 KB / 4 = ~50k, all in `api` plus `openapi.yaml`; S4 and S5 enter `web` at ~88k
  in all, under the 150k budget - **one builder**, no cut
- Files counted for S1 to S3: `openapi.yaml` 11.8 KB, `http/api.gen.go` 54.8, `http/accounts_test.go`
  27.4, `web/lib/api/schema.d.ts` 15.8, `http/account_deletion_test.go` 9.4, `postgres/users.go` 6.0
  (as the sibling to copy), `app/ports.go` 4.3, `postgres/unit_of_work.go` 3.0,
  `testsupport/owned.go` 2.6, `postgres/queries/users.sql` 2.3, and the new files estimated from
  their siblings: `migrations/00005_subjects.sql` ~1.5, `migrations/subjects_test.go` ~6,
  `domain/subject/subject.go` ~3 + test ~5, `app/subject/` ~6 + test ~10, `postgres/subjects.go` ~5
  + `queries/subjects.sql` ~2 + `db/subjects.sql.go` ~8, `http/subjects.go` ~6 +
  `http/subjects_test.go` ~20
- Files counted for S4 and S5: `docs/wireframes.md` 45.7 KB, `tests/dev/dev_env_test.sh` 40.5,
  `lib/styles/app.css` 8.6, `lib/styles/tokens.test.ts` 4.2, `(app)/+layout.svelte` 2.9,
  `(app)/layout.test.ts` 3.1, and the new files estimated from `conta/`: `(app)/+page.svelte` ~8 +
  `page.test.ts` ~10, `disciplinas/[subject_id]/+page.svelte` ~5 + `page.test.ts` ~8,
  `lib/components/` ~10 + tests ~8
