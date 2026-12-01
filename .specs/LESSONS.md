# LESSONS - auto-maintained by scripts/lessons.py

> Machine-owned. Do NOT hand-edit. Changes are overwritten on the next `lessons.py` write.
> Canonical state lives in `.specs/lessons.json`. Edit lessons only via the script.
> promote_threshold=2 distinct features · window_days=45 · quarantine_threshold=2

## Confirmed (load these at Plan/Checks)

Corroborated across multiple features. Safe to apply as guidance.

### L-001 - Before a check names the CSS class of a Figma component, read the instance's Variant property in Figma; a look-alike variant passes every copy and order test.
- signal: `spec_deviation` · recurrence: 2 feature(s) · scope: `web` · harmful: 0
- features: password-reset, delete-document
- evidence: C42, round 1: frame 31:1240 instance 31:1297 Variant=Secondary, check had .button-ghost (web) (+1 more)
- last seen: 2026-11-24T03:03:20Z

### L-012 - Before a check cites go test -run with a subtest name, run it and read the count: a pattern that matches no subtest exits 0 with '[no tests to run]', which is a green check with no test behind it.
- signal: `gate_fail` · recurrence: 2 feature(s) · scope: `api` · harmful: 0
- features: documents, delete-document
- evidence: api/internal/adapters/in/http/subjects_test.go:537 (api) (+1 more)
- last seen: 2026-11-22T19:19:50Z

### L-014 - Name the Test policy row's file from the code that decides, not from the adapter that runs it: a dispatch moved into the service layer leaves its branch rows with no own-layer proof.
- signal: `spec_deviation` · recurrence: 2 feature(s) · scope: `api` · harmful: 0
- features: documents, delete-document
- evidence: api/internal/app/document/document.go:296 (api) (+1 more)
- last seen: 2026-11-22T19:19:55Z

### L-018 - Classify every file the item changes under the Test policy rows, including a shared component that only gains a method
- signal: `ac_gap` · recurrence: 2 feature(s) · scope: `web-components` · harmful: 0
- features: events-channel, delete-document
- evidence: checks.md Test policy evidence (web-components) (+1 more)
- last seen: 2026-11-22T19:19:55Z

### L-019 - Open every binding Figma frame in one session before the rate limit, because a frame nobody saw cannot be recorded as checked
- signal: `gate_fail` · recurrence: 2 feature(s) · harmful: 0
- features: events-channel, delete-document
- evidence: verification.md Binding sources
- last seen: 2026-11-22T19:19:55Z

## Candidates (under observation - do NOT load as guidance yet)

Seen once or not yet corroborated. Tracked, not trusted.

### L-002 - A component that draws its border with box-shadow must restore the focus ring in its own :focus-visible rule, with a test that requires it for every such variant.
- signal: `ac_gap` · recurrence: 1 feature(s) · scope: `web` · harmful: 0
- features: password-reset
- evidence: C44, round 2: web/src/lib/styles/app.css .button-secondary box-shadow hid the :focus-visible ring (web)
- last seen: 2026-10-28T21:30:47Z

### L-003 - Keep every .env value free of spaces and shell metacharacters: the same file is sourced by the shell and read by make's include, which disagree on quotes.
- signal: `spec_deviation` · recurrence: 1 feature(s) · scope: `config` · harmful: 0
- features: password-reset
- evidence: plan Landing door 4, C15: SMTP_FROM=IA Study <...> broke sourcing .env (config)
- last seen: 2026-10-28T21:30:47Z

### L-004 - A screenshot proof enumerates every state the screen's checks name, holding transient ones (loading, failure) with a preload script that stubs fetch.
- signal: `ac_gap` · recurrence: 1 feature(s) · scope: `web` · harmful: 0
- features: password-reset
- evidence: C45, round 2: tests/dev/dev_env_test.sh captured 6 of 10 screen states (web)
- last seen: 2026-10-28T21:30:47Z

### L-005 - A screenshot proof must assert a selector unique to the state it captures, not only that the files differ
- signal: `ac_gap` · recurrence: 1 feature(s) · scope: `dev-proofs` · harmful: 0
- features: delete-account
- evidence: C31 - tests/dev/dev_env_test.sh:811 (dev-proofs)
- last seen: 2026-10-29T14:34:25Z

### L-006 - Count a deleted parent's child rows by the foreign key value captured before the deletion, never through a join on the parent row
- signal: `spec_precision_gap` · recurrence: 1 feature(s) · scope: `postgres` · harmful: 0
- features: delete-account
- evidence: C20 - tests/dev/dev_env_test.sh:751 (postgres)
- last seen: 2026-10-29T14:34:25Z

### L-007 - Give every error branch the screen renders its own check, including the generic request failure the wireframe does not draw
- signal: `ac_gap` · recurrence: 1 feature(s) · scope: `web` · harmful: 0
- features: delete-account
- evidence: M-08 - web/src/routes/(app)/conta/+page.svelte:117 (web)
- last seen: 2026-10-29T14:34:26Z

### L-008 - A check's proof command must name a test-name filter that matches every test the claim relies on
- signal: `spec_precision_gap` · recurrence: 1 feature(s) · scope: `checks` · harmful: 0
- features: delete-account
- evidence: C30 - .specs/features/delete-account/checks.md:118 (checks)
- last seen: 2026-10-29T14:34:26Z

### L-009 - Re-run every DEV proof in the verifier's own environment before closing a feature, because a browser-driven proof can depend on state the author's run happened to have
- signal: `gate_fail` · recurrence: 1 feature(s) · scope: `dev-proofs` · harmful: 0
- features: delete-account
- evidence: validate_verification.py delete-account exit 1 (dev-proofs)
- last seen: 2026-10-29T14:34:26Z

### L-010 - Prove a keyboard convention at the mechanism the HTML spec defines it in: implicit submission is a click on the form's default button, so click that button instead of calling form.requestSubmit(), which submits with the form as submitter and ignores the button's disabled state
- signal: `spec_precision_gap` · recurrence: 1 feature(s) · scope: `web` · harmful: 0
- features: delete-account
- evidence: C35 - web/src/routes/(app)/conta/page.test.ts:217 (web)
- last seen: 2026-10-29T15:09:10Z

### L-011 - A vacuity guard must record a before count for every table the assertion counts, including the parent row the catalogue walk never returns
- signal: `spec_precision_gap` · recurrence: 1 feature(s) · scope: `postgres` · harmful: 0
- features: delete-account
- evidence: C16 - api/internal/app/account/deletion_test.go:137 (postgres)
- last seen: 2026-10-29T15:09:15Z

### L-013 - A count that filters by status needs a case with rows of another status in the same subject, or dropping the filter leaves every assertion green.
- signal: `surviving_mutant` · recurrence: 1 feature(s) · scope: `api` · harmful: 0
- features: documents
- evidence: api/internal/adapters/out/postgres/db/subjects.sql.go:63 (api)
- last seen: 2026-11-17T22:36:55Z

### L-015 - A new migration takes over 'the last migration' from the previous item's test: run the whole package, not only the proofs a check names, because a regression inside an unnamed existing test is invisible to a per-proof run.
- signal: `gate_fail` · recurrence: 1 feature(s) · scope: `api` · harmful: 0
- features: documents
- evidence: api/migrations/migrations_test.go:110 (api)
- last seen: 2026-11-17T22:36:55Z

### L-016 - Assert the not-found branch of any lookup-and-mutate helper, not only the case that finds a row
- signal: `surviving_mutant` · recurrence: 1 feature(s) · scope: `web-components` · harmful: 0
- features: events-channel
- evidence: web/src/lib/components/paginated-list.svelte:61 (web-components)
- last seen: 2026-11-20T14:59:35Z

### L-017 - Give every behaviour named in the plan's Assumptions a check, because an assumption the code implements is a branch nothing else asserts
- signal: `ac_gap` · recurrence: 1 feature(s) · harmful: 0
- features: events-channel
- evidence: plan.md Assumptions row 1
- last seen: 2026-11-20T14:59:44Z

### L-020 - Force the interleaving a concurrency claim names, because goroutines started together can still run in sequence and leave the branch they race for asserted by nothing
- signal: `surviving_mutant` · recurrence: 1 feature(s) · scope: `api` · harmful: 0
- features: delete-document
- evidence: api/internal/adapters/out/postgres/documents.go:135 (api)
- last seen: 2026-11-22T19:20:01Z

### L-021 - Prove an error-mapping branch against a double that returns that error, because a real dependency which never produces it leaves the branch dead and the proof green either way
- signal: `surviving_mutant` · recurrence: 1 feature(s) · scope: `api` · harmful: 0
- features: delete-document
- evidence: api/internal/adapters/out/s3/s3.go:68 (api)
- last seen: 2026-11-22T19:20:01Z

### L-022 - Give every state a wireframe's state table names its own check, including a loading state that only disables a button
- signal: `ac_gap` · recurrence: 1 feature(s) · scope: `web` · harmful: 0
- features: delete-document
- evidence: web/src/lib/components/delete-pdf-modal.svelte:81 (web)
- last seen: 2026-11-22T19:20:01Z

### L-023 - Map a route's status member to a proof that sends a request, not to one that reads the contract document
- signal: `spec_precision_gap` · recurrence: 1 feature(s) · scope: `checks` · harmful: 0
- features: delete-document
- evidence: C1 - .specs/features/delete-document/checks.md Coverage (checks)
- last seen: 2026-11-22T19:20:01Z

### L-024 - A proof that reads with SELECT ... FOR UPDATE cannot interleave two writers: the second blocks until the first commits and then finds no row, so the branch after its read is never reached
- signal: `surviving_mutant` · recurrence: 1 feature(s) · scope: `postgres` · harmful: 0
- features: delete-document
- evidence: R2-F2 - api/internal/adapters/out/postgres/documents_test.go:251 (postgres)
- last seen: 2026-11-22T21:59:58Z

### L-025 - Assert the icon of an action the design draws with one, because an arrangement expectation compares textContent and cannot see a glyph that is missing
- signal: `ac_gap` · recurrence: 1 feature(s) · scope: `web` · harmful: 0
- features: delete-document
- evidence: web/src/lib/testing/arrangement.ts:25 (web)
- last seen: 2026-11-24T03:03:24Z

### L-026 - Never end a shell proof's EXIT trap with a command that fails when it has nothing to do, such as pkill: under set -e the trap aborts and the script exits non-zero after printing PASS
- signal: `gate_fail` · recurrence: 1 feature(s) · scope: `dev-proofs` · harmful: 0
- features: delete-document
- evidence: tests/dev/dev_env_test.sh:1587 (dev-proofs)
- last seen: 2026-11-24T03:19:30Z

### L-027 - When a guard rejects input that an earlier guard already rejects, assert a case that only the last guard can reject
- signal: `surviving_mutant` · recurrence: 1 feature(s) · scope: `maintenance` · harmful: 0
- features: periodic-cleanup
- evidence: api/internal/app/maintenance/maintenance.go:163 (maintenance)
- last seen: 2026-11-24T20:21:58Z

### L-028 - Do not name a library option in a claim unless the proof can read it back; assert its effect instead
- signal: `ac_gap` · recurrence: 1 feature(s) · scope: `jobs` · harmful: 0
- features: periodic-cleanup
- evidence: C18 (jobs)
- last seen: 2026-11-24T20:22:06Z

### L-029 - Assert the value a log field carries, not just that the field name is present
- signal: `spec_precision_gap` · recurrence: 1 feature(s) · scope: `observability` · harmful: 0
- features: periodic-cleanup
- evidence: C19 (observability)
- last seen: 2026-11-24T20:22:06Z

### L-030 - Every surface the plan's prose promises needs an acceptance criterion, or the build ships only the criterion
- signal: `spec_deviation` · recurrence: 1 feature(s) · harmful: 0
- features: periodic-cleanup
- evidence: .specs/features/periodic-cleanup/plan.md Flow step 7
- last seen: 2026-11-24T20:22:06Z

### L-031 - Name a proof only after confirming the test exists: a go test -run pattern that matches nothing exits zero
- signal: `ac_gap` · recurrence: 1 feature(s) · scope: `tests` · harmful: 0
- features: quiz-preparation
- evidence: C74 - api/internal/app/events/events.go:83 (tests)
- last seen: 2026-11-28T01:25:35Z

### L-032 - When a feature adds an event name, extend the hub's dispatch and its existing test in the same change, or the name is emitted and dropped
- signal: `spec_deviation` · recurrence: 1 feature(s) · scope: `events` · harmful: 0
- features: quiz-preparation
- evidence: C74 - api/internal/app/events/events_test.go:60 (events)
- last seen: 2026-11-28T01:25:45Z

### L-033 - A flat document-order list of kind and text does not prove a screen's composition: assert regions, nesting and icons too
- signal: `spec_deviation` · recurrence: 1 feature(s) · scope: `web` · harmful: 0
- features: quiz-preparation
- evidence: C53 - web/src/lib/testing/arrangement.ts:6 (web)
- last seen: 2026-11-28T01:25:45Z

### L-034 - Assert every indicator the acceptance criterion names, not only its text: an element nobody looks for is an element nobody renders
- signal: `ac_gap` · recurrence: 1 feature(s) · scope: `web` · harmful: 0
- features: quiz-preparation
- evidence: C52 - web/src/routes/(app)/disciplinas/[subject_id]/preparando/+page.svelte:114 (web)
- last seen: 2026-11-28T01:25:45Z

### L-035 - A check naming concrete durations must be proven with those durations, not with a stand-in the test shrank
- signal: `spec_precision_gap` · recurrence: 1 feature(s) · scope: `tests` · harmful: 0
- features: quiz-preparation
- evidence: C22 - api/internal/adapters/out/ai/failover_test.go:99 (tests)
- last seen: 2026-11-28T01:25:45Z

### L-036 - Assert every value of a labelled counter, one observation per value
- signal: `ac_gap` · recurrence: 1 feature(s) · scope: `telemetry` · harmful: 0
- features: quiz-preparation
- evidence: C71 - api/internal/adapters/in/jobs/quizzes_test.go:276 (telemetry)
- last seen: 2026-11-28T01:25:45Z

### L-037 - Run the verification gate before declaring a feature done, not after merging it
- signal: `gate_fail` · recurrence: 1 feature(s) · scope: `process` · harmful: 0
- features: quiz-preparation
- evidence: .specs/features/quiz-preparation/verification.md (process)
- last seen: 2026-11-28T01:25:45Z

### L-038 - A wrapping flex row with a full-basis child is a column: give the text block its own element instead of letting a line take 100 percent
- signal: `spec_deviation` · recurrence: 1 feature(s) · scope: `web` · harmful: 0
- features: quiz-preparation
- evidence: C61 - web/src/lib/components/session-card.svelte:130 (web)
- last seen: 2026-11-28T02:08:16Z

### L-039 - Prove an event is emitted inside its transaction by rolling that transaction back and asserting silence, per event and not once per channel
- signal: `ac_gap` · recurrence: 1 feature(s) · scope: `events` · harmful: 0
- features: quiz-preparation
- evidence: C31 - api/internal/app/quiz/generation_test.go:567 (events)
- last seen: 2026-11-28T02:08:16Z

### L-040 - Fail the build when a screen names a style class the design system does not define: an unmatched class ships as the browser default
- signal: `spec_deviation` · recurrence: 1 feature(s) · scope: `web` · harmful: 0
- features: quiz-preparation
- evidence: web/src/lib/styles/app.css:131 (web)
- last seen: 2026-11-28T17:39:15Z

### L-041 - Assert a screen's region composition with regions(), not only its flat arrangement: a flat list in document order cannot tell one row of two regions from the same elements stacked.
- signal: `spec_deviation` · recurrence: 1 feature(s) · scope: `web-ui` · harmful: 0
- features: resume-end-session
- evidence: web/src/lib/testing/arrangement.ts:21 (web-ui)
- last seen: 2026-11-30T13:45:07Z

### L-042 - Give every branch of a decision table a case in its own layer, including the branch a boundary test already exercises.
- signal: `ac_gap` · recurrence: 1 feature(s) · scope: `test-policy` · harmful: 0
- features: resume-end-session
- evidence: api/internal/app/quiz/end_test.go:79 (test-policy)
- last seen: 2026-11-30T13:45:11Z

### L-043 - Numa check de arranjo de tela, afirme também as regiões do container com regions(), não só a ordem achatada de arrangement(): o helper só enxerga h1, h2, p, .field, button, a e progress, então um bloco de rádios, checkboxes ou itens de lista pode mudar de lugar com a check passando
- signal: `surviving_mutant` · recurrence: 1 feature(s) · scope: `web-components` · harmful: 0
- features: report-question
- evidence: verification.md G1 - report-question round 1 (web-components)
- last seen: 2026-11-30T19:34:39Z

### L-044 - Build a fixture row that satisfies every conjunct but the one under test, or a filter's later condition is never exercised
- signal: `surviving_mutant` · recurrence: 1 feature(s) · scope: `web` · harmful: 0
- features: quiz-history
- evidence: web/src/routes/(app)/sessoes/[quiz_id]/respostas/page.test.ts:20 (C27) (web)
- last seen: 2026-12-01T11:00:40Z

### L-045 - Render an indicator the frame draws as an element a selector can reach, never as a CSS ::after, or no check can assert it
- signal: `ac_gap` · recurrence: 1 feature(s) · scope: `web` · harmful: 0
- features: quiz-history
- evidence: web/src/routes/(app)/disciplinas/[subject_id]/historico/+page.svelte:173 (C15) (web)
- last seen: 2026-12-01T11:00:47Z

### L-046 - Check which tags the arrangement helper sweeps before trusting its exact match, because an element outside that set passes unseen
- signal: `ac_gap` · recurrence: 1 feature(s) · scope: `web` · harmful: 0
- features: quiz-history
- evidence: web/src/lib/testing/arrangement.ts:6 (C23) (web)
- last seen: 2026-12-01T11:00:52Z

### L-047 - Assert a screen's regions with the regions helper whenever the frame draws a row as two side-by-side areas, because a flat arrangement cannot tell them from a stack
- signal: `ac_gap` · recurrence: 1 feature(s) · scope: `web` · harmful: 0
- features: quiz-history
- evidence: web/src/routes/(app)/disciplinas/[subject_id]/historico/page.test.ts:60 (C14) (web)
- last seen: 2026-12-01T11:00:56Z

### L-048 - Assert a screen state's regions() as well as its flat arrangement(), because lifting elements out of their layout column keeps the document order and passes every copy and order test
- signal: `surviving_mutant` · recurrence: 1 feature(s) · scope: `web-screens` · harmful: 0
- features: delete-document-session
- evidence: web/src/routes/(app)/disciplinas/[subject_id]/preparando/page.test.ts:249 (web-screens) (web-screens)
- last seen: 2026-12-01T13:31:32Z

### L-049 - Give a check whose claim names an HTTP status or response shape a proof that crosses the HTTP boundary, because a test asserting only the domain error settles the mapping nobody ran
- signal: `ac_gap` · recurrence: 1 feature(s) · scope: `api` · harmful: 0
- features: delete-document-session
- evidence: C24 api/internal/app/quiz/quiz_test.go:340 (api) (api)
- last seen: 2026-12-01T13:31:32Z

### L-050 - Prove a lock-order claim with a test that holds the lock in one transaction and asserts the second waits, because a two-goroutine race test cannot hit a microsecond window and passes without the lock
- signal: `surviving_mutant` · recurrence: 1 feature(s) · scope: `api` · harmful: 0
- features: delete-document-session
- evidence: C24 api/internal/app/document/document.go:181 LockSubject removed, TestDeleteDocumentRacesAPreparation and TestPrepareRacesADocumentDeletion stay green (api) (api)
- last seen: 2026-12-01T13:31:33Z

### L-051 - Pin the order of a lock sequence by probing from the holding transaction that the waiter has not yet taken the later locks (NOWAIT), because a proof that only sees the final outcome passes with the lock moved
- signal: `surviving_mutant` · recurrence: 1 feature(s) · scope: `api` · harmful: 0
- features: delete-document-session
- evidence: C24 api/internal/app/document/adjusts_test.go:590 LockSubject moved after Documents().Delete, TestDeleteDocumentLocksTheSubject stays green (api) (api)
- last seen: 2026-12-01T13:31:33Z

### L-052 - Pin every lock in a sequence by moving each one past its successors and requiring a proof to fail per move, because a probe on one lock leaves the order of the others free
- signal: `surviving_mutant` · recurrence: 1 feature(s) · scope: `api` · harmful: 0
- features: delete-document-session
- evidence: door 2 api/internal/app/document/document.go:188 LockQuizzes moved after Documents().Delete, both lock proofs stay green and a concurrent answer deadlocks 40P01 (api) (api)
- last seen: 2026-12-01T13:31:33Z

### L-053 - List every step of a locking transaction, reads included, and pin the position of each against the lock that protects it, because a read before the lock is a lock-order freedom no lock probe sees
- signal: `surviving_mutant` · recurrence: 1 feature(s) · scope: `api` · harmful: 0
- features: delete-document-session
- evidence: door 2 api/internal/app/document/document.go:184 QuizzesOfDocument read before LockSubject, both lock proofs stay green and a session created under the subject lock is left empty in_progress (api) (api)
- last seen: 2026-12-01T13:31:33Z

### L-054 - Check the lock order the design prescribes against every other transaction that locks the same rows, because a prescribed order that inverts the worker's order deadlocks and no sequential test sees it
- signal: `spec_deviation` · recurrence: 1 feature(s) · scope: `api` · harmful: 0
- features: delete-document-session
- evidence: G8 api/internal/app/document/document.go:262 LockPreparation after Documents().Delete deadlocks 40P01 with generation.go:261 (api) (api)
- last seen: 2026-12-01T13:31:33Z

### L-055 - Count the foreign-key key share an insert takes on its parent row as a lock when proving a transaction deadlock-free, because a FOR UPDATE held on the parent conflicts with it and one interleaving does not cover the other paths
- signal: `ac_gap` · recurrence: 1 feature(s) · scope: `api` · harmful: 0
- features: delete-document-session
- evidence: G9 api/internal/app/document/document.go:181 FOR UPDATE on subjects vs generation.go:261 INSERT INTO quizzes FOR KEY SHARE, 40P01 at b45b267; C32 proves only the questions path (api) (api)
- last seen: 2026-12-01T13:31:33Z

## Quarantined (failed when applied - ignore)

A confirmed lesson that recurred alongside failure. Kept for the maintainer to review.

_none_
