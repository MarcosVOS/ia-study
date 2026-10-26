# Claude in pull requests checks

Profile: standard

## Intent

Today a pull request to `main` gets only deterministic checks (`ci.yml`); nobody reviews the
change itself before the merge, because the project has one developer, and nothing answers a
question asked in a pull request. When this ships, every non-draft pull request to `main` gets a
review from Claude with the official `code-review` plugin, posted as comments, and a comment
mentioning `@claude` in a pull request, a review, a review comment or an issue makes Claude act
on that request - "@claude revise este PR de novo" asks for a new review.

Decided by the user: the two workflows `/install-github-app` creates, as pasted by the user
(`claude-code-review.yml` and `claude.yml`), with `actions/checkout` at `v7` like the other
workflows; authentication by the subscription token (`CLAUDE_CODE_OAUTH_TOKEN`, a repository
secret the user creates; its value never enters the repository or this session). A first
version ran the repository's `the-judge` skill through a `gh` shim; the user replaced it with
the official plugin, and nothing of it remains.

Both post through the Claude GitHub App (OIDC, `id-token: write`), so the app must be installed
on the repository. Neither workflow is a required check nor part of the release.

6 checks · 0 open

## Checks

**C1** - `actionlint` reports nothing on `.github/workflows/`, including `claude-code-review.yml` and `claude.yml`
Proof: `tests/ci/ci_test.sh workflows_lint`

**C2** - `claude-code-review.yml` runs on `pull_request` types `opened`, `ready_for_review`, `reopened`, skips drafts, times out at 30 minutes, has permissions `contents`, `pull-requests`, `issues` read and `id-token` write, and runs `anthropics/claude-code-action@v1` with the `CLAUDE_CODE_OAUTH_TOKEN` secret, the plugin `code-review@claude-code-plugins` from `https://github.com/anthropics/claude-code.git`, the prompt `/code-review:code-review --comment <repo>/pull/<number>` and only the inline-comment tool
Proof: `tests/ci/ci_test.sh claude_workflows`

**C3** - `claude.yml` runs on `issue_comment`, `pull_request_review_comment`, `pull_request_review` and `issues`, only when `@claude` is in the comment, review or issue body or the issue title, with the review permissions plus `actions: read`, and the `CLAUDE_CODE_OAUTH_TOKEN` secret; `ci.yml` and `release.yml` call neither Claude workflow
Proof: `tests/ci/ci_test.sh claude_workflows`

**C4** - `readme.md` explains both workflows, that the review is not a required check, the `@claude` mention, and the setup: the Claude app at `https://github.com/apps/claude` and the `CLAUDE_CODE_OAUTH_TOKEN` secret from `claude setup-token`
Proof: `tests/ci/ci_test.sh readme_claude`

**C5** - After the merge, with the app installed and the secret set, a non-draft pull request to `main` gets a comment or review by `claude[bot]`
Proof: `tests/ci/live_test.sh claude_review_posted <pr>`

**C6** - A comment `@claude resuma em uma frase o que este PR muda.` on a pull request gets an answer comment by `claude[bot]`
Proof: `tests/ci/live_test.sh claude_mention_answers <pr>`

## Coverage

| Set (size) | Member -> proof | Unproven |
| --- | --- | --- |
| review triggers (3) | C2, table-driven over all 3: opened, ready_for_review, reopened | - |
| mention events (4) | C3, table-driven over all 4: issue_comment, pull_request_review_comment, pull_request_review, issues | - |
| mention places (5) | C3, table-driven over all 5: comment body twice, review body, issue body, issue title | - |
| live outcomes (2) | automatic review C5 · mention answered C6 | - |

- C5 and C6 are the only claims about GitHub's behaviour, proven live after the user installs the app and creates the secret

## Test policy

| Code | Required proofs | Coverage expectation |
| --- | --- | --- |
| Workflow shape (both files, copied from the official setup) | one local proof of each file **and** one live proof each | each trigger, permission and input; one review posted and one mention answered |

## Swept

- validation: n/a - the inputs are the pull request, the comment and the repository, set by GitHub
- failure modes: C2 (30-minute timeout on the review); a failing Claude job fails only itself, it is not required
- idempotency: n/a - one review per trigger and one answer per mention, by design
- authorization: C2, C3 (read permissions plus `id-token`; posting goes through the Claude app); the action itself answers only users with write access to the repository
- concurrency: n/a - each event is its own run; two mentions are two answers
- data lifecycle: n/a - nothing stored
- dependency failure: n/a - neither workflow is a required check or part of the release (C3)
- state transitions: n/a - no state machine; one job per event
- observability: n/a - the job log is GitHub's; the comments are the output

## Handoff

- 5 files (two workflows, `ci_test.sh`, `live_test.sh`, `readme.md`), ~15 KB - one builder
- **Settled mid-build:** a first version ran `the-judge` through a `gh` shim, and before it a patch to the skill; the user asked to keep the skill unchanged and then chose the official workflows, so both earlier versions were dropped before anything was pushed
