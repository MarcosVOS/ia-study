# 0009 Subjects

## Problem

A student who logs in lands on T-05 and finds a heading. `web/src/routes/(app)/+page.svelte` is
two lines - a title and the comment "the list arrives with item 0009" - so there is nothing to
create, nothing to open, and no way to reach any other screen of the product. Items 0006 to 0008
shipped the account and nothing the account holds: `subjects` is drawn in `docs/data-model.md`
and named in `docs/architecture.md`, and no migration creates it. A student can sign up, log in,
recover the password and delete the account, which is the whole product today.

Everything after this waits on it. PDFs belong to a subject (0011), sessions belong to a subject
(0017), and both are reached from T-06, which does not exist. The backlog puts four structural
firsts here: the first route that takes an id, the first paginated list, the first search, and the
first screen that reads a resource by id.

Two of those firsts are owed to later items, not to this one. The isolation test of RNF-18 - every
route that takes an id answers `404` for another student's id - is required by
`docs/backlog/README.md` of every item from 0009 on, and there is no such test to extend. The
cursor of ADR-0014 is the response shape of three lists (T-05, T-06, T-11); whatever lands here is
the shape the other two copy.

Evidence: `docs/backlog/0009-disciplinas.md` names the four "Pronto quando" lines and defers every
counted field to the item that creates its data. This is construction, not measured pain: there
are no users yet.

When this ships, a student logs in, creates a subject, finds it by typing part of its name
without accents, opens it, and renames it.

## Flow

This reuses the `UnitOfWork` and the `Constraints` map that already turns a unique-index violation
into a domain error (0006), the `authenticate` middleware and `currentUserID`, the
`validationProblem` mapping of field errors to `422`, the `(app)` layout, the `.modal` block and
the `<dialog>` of door 4 of 0008, the `unaccent` extension of migration `00001`, and the typed
client with the `subject_name_taken` and `invalid_cursor` messages already in
`web/src/lib/api/errors.ts`. It adds no external dependency.

1. T-05 `/` (exists, a placeholder) -> `GET /api/subjects?q=&cursor=&limit=` -> `http` adapter
   (exists): `authenticate` puts the student's id in the context.
2. `subject.Service.List` (new, `app/subject`, where `docs/architecture.md` places it) decodes the
   cursor (door 2) and asks `Tx.Subjects()` (new port method on the existing `app.Tx`).
3. `postgres` repository (new, `subjects.go` + `queries/subjects.sql`) - one keyset query over
   `subjects (user_id, name_key, id)` (door 1), filtered by the search predicate when `q` is sent.
4. out: `200 { items: [SubjectSummary], next_cursor }`; the list piece in `lib/components`
   (door 5) asks for the next page when the student reaches the end.
5. M-01 (new, `lib/components`, opened by T-05 and T-06) submits `{ name }` ->
   `POST /api/subjects` or `PATCH /api/subjects/{subject_id}`.
6. `subject.Service.Create` / `Rename` (new) - `domain/subject` (new) trims and validates the name
   as pure rules, then one `UnitOfWork.Do` inserts or updates. The unique index decides a race,
   and the `Constraints` map (exists) turns `subjects_user_id_name_key_key` into
   `subject.ErrNameTaken` -> `409`.
7. T-06 `/disciplinas/[subject_id]` (new, where `docs/architecture.md` places it) ->
   `GET /api/subjects/{subject_id}` -> `subject.Service.Get`, which answers not-found for a
   subject of another student exactly as for one that never existed.

```mermaid
flowchart TD
    T05["T-05 / (exists, placeholder)"] -->|"GET /api/subjects?q=&cursor=&limit="| H["http adapter (exists)"]
    T05 -.->|opens| M01["M-01 Nome da disciplina (door 5)"]
    T06["T-06 /disciplinas/[subject_id] (new, placed by docs/architecture.md)"] -.->|renomear| M01
    M01 -->|"POST /api/subjects { name }"| H
    M01 -->|"PATCH /api/subjects/{subject_id} { name }"| H
    T06 -->|"GET /api/subjects/{subject_id}"| H
    H -->|"authenticate middleware (exists)"| S["subject.Service (new, app/subject)"]
    S -->|"trim and validate the name"| D["domain/subject (new)"]
    S -->|"decode the cursor (door 2)"| S
    S -->|"UnitOfWork.Do (exists)"| TX["Tx.Subjects() (new port method)"]
    TX --> PG[("subjects (door 1)")]
    PG -->|"subjects_user_id_name_key_key"| C["Constraints map (exists) -> ErrNameTaken -> 409"]
    S --> OUT["out: 200 list + next_cursor · 201/200 Subject · 404 not_found"]
```

`DELETE /api/subjects/{subject_id}` and M-02 are item 0014 and are not a hop here.

## Impact

| Front | What changes |
| --- | --- |
| domain | new term: `Subject` (`docs/glossary.md`, "Disciplina") becomes an aggregate in the code - `domain/subject`, holding invariant 3 (the name), as `docs/architecture.md` already lists. No existing term changes meaning |
| domain | the `name_key` concept reaches the code for the first time: the stored name without case and accents, computed by the database. `documents` copies it in 0011, and the same expression normalises the search term |
| stored data | one new table, `subjects`, created empty - nothing to migrate and no statement running against existing rows. The `ON DELETE CASCADE` to `users` makes it the first table the deletion of 0008 actually cascades through besides `sessions` and `password_resets` |
| `app/ports.go` | `Tx` gains `Subjects()`, and a `Subjects` repository port joins `Users`. First aggregate port added since 0006, and the shape items 0011 to 0023 copy |
| the cascade test (door 3 of 0008) | `testsupport.OwnershipPath` gains `subjects: user_id = $1::uuid`, and the deletion fixture creates a subject, as `docs/backlog/README.md` requires of every new table that belongs to the student |
| the isolation test (door 4 here) | born in this item, derived from the contract. Every item from 0011 on registers its id routes in it instead of writing their own ownership test |
| `openapi.yaml` | four operations, with the shapes `docs/api-map.md#disciplinas` and `#recursos` already specify, plus the shared `limit` and `cursor` parameters and the `SubjectSummary`, `Subject` and `SubjectList` schemas. No new `ErrorCode`: `subject_name_taken` and `invalid_cursor` are already in the enum |
| `docs/api-map.md`, `docs/data-model.md`, `docs/sequence-diagrams.md` | no change. The routes, the `subjects` dictionary and the `(user_id, name_key, id)` index are already written there; this item implements them. `SubjectSummary` and `Subject` ship with the subset of fields the data of this item exists for (see the assumption) |
| `web/src/routes/(app)/+page.svelte` | T-05 replaces the placeholder |
| `web/src/routes/(app)/disciplinas/[subject_id]/` | T-06 is created, with the name and "Renomear" only; its sessions, PDFs and history blocks arrive with 0011, 0014 and 0017 |
| `web/src/lib/components/` | created, as `docs/architecture.md` plans it: M-01, the paginated list piece (door 5) and the footer notice (door 6). The seven other modals and the two other lists of `docs/wireframes.md` use them as they land here |
| `web/src/lib/api/schema.d.ts` | regenerated from the contract; `errors.ts` needs no new message |
| `web/src/lib/styles/app.css` | gains the list, the search field and the footer notice blocks, from the existing tokens |
| `tests/dev/dev_env_test.sh` | gains the screenshots of every state of T-05, M-01 and T-06 |

## Relations

```mermaid
erDiagram
    users ||--o{ subjects : "disciplinas - name_key unique per user, door 1"
```

One-way constraints: `subjects.user_id` references `users` with `ON DELETE CASCADE` (ownership,
`docs/data-model.md`); `(user_id, name_key)` unique (invariant 3, door 1); `name_key` generated by
the database and never written by the application (door 1). No columns and no types here.

## Surface

Only the routes this adds. All four are authenticated.

| Route | In | Out | Status |
| --- | --- | --- | --- |
| `GET /api/subjects` | `q`, `cursor`, `limit` | `items` (`SubjectSummary`) · `next_cursor` | `200`, `400`, `401` |
| `POST /api/subjects` | `name` | `Subject` | `201`, `400`, `401`, `403`, `409`, `422` |
| `GET /api/subjects/{subject_id}` | path id | `Subject` | `200`, `401`, `404` |
| `PATCH /api/subjects/{subject_id}` | path id, `name` | `Subject` | `200`, `400`, `401`, `403`, `404`, `409`, `422` |

## Landing

| One-way door | Literal shape | Alternative rejected |
| --- | --- | --- |
| 1. The `subjects` table and its name key | `CREATE FUNCTION immutable_unaccent(text) RETURNS text LANGUAGE sql IMMUTABLE PARALLEL SAFE STRICT AS $$ SELECT unaccent('unaccent'::regdictionary, $1) $$;` and `CREATE TABLE subjects (id uuid PRIMARY KEY, user_id uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE, name text NOT NULL, name_key text NOT NULL GENERATED ALWAYS AS (immutable_unaccent(lower(name))) STORED, created_at timestamptz NOT NULL DEFAULT now(), CONSTRAINT subjects_name_length CHECK (char_length(name) BETWEEN 1 AND 100), CONSTRAINT subjects_name_trimmed CHECK (name = btrim(name)), CONSTRAINT subjects_user_id_name_key_key UNIQUE (user_id, name_key));` plus `CREATE INDEX subjects_user_id_name_key_id_idx ON subjects (user_id, name_key, id);` | (a) normalising the name in Go and storing the result - Go has no `unaccent`, so a second normalisation would have to be hand-written and kept identical to the one the index uses, and the one that drifts lets a duplicate in; (b) a unique index on the expression instead of a stored generated column - the same expression would then be repeated in the ordering, the keyset comparison and the search predicate, and `documents` copies this shape in 0011; (c) calling `unaccent` directly in the generated column - it is `STABLE`, and PostgreSQL refuses a generated column and an index over a non-immutable function, which is why `docs/data-model.md` already asks for the immutable wrapper |
| 2. The cursor and what makes it invalid | `next_cursor` is `base64url(json)` of `{"k":"<name_key of the last item>","i":"<its id>","q":"<the normalised q of this request, "" when none>"}`, consumed as the keyset predicate `(name_key, id) > (k, i)`. A cursor that is not base64url, is not that JSON object, carries a malformed uuid, or whose `q` differs from the request's normalised `q` answers `400` with `code: invalid_cursor`. `limit` defaults to 50 and is clamped into 1..100 | (a) an HMAC-signed cursor - it needs a key to issue, store and rotate before the hosting decision of 0025, and the payload is the student's own ordering key over rows already scoped to `user_id`, so a forged one can only move their own window inside their own rows; (b) `offset`/page numbers - rejected by ADR-0014 (an item created between pages repeats or hides another); (c) encoding only the id and re-reading its `name_key` - one extra query per page, and the row may be gone or renamed, which silently restarts the list |
| 3. The search rule | `q` is split on whitespace and **every** term must appear in `name_key`: `name_key LIKE ALL (...)` with each term as `'%' \|\| immutable_unaccent(lower(term)) \|\| '%'`, the term normalised by the same expression that generates the column | (a) `to_tsvector` full-text search - it matches whole lexemes, so "gestao" would not find _Gestão_, and RF-18 requires part of a name; (b) any term matching (OR) - RF-18 says every word, in any order, and OR makes a two-word search wider than a one-word one; (c) a `pg_trgm` index now - the predicate is a scan inside one student's rows, and RNF-08 caps the product at 1.000 students, so the index is an optimisation 0011 can add for `documents` and `subjects` together without changing any answer |
| 4. The isolation test derives its routes from the contract | one integration test that reads `openapi.yaml`, takes every operation whose path has a `{*_id}` parameter, and asserts the answer is `404` with `code: not_found` when the id belongs to another student; an operation the walk finds and a request-builder map does not hold fails the test as not covered, naming the operation | a per-route ownership test written by hand - the route whose test is missing is exactly the route that forgot it, and RNF-18 asks for 100% of those routes, which only a list derived from the contract can claim. ADR-0017 already fixes this shape ("a lista vem do contrato") |
| 5. The paginated list piece and M-01 | one component in `web/src/lib/components/` that owns `{ items, next_cursor }`: it appends a page, shows waiting rows while fetching, and asks for the next page from an `IntersectionObserver` on a sentinel after the last row, never on a scroll handler; M-01 is one component taking the current name, used by T-05 to create and by T-06 to rename, as `docs/wireframes.md` draws one modal for both | (a) a "load more" button - `docs/wireframes.md` says the next page appears below on reaching the end of the list; (b) each screen holding its own paging - T-06 and T-11 are the same list contract, and three copies drift in exactly the way a cursor must not; (c) two modals, one per action - the drawing is one modal whose field comes filled when renaming, and splitting it doubles every state of the "Erro" row |
| 6. The footer notice | a single `aria-live="polite"` `role="status"` region in the `(app)` layout, written by an action and cleared on a timer, carrying the short sentence `docs/wireframes.md` ("Confirmação de sucesso") requires: "Disciplina criada" here | a per-screen inline message - the convention covers create, rename, delete and report across six later items, and a notice that is not a live region is not announced, which `web-design-guidelines` rejects |

- **Door 3, recorded while building (user decision, 2026-11-07).** The predicate shipped as
  `NOT EXISTS (SELECT 1 FROM unnest($terms) AS term WHERE strpos(name_key,
  immutable_unaccent(lower(term))) = 0)` instead of the `LIKE ALL` the row above fixes. The rule
  the door decides is unchanged - split on whitespace, every term a substring of `name_key`,
  normalised by the expression that generates the column - and so are its rejected alternatives
  and the index it relies on (C26, C30). What changes is a metacharacter: under `LIKE`, a `%` or
  `_` the student types acts as a wildcard, so searching `%` returns every subject; `strpos`
  matches them literally. Item 0011 copies this shape for `documents`.
- Nothing else in this change is hard to reverse: the package layout, the sqlc query names, the
  handler placement, the CSS class names and the shape of the `Subjects` port methods are all
  settled in the diff.

## Criteria

### S1: Create a subject through the API (P1)

A subject exists, with the name rules of invariant 3 and the duplicate rule of US-06.

**Acceptance Criteria**

1. WHEN `POST /api/subjects` receives a `name` of 1 to 100 characters after trimming THEN the system SHALL answer `201` with the `Subject` of the created row, whose `name` is the trimmed text
2. WHEN a subject is created THEN the system SHALL store `name_key` as the name in lower case without accents, computed by the database, so that _Gestão e Qualidade de Software_ stores `gestao e qualidade de software`
3. IF `name` is missing, empty, or only whitespace THEN the system SHALL answer `422` with `code: validation_failed` and `errors` `[{ field: "name", code: "required" }]` and create no row
4. IF `name` is longer than 100 characters after trimming THEN the system SHALL answer `422` with `errors` `[{ field: "name", code: "too_long" }]` and create no row, counting characters as code points so that 100 accented characters are accepted
5. IF the student already has a subject whose `name_key` equals the new one THEN the system SHALL answer `409` with `code: subject_name_taken` and create no row
6. IF two requests with the same `name` for the same student run at the same time THEN the system SHALL create exactly one row and answer `409 subject_name_taken` to the other
7. WHEN two students send the same `name` THEN the system SHALL create one subject for each
8. IF the request carries no valid login session THEN the system SHALL answer `401 unauthenticated` and create no row
9. IF the body is not valid JSON, or `name` is not a string THEN the system SHALL answer `400 malformed_request` and create no row

**Independent test:** create _Gestão e Qualidade de Software_, then try _gestao e qualidade de
software_ and get `409`; a second account creates the same name and gets `201`.

### S2: List, search and page through subjects (P1)

The list of T-05, in alphabetical order, searchable, paginated by cursor (US-07, RF-18, RF-19,
ADR-0014).

**Acceptance Criteria**

10. WHEN `GET /api/subjects` is called without parameters THEN the system SHALL answer `200` with `items` holding only the logged-in student's subjects, ordered by `name_key` and then by `id`, and `next_cursor` null when no page follows
11. WHILE the student has no subject the system SHALL answer `200` with `items: []` and `next_cursor` null
12. WHEN `limit` is sent THEN the system SHALL answer with at most that many items, and `next_cursor` non-null exactly when a further item exists
13. WHEN `limit` is absent THEN the system SHALL use 50, and WHEN it is outside 1..100 THEN the system SHALL use the nearest bound
14. WHEN the `next_cursor` of a page is sent as `cursor` THEN the system SHALL answer with the items that follow the last item of that page in the same order, with no item repeated and none skipped, including when two subjects of the student share a `name_key` prefix or differ only after the 50th character
15. IF `cursor` is not a base64url encoding of the cursor object, or its id is not a uuid THEN the system SHALL answer `400` with `code: invalid_cursor`
16. IF `cursor` was issued for a different `q` than the request sends THEN the system SHALL answer `400 invalid_cursor`
17. WHEN `q` is sent THEN the system SHALL answer only with subjects whose `name_key` contains every whitespace-separated term of `q`, each term compared without case and without accents, in any order and matching part of a word
18. WHEN `q` is `gestao qualidade` or `qualidade` THEN the system SHALL return the subject named _Gestão e Qualidade de Software_
19. WHILE `q` matches nothing the system SHALL answer `200` with `items: []`
20. WHEN `q` is only whitespace THEN the system SHALL answer as if it had not been sent
21. WHEN a subject of another student matches `q` THEN the system SHALL leave it out of `items`
22. IF the request carries no valid login session THEN the system SHALL answer `401 unauthenticated`

**Independent test:** create 51 subjects, read the first page, follow `next_cursor` to the end and
check every subject appears exactly once; then search `gestao qualidade` and get the one subject.

### S3: Read and rename a subject (P1)

The route T-06 reads, and the rename of US-08.

**Acceptance Criteria**

23. WHEN `GET /api/subjects/{subject_id}` receives an id of the logged-in student THEN the system SHALL answer `200` with that `Subject`
24. IF the id belongs to another student, or no subject has it THEN the system SHALL answer `404` with `code: not_found`, with the same body in both cases
25. IF the path id is not a uuid THEN the system SHALL answer `400 malformed_request`
26. WHEN `PATCH /api/subjects/{subject_id}` receives a valid new `name` THEN the system SHALL answer `200` with the updated `Subject` and change nothing but the name and the `name_key` the database derives from it
27. IF the new `name` has the same `name_key` as the subject being renamed THEN the system SHALL answer `200` and store the new `name`, so correcting case or accents is allowed
28. IF the new `name` has the same `name_key` as another subject of the student THEN the system SHALL answer `409 subject_name_taken` and change nothing
29. IF the new `name` breaks a rule of criteria 3 or 4 THEN the system SHALL answer the same `422` as creating does and change nothing
30. IF the id belongs to another student THEN the system SHALL answer `404 not_found` and change nothing, whatever the body
31. Every operation of `openapi.yaml` whose path carries a `{*_id}` parameter SHALL answer `404 not_found` for an id that belongs to another student, and the test that proves it SHALL fail when an operation of the contract is not covered (RNF-18)
32. WHEN an account is deleted THEN its `subjects` rows SHALL be gone, counted by the `user_id` captured before the deletion

**Independent test:** two accounts, each with one subject; every id route of the contract answers
`404` with the other account's id, and the rename of one's subject to the other's name answers
`201`-free `200`.

### S4: Screen T-05 and modal M-01 (P1)

The student sees, searches and creates subjects (US-06, US-07).

**Acceptance Criteria**

33. WHILE T-05 (`/`) waits for `GET /api/subjects` the front-end SHALL show waiting rows and no list
34. IF `GET /api/subjects` fails other than with `401` THEN T-05 SHALL show "Não foi possível carregar" and a "Tentar de novo" button that repeats the request
35. WHILE the student has no subject and no search is typed T-05 SHALL show the three steps "1. Crie uma disciplina", "2. Envie os PDFs da matéria", "3. Pratique com questões tiradas deles", a "+ Criar primeira disciplina" button, and no search field
36. WHEN `GET /api/subjects` answers with items THEN T-05 SHALL show the title "Disciplinas", a "+ Nova disciplina" button, the search field, and one row per subject with its name, the whole row leading to `/disciplinas/{subject_id}`
37. WHILE a search returns no item T-05 SHALL show "Nada encontrado para '<termo>'" and a "Limpar busca" action that empties the field and shows the full list again
38. WHEN the student reaches the end of the list and `next_cursor` is not null THEN T-05 SHALL request the next page once, show waiting rows while it loads, and append its items below
39. WHEN "+ Nova disciplina" or "+ Criar primeira disciplina" is chosen THEN the front-end SHALL open M-01 with the title "Nova disciplina", an empty "Nome" field holding the initial focus, "Cancelar" and "Salvar"
40. WHILE the "Nome" field of M-01 is empty the front-end SHALL keep "Salvar" disabled
41. WHILE M-01 waits for the API the front-end SHALL keep "Salvar" disabled
42. WHEN M-01 is dismissed, by "Cancelar" or by Esc, THEN the front-end SHALL close it and send no request
43. IF the create answers `422` THEN M-01 SHALL show the message of the field's code under the "Nome" field and stay open
44. IF the create answers `409 subject_name_taken` THEN M-01 SHALL show "Você já tem uma disciplina com este nome." and stay open
45. WHEN the create answers `201` THEN the front-end SHALL close M-01, show the created subject in the list highlighted for a moment, and announce "Disciplina criada" in the footer notice, which clears itself
46. The T-05 and M-01 screens SHALL match their drawings in `docs/wireframes.md`, in every state of criteria 33 to 45, built only from the tokens and the `.button`, `.field` and `.alert` classes of `web/src/lib/styles/app.css`, with no colour, font size or spacing written outside a token
47. The T-05 and M-01 screens SHALL pass a `web-design-guidelines` review with no finding left open

**Independent test:** in DEV, log in with an empty account and see the three steps; create a
subject and watch the notice and the highlighted row; type part of its name without accents and
find it; clear the search and get the full list back.

### S5: Screen T-06 (P2)

The subject has a screen, with its name and the rename (US-08).

**Acceptance Criteria**

48. WHILE T-06 (`/disciplinas/{subject_id}`) waits for `GET /api/subjects/{subject_id}` the front-end SHALL show a loading state and no name
49. WHEN the route answers `200` THEN T-06 SHALL show "< Disciplinas" leading to `/`, the subject's name as the title, and a "⋯" menu whose only entry is "Renomear"
50. IF the route answers `404` THEN T-06 SHALL show "Não encontrado" and a way back to `/`, revealing nothing about whether the subject exists
51. IF the route fails other than with `401` or `404` THEN T-06 SHALL show "Não foi possível carregar" and a "Tentar de novo" button
52. WHEN "Renomear" is chosen THEN the front-end SHALL open M-01 with the title "Renomear" and the "Nome" field filled with the current name
53. WHEN the rename answers `200` THEN the front-end SHALL close M-01, show the new name on T-06, and announce the footer notice
54. IF the rename answers `409` or `422` THEN M-01 SHALL stay open with the message of criteria 43 and 44 and T-06 SHALL keep the old name
55. The T-06 screen SHALL match its drawing in `docs/wireframes.md` for the blocks this item delivers, in every state of criteria 48 to 54, built only from the tokens and classes of `web/src/lib/styles/app.css`
56. The T-06 screen SHALL pass a `web-design-guidelines` review with no finding left open

**Independent test:** in DEV, open a subject from T-05, rename it from the "⋯" menu and see the new
name and the notice; open `/disciplinas/<id of another account>` and see "Não encontrado".

## Out of scope

| Excluded | Why |
| --- | --- |
| `DELETE /api/subjects/{subject_id}` and M-02 | item 0014 |
| `ready_document_count` and `has_quiz_in_progress` on `SubjectSummary`, and the PDF count line and the "sessão em andamento" mark on the T-05 rows | item 0011 creates `documents` and 0017 the sessions; `docs/backlog/0009-disciplinas.md` defers each field to the item that creates its data. See the assumption |
| `document_count`, `quiz_count`, `retry_question_count`, `quiz_in_progress` and `quiz_preparation` on `Subject`, and the session, PDF, "Praticar" and history blocks of T-06 | items 0011, 0014, 0017, 0019 and 0023, for the same reason |
| The PDF list and its search inside T-06 | items 0011 (list and search) and 0013 |
| A `pg_trgm` index for the name search | the predicate scans one student's rows at the volume of RNF-08; 0011 can add it for `subjects` and `documents` together without changing an answer |
| Sorting or filtering the list by anything but the name | RF-19 fixes alphabetical order, and no story asks for another |
| Archiving a subject, or colours and icons for one | no story asks |

## Assumptions

| Assumption | Chosen default | Rationale | Confirmed? |
| --- | --- | --- | --- |
| The second line of a T-05 row ("5 PDFs", "Nenhum PDF ainda", "● sessão em andamento") that the drawing shows | leave the line out entirely until 0011 and 0017, and ship the row with the name only | the backlog item defers both fields to the items that create their data, and the alternatives are worse: a hardcoded "Nenhum PDF ainda" is a sentence that becomes a lie the moment 0011 lands in a place nobody is looking, and a `ready_document_count: 0` in the contract is data the API would be inventing | y, 2026-10-29 - user decision |
| Whitespace inside a name | trim the ends only; do not collapse runs inside | `docs/data-model.md` says "gravado sem espaços nas pontas" and nothing more, the `CHECK` enforces exactly that, and collapsing would silently change what the student typed | n |
| A `limit` outside 1..100 | clamp to the nearest bound | `FieldErrorCode` has no code for a range, and adding one is a contract change every list of ADR-0014 inherits; ADR-0014 states 100 as a maximum, not as an error | n |
| Unicode normalisation of the name (NFC vs NFD) | store what the student sent; compare through `immutable_unaccent(lower(...))` | the accent of a decomposed character is removed by `unaccent` as well, so both forms reach the same `name_key` and the duplicate rule holds; normalising the stored text would change what the student typed for no gain | n |
| The id of the T-06 route | the `subject_id` in the URL of the screen, as `docs/architecture.md` writes it | it is already the placement in the architecture document | y - in `docs/architecture.md` |
| Which page of the list a renamed subject moves to | nothing in the open page moves; the name changes where it is, and the order is correct on the next load | reordering a rename across already-loaded pages would need the whole list in memory, which paging exists to avoid, and `docs/wireframes.md` only says T-06 shows the new name | n |

**Open questions:** none - all resolved or logged above.

## Observable

| Surface | Decision | Landing |
| --- | --- | --- |
| screen T-05 | loading state | AC 33, AC 38 (the next page) |
| screen T-05 | empty state | AC 35 (no subject), AC 37 (search without result) |
| screen T-05 | error state | AC 34 |
| screen T-05 | success state | AC 36 |
| screen T-05 | unauthorised state | existing - the `(app)` layout sends a `401` to `/entrar?next=` (item 0006) |
| screen T-05 | density and ordering | AC 36 (one row per subject, the whole row clickable), AC 10 (alphabetical), AC 46 |
| screen T-05 | destructive action confirms | n/a - this item adds no destructive action to T-05; deleting a subject is 0014 |
| modal M-01 | loading state | AC 41 |
| modal M-01 | empty state | AC 40 - no name typed, "Salvar" disabled |
| modal M-01 | error state | AC 43, AC 44, AC 54 |
| modal M-01 | success state | AC 45, AC 53 |
| modal M-01 | unauthorised state | n/a - it only opens over T-05 or T-06, both behind the layout's check |
| modal M-01 | cancelling changes nothing | AC 42 |
| screen T-06 | loading state | AC 48 |
| screen T-06 | empty state | n/a - the blocks that can be empty (PDFs, session, history) arrive with items 0011, 0017 and 0019 |
| screen T-06 | error state | AC 50 (not found), AC 51 (failure) |
| screen T-06 | success state | AC 49 |
| screen T-06 | unauthorised state | existing - the `(app)` layout; another student's id is AC 50, not a `401` |
| screen T-06 | destructive action confirms | n/a - "Apagar disciplina" and M-02 are item 0014; the "⋯" menu that will hold it is AC 49 |
| screens T-05, M-01, T-06 | visual design and interface review | AC 46, AC 55 (the drawings and the design system), AC 47, AC 56 (`web-design-guidelines`) |
| collection "disciplinas" | grouping criterion | n/a - one flat list per student; `docs/wireframes.md` draws no grouping |
| collection "disciplinas" | naming | AC 1, AC 3, AC 4 (1 to 100 characters, trimmed) |
| collection "disciplinas" | ordering | AC 10 (by `name_key`, then `id`), RF-19 |
| collection "disciplinas" | duplicates | AC 5, AC 6 (same `name_key`, same student) |
| collection "disciplinas" | the exception that does not fit | AC 27 - renaming a subject to a name with its own `name_key` is not a duplicate |
| API `GET /api/subjects` | response shape | door 2 - `{ items, next_cursor }` (ADR-0014) |
| API `GET /api/subjects` | error shape and codes | AC 15, AC 16 (`invalid_cursor`), AC 22 |
| API `POST /api/subjects`, `PATCH /api/subjects/{subject_id}` | error shape and codes | AC 3, AC 4, AC 5, AC 9, AC 28, AC 29 |
| API `GET`/`PATCH /api/subjects/{subject_id}` | error shape and codes | AC 24, AC 25, AC 30 |
| all four new routes | who may call | existing - `authenticate` (0006, door 5) answers `401`; ownership is AC 24, AC 30, AC 31; cross-origin writes are refused by 0006 door 6 |
| all four new routes | rate limits | n/a - each needs a valid login session and touches only the student's own rows; the per-IP limit waits for the hosting decision (0025), as in 0006, 0007 and 0008 |
| all four new routes | versioning | n/a - one consumer, the product's own front-end (ADR-0002) |

## Sources

- `docs/backlog/0009-disciplinas.md` - the item, its four "Pronto quando" lines, and the rule that defers each counted field to the item that creates its data
- `docs/user-stories.md` (US-06, US-07, US-08) and RF-18, RF-19, RNF-18 - the behaviour, the search rule, the order and the isolation coverage
- `docs/api-map.md#disciplinas`, `#recursos`, `#estados-das-telas`, `#convenções` - the four routes, the resource fields, and that `items: []` carries both empty states
- `docs/data-model.md#subjects`, "Índices das listas", "Invariantes" (3) - the table, the generated `name_key` with the immutable wrapper, and the `(user_id, name_key, id)` index
- `docs/wireframes.md` (T-05, M-01, T-06, "Estados", "Convenções de interface") - the binding drawings, the four states of each screen, and the footer notice convention
- ADR-0014 - the cursor, `limit` and `invalid_cursor`; ADR-0017 - the isolation test derived from the contract and the no-fake-repository rule; ADR-0021 - the layering and the one-repository-per-aggregate rule
