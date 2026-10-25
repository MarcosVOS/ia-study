# 0001 Monorepo and DEV environment checks

Profile: standard
Plan: `.specs/features/monorepo-dev-env/plan.md`

28 checks in 4 slices · 7 one-way doors · 0 open, of which 0 block

Proof conventions: Go proofs run from the repository root with Docker available (integration
tests start their own containers through Testcontainers). Shell proofs live in
`tests/dev/dev_env_test.sh <test>`; each one starts the DEV stack with
`docker compose up -d --wait` when it needs it and exits non-zero on the first failed assertion.

## Checks

### S1 - Dependencies start with one command · 3 files · ~6 KB · ~2k

**C1** - `docker compose up -d --wait` with `.env` copied from `.env.example` exits `0` and `postgres`, `seaweedfs`, `mailpit` are all `healthy` (AC 1)
Proof: `tests/dev/dev_env_test.sh compose_up_healthy`

**C2** - Every image in the Compose file has an explicit tag that is not `latest`, and `postgres` uses a `18.x` tag (AC 2)
Proof: `tests/dev/dev_env_test.sh compose_images_pinned`

**C3** - Every published port of every service is bound to `127.0.0.1` (AC 3)
Proof: `tests/dev/dev_env_test.sh compose_ports_loopback`

**C4** - A table created in PostgreSQL and an object written to the bucket exist after `docker compose down` (no `-v`) and `up` (AC 4)
Proof: `tests/dev/dev_env_test.sh compose_data_survives_restart`

**C5** - Once `seaweedfs` is healthy, the bucket `S3_BUCKET` accepts a SigV4-signed `PUT` of an object with the credentials from `.env`, answering `200` (AC 5)
Proof: `tests/dev/dev_env_test.sh compose_bucket_signed_put`

**C6** - An unsigned `PUT` and an unsigned `GET` on the bucket are refused with `403` (AC 6)
Proof: `tests/dev/dev_env_test.sh compose_bucket_unsigned_refused`

### S2 - api and worker report health · ~14 files · ~30 KB · ~8k

**C7** - The health handler answers `GET /healthz` with `200` and the body `{"status":"ok"}` (AC 7)
Proof: `go -C api test ./internal/adapters/in/health -run '^TestHealthz$'`

**C8** - The health handler answers `GET /readyz` with `200`, `status` `ok` and both checks `ok` when every checker succeeds (AC 8)
Proof: `go -C api test ./internal/adapters/in/health -run '^TestReadyzAllOK$'`

**C9** - The health handler answers `GET /readyz` with `503`, `status` `unavailable`, `checks.postgres` `down` and `checks.storage` `ok` when only the postgres checker fails (AC 9)
Proof: `go -C api test ./internal/adapters/in/health -run '^TestReadyzPostgresDown$'`

**C10** - The health handler answers `GET /readyz` with `503`, `status` `unavailable`, `checks.storage` `down` and `checks.postgres` `ok` when only the storage checker fails (AC 10)
Proof: `go -C api test ./internal/adapters/in/health -run '^TestReadyzStorageDown$'`

**C11** - With a checker that never returns, the health handler answers `GET /readyz` with `503` and that check `down` in under 3 s (AC 11)
Proof: `go -C api test ./internal/adapters/in/health -run '^TestReadyzBoundedWhenCheckerHangs$'`

**C12** - The PostgreSQL checker succeeds against a real PostgreSQL 18 and fails against an address where nothing listens (AC 8, AC 9)
Proof: `go -C api test ./internal/adapters/out/postgres -run '^TestPingReal$|^TestPingUnreachable$'`

**C13** - The storage checker succeeds against a real SeaweedFS with the bucket, and fails when the bucket does not exist or the endpoint does not answer (AC 8, AC 10)
Proof: `go -C api test ./internal/adapters/out/s3 -run '^TestHeadBucketReal$|^TestHeadBucketMissing$|^TestHeadBucketUnreachable$'`

**C14** - Configuration loading fails, naming the variable, for each of the 8 variables `api` requires and each of the 7 `worker` requires when it is missing or empty (AC 13)
Proof: `go -C api test ./internal/config -run '^TestLoadRequiresEachVariable$'`

**C15** - The public handler of `api` answers `404` for `GET /healthz` and `GET /readyz` (AC 14)
Proof: `go -C api test ./internal/adapters/in/http -run '^TestPublicHandlerHasNoHealthRoutes$'`

**C16** - Running `api` and `worker` with `go run` against the DEV stack, `GET /healthz` returns `200` and `GET /readyz` returns `200` with both checks `ok` on each internal address (AC 7, AC 8)
Proof: `tests/dev/dev_env_test.sh exec_health_ok`

**C17** - With `postgres` stopped, `GET /readyz` on `api` and on `worker` returns `503` with `checks.postgres` `down`; with `seaweedfs` stopped instead, `503` with `checks.storage` `down` (AC 9, AC 10)
Proof: `tests/dev/dev_env_test.sh exec_readyz_dependency_down`

**C18** - With `postgres` paused (accepts nothing, answers nothing), `GET /readyz` on `api` returns `503` in under 3 s (AC 11)
Proof: `tests/dev/dev_env_test.sh exec_readyz_bounded_when_paused`

**C19** - Started while `postgres` is stopped, `api` and `worker` keep running, answer `/healthz` `200` and `/readyz` `503`, then `/readyz` `200` within 10 s of `postgres` starting, without a restart (AC 12)
Proof: `tests/dev/dev_env_test.sh exec_starts_without_postgres`

**C20** - Started with `DATABASE_URL` unset, `api` and `worker` exit with a non-zero code and print `DATABASE_URL` (AC 13)
Proof: `tests/dev/dev_env_test.sh exec_missing_variable_exits`

**C21** - On the running `api`, `GET /healthz` and `GET /readyz` on `API_HTTP_ADDR` return `404` (AC 14)
Proof: `tests/dev/dev_env_test.sh exec_public_has_no_health`

### S3 - web opens through the Vite dev server · ~12 files · ~20 KB · ~5k

**C22** - With `npm run dev` running in `web/`, `GET /` on port 5173 returns `200` and HTML containing the SvelteKit app mount (AC 15)
Proof: `tests/dev/dev_env_test.sh web_dev_serves_index`

**C23** - With `api` and the Vite dev server running, `GET /api/does-not-exist` on port 5173 returns the `404` status and body that `api` itself returns for that path on `API_HTTP_ADDR` (AC 16)
Proof: `tests/dev/dev_env_test.sh web_proxy_forwards_api`

**C24** - `npm run build` in `web/` exits `0` and `web/build/` contains `index.html` and no server bundle (AC 17)
Proof: `tests/dev/dev_env_test.sh web_build_static`

### S4 - Repository layout, configuration and readme · ~5 files · ~10 KB · ~3k

**C25** - The layout of door 1 exists (`api/go.mod` with `module github.com/MarcosVOS/ia-study/api` and `go 1.27`, `api/cmd/api`, `api/cmd/worker`, the four layer directories), `web/.nvmrc` holds `24`, and `go build ./...` in `api/` exits `0` (AC 18)
Proof: `tests/dev/dev_env_test.sh repo_layout`

**C26** - `.env` is ignored by git, `.env.example` is tracked, and the set of variables in `.env.example` equals the set read by the Go code plus the set interpolated by the Compose file (AC 19, AC 20)
Proof: `tests/dev/dev_env_test.sh repo_env_example_matches`

**C27** - `readme.md` has the section "Como rodar localmente" naming the Docker, Go and Node.js versions, `cp .env.example .env`, `docker compose up -d --wait`, and the commands that start `api`, `worker` and `web` (AC 21)
Proof: `tests/dev/dev_env_test.sh readme_section_present`

**C28** - In a fresh clone of `HEAD` in a temporary directory, running the shell blocks of "Como rodar localmente" in order brings `api`'s and `worker`'s `/readyz` to `200` and the Vite page to `200` (AC 22), and `docs/to-do.md` has "Como rodar localmente" checked (AC 23)
Proof: `tests/dev/dev_env_test.sh readme_clean_clone`
Proof: `tests/dev/dev_env_test.sh todo_item_checked`

## Coverage

| Set (size) | Member -> proof | Unproven |
| --- | --- | --- |
| `GET /healthz` statuses (1) | 200 C7, C16 | - |
| `GET /readyz` statuses (2) | 200 C8, C16 · 503 C9, C10, C11, C17 | - |
| `GET /readyz` checks (2) | `postgres` C9, C12, C17 · `storage` C10, C13, C17 | - |
| `GET /readyz` check outcome per dependency (3) | reachable C12, C13 · refused or missing C12, C13 · no answer C11, C13, C18 | - |
| required variables of `api` (8) | C14, table-driven over all 8 | - |
| required variables of `worker` (7) | C14, table-driven over all 7 | - |
| startup config: health handler mounted (2 assemblies) | `cmd/api` C16, C21 · `cmd/worker` C16 | - |
| Compose services (3) | `postgres` C1, C2, C4 · `seaweedfs` C1, C2, C4, C5 · `mailpit` C1, C2 | - |
| bucket access (2) | signed C5 · unsigned C6 | - |
| Landing doors (7) | 1 C25 · 2 C14, C26 · 3 C1, C2, C3 · 4 C24, C25 · 5 C15, C21 · 6 C12, C13 · 7 C12, C13 | - |
| `.env.example` vs readers (2 directions) | every read variable is defined C26 · every defined variable is read C26 | - |

- Claims naming a status code or response shape: C7-C11, C15-C19, C21-C23 - each has a proof that sends the request
- No other check claims more than the single case its proof exercises

## Test policy

ADR-0017 fixes how a test is built (unit without I/O, integration against real services through
Testcontainers) but not how much input space a proof must assert for operational code like this.

| Code | Required proofs | Coverage expectation |
| --- | --- | --- |
| Decides, reached across a boundary | one at its own layer **and** one through the running executable | one asserted case per row of the decision table at its own layer; the contract through the executable |
| Talks to a real dependency | one integration test against the real service | the success case and each distinct failure the caller maps to `down` |
| Decides, no I/O | one unit test | one case per member of the set |
| Wiring in `cmd/` that decides nothing | none of its own | covered by the executable-level proofs |

Evidence:

- health handler: maps 2 checkers x {ok, error, timeout} to a status and a body, 4 branch points -> decides
- configuration loading: 8 + 7 required variables, one rejection branch each -> decides
- PostgreSQL and storage checkers: forward one call each, but the failure kinds they map differ per dependency -> real-dependency proof
- closest analogue in the repo: none, this is the first code

Cost: 5 handler unit tests, 1 table-driven config test, 5 integration tests, 13 shell proofs.

## Swept

- validation: C14, C20
- failure modes: C9, C10, C17, C19
- idempotency: n/a - nothing is written by the application; repeated `docker compose up` is idempotent by Compose itself
- authorization: C3, C6, C15, C21
- concurrency: n/a - the readiness checks are read-only and share no mutable state
- data lifecycle: C4
- dependency failure: C11, C12, C13, C18
- state transitions: C19 - dependency down to up without a restart
- observability: C7, C8 - the probes themselves; logs, traces and metrics are item 0002

## Handoff

- S1-S4 together ≈ 18k tokens (about 60 new files, ~75 KB, all new; nothing existing is read beyond the docs already loaded), under the 150k budget - one builder

- **Boundary:** C1-C28 closed; every proof green at the commit that adds this line
- **Settled mid-build:** the user stopped the container `ia_study-postgres-1` of another project to free port 5432; health ports moved from 9090/9091 to 8081/8082 because 9090 was taken (plan Assumptions updated); the SeaweedFS health check writes a `_healthcheck` object, because after a restart the bucket answers reads about 13 s before writes succeed
- **Abandoned:** a `HEAD` on the bucket as the Compose health check - reported healthy while the first write still timed out after a restart
