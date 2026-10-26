# 0004 Database and migrations verification

**Verdict**: PASS
**Profile**: standard
**Diff range**: 3840241..7863b3c (3840241 = `main`, the feature base; fix range 6c1228d..7863b3c)
**Round**: 2 - scoped
**Verifier**: independent sub-agent (author != verifier)

Scope. Round 1 (at `b5ed9c3`) was FAIL on one coverage gap: a migration failing halfway had no
proof. This round covers that gap and the fix diff `6c1228d..7863b3c`. The fix touched
`api/migrations/migrations_test.go` (new `TestFailingMigrationStopsAtLastGood`, three new
imports), `Makefile` (`dev` target), `api/go.mod`/`go.sum` (tidy), and `checks.md`/`plan.md`
(AC 17, C21, Coverage and Swept rows). Everything else is carried from `b5ed9c3` and is marked
that way.

Proofs were all re-run in full by this Verifier at `7863b3c`:

- the 14 Go tests named by C1-C3, C7-C9, C11-C15, C17, C18 and C21, in one invocation:
  `go -C api test ./migrations ./internal/adapters/out/postgres ./internal/testsupport -run '^(TestUpFromEmpty|TestDownOneThenUp|TestDownToZero|TestFailingMigrationStopsAtLastGood|TestUnitOfWorkCommitKeepsJob|TestUnitOfWorkErrorRollsBack|TestUnitOfWorkPanicRollsBack|TestUnitOfWorkTranslatesConstraint|TestUnitOfWorkUnregisteredConstraint|TestQuerySpan|TestQuerySpanHasNoParameters|TestPingRecordsNoSpan|TestPostgresHelper|TestPostgresHelperRemovedAtCleanup)$' -v -count=1`.
  Each test shows `--- PASS`, as do the subtests `items`, `deferred_items` and `uses_the_helper`. All three packages report `ok`.
- `go -C api vet ./... && go -C api test ./... -count=1`: exit 0, 10 packages `ok`, 3 without test files.
- `go -C api mod tidy -diff`: exit 0, so `go.mod` is now tidy. This closes the round-1 observation.
- the 12 shell proofs, run one at a time, each exiting 0 and printing `PASS: <name>`: `migrate_up_empty_db`,
  `migrate_down_then_up`, `migrate_unreachable_fails`, `make_dev_migrates_before_processes`,
  `migrate_tools_pinned`, `app_imports_only_domain`, `exec_pools_traced`, `readme_migrate_documented`,
  `exec_health_ok`, `repo_layout`, `repo_env_example_matches`. The last was `readme_clean_clone`, run with Node.js v24.22.1
  (`source ~/.nvm/nvm.sh && nvm use 24`).

`TestFailingMigrationStopsAtLastGood` exists at `api/migrations/migrations_test.go:129` and was added
by the fix (cdb922b). Fault injection ran only in a scratch worktree
(`git worktree add --detach <scratchpad>/wt HEAD`). Each fault was reverted with `git checkout -- .`, and the worktree was
then removed (`git worktree remove --force`, `git worktree prune`). The real tree's
`git status --porcelain` was empty before and still matched that empty baseline after, before this report was written.

Steps 1 and 5 do not apply to this `standard`, backend-only feature.

## Binding sources

Carried from b5ed9c3. Step 1 runs only under `ui`. The fix did not touch the interface, so it was not re-run.

## Checks

Rows C1-C4 and C21 cite `api/migrations/migrations_test.go`. Its lines moved by 3 in the fix, and the
citations were refreshed at 7863b3c. C5 cites the `Makefile`, which the fix touched, and was re-verified at 7863b3c.
`tests/dev/dev_env_test.sh`, `unit_of_work_test.go`, `postgres_test.go` and the production Go files were
not touched by the fix. Their citations are carried from b5ed9c3. Every proof below was re-run green at 7863b3c.

| Check | Claim | Proof run | Evidence | Result |
| --- | --- | --- | --- | --- |
| C1 | empty DB: `make migrate` exit 0, `unaccent`, `river_job`, version == file count; second run exit 0, version unchanged | `migrate_up_empty_db` PASS; Go batch `--- PASS: TestUpFromEmpty` | `tests/dev/dev_env_test.sh:518-524` (carried: exit, `unaccent` count 1, `to_regclass('public.river_job')`, version = files, second run same); `api/migrations/migrations_test.go:62-63` - `version != fileCount` -> fatal; `:65-66` - `!unaccent OR !riverJob`; `:70-71` - second `Up` `err != nil OR len(res) != 0`; `:73-74` - version unchanged | PASS |
| C2 | `make migrate-down` exit 0, version latest-1, earlier objects present; `make migrate` restores latest | `migrate_down_then_up` PASS; Go batch `--- PASS: TestDownOneThenUp` | `tests/dev/dev_env_test.sh:532-537` (carried); `migrations_test.go:89-90` - `got != latest-1`; `:94-95` - `!unaccent OR riverJob OR riverTables != 0`; `:100-101` - `got != latest` | PASS |
| C3 | down one by one to zero: no `river_%` table, no `unaccent`, each step no error | Go batch `--- PASS: TestDownToZero` | `migrations_test.go:116-117` - each `p.Down` error -> fatal; `:120-121` - `version != 0`; `:124-125` - `unaccent OR riverTables != 0` (count from `pg_tables ... LIKE 'river\_%'`, `:39`) | PASS |
| C4 | unreachable `DATABASE_URL` -> `make migrate` non-zero | `migrate_unreachable_fails` PASS | `tests/dev/dev_env_test.sh:542-544` (carried) - `if make migrate DATABASE_URL=...127.0.0.1:1...; then fail` | PASS |
| C5 | `make -n dev`: `docker compose up -d --wait` < goose `up` < `-j3 api worker web` | `make_dev_migrates_before_processes` PASS at 7863b3c | `tests/dev/dev_env_test.sh:550-553` - line numbers of the three steps in `make -n dev`; `:554` - all present; `:556` - `[ "$up" -lt "$goose" ] && [ "$goose" -lt "$procs" ]`; `Makefile:27` - `dev: up`, `:28` - `$(MAKE) --no-print-directory migrate`, `:29` - `$(MAKE) --no-print-directory -j3 api worker web` | PASS |
| C6 | `go tool` goose v3.29.0, river v0.49.0, sqlc v1.31.1; `sqlc.yaml` `engine: postgresql`, schema `migrations` | `migrate_tools_pinned` PASS | `tests/dev/dev_env_test.sh:560-564` (carried); `api/go.mod` `tool` block unchanged by the tidy (the diff only moves 4 `require` lines from indirect to direct) | PASS |
| C7 | callback enqueues, returns nil -> `Do` nil, one `river_job` row with the kind; compile-time `app.UnitOfWork` | Go batch `--- PASS: TestUnitOfWorkCommitKeepsJob` | carried: `api/internal/adapters/out/postgres/unit_of_work_test.go:56`, `:59` - `count(kind = 'test_job') != 1`; `api/internal/adapters/out/postgres/unit_of_work.go:21` - `var _ app.UnitOfWork = (*UnitOfWork)(nil)` | PASS |
| C8 | row + job + error -> `Do` returns that error (`errors.Is`), neither row nor job | Go batch `--- PASS: TestUnitOfWorkErrorRollsBack` | carried: `unit_of_work_test.go:77` - `!errors.Is(err, want)`; `:80` - `river_job` count; `:83` - `items` count | PASS |
| C9 | enqueue + panic -> panic value reaches caller, no `river_job` row, no connection checked out | Go batch `--- PASS: TestUnitOfWorkPanicRollsBack` | carried: `unit_of_work_test.go:101` - `got != "boom"`; `:104` - `river_job` count; `:107` - `pool.Stat().AcquiredConns() != 0` | PASS |
| C10 | every non-std dep of `./internal/app/...` under `internal/app` or `internal/domain` | `app_imports_only_domain` PASS | carried: `tests/dev/dev_env_test.sh:569`, `:572` - `[ -z "$bad" ]`; `api/internal/app/ports.go:3` | PASS |
| C11 | registered unique violated at statement and at commit -> `errors.Is` domain error and `errors.As` `*pgconn.PgError` with that constraint | Go batch `--- PASS: TestUnitOfWorkTranslatesConstraint` (`/items`, `/deferred_items`) | carried: `unit_of_work_test.go:130` - `!errors.Is(err, errNameTaken)`; `:134` - `!errors.As OR ConstraintName != table+"_name_key"`; deferred table `:117` | PASS |
| C12 | unregistered constraint -> `errors.As` finds `*pgconn.PgError`, `errors.Is` matches no registered error | Go batch `--- PASS: TestUnitOfWorkUnregisteredConstraint` | carried: `unit_of_work_test.go:153`, `:156` | PASS |
| C13 | pool query and job insert inside `Do` under a parent: spans are children; query span carries the SQL | Go batch `--- PASS: TestQuerySpan` | carried: `unit_of_work_test.go:205`, `:213` - `db.query.text == "SELECT 41 + 1"`; `:216` - `river_job` + `INSERT`; `:221`, `:224` | PASS |
| C14 | parameter `secret-param-7f3a` in no span name, attribute or event | Go batch `--- PASS: TestQuerySpanHasNoParameters` | carried: `unit_of_work_test.go:242`, `:246`, `:250`, `:256` - `strings.Contains(..., secret)` -> error | PASS |
| C15 | `pool.Ping` under a parent records only the parent | Go batch `--- PASS: TestPingRecordsNoSpan` | carried: `unit_of_work_test.go:279` - `len(got) != 1 OR got[0] != "parent"`; `api/internal/adapters/out/postgres/postgres.go:20` - `WithDisableAcquireTracer()` | PASS |
| C16 | `cmd/api` and `cmd/worker` use `postgres.NewPool`; no `pgxpool.New` outside the adapter | `exec_pools_traced` PASS | carried: `tests/dev/dev_env_test.sh:578`, `:582`; `api/cmd/api/main.go:42`, `api/cmd/worker/main.go:42` | PASS |
| C17 | `testsupport.Postgres(t)`: `server_version` == compose tag (`18.6`); goose version == file count | Go batch `--- PASS: TestPostgresHelper` | carried: `api/internal/testsupport/postgres_test.go:22`, `:27` - `got != want`; `:39` - `max(version_id) != len(files)` | PASS |
| C18 | after the subtest ends, a new connection to its address fails within 5 s | Go batch `--- PASS: TestPostgresHelperRemovedAtCleanup` (`/uses_the_helper`) | carried: `postgres_test.go:54` - `WithTimeout(..., 5*time.Second)`; `:57` - `err == nil` -> fatal | PASS |
| C19 | readme: `sh` block applies migrations; `make migrate`/`migrate-down` listed; clean clone reaches `/readyz` 200 on api and worker | `readme_migrate_documented` PASS; `readme_clean_clone` PASS (Node v24.22.1) | carried: `tests/dev/dev_env_test.sh:589-591`, `:341`, `:345-346` - `wait_code .../readyz 200` | PASS |
| C20 | whole Go suite and `go vet` pass; earlier DEV proofs still pass | `go -C api vet ./... && go -C api test ./... -count=1` exit 0 at 7863b3c; `exec_health_ok`, `repo_layout`, `repo_env_example_matches` PASS | carried: `tests/dev/dev_env_test.sh:148`, `:150`, `:297`, `:310` | PASS |
| C21 | real migrations + a failing third (`SELECT * FROM no_such_table`): goose `Up` errors, version stays at the real file count, `unaccent` and `river_job` still present | Go batch `--- PASS: TestFailingMigrationStopsAtLastGood` at 7863b3c | `api/migrations/migrations_test.go:131` - `00003_broken.sql` with `SELECT * FROM no_such_table;`, merged with every real file (`:132-142`); `:152-153` - `p.Up(...)` `err == nil` -> fatal; `:155-156` - `version(t, url) != fileCount(t)` (`fileCount` globs `migrations.FS`, `:17-19`, the real files only); `:158-159` - `!unaccent OR !riverJob` | PASS |

## Coverage

Verified at 7863b3c for the rows the fix touched: `make migrate` outcomes and Landing doors. The other rows are carried from b5ed9c3. The fix touched none of their authorities: `unit_of_work.go`, `postgres.go`, `cmd/*/main.go` and the migration SQL are unchanged, and the go.mod `tool` block is unchanged.

| Set (size) | Recomputed from | Member -> proof | Unproven |
| --- | --- | --- | --- |
| `make migrate` outcomes (4) - verified at 7863b3c | `Makefile:21-22` (`goose ... up`) + goose behaviour + plan `Observable` rows (AC 1, AC 4, AC 17) | applies from empty C1 (`dev_env_test.sh:519-522`, `migrations_test.go:62-66`) · no-op when up to date C1 (`dev_env_test.sh:523-524`, `migrations_test.go:70-74`) · unreachable fails C4 (`dev_env_test.sh:542-544`) · a migration fails halfway C21 (`migrations_test.go:152-159`) | - |
| `make migrate-down` outcomes (2) - carried from b5ed9c3 | `Makefile:24-25` | undoes only the last C2 · re-applied after C2 | - |
| migration objects (2) - carried from b5ed9c3 | `00001_unaccent.sql`, `00002_river.sql` | `unaccent` C1, C3, C21 · River tables C1, C3, C21 (`river_job`) | - |
| `Do` outcomes (3) - carried from b5ed9c3 | `unit_of_work.go:41-57` | nil -> commit C7 · error -> rollback C8 · panic -> rollback and re-panic C9 | - |
| error paths out of `Do` (4) - carried from b5ed9c3 | `unit_of_work.go:54,56,61-69` | plain error C8 · registered at statement C11 · registered at commit C11 · unregistered C12 | - |
| query paths traced (3) - carried from b5ed9c3 | `postgres.go:20` | pool query C13 · query inside `Do` C13 · ping not traced C15; parameters never recorded C14 | - |
| startup config: pool construction (2 assemblies) - carried from b5ed9c3 | read directly: `api/cmd/api/main.go:42`, `api/cmd/worker/main.go:42` | both `postgres.NewPool(cfg.DatabaseURL)` C16 | - |
| tools pinned (3) - carried from b5ed9c3 | `api/go.mod` `tool` block | `goose`, `river`, `sqlc` C6 | - |
| Landing doors (8) - verified at 7863b3c | plan `Landing`, doors 1-8 | 1 C1, C2, C3, C6, C21 · 2 C1, C2, C4, C5 · 3 C7-C10 · 4 C7-C9 · 5 C11, C12 · 6 C13, C14 · 7 C17, C18 · 8 C15 | - |

- The `checks.md` row now counts 8 doors, which matches the plan. This closes the round-1 precision note.
- AC 1-17 all map to a check, and AC 17 maps to C21. No `Relations` or `Surface` set exists.
- Level note on the halfway member: C21 drives goose's `Provider.Up` in Go, while `make migrate` drives the goose CLI. AC 17 and C21 claim the system behaviour and no exit code. The plan's `Observable` exit-code row lists only AC 1 and AC 4. So this is not a level gap against what is claimed. As a sanity check outside the suite, this Verifier ran `make migrate` in the scratch worktree with a broken `00003_broken.sql` against a scratch database `verify_r2_halfway`. It printed `OK 00001`, `OK 00002`, `ERROR 00003_broken.sql`, exited `2`, and left the goose version at `2`. The database was then dropped.

## Test policy rows

Verified at 7863b3c for the row that classifies a touched file ("Migration files": `migrations_test.go`). The other rows are carried from b5ed9c3, and all of them were met in round 1.

| Row | Files it classifies | Required proof | Expectation met |
| --- | --- | --- | --- |
| Decides, against the database (`UnitOfWork.Do`, constraint translation) | `api/internal/adapters/out/postgres/unit_of_work.go` | integration against PostgreSQL 18.6 via Testcontainers: C7, C8, C9, C11 `/items`, C11 `/deferred_items`, C12 (carried from b5ed9c3) | yes |
| Migration files | `api/migrations/00001_unaccent.sql`, `api/migrations/00002_river.sql` | Go through goose: `TestUpFromEmpty`, `TestDownOneThenUp`, `TestDownToZero` (up from empty, down one, down to zero), plus `TestFailingMigrationStopsAtLastGood` · shell through `make`: `migrate_up_empty_db`, `migrate_down_then_up` - verified at 7863b3c | yes |
| Wiring (`NewPool` tracer, `testsupport.Postgres`) | `api/internal/adapters/out/postgres/postgres.go`, `api/internal/testsupport/postgres.go` | own-package tests C13-C15, C17, C18 (carried from b5ed9c3) | yes |

## Faults injected

Verified at 7863b3c, on the surfaces the fix created or touched. These are the new C21 assertions (all three of them) and the `Makefile` `dev` ordering (C5, which round 1 had not made to fail). The five round-1 faults (on `unit_of_work.go:48,53,56`, `postgres.go:20` and `00001_unaccent.sql:7`, all killed) are carried from b5ed9c3. The fix did not touch those surfaces.

| Mutation | Location | Killed |
| --- | --- | --- |
| broken migration made valid: `SELECT * FROM no_such_table;` -> `SELECT 1;` (a migration that no longer fails) | `api/migrations/migrations_test.go:131` | yes - `TestFailingMigrationStopsAtLastGood` `migrations_test.go:153` "up with a failing third migration returned nil, want an error" |
| version expectation derived from the broken FS instead of the real files: `fileCount(t)` -> `int64(len(broken))` | `api/migrations/migrations_test.go:155` | yes - `migrations_test.go:156` "version after the failure = 2, want 3" |
| failing migration not isolated in its transaction: `-- +goose NO TRANSACTION` + `DROP EXTENSION unaccent;` before the failing statement (an earlier migration's object lost) | `api/migrations/migrations_test.go:131` | yes - `migrations_test.go:159` "after the failure: unaccent=false river_job=true" |
| `make dev` applies migrations after starting the processes (recipe lines 28 and 29 swapped) | `Makefile:28-29` | yes - `make_dev_migrates_before_processes` `dev_env_test.sh:556` "FAIL: order is up=2 goose=10 procs=3, want up < goose < procs" |

## Gate

Verified at 7863b3c.

- Named Go batch: 14 tests passed, 0 failed (plus 3 subtests passed).
- `go -C api vet ./... && go -C api test ./... -count=1`: exit 0, 10 packages `ok`, 0 failed.
- Shell proofs: 12 passed, 0 failed.

## Findings

No finding fails the feature. The round-1 gap is closed: C21 proves a migration failing halfway, and all three of its assertions were made to fail.

Observations (non-blocking):

1. **`make -j dev` ordering is now sequential, but no check claims it.** `Makefile:27-29` runs
   `migrate` and then the processes as sequential recipe lines after the `up` prerequisite.
   `make -n -j4 dev` at 7863b3c lists `docker compose up -d --wait`, then goose `up`, then
   `-j3 api worker web`. This closes the round-1 observation. C5 asserts only the serial `make -n dev`,
   so reverting to `dev: up migrate` would still pass C5. That is outside the claim, not a surviving mutant.
2. **The panic test hangs on a leaked connection (carried from b5ed9c3).** A connection leaked on panic is
   caught only after the `go test` timeout, in `t.Cleanup(pool.Close)` (`api/internal/testsupport/postgres.go:50`). `checks.md` Handoff records this as not changed.
3. **The test count in `checks.md` is stale.** `checks.md` Test policy says "Cost: 11 Go tests, 8 shell proofs". The checks
   name 14 Go tests and 12 shell proofs, 9 of them new to this feature.
