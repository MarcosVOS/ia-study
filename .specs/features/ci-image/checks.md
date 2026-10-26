# 0005 CI and image checks

Profile: standard
Plan: `.specs/features/ci-image/plan.md`

27 checks in 4 slices · 10 one-way doors · 1 open, of which 0 block

Proof conventions: local proofs in `tests/ci/ci_test.sh <test>`, run sequentially from the
repository root; they need Docker (golangci-lint, actionlint, the image and the Compose profile
run from pinned images) and Node.js 24 (`source ~/.nvm/nvm.sh && nvm use 24`). Go proofs from the
repository root. Live proofs in `tests/ci/live_test.sh <test>` act on GitHub - push a throwaway
branch, open a draft pull request, wait for its checks, close it and delete the branch - and run
only after the feature branch is pushed and with the user's go-ahead for each.

## Checks

### S1 - A pull request is checked · ~12 files · ~45 KB · ~12k

**C1** - `actionlint` 1.7.12 reports nothing on `.github/workflows/`; `ci.yml` triggers on `pull_request` to `main` and on `workflow_call`, and defines jobs named exactly `Contrato`, `Código gerado`, `Go`, `Vulnerabilidades Go`, `Testes Go`, `Migrations`, `Front-end`, `Imagem` and `Título do PR` (Landing door 1)
Proof: `tests/ci/ci_test.sh workflows_lint`
Proof: `tests/ci/ci_test.sh ci_job_names`

**C2** - In `ci.yml`, each path-filtered job's `if:` uses its `changes` output, and each filter includes `.github/workflows/**`: `Contrato` ← `openapi.yaml`, `redocly.yaml`; `Código gerado` ← `openapi.yaml`, `api/`, `web/`, `scripts/check-generated.sh`; `Go` and `Testes Go` ← `api/`, `openapi.yaml`, `compose.yaml`; `Vulnerabilidades Go` ← `api/`; `Migrations` ← `api/migrations/`, `compose.yaml`, `Makefile`; `Front-end` ← `web/`, `openapi.yaml`; `Imagem` ← `api/`; `Título do PR` has no filter (AC 1, AC 2)
Proof: `tests/ci/ci_test.sh ci_path_filters`

**C3** - On this feature's pull request (it changes `api/`, `web/`, `openapi.yaml`, `compose.yaml` and the workflows), every one of the nine jobs ran and passed (AC 1)
Proof: `tests/ci/live_test.sh feature_pr_checks_green`

**C4** - A draft pull request changing only a file under `docs/` reports `Título do PR` as success and the eight other jobs as skipped, and GitHub reports no failing or pending required check (AC 2)
Proof: `tests/ci/live_test.sh docs_only_pr_skips`

**C5** - With a file in `api/internal/domain/` importing `api/internal/adapters/out/postgres`, golangci-lint v2.15.0 with `api/.golangci.yml` exits non-zero and its output names `depguard`; an import of `internal/adapters` from `internal/app` also fails; the unchanged tree exits `0` (AC 3)
Proof: `tests/ci/ci_test.sh depguard_layers`

**C6** - A draft pull request adding that import to `domain/` fails the `Go` job, and its log contains `depguard` (AC 3, backlog "Pronto quando")
Proof: `tests/ci/live_test.sh domain_import_fails`

**C7** - `scripts/check-pr-title.sh` exits `0` for `feat: x`, `fix(api): x`, `feat!: x` and each other type (`ci`, `revert`, `refactor`, `docs`, `test`, `style`, `perf`, `build`, `chore`), and non-zero for `Feat: x`, `feat:x`, `feature: x`, `feat(API): x`, `feat: ` and an empty title; the title is read from `PR_TITLE`, and a title holding `$(touch /tmp/pwn)` creates no file (AC 4)
Proof: `tests/ci/ci_test.sh pr_title_rule`

**C8** - A draft pull request titled `Update stuff` fails `Título do PR` (AC 4, backlog "Pronto quando")
Proof: `tests/ci/live_test.sh bad_title_fails`

**C9** - The contract lint exits `0` on `openapi.yaml`, and exits non-zero on a copy with `openapi: 3.0.3` removed and on a copy whose `/client_errors` response references a missing schema (AC 5)
Proof: `tests/ci/ci_test.sh contract_lint`

**C10** - `Código gerado` runs `make check-generated`, `Go` runs `gofmt -l` (failing on any output), `go vet ./...`, golangci-lint v2.15.0 and `go build` of `./cmd/api`, `./cmd/worker` and `./cmd/migrate`, `Testes Go` runs `go test ./...`, `Vulnerabilidades Go` runs `govulncheck ./...`, and each of these commands exits `0` on the tree (AC 6, AC 7)
Proof: `tests/ci/ci_test.sh ci_job_commands`
Proof: `tests/ci/ci_test.sh go_job_passes`

**C11** - `Migrations` starts only the `postgres` service from `compose.yaml`, runs `make migrate`, then `make migrate-down`, each step failing the job on a non-zero exit (AC 8)
Proof: `tests/ci/ci_test.sh migrations_job_steps`

**C12** - `Front-end` runs `npm ci`, `npm run check`, `npm run lint`, `npm test` and `npm run build`; `npm run lint` exits `0` on the tree and non-zero on a copy of `web/` with an unused variable added (AC 9)
Proof: `tests/ci/ci_test.sh frontend_job_steps`
Proof: `tests/ci/ci_test.sh web_lint`

**C13** - A workflow on `schedule` with a weekly cron runs only `Vulnerabilidades Go`, on the default branch (AC 10)
Proof: `tests/ci/ci_test.sh weekly_vulncheck`

**C14** - The repository allows merge commits only (squash and rebase off) and deletes branches on merge (AC 11, Landing door 3). Branch protection of `main` - the required checks, admins, no force push, no deletion - is an accepted gap: GitHub answers `403` for a private repository on the Free plan; `main_protected` stays in `live_test.sh` for when the repository is Pro or public
Proof: `tests/ci/live_test.sh repo_merge_settings`

### S2 - The image runs the application · ~6 files · ~15 KB · ~4k

**C15** - `docker build api` succeeds; in the image, `/usr/local/bin/api`, `/usr/local/bin/worker` and `/usr/local/bin/migrate` exist and are executable, `id -u` is `10001`, `curl` exists, and `api` was built with the toolchain `api/go.mod` requires (`go1.27.3`); the lint config keeps door 13's exclusions and uncapped output (AC 12, Landing doors 4, 12, 13)
Proof: `tests/ci/ci_test.sh image_contents`
Proof: `tests/ci/ci_test.sh golangci_config`

**C16** - On a fresh DEV volume, `docker compose --profile app up -d --wait` exits `0`; `migrate` exited `0` and the goose version equals the number of migration files; `api` and `worker` are `healthy` and `curl` of `127.0.0.1:8081/readyz` and `127.0.0.1:8082/readyz` answers `200` (AC 13, Landing door 10)
Proof: `tests/ci/ci_test.sh app_profile_up`

**C17** - With `migrate` forced to fail (an unreachable `DATABASE_URL` for that service only), `docker compose --profile app up -d` leaves `api` and `worker` never started (AC 14)
Proof: `tests/ci/ci_test.sh app_profile_migrate_fails`

**C18** - `migrate up` on an empty database applies every migration and exits `0`; `migrate down` undoes only the last and exits `0`; an unreachable database exits `1`; no argument or an unknown one exits `2` printing the usage (AC 15)
Proof: `go -C api test ./cmd/migrate -run '^TestMigrateUpDown$|^TestMigrateUnreachable$|^TestMigrateUsage$'`

**C19** - `Imagem` builds `api/` with `docker/build-push-action` and `push: false` (AC 16)
Proof: `tests/ci/ci_test.sh image_job_no_push`

**C20** - The default `docker compose up -d --wait` still starts only `postgres`, `seaweedfs` and `mailpit` (Impact)
Proof: `tests/ci/ci_test.sh default_profile_unchanged`

### S3 - A tag publishes its Release · ~4 files · ~8 KB · ~2k

**C21** - `release.yml` triggers on push of tags `v*`, calls `ci.yml` with `all: true` (every job runs except `Título do PR`, which has no title to read on a tag), and on the called side `ci.yml` skips the path filter and turns each of its seven outputs true when `all` is true, and its release job `needs` the CI and runs `gh release create` with `--verify-tag` (AC 17, AC 19)
Proof: `tests/ci/ci_test.sh release_workflow_shape`

**C22** - In a scratch clone with annotated tags `v9.0.0` and `v9.1.0` (body `Frase de teste.`) and between them one commit per type - `feat(api)`, `fix`, `build`, `test`, `docs`, `style`, `refactor`, `ci`, `chore`, `perf`, `revert` - and a merge commit, the notes script prints `Frase de teste.` first, then each commit under its heading (`Funcionalidades`, `Correções`, `Build`, `Testes`, `Documentação`, `Estilo`, `Refatoração`, `CI`, `Tarefas`, `Desempenho`, `Reversões`), the scope in bold, and no merge commit (AC 18)
Proof: `tests/ci/ci_test.sh release_notes`

**C23** - Pushing the v0.6.0 tag of this item creates the GitHub Release through the workflow, its notes opening with the tag body (AC 18; open question 1, confirmed at the release)
Proof: `tests/ci/live_test.sh release_created_by_workflow`

### S4 - The rules are written down · ~2 files · ~5 KB · ~1k

**C24** - `CLAUDE.md` says merges into `main` are by pull request only and no longer says "Until the GitHub remote exists" (AC 20)
Proof: `tests/ci/ci_test.sh claude_md_rules`

**C25** - `CLAUDE.md`'s tag rule shows the annotation with a second `-m` holding the opening sentence, and its release rule says the release workflow creates the Release (AC 21)
Proof: `tests/ci/ci_test.sh claude_md_rules`

### Regression

**C26** - `openapi.yaml` declares `security: []` on `POST /client_errors`, the generated code is in sync, and the Go suite and the front-end tests pass (Impact)
Proof: `tests/ci/ci_test.sh contract_public_security`
Proof: `tests/dev/dev_env_test.sh generated_code_up_to_date`
Proof: `go -C api vet ./... && go -C api test ./... -count=1`
Proof: `npm --prefix web test`

**C27** - The readme documents the profile `app` command, and the earlier DEV proofs touching Compose and the environment still pass (Impact)
Proof: `tests/ci/ci_test.sh readme_app_profile`
Proof: `tests/dev/dev_env_test.sh compose_up_healthy`
Proof: `tests/dev/dev_env_test.sh repo_env_example_matches`

## Coverage

| Set (size) | Member -> proof | Unproven |
| --- | --- | --- |
| CI jobs (9) | `Contrato` C1, C2, C9 · `Código gerado` C1, C2, C10 · `Go` C1, C2, C5, C10 · `Vulnerabilidades Go` C1, C2, C10, C13 · `Testes Go` C1, C2, C10 · `Migrations` C1, C2, C11 · `Front-end` C1, C2, C12 · `Imagem` C1, C2, C19 · `Título do PR` C1, C7 | - |
| live job outcomes (4) | all run and pass C3 · docs-only skips C4 · `Go` fails on layer C6 · title fails C8 | - |
| `Go` job failure causes (4) | gofmt C10 · vet C10 · golangci-lint C5, C10 · build C10 | - |
| layer rules (2) | `domain` -> `adapters` C5, C6 · `app` -> `adapters` C5 | - |
| title cases (19) | C7, table-driven over all 19: 12 valid (every type, a scope, `!`), 6 invalid, 1 injection | - |
| merge settings (4) | C14, table-driven over all 4: merge commit on, squash off, rebase off, delete on merge | - |
| `migrate` outcomes (5) | up C18 · down C18 · unreachable C18 · usage C18 · failing blocks the app C17 | - |
| profile `app` services (3) | `migrate` C16, C17 · `api` C16 · `worker` C16 | - |
| release triggers and outcomes (3) | tag runs every job C21 (both the caller's `all: true` and the called side's seven outputs) · green creates C21, C23 · red does not C21 | - |
| notes headings (11) | C22, table-driven over all 11: one commit per type | - |
| startup config: image executables (3) | `api` C15, C16 · `worker` C15, C16 · `migrate` C15, C16 | - |
| Landing doors (14) | 1 C1, C2 · 2 C5 · 3 C14 · 4 C15 · 5 C16, C17, C18 · 6 C21, C22, C23 · 7 C7 · 8 C12 · 9 C9 · 10 C16 · 11 C2 · 12 C10 (`go_job_passes` runs `govulncheck`), C15 (the image's Go version) · 13 C5, C10, C15 (`golangci_config`) · 14 C22 | - |

- Accepted gap, not an obligation: branch protection of `main` (8 required checks, admins, no force push, no deletion) - not buildable on the GitHub Free plan for a private repository (user decision, round 3)
- Claims about GitHub's behaviour (C3, C4, C6, C8, C14, C23) are proven on GitHub; the matching
  local proofs prove the files and commands GitHub runs
- No other check claims more than the single case its proof exercises

## Test policy

| Code | Required proofs | Coverage expectation |
| --- | --- | --- |
| Decides, runs on GitHub (path filters, required checks, release trigger) | one local proof of the workflow file **and** one live proof on GitHub | each filter and each required name; the live proofs cover a pass, a skip and both "Pronto quando" failures |
| Decides, local scripts (title rule, notes) | one shell proof | one case per row of the rule; notes per heading exercised |
| Executable (`cmd/migrate`) | Go test against PostgreSQL from Testcontainers | each subcommand and each exit code |
| Wiring (Dockerfile, Compose profile) | one shell proof running it | each executable and service |

Evidence:

- path filters: 8 filtered jobs, 1 unfiltered -> decides
- title regex: types, scope, `!`, separator -> decides, 12 cases
- `cmd/migrate`: `up`, `down`, usage, connection failure -> decides, 4 branches
- closest analogue in the repo: `tests/dev/dev_env_test.sh` (shell proofs of the DEV stack) and `api/migrations` (goose against Testcontainers)

Cost: 3 Go tests, ~22 local shell proofs, 6 live proofs.

## Swept

- validation: C7 (title), C9 (contract), C18 (`migrate` arguments)
- failure modes: C5, C6, C8, C17, C21 (red CI blocks the Release)
- idempotency: n/a - re-running a workflow re-checks the same commit; `migrate up` on an up-to-date database is item 0004's C1
- authorization: C14 - only pull requests reach `main`; the PR title reaches the script through an environment variable, C7
- concurrency: n/a - one developer; two runs of the same PR are independent jobs and GitHub keeps the latest status
- data lifecycle: n/a - nothing is stored; the image is not published
- dependency failure: C17 (`migrate` failing stops the app), C18 (unreachable database)
- state transitions: n/a - no state machine
- observability: n/a - each job's log is GitHub's; the containers keep the JSON logs of items 0001-0002

## Handoff

- S1-S4 together ≈ 30k tokens (about 20 new or changed files: 3 workflows, `cliff.toml`, `redocly.yaml`, `api/.golangci.yml`, `api/Dockerfile`, `cmd/migrate` and its test, `compose.yaml`, `scripts/check-pr-title.sh`, the notes script, `web/eslint.config.js` and `package.json`, `openapi.yaml`, `CLAUDE.md`, `readme.md`, two test scripts - ~100 KB), under the 150k budget - one builder

- **Boundary:** C1-C2, C5, C7, C9-C13, C15-C22, C24-C27 green locally at `a631434`; the live proofs C3, C6 and C8 run on PR #6 and throwaway PRs from `feature/ci-image`; C4, C14 and C23 can only run after the merge (C4 needs the workflows on `main`, C14 the protection, C23 the v0.6.0 tag)
- **Settled mid-build:** doors 11-13 added to the plan (fail-safe filter, go1.27.3 toolchain, lint exclusions), recorded after the code; `git-cliff` runs through `npx git-cliff@2.14.2` inside `scripts/release-notes.sh` instead of `orhun/git-cliff-action`, so the same script runs locally and in the workflow; the `app` probe of C5 imports `adapters/in/health`, because the postgres and s3 adapters (and their tests) import `app` and the import cycle stops the type check before `depguard`; `app_profile_up` empties the DEV database's `public` schema to prove `migrate` from empty (no domain table exists yet); `Título do PR` re-runs on `edited`, which re-runs the whole workflow - a title edit cannot skip a failing job
- **Abandoned:** an `app` probe importing `adapters/out/postgres` or `adapters/out/s3` - import cycles in test packages

After the first live run (C3, C6 and C8 green; PR #6 found the front-end job missing the root
`.env` that `vite.config.ts` reads, fixed in `4b1ebb1`), two speed-ups asked by the user: `ci.yml`
cancels a superseded run of the same pull request (`concurrency`, proven locally by
`ci_concurrency`), and C6 and C8 wait only for the check they examine (`wait_check`) instead of
every check of the throwaway pull request.

Round 2, after the first verification (FAIL; C4, C14 and C23 pending after the merge): C21 now
also proves the called side - `ci.yml` skips the filter and turns all seven outputs true on
`all: true` (a fault removing it from `go` was killed); C6's live proof reads the failed `Go`
job's own log through the API, because `gh run view --log-failed` refuses while the run's other
jobs go on (the faster `wait_check` returned before the run ended); C7 accepts every type of the
regex; C14 asserts `strict: false`; C26 proves `security: []` directly
(`contract_public_security`); `cliff.toml` gains `perf` (`Desempenho`) and `revert`
(`Reversões`), which the title rule accepts and the notes would have dropped (plan door 14), and
C22 covers them. Nothing removed or weakened.

Round 3, after the second verification (FAIL on one unproven member; the user merged PR #6 during
that round, at `13a9e58`): branch protection cannot be built - GitHub answers `403` for branch
protection on a private repository on the Free plan. The user chose to go without it: the
repository is set to merge commits only and deletes branches on merge, C14 now proves those four
settings (`repo_merge_settings`), and the protection itself (AC 11) is an accepted gap until the
repository is Pro or public. `CLAUDE.md` and the readme no longer claim `main` refuses a merge
with failing checks. Also: C15 proves the image's binaries are built with the `go.mod` toolchain
(a fault building on `golang:1.27.2-trixie` was killed) and `golangci_config` asserts door 13;
the live proofs bound `git push` and the log download to 120 s (`bounded`); C21 and AC 17 say
`Título do PR` is skipped on a tag. These land on `feature/ci-followup`, a branch from the merged
`main`. Nothing removed or weakened, apart from C14's protection half, accepted by the user.
