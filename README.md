# IA Study

**A study platform that turns a course's PDFs into multiple-choice questions with cited explanations — so a student finds out what they didn't understand before the exam, not after.**

[![CI](https://github.com/MarcosVOS/ia-study/actions/workflows/ci.yml/badge.svg)](https://github.com/MarcosVOS/ia-study/actions/workflows/ci.yml)
[![Go](https://img.shields.io/github/go-mod/go-version/MarcosVOS/ia-study?filename=api%2Fgo.mod&logo=go)](api/go.mod)
[![Tag](https://img.shields.io/github/v/tag/MarcosVOS/ia-study?sort=semver)](https://github.com/MarcosVOS/ia-study/tags)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

> The product and the documentation under `docs/` are written in Portuguese — the app is built for Brazilian university students.

## Why it exists

Re-reading course material creates an illusion of competence: the content feels familiar,
so it feels known. The gap only shows up when the student tries to apply it — late, and
with no explanation attached.

IA Study attacks both halves of that. The student uploads the PDFs their professor handed
out and practices with questions generated from them, so mistakes surface *during* study.
And when they get one wrong, the explanation cites the page of the material the answer
comes from, so they can check it against what the course actually teaches.

What it deliberately does **not** do: summaries, flashcards, adaptive review, gamification
and a conversational tutor. The first three serve different problems (long material,
forgetting); the last two depend on an answer history that only the MVP produces. The
reasoning for each is in the non-goals of the [PRD](docs/prd.md).

## What works today

- **Accounts**: sign-up, login, password recovery and account deletion — which erases all
  of the student's data.
- **Courses and material**: the student creates courses and uploads PDFs. Search by name
  ignores case and accents ("gestao" finds _Gestão e Qualidade de Software_). A scanned
  PDF is rejected with a clear message, because there is no text to extract.
- **Sessions of 5, 10 or 20 questions** over all or some of a course's PDFs. Every session
  brings questions the student hasn't seen; when the chosen material yields no new ones,
  the screen offers the three ways out instead of an error.
- **Grading is exact, against the answer key** — the AI generates the question, but never
  grades the answer.
- **Explanations with a page citation** on wrong answers.
- **History and "redo the ones I got wrong"**, per course, with each answer recorded the
  moment it is given. A session abandoned midway stays in progress and resumes where it
  left off.
- **Report a question** (wrong key, outside the material, confusing): the question never
  appears again and the answer leaves the history. The share of reported questions is the
  product's early quality signal, read by `make early-signal`.

Thirteen screens, from sign-up to the session result. The full inventory is in
[`docs/wireframes.md`](docs/wireframes.md) and [`docs/api-map.md`](docs/api-map.md).

## Running it

Prerequisites: **Docker 28+** with Compose v2, **Go 1.27**, **Node 24** (`nvm use` inside
`web/`) and a POSIX shell.

```sh
git clone https://github.com/MarcosVOS/ia-study.git
cd ia-study
make dev
```

`make dev` creates `.env` from `.env.example`, brings up PostgreSQL, SeaweedFS and Mailpit
under Compose, waits until they are healthy, applies the migrations and starts all four
processes together. `Ctrl-C` stops them all. The first run pulls the images and runs
`npm install`, so it takes a few minutes; later runs take seconds.

To generate real questions, set the AI provider key in `.env`. Everything else works
without it.

| To check | Where |
| --- | --- |
| Front-end | http://localhost:5173 |
| API contract in Scalar | http://localhost:8080/api/docs |
| Captured e-mails (Mailpit) | http://localhost:8025 |
| Health of the API and both workers | `:8081/readyz`, `:8082/readyz`, `:8083/readyz` |

`make` on its own lists the targets. `make down` stops the dependencies and keeps their
data; `docker compose down -v` wipes it too.

<details>
<summary>Starting each process by hand, without the Makefile</summary>

```sh
cp .env.example .env
docker compose up -d --wait
set -a; . ./.env; set +a

go -C api tool goose -dir migrations postgres "$DATABASE_URL" up   # migrations
go -C api run ./cmd/api                                            # terminal 1
go -C api run ./cmd/worker                                         # terminal 2
WORKER_QUEUES="$WORKER_QUESTIONS_QUEUES" \
  WORKER_HEALTH_ADDR="$WORKER_QUESTIONS_HEALTH_ADDR" \
  go -C api run ./cmd/worker                                       # terminal 3
cd web && npm install && npm run dev                               # terminal 4
```
</details>

<details>
<summary>Observability and the app in containers (both optional)</summary>

The API and the workers always write JSON logs to stdout. To see traces, metrics and logs
together in Grafana, bring up the `observability` profile, set
`OTEL_EXPORTER_OTLP_ENDPOINT=http://localhost:4318` in `.env` and restart the processes.
Grafana runs on http://localhost:3000, and every request carries a `request_id` that ties
the log to the trace. With the variable empty, nothing is exported (ADR-0015).

```sh
docker compose --profile observability up -d --wait
```

The `app` profile builds the single image and runs `migrate`, the API and both workers
from it — useful for testing the image before a deploy. Stop the processes running on the
host first, since they bind the same ports (ADR-0020).

```sh
docker compose --profile app up -d --build --wait
```
</details>

## How it works

```mermaid
flowchart TB
    student([Student])
    subgraph system[IA Study]
        web[Front-end<br/>SvelteKit SPA]
        api[API<br/>Go]
        wq[Questions worker<br/>quiz_preparation queue]
        wd[PDF worker<br/>documents and email queues]
        db[(PostgreSQL 18<br/>data + River queue)]
    end
    s3[(S3-compatible storage<br/>SeaweedFS in DEV)]
    ai[AI provider]

    student -->|HTTPS| web
    web -->|HTTP JSON /api| api
    api -.->|SSE /api/events| web
    api -->|SQL; LISTEN| db
    api -->|stores the PDF| s3
    wq & wd -->|pull jobs| db
    wq -->|generates questions| ai
    wd -->|reads and deletes PDFs| s3
```

Four processes: the front-end, the API and **two workers** — the same binary with
different queues. The questions worker serves `quiz_preparation` alone precisely so that a
long generation never queues ahead of the PDF another student is waiting on.

On the back end, three layers with a dependency rule of `adapters → app → domain` and never
the other way, enforced in CI by an import linter (`depguard`):

| Layer | Contents | May import |
| --- | --- | --- |
| `api/internal/domain/` | Entities and pure rules, one package per aggregate. No SQL, no HTTP, no queue. | The standard library only |
| `api/internal/app/` | Use cases and the outbound ports they use | `domain/` |
| `api/internal/adapters/in/` | HTTP (the interface generated from the contract) and River workers | `app/`, `domain/` |
| `api/internal/adapters/out/` | PostgreSQL (`sqlc`), S3, AI, e-mail, events, Argon2 | `app/`, `domain/` |

The context, the C4 diagrams and the flow of each operation are in
[`docs/architecture.md`](docs/architecture.md) and
[`docs/sequence-diagrams.md`](docs/sequence-diagrams.md).

## Technical decisions

Twenty-four hard-to-reverse decisions are recorded in [`docs/adr/`](docs/adr/README.md),
one per file, each with the alternatives that were rejected. The ones that shaped the code
most:

| Decision | Why | The cost I accepted | ADR |
| --- | --- | --- | --- |
| Job queue in PostgreSQL itself (River), not Redis or SQS | The job is created in the same transaction as the data that motivates it — there is no state where the PDF was stored and the extraction job was lost | The queue competes for connections and I/O with application data | [0008](docs/adr/0008-postgresql-job-queue.md) |
| Two workers as separate processes | A generation taking up to 47 s must not block the extraction of a PDF another student is waiting on | One more process to run, observe and deploy | [0008](docs/adr/0008-postgresql-job-queue.md) |
| Hexagonal architecture, with the dependency rule in the linter | The same rules run from both the API and the worker; without the boundary they leak into both | More indirection and more files than a codebase this size needs | [0021](docs/adr/0021-hexagonal-architecture.md) |
| No fake repositories: use cases tested against real PostgreSQL and S3, in containers | Much of the invariant set lives in the database (unique indexes, composite keys, cascades); a mocked database tests none of it | Docker is required to run the tests, and the tests are slower | [0017](docs/adr/0017-testing-strategy.md) |
| Contract-first OpenAPI; the Go server and the TypeScript types are generated from it | Front end and back end cannot drift silently — CI fails when the generated code does not match `openapi.yaml` | Every API change starts in the contract, not in the handler | [0010](docs/adr/0010-contract-first-openapi.md) |
| Two AI providers from different companies (`claude-haiku-5-5` primary, `gpt-6.2-sol` fallback) | A fallback inside the same account does not protect against the provider going down, and the requirement is ≤ 5% generation failure per week | Two SDKs, two response shapes and two validation paths | [0024](docs/adr/0024-provedor-e-modelo-de-ia.md) |
| Server-Sent Events for background state, not WebSocket or polling | The flow is one-way: the server announces when preparation finished | No return channel; every student action stays plain HTTP | [0018](docs/adr/0018-server-sent-events.md) |
| Server-side sessions with a cookie, not JWT | Logout and account deletion have to take effect immediately | The API is no longer stateless; every request looks the session up | [0006](docs/adr/0006-server-side-sessions.md) |

Also here: UUIDv7 as the entity id ([0012](docs/adr/0012-uuidv7-ids.md)), errors as Problem
Details / RFC 9457 ([0013](docs/adr/0013-problem-details-errors.md)), cursor pagination on
every list ([0014](docs/adr/0014-cursor-pagination.md)) and Poppler's `pdftotext` for page
text extraction ([0023](docs/adr/0023-pdftotext-text-extraction.md)).

## Tests

```sh
go -C api test ./...               # unit and integration (needs Docker)
tests/dev/dev_env_test.sh          # with no argument, lists the DEV environment tests
tests/ci/ci_test.sh                # CI, image and release, locally
cd web && npm test                 # front-end, with Vitest
```

There are 79 `_test.go` files, and more lines of test than of production code on the back
end. What they cover, and what they don't:

- **Unit**, without I/O: grading against the answer key, derived concepts (unseen question,
  question to redo, correct answers), name normalization for search, cursor encoding, and
  validation of the AI's response (four options, one key, a citation to a page that
  exists).
- **Integration** against real services, started by the tests themselves with
  Testcontainers: PostgreSQL with every migration applied, the PDF storage, the River queue
  with the workers running inside the test, and the API over HTTP against the contract.
- **Tenant isolation**: one test walks *every* route in the contract that takes an id and
  asserts that another student's id returns `404`. A new route joins the test on its own,
  because the list comes from `openapi.yaml`.
- **The AI is never called in the tests.** The provider sits behind an interface, and the
  fake implementation also returns invalid responses and failures, to exercise validation,
  retries and the `failed` state.
- **Not covered by automated tests**: the quality of the generated questions. It is
  measured by student reports (`make early-signal`), not by assertion.

## CI and releases

Every pull request to `main` runs ten jobs
([`.github/workflows/ci.yml`](.github/workflows/ci.yml)): contract lint with Redocly, a
generated-code check, `gofmt` + `go vet` + `golangci-lint` + build, `govulncheck`, the Go
tests, migrations up and down, the front end (`svelte-check`, ESLint, Vitest, build), the
image build, and the PR title. Two workflows use Claude to review the diff and to answer
`@claude` in comments.

A `vX.Y.Z` tag triggers the same CI and, on green, publishes the release with notes
generated from the conventional commits by `git-cliff`.

## Layout

```
api/                  Go back end
  cmd/                api, worker and migrate
  internal/domain/    Entities and pure rules, per aggregate
  internal/app/       Use cases and outbound ports
  internal/adapters/  in: HTTP and jobs · out: PostgreSQL, S3, AI, e-mail
  migrations/         Versioned migrations (goose)
web/                  SvelteKit front end (SPA), types generated from the contract
openapi.yaml          The contract; source of the Go server and the TypeScript types
docs/                 PRD, architecture, models, ADRs, roadmap and backlog
tests/                Shell suites for the DEV environment and for CI
compose.yaml          DEV dependencies and the app and observability profiles
Makefile              The same commands as this README, with .env loaded
```

## Documentation

| Document | What it answers |
| --- | --- |
| [PRD](docs/prd.md) | What problem, for whom, MVP scope and non-goals |
| [Architecture](docs/architecture.md) | Context, processes, integrations and code structure |
| [ADRs](docs/adr/README.md) | The 24 hard-to-reverse decisions, with alternatives |
| [Domain model](docs/domain-model.md) | Aggregates, invariants and the three state machines |
| [Data model](docs/data-model.md) | Tables, indexes and cascades |
| [API map](docs/api-map.md) | Every screen, what triggers each call and what it returns |
| [Roadmap](docs/roadmap.md) | The MVP phases and what each one unblocks |

## Status

An MVP under construction, as a learning and portfolio project. Accounts, courses, PDFs,
quiz sessions, history and "redo the ones I got wrong" are implemented and covered by
tests. **The production deploy phase has not happened yet**: hosting is undecided, there is
no environment beyond DEV, and so there is no public demo — the project runs locally with
the command above. Open items are in [`docs/backlog/`](docs/backlog/README.md).

## License

MIT. See [LICENSE](LICENSE).
