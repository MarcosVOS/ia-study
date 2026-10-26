# 0004 Database and migrations

## Problem

The back-end can reach PostgreSQL (`pool.Ping` in `/readyz`) and do nothing else with it. There
is no migration, so the database is an empty schema and a table would have to be created by
hand, which ADR-0003 forbids. There is no transaction boundary, so the first use case that
writes (item 0006 onwards) would decide on its own how a transaction opens, whether a job can be
enqueued inside it, and how a duplicate name becomes an error the student understands. ADR-0008
rule 1 (the job is born in the same transaction as the data) and ADR-0021 rules 2 and 4 (every
write through a `UnitOfWork`; constraint violations translated in one place) would be decided by
whoever writes the first repository. Queries leave no span, so the trace of a request stops at
the HTTP layer.

Evidence: `docs/backlog/0004-fundacao-banco-e-migrations.md` places this before any domain
table; ADR-0019 lists a CI job "Migrations: aplicar todas num banco vazio e desfazer a última",
which item 0005 needs something to run against.

When this ships, `make migrate` brings an empty database to the latest schema (the `unaccent`
extension and the River tables), `make migrate-down` undoes the last migration, a use case can
open a transaction that hands it the job queue bound to that transaction, a constraint
violation leaves the adapter as the domain error registered for it, every query is a span, and
integration tests get a real PostgreSQL 18 with all migrations applied in one call.

## Flow

Reuses the pgx pool and its `Ping` health check (item 0001), the OpenTelemetry tracer provider
(item 0002) and the Testcontainers PostgreSQL module with the image read from `compose.yaml`
(`testsupport.ComposeImage`); River and goose do the queue and the migration bookkeeping.

1. `make migrate` / `make migrate-down` -> `goose` (door 2) -> applies or undoes the files of `api/migrations/` (door 1) on `DATABASE_URL`
2. a use case in `app/` -> `UnitOfWork.Do` (door 3) -> the PostgreSQL adapter (exists, `adapters/out/postgres`) opens a transaction on the pool and hands the callback a `Tx` whose `Jobs()` inserts into the River tables through that transaction (door 4)
3. the callback returns `nil` -> commit; returns an error or panics -> rollback, and the job inserted inside is gone with the data
4. any error leaving `Do` -> the constraint translation (door 5): a violation of a registered constraint becomes its domain error, anything else stays wrapped as it was
5. every query on the pool -> the pgx tracer (door 6) -> one span, child of the span in the context
6. an integration test -> `testsupport` (exists) starts PostgreSQL 18 from the `compose.yaml` image, applies every file of `api/migrations/` and returns a pool (door 7)

## Impact

| Front | What changes |
| --- | --- |
| domain | new term: `UnitOfWork` - the port a use case asks for a transaction; lives in `app/`. Already named in ADR-0021 and `docs/architecture.md` |
| stored data | nothing to migrate - the database is empty; the first migration creates the extension and the River tables |
| `api/internal/adapters/out/postgres` | `NewPool` gains the query tracer; the `/readyz` ping of the `api` and the `worker` keeps using the same pool; the existing `postgres_test.go` moves to the external `postgres_test` package (package clause and `postgres.NewPool` qualifier only), because `testsupport` now imports the adapter and an internal test would form an import cycle (changed during the build) |
| `Makefile` | gains `migrate` and `migrate-down`; `dev` runs `migrate` after `up`; the `help` column widens to fit `migrate-down` |
| `readme.md` | "Como rodar localmente" gains the migrate step and the two targets in "Atalhos com make" |
| `api/go.mod` | gains `goose`, `river`, `riverpgxv5`, `otelpgx`; `goose`, `river` and `sqlc` CLIs pinned as Go `tool`s |
| `api/cmd/worker/main.go` | the package comment says queues are consumed "from item 0004"; it changes to say the worker consumes them once the first job exists |
| `docs/data-model.md` | nothing - the River tables are already cited and not redesigned; no domain table yet |

## Relations

`None - no domain table; the River tables follow River's own shape (ADR-0009) and are not designed here`

## Surface

`None - nothing consumed outside; `make migrate` and `make migrate-down` are repository commands, walked in Observable`

## Landing

| One-way door | Literal shape | Alternative rejected |
| --- | --- | --- |
| 1. Migration files | `api/migrations/NNNNN_<name>.sql`, goose SQL format with `-- +goose Up` / `-- +goose Down`, sequential numbering (`goose -s`); `00001_unaccent.sql` (`CREATE EXTENSION IF NOT EXISTS unaccent`), `00002_river.sql` holding the output of `river migrate-get --all --exclude-version 1` (up and down) for the pinned River version; the directory is also an `embed.FS` (`migrations.FS`) for the tests | timestamp versions - two branches never collide here (one developer), and sequential numbers read in order; Go migrations - ADR-0003 asks for SQL |
| 2. Who applies migrations | `make migrate` = `go -C api tool goose -dir migrations postgres "$DATABASE_URL" up`, `make migrate-down` = the same with `down`; `make dev` runs `migrate` before the processes | the `api` applying them at start - `api` and two workers start together and would race for the lock, and a schema change would ride on a process restart (decided by the user) |
| 3. `UnitOfWork` port | in `app/ports.go`: `type UnitOfWork interface { Do(ctx context.Context, fn func(ctx context.Context, tx Tx) error) error }`, `type Tx interface { Jobs() Jobs }` (repositories join as methods, one per aggregate), `type Jobs interface { Enqueue(ctx context.Context, job Job) error }`, `type Job interface { Kind() string }`; commit when `fn` returns `nil`, rollback on an error or a panic, which is re-raised | a transaction carried in `context.Context` - which call is inside the transaction becomes invisible at the call site |
| 4. Jobs through River in the same transaction | `Jobs.Enqueue` calls `InsertTx` of an insert-only `river.Client` (no workers registered) with the `riverpgxv5` driver, on the transaction `Do` opened; `app.Job` has the same `Kind() string` method as `river.JobArgs`, so the adapter passes the job through | a separate `jobs` table - ADR-0009 already replaced it with River's; enqueuing after commit - loses ADR-0008 rule 1 |
| 5. Constraint translation in one place | the adapter is built with `map[string]error` from constraint name to domain error; `Do` returns `fmt.Errorf("%w: %w", domainErr, pgErr)` for a `*pgconn.PgError` whose `ConstraintName` is registered, and the original error otherwise; the map lives next to the adapter and is empty until the first domain constraint (item 0009) | translating in each repository - ADR-0021 rule 4 asks for one place; matching on the message text - changes with the PostgreSQL locale and version |
| 6. Query spans | `otelpgx` as the pool's `ConnConfig.Tracer`, default options: the statement text is recorded, parameter values never are | a hand-written `pgx.QueryTracer` - same output, more code to keep; `otelpgx.WithIncludeQueryParameters` - would put student data in spans (ADR-0015) |
| 7. Integration test base | `testsupport.Postgres(t) *pgxpool.Pool`: one container per call, image from `compose.yaml`, every migration of `migrations.FS` applied with goose, container removed at test cleanup | a shared container across packages - Go runs packages as separate processes, so sharing needs an external lifecycle; a mocked database - ADR-0017 forbids it |

| 8. Connection acquire not traced (added during the build) | `otelpgx.NewTracer(otelpgx.WithDisableAcquireTracer())`; a new connection still records one `connect` span | the default acquire tracer - every `/readyz` ping every few seconds would record a span, contradicting AC 14 |

- Nothing else in this change is hard to reverse

## Criteria

### S1: The schema is versioned (P1)

An empty database reaches the latest schema with one command, and the last step undoes.

**Acceptance Criteria**

1. WHEN `make migrate` runs against an empty database THEN the system SHALL apply every migration of `api/migrations/` and exit `0`, leaving the `unaccent` extension installed and the table `river_job` present
2. WHEN `make migrate-down` runs after all migrations are applied THEN the system SHALL undo only the last migration and exit `0`, and a following `make migrate` SHALL exit `0` again
3. WHEN every migration is undone one by one from the latest THEN the system SHALL leave no `river_*` table and no `unaccent` extension
4. IF the database is unreachable THEN `make migrate` SHALL exit non-zero
5. WHEN `make dev` starts THEN the system SHALL run `make migrate` after the dependencies are healthy and before the `api` and the `worker` start
17. IF a migration fails while being applied THEN the system SHALL stop at it with an error and keep every earlier migration applied, the goose version at the last good one (added after the first verification)

**Independent test:** `docker compose down -v && make up && make migrate && make migrate-down && make migrate`.

### S2: A write and its job share one transaction (P1)

A use case gets a transaction with the job queue bound to it; rollback takes the job with it.

**Acceptance Criteria**

6. WHEN the callback of `UnitOfWork.Do` enqueues a job and returns `nil` THEN the system SHALL commit and the job SHALL exist in `river_job` with its kind
7. IF the callback of `UnitOfWork.Do` enqueues a job and returns an error THEN the system SHALL roll back, return that error, and the job SHALL not exist in `river_job`
8. IF the callback of `UnitOfWork.Do` enqueues a job and panics THEN the system SHALL roll back, the job SHALL not exist in `river_job`, and the panic SHALL propagate to the caller
9. The `app` package SHALL declare `UnitOfWork`, `Tx`, `Jobs` and `Job` importing nothing outside the standard library and `domain/`

**Independent test:** the integration test enqueues inside a transaction that returns an error and counts zero rows in `river_job`.

### S3: Constraint violations become domain errors in one place (P1)

The adapter turns a registered constraint into its domain error; nothing else is disguised.

**Acceptance Criteria**

10. IF a statement inside `UnitOfWork.Do` violates a constraint registered to a domain error THEN `Do` SHALL return an error for which `errors.Is` matches that domain error and `errors.As` still finds the `*pgconn.PgError`
11. IF a statement inside `UnitOfWork.Do` violates a constraint that is not registered THEN `Do` SHALL return an error for which `errors.As` finds the `*pgconn.PgError` and `errors.Is` matches no registered domain error

**Independent test:** a test creates a table with a unique constraint, registers it, inserts the same value twice inside `Do`, and gets the domain error.

### S4: Every query is a span (P1)

The trace of a request continues into the database without carrying data.

**Acceptance Criteria**

12. WHEN a query runs on the pool with a span in its context THEN the system SHALL record one span for it, child of that span, with the statement text
13. The system SHALL never record the values of query parameters in a span
14. WHEN `/readyz` pings PostgreSQL THEN the system SHALL record no query span

**Independent test:** run a parameterised query under a parent span with an in-memory exporter and read one child span with the SQL and without the value.

### S5: Integration tests get a real migrated database (P1)

One call gives a test PostgreSQL 18 with the whole schema.

**Acceptance Criteria**

15. WHEN an integration test calls `testsupport.Postgres(t)` THEN the system SHALL return a pool connected to a PostgreSQL whose image is the `postgres` image of `compose.yaml`, with every migration of `api/migrations/` applied
16. WHEN the test that called `testsupport.Postgres(t)` ends THEN the system SHALL remove its container

**Independent test:** a test calls the helper, reads `server_version` starting with `18` and the latest goose version equal to the number of migration files.

## Out of scope

| Excluded | Why |
| --- | --- |
| Domain tables and their constraints | each arrives with the item that uses it (0006 onwards), with its migration and `docs/data-model.md` |
| `sqlc` queries and running `sqlc` in `make generate` and the drift check | `sqlc` needs at least one query; `sqlc.yaml` lands now and the first query, with its generation and drift check, lands in item 0006 (decided by the user) |
| River workers, queues and periodic jobs in the `worker` | no job kind exists; they arrive with items 0011 and 0015 |
| Wiring `UnitOfWork` into `cmd/api` | no use case uses it yet; it is wired by the first one (item 0006) |
| Applying migrations in production and in the image | decided with the image (item 0005) and the hosting (item 0025) |
| The CI "Migrations" job | item 0005 runs it; this item makes the check exist and runnable |
| An immutable `unaccent` wrapper for expression indexes | needed only by the first case-and-accent-insensitive index (item 0009) |
| Pool metrics | ADR-0015 lists no database metric |

## Assumptions

| Assumption | Chosen default | Rationale | Confirmed? |
| --- | --- | --- | --- |
| Versions | `goose` v3.29.0, `river` and `riverpgxv5` v0.49.0, `otelpgx` v0.13.0, `sqlc` v1.31.1 - the latest each at planning time | first use of each in the repo | n |
| River migration 1 | excluded from the goose file | it only creates `river_migration`, River's own migration ledger, which goose replaces (River's guidance for external migration tools) | n |
| `sqlc.yaml` contents | `engine: postgresql`, schema `api/migrations`, queries `api/internal/adapters/out/postgres/queries`, `sql_package: pgx/v5`, output next to the adapter | the layout `docs/architecture.md` describes (`postgres/ ... sqlc por baixo`) | n |
| Isolation level | PostgreSQL's default, `READ COMMITTED` | no use case yet needs more; the invariants rest on unique indexes (ADR-0021 rule 4), which hold under it | n |

**Open questions:** none - all resolved or logged above.

## Observable

| Surface | Decision | Landing |
| --- | --- | --- |
| command `make migrate` | output format and verbosity | goose's own log, one line per version applied - AC 1 |
| command `make migrate` | exit codes | AC 1, AC 4 |
| command `make migrate` | what it prints when it fails halfway | goose stops at the failing version, prints the SQL error and leaves the earlier versions applied, each in its own transaction - AC 17 |
| command `make migrate-down` | output and exit codes | AC 2 |
| command `make migrate`, `make migrate-down` | flags and defaults | n/a - no flags; the database comes from `DATABASE_URL` in `.env` |
| document `readme.md` | structure | Impact - one step in "Como rodar localmente" and two lines in "Atalhos com make" |
| screen, API | any | n/a - no screen and no route in this item |

## Sources

- `docs/backlog/0004-fundacao-banco-e-migrations.md` - scope and "Pronto quando"
- ADR-0003, ADR-0008, ADR-0009, ADR-0017, ADR-0021 - migrations, job in the same transaction, the libs, real-database tests, `UnitOfWork` and constraint translation
