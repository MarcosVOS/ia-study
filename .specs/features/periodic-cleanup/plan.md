# 0015 Periodic cleanup

## Problem

Four kinds of row and one kind of object accumulate with nothing able to remove them, and
every one of them is already written down as somebody's job:

- A login session unused for 30 days is refused at authentication - `Session.Expired`
  decides it (`api/internal/domain/user/user.go:123`) - but its row stays for ever, and
  with it the hash of a token that is still a credential's shadow. RNF-22 says the session
  expires; today it only stops working.
- A password reset link that was used or ran out keeps its row and its `token_hash`, which
  holds the unique index entry of a link nobody can use again.
- `login_attempts` only loses rows on a successful login (`ClearFailures`). Every failed
  attempt of an address that never logs in - which is exactly the address an attacker is
  guessing - stays for ever, and the counter of RNF-19 only ever reads the last 15 minutes
  of it.
- An object with no PDF is what ADR-0007 accepts as the cost of its upload order ("se o
  banco falhar, sobra um objeto sem PDF, que a limpeza periódica apaga depois de 24
  horas"). That cleanup does not exist, so the object stays for ever, and the same is true
  of an object whose removal job of item 0013 was discarded after its three attempts - its
  plan defers that case here by name.

Evidence: `docs/backlog/0015-tarefas-periodicas.md` lists the four, `ADR-0007` and
`ADR-0008` rule 7 fix where they run, and `.specs/features/delete-document/plan.md:139`
records the deferral. This is construction, not measured pain - the pilot starts after
item 0020, and nothing here is visible to a student.

When this ships, the four stop accumulating on their own, once an hour, and a storage bill
and a `sessions` table stop growing with rows and files nobody can reach.

## Flow

This reuses the `documents` queue and the River worker of ADR-0008, the `UnitOfWork`, the
`ObjectKey` rule that derives a key from a PDF's id (item 0011 door 3), the `Store.Delete`
that already treats an absent key as success (item 0013 door 3), and the traced job
middleware that spans and logs every job by kind. It adds no dependency and no table.

1. River's periodic scheduler, on the elected leader - `maintenance.Cleanup` into the `documents` queue, once an hour (door 1)
2. `documents` worker (exists) -> `maintenance.Service` (new, no door - placement per conventions) - runs the four sweeps in the order of `docs/sequence-diagrams.md#tarefas-periódicas`, each one on its own transaction, and reports how many rows each took
3. `Tx.Users()` (exists) - three statements: sessions idle past `SessionMaxIdle`, password resets used or expired, login attempts older than the window of RNF-19
4. `ObjectStore.List` (new port method) - the keys under `documents/` with the instant each was stored
5. `Tx.Documents()` (exists, gains one read) - of the ids those keys carry, which ones still have a row
6. `Store.Delete` (exists) - only a key older than 24 h whose id has no row (door 2)
7. out: nothing an API answers. The job's own span and log line carry the four counts (ADR-0015), and the next run starts an hour later

A sweep that fails fails its job: River retries the whole job by the policy of ADR-0008,
and every sweep is written to be safe to run twice.

## Impact

| Front | What changes |
| --- | --- |
| domain | new term: `limpeza periódica` - the hourly task that removes what no request removes; it lives in `app/maintenance` and is the name `docs/sequence-diagrams.md` and ADR-0007 already use. No existing term changes meaning |
| stored data | nothing to migrate and no migration: no row changes shape. The first run deletes rows that are already dead by their own tables' rules - an expired session, a used link, an attempt outside the window - and in DEV there are few of them |
| contract | none: the task answers no route, so `openapi.yaml` does not change |
| jobs | one new River kind in the existing `documents` queue, and the worker gains the periodic scheduler it did not have. `WORKER_QUEUES` does not change, so no `.env` of anyone's needs touching |
| storage | the `ObjectStore` port gains `List`, and the s3 adapter implements it over `ListObjectsV2` with its paginator. It is the first time this product reads the bucket's contents rather than one known key |
| observability | one more job kind in the traced middleware, with its counts; nothing else is instrumented |
| tests | the jobs adapter's test suite gains the periodic registration, and the DEV harness gains a proof that the worker schedules it |

## Relations

`None - no stored-data shape change`

The three sweeps delete rows of tables that already exist with the columns they need:
`sessions.last_used_at` (indexed, `00003_accounts.sql:21`), `password_resets.expires_at`
and `used_at` (`00004_password_resets.sql`), and `login_attempts.attempted_at`
(`00003_accounts.sql:29`).

## Surface

`None - nothing consumed outside`

The task is reached by the scheduler, never by a caller: no route, no flag, no command of
its own.

## Landing

| One-way door | Literal shape | Alternative rejected |
| --- | --- | --- |
| 1. The task's identity and its schedule | River kind `maintenance.cleanup` in queue `documents`, empty args, registered as `river.NewPeriodicJob(river.PeriodicInterval(time.Hour), …, &river.PeriodicJobOpts{ID: "maintenance.cleanup", RunOnStart: true})` on the worker's client, so only the elected leader schedules it and two worker processes cannot double it | (a) a cron outside the application: another thing to deploy and to watch, and ADR-0008 rule 7 already placed periodic tasks in this queue; (b) four kinds, one per sweep: four schedules to keep in step, four failure surfaces, and the order the sequence diagram fixes would stop being expressed anywhere |
| 2. What the orphan sweep is allowed to delete | three conditions, all required: the key matches `documents/<uuid>.pdf` exactly, the object is older than 24 h, and no `documents` row has that id | Deleting whatever the bucket holds with no row behind it: the bucket is a place other things may one day be written to (a backup, another product's prefix), and a sweep that cannot name what it owns would take them. The 24 h is ADR-0007's own number, and it is what keeps an upload that is between its object and its row - seconds apart - out of reach of the sweep |

- `app/maintenance`, the shape of the port's `List`, and which sweep is a method of what
  are placement: the repo's conventions answer them and a refactor moves them.
- The counts in the job's log line are observability, not a contract: nothing reads them.

## Criteria

### S1: the database stops accumulating dead rows (P1)

The three sweeps of `docs/sequence-diagrams.md#tarefas-periódicas` that run against
PostgreSQL.

**Acceptance Criteria**

1. WHEN the cleanup runs THEN every `sessions` row whose `last_used_at` is older than `user.SessionMaxIdle` (30 days, RNF-22) SHALL be gone, and a row inside that window SHALL stay.
2. WHEN the cleanup runs THEN every `password_resets` row with `used_at` not null, and every row whose `expires_at` is in the past, SHALL be gone, and a link that is unused and still valid SHALL stay.
3. WHEN the cleanup runs THEN every `login_attempts` row whose `attempted_at` is older than 15 minutes (the window of RNF-19) SHALL be gone, and a newer one SHALL stay.
4. The cleanup SHALL delete no row of any other table, and no row of a student's data - `users`, `subjects`, `documents` and `pages` SHALL be untouched by it.
5. WHEN the cleanup runs twice over the same database THEN the second run SHALL delete nothing and SHALL answer success.

**Independent test:** in DEV, age a session, a used link and an attempt past their windows, run the task, and watch those three rows go while their fresh counterparts stay.

### S2: the storage stops holding files nobody can reach (P1)

The orphan sweep ADR-0007 promised.

**Acceptance Criteria**

6. WHEN the cleanup runs THEN every object under `documents/` older than 24 h whose id has no `documents` row SHALL be removed from the bucket.
7. IF an object's id still has a `documents` row THEN the cleanup SHALL leave that object, whatever its age and whatever the PDF's status.
8. IF an object under `documents/` is younger than 24 h THEN the cleanup SHALL leave it, so an upload between its object and its row is never taken.
9. IF a key does not match `documents/<uuid>.pdf` THEN the cleanup SHALL leave it, whatever its age (door 2).
10. WHEN the bucket holds more objects than one storage listing answers THEN the cleanup SHALL walk every page of the listing, so an orphan beyond the first page is still removed.
11. IF the storage refuses a delete THEN the job SHALL fail and be retried by the policy of ADR-0008, and the rows the earlier sweeps deleted SHALL stay deleted.

**Independent test:** in DEV, store an object with no row and backdate it past 24 h, store a second one that a PDF owns, run the task, and watch the first go and the second stay.

### S3: it runs by itself, once an hour (P1)

Nobody triggers it, and what it did is readable afterwards.

**Acceptance Criteria**

12. The worker SHALL register `maintenance.cleanup` as a periodic job of the `documents` queue at an interval of one hour, in the one River configuration both the worker executable and the integration tests build (door 1).
13. WHEN a worker process starts THEN exactly one cleanup SHALL be scheduled per interval across every running worker, because only the elected leader schedules it.
14. WHEN a cleanup finishes THEN its log line SHALL carry how many rows each of the three database sweeps deleted and how many objects the storage sweep removed.
15. IF one sweep fails THEN the job SHALL report the failure to River so it is retried, and the sweeps that already ran SHALL not be undone.

**Independent test:** in DEV, start the worker, see the job scheduled on the `documents` queue, and read its counts in the log.

## Out of scope

| Excluded | Why |
| --- | --- |
| Deleting finished River jobs | ADR-0008 rule 6 gives that to River itself, which already keeps 7 days; the sequence diagram says so in its own note |
| An index for the two sweeps that have none (`password_resets` by `expires_at`, `login_attempts` by `attempted_at`) | both tables are small in the MVP and the sweep runs hourly off the request path; adding an index nobody measured the need for is speculative. The assumption records it so a later item can measure |
| A route, a flag or a command to run the cleanup by hand | nothing in the backlog asks for one, and the DEV proof reaches the task through the queue, as the worker does |
| Deleting a `quiz_preparations` left `running` by a worker that died | the table does not exist yet; item 0017 owns it and its own stuck-state rule |
| A metric or an alert on what the cleanup deleted | ADR-0015 puts the counts in the job's span and log; no requirement asks for a metric, and the thresholds nobody has would be invented here |

## Assumptions

| Assumption | Chosen default | Rationale | Confirmed? |
| --- | --- | --- | --- |
| Where the four sweeps live | one `maintenance.Service` with one `Run`, called by one job worker | the item asks for one periodic task and the sequence diagram fixes the order of the sweeps in one place; splitting them across the aggregates' services would leave the order expressed nowhere | n |
| Whether `RunOnStart` is set | yes | a worker that restarts more often than once an hour would otherwise keep pushing the first run away, and every sweep is safe to run twice (AC 5) | n |
| How the orphan sweep reads an object's age | the `LastModified` the storage answers in the listing | it is what a listing gives, it needs no second call per object, and ADR-0007's 24 h is about how long the object has been sitting there | n |
| The window for `login_attempts` | 15 minutes, read from the same constant the counter of RNF-19 uses, never a second literal | two copies of a window drift, and the item's own wording ("com mais de 15 minutos") is that constant | n |
| What happens to a sweep's error | the job fails with it, so River retries the whole task, and the later sweeps of that run do not happen | the sweeps are independent and safe to repeat, so a retry costs a scan and nothing else; swallowing an error would hide a storage outage for ever | n |

**Open questions:** none - all resolved or logged above.

## Observable

| Surface | Decision | Landing |
| --- | --- | --- |
| scheduled task `maintenance.cleanup` | output format and verbosity | AC 14 - the four counts in the job's log line, and the same four on its span, which is what ADR-0015 gives every job |
| scheduled task `maintenance.cleanup` | every flag and its default | n/a - the task takes no argument; its only setting is the interval, which AC 12 fixes |
| scheduled task `maintenance.cleanup` | exit codes | n/a - it is a job and not a process; what it answers is an error or nil, which AC 15 covers |
| scheduled task `maintenance.cleanup` | what it does when it fails halfway | AC 11, AC 15 |
| scheduled task `maintenance.cleanup` | who may trigger it | existing - the queue is reachable only from inside the application, and the worker's leader election decides (AC 13) |
| a screen or view | — | n/a - the task has no interface; no screen of `docs/wireframes.md` changes |
| an API or webhook | — | n/a - `Surface` is empty: nothing outside calls this |
| a document or copy someone reads | — | n/a - no term joins the glossary beyond the one `docs/sequence-diagrams.md` and ADR-0007 already use, and no document changes |
| the collection being swept: the bucket's keys | the grouping criterion, and the exception that does not fit | AC 9 - only `documents/<uuid>.pdf` is this product's to delete; anything else in the bucket is the exception, and it is left alone |
| the collection being swept: the bucket's keys | what happens past the first page | AC 10 |

## Sources

- `docs/backlog/0015-tarefas-periodicas.md` - the four sweeps, the hourly interval, the queue, and the "Pronto quando" that asks for an expired case and a valid one per sweep.
- `docs/sequence-diagrams.md#tarefas-periódicas` - the order of the sweeps and the note that River itself removes finished jobs.
- ADR-0007 - the upload order that leaves an object with no PDF, and the 24 h after which this cleanup removes it.
- ADR-0008 rule 7 (periodic tasks live in the `documents` queue, hourly), rule 5 (retries) and rule 6 (River's own retention).
- RNF-22 (30 days of idleness), RNF-19 (the login attempt window) and RNF-21 (the link's 1 h validity) in `docs/requirements.md`.
- `.specs/features/delete-document/plan.md` - the deferral of the discarded-job case to this item.
