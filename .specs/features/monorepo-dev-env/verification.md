# 0001 Monorepo and DEV environment verification

**Verdict**: PASS
**Profile**: standard
**Diff range**: main..426a93f (main = 409779a)
**Round**: 1 - full
**Verifier**: independent fresh sub-agent (author != verifier; no inherited build context)

All proofs were run by the Verifier at `426a93f`. Ports 8080, 8081, 8082 and 5173 were free
(`lsof` exit 1) before every shell proof that starts processes, and again after
`readme_clean_clone`. Shell proofs ran sequentially; each exit code was read directly.

## Binding sources

Step 1 is owed only under `ui`; recorded here because the sources were opened anyway.

| Source | Opened | Contradiction | Uncovered |
| --- | --- | --- | --- |
| `docs/backlog/0001-fundacao-monorepo-e-ambiente-dev.md` (Entrega, Pronto quando) | yes - read in full | none | - |
| `docs/adr/0015-observability.md` (Health checks: internal port, `/readyz` 503) | yes - read in full | none | - |
| `docs/adr/0020-containers.md` (Compose deps, PG 18 fixed, volumes, Testcontainers same versions) | yes - read in full | none | - |
| `docs/adr/0022-seaweedfs-dev-storage.md` (bucket from env, no init container, aws-sdk-go-v2 path-style, checksums when required) | yes - read in full; code at `api/internal/adapters/out/s3/s3.go:21-23` | none | - |

## Checks

| Check | Claim | Proof run | Evidence | Result |
| --- | --- | --- | --- | --- |
| C1 | `compose up -d --wait` exits 0, 3 services healthy | `tests/dev/dev_env_test.sh compose_up_healthy` exit 0 | `tests/dev/dev_env_test.sh:72` - `docker compose up -d --wait ... OR fail`; `:76` - `[ "$h" = healthy ]` for postgres, seaweedfs, mailpit | PASS |
| C2 | every image tagged, not `latest`, postgres `18.x` | `dev_env_test.sh compose_images_pinned` exit 0 | `tests/dev/dev_env_test.sh:87` - `[[ "${img##*:}" != latest ]]`; `:89` - `grep -Eq '^postgres:18\.[0-9]+'` | PASS |
| C3 | every published port on `127.0.0.1` | `dev_env_test.sh compose_ports_loopback` exit 0 | `tests/dev/dev_env_test.sh:98` - `[ "$ip" = 127.0.0.1 ]` over `.services[].ports[]?.host_ip // "MISSING"` | PASS |
| C4 | table and object survive `down` (no `-v`) + `up` | `dev_env_test.sh compose_data_survives_restart` exit 0 | `tests/dev/dev_env_test.sh:112` - `to_regclass('persist_check') IS NOT NULL ... grep -q t`; `:113` - object body `= kept` | PASS |
| C5 | signed PUT on `S3_BUCKET` answers 200 | `dev_env_test.sh compose_bucket_signed_put` exit 0 | `tests/dev/dev_env_test.sh:123` - `[ "$code" = 200 ]` | PASS |
| C6 | unsigned PUT and GET refused 403 | `dev_env_test.sh compose_bucket_unsigned_refused` exit 0 | `tests/dev/dev_env_test.sh:132` - unsigned PUT `= 403`; `:135` - unsigned GET `= 403` | PASS |
| C7 | `/healthz` 200 `{"status":"ok"}` | `go -C api test ... -run '^(TestHealthz or ...)$' -v -count=1` exit 0, `--- PASS: TestHealthz` | `api/internal/adapters/in/health/health_test.go:38` - `code != http.StatusOK OR b.Status != "ok" OR b.Checks != nil` | PASS |
| C8 | `/readyz` 200, status ok, both checks ok | same batch, `--- PASS: TestReadyzAllOK` | `health_test.go:45` - `code != http.StatusOK OR b.Status != "ok" OR b.Checks["postgres"] != "ok" OR b.Checks["storage"] != "ok"` | PASS |
| C9 | postgres fails: 503, unavailable, postgres down, storage ok | same batch, `--- PASS: TestReadyzPostgresDown` | `health_test.go:52-53` - `code != http.StatusServiceUnavailable OR b.Status != "unavailable" OR b.Checks["postgres"] != "down" OR b.Checks["storage"] != "ok"` | PASS |
| C10 | storage fails: 503, unavailable, storage down, postgres ok | same batch, `--- PASS: TestReadyzStorageDown` | `health_test.go:60-61` - `... b.Checks["storage"] != "down" OR b.Checks["postgres"] != "ok"` | PASS |
| C11 | hanging checker: 503, check down, < 3 s | same batch, `--- PASS: TestReadyzBoundedWhenCheckerHangs (2.00s)` | `health_test.go:70` - `elapsed >= 3*time.Second`; `:73` - `code != http.StatusServiceUnavailable OR b.Checks["postgres"] != "down"` | PASS |
| C12 | pg checker succeeds on real PG 18, fails where nothing listens | same batch, `--- PASS: TestPingReal`, `--- PASS: TestPingUnreachable` | `api/internal/adapters/out/postgres/postgres_test.go:34` - `pool.Ping(ctx); err != nil -> Fatalf`; `:47` - `pool.Ping(ctx); err == nil -> Fatal` (image from `compose.yaml` via `testsupport.ComposeImage`, `:16`) | PASS |
| C13 | storage checker succeeds on real SeaweedFS; fails on missing bucket and dead endpoint | same batch, `--- PASS: TestHeadBucketReal`, `TestHeadBucketMissing`, `TestHeadBucketUnreachable` | `api/internal/adapters/out/s3/s3_test.go:57` - `check(...bucket); err != nil -> Fatalf`; `:64` - `"no-such-bucket"; err == nil -> Fatal`; `:70` - `"http://127.0.0.1:1"; err == nil -> Fatal` | PASS |
| C14 | config fails naming each of 8 api / 7 worker vars, missing or empty | same batch, `--- PASS: TestLoadRequiresEachVariable` | `api/internal/config/config_test.go:47` - `err == nil -> Errorf "want an error"` for `""` and `"   "`; `:51` - `!strings.Contains(err.Error(), v)`; `:57` - `len(apiVars) != 8 OR len(workerVars) != 7` | PASS |
| C15 | public handler 404 for `/healthz`, `/readyz` | same batch, `--- PASS: TestPublicHandlerHasNoHealthRoutes` | `api/internal/adapters/in/http/http_test.go:14` - `rec.Code != nethttp.StatusNotFound` | PASS |
| C16 | running api/worker: `/healthz` 200, `/readyz` 200 both ok | `dev_env_test.sh exec_health_ok` exit 0 | `tests/dev/dev_env_test.sh:148` - `wait_code .../readyz 200`; `:149` - body `= '{"status":"ok"}'`; `:150-151` - `readyz_check $p postgres ok` / `storage ok` | PASS |
| C17 | postgres stopped -> 503 postgres down; seaweedfs stopped -> 503 storage down | `dev_env_test.sh exec_readyz_dependency_down` exit 0 | `tests/dev/dev_env_test.sh:164-165` - `wait_code ... 503`, `readyz_check $p postgres down`; `:170-171` - `503`, `readyz_check $p storage down` | PASS |
| C18 | postgres paused -> api `/readyz` 503 in < 3 s | `dev_env_test.sh exec_readyz_bounded_when_paused` exit 0 | `tests/dev/dev_env_test.sh:190` - `[ "$code" = 503 ]`; `:191` - `awk ... exit !(s < 3)` | PASS |
| C19 | started without postgres: keeps running, healthz 200, readyz 503, then 200 within 10 s | `dev_env_test.sh exec_starts_without_postgres` exit 0 | `tests/dev/dev_env_test.sh:202-203` - healthz `200`, readyz `503`; `:206` - readyz `200` within `10`; `:207` - `kill -0 "$p" OR fail "a process exited"` | PASS |
| C20 | `DATABASE_URL` unset -> non-zero exit, prints name | `dev_env_test.sh exec_missing_variable_exits` exit 0 | `tests/dev/dev_env_test.sh:219` - `[ "$code" -ne 0 ]`; `:220` - `grep -q DATABASE_URL` | PASS |
| C21 | running api: `/healthz`, `/readyz` on `API_HTTP_ADDR` -> 404 | `dev_env_test.sh exec_public_has_no_health` exit 0 | `tests/dev/dev_env_test.sh:232` - `[ "$code" = 404 ]` for both paths | PASS |
| C22 | Vite `GET /` 200 with SvelteKit mount | `dev_env_test.sh web_dev_serves_index` exit 0 (Node v24.22.1) | `tests/dev/dev_env_test.sh:241` - `wait_code http://localhost:5173/ 200`; `:252` - `grep -q '<html'`; `:253` - `grep -q 'kit.start(app, element)'` | PASS |
| C23 | `/api/does-not-exist` via 5173 == api's own 404 status and body | `dev_env_test.sh web_proxy_forwards_api` exit 0 | `tests/dev/dev_env_test.sh:266` - `[ "${direct##* }" = 404 ]`; `:267` - `[ "$proxied" = "$direct" ]` | PASS |
| C24 | `npm run build` exits 0, `build/index.html`, no server bundle | `dev_env_test.sh web_build_static` exit 0 | `tests/dev/dev_env_test.sh:273` - build `OR fail`; `:274` - `-f web/build/index.html`; `:275` - no `server`, `handler.js`, `index.js` | PASS |
| C25 | door 1 layout, `web/.nvmrc` = 24, `go build ./...` | `dev_env_test.sh repo_layout` exit 0 | `tests/dev/dev_env_test.sh:282` - `grep -qx 'module github.com/MarcosVOS/ia-study/api'`; `:283` - `grep -qx 'go 1.27'`; `:287` - each dir exists and tracked; `:289` - `.nvmrc = 24`; `:290` - `go build ./...` | PASS |
| C26 | `.env` ignored, `.env.example` tracked, defined set == read set | `dev_env_test.sh repo_env_example_matches` exit 0 | `tests/dev/dev_env_test.sh:294` - `git check-ignore -q .env`; `:295` - `git ls-files --error-unmatch .env.example`; `:303` - `[ "$defined" = "$read" ]` | PASS |
| C27 | readme section names versions, cp, compose, api/worker/web commands | `dev_env_test.sh readme_section_present` exit 0 | `tests/dev/dev_env_test.sh:310` - section non-empty; `:312-314` - `grep -qF` for `Docker`, `Go 1.27`, `Node.js 24`, `cp .env.example .env`, `docker compose up -d --wait`, `./cmd/api`, `./cmd/worker`, `npm run dev` | PASS |
| C28 | fresh clone following readme -> api/worker readyz 200, Vite 200; to-do checked | `dev_env_test.sh readme_clean_clone` exit 0; `dev_env_test.sh todo_item_checked` exit 0 | `tests/dev/dev_env_test.sh:338-340` - `wait_code` api readyz `200`, worker readyz `200`, `http://localhost:5173/` `200`; `:351` - `grep -qE '^- \[x\] \*\*Como rodar localmente\*\*' docs/to-do.md` | PASS |

(In the evidence cells, `OR` stands for the Go operator `||` and ` or ` for a shell `||`, rewritten so the table parses.)

In the evidence cells, `OR` stands for the Go `||` operator and ` or ` for a shell `||` or a
regex alternation, rewritten so the table parses.

Every named Go test appeared individually as `--- PASS` in one `go test` invocation over the five
packages (12/12). Every shell test name resolves to a `test_<name>` function in
`tests/dev/dev_env_test.sh` (the runner exits 2 on an unknown name, `:357-360`), and every proof
targets code added in this diff.

## Coverage

| Set (size) | Recomputed from | Member -> proof | Unproven |
| --- | --- | --- | --- |
| `GET /healthz` statuses (1) | plan Surface; `health.go:22-24` | 200 C7, C16 | - |
| `GET /readyz` statuses (2) | plan Surface; `health.go:27-33` | 200 C8, C16 · 503 C9, C10, C11, C17, C18, C19 | - |
| `GET /readyz` checks (2) | plan Surface; `cmd/api/main.go:42-45`, `cmd/worker/main.go:40-43` | `postgres` C9, C12, C17 · `storage` C10, C13, C17 | - |
| `/readyz` body values (3: `ok`, `down`, `unavailable`) | plan Surface; `health.go:27,30,45-47` | `ok` C8 · `down` C9, C10, C11 · `unavailable` C9, C10 | - |
| check outcome per dependency (3) | plan Assumptions (2 s bound, HeadBucket); `health.go:14,38-65` | reachable C12, C13 · refused/missing C12, C13 · no answer C11 (checker-agnostic bound), C18 (real paused postgres) | - |
| required variables of `api` (8) | plan door 2; `config.go:37-41,70-78` | C14 table over all 8 (`config_test.go:8-11`) | - |
| required variables of `worker` (7) | plan door 2; `config.go:49-53,70-78` | C14 table over all 7 (`config_test.go:13-16`) | - |
| startup config: health handler mounted (2 assemblies) | `cmd/api/main.go:40-46`; `cmd/worker/main.go:40-43` (read directly) | `cmd/api` C16, C21 · `cmd/worker` C16, C17, C19 | - |
| Compose services (3) | `compose.yaml:5,21,45` | `postgres` C1, C2, C4 · `seaweedfs` C1, C2, C4, C5, C6 · `mailpit` C1, C2 | - |
| bucket access (2) | AC 5, AC 6 | signed C5 · unsigned C6 | - |
| Landing doors (7) | plan Landing | 1 C25 · 2 C14, C20, C26 · 3 C1, C2, C3, C4 · 4 C22 (SSR off - fault 5), C24, C25 · 5 C15, C16, C21 · 6 C12, C13 (path-style - fault 4) · 7 C12, C13 | - |
| `.env.example` vs readers (2 directions) | `.env.example`; `config.go`; `compose.yaml`; `web/vite.config.ts:28` | both directions C26 (`dev_env_test.sh:303` set equality) | - |
| `readme.md` start commands (4: deps, api, worker, web) | `readme.md:20-53` | C27 presence · C28 executed in a fresh clone | - |

Sweep for unrowed sets: plan Surface (2 routes, statuses and body values) - rowed above; Landing
(7 doors) - rowed; Observable table (command exit codes AC 1, AC 13; npm AC 15/17) - covered by
C1, C14/C20, C22/C24; backlog "Pronto quando" (4 bullets) - C1, C16/C17, C22, C26. No member found
without a proof.

Notes (not unproven members):
- Door 4 sub-items `engines: node >=24` (`web/package.json:27-29`) and a committed
  `web/package-lock.json` (tracked, confirmed by `git ls-files`) have no assertion in any proof;
  presence verified by the Verifier only. The door's behaviour (adapter-static, SSR off, fallback,
  Node 24 pin) is proven.
- Precision gap in the checks: C13 says the storage checker fails "when the endpoint does not
  answer", but `s3_test.go:69-72` points at `127.0.0.1:1` (connection refused), not a silent
  endpoint. The "no answer" member is still proven, generically by C11 and against a real
  dependency by C18 (postgres only).

## Test policy rows

| Row | Files it classifies | Required proof | Expectation met |
| --- | --- | --- | --- |
| Decides, reached across a boundary | `api/internal/adapters/in/health/health.go`; `api/internal/config/config.go` | health: own layer C7-C11 · executable C16-C19, C21. config: own layer C14 (8+7 vars x {empty, blank}) · executable C20 | yes |
| Talks to a real dependency | `api/internal/adapters/out/postgres/postgres.go`; `api/internal/adapters/out/s3/s3.go` | postgres: C12 (success, refused). s3: C13 (success, missing bucket, refused), all against Testcontainers with the Compose image tags | yes |
| Decides, no I/O | none beyond the rows above (`api/internal/testsupport/compose.go` is test-only) | - | yes |
| Wiring in `cmd/` that decides nothing | `api/cmd/api/main.go`; `api/cmd/worker/main.go` | none of its own; executable proofs C16-C21 (fault 3 confirms C21 catches mis-wiring) | yes |

## Swept rows

No `Swept` row resolves to "existing"; every row names checks of this feature (all PASS above) or
`n/a` (idempotency, concurrency), which is approved policy. Nothing to re-read in pre-existing code.

## Faults injected

Isolated in a scratch `git worktree` at `HEAD`; baseline `git status --porcelain` of the real tree
was empty and matched again after the worktree was removed.

| Mutation | Location | Killed |
| --- | --- | --- |
| `/readyz` failure status `http.StatusServiceUnavailable` -> `http.StatusOK` | `api/internal/adapters/in/health/health.go:30` | yes - `TestReadyzPostgresDown`, `TestReadyzStorageDown` FAIL ("got 200") |
| dropped `strings.TrimSpace` so blank values pass as set | `api/internal/config/config.go:63` | yes - `TestLoadRequiresEachVariable` FAIL (15 "want an error") |
| public server mounted the health handler instead of `httpin.NewPublicHandler()` | `api/cmd/api/main.go:41` | yes - `exec_public_has_no_health` exit 1 ("GET /healthz on API_HTTP_ADDR answered 200, want 404") |
| `UsePathStyle: true` -> `false` | `api/internal/adapters/out/s3/s3.go:21` | yes - `TestHeadBucketReal` FAIL (HeadBucket 405) |
| `export const ssr = false` -> `true` | `web/src/routes/+layout.ts:1` | yes - `web_dev_serves_index` exit 1 ("/ does not mount the SvelteKit app"); unmutated control run in the same worktree exit 0. (`web_build_static` survives this mutant, as expected: AC 17 does not decide SSR.) |

## Gate

`go -C api test <5 packages> -run '^(12 names)$' -v -count=1` - 12 passed, 0 failed;
`tests/dev/dev_env_test.sh <name>` x 20 run sequentially - 20 passed, 0 failed.
