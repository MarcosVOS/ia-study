# 0004 Database and migrations verification

**Verdict**: FAIL
**Profile**: standard
**Diff range**: 3840241..b5ed9c3 (3840241 = `main`, the feature base)
**Round**: 1 - full
**Verifier**: independent sub-agent (author != verifier)

Scope. Every check C1-C20 of `checks.md`, over `3840241..b5ed9c3` on `feature/db-migrations`.
All proofs were run by this Verifier at `b5ed9c3`:

- the 13 Go tests named by C1-C3, C7-C9, C11-C15, C17, C18 in one invocation,
  `go -C api test ./migrations ./internal/adapters/out/postgres ./internal/testsupport -run '^(TestUpFromEmpty|TestDownOneThenUp|TestDownToZero|TestUnitOfWorkCommitKeepsJob|TestUnitOfWorkErrorRollsBack|TestUnitOfWorkPanicRollsBack|TestUnitOfWorkTranslatesConstraint|TestUnitOfWorkUnregisteredConstraint|TestQuerySpan|TestQuerySpanHasNoParameters|TestPingRecordsNoSpan|TestPostgresHelper|TestPostgresHelperRemovedAtCleanup)$' -v -count=1`:
  each shown as `--- PASS` (plus subtests `items`, `deferred_items`, `uses_the_helper`), three packages `ok`;
- `go -C api vet ./... && go -C api test ./... -count=1`: exit 0, 10 packages `ok`, 3 without test files;
- the 12 shell proofs sequentially, each printing `PASS: <name>` (the script prints it only after
  the test function returns under `set -euo pipefail`): `migrate_up_empty_db`, `migrate_down_then_up`,
  `migrate_unreachable_fails`, `make_dev_migrates_before_processes`, `migrate_tools_pinned`,
  `app_imports_only_domain`, `exec_pools_traced`, `readme_migrate_documented`, `exec_health_ok`,
  `repo_layout`, `repo_env_example_matches`, then `readme_clean_clone` with Node.js v24.22.1 (exit 0).

Every named test exists in the tree and was added or changed by the diff, except the regression
proofs of C20 (`exec_health_ok`, `repo_layout`, `repo_env_example_matches`), which are earlier
items' proofs by design. Faults were injected only in a scratch worktree
(`git worktree add --detach <scratchpad>/wt HEAD`), reverted after each (`git checkout -- .`) and
removed at the end (`git worktree remove --force`, `git worktree prune`). The real tree's
`git status --porcelain` was empty before and is empty after, apart from this report.

Step 1 (binding sources against the checks) runs only under `ui`, and step 5 (user walkthrough)
only for user-facing flows; neither applies to this `standard`, backend-only feature.

The verdict is FAIL on one coverage gap: the plan's `Observable` table names a `make migrate`
outcome - a migration failing halfway, goose stopping at the failing version and leaving the
earlier ones applied - and lands it on "AC 4", but AC 4 and C4 cover only an unreachable
database, and no proof anywhere runs a failing migration. The checks' `Swept` validation row
repeats the attribution ("goose rejects a malformed one by failing (C4's exit path)"). The
behaviour itself is correct: run by hand in the scratch worktree with a broken `00003` file on a
fresh database, `make migrate` exited `2` and left the goose version at `2`. What is missing is
the proof. Every check C1-C20 is green with a located assertion, and all five faults were killed.

## Binding sources

Step 1 runs only under `ui`, so it was not run for this `standard` feature. The plan's binding
sources (`docs/backlog/0004-fundacao-banco-e-migrations.md`, ADR-0003, ADR-0008, ADR-0009, ADR-0017,
ADR-0021) were opened only as context for the coverage sweep. They raised no finding in that sweep.

## Checks

| Check | Claim | Proof run | Evidence | Result |
| --- | --- | --- | --- | --- |
| C1 | empty DB: `make migrate` exit 0, `unaccent`, `river_job`, version == file count; second run exit 0, version unchanged | `migrate_up_empty_db` PASS; Go batch `--- PASS: TestUpFromEmpty` | `tests/dev/dev_env_test.sh:518-519` - `make migrate` non-zero -> fail; `:520` - `pg_extension unaccent count = 1`; `:521` - `to_regclass('public.river_job') IS NOT NULL = t`; `:522` - `migrate_version = migrate_files`; `:523-524` - second run exit 0 and same version; `api/migrations/migrations_test.go:59` - `version != fileCount`; `:62` - `!unaccent OR !riverJob`; `:67` - second `Up` `err != nil OR len(res) != 0` | PASS |
| C2 | `make migrate-down` exit 0, version latest-1, earlier objects present; `make migrate` restores latest | `migrate_down_then_up` PASS; Go batch `--- PASS: TestDownOneThenUp` | `tests/dev/dev_env_test.sh:532-533` - `make migrate-down` non-zero -> fail; `:534` - version `= latest - 1`; `:535` - `unaccent` still `1`; `:536-537` - re-migrate exit 0, version `= latest`; `migrations_test.go:86` - `got != latest-1`; `:91` - `!unaccent OR riverJob OR riverTables != 0`; `:97` - `got != latest` | PASS |
| C3 | down one by one to zero: no `river_%` table, no `unaccent`, each step no error | Go batch `--- PASS: TestDownToZero` | `migrations_test.go:113` - each `p.Down` `err != nil` -> fatal; `:117` - `version != 0`; `:121` - `unaccent OR riverTables != 0` (count from `pg_tables ... LIKE 'river\_%'`, `:36`) | PASS |
| C4 | unreachable `DATABASE_URL` -> `make migrate` non-zero | `migrate_unreachable_fails` PASS | `tests/dev/dev_env_test.sh:542-544` - `if make migrate DATABASE_URL=...127.0.0.1:1...; then fail "...exited 0"` | PASS |
| C5 | `make -n dev`: `docker compose up -d --wait` < goose `up` < `-j3 api worker web` | `make_dev_migrates_before_processes` PASS | `tests/dev/dev_env_test.sh:554` - all three lines present; `:556` - `up -lt goose && goose -lt procs`; `Makefile:27` - `dev: up migrate` | PASS |
| C6 | `go tool` goose v3.29.0, river v0.49.0, sqlc v1.31.1; `sqlc.yaml` `engine: postgresql`, schema `migrations` | `migrate_tools_pinned` PASS | `tests/dev/dev_env_test.sh:560` - goose `v3.29.0`; `:561` - river `v0.49.0`; `:562` - sqlc `= v1.31.1`; `:563` - `- engine: postgresql`; `:564` - `schema: migrations`; `api/go.mod:204-208` - `tool` block | PASS |
| C7 | callback enqueues, returns nil -> `Do` nil, one `river_job` row with the kind; compile-time `app.UnitOfWork` | Go batch `--- PASS: TestUnitOfWorkCommitKeepsJob` | `api/internal/adapters/out/postgres/unit_of_work_test.go:56` - `err != nil`; `:59` - `count(kind = 'test_job') != 1`; `api/internal/adapters/out/postgres/unit_of_work.go:21` - `var _ app.UnitOfWork = (*UnitOfWork)(nil)` | PASS |
| C8 | row + job + error -> `Do` returns that error (`errors.Is`), neither row nor job | Go batch `--- PASS: TestUnitOfWorkErrorRollsBack` | `unit_of_work_test.go:77` - `!errors.Is(err, want)`; `:80` - `river_job count != 0`; `:83` - `items count != 0` | PASS |
| C9 | enqueue + panic -> panic value reaches caller, no `river_job` row, no connection checked out | Go batch `--- PASS: TestUnitOfWorkPanicRollsBack` | `unit_of_work_test.go:101` - `got != "boom"`; `:104` - `river_job count != 0`; `:107` - `pool.Stat().AcquiredConns() != 0` | PASS |
| C10 | every non-std dep of `./internal/app/...` under `internal/app` or `internal/domain` | `app_imports_only_domain` PASS | `tests/dev/dev_env_test.sh:569` - `go list -deps` non-standard; `:572` - `[ -z "$bad" ]` after `grep -vE '.../internal/(app|domain)(/|$)'`; `api/internal/app/ports.go:3` - `import "context"` only | PASS |
| C11 | registered unique violated at statement and at commit (deferred) -> `errors.Is` domain error and `errors.As` `*pgconn.PgError` with that constraint name | Go batch `--- PASS: TestUnitOfWorkTranslatesConstraint` (`/items`, `/deferred_items`) | `unit_of_work_test.go:130` - `!errors.Is(err, errNameTaken)`; `:134` - `!errors.As(err, &pgErr) OR pgErr.ConstraintName != table+"_name_key"`, over both tables (`:122`), the deferred one declared `DEFERRABLE INITIALLY DEFERRED` (`:117`) | PASS |
| C12 | unregistered constraint -> `errors.As` finds `*pgconn.PgError`, `errors.Is` matches no registered error | Go batch `--- PASS: TestUnitOfWorkUnregisteredConstraint` | `unit_of_work_test.go:153` - `!errors.As OR ConstraintName != "items_name_key"`; `:156` - `errors.Is(err, errNameTaken)` -> fatal (the only registered error, `:145`) | PASS |
| C13 | pool query and job insert inside `Do` under a parent: spans are children; query span carries the SQL | Go batch `--- PASS: TestQuerySpan` | `unit_of_work_test.go:205` - only spans with `Parent.SpanID() == parent` counted; `:213` - `db.query.text == "SELECT 41 + 1"`; `:216` - `db.query.text` contains `river_job` and `INSERT`; `:221`, `:224` - both must be seen | PASS |
| C14 | parameter `secret-param-7f3a` in no span name, attribute or event | Go batch `--- PASS: TestQuerySpanHasNoParameters` | `unit_of_work_test.go:242` - at least the query span besides the parent; `:246` - name; `:250` - `a.Value.Emit()` of attributes; `:256` - event attributes, each `strings.Contains(..., secret)` -> error | PASS |
| C15 | `pool.Ping` under a parent records only the parent | Go batch `--- PASS: TestPingRecordsNoSpan` | `unit_of_work_test.go:279` - `len(got) != 1 OR got[0] != "parent"`; `api/internal/adapters/out/postgres/postgres.go:20` - `otelpgx.NewTracer(otelpgx.WithDisableAcquireTracer())` | PASS |
| C16 | `cmd/api` and `cmd/worker` use `postgres.NewPool`; no `pgxpool.New` outside the adapter | `exec_pools_traced` PASS | `tests/dev/dev_env_test.sh:578` - `grep 'postgres.NewPool(cfg.DatabaseURL)'` per file; `:582` - no `pgxpool.New(WithConfig)?(` outside `adapters/out/postgres`; read directly: `api/cmd/api/main.go:42`, `api/cmd/worker/main.go:42` - `pool, err := postgres.NewPool(cfg.DatabaseURL)` | PASS |
| C17 | `testsupport.Postgres(t)`: `server_version` == compose tag version (`18.6`); goose version == file count | Go batch `--- PASS: TestPostgresHelper` | `api/internal/testsupport/postgres_test.go:22` - `want` parsed from `ComposeImage(t, "postgres")` (`compose.yaml:6` `postgres:18.6-alpine`); `:27` - `got != want`; `:39` - `max(version_id) != len(files)` | PASS |
| C18 | after the subtest ends, a new connection to its address fails within 5 s | Go batch `--- PASS: TestPostgresHelperRemovedAtCleanup` (`/uses_the_helper`) | `postgres_test.go:54` - `context.WithTimeout(..., 5*time.Second)`; `:57` - `err == nil` -> fatal "connected ... after the test ended" | PASS |
| C19 | readme: `sh` block applies migrations; `make migrate`/`migrate-down` listed; clean clone reaches `/readyz` 200 on api and worker | `readme_migrate_documented` PASS; `readme_clean_clone` PASS (Node 24) | `tests/dev/dev_env_test.sh:589` - an `sh` block of the section contains `go -C api tool goose -dir migrations postgres "$DATABASE_URL" up`; `:590`, `:591` - `^make migrate +#`, `^make migrate-down +#`; `:341` - every `sh` block run with `bash -e`; `:345-346` - `wait_code .../readyz 200` for api and worker | PASS |
| C20 | whole Go suite and `go vet` pass; earlier DEV proofs still pass | `go -C api vet ./... && go -C api test ./... -count=1` exit 0; `exec_health_ok`, `repo_layout`, `repo_env_example_matches` PASS | `tests/dev/dev_env_test.sh:148` - `wait_code .../readyz 200` for both processes; `:150` - `readyz_check $p postgres ok`; `:297` - `go build ./...`; `:310` - `.env.example` defined == read | PASS |

## Coverage

Recomputed at b5ed9c3 from each set's authority. The members came from the code, the Makefile,
goose's behaviour and the plan, not from the artifact's own `Coverage` table. Then both artifacts
were swept for sets that have no row.

| Set (size) | Recomputed from | Member -> proof | Unproven |
| --- | --- | --- | --- |
| `make migrate` outcomes (4) | `Makefile:21-22` + goose CLI behaviour + plan `Observable` rows | applies from empty C1 (`dev_env_test.sh:519-522`) · no-op when up to date C1 (`:523-524`) · unreachable database fails C4 (`:542-544`) · **a migration failing halfway: non-zero exit, earlier versions stay applied** - plan `Observable` "what it prints when it fails halfway ... - AC 4", no proof (AC 4/C4 cover only the unreachable database; `checks.md` Swept "C4's exit path" for a malformed migration is not what C4 runs) | a migration failing halfway (plan Observable row; behaviour observed correct by hand: exit 2, version stays 2) |
| `make migrate-down` outcomes (2) | `Makefile:24-25` | undoes only the last C2 (`:534-535`, `migrations_test.go:86-91`) · re-applied after C2 (`:536-537`, `:97`) | - |
| migration objects (2) | `api/migrations/00001_unaccent.sql:4,7`, `00002_river.sql` up/down | `unaccent` C1 (`migrations_test.go:62`), C3 (`:121`) · River tables C1 (`:62`), C3 (`:121`) | - |
| `Do` outcomes (3) | `unit_of_work.go:41-57` (commit, rollback on error, rollback + re-panic) | nil -> commit C7 (`unit_of_work_test.go:59`) · error -> rollback C8 (`:80-83`) · panic -> rollback and re-panic C9 (`:101-107`) | - |
| error paths out of `Do` (4) | `unit_of_work.go:54,56,61-69` | plain error unchanged C8 (`:77`) · registered at statement C11 `/items` (`:130-134`) · registered at commit C11 `/deferred_items` (`:130-134`) · unregistered C12 (`:153-156`) | - |
| query paths traced (3) | `postgres.go:20` (query tracer on, acquire tracer off) | pool query C13 (`:213`) · query inside `Do` C13 (`:216`) · ping not traced C15 (`:279`); parameters never recorded C14 (`:246-256`) | - |
| startup config: pool construction (2 assemblies) | read directly: `api/cmd/api/main.go:42`, `api/cmd/worker/main.go:42` | both `postgres.NewPool(cfg.DatabaseURL)` C16; `NewPool` exercised by C13-C15 through `testsupport/postgres.go:46` | - |
| tools pinned (3) | `api/go.mod:204-208` `tool` block | `goose` C6 (`:560`) · `river` C6 (`:561`) · `sqlc` C6 (`:562`) | - |
| Landing doors (8, the table says 7) | plan `Landing`, doors 1-8 (door 8 added during the build) | 1 C1-C3, C6, and `00002_river.sql` up/down matches `go tool river migrate-get --all --exclude-version 1 --up/--down` (verifier `diff -B -w`, exit 0) · 2 C1, C2, C4, C5 · 3 C7-C10 · 4 C7-C9 · 5 C11, C12 · 6 C13, C14 · 7 C17, C18 · 8 C15 | - |

- No `Relations` or `Surface` set exists (both `None` in the plan). AC 1-16 all map to a check.
- `checks.md`'s Landing-doors row says `(7)`. The plan has 8 doors, and door 8 is proven by C15. The count is stale, but no member is unproven.

## Test policy rows

| Row | Files it classifies | Required proof | Expectation met |
| --- | --- | --- | --- |
| Decides, against the database (`UnitOfWork.Do`, constraint translation) | `api/internal/adapters/out/postgres/unit_of_work.go` | integration tests against PostgreSQL `18.6` from Testcontainers (`testsupport.Postgres`): commit C7, error C8, panic C9, registered at statement C11 `/items`, registered at commit C11 `/deferred_items`, unregistered C12 | yes |
| Migration files | `api/migrations/00001_unaccent.sql`, `api/migrations/00002_river.sql` | Go through goose: `TestUpFromEmpty`, `TestDownOneThenUp`, `TestDownToZero` (all three cases) · shell through `make`: `migrate_up_empty_db`, `migrate_down_then_up` (down to zero only at the Go level, which the row's "one Go test **and** one shell proof" allows) | yes |
| Wiring (`NewPool` tracer, `testsupport.Postgres`) | `api/internal/adapters/out/postgres/postgres.go`, `api/internal/testsupport/postgres.go` | own-package tests: spans recorded C13, not recorded C14, C15 (`postgres` package); version C17 and cleanup C18 (`testsupport` package) | yes |

## Faults injected

| Mutation | Location | Killed |
| --- | --- | --- |
| callback error path: `tx.Rollback(...)` -> `tx.Commit(ctx)` | `api/internal/adapters/out/postgres/unit_of_work.go:53` | yes - `TestUnitOfWorkErrorRollsBack` `unit_of_work_test.go:81` "river_job rows after rollback = 1, want 0" |
| panic path: rollback before re-panic removed | `unit_of_work.go:48` | yes - `TestUnitOfWorkPanicRollsBack` fails at `unit_of_work_test.go:108` (connection still acquired). The package then hangs in `pool.Close` cleanup until the 10-minute `go test` timeout, so the kill is slow |
| commit error not translated: `return u.translate(tx.Commit(ctx))` -> `return tx.Commit(ctx)` | `unit_of_work.go:56` | yes - `TestUnitOfWorkTranslatesConstraint/deferred_items` `unit_of_work_test.go:131` |
| query parameters recorded: `otelpgx.WithIncludeQueryParameters()` added | `api/internal/adapters/out/postgres/postgres.go:20` | yes - `TestQuerySpanHasNoParameters` `unit_of_work_test.go:251` "attribute pgx.query.parameters contains the parameter" |
| `unaccent` down migration made a no-op: `DROP EXTENSION IF EXISTS unaccent;` -> `SELECT 1;` | `api/migrations/00001_unaccent.sql:7` | yes - `TestDownToZero` `migrations_test.go:122` "unaccent=true" |

Fault injection was capped at five. The Makefile ordering (C5) and the shell proofs were not
mutated, so C5's assertion `dev_env_test.sh:556` has not been made to fail.

Not a fault: a broken `00003_broken.sql` (`SELECT nope;`) was added in the worktree and
`make migrate` was run against a scratch database `verify_halfway` in the DEV PostgreSQL.
`00001` and `00002` reported OK, the run printed "goose run: ERROR 00003_broken.sql ...", `make`
exited `2`, and the goose version stayed `2`. The database was then dropped. This confirms the
behaviour the uncovered `Observable` member describes, but it is not a proof in the suite.

## Gate

- Named Go batch: 13 tests passed, 0 failed.
- `go -C api vet ./... && go -C api test ./... -count=1`: exit 0, 10 packages `ok`, 0 failed.
- Shell proofs: 12 passed, 0 failed.

## Findings

1. **Coverage gap (fails the feature).** The plan's `Observable` row "command `make migrate` |
   what it prints when it fails halfway" lands on "AC 4", but neither AC 4 nor C4 proves that
   case. No proof runs a migration that fails after earlier ones succeed and asserts that the
   exit is non-zero and the earlier versions stay applied. `checks.md` `Swept` validation
   attributes the same case to "C4's exit path", which C4 (`tests/dev/dev_env_test.sh:540-545`)
   does not exercise.
   - Fix: add a proof, either Go through goose with a temporary FS containing a failing third
     file, or shell through `make migrate` with a scratch migrations directory. It should
     assert a non-zero exit and a version of `2`.
   - Alternatively, re-land the `Observable` row as goose behaviour with no check, and get the
     user's approval for that.
2. **Observation: `api/go.mod` is not tidy.** `go -C api mod tidy -diff` exits 1. `otelpgx`,
   `goose/v3`, `river` and `riverpgxv5` are imported directly by non-test code but are marked
   `// indirect` (`api/go.mod:73,132,135,138`). No check covers module tidiness, and the build and
   vet pass. It would fail any future `go mod tidy` drift check.
3. **Observation: the panic test hangs on a leaked connection.** A regression that leaks the
   connection on panic makes `TestUnitOfWorkPanicRollsBack` hang in `t.Cleanup(pool.Close)`
   (`api/internal/testsupport/postgres.go:50`) until the 10-minute `go test` timeout. It is caught,
   but only after the timeout.
4. **Observation: `make -j dev` is not ordered.** `dev: up migrate` (`Makefile:27`) orders the two
   steps only under a serial `make`. Under `make -j dev`, `migrate` (which depends only on `env`)
   could run while `up` is still waiting. C5 proves the serial order, which is how the readme
   tells you to run it.
5. **Precision note: Landing-doors count is stale.** The Landing-doors coverage row in
   `checks.md` says `(7)`, but the plan has 8 doors. Door 8 is proven by C15.
