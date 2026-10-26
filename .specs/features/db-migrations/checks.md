# 0004 Database and migrations checks

Profile: standard
Plan: `.specs/features/db-migrations/plan.md`

21 checks in 5 slices · 8 one-way doors · 0 open, of which 0 block

Proof conventions: Go proofs from the repository root, integration tests through Testcontainers
with the `postgres` image of `compose.yaml`; shell proofs in `tests/dev/dev_env_test.sh <test>`,
run sequentially against the DEV stack. Shell proofs that migrate use a database of their own,
created and dropped by the test inside the DEV PostgreSQL, so the developer's `iastudy` database
is never touched.

## Checks

### S1 - The schema is versioned · ~6 files · ~40 KB · ~10k

**C1** - On an empty database, `make migrate` exits `0`, `pg_extension` has `unaccent`, `river_job` exists, the goose version equals the number of files in `api/migrations/`; a second `make migrate` exits `0` and leaves the version unchanged (AC 1)
Proof: `tests/dev/dev_env_test.sh migrate_up_empty_db`
Proof: `go -C api test ./migrations -run '^TestUpFromEmpty$'`

**C2** - With all migrations applied, `make migrate-down` exits `0` and leaves the goose version at the latest minus one, with every earlier migration's objects still present; a following `make migrate` exits `0` and restores the latest version (AC 2)
Proof: `tests/dev/dev_env_test.sh migrate_down_then_up`
Proof: `go -C api test ./migrations -run '^TestDownOneThenUp$'`

**C3** - Undoing every migration one at a time from the latest leaves no table named `river_%` and no `unaccent` extension, and each step exits without error (AC 3)
Proof: `go -C api test ./migrations -run '^TestDownToZero$'`

**C4** - With `DATABASE_URL` pointing at a port where nothing listens, `make migrate` exits non-zero (AC 4)
Proof: `tests/dev/dev_env_test.sh migrate_unreachable_fails`

**C5** - In `make -n dev`, the `docker compose up -d --wait` line comes before the goose `up` line, which comes before the line that starts `api`, `worker` and `web` (AC 5)
Proof: `tests/dev/dev_env_test.sh make_dev_migrates_before_processes`

**C6** - `go -C api tool` runs `goose` v3.29.0, `river` v0.49.0 and `sqlc` v1.31.1, and `sqlc.yaml` declares `engine: postgresql` with `api/migrations` as its schema (Landing door 1, Assumptions)
Proof: `tests/dev/dev_env_test.sh migrate_tools_pinned`

**C21** - With the real migrations plus a third that fails (`SELECT * FROM no_such_table`), goose `Up` returns an error, the goose version stays at the number of real files, and `unaccent` and `river_job` are still present (AC 17)
Proof: `go -C api test ./migrations -run '^TestFailingMigrationStopsAtLastGood$'`

### S2 - A write and its job share one transaction · ~4 files · ~15 KB · ~4k

**C7** - When the callback of `UnitOfWork.Do` enqueues a job and returns `nil`, `Do` returns `nil` and one `river_job` row exists with that job's kind; the adapter is asserted at compile time to satisfy `app.UnitOfWork` (AC 6)
Proof: `go -C api test ./internal/adapters/out/postgres -run '^TestUnitOfWorkCommitKeepsJob$'`

**C8** - When the callback inserts a row into a test table, enqueues a job and returns an error, `Do` returns that same error (`errors.Is`), and neither the row nor the job exists afterwards (AC 7)
Proof: `go -C api test ./internal/adapters/out/postgres -run '^TestUnitOfWorkErrorRollsBack$'`

**C9** - When the callback enqueues a job and panics with a value, the panic reaches the caller with that value, no `river_job` row exists, and the pool has no connection left checked out (AC 8)
Proof: `go -C api test ./internal/adapters/out/postgres -run '^TestUnitOfWorkPanicRollsBack$'`

**C10** - Every non-standard-library package that `./internal/app/...` depends on is under `internal/app` or `internal/domain` (AC 9)
Proof: `tests/dev/dev_env_test.sh app_imports_only_domain`

### S3 - Constraint violations become domain errors in one place · ~2 files · ~8 KB · ~2k

**C11** - With a unique constraint on a test table registered to a domain error, inserting the same value twice inside `Do` returns an error for which `errors.Is` matches the domain error and `errors.As` finds a `*pgconn.PgError` with that constraint name; the same holds for a `DEFERRABLE INITIALLY DEFERRED` unique constraint violated only at commit (AC 10)
Proof: `go -C api test ./internal/adapters/out/postgres -run '^TestUnitOfWorkTranslatesConstraint$'`

**C12** - Violating a constraint that is not registered returns an error for which `errors.As` finds the `*pgconn.PgError` and `errors.Is` matches none of the registered domain errors (AC 11)
Proof: `go -C api test ./internal/adapters/out/postgres -run '^TestUnitOfWorkUnregisteredConstraint$'`

### S4 - Every query is a span · ~2 files · ~8 KB · ~2k

**C13** - A query on the pool, and the job insert inside `Do`, each run under a parent span, produce spans whose parent is that span, and the query's span carries the SQL statement text (AC 12)
Proof: `go -C api test ./internal/adapters/out/postgres -run '^TestQuerySpan$'`

**C14** - A query whose parameter is the string `secret-param-7f3a` produces spans in which no attribute, event or name contains `secret-param-7f3a` (AC 13)
Proof: `go -C api test ./internal/adapters/out/postgres -run '^TestQuerySpanHasNoParameters$'`

**C15** - `pool.Ping` under a parent span records no span besides the parent (AC 14)
Proof: `go -C api test ./internal/adapters/out/postgres -run '^TestPingRecordsNoSpan$'`

**C16** - `cmd/api` and `cmd/worker` both build their pool with `postgres.NewPool`, and no other `pgxpool.New` call exists outside `adapters/out/postgres` (startup config)
Proof: `tests/dev/dev_env_test.sh exec_pools_traced`

### S5 - Integration tests get a real migrated database · ~2 files · ~5 KB · ~1k

**C17** - `testsupport.Postgres(t)` returns a pool whose `server_version` equals the version in the `postgres` image tag of `compose.yaml` (`18.6`), and whose goose version equals the number of files in `migrations.FS` (AC 15)
Proof: `go -C api test ./internal/testsupport -run '^TestPostgresHelper$'`

**C18** - After the subtest that called `testsupport.Postgres(t)` ends, a new connection to the address it returned fails within 5 s (AC 16)
Proof: `go -C api test ./internal/testsupport -run '^TestPostgresHelperRemovedAtCleanup$'`

### Regression

**C19** - `readme.md` "Como rodar localmente" has an `sh` block applying the migrations and "Atalhos com make" lists `make migrate` and `make migrate-down`; a clean clone following the section reaches `/readyz` `200` on the `api` and the `worker` (Impact)
Proof: `tests/dev/dev_env_test.sh readme_migrate_documented`
Proof: `tests/dev/dev_env_test.sh readme_clean_clone`

**C20** - The whole Go suite and `go vet` pass, and the earlier DEV proofs touching the pool, the layout and the environment still pass (Impact)
Proof: `go -C api vet ./... && go -C api test ./... -count=1`
Proof: `tests/dev/dev_env_test.sh exec_health_ok`
Proof: `tests/dev/dev_env_test.sh repo_layout`
Proof: `tests/dev/dev_env_test.sh repo_env_example_matches`

## Coverage

| Set (size) | Member -> proof | Unproven |
| --- | --- | --- |
| `make migrate` outcomes (4) | applies from empty C1 · no-op when up to date C1 · unreachable fails C4 · a migration fails halfway C21 | - |
| `make migrate-down` outcomes (2) | undoes only the last C2 · re-applied after C2 | - |
| migration objects (2) | `unaccent` C1, C3 · River tables C1, C3 | - |
| `Do` outcomes (3) | callback `nil` -> commit C7 · callback error -> rollback C8 · callback panic -> rollback and re-panic C9 | - |
| error paths out of `Do` (4) | plain error unchanged C8 · registered constraint at statement C11 · registered constraint at commit C11 · unregistered constraint C12 | - |
| query paths traced (3) | pool query C13 · query inside `Do` C13 · ping not traced C15 | - |
| startup config: pool construction (2 assemblies) | `cmd/api` C16 · `cmd/worker` C16 - both through `postgres.NewPool`, proven by C13-C15 | - |
| tools pinned (3) | `goose` C6 · `river` C6 · `sqlc` C6 | - |
| Landing doors (8) | 1 C1, C2, C3, C6, C21 · 2 C1, C2, C4, C5 · 3 C7, C8, C9, C10 · 4 C7, C8, C9 · 5 C11, C12 · 6 C13, C14, C15 · 7 C17, C18 · 8 C15 | - |

- Claims naming an exit code, a table, an extension or an error: C1-C4, C7-C12 - each proof runs the command or the transaction against a real PostgreSQL
- No other check claims more than the single case its proof exercises

## Test policy

| Code | Required proofs | Coverage expectation |
| --- | --- | --- |
| Decides, against the database (`UnitOfWork.Do`, the constraint translation) | one integration test against PostgreSQL 18 from Testcontainers | one asserted case per row of the outcome table: commit, error, panic; registered at statement, registered at commit, unregistered |
| Migration files | one Go test applying them through goose **and** one shell proof through `make` | up from empty, down one, down to zero |
| Wiring (`NewPool` tracer, `testsupport.Postgres`) | one test at its own package | the spans recorded and not recorded; the version and the cleanup |

Evidence:

- `UnitOfWork.Do`: commit, rollback on error, rollback on panic -> decides, 3 rows
- constraint translation: registered or not, raised at a statement or at commit -> decides, 3 rows, plus the pass-through of a non-database error
- closest analogue in the repo: `api/internal/adapters/out/s3` (an adapter proven against the real service from Testcontainers)

Cost: 11 Go tests, 8 shell proofs.

## Swept

- validation: n/a - nothing enters from outside; migration files are repository content, and one that fails stops the run at the last good version (C21)
- failure modes: C4, C8, C9, C11 (violation surfacing at commit), C21 (a migration failing halfway)
- idempotency: C1 - a second `make migrate` applies nothing; C2 - re-applying after a down
- authorization: n/a - the database credentials come from `DATABASE_URL`; no caller identity exists in this item
- concurrency: n/a - migrations run from one command, never from processes that start together (Landing door 2); concurrent transactions rest on PostgreSQL's isolation, and no use case exists yet to race
- data lifecycle: C3 - undoing every migration removes every object; River job retention comes with the workers (out of scope)
- dependency failure: C4; an unreachable database at process start is already proven by `exec_starts_without_postgres` (item 0001)
- state transitions: C7, C8, C9 - a transaction ends in commit or rollback, never open
- observability: C13, C14, C15, C16

## Handoff

- S1-S5 together ≈ 25k tokens (about 20 new or changed files - two migrations, the `migrations` package, `app/ports.go`, the `UnitOfWork` adapter and its tests, `NewPool`, `testsupport`, `sqlc.yaml`, `Makefile`, `readme.md`, `go.mod`, the shell proofs - ~80 KB, of which the River migration SQL is ~30 KB written once), under the 150k budget - one builder

- **Boundary:** C1-C20 closed at `1fb4d33`; every proof green at that commit (`readme_clean_clone` and the front-end need Node.js 24, `source ~/.nvm/nvm.sh && nvm use 24`, as in item 0003)
- **Settled mid-build:** Landing door 6 said "default options", but `otelpgx` v0.13 also traces connection acquire, which would make every `/readyz` ping a span (AC 14) - door 8 added with `WithDisableAcquireTracer`, recorded after the code rather than before it; C15 runs the ping on a pool whose connection is already open, the probe's real situation, because a cold pool records one `connect` span (not a query); `testsupport` also exports `EmptyPostgres` and `Migrations`, which the migration tests need to go down; the query span of C13 is asserted as a direct child of the parent, with pgx's `prepare` step nesting below it; `export_test.go` gives the tests SQL on the transaction, since `app.Tx` has no repository yet
- **Abandoned:** keeping `postgres_test.go` in the internal package - it imports `testsupport`, which now imports the adapter, an import cycle

Round 2, after the first verification (FAIL: a migration failing halfway, named in the plan's
Observable, had no proof - C4 covers only an unreachable database): AC 17 and C21 added, with
`TestFailingMigrationStopsAtLastGood`, and the Swept validation row now points at it. Also from
the report's observations: `api/go.mod` tidied (the four new libraries were marked indirect);
`make dev` runs `migrate` as a sequential sub-make after `up`, so `make -j dev` keeps the order
of AC 5 too; the Landing-doors row counts 8 doors, door 8 proven by C15. Not changed: a leaked
connection makes the panic test hang in `pool.Close` until the `go test` timeout instead of
failing fast - it is still caught. Nothing removed or weakened.
