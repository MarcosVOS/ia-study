# 0001 Monorepo and DEV environment

## Problem

The repository holds only documentation. Nobody can run anything: there is no Go module, no
front-end, no local database, no storage, and no written way to start them, so every later
backlog item (0002 onwards) has nowhere to land and its first commit would also have to invent
the layout, the environment variables and the local dependencies.

Evidence: `docs/backlog/README.md` makes 0001 the only item with no dependency and the base of
0002-0005; `docs/to-do.md` still has "Como rodar localmente" unchecked.

When this ships, someone who just cloned the repository follows only `readme.md`, starts the
dependencies with one command, runs `api`, `worker` and `web`, and sees each one healthy.

## Flow

Reuses the decisions already recorded in ADR-0005, 0009, 0011, 0015, 0016, 0020, 0021 and 0022;
nothing in the repository exists yet to reuse.

```mermaid
flowchart TD
    DEV[developer: cp .env.example .env] --> C["docker compose up -d --wait (door 3)"]
    C --> PG["postgres 18 (door 3)"]
    C --> SW["seaweedfs, creates the private bucket (door 3)"]
    C --> MP["mailpit (door 3)"]
    DEV --> API["api executable (door 1)"]
    DEV --> WK["worker executable (door 1)"]
    DEV --> WEB["web: Vite dev server, SvelteKit SPA (door 4)"]
    API -->|"readiness: ping"| PG
    API -->|"readiness: bucket reachable"| SW
    WK -->|"readiness: ping"| PG
    WK -->|"readiness: bucket reachable"| SW
    WEB -->|"proxy /api"| API
    PROBE[probe: curl or compose] -->|"GET /healthz, /readyz on the internal address (door 5)"| API
    PROBE --> WK
```

1. in: the developer's `.env`, copied from `.env.example` (door 2), loaded into the shell
2. Docker Compose starts `postgres`, `seaweedfs` and `mailpit` and waits for their health checks (door 3)
3. `api` and `worker` read the process environment (door 2), open the PostgreSQL pool and the S3 client, and serve `/healthz` and `/readyz` on their internal address (door 5); `api` also listens on the public address
4. the Vite dev server serves the SvelteKit SPA and forwards `/api/*` to the public address of `api`
5. out: `200`/`503` from `/readyz`, the start page at the Vite address; nothing is persisted by the application

## Impact

| Front | What changes |
| --- | --- |
| domain | nothing - no domain term is introduced; the layers under `api/internal/` are created empty |
| stored data | nothing to migrate - no application table exists; PostgreSQL and the bucket start empty in named volumes |
| docs | `readme.md` gains "Como rodar localmente"; `docs/to-do.md` item of the same name is checked |

## Relations

`None - no stored-data shape change`

## Surface

| Route | In | Out | Status |
| --- | --- | --- | --- |
| `GET /healthz` (internal address of `api` and `worker`) | nothing | `{"status":"ok"}` | `200` |
| `GET /readyz` (internal address of `api` and `worker`) | nothing | `{"status","checks":{"postgres","storage"}}`, each value `ok` or `down` (`unavailable` for `status`) | `200`, `503` |

## Landing

| One-way door | Literal shape | Alternative rejected |
| --- | --- | --- |
| 1. Go module and layout | `module github.com/MarcosVOS/ia-study/api`, `go 1.27` in `api/go.mod`; executables under `api/cmd/api` and `api/cmd/worker`; empty layers `api/internal/domain`, `api/internal/app`, `api/internal/adapters/in`, `api/internal/adapters/out` (ADR-0016, ADR-0021, `docs/architecture.md`) | a short local path such as `iastudy/api` - every import in every later item carries the path, and one that does not match the remote cannot be fetched by Go tooling |
| 2. Environment variable names | `API_HTTP_ADDR`, `API_HEALTH_ADDR`, `WORKER_HEALTH_ADDR`, `DATABASE_URL`, `S3_ENDPOINT`, `S3_REGION`, `S3_ACCESS_KEY_ID`, `S3_SECRET_ACCESS_KEY`, `S3_BUCKET`, plus `POSTGRES_USER`, `POSTGRES_PASSWORD`, `POSTGRES_DB` read only by Compose; the application reads only the process environment and never parses `.env` | variables named after the DEV server (`SEAWEEDFS_*`, `MINIO_*`) read by the application - ties the code to the DEV storage that ADR-0022 says production replaces |
| 3. DEV dependencies in Compose | services `postgres` (`postgres:18.x`), `seaweedfs` (`chrislusf/seaweedfs` at a fixed release, bucket and credentials from the environment), `mailpit` (fixed release); named volumes; every port published on `127.0.0.1` only; a health check on each | an init container creating the bucket - SeaweedFS creates it from `S3_BUCKET` (ADR-0022) |
| 4. Front-end toolchain | SvelteKit with `adapter-static`, SSR off, `fallback: index.html`; npm with a committed `package-lock.json`; Node.js 24 pinned in `web/.nvmrc` and `engines` | pnpm - one more tool to install for no gain at this size |
| 5. Health on a separate internal address | `/healthz` and `/readyz` served only on `API_HEALTH_ADDR` / `WORKER_HEALTH_ADDR`, never on `API_HTTP_ADDR` (ADR-0015) | the same listener as the public API - exposes probes through the `/api` proxy and later through the public domain |
| 6. New Go dependencies | `github.com/jackc/pgx/v5` (ADR-0009); `github.com/aws/aws-sdk-go-v2` with `service/s3`, path-style addressing and checksums only when required (ADR-0022) | `minio-go` - see ADR-0022 |
| 7. Test dependency | `github.com/testcontainers/testcontainers-go` with the `postgres` module and a generic container for SeaweedFS, same image tags as the Compose file (ADR-0017, ADR-0022) | the Compose stack as the Go test fixture - tests would depend on, and stop, the developer's running DEV services |

- Nothing else in this change is hard to reverse

## Criteria

### S1: Dependencies start with one command (P1)

A clean clone with `.env` copied from `.env.example` gets PostgreSQL, SeaweedFS and Mailpit healthy with one command.

**Acceptance Criteria**

1. WHEN `docker compose up -d --wait` runs at the repository root with `.env` copied unchanged from `.env.example` THEN the command SHALL exit `0` with the services `postgres`, `seaweedfs` and `mailpit` all reported `healthy`
2. The Compose file SHALL reference every image by an explicit version tag, never `latest`, and `postgres` SHALL use a `18.x` tag
3. The Compose file SHALL publish every service port bound to `127.0.0.1` only
4. WHEN the services are stopped with `docker compose down` (without `-v`) and started again THEN a table created in PostgreSQL and an object written to the bucket before the restart SHALL still exist
5. WHEN `seaweedfs` reports healthy THEN the bucket named by `S3_BUCKET` SHALL exist and accept a signed `PutObject` with the credentials from `.env`
6. IF a request to the bucket is unsigned THEN the storage SHALL refuse it with `403`

**Independent test:** clean clone, `cp .env.example .env`, `docker compose up -d --wait`, then `docker compose ps` shows three healthy services.

### S2: api and worker report health (P1)

Both executables start with `go run` and answer liveness and readiness on their internal address.

**Acceptance Criteria**

7. WHEN `GET /healthz` reaches the internal address of `api` or of `worker` THEN it SHALL return `200` with `{"status":"ok"}`
8. WHILE PostgreSQL and the bucket are reachable `GET /readyz` on `api` and on `worker` SHALL return `200` with `status` `ok` and both checks `ok`
9. IF PostgreSQL is unreachable THEN `GET /readyz` SHALL return `503` with `status` `unavailable` and `checks.postgres` `down`
10. IF the bucket is unreachable THEN `GET /readyz` SHALL return `503` with `status` `unavailable` and `checks.storage` `down`
11. IF a dependency does not answer THEN `GET /readyz` SHALL respond within 3 s
12. IF PostgreSQL is unreachable when the process starts THEN the process SHALL keep running, answer `GET /healthz` with `200`, and answer `GET /readyz` with `200` once PostgreSQL is back, without a restart
13. IF a required environment variable from door 2 is missing or empty at startup THEN the process SHALL exit with a non-zero code and print the variable's name
14. WHEN `GET /healthz` or `GET /readyz` reaches `API_HTTP_ADDR` THEN `api` SHALL return `404`

**Independent test:** with the dependencies up, run both executables, curl `/readyz` (200), `docker compose stop postgres`, curl again (503 naming `postgres`).

### S3: web opens through the Vite dev server (P1)

The SvelteKit SPA starts and reaches the API through the same-site proxy.

**Acceptance Criteria**

15. WHEN `npm run dev` runs in `web/` THEN `GET /` on the Vite address SHALL return `200` with the HTML of the SvelteKit app
16. WHEN the Vite dev server receives a request under `/api/` THEN it SHALL forward it to `API_HTTP_ADDR` and return the response of `api` unchanged
17. WHEN `npm run build` runs in `web/` THEN it SHALL exit `0` and produce static files only, with `index.html` as the SPA fallback

**Independent test:** `npm run dev`, open `http://localhost:5173/`, then curl `http://localhost:5173/api/anything` and get the 404 written by `api`, not by Vite.

### S4: Repository layout, configuration and readme (P1)

The monorepo layout exists, no secret is versioned, and the readme alone is enough to start.

**Acceptance Criteria**

18. The repository SHALL contain `api/` with the layout of door 1 and `web/` with the toolchain of door 4, each building with its own tools (`go build ./...` in `api/`, `npm run build` in `web/`)
19. The repository SHALL ignore `.env` in git and track `.env.example`
20. The `.env.example` file SHALL define every variable that the Go code and the Compose file read, and no variable that nothing reads
21. The `readme.md` SHALL contain the section "Como rodar localmente" with the Docker, Go and Node.js versions, the copy of `.env.example`, and the commands that start the dependencies, `api`, `worker` and `web`
22. WHEN the commands of "Como rodar localmente" run in order on a clean clone THEN criteria 1, 8 and 15 SHALL hold
23. WHEN this item is done THEN `docs/to-do.md` SHALL have the item "Como rodar localmente" checked

**Independent test:** a fresh clone in a temporary directory, following only `readme.md`.

## Out of scope

| Excluded | Why |
| --- | --- |
| The `observability` profile, OpenTelemetry and structured logging | item 0002 |
| `openapi.yaml`, generated code, Problem Details, Scalar | item 0003 |
| Migrations, `sqlc`, River, the second worker process with its own queues | item 0004 - queues do not exist before River |
| Dockerfile, the `app` profile, CI | item 0005 |
| SMTP variables read by the application | item 0007 is the first code that sends e-mail; Mailpit only runs |

## Assumptions

| Assumption | Chosen default | Rationale | Confirmed? |
| --- | --- | --- | --- |
| Node.js version | 24 (LTS) | 22, installed today, leaves maintenance in April 2027, before the launch | y |
| Go version | 1.27, the installed and current release | latest stable | y |
| How `.env` reaches `go run` | the readme loads it into the shell (`set -a; . ./.env; set +a`) and runs `go -C api run ./cmd/api` and `./cmd/worker` | keeps the binaries identical to production, where the host injects the variables (ADR-0005); POSIX shells only | y |
| Default addresses | `API_HTTP_ADDR=:8080`, `API_HEALTH_ADDR=:8081`, `WORKER_HEALTH_ADDR=:8082` (changed from 9090/9091 during the build: 9090 was taken on the dev machine and is the common Prometheus port), Vite on 5173, PostgreSQL 5432, SeaweedFS S3 8333, Mailpit 1025 and 8025 | defaults of each tool where they exist; all overridable | y |
| Readiness check of the storage | a `HeadBucket` on `S3_BUCKET`, each check bounded to 2 s | proves credentials and bucket together, cheaply | y |
| Start page content | a single page with the product name, no screen from `docs/wireframes.md` | the screens arrive with their items | y |
| Which worker process runs in 0001 | one `worker` process | queues and the second process arrive with River in 0004; `WORKER_HEALTH_ADDR` lets a second one override its port then | y |

**Open questions:** none - all resolved or logged above.

## Observable

| Surface | Decision | Landing |
| --- | --- | --- |
| API `GET /healthz`, `GET /readyz` | response shape | AC 7, AC 8 |
| API `GET /readyz` | error shape and codes | AC 9, AC 10 |
| API `GET /healthz`, `GET /readyz` | who may call it | AC 14 - internal address only, no authentication (door 5) |
| API `GET /healthz`, `GET /readyz` | versioning | n/a - probes outside the versioned public API (ADR-0015) |
| API `GET /healthz`, `GET /readyz` | rate limit behaviour | n/a - internal address, never exposed publicly |
| command `docker compose up -d --wait` | exit codes and failure halfway | AC 1 - non-zero when a health check fails, from Compose itself |
| command `go run ./cmd/api`, `./cmd/worker` | output and exit codes | AC 13 |
| command `go run ./cmd/api`, `./cmd/worker` | flags and their defaults | n/a - configuration comes only from environment variables (ADR-0005) |
| command `npm run dev`, `npm run build` | output and exit codes | AC 15, AC 17 - the SvelteKit defaults |
| document `readme.md` "Como rodar localmente" | structure and what the reader does next | AC 21, AC 22 |
| screen start page | empty, loading, error, unauthorised states | n/a - static placeholder with no data and no session |

## Sources

- `docs/backlog/0001-fundacao-monorepo-e-ambiente-dev.md` - the scope and "Pronto quando"
- ADR-0015, ADR-0020, ADR-0022 - health endpoints, Compose, SeaweedFS and the S3 client
