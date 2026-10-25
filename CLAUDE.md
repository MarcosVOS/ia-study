## Rules

- Write code, comments, identifiers, and commit messages in English, even when the user writes in another language.
- Write product documentation in `docs/` in Brazilian Portuguese.
- Commit messages: do not add Claude as a co-author or any AI attribution trailer.
- Git workflow: Feature Branch. `main` is the only long-lived branch and must stay releasable; never commit directly to it. Start every change on a short-lived `feature/<short-name>` branch from the latest `main`, merge it back into `main` through a pull request with a merge commit (the `--no-ff` equivalent) once CI passes, then delete the branch. The PR title follows Conventional Commits, because it becomes the merge commit message. Until the GitHub remote exists, merge locally with `--no-ff` instead (see `docs/adr/0019-github-actions-ci.md`).
- Versioning: follow SemVer (`vMAJOR.MINOR.PATCH`), derived from Conventional Commits since the last tag: `fix:` bumps PATCH, `feat:` bumps MINOR, `BREAKING CHANGE` bumps MAJOR. While on `0.x`, breaking changes bump MINOR.
- Tags: create annotated tags only (`git tag -a vX.Y.Z -m "Release X.Y.Z"`), on `main`, right after merging the changes that make up the release. Never move or recreate a published tag; release a new version instead.

## tlc-spec-lean

profile: standard
budget: 150k
