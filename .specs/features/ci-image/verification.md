# 0005 CI and image verification

**Verdict**: FAIL. The report is incomplete: C4, C14 and C23 stay pending until after the merge. The other 24 checks are proven, but Landing door 12's image pin has no proof
**Profile**: standard
**Diff range**: 43a6b0d..2e596ab (43a6b0d = `main`, the feature base; fix diff c35ff38..2e596ab)
**Round**: 2 - scoped
**Verifier**: independent sub-agent (author != verifier)

Scope. Round 1 (at `c35ff38`) was FAIL on C6 and C21 with the coverage rows for title types, the
`all` outputs, `strict: false` and door 6's forced-on flags unproven. The fix diff `c35ff38..2e596ab`
(`d77a5c7`, `2e596ab`) touches `cliff.toml`, `tests/ci/ci_test.sh`, `tests/ci/live_test.sh`,
`plan.md` (door 4 note, door 14) and `checks.md` (C2, C7, C14, C21, C22 and C26 reworded; Coverage
rows for title cases, release triggers, notes headings and Landing doors). This round re-judges every
non-PASS verdict, every row the fix touched, and re-runs every proof at `2e596ab`. Rows on untouched
files keep their round-1 evidence, marked `carried from c35ff38` (their line numbers are unchanged:
`ci.yml`, `release.yml`, `compose.yaml`, `api/Dockerfile`, `api/cmd/migrate/*`, `CLAUDE.md`,
`readme.md`, `tests/dev/dev_env_test.sh` are not in the fix diff). Citations into `ci_test.sh` and
`live_test.sh` are refreshed for every check, because lines moved.

Proofs, all run by this Verifier at `2e596ab`, one at a time from the repository root after
`source ~/.nvm/nvm.sh && nvm use 24` (verified at 2e596ab):

- `tests/ci/ci_test.sh <test>` for all 23 tests the script lists (`app_profile_migrate_fails`,
  `app_profile_up`, `ci_concurrency`, `ci_job_commands`, `ci_job_names`, `ci_path_filters`,
  `claude_md_rules`, `contract_lint`, `contract_public_security`, `default_profile_unchanged`,
  `depguard_layers`, `frontend_job_steps`, `go_job_passes`, `image_contents`, `image_job_no_push`,
  `migrations_job_steps`, `pr_title_rule`, `readme_app_profile`, `release_notes`,
  `release_workflow_shape`, `web_lint`, `weekly_vulncheck`, `workflows_lint`). All 23 exited 0 and
  printed `PASS: <name>`.
- `tests/dev/dev_env_test.sh` `generated_code_up_to_date`, `compose_up_healthy`,
  `repo_env_example_matches`: all PASS.
- `go -C api test ./cmd/migrate -run '^TestMigrateUpDown$|^TestMigrateUnreachable$|^TestMigrateUsage$' -v -count=1`:
  `--- PASS` for the three tests and the four `TestMigrateUsage` subtests, `ok`.
- `go -C api vet ./... && go -C api test ./... -count=1`: 12 packages `ok`, 3 without test files, no `FAIL`.
  `npm --prefix web test`: 3 files, 6 tests passed.
- Live, as the owner approved:
  - `tests/ci/live_test.sh feature_pr_checks_green`: PASS. PR #6 head `2e596ab`, run 40345034803, all
    nine jobs `success`.
  - `LIVE_BASE=origin/feature/ci-image tests/ci/live_test.sh domain_import_fails`, first run (PR #11,
    run 40347807371): `Go` was `fail` as asserted, but `gh api .../actions/jobs/121659404790/logs` hung
    for about 26 minutes on the redirect to the Azure blob and then died with
    `read tcp ...->20.209.178.193:443: read: operation timed out`. The test printed
    `FAIL: the failed Go job log does not name depguard` and exited 1. The same call, made by hand
    minutes later, returned the 31 788-byte log at once, with `* depguard: 1` and
    `zz_layer.go:3:8: import '.../adapters/out/postgres' is not allowed from list 'domain'`.
    The proof was re-run once; see C6.
  - `LIVE_BASE=origin/feature/ci-image tests/ci/live_test.sh bad_title_fails`: PASS (PR #12, `Título do PR` `FAILURE`).
  - Afterwards: see "Throwaway cleanup" below.
- Not run, by instruction: `docs_only_pr_skips` (C4), `main_protected` (C14) and
  `release_created_by_workflow` (C23). They need the merge, the branch protection and the v0.6.0 tag.
  Their scripts were re-read at `2e596ab`.

Steps 1 (binding sources, `ui` only) and 5 (user walkthrough) do not apply to this `standard`
backend and infrastructure feature.

## Checks

| Check | Claim | Proof run | Evidence | Result |
| --- | --- | --- | --- | --- |
| C1 | actionlint 1.7.12 clean; `ci.yml` on `pull_request` to `main` + `workflow_call`; nine job names exact | `workflows_lint` PASS; `ci_job_names` PASS (verified at 2e596ab) | `tests/ci/ci_test.sh:39` - `docker run ... rhysd/actionlint:1.7.12 -no-color -oneline \|\| fail`; `:43` - `sorted(w['on'].keys()) = ["pull_request", "workflow_call"]`; `:44` - `branches = ["main"]`; `:46-47` - each of the 9 names counted `= 1`; code `.github/workflows/ci.yml:8-11` (carried from c35ff38) | PASS |
| C2 | filtered jobs' `if:` use their output; every filter has `.github/workflows/**`; per-job path sets (now incl. `redocly.yaml`, `scripts/check-generated.sh`); `Título do PR` unfiltered | `ci_path_filters` PASS (verified at 2e596ab) | `tests/ci/ci_test.sh:62-64` - filter `= sort(paths + '.github/workflows/**')` exact; `:66` contract `openapi.yaml redocly.yaml`; `:67` generated `... scripts/check-generated.sh`; `:68-72` the other five; `:77` - `if` contains `needs.changes.outputs.$2 == 'true'`; `:88` - `'needs' in` title job `= false`; code `ci.yml:45-74`. Round 1's precision note is closed: the claim now names the code's exact sets | PASS |
| C3 | on PR #6 all nine jobs ran and passed | `live_test.sh feature_pr_checks_green` PASS, head `2e596ab`, run 40345034803 (verified at 2e596ab) | `tests/ci/live_test.sh:88` - `wait_checks` (no pending, >1 check); `:89-90` - `bucket == pass` for each of `JOBS` (`:17`) | PASS |
| C4 | docs-only draft PR: `Título do PR` success, eight others skipped, nothing failing or pending | not run - post-merge | script re-read at 2e596ab, unchanged: `tests/ci/live_test.sh:95` throwaway PR changing `docs/to-do.md` (`:79`); `:98` `Título do PR = pass`; `:99-101` the other 8 `= skipping`; `:103` `fail` or `pending` count `= 0` | PENDING (post-merge) |
| C5 | golangci-lint v2.15.0: `domain` -> `adapters/out/postgres` fails naming `depguard`; `app` -> adapters fails; unchanged tree exits 0 | `depguard_layers` PASS (verified at 2e596ab) | `tests/ci/ci_test.sh:97` - unchanged tree `\|\| fail`; `:108` domain probe; `:110` app probe; `:112-113` exit 0 -> fail; `:115` `grep -q 'depguard'`; config `api/.golangci.yml:23-37` (carried from c35ff38) | PASS |
| C6 | draft PR with that import fails `Go` and its log contains `depguard` | `LIVE_BASE=origin/feature/ci-image live_test.sh domain_import_fails`: run 1 exit 1 (log download timed out, PR #11); run 2 aborted (`git push` over ssh stalled 47 min, killed by this Verifier, nothing reached the remote); run 3 **PASS** (PR #13, run 40372709208, job 121747468398 `FAILURE`) (verified at 2e596ab) | `tests/ci/live_test.sh:109` - `wait_check "$PR" Go`; `:110` - `bucket Go = fail` (held on run 1: job 121659404790 `failure`); `:111-112` - job id from the check's `link`; `:114-115` - `gh api .../actions/jobs/$job/logs \| grep -q depguard`. Round 1's race is gone: the job log is fetched by job id, not via `gh run view --log-failed`. But `gh api` has no timeout, and on run 1 the blob download stalled ~26 min and failed. Run 1's red was a TCP read timeout on the log download, not the assertion: the same request by hand returned the log with `* depguard: 1`. Robustness note: neither `gh api` (`:114`) nor `throwaway_pr`'s `git push` (`:73`) is bounded by a timeout, so a stalled connection holds the proof until the network gives up | PASS |
| C7 | title rule accepts `feat: x`, `fix(api): x`, `feat!: x` and all other 9 types; rejects 6; reads `PR_TITLE`; no execution of `$(touch ...)` | `pr_title_rule` PASS (verified at 2e596ab) | `tests/ci/ci_test.sh:121-122` - 12 valid titles incl. `refactor docs test style perf build chore ci revert`, each `\|\| fail`; `:124-125` - 6 invalid accepted -> fail; `:129-131` - `[ ! -e "$marker" ]`; code `scripts/check-pr-title.sh:6-7`. Fault F5 (`chore` dropped) killed | PASS |
| C8 | draft PR titled `Update stuff` fails `Título do PR` | `LIVE_BASE=origin/feature/ci-image live_test.sh bad_title_fails` PASS, PR #12 (verified at 2e596ab) | `tests/ci/live_test.sh:119` - title `Update stuff`; `:121-122` - `bucket 'Título do PR' = fail`; PR #12 rollup `Título do PR FAILURE` | PASS |
| C9 | contract lint 0 on `openapi.yaml`; non-zero without `openapi: 3.0.3` and with a missing schema | `contract_lint` PASS (verified at 2e596ab) | `tests/ci/ci_test.sh:137` - Contrato step `= ["npx --yes @redocly/cli@2.71.0 lint openapi.yaml"]`; `:139` tree `\|\| fail`; `:143-144` no-version passes -> fail; `:145-147` missing-ref changed and passes -> fail; `redocly.yaml:2-5` (carried from c35ff38) | PASS |
| C10 | job commands as listed, each exits 0 on the tree | `ci_job_commands` PASS; `go_job_passes` PASS (verified at 2e596ab) | `tests/ci/ci_test.sh:161` `"make check-generated"`; `:164-165` `gofmt -l api` + `exit 1`; `:166` vet; `:167` build of the 3 executables; `:168` golangci `["v2.15.0"]`; `:170` `go -C api test ./... -count=1`; `:171` `govulncheck@v1.9.0 ./...`; `:175-179` gofmt empty, vet, golangci, build, govulncheck each `\|\| fail`. `make check-generated` and `go test` exit 0 come from C26's proofs | PASS |
| C11 | `Migrations` starts only `postgres`, `make migrate`, then `make migrate-down` | `migrations_job_steps` PASS (verified at 2e596ab) | `tests/ci/ci_test.sh:183` - steps `= ["", "", "cp .env.example .env", "docker compose up -d --wait postgres", "make migrate", "make migrate-down"]`; code `ci.yml:166-169` (carried from c35ff38) | PASS |
| C12 | `Front-end` runs `npm ci`, check, lint, test, build; lint 0 on the tree, non-zero with an unused variable | `frontend_job_steps` PASS; `web_lint` PASS (verified at 2e596ab) | `tests/ci/ci_test.sh:190` `working-directory = "web"`; `:191` steps `= ["cp ../.env.example ../.env","npm ci","npm run check","npm run lint","npm test","npm run build"]`; `:196` tree `\|\| fail`; `:199-201` probe passes -> fail, names `no-unused-vars` | PASS |
| C13 | weekly `schedule` runs only `Vulnerabilidades Go` on the default branch | `weekly_vulncheck` PASS (verified at 2e596ab) | `tests/ci/ci_test.sh:205` triggers `= ["schedule"]`; `:206` weekly cron regex; `:207` jobs `= ["Vulnerabilidades Go"]`; `:208` govulncheck; `.github/workflows/weekly.yml:5-6` (carried from c35ff38). "Default branch" rests on GitHub's `schedule` semantics (precision note carried from c35ff38) | PASS |
| C14 | `main` protection: 8 required checks, not `strict`, admins enforced, no force push, no deletion; merge commit only, delete on merge | not run - post-merge | script re-read at 2e596ab: `tests/ci/live_test.sh:129-131` - contexts sorted `=` the 8 `REQUIRED` (`:18`); `:132` - `.required_status_checks.strict = false` (new; round 1's gap closed in the script); `:133` `enforce_admins.enabled = true`; `:134` `allow_force_pushes.enabled = false`; `:135` `allow_deletions.enabled = false`; `:136` `[merge, squash, rebase, delete] = [true,false,false,true]` | PENDING (post-merge) |
| C15 | image: executable `api`, `worker`, `migrate` in `/usr/local/bin`, `id -u` 10001, `curl` | `image_contents` PASS (verified at 2e596ab) | `tests/ci/ci_test.sh:221` `docker build ... \|\| fail`; `:223` `test -x /usr/local/bin/$b \|\| echo missing`; `:224` missing -> fail; `:225` `= 10001`; `:226` `/curl$`; `api/Dockerfile:9,16,17` (carried from c35ff38) | PASS |
| C16 | fresh DB: profile `app` up exit 0; migrate exit 0, version = files; api, worker healthy; both `/readyz` 200 | `app_profile_up` PASS (verified at 2e596ab) | `tests/ci/ci_test.sh:234` empties `public`; `:236` `up -d --build --wait \|\| fail`; `:237` migrate `ExitCode = 0`; `:241` `version = files`; `:244` `healthy`; `:246-247` `200` on 8081, 8082 | PASS |
| C17 | migrate forced to fail -> api and worker never started | `app_profile_migrate_fails` PASS (verified at 2e596ab) | `tests/ci/ci_test.sh:255-260` override `DATABASE_URL` for `migrate` only; `:263` `ExitCode != 0`; `:267` absent or `StartedAt = 0001-01-01T00:00:00Z`; `compose.yaml:106-108` `service_completed_successfully` (carried from c35ff38) | PASS |
| C18 | `up` 0, `down` undoes the last 0, unreachable 1, no or unknown argument 2 with usage | Go `-run` batch: 3 `--- PASS`, 4 subtests (verified at 2e596ab) | `api/cmd/migrate/main_test.go:41` `code != 0`; `:44` `v != latest`; `:47`; `:50` `v != latest-1`; `:58` `code != 1`; `:77` `code != 2`; `:80` usage text (carried from c35ff38, file untouched) | PASS |
| C19 | `Imagem` uses `docker/build-push-action`, `context: api`, `push: false` | `image_job_no_push` PASS (verified at 2e596ab) | `tests/ci/ci_test.sh:275` - `{context, push} = {"context":"api","push":false}`; `ci.yml:202-205` | PASS |
| C20 | default `docker compose up` still only `postgres`, `seaweedfs`, `mailpit` | `default_profile_unchanged` PASS (verified at 2e596ab) | `tests/ci/ci_test.sh:279` - `config --services \| sort = 'mailpit postgres seaweedfs '` | PASS |
| C21 | `release.yml` on `v*`; calls `ci.yml` with `all: true`; called side skips the filter and turns all 7 outputs true; release `needs` CI; `gh release create --verify-tag` | `release_workflow_shape` PASS (verified at 2e596ab) | `tests/ci/ci_test.sh:286` `on = {"push": {"tags": ["v*"]}}`; `:287` `jobs.ci = {"uses": "./.github/workflows/ci.yml", "with": {"all": true}}`; `:288` `needs = "ci"`; `:289` `gh release create .*--verify-tag`; `:292` `inputs.all.type = "boolean"`; `:293` filter step `if = ["${{ !inputs.all }}"]`; `:296-297` each of the 7 outputs `= "${{ inputs.all \|\| steps.filter.outputs.<x> == 'true' }}"` exactly. Code `ci.yml:13-16`, `:32-38`, `:42`. Faults F1 (`inputs.all \|\|` dropped from `web`) and F2 (filter `if` removed) killed. Round 1's gap is closed | PASS |
| C22 | notes: tag body first; 11 types under 11 headings incl. `Desempenho`, `Reversões`; scope bold; no merge commit | `release_notes` PASS (verified at 2e596ab) | `tests/ci/ci_test.sh:312` - one commit per 11 types incl. `perf: k1`, `revert: l1`; `:321` line 1 `= 'Frase de teste.'`; `:322` no `Merge`; `:323` nothing before the previous tag; `:327` `- \*\*api:\*\* a1`; `:328-338` one `under <heading>` per heading, `:337` `Desempenho`, `:338` `Reversões`; code `cliff.toml:23-34`. Faults F3 (perf parser removed) and F4 (revert regrouped) killed | PASS |
| C23 | v0.6.0 tag push creates the Release through the workflow, notes open with the tag body | not run - post-merge | script re-read at 2e596ab, unchanged: `tests/ci/live_test.sh:142` `gh release view`; `:143-144` `author.login` is `github-actions` or `github-actions[bot]`; `:146-147` first body line `=` first tag-body line | PENDING (post-merge) |
| C24 | `CLAUDE.md`: merges by pull request only; no "Until the GitHub remote exists" | `claude_md_rules` PASS (verified at 2e596ab) | `tests/ci/ci_test.sh:344` `grep -q 'Until the GitHub remote exists' && fail`; `:345` `only through a pull request`; `CLAUDE.md:6` (carried from c35ff38) | PASS |
| C25 | tag rule has the second `-m`; release rule says the workflow creates the Release | `claude_md_rules` PASS (verified at 2e596ab) | `tests/ci/ci_test.sh:346` `-m "Release X.Y.Z" -m "<opening sentence>"`; `:347` `.github/workflows/release.yml`; `:348` `creates the GitHub Release`; `CLAUDE.md:8-9` (carried from c35ff38) | PASS |
| C26 | `security: []` on `POST /client_errors`; generated code in sync; Go suite and front-end tests pass | `contract_public_security` PASS; `generated_code_up_to_date` PASS; `go vet` + `go test ./... -count=1` 12 ok; `npm --prefix web test` 6/6 (verified at 2e596ab) | `tests/ci/ci_test.sh:151` - `paths['/client_errors']['post']['security']` printed `= '[]'`; `:155-156` - copy without the line must fail Redocly; `:157` - log names `security-defined`; `openapi.yaml:14`; `tests/dev/dev_env_test.sh:449` `scripts/check-generated.sh \|\| fail` (carried from c35ff38). Fault F6 (line removed) killed. Round 1's precision note is closed | PASS |
| C27 | readme documents `--profile app`; earlier DEV proofs pass | `readme_app_profile` PASS; `compose_up_healthy` PASS; `repo_env_example_matches` PASS (verified at 2e596ab) | `tests/ci/ci_test.sh:352` `grep -qF 'docker compose --profile app up -d --build --wait' readme.md`; `readme.md:90`; `tests/dev/dev_env_test.sh:72,76` `healthy`; `:301-302` (carried from c35ff38) | PASS |

## Coverage

Rows the fix touched are recomputed (verified at 2e596ab); the others are carried from c35ff38 with
refreshed citations.

| Set (size) | Recomputed from | Member -> proof | Unproven |
| --- | --- | --- | --- |
| CI jobs (9 named + `Caminhos`) - carried from c35ff38 | `ci.yml` job `name:` keys `:29,77,89,108,130,143,156,172,195,210` | each of the 9: C1 (`ci_test.sh:46-47`), C3 live | - |
| path filters (7) - carried from c35ff38 | `ci.yml:45-74` | C2 exact sets (`ci_test.sh:66-72`) | - |
| filtered `if:` conditions (8) incl. door 11 - carried from c35ff38 | `ci.yml:79,91,110,132,145,158,174,197` | C2 `ci_test.sh:77-87`; round-1 F1 killed | - |
| `workflow_call` `all` -> filter skip + outputs (1 + 7) - verified at 2e596ab | `ci.yml:13-16`, `:32-38`, `:42` | input type C21 `ci_test.sh:292`; filter skip C21 `:293` (F2 killed); `contract generated go vuln migrations web image` C21 `:296-297`, exact string per output (F1 killed) | - |
| `Go` job failure causes (4) - carried from c35ff38 | `ci.yml:118-127` | C10 `ci_test.sh:164-168`, `:175-178`; golangci failing C5 | - |
| layer rules (2) | `api/.golangci.yml:23-37` | domain C5 (`ci_test.sh:108,115`), C6 live (see C6); app C5 `:110` | - |
| title cases (19) - verified at 2e596ab | door 7 regex `scripts/check-pr-title.sh:6`: 11 types, scope `[a-z0-9-]`, `!`, `: [^ ]` | all 11 types accepted C7 `ci_test.sh:121` (`feat fix ci revert refactor docs test style perf build chore`, F5 killed); scope `fix(api)` / `feat(API)`; `!` `feat!`; separator `feat:x`, `feat: `; bad type `feature`, `Feat`; empty; injection `:129-131` | - |
| required checks (8) | plan door 3 | C14 table-driven over 8 (`live_test.sh:18`, `:129-131`) | pending until C14 runs post-merge |
| branch protection settings (6) - verified at 2e596ab | plan door 3 | `strict: false` C14 `live_test.sh:132` (new); admins `:133`; force push `:134`; deletion `:135`; merge modes and delete on merge `:136` | pending until C14 runs post-merge (all now asserted by the script) |
| `migrate` outcomes (5) - carried from c35ff38 | `api/cmd/migrate/main.go:26-36` | C18 `main_test.go:41,47,58,77`; blocks the app C17 | - |
| profile `app` services (3) - carried from c35ff38 | `compose.yaml:80,96,117` | `migrate` C16 `ci_test.sh:237`, C17 `:263`; `api`, `worker` C16 `:244,246-247` | - |
| release triggers and outcomes (3) - verified at 2e596ab | `release.yml:6-8`, `:15-22`, `ci.yml:32-42`, AC 17-19 | tag trigger C21 `ci_test.sh:286`; tag runs the 8 filtered jobs C21 `:287` (caller) + `:292-297` (called side); green creates C21 `:288-289` + C23 (pending); red does not (`needs: ci`) C21 `:288` | C23 pending post-merge. Precision note: AC 17 says "every CI job", but `Título do PR` is skipped on a tag by `ci.yml:211` (`github.event_name == 'pull_request'`), and no check names that. It fails safe: without it the job would fail on an empty title and block the Release |
| notes headings (11) - verified at 2e596ab | `cliff.toml:24-34` (11 groups) + `:23` (merge skip) | C22 `ci_test.sh:327-338`, one per heading; merge skip `:322`; F3, F4 killed | - |
| startup config: image executables (3) - carried from c35ff38 | `api/Dockerfile:9,16` | C15 `ci_test.sh:223`; C16 runs `api`, `worker` | - |
| Landing doors (14) - verified at 2e596ab | `plan.md:78-94` Landing table, each door's literal shape | 1 C1, C2 · 2 C5 · 3 C14 (pending) · 4 C15 · 5 C16-C18 · 6 C21, C22, C23 (pending) · 7 C7 · 8 C12 · 9 C9 · 10 C16 · 11 C2 (`ci_test.sh:78`) · 12 `toolchain go1.27.3` (`api/go.mod:5`): `go_job_passes` `ci_test.sh:179`. The local Go is go1.27.2 with `GOTOOLCHAIN=auto`, so govulncheck runs on 1.27.3 only because of that line · 13 exclusions: unchanged-tree lint exit 0 `ci_test.sh:97,177` · 14 C22 `:337-338` | door 12's second member, the image build stage `golang:1.27.3-trixie` (`api/Dockerfile:4`): no proof reads it, and `image_contents` (`ci_test.sh:221`) builds on any Go version that compiles. Door 13's `max-same-issues: 0` changes only the output and has no assertion (minor). Doors 3 and 6 are pending post-merge |

## Test policy rows

| Row | Files it classifies | Required proof | Expectation met |
| --- | --- | --- | --- |
| Decides, runs on GitHub (path filters, required checks, release trigger) - verified at 2e596ab | `ci.yml`, `release.yml`, branch protection | local proof of each file (C1, C2, C21) and a live proof (C3, C4, C6, C8, C14, C23) | yes for the files this round can prove: C1, C2, C21 locally; C3, C6 (run 3), C8 live. C4, C14, C23 pending post-merge. The release trigger's local proof now covers the called side (F1, F2 killed) |
| Decides, local scripts (title rule, notes) - verified at 2e596ab | `scripts/check-pr-title.sh`, `scripts/release-notes.sh`, `cliff.toml` | one shell proof each, one case per rule row, every heading | yes. C7 covers all 11 types, scope, `!`, separator, injection. C22 covers all 11 headings |
| Executable (`cmd/migrate`) - carried from c35ff38 | `api/cmd/migrate/main.go` | Go test on Testcontainers PostgreSQL, each subcommand and exit code | yes - C18 re-run green at 2e596ab |
| Wiring (Dockerfile, Compose profile) - carried from c35ff38 | `api/Dockerfile`, `compose.yaml` | one shell proof running it, each executable and service | yes - C15, C16, C17 re-run green at 2e596ab |

## Faults injected

Verified at 2e596ab. Isolation: `git worktree add --detach <scratchpad>/wt2 HEAD`, faults applied with
`sed` and each reverted with `git checkout -- .` (scratch porcelain empty after each). Each fault ran
the worktree's own `tests/ci/ci_test.sh`. The real tree's `git status --porcelain` was empty before and
is still empty after. `git worktree remove --force` and `git worktree prune` ran, and `git worktree list`
shows only the main tree. Six faults, one over the cap of five. The sixth targets
`contract_public_security`, a proof new in this fix that had never been made to fail.

| Mutation | Location | Killed |
| --- | --- | --- |
| F1: `inputs.all \|\|` removed from the `web` output | `.github/workflows/ci.yml:37` | yes - `release_workflow_shape`: `output web does not become true when all is true` |
| F2: the filter step's `if: ${{ !inputs.all }}` removed | `.github/workflows/ci.yml:42` | yes - `release_workflow_shape`: `the path filter is not skipped when all is true` |
| F3: `^perf` parser removed | `cliff.toml:33` | yes - `release_notes`: `'- k1 ...' is not under '### Desempenho'` |
| F4: `^revert` grouped under `Tarefas` instead of `Reversões` | `cliff.toml:34` | yes - `release_notes`: `'- l1 ...' is not under '### Reversões'` |
| F5: `chore` dropped from the title regex | `scripts/check-pr-title.sh:6` | yes - `pr_title_rule`: `valid title rejected: 'chore: x'` |
| F6: `security: []` removed from `POST /client_errors` | `openapi.yaml:14` | yes - `contract_public_security`: `POST /client_errors does not declare security: []` |

## Throwaway cleanup

Verified at 2e596ab, after the last live run. `git ls-remote --heads origin 'throwaway/*'` printed
nothing. `gh pr list --state open` printed `[]`. Throwaway PRs #11, #12 and #13 are CLOSED. No local
`throwaway/*` branch remains, and `git worktree list` shows only the main tree. The run-2 branch never
reached the remote.

**PR #6 is no longer open.** It was MERGED at 2026-10-26T17:56:39Z (merge commit `13a9e58` on `main`),
while this round was still running and before this report was written. This Verifier did not merge it.
The remote `feature/ci-image` branch still exists at `2e596ab`. That matters to C14's "delete branch on
merge" once `main_protected` runs. C3 was proven at 12:16 local time, while PR #6 was still open at
`2e596ab`.

## Other observations (not counted as checks)

- `wait_check` and `wait_checks` depend on `gh pr checks` updating. On this run GitHub reported
  `Testes Go` and `Migrations` of PR #6 as pending for about 15 minutes after the run had completed.
  The proofs still finished within their 30-minute bounds.
- `plan.md:83` door 4 now says its build stage is superseded by door 12, which closes round 1's
  stale-literal note.
- Carried from c35ff38: ADR-0020's "os dois workers" against the plan's single `worker` is a
  recorded scope decision.

## Gate

Local proofs: 23 `ci_test.sh` + 3 `dev_env_test.sh` + 3 Go tests (4 subtests) + `go test ./...` (12 packages ok) + vitest 6/6, 0 failed.
Live: C3 PASS, C8 PASS, C6 PASS on run 3 (run 1 failed on a network read timeout, run 2 was aborted on a stalled push). 3 pending post-merge (C4, C14, C23).
Faults: 6 injected, 6 killed.
`python3 .claude/skills/tlc-spec-lean/scripts/validate_verification.py ci-image`: exit 1, one error, `verdict is FAIL - route the ranked gaps back as fixes, then re-verify`. The report is consistent: the gate refuses because the verdict is FAIL.

Why FAIL apart from the three pending rows: Landing door 12's image build stage `golang:1.27.3-trixie`
(`api/Dockerfile:4`) is a member of an approved door that no proof asserts, and door 13's
`max-same-issues: 0` is also unasserted (minor). Every check other than C4, C14 and C23 is PASS with
located evidence.
