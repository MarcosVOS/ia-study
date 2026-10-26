# 0005 CI and image

## Problem

Nothing stops a broken commit from reaching `main`. The checks the ADRs ask for - a valid
contract, generated code in sync, `gofmt`/`vet`/lint, known vulnerabilities, the Go suite, the
migrations, the front-end - exist only as commands someone has to remember to run, and PR #4 and
PR #5 were merged with "no checks reported". The layer rule of ADR-0021 (`domain` imports nothing
from `app` or `adapters`) is checked by nobody. There is no image of the application, so the
first deploy would also be the first time `api` and `worker` run outside `go run`, and the
database of that environment has no way to reach the current schema (item 0004 left it here).
Each release is assembled by hand: tag, notes written from `git log`, `gh release create`.

Evidence: `docs/backlog/0005-fundacao-ci-e-imagem.md`; `gh pr checks 5` printed "no checks
reported on the 'feature/db-migrations' branch"; ADR-0019 makes the CI jobs required checks;
ADR-0020 asks for one image with `api` and `worker` and a Compose profile `app`.

When this ships, every pull request to `main` runs the ADR-0019 jobs filtered by path, `main`
accepts only pull requests whose required checks pass, a `domain` import of `adapters` or a
title outside Conventional Commits fails the PR, the image builds in CI and runs `api`, `worker`
and `migrate` locally under the profile `app`, and pushing a `v*` tag publishes the Release by
itself.

## Flow

Reuses the existing commands as the jobs' bodies - `make check-generated`, `go -C api test`,
`make migrate` / `make migrate-down`, `npm run check|test|build` - so CI runs what a developer
runs; the workflow only decides when.

```mermaid
flowchart TD
    PR[pull request to main] --> C["changes: dorny/paths-filter (door 1)"]
    C --> J1[Contrato: Redocly lint (door 9)]
    C --> J2[Código gerado: make check-generated (exists)]
    C --> J3["Go: gofmt, vet, golangci-lint + depguard (door 2), build"]
    C --> J4["Vulnerabilidades Go: govulncheck (door 1)"]
    C --> J5[Testes Go: go test with Testcontainers (exists)]
    C --> J6[Migrations: compose postgres, make migrate / migrate-down (exists)]
    C --> J7["Front-end: check, lint (door 8), test, build"]
    C --> J8["Imagem: docker build (door 4)"]
    PR --> J9["Título do PR: scripts/check-pr-title.sh (door 7)"]
    J1 & J2 & J3 & J4 & J5 & J6 & J7 & J8 & J9 --> P["branch protection on main (door 3)"]
    TAG[push tag v*] --> R["release.yml: every job via workflow_call, then notes = tag body + git-cliff (door 6)"]
    R --> GR["GitHub Release (door 6)"]
    W["weekly schedule (door 1)"] --> J4
```

The image (door 4) carries three executables; under the Compose profile `app` (door 5) a
`migrate` service (door 5, `cmd/migrate` new) brings the DEV PostgreSQL to the latest schema and
exits, then `api` and `worker` start from the same image against the Compose network.

## Impact

| Front | What changes |
| --- | --- |
| process | merging to `main` is only by pull request with the required checks green; `CLAUDE.md` loses the "until the GitHub remote exists, merge locally" clause (ADR-0019 consequence) |
| process | tags carry the Release's opening sentence in the annotation body, and the release workflow creates the Release; `CLAUDE.md`'s tag and release rules change to say so (decided by the user) |
| CI runs | a new push or title edit on a pull request cancels the run it supersedes (`concurrency` in `ci.yml`, added during the build at the user's request) |
| repository settings | `main` protected, merge commits only, branches deleted after merge - a change on GitHub, applied with the user's go-ahead |
| `openapi.yaml` | `POST /client_errors` declares `security: []` (public by design, ADR-0015), so the linter's `security-defined` rule holds; generated code regenerated if it changes |
| `web/` | gains ESLint (`npm run lint`); one regex in `errors.test.ts` written `/\\n {4}\\S/` instead of four literal spaces (`no-regex-spaces`), same match |
| `api/` | gains `cmd/migrate` and `.golangci.yml`; lint findings in existing code fixed without behaviour changes: `attribute.Value.Emit` (deprecated) replaced by `String` in `redact.go` and two tests, the unused test helper `without` removed from `config_test.go`; `go.mod` requires the go1.27.3 toolchain (door 12) |
| `compose.yaml` | gains the profile `app` (`migrate`, `api`, `worker`); the default `docker compose up` is unchanged |
| `readme.md` | documents the profile `app` and the CI checks |
| domain | nothing |
| stored data | nothing to migrate |

## Relations

`None - no stored-data shape change`

## Surface

`None - nothing consumed outside; the `migrate` executable (door 5) and the CI job names (door 1) are walked in Observable and Landing`

## Landing

| One-way door | Literal shape | Alternative rejected |
| --- | --- | --- |
| 1. Required check names and path filtering | one workflow `.github/workflows/ci.yml` on `pull_request` to `main` and `workflow_call`; a `changes` job with `dorny/paths-filter` pinned by tag; every job always exists and is skipped by `if:` when its paths did not change; job names, which branch protection binds to: `Contrato`, `Código gerado`, `Go`, `Vulnerabilidades Go`, `Testes Go`, `Migrations`, `Front-end`, `Imagem`, `Título do PR`; `.github/workflows/**` is in every filter | workflow-level `paths:` - a required check whose workflow never starts stays "expected" forever and blocks the merge |
| 2. Layer rule | `api/.golangci.yml` (golangci-lint v2.15.0): `depguard` with `domain` allowing only the standard library, `app` denying `.../internal/adapters` and anything outside `$gostd` and `.../internal/{app,domain}`, linters `govet`, `staticcheck`, `errcheck`, `ineffassign`, `unused`, `depguard` | a hand-written import test - `depguard` is what ADR-0021 names |
| 3. Branch protection (only the repository half is applied - see AC 11) | on `main`: required status checks `Código gerado`, `Go`, `Vulnerabilidades Go`, `Testes Go`, `Migrations`, `Front-end`, `Imagem`, `Título do PR` (ADR-0019 lists six; `Imagem` per ADR-0020 and `Título do PR` per the backlog's "Pronto quando"), `strict: false`, no force push, no deletion, admins included; repository: merge commit only (squash and rebase off), delete branch on merge | requiring `Contrato` - skipped whenever `openapi.yaml` is untouched, so it adds nothing a required skipped job does not; `strict: true` - one developer, every merge would need a rebase |
| 4. Image (build stage superseded by door 12: `golang:1.27.3-trixie`) | `api/Dockerfile`, context `api/`: build stage `golang:1.27.2-trixie` builds `api`, `worker`, `migrate` with `CGO_ENABLED=0`; final stage `debian:trixie-slim` with `ca-certificates` and `curl`, binaries in `/usr/local/bin`, user `10001`, `CMD ["api"]`; the executable is chosen by the command | `distroless` - no shell or `curl` for the Compose health checks, and the Poppler of ADR-0009 comes as a Debian package |
| 5. Migrations in the image | `cmd/migrate` with `up` and `down`, goose as a library over the embedded `migrations.FS`, `DATABASE_URL` from the environment; profile `app` runs it as a one-shot service that `api` and `worker` wait for with `condition: service_completed_successfully` (decided by the user) | applying migrations from the host only - production would have no way to migrate from the image |
| 6. Release | `.github/workflows/release.yml` on push of a tag `v*`: runs `ci.yml` through `workflow_call` with every path flag forced on, then `gh release create <tag> --verify-tag --title <tag> --notes-file <notes>`; notes = the tag annotation's body, a blank line, then `git-cliff --latest` with `cliff.toml` grouping by type under the pt-BR headings already in use (`Funcionalidades`, `Correções`, `Build`, `Testes`, `Documentação`, `Estilo`, `Refatoração`, `CI`, `Tarefas`) | notes edited by hand after the workflow - every release would keep a manual step (decided by the user) |
| 7. PR title rule | `scripts/check-pr-title.sh`, reading the title from `PR_TITLE` (never interpolated into the shell); regex `^(feat|fix|refactor|docs|test|style|perf|build|ci|chore|revert)(\([a-z0-9-]+\))?!?: [^ ].*$` | `amannn/action-semantic-pull-request` - a third-party action with a token, and not runnable locally |
| 8. Front-end lint | ESLint 10 flat config `web/eslint.config.js` with `@eslint/js` recommended, `typescript-eslint` recommended and `eslint-plugin-svelte` recommended; `npm run lint` = `eslint .` | adding Prettier now - formatting is a separate decision, and ADR-0019 asks only for lint |
| 9. Contract linter | `npx @redocly/cli@2.71.0 lint openapi.yaml` with `redocly.yaml` extending `recommended`, `info-license` off (the product is not licensed) | Spectral - needs a ruleset written from scratch for the same result |
| 10. Profile `app` | services `migrate`, `api`, `worker` from the image built by Compose (`build: api`), `profiles: [app]`, env from `.env` with `DATABASE_URL` and `S3_ENDPOINT` pointing at `postgres` and `seaweedfs`, addresses `0.0.0.0:<port>`, ports on `127.0.0.1` as in DEV (8080, 8081, 8082), health checks `curl -fsS http://127.0.0.1:<health>/readyz` | a second `.env` file - two places to keep in sync |

| 11. Fail-safe path filter (added during the build) | every filtered job's `if:` is `!cancelled() && (needs.changes.result != 'success' \|\| needs.changes.outputs.<x> == 'true')`: when the filter job fails, every job runs | plain `needs.changes.outputs.<x> == 'true'` - a failing filter would skip every job, and skipped required checks count as passed |
| 12. Minimum Go toolchain (added during the build) | `toolchain go1.27.3` in `api/go.mod`; the image builds on `golang:1.27.3-trixie` | staying on go1.27.2 - `govulncheck` reports GO-2026-6809 (`crypto/x509`) reachable from the code, fixed in 1.27.3 |
| 13. Lint exclusions (added during the build) | `.golangci.yml`: the `std-error-handling` exclusion preset, and `errcheck` ignoring `(*telemetry.Telemetry).Shutdown`; `max-same-issues: 0` | fixing every deferred `Close` and `Shutdown` - noise at call sites where the error has nowhere to go |
| 14. Notes for every accepted type (added after the first verification) | `cliff.toml` also maps `perf` to `Desempenho` and `revert` to `Reversões` | leaving them unmapped - the title rule (door 7) accepts both, and git-cliff would drop their commits from the notes |
- Nothing else in this change is hard to reverse

## Criteria

### S1: A pull request is checked (P1)

Every PR to `main` runs the ADR-0019 jobs that its paths call for, and the merge waits for them.

**Acceptance Criteria**

1. WHEN a pull request to `main` changes `api/` THEN the CI SHALL run `Go`, `Vulnerabilidades Go`, `Testes Go`, `Migrations`, `Código gerado`, `Imagem` and `Título do PR`, and SHALL skip `Contrato` and `Front-end`
2. WHEN a pull request to `main` changes only `docs/` THEN the CI SHALL run `Título do PR` and skip every other job, and the pull request SHALL be mergeable
3. IF a file under `api/internal/domain/` imports a package under `api/internal/adapters/` THEN the `Go` job SHALL fail naming `depguard`
4. IF the pull request title does not match door 7 THEN `Título do PR` SHALL fail; WHEN it matches THEN it SHALL pass
5. IF `openapi.yaml` is not valid OpenAPI 3.0 THEN `Contrato` SHALL fail
6. IF the generated code differs from what `openapi.yaml` generates THEN `Código gerado` SHALL fail
7. The `Go` job SHALL fail on a `gofmt` difference, a `go vet` finding, a `golangci-lint` finding, or a build failure of `api`, `worker` or `migrate`
8. WHEN `Migrations` runs THEN it SHALL apply every migration on an empty PostgreSQL from `compose.yaml` and undo the last, failing if either step fails
9. The `Front-end` job SHALL run `npm run check`, `npm run lint`, `npm test` and `npm run build`, failing if any fails
10. WHEN the weekly schedule fires THEN `Vulnerabilidades Go` SHALL run on `main`
11. WHILE branch protection is on, the system SHALL refuse a direct push to `main` and a merge whose required checks did not pass - not buildable: a private repository on the GitHub Free plan has no branch protection (`403`); the user accepted the gap and only the merge settings are applied (see `checks.md` Handoff, round 3)

**Independent test:** open a draft PR that imports `adapters` from `domain` with a bad title, and watch `Go` and `Título do PR` go red.

### S2: The image runs the application (P1)

One image runs `api`, `worker` and `migrate`; the profile `app` proves it before any deploy.

**Acceptance Criteria**

12. WHEN `docker build api` runs THEN the system SHALL produce an image whose `/usr/local/bin` holds `api`, `worker` and `migrate`, running as a non-root user
13. WHEN `docker compose --profile app up -d --wait` runs on a fresh DEV volume THEN `migrate` SHALL exit `0` having applied every migration, and `api` and `worker` SHALL become healthy with `/readyz` answering `200`
14. IF `migrate` fails THEN `api` and `worker` SHALL not start
15. WHEN `migrate down` runs THEN the system SHALL undo only the last migration and exit `0`; IF the database is unreachable THEN `migrate` SHALL exit `1`
16. WHEN a pull request changes `api/` THEN `Imagem` SHALL build the image without pushing it

**Independent test:** `docker compose --profile app up -d --wait` and `curl` both `/readyz`.

### S3: A tag publishes its Release (P1)

Pushing an annotated `v*` tag runs every job and, green, creates the Release.

**Acceptance Criteria**

17. WHEN a tag `v*` is pushed THEN the release workflow SHALL run every CI job on the tagged commit with no path filtering - every job except `Título do PR`, which has no pull request title to read on a tag (precision added after the second verification)
18. WHEN every job passes THEN the workflow SHALL create the GitHub Release for that tag, titled with the tag, whose notes open with the tag annotation's body followed by the commits since the previous tag grouped by type under door 6's headings
19. IF any job fails THEN the workflow SHALL not create the Release

**Independent test:** run the notes script on a scratch clone with two annotated tags and read the notes.

### S4: The rules are written down (P2)

`CLAUDE.md` says what the repository now enforces.

**Acceptance Criteria**

20. The `CLAUDE.md` Git rule SHALL state merges into `main` are by pull request only, without the local-merge clause
21. The `CLAUDE.md` tag rule SHALL put the Release's opening sentence in the tag annotation body, and the release rule SHALL say the workflow creates the Release

**Independent test:** read `CLAUDE.md`.

## Out of scope

| Excluded | Why |
| --- | --- |
| Publishing the image to a registry, deploy | decided with the hosting (item 0025, ADR-0019/0020) |
| Poppler in the image | waits for the extraction ADR of spike 0010 |
| `sqlc` in `Código gerado` | no query exists yet; arrives with item 0006 (item 0004) |
| Running `tests/dev/` shell proofs in CI | not in ADR-0019's job list; several need a browser or restart the stack |
| The RNF-18 isolation test | no route takes an id yet; `Testes Go` will run it once it exists |
| A second worker service in the profile `app` | the worker has no queue settings yet (item 0011); one `worker` proves the image |
| Prettier | not asked by ADR-0019 |

## Assumptions

| Assumption | Chosen default | Rationale | Confirmed? |
| --- | --- | --- | --- |
| Tool and action versions | actions pinned by major tag (`actions/checkout@v7`, `actions/setup-go@v7`, `actions/setup-node@v7`, `dorny/paths-filter@v4`, `golangci/golangci-lint-action@v9`, `docker/setup-buildx-action@v4`, `docker/build-push-action@v7`, `orhun/git-cliff-action@v4`); golangci-lint v2.15.0, Redocly CLI 2.71.0, ESLint 10 | the latest at planning time; major tags are GitHub's documented pinning | n |
| Push to `main` also runs CI | no - `main` only changes through merged PRs, already checked | a second run proves the same commit | n |
| Go and Node versions in CI | `go-version-file: api/go.mod`, `node-version-file: web/.nvmrc` | one source for the version, as in DEV | n |
| Live proofs on GitHub | a throwaway draft PR per negative case (bad import, bad title), closed and its branch deleted afterwards, each run only with the user's go-ahead | the "Pronto quando" asks for a failing PR, which only GitHub can show | n |
| `make migrate` | keeps calling the goose CLI (item 0004, door 2); `cmd/migrate` serves the image | changing an approved door of the previous item is not this item's call | n |

**Open questions:**

| # | Kind | Question | Until answered |
| --- | --- | --- | --- |
| 1 | blocks go-live | the release workflow only proves itself on the next real tag (v0.6.0, this item's release) | AC 17-19 are proven locally (notes script, `actionlint`) and confirmed live at the v0.6.0 tag |

## Observable

| Surface | Decision | Landing |
| --- | --- | --- |
| command `migrate` | output format and verbosity | goose's log, one line per version - AC 15 |
| command `migrate` | flags and defaults | `up` and `down` only, no flags; `DATABASE_URL` required - AC 15 |
| command `migrate` | exit codes | AC 15 |
| command `migrate` | what it prints when it fails halfway | goose stops at the failing version and prints its error; earlier versions stay (item 0004, AC 17) - AC 14 |
| CI jobs | output when failing | each job's log names the failing command (`depguard`, the stale file, the title rule) - AC 3, AC 4, AC 6 |
| CI jobs | who may trigger | pull requests to `main`, tags `v*`, the weekly schedule - AC 1, AC 10, AC 17 |
| release notes | structure and what the reader does next | AC 18 |
| document `readme.md`, `CLAUDE.md` | structure | Impact; AC 20, AC 21 |
| screen, API route | any | n/a - no screen and no route in this item |

## Sources

- `docs/backlog/0005-fundacao-ci-e-imagem.md` - scope and "Pronto quando"
- ADR-0019, ADR-0020, ADR-0021 - jobs, image and profile, layer rule
