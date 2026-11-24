# Periodic cleanup verification

**Verdict**: PASS
**Profile**: standard
**Diff range**: a6a28f5..d5b133a
**Round**: 2 - scoped
**Verifier**: independent sub-agent (author != verifier)

Round 1 failed this feature at `55367ea` on three findings. All three are closed at `d5b133a`:
the canonical-key mutant that survived is now killed, C18's `ID` is asserted where River exposes
it and its `RunOnStart` half is settled by a mutant-killing effect proof, and the plan's span
promise and the code now agree on four counts that a proof asserts. All 21 proofs re-ran in full
at `d5b133a` and are green. Two minor items round 1 raised survive as recorded findings below;
neither rests under a check and neither meets the FAIL bar.

Scope of this round, per `verify.md` "Re-verifying after a fix": the diff `55367ea..d5b133a`
(`checks.md`, `plan.md`, `api/internal/adapters/in/jobs/maintenance.go`,
`api/internal/adapters/in/jobs/maintenance_test.go`,
`api/internal/app/maintenance/maintenance_test.go`) plus every round-1 verdict that was not PASS
(C18, the fourth `Test policy` row, the span Coverage row, fault F3). Everything else carries
forward from `55367ea` and says so. Proofs re-ran in full regardless.

## Binding sources

*carried from `55367ea`* - the fix touched no interface, so step 1 has nothing to re-run.

Profile `standard`, and the feature has no screen: `plan.md` `Surface` is empty and the
`Observable` table records `n/a` for a screen, a route and a document. Step 1 therefore does not
run as a UI comparison. The documentary sources were read in round 1 to recompute the coverage
sets (`docs/backlog/0015-tarefas-periodicas.md`, `docs/sequence-diagrams.md:448`, ADR-0007:19,
ADR-0008 rules 5/6/7, ADR-0015, ADR-0017) and none contradicts a check. `plan.md` was re-read at
`d5b133a` because the fix edited it; see the span row of `## Coverage`.

## Checks

Citations refreshed at `d5b133a` for the three files the fix touched; line numbers in
`api/internal/app/maintenance/maintenance_test.go` moved past `:319` and in
`api/internal/adapters/in/jobs/maintenance_test.go` past `:108`.

| Check | Claim | Proof run | Evidence | Result | Provenance |
| --- | --- | --- | --- | --- | --- |
| C1 | idle session goes, fresh one stays, boundary both sides | `go -C api test ./internal/app/maintenance -count=1 -v` exit 0, `--- PASS: TestCleanup/sessions (17.16s)` | `api/internal/app/maintenance/maintenance_test.go:125` - `e.count(... sessions WHERE id = $1`, idle); n != 0`; `:128` - `fresh); n != 1`; `:131` - `counts.Sessions != 1`; set up at `:120-121` with `user.SessionMaxIdle±time.Minute` | PASS | carried from `55367ea`, proof re-run at `d5b133a` |
| C2 | used link and expired link go, valid link stays | same run, `--- PASS: TestCleanup/password_resets (16.45s)` | `maintenance_test.go:162` - table `{used,0},{expired,0},{valid,1}` asserted by `count(*) FROM password_resets WHERE id = $1`; `:166` - `counts.PasswordResets != 2` | PASS | carried from `55367ea`, proof re-run at `d5b133a` |
| C3 | attempt outside the 15-min window goes, newer stays, window from the domain constant | same run, `--- PASS: TestCleanup/login_attempts (16.47s)` and `--- PASS: TestCleanupWindowsComeFromTheDomain (16.35s)` | `maintenance_test.go:181` - `'old@x.com'`; n != 0`; `:184` - `'new@x.com'`; n != 1`; `:187` - `counts.LoginAttempts != 1`; `:415`/`:418` - rows placed at `e.now.Add(-user.FailureWindow±time.Minute)` and asserted; `user.FailureWindow = 15 * time.Minute` (`api/internal/domain/user/user.go:131`) is the constant the counter reads (`api/internal/app/account/account.go:104`) | PASS | carried from `55367ea`, proof re-run at `d5b133a` |
| C4 | no row of `users`, `subjects`, `documents`, `pages` (or a valid session) is touched | same run, `--- PASS: TestCleanup/touches_nothing_else (16.29s)` | `maintenance_test.go:212` - `n != 1` over the table `{users, sessions, subjects, documents, pages}`; `:216` - `counts != (maintenance.Counts{})` | PASS | carried from `55367ea`, proof re-run at `d5b133a` |
| C5 | a second run over the same database takes nothing and succeeds | same run, `--- PASS: TestCleanup/runs_twice (19.89s)` | `maintenance_test.go:233` - a disjunctive `t.Fatalf` over `first.Sessions != 1`, `first.LoginAttempts != 1` and `first.Objects != 1`; `:237` - `second != (maintenance.Counts{})` | PASS | carried from `55367ea`, proof re-run at `d5b133a` |
| C6 | each sweep is one statement scoped by its own time column, and the row count it answers is the reported one | `go -C api test ./internal/adapters/out/postgres -run 'TestCleanupStatementsDeleteOnlyWhatIsStale' -count=1 -v` exit 0, `--- PASS (2.12s)` | `api/internal/adapters/out/postgres/cleanup_test.go:77` - `c.got != 1` over `DeleteIdleSessions`, `DeleteFinishedPasswordResets`, `DeleteOldLoginAttempts`; `:88-93` - stale 0 / fresh 1 for all three tables; `:117` - `removed != 1` for a used link that has not expired | PASS | carried from `55367ea`, proof re-run at `d5b133a` |
| C7 | an orphan older than 24 h is removed from the bucket | maintenance run, `--- PASS: TestCleanup/orphan_object (20.80s)` | `maintenance_test.go:249` - `if e.stored(t, key)` after `e.run(t, maintenance.ObjectMinAge+time.Hour)`; `:252` - `counts.Objects != 1` | PASS | carried from `55367ea`, proof re-run at `d5b133a` |
| C8 | an object whose id still has a row is left, in each of the 3 statuses | maintenance run, `--- PASS: TestCleanup/object_with_a_row (19.96s)` | `maintenance_test.go:286` - `if !e.stored(t, key)` over `kept` built for `processing`, `ready`, `rejected` (`:265`); `:290` - `counts.Objects != 0` | PASS | carried from `55367ea`, proof re-run at `d5b133a` |
| C9 | an object younger than 24 h is left | maintenance run, `--- PASS: TestCleanup/object_too_young (19.71s)` | `maintenance_test.go:304` - `if !e.stored(t, key)` after `e.run(t, maintenance.ObjectMinAge-time.Hour)`; `:307` - `counts.Objects != 0` | PASS | carried from `55367ea`, proof re-run at `d5b133a` |
| C10 | a key outside `documents/<uuid>.pdf` is left whatever its age, including the two spellings `uuid.Parse` accepts that `ObjectKey` never writes | maintenance run, `--- PASS: TestCleanup/foreign_keys (20.33s)` | `maintenance_test.go:336` - `if !e.stored(t, key)` over all six keys at `:314-328`, which now include `documents/0192f0c46b1e7c3a9a552b8f1d0e4c21.pdf` (`:326`, bare 32 hex) and `documents/0192F0C4-6B1E-7C3A-9A55-2B8F1D0E4C21.pdf` (`:327`, uppercase); `:340` - `counts.Objects != 0`, with the run aged to `72*time.Hour` (`:333`) so the 24 h bound cannot be what rejects them | PASS | **verified at `d5b133a`** - the two added keys reach `maintenance.go:163`, and fault F3 now dies there |
| C11 | the listing walks every page: page size 1, three objects, all three answered | `go -C api test ./internal/adapters/out/s3 -run 'TestStoreList' -count=1 -v` exit 0, `--- PASS: TestStoreList/walks_every_page (0.00s)` | `api/internal/adapters/out/s3/list_test.go:60` - `defer SetListPageSize(1)()`; `:66` - `len(objects) != len(keys)` ("want all 3") | PASS | carried from `55367ea`, proof re-run at `d5b133a` |
| C12 | `List` answers every key under the prefix with the storage's own instant, and nothing under an unused prefix | same run, `--- PASS: TestStoreList/keys_and_times (0.00s)`, `--- PASS: TestStoreList/prefix_nobody_wrote (0.00s)` | `list_test.go:47` - a disjunctive guard over `object.ModifiedAt.Before(before)` and `object.ModifiedAt.After(time.Now().Add(time.Minute))`; `:52` - `!slices.Equal(got, keys)`; `:76` - `len(objects) != 0` for `quizzes/` | PASS | carried from `55367ea`, proof re-run at `d5b133a` |
| C13 | a storage that refuses a delete fails the job, and earlier sweeps stay applied | maintenance run, `--- PASS: TestCleanup/storage_refuses (19.84s)` | `maintenance_test.go:363` - `!errors.Is(err, refused)`; `:368` - the idle session is still gone (`n != 0`); `:371` - `!e.stored(t, key)` | PASS | carried from `55367ea`, citations refreshed at `d5b133a` |
| C14 | in DEV, with the real worker and storage, an owned object and a young orphan are both left | `tests/dev/dev_env_test.sh maintenance_keeps_the_objects_it_must` exit 0, `PASS: maintenance_keeps_the_objects_it_must` | `tests/dev/dev_env_test.sh:1896` - `[ "$(object_code "$owned")" = 200 ]` else `fail`; `:1897` - same for `$orphan`; `:1898` - the PDF row survives. Both objects are written before `start_go worker` (`:1890`) and the proof waits for a cleanup past its own baseline (`:1889` baseline, `:1892` wait) | PASS | carried from `55367ea`, proof re-run at `d5b133a` |
| C15 | `maintenance.cleanup` registered as a periodic job at exactly one hour, in the one configuration worker and tests build | the jobs run below, one `-run` alternation over `TestConfigRegistersTheCleanup` and `TestCleanupJob`, exit 0, `--- PASS: TestConfigRegistersTheCleanup (0.00s)` | `api/internal/adapters/in/jobs/maintenance_test.go:33` - `jobs.CleanupInterval != time.Hour`; `:54` - `len(c.PeriodicJobs) != 1`; `:43` - `len(bare.PeriodicJobs) != 0` with no service. Both assemblies read directly: `api/cmd/worker/main.go:63-67` and `api/internal/adapters/in/jobs/jobs_test.go:100-106`, each passing `Maintenance:` into the same `jobs.Config` (`jobs.go:62-74`, reached from `NewClient` at `jobs.go:79-84`) | PASS | carried from `55367ea`, citations refreshed at `d5b133a` |
| C16 | kind `maintenance.cleanup`, queue `documents`, and `.env.example`'s `WORKER_QUEUES` names that queue | same run | `maintenance_test.go:27` - `kind != "maintenance.cleanup"`; `:30` - `q != "documents"`; `:73` - `!strings.Contains(queues, "documents=")` read from `.env.example` (`WORKER_QUEUES=documents=4,email=4`, `.env.example:20`) | PASS | carried from `55367ea`, citations refreshed at `d5b133a` |
| C17 | a `maintenance.cleanup` job in the `documents` queue is completed by the worker, with nobody enqueuing it | same run, `--- PASS: TestCleanupJob/runs (18.67s)` | `maintenance_test.go:90` - `river_job WHERE kind = 'maintenance.cleanup' AND queue = 'documents'`; n < 1`; `:220` - `t.Fatal("no maintenance.cleanup job completed after 20 s, so nothing scheduled it")`, reached from `:87` with nothing enqueued | PASS | carried from `55367ea`, citations refreshed at `d5b133a`; fault F8 newly dies here |
| C18 | the periodic job is registered under the ID `maintenance.cleanup` and under no other id; `RunOnStart` settled by its effect | same run, `--- PASS: TestCleanupJob/registered_under_its_id (1.51s)` and `--- PASS: TestCleanupJob/runs (18.67s)`; `tests/dev/dev_env_test.sh maintenance_runs_on_schedule` exit 0 | `maintenance_test.go:152` - `if client.PeriodicJobs().RemoveByID("maintenance.sweep")` -> "a periodic job was registered under an id this product does not use"; `:155` - `if !client.PeriodicJobs().RemoveByID(maintenance.Cleanup{}.Kind())` -> "no periodic job is registered under maintenance.cleanup". The client under assertion is built by `jobs.NewClient` (`:145-148`), the same constructor `api/cmd/worker/main.go:63` calls, so the id is read off the shared `jobs.Config`. Source: `api/internal/adapters/in/jobs/maintenance.go:30` - `&river.PeriodicJobOpts{ID: args.Kind(), RunOnStart: true}`. `RunOnStart`'s half is asserted by its effect at `maintenance_test.go:220` (C17) and `tests/dev/dev_env_test.sh:1837` (C21) | PASS | **verified at `d5b133a`** - round 1's FAIL. Fault F7 (wrong id) kills `:152` and `:155`; fault F8 (`RunOnStart: false`) kills `:220`. Proven, not reworded |
| C19 | the finished cleanup reports four counts, each by name, in the log line and on the job's span | same run, `--- PASS: TestCleanupJob/logs_the_counts (17.94s)` | `maintenance_test.go:103` - `!strings.Contains(line, "periodic cleanup")`; `:107` - `!strings.Contains(line, `"`+field+`"`)` over `sessions`, `password_resets`, `login_attempts`, `objects`; `:116` - the span named `maintenance.cleanup` is located; `:120` - `t.Fatal("no span named maintenance.cleanup")`; `:130` - `!on[key]` over `cleanup.sessions`, `cleanup.password_resets`, `cleanup.login_attempts`, `cleanup.objects`. Source: `api/internal/adapters/in/jobs/maintenance.go:52-57` sets the four attributes, `:62-67` logs the four fields; the span's name is `job.Kind` (`jobs.go:92`). Precision gap, now on both halves: `:107` asserts the four log *names* and `:124-126` discards each attribute's value before `:130` asserts only the key's presence - neither half asserts a value | PASS | **verified at `d5b133a`** - the span half is new; fault F6 dies on it |
| C20 | a failing sweep returns the error to River, which leaves the job retryable | same run, `--- PASS: TestCleanupJob/reports_a_failure (5.58s)` | `maintenance_test.go:194` - returns when `state` is `"retryable"` or `"discarded"`; `:198` - `t.Fatal("the cleanup completed although its sweep failed")`; `:202` - fails if neither within 20 s | PASS | carried from `55367ea`, citations refreshed at `d5b133a` |
| C21 | in DEV the running worker schedules the cleanup itself, and the three stale rows are gone | `tests/dev/dev_env_test.sh maintenance_runs_on_schedule` exit 0, `PASS: maintenance_runs_on_schedule` | `tests/dev/dev_env_test.sh:1839` - the 31-day session is gone; `:1841` - the expired link is gone; `:1843` - the 16-minute attempt is gone; `:1848` - the fresh attempt stays; `:1850` - the student's own session still answers 200. Rows are written before `start_go worker` (`:1835`), the baseline is taken at `:1834` and the wait is `wait_cleanup "$before" 30` (`:1837`) against that baseline (`wait_cleanup` at `:1782-1790`), so a pre-existing DEV row or an older finished job cannot satisfy it | PASS | carried from `55367ea`, proof re-run at `d5b133a` |

## Coverage

*rows whose authority the fix touched are recomputed at `d5b133a`; the rest carry from
`55367ea`.* Recomputed from each set's own authority, never read back from `checks.md`.

| Set (size) | Recomputed from | Member -> proof | Unproven | Provenance |
| --- | --- | --- | --- | --- |
| the sweeps the task runs (4) | `docs/sequence-diagrams.md:452-458` and the backlog's `Entrega`; matched against `Run` (`maintenance.go:64, 71, 78, 84`) - four calls, in the diagram's order | sessions C1 · password resets C2 · login attempts C3 · orphan objects C7 | - | carried from `55367ea` |
| each sweep's stale/fresh pair (4) | the backlog's `Pronto quando` ("um dado vencido, que some, e um válido, que fica") | sessions C1 (`:125`/`:128`) · resets C2 (`:162`) · attempts C3 (`:181`/`:184`) · objects C7 and C9 | - | carried from `55367ea` |
| `password_resets` reasons to delete (3) | the statement itself, `queries/users.sql:63` - `used_at IS NOT NULL OR expires_at < $1` | `used_at` set C2 and C6 (`cleanup_test.go:117`) · `expires_at` past C2 and C6 (`:90`) · neither, so it stays C2 and C6 (`:91`) | - | carried from `55367ea` |
| what the orphan sweep must not delete (5) | plan door 2, enumerated against the guards actually implemented (`maintenance.go:107-113, 121-128, 148-166`) - five rejection rules | a key whose id still has a row C8 · a key younger than 24 h C9 · a key with the wrong prefix or suffix, or an unparseable id C10 · a row of another table C4 · a key whose id parses but is not the canonical spelling (`maintenance.go:163`) C10, by the two keys at `maintenance_test.go:326-327` | - | **recomputed at `d5b133a`** - round 1's unproven fifth member is now proven. `checks.md:107` still labels this set `(4)`; see finding 3 |
| document status behind a kept object (3) | `api/internal/app/document/document.go:22-24` and the `documents_status` CHECK (`api/migrations/00006_documents.sql:19`) - exactly `processing`, `ready`, `rejected` | all three C8, table-driven (`maintenance_test.go:265`) | - | carried from `55367ea` |
| `ObjectStore.List` against the real storage (3) | the port's contract (`api/internal/app/ports.go:417-421`) and the paginator it is implemented over (`s3.go:36-55`) | keys under the prefix C12 (`list_test.go:52`) · the storage's own instant C12 (`:47`) · more than one page C11 (`:66`) | - | carried from `55367ea` |
| the job's outcomes (3) | `cleanup.Work` (`jobs/maintenance.go:48-68`) - it returns `Run`'s error or nil - and River's states | every sweep succeeds C17 and C19 · a sweep fails C13 and C20 · run twice over the same data C5 | - | carried from `55367ea`, source lines refreshed |
| startup config: the periodic registration (3 values, 2 assemblies) | each assembly opened directly: `api/cmd/worker/main.go:63-67` (`jobs.NewClient(pool, jobs.Options{… Maintenance: maintenance.New(uow, store, nil)})`) and `api/internal/adapters/in/jobs/jobs_test.go:100-106`; both reach the same `jobs.Config` (`jobs.go:62-74`). The values door 1 fixes are kind, queue, interval, `ID` and `RunOnStart` | kind and queue C16 (`maintenance_test.go:27`/`:30`) · interval C15 (`:33`) · `ID` C18 (`:152`/`:155`) · `RunOnStart` by effect C17 (`:220`) and C21 (`dev_env_test.sh:1837`) · the DEV worker executable scheduling it for real C21 | - | **recomputed at `d5b133a`** - `ID` was the round-1 hole |
| the counts the log line carries (4) | `maintenance.Counts`'s fields (`maintenance.go:34-39`) and the log call (`jobs/maintenance.go:62-67`) | sessions, password_resets, login_attempts, objects - all four C19 (`maintenance_test.go:107`), one by one, by name | - | carried from `55367ea`, source lines refreshed |
| the counts the job's **span** carries (4) | `plan.md` `Flow` step 7 and the `Observable` row, both re-read at `d5b133a` ("the four counts in the job's log line, and the same four on its span"), matched against `jobs/maintenance.go:52-57` - four `cleanup.*` attributes, and `Counts` has exactly four fields | `cleanup.sessions`, `cleanup.password_resets`, `cleanup.login_attempts`, `cleanup.objects` - all four C19 (`maintenance_test.go:127-131`) | - | **recomputed at `d5b133a`** - round 1's wholly unproven row. The plan's "five counts" is now "four", which matches the code and the checks |

## Test policy rows

*row 4 re-judged at `d5b133a`; rows 1-3 carry from `55367ea`, re-judged where the fix touched a
file they classify.*

| Row | Files it classifies | Required proof | Expectation met | Provenance |
| --- | --- | --- | --- | --- |
| Decides, reached across a boundary | `internal/adapters/out/postgres`'s three cleanup statements (`queries/users.sql:57-68`, `users.go:81-91`) | one at the boundary **and** one at its own layer; one asserted case per row of the 2-row stale/fresh table | yes - C6 asserts stale 0 / fresh 1 for all three statements plus the used-link half (`cleanup_test.go:88-93, 117`), and C1-C3 repeat the pairs through the service | carried from `55367ea`; the fix touched neither file |
| Decides, not reached across a boundary | `internal/app/maintenance`'s orphan sweep (`maintenance.go:97-140`, with `documentID` at `:148-166`) | one asserted case per row of the decision table | yes - each declared row has an asserted case (C7, C8, C9, C10), and the fifth rejection rule at `maintenance.go:163`, which round 1 recorded as sitting outside the table, is now asserted by C10 at `maintenance_test.go:326-327` | **re-judged at `d5b133a`** - the fix edited this row's test file |
| Entry point that decides nothing | `internal/adapters/in/jobs`'s cleanup worker (`jobs/maintenance.go:48-68`) | one at the boundary, over the accepted path and the error path | yes - C17 and C19 for the accepted path, C20 for the error path, all three against a real River client on real services | **re-judged at `d5b133a`** - the fix edited `Work`; the accepted path now also asserts the span |
| Instrumentation, pass-throughs | the three database sweeps in `maintenance.go:63-82`; the periodic registration in `jobs.Config` (`jobs.go:62-64`, `jobs/maintenance.go:23-32`) | none of its own, covered by the consumer's proof - except the registration, whose own evidence requires kind, queue, interval and id asserted directly on both assemblies (C15, C16, C18, C21) | yes - kind and queue C16 (`maintenance_test.go:27`/`:30`), interval C15 (`:33`), count of periodic jobs C15 (`:54`), and the `ID` C18 (`:152`/`:155`) off a client built by the same `jobs.NewClient` the worker executable calls (`api/cmd/worker/main.go:63`); the whole registration from the DEV worker process C21 | **re-judged at `d5b133a`** - this is round 1's unmet row, now met |

## Faults injected

Isolated in `git worktree add /tmp/verify-r2-scratch HEAD` (detached at `d5b133a`). The real
tree's `git status --porcelain` before was the approved baseline - ` M .specs/LESSONS.md`,
` M .specs/lessons.json`, `?? .specs/features/periodic-cleanup/verification.md` - and `diff`
against the same command after the scratch worktree was removed is empty. `git worktree list`
shows only the main checkout and this one.

Scoped per `verify.md`: re-injected on the surfaces the fix touched and on the two it created.
Four faults, under the cap of five, each forcing a different proof to fail.

| Mutation | Location | Narrowest covering proof | Killed |
| --- | --- | --- | --- |
| F3 (re-injected) - drop the canonical-key write-back guard (`if document.ObjectKey(id) != key { return uuid.UUID{}, false }` -> `_ = document.ObjectKey(id)`) | `api/internal/app/maintenance/maintenance.go:163-165` | `go -C api test ./internal/app/maintenance -run 'TestCleanup/foreign_keys' -count=1 -v` exit 1 - `maintenance_test.go:337: "documents/0192f0c46b1e7c3a9a552b8f1d0e4c21.pdf" was deleted, and it is not this product's to delete`, `:341: Counts.Objects = 1, want 0`, `--- FAIL: TestCleanup/foreign_keys (20.39s)` | yes |
| F6 (new surface) - drop the four span attributes (`trace.SpanFromContext(ctx).SetAttributes(…)` -> `_ = trace.SpanFromContext(ctx)`) | `api/internal/adapters/in/jobs/maintenance.go:52-57` | `go -C api test ./internal/adapters/in/jobs -run 'TestCleanupJob/logs_the_counts' -count=1 -v` exit 1 - `maintenance_test.go:131: the cleanup span carries no cleanup.sessions attribute` and the same for `cleanup.password_resets`, `cleanup.login_attempts`, `cleanup.objects` | yes |
| F7 (new surface) - register the periodic job under another id (`ID: args.Kind()` -> `ID: "maintenance.sweep"`) | `api/internal/adapters/in/jobs/maintenance.go:30` | `go -C api test ./internal/adapters/in/jobs -run 'TestCleanupJob/registered_under_its_id' -count=1 -v` exit 1 - `maintenance_test.go:153: a periodic job was registered under an id this product does not use`, `:156: no periodic job is registered under maintenance.cleanup` | yes |
| F8 - stop running one on start (`RunOnStart: true` -> `false`), the half C18 re-levelled onto its effect | `api/internal/adapters/in/jobs/maintenance.go:30` | `go -C api test ./internal/adapters/in/jobs -run 'TestCleanupJob/runs' -count=1 -v` exit 1 - `maintenance_test.go:87: no maintenance.cleanup job completed after 20 s, so nothing scheduled it` | yes |

Carried from `55367ea`, on surfaces the fix did not touch: F1 (drop the "its id still has a row"
condition, `maintenance.go:126-128`) killed by `TestCleanup/object_with_a_row`; F2 (invert the
24 h bound, `maintenance.go:108`) killed by `TestCleanup/object_too_young`; F4 (shift the session
cutoff, `maintenance.go:64`) killed by `TestCleanup/sessions`; F5 (`OR` -> `AND` in the password
reset statement, `db/users.sql.go:90`) killed by
`TestCleanupStatementsDeleteOnlyWhatIsStale`. Eight distinct faults across the two rounds, eight
killed.

## Gate

All six proofs re-ran in full at `d5b133a`. Every test named in a `Proof:` line was shown to
exist and to have run individually in the `-v` output; no run reported "no tests to run".

- `go -C api test ./internal/app/maintenance -count=1 -v` - exit 0, 11 named tests passed (`TestCleanup` + its 10 subtests, `TestCleanupWindowsComeFromTheDomain`), 0 failed, 203.9 s
- `go -C api test ./internal/adapters/in/jobs -run 'TestConfigRegistersTheCleanup|TestCleanupJob' -count=1 -v` - exit 0, 6 named tests passed (`TestConfigRegistersTheCleanup`, `TestCleanupJob` + its 4 subtests, the new `registered_under_its_id` among them), 0 failed, 44.7 s
- `go -C api test ./internal/adapters/out/s3 -run 'TestStoreList' -count=1 -v` - exit 0, 4 passed (3 subtests), 0 failed, 19.4 s
- `go -C api test ./internal/adapters/out/postgres -run 'TestCleanupStatementsDeleteOnlyWhatIsStale' -count=1 -v` - exit 0, 1 passed, 0 failed, 2.6 s
- `tests/dev/dev_env_test.sh maintenance_runs_on_schedule` - exit 0, `PASS: maintenance_runs_on_schedule`
- `tests/dev/dev_env_test.sh maintenance_keeps_the_objects_it_must` - exit 0, `PASS: maintenance_keeps_the_objects_it_must`

Totals: 22 named Go tests passed, 0 failed; 2 DEV harness proofs, exit 0 each. Both DEV proofs
were run one at a time, never alongside the Go tests, and the exit code was read rather than the
word `PASS`.

## Round-1 findings

| Round-1 finding | Status at `d5b133a` | Evidence |
| --- | --- | --- |
| 1. The canonical-key guard is reached by no proof; mutant F3 survives | closed | two keys `uuid.Parse` accepts and `ObjectKey` never writes added at `maintenance_test.go:326-327`; F3 re-injected and killed (exit 1, `:337`, `:341`) |
| 2. C18's claim is asserted by no proof; the fourth `Test policy` row is unmet | closed | `TestCleanupJob/registered_under_its_id` asserts the id in both directions at `maintenance_test.go:152`/`:155` off a client from the same `jobs.NewClient` the worker calls; F7 kills it. The `RunOnStart` half is re-levelled onto C17/C21 and F8 kills that effect. Row 4 now met |
| 3. The plan promises the counts on the job's span; nothing puts them there | closed | `jobs/maintenance.go:52-57` sets four `cleanup.*` attributes; C19 asserts them at `maintenance_test.go:127-131`; F6 kills them. `plan.md` `Flow` step 7 and the `Observable` row now read "four counts", matching `Counts`'s four fields |
| 4. Minor - `checks.md` names `TestStoreList/pages`, which does not exist | open | still at `checks.md:152`, in the `Test policy` evidence prose. The subtest is `walks_every_page`; a `-run 'TestStoreList/pages'` would exit 0 with nothing behind it. No `Proof:` line carries the name, so no check rests on it |
| 5. Minor - precision gap in C19 | open, and now on both halves | `maintenance_test.go:107` asserts the four log *names*, never their values, and `:124-126` discards each span attribute's value so `:130` asserts only the key's presence. A `Work` that set all four to `counts.Sessions`, or to a constant, would pass both. The values are settled at the service layer by C1, C2, C3 and C7, so the exposure is confined to the reporting itself |
| 6. Note - `maxCleanupAttempts = 3` duplicates `maxAttempts = 3` | open, outside every check | `api/internal/adapters/in/jobs/maintenance.go:37` and `api/internal/adapters/out/postgres/unit_of_work.go:93`. Both match ADR-0008 rule 5, so nothing is wrong today; it is a second literal of one policy, which the plan's own assumption table forbids for the time windows |

## Surviving findings

None meets the FAIL bar of `verify.md` ("a surviving mutant, an unmet `Test policy` row, a check
contradicting a binding source, an unproven coverage member, or any check without a located
`file:line`"). Three recorded for the lessons pass, ranked:

1. **Precision gap in C19, on both halves.** `api/internal/adapters/in/jobs/maintenance_test.go:107`
   and `:124-131` assert that the four names and the four span keys are *present* and never what
   they carry. This is a finding about the checks: C19 asks for "four counts, each by name", so
   the proof is faithful to a claim that stops short of the value. Asserting one value - the
   objects count against what the run deleted - would close it.
2. **`checks.md:152` names a test that does not exist** (`TestStoreList/pages`; the subtest is
   `walks_every_page`). Prose, not a `Proof:` line, so no check is green on nothing today. It
   survived the fix round, which is itself the argument for correcting it now.
3. **`checks.md:107` still labels the orphan-sweep set `(4)`** where the code carries five
   rejection rules and C10 now proves all five. No member is unproven; the size label is stale.
