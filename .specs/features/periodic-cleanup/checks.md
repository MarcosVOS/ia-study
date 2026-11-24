# 0015 Periodic cleanup checks

Profile: standard
Plan: `.specs/features/periodic-cleanup/plan.md`

21 checks in 3 slices · 2 one-way doors · 0 open, of which 0 block

Round 1 of the verification failed this set, and the fixes are in it: C10's four keys were
all refused before reaching the canonical-key guard, so a mutant that deleted the guard
survived - two spellings `uuid.Parse` accepts (bare hex, uppercase) now reach it, and the
same mutant fails the test; C18 claimed `RunOnStart` and an `ID` that no proof asserted, and
now names the id assertion River does expose and the two proofs that settle the effect; and
the plan promised the counts on the job's span where only the log line carried them, so the
worker now sets them and C19 asserts both. The plan said "five counts" where there are four. Round 2 passed and left three notes; two were
artifact hygiene and are fixed here, and the third - C19 asserting names and not values, which a
swap of two labels would survive - is closed by C19 above, whose test now gives one sweep exactly
one row to take.

C14 was corrected before the code that closes it: it asked the DEV proof for an object
older than 24 h, and nothing in DEV can produce one - a real storage stamps the object with
now, and the worker reads the real clock. Shortening ADR-0007's window through configuration
would put the in-flight uploads of a real deployment one environment variable away from being
deleted, so the removal half stays where the clock can be moved safely (C7), and the DEV proof
keeps the half that matters there: what the sweep must never take.

C11 was corrected before the code that closes it: it asked for the pagination to be proven
once at the service's layer and once at the adapter's, but `ObjectStore.List` answers one
flat slice, so the service cannot tell a second page from a longer first one. The loop is
the adapter's only decision and is proven there, with the page size forced to one.

## Checks

Grouped by the plan's slices; numbering runs across the whole feature.

### S1 - the database stops accumulating dead rows · 6 files · 34 KB · ~9k

**C1** - A `sessions` row whose `last_used_at` is older than `user.SessionMaxIdle` is deleted, and one inside the window stays, with the boundary itself asserted on both sides (AC 1, RNF-22)
Proof: `go -C api test ./internal/app/maintenance -run 'TestCleanup/sessions' -count=1`

**C2** - A `password_resets` row with `used_at` set, and one whose `expires_at` is in the past, are both deleted; an unused link that has not expired stays (AC 2)
Proof: `go -C api test ./internal/app/maintenance -run 'TestCleanup/password_resets' -count=1`

**C3** - A `login_attempts` row older than the 15-minute window of RNF-19 is deleted and a newer one stays, and the window comes from the same constant the counter reads, not a second literal (AC 3, plan assumption)
Proof: `go -C api test ./internal/app/maintenance -run 'TestCleanup/login_attempts' -count=1`
Proof: `go -C api test ./internal/app/maintenance -run 'TestCleanupWindowsComeFromTheDomain' -count=1`

**C4** - The cleanup deletes no row of `users`, `subjects`, `documents` or `pages`, and leaves a student whose session, link and attempt are all still valid untouched (AC 4)
Proof: `go -C api test ./internal/app/maintenance -run 'TestCleanup/touches_nothing_else' -count=1`

**C5** - Running the cleanup twice over the same database deletes nothing the second time and answers success (AC 5, idempotency)
Proof: `go -C api test ./internal/app/maintenance -run 'TestCleanup/runs_twice' -count=1`

**C6** - Each of the three database sweeps is one statement scoped by its own time column, so a row that becomes stale between two runs is taken by the next one and no read decides what the statement already decides (AC 1, AC 2, AC 3)
Proof: `go -C api test ./internal/adapters/out/postgres -run 'TestCleanupStatementsDeleteOnlyWhatIsStale' -count=1`

### S2 - the storage stops holding files nobody can reach · 5 files · 27 KB · ~7k

**C7** - An object under `documents/` older than 24 h whose id has no `documents` row is removed from the bucket (AC 6, ADR-0007)
Proof: `go -C api test ./internal/app/maintenance -run 'TestCleanup/orphan_object' -count=1`

**C8** - An object whose id still has a `documents` row is left, in each of the three statuses a PDF can hold (`processing`, `ready`, `rejected`) (AC 7)
Proof: `go -C api test ./internal/app/maintenance -run 'TestCleanup/object_with_a_row' -count=1`

**C9** - An object under `documents/` younger than 24 h is left, including one stored seconds ago, so an upload between its object and its row is never taken (AC 8, door 2)
Proof: `go -C api test ./internal/app/maintenance -run 'TestCleanup/object_too_young' -count=1`

**C10** - A key that does not match `documents/<uuid>.pdf` is left whatever its age: another prefix, a bare name, `documents/<not-a-uuid>.pdf`, and the two spellings `uuid.Parse` accepts that `ObjectKey` never writes - the bare 32 hex digits and the uppercase form - which is the guard a round-1 mutant survived (AC 9, door 2)
Proof: `go -C api test ./internal/app/maintenance -run 'TestCleanup/foreign_keys' -count=1`

**C11** - The listing walks every page of the storage, so an object past the first page reaches the sweep at all: with the page size forced to one, a bucket of three objects answers all three (AC 10)
Proof: `go -C api test ./internal/adapters/out/s3 -run 'TestStoreList/walks_every_page' -count=1`

**C12** - `Store.List` answers every key under the prefix with the instant the storage holds for it, against the real storage, and an empty prefix listing answers no key (AC 6, AC 10)
Proof: `go -C api test ./internal/adapters/out/s3 -run 'TestStoreList' -count=1`

**C13** - A storage that refuses a delete makes the job fail, so River retries it, and the rows the database sweeps already deleted stay deleted (AC 11)
Proof: `go -C api test ./internal/app/maintenance -run 'TestCleanup/storage_refuses' -count=1`

**C14** - In DEV, with the real worker and the real storage, the cleanup leaves both an object a PDF owns and an orphan younger than 24 h - the two cases where a delete would destroy a student's file (AC 7, AC 8)
Proof: `tests/dev/dev_env_test.sh maintenance_keeps_the_objects_it_must`

### S3 - it runs by itself, once an hour · 4 files · 22 KB · ~6k

**C15** - The worker's River configuration registers `maintenance.cleanup` as a periodic job at an interval of exactly one hour, in the one configuration both the worker executable and the integration tests build (AC 12, door 1)
Proof: `go -C api test ./internal/adapters/in/jobs -run 'TestConfigRegistersTheCleanup' -count=1`

**C16** - The cleanup's kind is `maintenance.cleanup` and its queue is `documents`, and `.env.example`'s `WORKER_QUEUES` names that queue, so the kind is served where it is scheduled (AC 12, door 1, ADR-0008 rule 7)
Proof: `go -C api test ./internal/adapters/in/jobs -run 'TestConfigRegistersTheCleanup' -count=1`

**C17** - A `maintenance.cleanup` job enqueued into the `documents` queue is completed by the worker, which is what proves the kind has a worker behind it (AC 12)
Proof: `go -C api test ./internal/adapters/in/jobs -run 'TestCleanupJob/runs' -count=1`

**C18** - The periodic job is registered under the ID `maintenance.cleanup`, which is what makes River refuse a second registration of the same task, and under no other id; `RunOnStart` is settled by its effect, since a client that has just started runs one with nobody enqueuing it (AC 13, plan assumption)
Proof: `go -C api test ./internal/adapters/in/jobs -run 'TestCleanupJob/registered_under_its_id' -count=1`
Proof: `go -C api test ./internal/adapters/in/jobs -run 'TestCleanupJob/runs' -count=1`
Proof: `tests/dev/dev_env_test.sh maintenance_runs_on_schedule`

**C19** - A finished cleanup reports how many rows each of the three database sweeps deleted and how many objects the storage sweep removed - four counts, each by name **and by value**, in the job's log line and on the job's span, so a run that logged one count under another's label is caught (AC 14, ADR-0015)
Proof: `go -C api test ./internal/adapters/in/jobs -run 'TestCleanupJob/logs_the_counts' -count=1`

**C20** - A sweep that fails makes the job return that error to River, and the sweeps that already ran are not undone (AC 15)
Proof: `go -C api test ./internal/adapters/in/jobs -run 'TestCleanupJob/reports_a_failure' -count=1`

**C21** - In DEV, the running worker schedules the cleanup on the `documents` queue by itself, with nobody enqueuing it, and a session, a link and an attempt that are past their windows are gone after it runs (AC 12, AC 13, AC 1, AC 2, AC 3)
Proof: `tests/dev/dev_env_test.sh maintenance_runs_on_schedule`

## Coverage

| Set (size) | Member -> proof | Unproven |
| --- | --- | --- |
| the sweeps the task runs (4) | `sessions` C1 · `password_resets` C2 · `login_attempts` C3 · orphan objects C7 | - |
| each sweep's stale/fresh pair, which the backlog requires (4) | sessions C1 · password resets C2 · login attempts C3 · objects C7 and C9 | - |
| `password_resets` reasons to delete (3) | `used_at` set C2 · `expires_at` past C2 · neither, so it stays C2 | - |
| what the orphan sweep must not delete (5) | a key with a row C8 and C14 · a key younger than 24 h C9 and C14 · a key outside the prefix C10 · a key inside it that is not a uuid C10 · a uuid spelled as `ObjectKey` never writes it C10 | - |
| document status behind a kept object (3) | `processing` C8 · `ready` C8 · `rejected` C8, table-driven over all 3 | - |
| `ObjectStore.List` against the real storage (3) | keys under the prefix C12 · the instant each was stored C12 · more than one page C11 | - |
| the job's outcomes (3) | every sweep succeeds C17 and C19 · a sweep fails C13 and C20 · run twice over the same data C5 | - |
| startup config: the periodic registration (2 assemblies) | the River config the worker executable and the tests both build C15 and C18 · the DEV worker process scheduling it for real C21 | - |
| the counts the run reports (4) | sessions C19 · password resets C19 · login attempts C19 · objects C19, each asserted by name and value, in the log line and on the span | - |

- Claims about what the storage holds: C7, C8, C9, C10, C11, C12, C13, C14 - each has a proof against a real object storage (ADR-0017), never a double
- Claims about what a statement deletes: C1 to C6 - each asserted against a real PostgreSQL, with the surviving row named as well as the deleted one
- No check claims more than the single case its proof exercises, except where the row says table-driven

## Test policy

ADR-0017 answers which level proves this code - pure rules as unit tests, anything touching
PostgreSQL, the storage or the queue as integration tests against real services. It does not
answer how much of a decision table's input space a proof must assert, which is what these rows
add. They are the same four rows items 0011 to 0014 built under.

| Code | Required proofs | Coverage expectation |
| --- | --- | --- |
| Decides, reached across a boundary | one at the boundary **and** one at its own layer | the contract at the boundary; one asserted case per row of the decision table at its own layer |
| Decides, not reached across a boundary | one at its own layer | one asserted case per row of the decision table |
| Entry point that decides nothing | one at the boundary | accepted input, each rejected input, each error path |
| Instrumentation, pass-throughs | none of its own | covered by its consumer's proof |

Evidence:

- `internal/app/maintenance`'s orphan sweep: per key it decides over 4 rows - the key is not
  this product's, the object is too young, the id still has a row, or it goes - and it is not
  reached across a boundary, so it owes a proof at its own layer with one asserted case per row
  (C7, C8, C9, C10). This is the file where a wrong decision destroys a student's PDF, and the
  only one in this item where that is true
- `internal/app/maintenance`'s three database sweeps: each forwards one statement and sums what
  it deleted - no conditional decides the result -> instrumentation of the statements, whose own
  decision is the `WHERE` clause, proven where that clause runs (C1, C2, C3, C6)
- `internal/adapters/out/postgres`'s cleanup statements: each `WHERE` is a boundary rule over 2
  rows, stale and fresh -> decides, proven at its own layer against the real database (C6), with
  the pairs also asserted through the service (C1, C2, C3)
- `internal/adapters/out/s3`'s `List`: it forwards the paginator and maps each page onto the
  port's shape - the pagination loop is the one thing it decides, over 2 rows (one page, more
  than one) -> decides, proven at its own layer against the real storage (C12, and the
  multi-page row by C11, `TestStoreList/walks_every_page`)
- `internal/adapters/in/jobs`'s cleanup worker: it calls `Run` and returns its error -> entry
  point that decides nothing, proven at the boundary over its accepted path and its error path
  (C17, C19, C20)
- the periodic registration in `jobs.Config`: a value, not a branch -> instrumentation, but its
  identity is door 1, so it is asserted directly in both assemblies: the kind, the queue and the
  interval from the configuration (C15, C16), the id from the client River builds out of it
  (C18), and the whole of it from the DEV worker that schedules it for real (C21). Round 1 of
  the verification found this row unmet, because the id was asserted nowhere and
  `river.PeriodicJob` keeps its options unexported - `PeriodicJobs().RemoveByID` is where River
  exposes it
- closest analogue in the repo: `internal/app/document`'s refusal dispatch, proven at its own
  layer over every reason after a verification found the end-to-end path standing in for it

Cost: 6 proofs at their own layer (C6, C7, C8, C9, C10, C12) across 3 files, on top of the job's
boundary proofs. Without these rows, the four-row decision that chooses which object to destroy
would be proven only by the DEV path that happens to traverse it.

## Swept

- validation: C10 for a key the sweep cannot parse; the task takes no input to validate
- failure modes: C13 and C20 for a sweep that fails mid-run, C5 for what a retry then does
- idempotency: C5 - the whole task is safe to run twice, which is what makes River's retry safe
- authorization: existing - the queue is reachable only from inside the application, and the job runs as the worker with no student's identity (ADR-0008)
- concurrency: C18 - only the elected leader schedules, so two worker processes do not double the run. Two cleanups overlapping would still be safe by C5, where each statement is scoped by time and the orphan sweep's deletes are idempotent (item 0013 door 3)
- data lifecycle: C1, C2, C3 and C7 are the lifecycle - this item is the retention of RNF-22, RNF-19, RNF-21 and ADR-0007's 24 h. River's own 7-day retention is out of scope (ADR-0008 rule 6)
- dependency failure: C13 for a storage that refuses; a database that refuses fails the job the same way, by C20
- state transitions: C8 over the three statuses a PDF can hold while its object must be kept; the task itself holds no state between runs
- observability: C19 for the four counts, over the traced middleware that already spans every job by kind (ADR-0015)

## Handoff

Arithmetic, from `wc -c` of the files each slice touches, divided by four:

- S1 = 9k (34 KB: the ports, the users queries and adapter, the new maintenance service and its
  test, and the postgres statement test)
- S2 adds the s3 adapter and its test, the documents adapter and the DEV harness's new proof at 16k
- S3 adds the jobs adapter, its test and the worker's wiring at 22k
- 22k is far under the 150k budget - one builder, no cut
- Mechanism: one builder
