# 0005 CI and image verification

**Verdict**: FAIL (and incomplete: C4, C14 and C23 are pending until after the merge)
**Profile**: standard
**Diff range**: 43a6b0d..c35ff38 (43a6b0d = `main`, the feature base)
**Round**: 1 - full
**Verifier**: independent sub-agent (author != verifier)

Scope. Every check C1-C27 in `checks.md`, including the `## Handoff` decisions (doors 11-13 added to
the plan during the build, `ci_concurrency`, `wait_check`). The inputs were `plan.md`, `checks.md`,
`docs/backlog/0005-fundacao-ci-e-imagem.md`, `docs/adr/0019-github-actions-ci.md`,
`docs/adr/0020-containers.md`, `docs/adr/0021-hexagonal-architecture.md` and the diff `43a6b0d..HEAD`.

Proofs were run by this Verifier at `c35ff38`, one at a time from the repository root, after
`source ~/.nvm/nvm.sh && nvm use 24` (Node v24.22.1):

- `tests/ci/ci_test.sh` with `workflows_lint`, `ci_job_names`, `ci_concurrency`, `ci_path_filters`,
  `pr_title_rule`, `ci_job_commands`, `migrations_job_steps`, `frontend_job_steps`, `weekly_vulncheck`,
  `image_job_no_push`, `default_profile_unchanged`, `release_workflow_shape`, `claude_md_rules`,
  `readme_app_profile`, `depguard_layers`, `contract_lint`, `web_lint`, `release_notes`, `go_job_passes`,
  `image_contents`, `app_profile_up` and `app_profile_migrate_fails`. All 22 exited 0 and printed `PASS: <name>`.
- `go -C api test ./cmd/migrate -run '^TestMigrateUpDown$|^TestMigrateUnreachable$|^TestMigrateUsage$' -v -count=1`:
  `--- PASS` for all three, plus the four `TestMigrateUsage` subtests. The package reported `ok`.
- `tests/dev/dev_env_test.sh` with `generated_code_up_to_date`, `compose_up_healthy` and `repo_env_example_matches`: all PASS.
- `go -C api vet ./... && go -C api test ./... -count=1`: exit 0, 12 packages `ok`, 3 with no test files.
  `npm --prefix web test`: 3 files and 6 tests passed.
- Live, as the owner approved:
  - `tests/ci/live_test.sh feature_pr_checks_green` gave PASS. PR #6's head is `c35ff38`, and run 40343387633 is green on all nine jobs.
  - `LIVE_BASE=origin/feature/ci-image tests/ci/live_test.sh domain_import_fails` exited 1 with
    `FAIL: the failed Go log does not name depguard`. `gh run view` answered `run 40343866167 is still in progress; logs will be available when it is complete`. See C6.
  - `LIVE_BASE=origin/feature/ci-image tests/ci/live_test.sh bad_title_fails` gave PASS (PR #10).
  - Afterwards `git ls-remote --heads origin 'throwaway/*'` printed nothing. `gh pr list --state open` showed only #6. Throwaway PRs #9 and #10 are CLOSED, and no local `throwaway/*` branch or worktree remains.
- Not run, by instruction: `docs_only_pr_skips` (C4), `main_protected` (C14) and `release_created_by_workflow` (C23).
  They can only run after the merge, the branch protection and the v0.6.0 tag. Their scripts were read and are judged below.

Steps 1 (binding sources, `ui` only) and 5 (user walkthrough) do not apply to this `standard`
backend and infrastructure feature.

## Checks

| Check | Claim | Proof run | Evidence | Result |
| --- | --- | --- | --- | --- |
| C1 | actionlint 1.7.12 clean; `ci.yml` on `pull_request` to `main` + `workflow_call`; nine job names exact | `workflows_lint` PASS; `ci_job_names` PASS | `tests/ci/ci_test.sh:39` - `docker run ... rhysd/actionlint:1.7.12 -no-color -oneline \|\| fail`; `:43` - `sorted(w['on'].keys()) = ["pull_request", "workflow_call"]`; `:44` - `branches = ["main"]`; `:46-47` - each of the 9 names counted `= 1`; code `.github/workflows/ci.yml:8-11`, names at `:77,89,108,130,143,156,172,195,210` | PASS |
| C2 | each filtered job's `if:` uses its `changes` output; each filter includes `.github/workflows/**`; per-job path sets; `Título do PR` unfiltered | `ci_path_filters` PASS | `tests/ci/ci_test.sh:62-64` - filter set `= sort(paths + '.github/workflows/**')` exact; `:66-72` - the 7 filters; `:77` - `if` contains `needs.changes.outputs.$2 == 'true'`; `:78` - contains `needs.changes.result != 'success'` (door 11); `:88` - `'needs' in` title job `= false`; code `ci.yml:44-74`, `:79-197`. Precision note: the claim lists `Contrato` <- `openapi.yaml` and `Código gerado` <- `openapi.yaml, api/, web/`, but the code and the test also carry `redocly.yaml` (`ci.yml:47`) and `scripts/check-generated.sh` (`ci.yml:53`). These are harmless supersets, and the test asserts the code's set rather than the claim's text | PASS |
| C3 | on PR #6 all nine jobs ran and passed | `live_test.sh feature_pr_checks_green` PASS at head `c35ff38` (run 40343387633) | `tests/ci/live_test.sh:88` - `wait_checks` (no pending, >1 check); `:89-90` - `bucket == pass` for each of `JOBS` (`:17`, the nine names) | PASS |
| C4 | docs-only draft PR: `Título do PR` success, eight others skipped, no failing or pending check | not run - post-merge | script read: `tests/ci/live_test.sh:95` - throwaway PR changing `docs/to-do.md` (`:79`, a file on `main`); `:98` - `Título do PR` `= pass`; `:99-101` - the other 8 `= skipping`; `:103` - count of `fail` or `pending` `= 0`. The script asserts the claim. AC 2's "SHALL be mergeable" is only proxied by "no failing or pending check" (precision note) | PENDING (post-merge) |
| C5 | golangci-lint v2.15.0: `domain` importing `adapters/out/postgres` fails naming `depguard`; `app` importing adapters fails; unchanged tree exits 0 | `depguard_layers` PASS | `tests/ci/ci_test.sh:97` - unchanged tree `golangci_on ... \|\| fail`; `:108` domain probe, `:110` app probe (`adapters/in/health`, the Handoff decision); `:112-113` - exit 0 -> fail; `:115` - `grep -q 'depguard'`; config `api/.golangci.yml:23-37` | PASS |
| C6 | draft PR with that import fails `Go` and its log contains `depguard` | `LIVE_BASE=origin/feature/ci-image live_test.sh domain_import_fails` **exit 1** | `tests/ci/live_test.sh:109` - `wait_check "$PR" Go` returns as soon as `Go` finishes; `:110` - `bucket Go = fail` held (job 121645528493 `completed failure`); `:113` - `gh run view "$run" --log-failed \| grep -q depguard` failed, because `gh run view <run> --log-failed` refuses while other jobs of the run (`Imagem`) are still running. The behaviour holds: the check-run annotation reads `api/internal/domain/zz_layer.go:3 import '.../adapters/out/postgres' is not allowed from list 'domain' (depguard)`. But the proof as written at HEAD is red. The race came in with `c35ff38` (`wait_check` instead of `wait_checks`) | FAIL |
| C7 | title rule accepts 5, rejects 6, reads `PR_TITLE`, no execution of `$(touch ...)` | `pr_title_rule` PASS | `tests/ci/ci_test.sh:121-122` - 5 valid `\|\| fail`; `:124-125` - 6 invalid accepted -> fail; `:129-131` - `[ ! -e "$marker" ]`; code `scripts/check-pr-title.sh:6-7` - regex of door 7, `[[ "${PR_TITLE:-}" =~ $re ]]` | PASS |
| C8 | draft PR titled `Update stuff` fails `Título do PR` | `LIVE_BASE=origin/feature/ci-image live_test.sh bad_title_fails` PASS (PR #10) | `tests/ci/live_test.sh:117` - title `Update stuff`; `:119-120` - `bucket 'Título do PR' = fail` | PASS |
| C9 | contract lint 0 on `openapi.yaml`; non-zero without `openapi: 3.0.3` and with a missing schema ref | `contract_lint` PASS | `tests/ci/ci_test.sh:137` - Contrato step `= ["npx --yes @redocly/cli@2.71.0 lint openapi.yaml"]`; `:139` - lint on the tree `\|\| fail`; `:143-144` - no-version copy passes -> fail; `:145-147` - missing-ref copy changed (`cmp`) and passes -> fail; config `redocly.yaml:2-5` | PASS |
| C10 | job commands as listed, each exits 0 on the tree | `ci_job_commands` PASS; `go_job_passes` PASS | `tests/ci/ci_test.sh:151` - `"make check-generated"`; `:154-155` - `gofmt -l api` and `exit 1`; `:156` - `"go -C api vet ./..."`; `:157` - build of the 3 executables; `:158` - golangci `version = ["v2.15.0"]`; `:160` - `"go -C api test ./... -count=1"`; `:161` - `govulncheck@v1.9.0 ./...`; `:165-169` - gofmt empty, vet, golangci, build, govulncheck each `\|\| fail`. `make check-generated` and `go test` exiting 0 are proven by C26's proofs, not by `go_job_passes` | PASS |
| C11 | `Migrations` starts only `postgres`, `make migrate`, then `make migrate-down` | `migrations_job_steps` PASS | `tests/ci/ci_test.sh:173` - run steps `= ["", "", "cp .env.example .env", "docker compose up -d --wait postgres", "make migrate", "make migrate-down"]` exact; code `ci.yml:166-169` | PASS |
| C12 | `Front-end` runs `npm ci`, check, lint, test, build; lint 0 on the tree, non-zero with an unused variable | `frontend_job_steps` PASS; `web_lint` PASS | `tests/ci/ci_test.sh:180` - `working-directory = "web"`; `:181` - steps `= ["cp ../.env.example ../.env","npm ci","npm run check","npm run lint","npm test","npm run build"]`; `:186` - lint on the tree `\|\| fail`; `:189-191` - probe passes -> fail, log names `no-unused-vars` | PASS |
| C13 | weekly `schedule` runs only `Vulnerabilidades Go` on the default branch | `weekly_vulncheck` PASS | `tests/ci/ci_test.sh:195` - triggers `= ["schedule"]`; `:196` - cron matches `^"[0-9]+ [0-9]+ \* \* [0-6]"$`; `:197` - job names `= ["Vulnerabilidades Go"]`; `:198` - govulncheck; code `.github/workflows/weekly.yml:5-6`. "On the default branch" rests on GitHub's `schedule` semantics and has no assertion (precision note) | PASS |
| C14 | `main` protection: 8 required checks, admins enforced, no force push, no deletion; merge commit only, delete on merge | not run - post-merge | script read: `tests/ci/live_test.sh:127-129` - `required_status_checks.contexts \| sort` `=` the 8 `REQUIRED` (`:18`); `:130` `enforce_admins.enabled = true`; `:131` `allow_force_pushes.enabled = false`; `:132` `allow_deletions.enabled = false`; `:133` - `[merge, squash, rebase, delete] = [true,false,false,true]`. The script asserts the claim. It does not assert door 3's `strict: false` (coverage note) | PENDING (post-merge) |
| C15 | image has executable `api`, `worker`, `migrate` in `/usr/local/bin`, `id -u` 10001, `curl` | `image_contents` PASS | `tests/ci/ci_test.sh:211` - `docker build ... api \|\| fail`; `:213` - `test -x /usr/local/bin/$b \|\| echo missing`; `:214` - `grep -q missing && fail`; `:215` - first line `= 10001`; `:216` - `/curl$`; code `api/Dockerfile:9`, `:16`, `:17` | PASS |
| C16 | fresh DB: `--profile app up -d --wait` exit 0; migrate exit 0, version = files; api, worker healthy; both `/readyz` 200 | `app_profile_up` PASS | `tests/ci/ci_test.sh:224` - empties `public`; `:226` - `up -d --build --wait \|\| fail`; `:227` - migrate `ExitCode = 0`; `:231` - `version = files`; `:234` - `Health = healthy` for api, worker; `:236-237` - `http_code = 200` on 8081 and 8082; code `compose.yaml:80-130` | PASS |
| C17 | migrate forced to fail -> api and worker never started | `app_profile_migrate_fails` PASS | `tests/ci/ci_test.sh:245-250` - override `DATABASE_URL` to `127.0.0.1:1` for `migrate` only; `:253` - migrate `ExitCode != 0`; `:257` - api, worker absent or `StartedAt = 0001-01-01T00:00:00Z`; code `compose.yaml:106-108` - `condition: service_completed_successfully` (anchor `&app-deps`, reused by worker at `:126`) | PASS |
| C18 | `up` applies all and exits 0; `down` undoes the last and exits 0; unreachable exits 1; no or unknown argument exits 2 with usage | Go `-run` batch: 3 `--- PASS`, 4 subtests | `api/cmd/migrate/main_test.go:41` - `code != 0`; `:44` - `v != latest`; `:47` - down `code != 0`; `:50` - `v != latest-1`; `:58` - `code != 1`; `:77` - `code != 2`; `:80` - stderr contains `usage: migrate up\|down`; code `api/cmd/migrate/main.go:26-36` | PASS |
| C19 | `Imagem` uses `docker/build-push-action` with `context: api`, `push: false` | `image_job_no_push` PASS | `tests/ci/ci_test.sh:265` - `{context, push} = {"context":"api","push":false}`; code `ci.yml:202-205` | PASS |
| C20 | default `docker compose up` still only `postgres`, `seaweedfs`, `mailpit` | `default_profile_unchanged` PASS | `tests/ci/ci_test.sh:269` - `config --services \| sort = 'mailpit postgres seaweedfs '`; code `compose.yaml:83,99,120` - `profiles: [app]` | PASS |
| C21 | `release.yml` on `v*` tags, calls `ci.yml` with every path flag forced on, release job `needs` CI, `gh release create --verify-tag` | `release_workflow_shape` PASS | `tests/ci/ci_test.sh:276` - `on = {"push": {"tags": ["v*"]}}`; `:277` - `jobs.ci = {"uses": "./.github/workflows/ci.yml", "with": {"all": true}}`; `:278` - `needs = "ci"`; `:279` - `gh release create .*--verify-tag`. **Gap:** "every path flag forced on" is only asserted on the caller side. Nothing asserts that `ci.yml` honours `all` (`ci.yml:32-38`, `inputs.all \|\| ...`). Removing `inputs.all \|\|` from the `go` output survived every local proof (fault F2). On a tag push the filter step is skipped (`ci.yml:42`), so `Go` and `Testes Go` would be skipped and the Release created anyway | FAIL |
| C22 | notes: tag body first, each type under its heading, scope bold, no merge commit | `release_notes` PASS | `tests/ci/ci_test.sh:302` - line 1 `= 'Frase de teste.'`; `:303` - no `Merge`; `:304` - nothing before the previous tag; `:308-317` - `under <heading> <line>` for all 9 headings, `:308` `- \*\*api:\*\* a1 \([0-9a-f]{7}\)`; code `cliff.toml:22-33`, `scripts/release-notes.sh:9-18` | PASS |
| C23 | v0.6.0 tag push creates the Release through the workflow, notes open with the tag body | not run - post-merge (needs the tag) | script read: `tests/ci/live_test.sh:139` - `gh release view "$tag"`; `:140-141` - `author.login` is `github-actions` or `github-actions[bot]`; `:143-144` - the first line of the body `=` the first line of the tag annotation body. The script asserts the claim | PENDING (post-merge) |
| C24 | `CLAUDE.md`: merges by pull request only; no "Until the GitHub remote exists" | `claude_md_rules` PASS | `tests/ci/ci_test.sh:323` - `grep -q 'Until the GitHub remote exists' && fail`; `:324` - Git rule contains `only through a pull request`; `CLAUDE.md:6` | PASS |
| C25 | tag rule has the second `-m` with the opening sentence; release rule says the workflow creates the Release | `claude_md_rules` PASS | `tests/ci/ci_test.sh:325` - `-m "Release X.Y.Z" -m "<opening sentence>"`; `:326` - names `.github/workflows/release.yml`; `:327` - `creates the GitHub Release`; `CLAUDE.md:8-9` | PASS |
| C26 | `security: []` on `POST /client_errors`; generated code in sync; Go suite and front-end tests pass | `generated_code_up_to_date` PASS; `go vet` + `go test ./... -count=1` exit 0; `npm --prefix web test` 6/6 | `tests/dev/dev_env_test.sh:449` - `scripts/check-generated.sh \|\| fail`; `openapi.yaml:14` - `security: []`. No test greps for it, but C9's `tests/ci/ci_test.sh:139` (lint on the tree must exit 0) pins it: a scratch copy without that line fails Redocly with `security-defined` (probe run by this Verifier, exit 1, 1 error) | PASS |
| C27 | readme documents `--profile app`; earlier DEV proofs pass | `readme_app_profile` PASS; `compose_up_healthy` PASS; `repo_env_example_matches` PASS | `tests/ci/ci_test.sh:331` - `grep -qF 'docker compose --profile app up -d --build --wait' readme.md`; `readme.md:90`; `tests/dev/dev_env_test.sh:72`, `:76` - `h = healthy`; `:301-302` | PASS |

## Coverage

| Set (size) | Recomputed from | Member -> proof | Unproven |
| --- | --- | --- | --- |
| CI jobs (9 named + `Caminhos`) | `ci.yml` job `name:` keys `:29,77,89,108,130,143,156,172,195,210`; ADR-0019 job table; ADR-0020 (image job) | each of the 9: C1 (`ci_test.sh:46-47`), C3 live; `Caminhos` is the filter job and no required check binds to it | - |
| path filters (7) | `ci.yml:45-74` | contract, generated, go, vuln, migrations, web, image: C2 exact sets (`ci_test.sh:66-72`). All are supersets of ADR-0019's "Roda quando muda" | - |
| filtered `if:` conditions (8) incl. door 11 fail-safe | `ci.yml:79,91,110,132,145,158,174,197` | C2 `ci_test.sh:80-87`, both clauses; fault F1 killed | - |
| `workflow_call` `all` -> outputs (7) | `ci.yml:32-38`, `:42` | none. `release_workflow_shape` asserts only the caller's `with: {all: true}` | all 7 outputs: `inputs.all \|\|` unasserted (F2 survived) - C21 |
| `Go` job failure causes (4) | `ci.yml:118-127` | gofmt, vet, golangci, build: C10 presence (`ci_test.sh:154-158`) and exit 0 (`:165-168`); golangci failing C5, F5 | - |
| layer rules (2) | `api/.golangci.yml:23-37` | domain C5, F5 killed, C6 live (behaviour seen, proof red); app C5 | - |
| title regex members | door 7 regex, `scripts/check-pr-title.sh:6`: 11 types, scope `[a-z0-9-]`, `!`, `: [^ ]` | scope C7 (`fix(api)`, `feat(API)`); `!` C7; separator C7 (`feat:x`, `feat: `); invalid type C7 (`feature`, `Feat`); accepted types `feat`, `fix`, `ci`, `revert` C7 | accepted types `refactor`, `docs`, `test`, `style`, `perf`, `build`, `chore` have no accepting case - C7 |
| required checks (8) | plan door 3; ADR-0019 (6) + `Imagem` + `Título do PR` | C14, table-driven over all 8 (`live_test.sh:18`, `:127-129`) | all 8 pending until C14 runs post-merge |
| branch protection settings | plan door 3 | admins, force push, deletion, merge modes, delete on merge: C14 (pending) | `strict: false`: no assertion in `main_protected` - C14 |
| `migrate` outcomes (5) | `api/cmd/migrate/main.go:26-36`, `:50-57` | up 0 C18 `:41`; down 0 C18 `:47`; failure 1 C18 `:58`; usage 2 (4 branches) C18 `:77`; failure blocks the app C17 | - |
| profile `app` services (3) | `compose.yaml:80,96,117` | `migrate` C16 `:227`, C17 `:253`; `api` C16 `:234,236`; `worker` C16 `:234,237`; dependency gate C17, F4 killed | - |
| release triggers and outcomes (3) | `release.yml:6-8`, `:15-22`, ADR-0019 | tag trigger C21 `:276`; green creates C21 `:278-279` + C23 (pending); red does not (`needs: ci`) C21 `:278` | "runs every job" is not proven end to end, see the `all` row - C21 |
| notes headings (9) | `cliff.toml:24-32` | C22 `ci_test.sh:308-317`, one per heading | - |
| startup config: image executables (3) | `api/Dockerfile:9` (build), `:16` (copy) | `api`, `worker`, `migrate` C15 `:213`; `api`, `worker` run in C16 | - |
| Landing doors (13) | plan Landing table | 1 C1, C2 · 2 C5 · 3 C14 (pending) · 4 C15 · 5 C16-C18 · 6 C21, C22, C23 (pending) · 7 C7 · 8 C12 · 9 C9 · 10 C16 · 11 C2 (`ci_test.sh:78`) · 12 indirectly by `go_job_passes` govulncheck exit 0 (`ci_test.sh:169`) and the image build · 13 indirectly by the unchanged-tree lint exit 0 (`ci_test.sh:97`) | door 3 `strict: false` (C14). Door 6's forced-on flags (C21) |

## Test policy rows

| Row | Files it classifies | Required proof | Expectation met |
| --- | --- | --- | --- |
| Decides, runs on GitHub (path filters, required checks, release trigger) | `ci.yml`, `release.yml`, branch protection | local proof of each file (C1, C2, C21) and a live proof on GitHub (C3, C4, C6, C8, C14, C23) | no. C6's live proof is red at HEAD. C4, C14 and C23 are pending. The release trigger's local proof misses the `all` propagation (F2) |
| Decides, local scripts (title rule, notes) | `scripts/check-pr-title.sh`, `scripts/release-notes.sh`, `cliff.toml` | one shell proof each, one case per row of the rule, every heading | yes. C7 covers types, scope, `!`, separator and injection. C22 covers all 9 headings. Untested accepted types are recorded under Coverage |
| Executable (`cmd/migrate`) | `api/cmd/migrate/main.go` | Go test against PostgreSQL from Testcontainers, each subcommand and exit code | yes. C18 covers up, down and exits 0, 1 and 2 (`main_test.go:41-80`) |
| Wiring (Dockerfile, Compose profile) | `api/Dockerfile`, `compose.yaml` | one shell proof running it, each executable and service | yes. C15, C16 and C17 ran the image and the profile |

## Faults injected

Isolation: `git worktree add --detach <scratchpad>/wt HEAD`. Each fault was reverted with `git checkout -- .`,
then `git worktree remove --force` and `git worktree prune` ran. The real tree's `git status --porcelain` was empty before and is still empty after.

| Mutation | Location | Killed |
| --- | --- | --- |
| F1: fail-safe clause `needs.changes.result != 'success' \|\|` removed from `Go`'s `if` | `.github/workflows/ci.yml:110` | yes - `ci_path_filters`: `'Go' does not run when the filter fails` |
| F2: `inputs.all \|\|` removed from the `go` output (release would skip `Go` and `Testes Go`) | `.github/workflows/ci.yml:34` | no - `ci_path_filters`, `release_workflow_shape`, `ci_job_commands`, `workflows_lint` all PASS (survived) |
| F3: title regex loosened, `: [^ ].*$` -> `: .*$` | `scripts/check-pr-title.sh:6` | yes - `pr_title_rule`: `invalid title accepted: 'feat: '` |
| F4: `api`/`worker` `depends_on migrate` `service_completed_successfully` -> `service_started` | `compose.yaml:108` | yes - `app_profile_migrate_fails`: `api started although migrate failed` |
| F5: depguard `domain` rule removed | `api/.golangci.yml:23-29` | yes - `depguard_layers`: `golangci-lint exited 0 with domain importing adapters` |

## Other observations (not counted as checks)

- `plan.md:83` (door 4) still names `golang:1.27.2-trixie`. Door 12 (`plan.md:92`) and `api/Dockerfile:4` use `1.27.3`, so door 4's literal shape is stale.
- ADR-0020 asks for "a `api` e os dois workers" under the profile `app`. The plan scopes one `worker` (Out of scope, "worker has no queue settings yet"). This is a recorded decision, not a contradiction found by step 1, which does not run under `standard`.
- `cliff.toml:22-33` has no parser for `perf` or `revert`, although the title rule accepts both (`check-pr-title.sh:6`). Door 6 lists only 9 headings, so this is out of the checks' scope. How git-cliff renders such commits was not verified.
- While `main` has no workflows, every throwaway PR touches `.github/workflows/**` against `main`. So on PRs #9 and #10, `Contrato`, `Front-end` and `Migrations` ran instead of skipping. C4 must run after the merge, as planned.

## Gate

Local proofs: 22 `ci_test.sh` + 3 `dev_env_test.sh` + 3 Go tests (4 subtests) + `go test ./...` (12 packages ok) + vitest 6/6, 0 failed.
Live: 2 passed (C3, C8), 1 failed (C6). 3 pending post-merge (C4, C14, C23).
Faults: 5 injected, 4 killed, 1 survived (F2).
`python3 .claude/skills/tlc-spec-lean/scripts/validate_verification.py ci-image`: exit 1, one error, `verdict is FAIL - route the ranked gaps back as fixes, then re-verify`. The report is consistent: the gate refuses because the verdict is FAIL.
