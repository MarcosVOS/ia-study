## Rules

- Write code, comments, identifiers, and commit messages in English, even when the user writes in another language.
- Write product documentation in `docs/` in Brazilian Portuguese.
- Commit messages: do not add Claude as a co-author or any AI attribution trailer.
- Versioning: follow SemVer (`vMAJOR.MINOR.PATCH`), derived from Conventional Commits since the last tag: `fix:` bumps PATCH, `feat:` bumps MINOR, `BREAKING CHANGE` bumps MAJOR. While on `0.x`, breaking changes bump MINOR.
- Tags: create annotated tags only (`git tag -a vX.Y.Z -m "Release X.Y.Z"`), on `main`, right after merging a release or hotfix. Never move or recreate a published tag; release a new version instead.

## tlc-spec-lean

profile: standard
budget: 150k
