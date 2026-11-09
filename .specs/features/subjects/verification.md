# Subjects verification

**Verdict**: PASS
**Profile**: standard
**Diff range**: 7af0001..cdaf632 (round 1: 7af0001..26c46b5 · round 2 fix: 26c46b5..8ccb67f · round 3 fix: 8ccb67f..cdaf632)
**Round**: 3 - scoped
**Verifier**: independent sub-agent (author != verifier)

Round 1 returned FAIL on four checks, two unmet `Test policy` rows, four unproven `Coverage`
members plus a set with no row at all, and one surviving mutant. Round 2 closed all of those and
returned FAIL on one remaining item: `q.maxLength: 100` was declared in the contract and not
enforced. Round 3's fix closes it, and **every row of this report is now clean**.

Scope, as `verify.md` sets it: the fix diff `8ccb67f..cdaf632` plus the one round-2 verdict that was
not PASS. Everything else is carried forward and says so. **Proofs re-ran in full at `cdaf632`** -
four Go packages first came back `(cached)`, so I re-ran them with `-count=1` to make them execute
against this commit rather than report round 2's result. Citations in the two files the fix touched
(`subjects_test.go`, `[subject_id]/page.test.ts`) were refreshed, because the line numbers moved.

Step 1 (`ui`) does not run: `checks.md` declares `standard` and names `docs/wireframes.md` plus
`web/src/lib/styles/app.css` as the binding visual source, not Figma. There is therefore no
`## Binding sources` section. Those sources remain the **authority** for the `## Coverage` recompute.

## What round 3 changed, and what it proves

| Commit | Change | Verified |
| --- | --- | --- |
| `3344bdd` | `q`'s `maxLength: 100` removed from the schema and moved into its description, with the same reasoning `1e65175` used for `limit`; a case added to `TestListSubjects/search_edges` asserting a 250-character `q` is accepted and matches nothing | `openapi.yaml` recomputed: **no query parameter of the subjects paths declares any schema constraint any more** (`maxLength`/`minimum`/`maximum` → none in `/subjects` and `/subjects/{subject_id}`; `Limit` → none; `Cursor` → `maxLength` only). The behaviour is now pinned by an assertion, and a mutant proves it (F2 below) |
| `17656f0` | the notice assertion the round-2 merge dropped, restored in the refusal loop of `'renames the subject'`, with a `notice.clear()` because the notice is module state | Restored at `[subject_id]/page.test.ts:181`, and **live**: re-injecting the fault made it fail with `expected 'Disciplina renomeada' to be ''` (F1 below). The author's diagnosis is right - without the clear at `:155` the successful half's notice leaks into the loop and the assertion measures the leftover instead of the refusal's silence |
| `cdaf632` | `docs/backlog/README.md` marks item 0009 `[x]` | Present. `CLAUDE.md` requires the pull request that implements a backlog item to mark it done in that same pull request, so this riding along is the rule being followed, not scope creep |

## Proofs run - all re-run in full at cdaf632

| Target | Invocation | Result |
| --- | --- | --- |
| Go, six packages, one invocation | `go -C api test ./internal/adapters/in/http ./migrations ./internal/domain/subject ./internal/adapters/out/postgres ./internal/app/subject ./cmd/api -run '^(TestPublicOperations&#124;TestCreateSubject&#124;TestContractSecurity&#124;TestCrossOrigin&#124;TestListSubjects&#124;TestGetSubject&#124;TestUpdateSubject&#124;TestContractIsolation&#124;TestAccountDeletionLeavesNoRow&#124;TestSecretsNotInTelemetry&#124;TestSubjectsMigrationSchema&#124;TestSubjectsMigrationDown&#124;TestSubjectsMigrationConstraints&#124;TestValidateName&#124;TestConstraints&#124;TestSubjectListUsesIndex&#124;TestCreate&#124;TestCursor&#124;TestOptionsCarrySubjects&#124;TestList&#124;TestGet&#124;TestRename)$' -v` | exit 0, 79 `--- PASS` lines, 0 failures; every named test and subtest printed individually |
| Go, the four packages that reported `(cached)` | the same `-run` set with `-count=1` over `./migrations ./internal/domain/subject ./internal/adapters/out/postgres ./internal/app/subject` | exit 0, all executed rather than cached: `TestSubjectsMigration*` 3, `TestValidateName`, `TestConstraints` 2, `TestSubjectListUsesIndex` 2, `TestCursor` 9, `TestCreate` 3, `TestList` 5, `TestGet` 2, `TestRename` 5 - all PASS |
| Web, whole suite, verbose | `npm --prefix web test -- --reporter=verbose` (Node 24) | 15 files, **87 passed, 0 failed** |
| Web gates | `npm --prefix web run lint`; `npm --prefix web run check` | exit 0; 370 files, 0 errors, 0 warnings |
| DEV, four functions, one at a time | `tests/dev/dev_env_test.sh generated_code_up_to_date`, `… exec_subjects_api`, `… web_subject_screens`, `… web_subject_detail_screens` | `PASS:` for each. `generated_code_up_to_date` passes **after** the second contract change, so the regeneration is real; 14 PNGs in `/tmp/ia-study-shots`, none under 1 KB |

Every test named in a proof was located with `rg -n` before being trusted, so no filter passed by
matching nothing.

## Checks

Rows marked `carried from <sha>` were PASS in the round named and the later fixes could not touch
their claim; their proofs still re-ran at `cdaf632`, and citations were refreshed where the file
moved. Rows marked `re-verified at cdaf632` are the ones this round's diff reached.

| Check | Claim | Proof run | Evidence | Result |
| --- | --- | --- | --- | --- |
| C1 | the contract declares the four operations: `operationId`s, bodies exactly `{ name }` required, exactly the `Surface` statuses, none public | `-run '^TestPublicOperations$'` exit 0 | `api/internal/adapters/in/http/accounts_test.go:535` `openapi3.NewLoader().LoadFromFile(contractPath)`; the four-row table at `:538-548`; settled at `:560` `if op.OperationID != want.id`, `:569` `if !slices.Equal(codes, want.codes)`, `:592` `if !slices.Equal(props, []string{"name"})`, `:595` the `Required` check, `:573` no body on the readers; non-public at `:500` `if !slices.Equal(public, want)` | PASS (carried from 8ccb67f) |
| C2 | the generated Go and TS match the committed contract | `tests/dev/dev_env_test.sh generated_code_up_to_date` → `PASS` | `tests/dev/dev_env_test.sh:449` `scripts/check-generated.sh &#124;&#124; fail …`; `:463` the anti-vacuity companion. Re-ran after `3344bdd` changed `openapi.yaml`, which is what keeps C1's file→code chain closed | PASS (re-verified at cdaf632) |
| C3 | the `subjects` schema, the generated `STORED` `name_key`, the immutable wrapper, the unique constraint, the index, the cascade | `-run '^TestSubjectsMigrationSchema$'` exit 0 (`-count=1`) | `api/migrations/subjects_test.go:20` the column list; `:37` the generation expression; `:41` `attgenerated = 's'`; `:47` `provolatile … want i`; `:52` `wantCons` incl. the unique and the cascade FK; `:67` `wantIdx := []string{"subjects (user_id, name_key, id)"}` | PASS (carried from 26c46b5) |
| C4 | down drops the table and the function, leaves the account tables, up rebuilds | `-run '^TestSubjectsMigrationDown$'` exit 0 (`-count=1`) | `subjects_test.go:86`, `:90`, `:94`, `:101` | PASS (carried from 26c46b5) |
| C5 | the `CHECK`s refuse untrimmed/empty/101, accept 100; `name_key` is never writable | `-run '^TestSubjectsMigrationConstraints$'` exit 0 (`-count=1`) | `api/migrations/subjects_test.go:134-136` the three `refused(…)`; `:137` 100 accepted; `:146`/`:150` the `INSERT` and `UPDATE` writing `name_key` must error | PASS (carried from 26c46b5) |
| C6 | the name rules over the boundary values, in code points | `-run '^TestValidateName$'` exit 0 (`-count=1`) | `api/internal/domain/subject/subject_test.go:18-27` the case table; `:31` `got != c.want`; `:34` `!errors.Is(err, c.err)` | PASS (carried from 26c46b5) |
| C7 | `POST` with a padded name → `201`, body exactly `{id,name}` with a UUIDv7, `name_key` folded | `-run '^TestCreateSubject/created$'` exit 0 | `api/internal/adapters/in/http/subjects_test.go:142` `r.code != 201`; `:41` (helper) the exact key set; `:47` the UUIDv7 version nibble; `:157` `nameKey != "gestao e qualidade de software"` | PASS (carried from 8ccb67f) |
| C8 | `{}`, `""`, `"   "` → `422 validation_failed`, errors exactly `[{name,required}]`, no row | `-run '^TestCreateSubject/name_required$'` exit 0 | `subjects_test.go:165` `checkNameError(…, Required)`; the helper at `:21-23`; `:167` no row | PASS (carried from 8ccb67f) |
| C9 | 101 characters → `422 too_long`, no row; 100 accented → `201` | `-run '^TestCreateSubject/name_too_long$'` exit 0 | `subjects_test.go:176` `checkNameError(t, "101 characters", …, TooLong)`; `:177` no row; `:182` the 100 `ç` must answer `201` | PASS (carried from 8ccb67f) |
| C10 | the same `name_key` in four forms → `409 subject_name_taken`, one row | `-run '^TestCreateSubject/name_taken$'` exit 0 | `subjects_test.go:199` `checkProblem(t, name, r, 409, SubjectNameTaken)` over the four names incl. NFD; `:202` `want 1` | PASS (carried from 8ccb67f) |
| C11 | the constraint maps to `subject.ErrNameTaken` and the index raises it through the `UnitOfWork` | `-run '^TestConstraints/subjects_user_id_name_key_key$'` exit 0 (`-count=1`) | `api/internal/adapters/out/postgres/constraints_test.go:37` the map entry; `:60` `!errors.Is(err, subject.ErrNameTaken)`; `:63` one row | PASS (carried from 26c46b5) |
| C12 | 20 concurrent creates released by a closed channel → 1 row, 19 refusals | `-run '^TestCreate/concurrent$'` exit 0 (`-count=1`) | `api/internal/app/subject/subject_test.go:147` `if won != 1 &#124;&#124; taken != tries-1`; `:150` one row; `:134` `close(start)` | PASS (carried from 26c46b5) |
| C13 | two students, the same name, both `201`, each sees only their own | `-run '^TestCreateSubject/per_student$'` exit 0 | `subjects_test.go:57` (helper) the create must be `201`; `:214` `want only their own subject` | PASS (carried from 8ccb67f) |
| C14 | no / unknown cookie → `401`, no row; the contract walk classifies all four as needing a session | `-run '^TestContractSecurity$'`, `-run '^TestCreateSubject/unauthenticated$'` exit 0 | `subjects_test.go:224` `checkProblem(…, 401, Unauthenticated)`; `:226` no row; the walk at `accounts_test.go:468` `if !op.public && !unauthenticated` over every contract operation | PASS (carried from 8ccb67f) |
| C15 | an unparseable body and `{"name":42}` → `400 malformed_request`, no row | `-run '^TestCreateSubject/malformed$'` exit 0 | `subjects_test.go:235` `checkProblem(…, 400, MalformedRequest)`; `:237` no row | PASS (carried from 8ccb67f) |
| C16 | both writers with `Sec-Fetch-Site: cross-site` and with a foreign `Origin` → `403 cross_origin_request`, nothing written | `-run '^TestCrossOrigin$'` exit 0, `--- PASS: TestCrossOrigin/subjects` printed | `accounts_test.go:635` `t.Run("subjects", …)`; `:639` the loop over both headers; `:641` the `POST` and `:643` the `PATCH`, each `403, CrossOriginRequest`; `:646` nothing written; `:649` nothing renamed | PASS (carried from 8ccb67f) |
| C17 | the subject service is built once, reached by both assemblies; Options without it fail at startup | `-run '^TestOptionsCarrySubjects$'`, `-run '^TestCreateSubject/created$'` exit 0 | `api/cmd/api/main.go:59` `subjects := subject.New(uow)`, `main.go:62` `Subjects: subjects`, validated at `main.go:85`; the harness at `accounts_test.go:56`; refusal at `api/cmd/api/main_test.go:134` and `:146` | PASS (carried from 26c46b5) |
| C18 | `200` with exactly `items`/`next_cursor`, each item exactly `id`/`name`, ordered by `name_key` then `id`, null cursor on the last page | `-run '^TestListSubjects/ordered$'` exit 0 | `subjects_test.go:108` `want exactly items and next_cursor` and `:120` `want exactly id and name`, both in the `list` helper so every list subtest carries them; order at `:252-258`; the null cursor at `:258` | PASS (carried from 8ccb67f) |
| C19 | no subject → `200`, `items` an empty array, null cursor | `-run '^TestListSubjects/empty$'` exit 0 | `subjects_test.go:271` - the raw body must contain the literal `"items":[]` (an empty array, never null), asserted with `!strings.Contains(got, ...)`; the null cursor is asserted on the `h.list` call that follows | PASS (carried from 8ccb67f) |
| C20 | `limit=2` → 2 + a cursor; `limit=3` → 3 + no cursor | `-run '^TestListSubjects/limit$'` exit 0 | `subjects_test.go:284` `len(two.Items) != 2 &#124;&#124; two.NextCursor == nil`, and the `limit=3` branch below | PASS (carried from 8ccb67f) |
| C21 | no `limit` → 50; `0`, `-1`, `101` → 1, 1, at most 100; never `422` | `-run '^TestListSubjects/limit_bounds$'` exit 0 | `subjects_test.go:297` `got != 50`; the `?limit=0`/`?limit=-1` loop and the `?limit=101` case below; `h.list` fatals on any status but `200`. Standing checks-precision note: the claim says 51 subjects where the fixture seeds 101, which the `limit=101` case needs - the assertion is stronger than the claim | PASS (carried from 8ccb67f) |
| C22 | the cursor walk returns each subject once in order, 6 pages asserted, prefix-sharing and >50-character-divergent names in the fixture | `-run '^TestListSubjects/pages$'` exit 0 | `subjects_test.go:333` `if pages != 6`; `:337` `want 54`; `:342` the repeat guard; `:346` `!slices.Equal(seen, whole.names())`. Standing checks-precision note: the claim says 51 where the fixture is 54 | PASS (carried from 8ccb67f) |
| C23 | the codec round-trips and refuses the five reasons incl. a `q` mismatch both ways | `-run '^TestCursor$'` exit 0 (`-count=1`) | `api/internal/app/subject/cursor_test.go:24` the round trip; `:49` `!errors.Is(err, ErrInvalidCursor)` over the six-entry map at `:40-47`; `:62`/`:65`/`:68` the three mismatch directions; `:72` the retyped spacing | PASS (carried from 26c46b5) |
| C24 | three bad cursors → `400 invalid_cursor` | `-run '^TestListSubjects/invalid_cursor$'` exit 0 | `subjects_test.go:362` `checkProblem(t, label, r, 400, InvalidCursor)` over the four-entry `bad` map | PASS (carried from 8ccb67f) |
| C25 | a cursor of `q=gestao` → `400` without `q` or with `q=redes`, `200` replayed with `q=gestao` | `-run '^TestListSubjects/cursor_bound_to_q$'` exit 0 | `subjects_test.go:382` `checkProblem(…, 400, InvalidCursor)` over both; `:385` the replay must be `200` | PASS (carried from 8ccb67f) |
| C26 | every term required, any order, part of a word, case- and accent-insensitive | `-run '^TestListSubjects/search$'` exit 0 | `subjects_test.go:395-402` the `cases` map; `:409` `!slices.Equal(got, want)` | PASS (carried from 8ccb67f) |
| C27 | `q=zzz` → `200` empty + null cursor; `q=%20%20` answers exactly what no `q` answers, including the same `next_cursor` | `-run '^TestListSubjects/search_edges$'` exit 0 | **Re-verified at cdaf632 - the subtest gained a case.** `subjects_test.go:421` `q=zzz` empty; `:430` the whitespace `q` equals no `q`; `:433` the anti-vacuity `t.Fatal("the fixture fits in one page, so the next_cursor comparison would prove nothing")`; `:435-436` the cursors compared **by value**; `:440` the `LIKE`-metacharacter case; and new at `:443-446` `if got := h.list(t, token, "?q="+strings.Repeat("a", 250)).names(); len(got) != 0 { t.Errorf("a 250-character q: %v, want nothing", got) }` | PASS |
| C28 | another student's matching subject absent; 2 items while the database holds 4 | `-run '^TestListSubjects/per_student$'` exit 0 | `subjects_test.go:458` `want her 2 subjects`; `:461` `want 4`; `:465` the cross-student search finds nothing | PASS (citations refreshed) |
| C29 | `GET /api/subjects` with no cookie → `401 unauthenticated` | `-run '^TestListSubjects/unauthenticated$'` exit 0 | `subjects_test.go:472` `checkProblem(t, label, h.send(t, "GET", "/api/subjects", "", token, nil), 401, Unauthenticated)` over both cookie cases | PASS (citations refreshed) |
| C30 | the list and the search both use an index, by `EXPLAIN` on the `sqlc` statement with `enable_seqscan` off | `-run '^TestSubjectListUsesIndex$'` exit 0, both subtests (`-count=1`) | `api/internal/adapters/out/postgres/subjects_test.go:51` the `Seq Scan on subjects` refusal; `:60` `if !used` over the two index names; `:81` `"EXPLAIN "+db.ListSubjectsSQL`; `:78` `SET enable_seqscan = off` | PASS (carried from 26c46b5) |
| C31 | own id → `200`, body exactly `id` and `name` | `-run '^TestGetSubject/own$'` exit 0 | `subjects_test.go:488` `checkSubjectBody(…); got != id`, whose `:41` asserts the exact key set | PASS (citations refreshed) |
| C32 | another student's id and an unused uuid → `404 not_found`, byte-identical apart from `request_id` | `-run '^TestGetSubject/not_found$'` exit 0 | `subjects_test.go:499` `checkProblem(t, "another student's subject", ofOther, 404, NotFound)` and the unknown-id call after it; `:505` `if a != b` with both `RequestId` blanked | PASS (citations refreshed) |
| C33 | `GET /api/subjects/not-a-uuid` → `400 malformed_request` | `-run '^TestGetSubject/bad_id$'` exit 0 | `subjects_test.go:514` `checkProblem(t, "not a uuid", r, 400, MalformedRequest)` | PASS (citations refreshed) |
| C34 | `PATCH` with a new name → `200` + the updated body; `id` and `created_at` kept, `name`/`name_key` changed | `-run '^TestUpdateSubject/renamed$'` exit 0 | `subjects_test.go:534` the id round-trip; `:543` `stored %q / %q`; `:546` `t.Errorf("created_at changed: …")` | PASS (citations refreshed) |
| C35 | renaming to its own `name_key`, and to the identical text, both `200` | `-run '^TestUpdateSubject/own_name_key$'` exit 0 | `subjects_test.go:558` `checkSubjectBody(t, "own name_key", r, "Gestão")`; the identical-text repeat below must answer `200` | PASS (citations refreshed) |
| C36 | renaming to another subject's `name_key` → `409`, both names unchanged | `-run '^TestUpdateSubject/name_taken$'` exit 0 | `subjects_test.go:571` `checkProblem(t, "the other subject's name", r, 409, SubjectNameTaken)`; `:573` `want both names unchanged` | PASS (citations refreshed) |
| C37 | `PATCH` with `{}`, `"   "` and 101 characters → the same `422` bodies as C8/C9, nothing changed | `-run '^TestUpdateSubject/validation$'` exit 0 | `subjects_test.go:582` `checkNameError(t, body, h.send(t, "PATCH", …), Required)`; `:585` the `TooLong` case through the same helper; `:597` `want the name unchanged`. The subtest also carries the PATCH `400` assertions at `:589` and `:592` (`checkProblem(…, 400, MalformedRequest)` for a non-uuid path and two malformed bodies), which close that Coverage member. Standing checks-precision note: C37's claim text still does not name them | PASS (citations refreshed) |
| C38 | another student's id → `404` with a valid and an invalid body, so ownership precedes validation | `-run '^TestUpdateSubject/other_student$'` exit 0 | `subjects_test.go:613` `checkProblem(t, label, r, 404, NotFound)` over the three bodies; `:616` bob's subject unchanged | PASS (citations refreshed) |
| C39 | the contract walk covers every `{*_id}` operation, asserts ≥2, fails by name on an unregistered one | `-run '^TestContractIsolation$'` exit 0 | `subjects_test.go:665` `checkProblem(t, key+" with another student's id", r, 404, NotFound)`; `:653` and `:661` the two naming `t.Errorf`; `:668` `if found < 2 { t.Fatalf("the contract walk found %d operations with an id, want at least the two of item 0009") }` | PASS (citations refreshed) |
| C40 | `OwnershipPath` holds `subjects`, the fixture creates one, the count is 0 after the deletion and the other student's survives | `-run '^TestAccountDeletionLeavesNoRow$'` exit 0 | `api/internal/testsupport/owned.go:59` `"subjects": "user_id = $1::uuid"`; fixture `api/internal/adapters/in/http/account_deletion_test.go:216`; `:183` 0 rows after, `:186` the other student's survive; `:170` the anti-vacuity guard | PASS (carried from 26c46b5) |
| C41 | in DEV: create, duplicate `409`, accent-free search, `limit=1` cursor walk, rename, read back, `404` for the other student | `tests/dev/dev_env_test.sh exec_subjects_api` → `PASS` | `tests/dev/dev_env_test.sh:917` the trimmed name; `:923` `[ "$code" = 409 ]`; `:933` the search finds `$id`; `:947` `= 2` with the repeat guard at `:943`; `:953`/`:957` the rename and read-back; `:959`/`:962` the two `404`s; `:964` the subject survives | PASS (re-run at cdaf632) |
| C42 | the typed name, the search term and the session token in no span and no log; fails on empty output | `-run '^TestSecretsNotInTelemetry$'` exit 0 | `accounts_test.go:785-797` the four subject requests; `:813` `secrets := []string{…, typedName, searchTerm}`; `:815` `if logs == "" { t.Fatal("no log output: the check would pass vacuously") }`; `:820` the span-count floor; the four `strings.Contains` loops below | PASS (carried from 8ccb67f) |
| C43 | T-05 pending shows waiting rows and no row, request sent once | `-t 'shows the loading state'` passed | `web/src/routes/(app)/page.test.ts:40` `expect(waitingRows()).toBeGreaterThan(0)`; `:41` no link; `:42`/`:47` `toHaveLength(1)` | PASS (carried from 8ccb67f) |
| C44 | a `500` and a rejected `fetch` → the message + a working retry | `-t 'retries after a failure'` passed | `page.test.ts:57` `toBe('Não foi possível carregar')`; `:58` no link; `:62` `toHaveLength(2)` | PASS (carried from 8ccb67f) |
| C45 | the three steps, "+ Criar primeira disciplina", no search field | `-t 'invites the first subject'` passed | `page.test.ts:73-75` the three steps; `:77` no search field; `:78` no "+ Nova disciplina"; `:82-84` the one entry point opens M-01 | PASS (carried from 8ccb67f) |
| C46 | the heading, the create button, the search field, one row per subject linking to the detail, no PDF count or session mark | `-t 'lists the subjects'` passed | `page.test.ts:92` the `h1`; `:97` `expect(rows()).toEqual([...])`; `:100` the `href`; `:105` `not.toMatch(/PDF&#124;sessão/i)` | PASS (carried from 8ccb67f) |
| C47 | typing sends `q` with no cursor; empty → the message + "Limpar busca" restoring the full list | `-t 'searches and clears the search'` passed | `page.test.ts:115` `toBe('?q=redes')`; `:117` the message; `:122` `toBe('')`; `:123` the field emptied; `:125` the full list back | PASS (carried from 8ccb67f) |
| C48 | the sentinel asks for exactly one next page with that cursor **and the same `q`**, waiting rows, appends below, nothing more at a null cursor, incl. a repeated report | `-t 'asks for the next page once'`, `-t 'appends the next page'`, `-t 'appends the next page of a search'` all passed | `page.test.ts:158-160` `const sent = new URL(requests[2].url).searchParams;` `expect(sent.get('q')).toBe('de')`, `expect(sent.get('cursor')).toBe('cursor-1')`; `web/src/lib/components/paginated-list.test.ts:37` `toHaveBeenCalledExactlyOnceWith('c1')`, `:40` waiting rows, `:43` the repeated report; `page.test.ts:135` the cursor, `:138` the order, `:142` nothing more at a null cursor | PASS (carried from 8ccb67f) |
| C49 | both entry points open a modal `dialog` via `showModal`, titled, empty field with focus, "Cancelar" then "Salvar"; disabled while empty and while pending, no second request | `-t 'opens to create'`, `-t 'keeps Salvar disabled'` passed | `web/src/lib/components/subject-name-modal.test.ts:25` `toEqual([dialog])` for `showModal`; `:40` the title; `:43` empty; `:44` the focus; `:48` `toEqual(['Cancelar', 'Salvar'])`; `:57`/`:59`/`:61` the disabled transitions; `:64` disabled while pending; `:70` `toHaveBeenCalledExactlyOnceWith('G')`. Standing checks-precision note: the "each open" clause is settled by sibling proofs (`page.test.ts:82-84`, `:177-178`) C49's list does not name | PASS (carried from 26c46b5) |
| C50 | "Cancelar" and Esc each close, send nothing, next create opens empty | `-t 'cancelling changes nothing'` passed | `subject-name-modal.test.ts:84` `toHaveBeenCalledTimes(1)`; `:85` closed; `:86` `not.toHaveBeenCalled()`; `:93` empty on the next open | PASS (carried from 26c46b5) |
| C51 | the three refusals on the field, dialog open, `aria-invalid`, no request follows | `-t 'shows the refusals'` passed | `subject-name-modal.test.ts:98-100` the three messages; `:109` `aria-invalid` `'true'`; `:110` `description(nameField())`; `:111` open; `:114` one call | PASS (carried from 26c46b5) |
| C52 | a `500` and a rejected `fetch` → a non-empty alert in the dialog, open, nothing on the field, "Salvar" re-enabled | `-t 'shows a failure that is not the field'` passed | `subject-name-modal.test.ts:135` non-empty alert; `:136` open; `:138` no `aria-invalid`; `:139` no field message; `:141` re-enabled | PASS (carried from 26c46b5) |
| C53 | `201` closes M-01, shows and highlights the row, writes "Disciplina criada" into the one polite region, which clears; the region pre-exists and takes no focus | `-t 'creates a subject'`, `-t 'carries one polite notice region'` passed | `page.test.ts:181` the dialog closed; `:184` the row order; `:187` `classList.contains('highlighted')`; `:188` `toBe('Disciplina criada')`; `:192`/`:193` both cleared. Region: `web/src/routes/(app)/layout.test.ts:83` `toHaveLength(1)`; `:84` `'polite'`; `:85` empty first; `:93` focus unmoved | PASS (carried from 8ccb67f) |
| C54 | the arrangement of T-05 in each of its four states **and of M-01** is exactly the drawn sequence; every added declaration is a token; the row actions take the full width on a narrow screen | `-t 'follows the wireframe drawing'`, `-t 'follows the M-01 drawing'`, `-t 'subject screens use only tokens'`, `-t 'the list and notice blocks declare only tokens'` all passed | M-01 at `page.test.ts:267-272` `expect(arrangement(dialog)).toEqual(['h2 Nova disciplina', 'field Nome', 'button-secondary Cancelar', 'button-primary Salvar'])` over the real dialog opened at `:264-266`; T-05's four at `:202`, `:207`, `:222`, `:236`, `:246`; tokens at `web/src/lib/styles/tokens.test.ts:89`/`:90` and `:118`; narrow screen at `:97`/`:98`. Standing note: the M-01 test is not in C54's proof list, since `checks.md` was not changed, but it exists, it ran, and it lives in a file C54 already names | PASS (carried from 8ccb67f) |
| C55 | the three interfaces pass the front-end gates and the `web-design-guidelines` review leaves no finding open; no bordered variant hides its focus ring | `npm --prefix web run lint` exit 0; `npm --prefix web run check` exit 0; `-t 'button variants keep the focus ring'` passed | `eslint .` exit 0; `svelte-check` 370 files 0 errors 0 warnings; `tokens.test.ts:49` the anti-vacuity floor and `:52` `toContain('var(--focus-ring)')`. The review is carried below | PASS (gates re-run at cdaf632) |
| C56 | nine T-05/M-01 states at 1440x900, non-empty, all different, each gated by its own selector | `tests/dev/dev_env_test.sh web_subject_screens` → `PASS` | `tests/dev/dev_env_test.sh:1096` the nine-name `shots_differ`; `:1167` the non-empty and distinct-`cksum` assertions; `tests/dev/screenshot.mjs:42` `width: 1440, height: 900`; the `need(sel, what)` prelude at `dev_env_test.sh:983` | PASS (re-run at cdaf632) |
| C57 | T-06 pending shows its loading state and no name, request sent once | `-t 'shows the loading state'` passed | `web/src/routes/(app)/disciplinas/[subject_id]/page.test.ts:43` `toBe('Carregando…')`; `:45` no heading; `:46`/`:51` `toHaveLength(1)`; `:47` the path | PASS (carried from 8ccb67f) |
| C58 | `200` shows the back link, the name as the heading, a "⋯" menu whose only entry is "Renomear"; no later-item block | `-t 'shows the subject'` passed | `[subject_id]/page.test.ts:60` `href` `'/'`; `:64` `toBe('⋯')`; `:69` `toEqual(['Renomear'])`; `:72` `not.toMatch(/Praticar&#124;Nova sessão&#124;PDFs&#124;Histórico&#124;Retomar/)` | PASS (carried from 8ccb67f) |
| C59 | `404` shows "Não encontrado" and a way back, no name, no menu, nothing distinguishing | `-t 'shows not found'` passed | `[subject_id]/page.test.ts:79` the heading; `:81` no menu; `:82` the back `href`; `:84` `not.toMatch(/outro&#124;permiss&#124;aluno/i)` | PASS (carried from 8ccb67f) |
| C60 | a `500` and a rejected `fetch` → the message + a working retry; a `401` renders nothing and calls `loadPage` with the `next` | `-t 'retries after a failure'`, `-t 'renders nothing when unauthenticated'` passed | `[subject_id]/page.test.ts:93` the message; `:94` no heading; `:98` `toHaveLength(2)`; `:110` `toHaveBeenCalledWith('/entrar?next=%2Fdisciplinas%2F…')`; `:112`/`:113` nothing rendered | PASS (carried from 8ccb67f) |
| C61 | "Renomear" opens M-01 titled "Renomear" with the current name and the focus | `-t 'opens M-01 to rename'` passed | `[subject_id]/page.test.ts:122` the `h2`; `:126` `toBe(subject.name)`; `:127` the focus; `:34` the dialog count | PASS (carried from 8ccb67f) |
| C62 | `200` closes M-01, shows the new name, writes "Disciplina renomeada"; `409`/`422` keep M-01 open with C51's message and the old heading | `-t 'renames the subject'` passed | **Re-verified at cdaf632 - the dropped assertion is restored.** Success half: `[subject_id]/page.test.ts:141` the `PATCH` method and path; `:144` the dialog closed; `:145` the new heading; `:146` `expect(notice.text).toBe('Disciplina renomeada')`. Refusal half, same test, after `:155` `notice.clear()`: `:172` `expect(description(field), message).toBe(message)` over the `409` and `422` at `:156-162`; `:177` the dialog still open; `:178` still titled `'Renomear'`; `:180` `expect(heading().textContent?.trim(), message).toBe(subject.name)`; and **`:181` `expect(notice.text, message).toBe('')`** - the round-2 regression, back and proven live by F1 | PASS |
| C63 | T-06's four arrangements are exactly what the drawing shows for this item's blocks | `-t 'follows the wireframe drawing'` passed | `[subject_id]/page.test.ts:193` `['a Disciplinas', 'p Carregando…']`; `:199` the ready sequence; `:211` the not-found sequence; `:223` `['a Disciplinas', 'button-primary Tentar de novo']` | PASS (citations refreshed) |
| C64 | the four T-06 states plus M-01 opened to rename, at 1440x900, all five different, each gated by its own selector | `tests/dev/dev_env_test.sh web_subject_detail_screens` → `PASS` | `tests/dev/dev_env_test.sh:1159` the five-name `shots_differ`; the M-01 shot's own gate at `:1150-1155`; `screenshot.mjs:42` | PASS (re-run at cdaf632) |

**64 of 64 proven with located evidence.**

## Coverage

Recomputed at `cdaf632` from the authority over each set. `openapi.yaml` changed again, so every row
whose authority it is was recomputed in full rather than carried.

| Set (size) | Recomputed from | Member -> proof | Unproven |
| --- | --- | --- | --- |
| `GET /subjects` statuses (3) | `openapi.yaml:/subjects.get.responses` | `200` C18 · `400` C24 · `401` C29 | - |
| `POST /subjects` statuses (6) | `openapi.yaml:/subjects.post.responses` | `201` C7 · `400` C15 · `401` C14 · `403` C16 · `409` C10 · `422` C8 C9 | - |
| `GET /subjects/{subject_id}` statuses (3) | `openapi.yaml` | `200` C31 · `401` C14 · `404` C32 | - |
| `PATCH /subjects/{subject_id}` statuses (7) | `openapi.yaml` | `200` C34 · `400` `subjects_test.go:589,592` (in C37's proof) · `401` C14 · `403` C16 · `404` C38 · `409` C36 · `422` C37 | - |
| `GET /subjects` declared parameter constraints (1) | the **new** `openapi.yaml`, recomputed mechanically: no query parameter of the two subjects paths declares `maxLength`, `minimum` or `maximum` any more, and `Limit` declares none, so `q` and `limit` have left this set. The single remaining member is `Cursor.maxLength: 500` | `Cursor.maxLength: 500` → C24. An over-long string is just another string this list never issued, so the declared effect - refusal with the `400` the route declares - is what a client acts on, and C24 proves that path. Verified directly against the running api in round 2: a 900-character `cursor` answers `400 invalid_cursor` | - |
| `q` edge values (4) | the predicate's own inputs, now including the length the contract stopped declaring | only whitespace C27 (`:430`) · another student's match C28 · a `LIKE` metacharacter C27 (`:440`) · **longer than any name** C27 (`:445`, new at cdaf632) | - |
| Landing doors (6) | `plan.md` `## Landing`, incl. the additive door 3 record | 1 C3 C4 C5 C11 C30 · 2 C18 C22 C23 C25 · 3 C26 C30 (+ the recorded `strpos` decision) · 4 C39 · 5 C48 C49 C50 C61 · 6 C53 C62 | - |
| `Relations` constraints (3) | `00005_subjects.sql:15,17,22` against `docs/data-model.md` | cascade C3 C40 · unique C3 C10 C11 · generated, never written C3 C5 C7 | - |
| name validation outcomes (5) | `domain/subject/subject.go:40-47` | empty C6 C8 · whitespace only C6 C8 · 1 code point C6 · 100 C6 C9 · 101 C6 C9 | - |
| name duplicate forms (4) | the generated column's folding | same text · different case · without accents · NFD - all C10 | - |
| cursor rejection reasons (5) | `app/subject/cursor.go:46-62` | not base64url C23 C24 · not the object C23 C24 · id not a uuid C23 C24 · empty/no key C23 C24 · `q` mismatch C23 C25 | - |
| `limit` values (6) | `app/subject/subject.go:134-142` + the absent case in the handler | absent→50 C21 · 2 C20 · 3 C20 · 0→1 C21 · -1→1 C21 · 101→100 C21 | - |
| search cases (8) | RF-18 as `queries/subjects.sql:20-23` implements it | one term · two terms · reversed · without accents · different case · part of a word · a term that excludes - all C26 · no match C27 | - |
| rename outcomes (5) | `app/subject/subject.go:64-87` | free name C34 · own `name_key` C35 · another's C36 · invalid C37 · another student's id C38 | - |
| contract operations with an id (2) | `rg -n '^  /.*\{.*_id\}' openapi.yaml` → only `/subjects/{subject_id}` | GET and PATCH, both C39, from a walk that fails on an unregistered one | - |
| tables the account deletion empties (5) | the catalogue walk + the two named exceptions | `users` · `sessions` · `password_resets` · `subjects` · `login_attempts` - all C40 | - |
| T-05 states (6) | `docs/wireframes.md` T-05 state table + the paging convention in "Estados" | loading C43 · empty C45 · search without result C47 · failure C44 · list C46 · next page loading C48 | - |
| M-01 states (6) | `docs/wireframes.md` M-01 state table + "Esc fecha o modal" | in flight C49 · empty/disabled C49 · field error C51 · name taken C51 · success C53 C62 · cancelled C50 · failure that is not the field C52 | - |
| T-06 states (5) | `docs/wireframes.md` T-06 state table for this item's blocks + the "Não encontrado" convention | loading C57 · ready C58 · not found C59 · failure C60 · unauthorised C60 | - |
| screen states with a screenshot (14) | the two `shots_differ` lists, verified against `/tmp/ia-study-shots` after the runs | nine C56 · five C64 | - |
| interface review (3) | `plan.md` AC 46, 47, 55, 56 | the wireframe arrangements C54 (T-05 and M-01) C63 (T-06) · `web-design-guidelines`, lint and types C55 · the notice as a live region C53 | - |
| startup config: the subject service (2 assemblies) | each assembly read directly | `cmd/api/main.go:59,62` C17 · `accounts_test.go:56` C17 | - |
| secrets this feature must not log (3) | `accounts_test.go:813` | typed name · search term · session token - all C42 | - |

23 sets recomputed. **0 members unproven.**

## Test policy rows

| Row | Files it classifies | Required proof | Expectation met |
| --- | --- | --- | --- |
| Pure rule (`domain/subject`, the cursor codec) | `domain/subject/subject.go`, `app/subject/cursor.go` | one unit test, no database; one case per rule and per boundary value | yes (carried from 26c46b5; both re-ran uncached at cdaf632) |
| Decides, against the database (`app/subject`) | `app/subject/subject.go` | one integration test against PostgreSQL 18 **and** one crossing the HTTP boundary per reachable outcome | yes (carried from 26c46b5; re-ran uncached at cdaf632 - all 15 subtests over the 11 outcomes PASS); see remaining note 3 |
| Entry point that decides nothing (the four handlers) | `api/internal/adapters/in/http/subjects.go` | one at the boundary; accepted input, each rejected input, each error path | yes (carried from 8ccb67f). Every status the contract declares for each of the four operations has a boundary proof - see `## Coverage` |
| A constraint or an index the database enforces | `00005_subjects.sql`, `queries/subjects.sql` | an integration test exercising it + a schema test asserting its definition; every constraint of the door's literal shape; for an index, the statement's plan | yes (carried from 26c46b5; re-ran uncached at cdaf632) |
| Screen | T-05, T-06, M-01 | one Vitest + jsdom test per screen + the DEV screenshots; one case per `Observable` state, one arrangement test per drawing | yes (carried from 8ccb67f). All three drawings have an arrangement test: `page.test.ts:202` ff. (T-05), `:267` (M-01), `[subject_id]/page.test.ts:193` ff. (T-06) |
| Front-end component that decides (the paginated list) | `web/src/lib/components/paginated-list.svelte` | one test of its own plus one through the screen; one case per branch | yes (carried from 26c46b5) |

**6 of 6 rows met.**

## Faults injected

Re-injected at `cdaf632` on the two assertion surfaces this fix created, as `verify.md` scopes a
later round: "re-inject on the surfaces the fix touched, and on any it created. A fix that *adds* an
assertion is the common case, and its new surface has never been made to fail once." This fix added
exactly two assertions, so this is a two-fault round; a third would re-run the same experiment.
Isolated in a scratch worktree from `git worktree add … HEAD`. Baseline recorded first: the real
tree's `git status --porcelain` was `?? .specs/features/subjects/verification.md` (this report,
untracked). After discarding the scratch it is identical and `HEAD` is still `cdaf632`.

| Mutation | Location | Narrowest covering proof | Killed |
| --- | --- | --- | --- |
| **new surface**: a refused rename announces success anyway - `notice.show('Disciplina renomeada')` moved above the `if (!response.ok &#124;&#124; !data) return { ok: false, error }` guard | `web/src/routes/(app)/disciplinas/[subject_id]/+page.svelte` (`rename`) | `npm --prefix web test -- 'src/routes/(app)/disciplinas/[subject_id]/page.test.ts'` | **yes** - `× renames the subject`, `AssertionError: Você já tem uma disciplina com este nome.: expected 'Disciplina renomeada' to be ''`; 1 failed, 7 passed. The restored assertion is the one that fires, and the `notice.clear()` at `:155` is not masking it |
| **new surface**: a term longer than a name is silently dropped instead of matching nothing - `terms` filtered to those of 100 bytes or fewer after `strings.Fields(q)` | `api/internal/app/subject/subject.go:101` | `go -C api test -count=1 ./internal/adapters/in/http -run '^TestListSubjects/search_edges$'` | **yes** - `subjects_test.go:445: a 250-character q: [Materia 001 … Materia 050], want nothing`. The mutant turns a long search into no search and returns the whole first page, and the new assertion names it |

2 injected on the 2 surfaces the fix created, **2 killed, 0 survived**. Across the three rounds: 12
faults injected on 12 distinct surfaces, 11 killed on the first attempt, and the one that survived
(round 1, the paged search dropping `q`) was killed after the fix and re-confirmed dead.

## Accepted, by decision - not findings

Both confirmed at `cdaf632`; I still agree with each.

| Item | Why it is accepted |
| --- | --- |
| `Cursor.maxLength: 500` stays declared | Unlike `q` and `limit`, this declaration is honoured in effect rather than ignored. A cursor longer than 500 characters cannot be one this list issued, so it takes the same path as any other non-cursor string and is refused with `400 invalid_cursor` - the status the route declares and C24 proves. I verified it directly against the running api in round 2: a 900-character `cursor` answers `400 invalid_cursor`. There is no divergence for a client to trip over, so there is no member owed a separate proof |
| no numbered check for door 3's metacharacter behaviour | The user declined it, which is a scope decision and not mine to override. It is also the mildest possible gap: the behaviour **is** asserted, at `api/internal/adapters/in/http/subjects_test.go:440` (`?q=%25` must return nothing), just not under a numbered check. `plan.md`'s additive door 3 bullet records the deviation, its reasoning and the metacharacter difference, and leaves the approved row intact - which is correct, because an approved one-way door is not rewritten after the fact |

## Interface review (C55)

Carried from `26c46b5`: `web-design-guidelines` applied read-only to `(app)/+page.svelte`,
`(app)/disciplinas/[subject_id]/+page.svelte`, `subject-name-modal.svelte`,
`paginated-list.svelte` and `notice.svelte`. **No open finding on the three interfaces.** Neither
the round-2 nor the round-3 fix touched any of those five files - only their tests, the contract and
the generated code - so the review stands; `lint` and `check` re-ran green at `cdaf632`.

What the rules check and the code satisfies: labels with `for` on both fields; the icon-only "⋯"
button carries `aria-label` and `aria-expanded` (`[subject_id]/+page.svelte:91`); actions are
`<button>` and rows are `<a href>` (`(app)/+page.svelte:158`), so Cmd-click works; `app.css:408-411`
replaces the removed outline with `box-shadow: inset var(--focus-ring)` and `tokens.test.ts:46`
guards every bordered variant; `app.css:371` names the transitioned property instead of `all`; M-01
is a native `<dialog>` with `aria-labelledby`, the error inline through
`aria-describedby`/`aria-invalid`, focus returned on refusal, `aria-busy` + spinner, and
`app.css:335` `overscroll-behavior: contain`; `notice.svelte:9` is one pre-existing
`role="status" aria-live="polite"` region with `pointer-events: none` and
`env(safe-area-inset-bottom)`; `app.css:214` honours `prefers-reduced-motion`; `web/src/app.html:5`
leaves zoom enabled.

Deferred observations (no binding source decides them, no criterion names them): the search term is
not reflected in the URL; `(app)/+page.svelte:117` sends a request per keystroke with no debounce;
T-06's "⋯" menu closes on Esc and on choosing an entry but not on an outside click. Pre-existing and
outside this diff: `web/src/app.html:2` is `<html lang="en">` for a pt-BR interface, and there is no
`<meta name="theme-color">`.

## Swept rows resolving to existing

Carried from `26c46b5`, re-confirmed present at `cdaf632`: `TestUnitOfWorkErrorRollsBack`
(`api/internal/adapters/out/postgres/unit_of_work_test.go:70`) for the rollback; the `authenticate`
middleware of 0006, exercised by `accounts_test.go:468` over every non-public operation; `otelpgx`
query spans (`unit_of_work_test.go:187`), with C42's span-count floor at `accounts_test.go:820`.
The `n/a` rows (dependency failure, state transitions) are approved policy.

## Gate

`go -C api test` over six packages (plus `-count=1` over the four that cached) - 79 passed, 0 failed ·
`npm --prefix web test` - 87 passed, 0 failed · `npm --prefix web run lint` exit 0 ·
`npm --prefix web run check` - 370 files, 0 errors, 0 warnings ·
`tests/dev/dev_env_test.sh` - 4 of 4 `PASS` · fault injection - 2 injected, 2 killed, 0 survived

## Remaining notes

No gaps. Three standing notes, none of which is a defect and none of which blocks:

1. **Checks-precision wording**, deliberately left as-is by the author, with the assertions stronger
   than the claims in every case: C21's and C22's fixture counts (the claims say 51 where the
   fixtures are 101 and 54); C37's claim text not naming the `400` assertions its proof carries;
   C49's "each open" clause settled by sibling proofs its list does not name; C54's proof list not
   naming `'follows the M-01 drawing'`. If `checks.md` is ever revised for item 0011 to copy, these
   five lines are the ones to touch.
2. **The contract side of the two parameter fixes is not regression-guarded.** Nothing asserts that
   `q` and `limit` declare no length or range, so re-adding one would restore the divergence
   silently. This is not an unproven coverage member - there is no member to prove once the
   declaration is gone - and `verify.md` asks for coverage of what a set contains, not guards against
   what it might regain. If the team wants the guard anyway, C1's walk already loads `openapi.yaml`
   from disk and is the natural place for it.
3. **Three test functions in `app/subject`** (`TestList`, `TestGet`, `TestRename`, 12 subtests) are
   cited by no check, yet they are what makes the "Decides, against the database" policy row met. A
   reader of `checks.md` alone would not know they exist.
