## Rules

- Write code, comments, identifiers, and commit messages in English, even when the user writes in another language.
- Write product documentation in `docs/` in Brazilian Portuguese.
- Commit messages: do not add Claude as a co-author or any AI attribution trailer.
- Git workflow: Feature Branch. `main` is the only long-lived branch and must stay releasable; never commit directly to it. Start every change on a short-lived `feature/<short-name>` branch from the latest `main`, and merge it back into `main` only through a pull request, with a merge commit (the `--no-ff` equivalent), once its required CI checks pass; the branch is deleted on merge. GitHub enforces the merge commit and the branch deletion; it does not enforce the checks, because a private repository on the Free plan has no branch protection, so never merge a pull request with a failing or pending required check (see `docs/adr/0019-github-actions-ci.md`). The PR title follows Conventional Commits, because it becomes the merge commit message, and CI checks it.
- Backlog: the pull request that implements a backlog item also marks it as done in `docs/backlog/README.md`, in that same pull request. Never mark an item done in a pull request of its own: the item is finished when its implementation merges, so the two belong in one change.
- Versioning: follow SemVer (`vMAJOR.MINOR.PATCH`), derived from Conventional Commits since the last tag: `fix:` bumps PATCH, `feat:` bumps MINOR, `BREAKING CHANGE` bumps MAJOR. While on `0.x`, breaking changes bump MINOR.
- Tags: create annotated tags only, on `main`, right after merging the changes that make up the release: `git tag -a vX.Y.Z -m "Release X.Y.Z" -m "<opening sentence>"`. The second `-m` is the annotation body: one sentence in Brazilian Portuguese naming what the version delivers (backlog item and PR), which opens the Release notes. Never move or recreate a published tag; release a new version instead.
- Releases: pushing a version tag runs `.github/workflows/release.yml`, which runs every CI job on the tagged commit and, all green, creates the GitHub Release: the tag annotation body, then the non-merge commits since the previous tag grouped by Conventional Commit type (`cliff.toml`, `scripts/release-notes.sh`). After pushing a tag, confirm the workflow created the Release; never create one by hand. If the workflow fails, fix the cause and re-run it, or release a new version.
- Evertime you need build a interface use the skills
  - web-design-guidelines
- Design: o Figma **IA Study — Design System & Telas** (`XDERoAhkZwIy6XKTCa31Tk`) é a fonte da verdade de toda tela. Os desenhos em texto de `docs/wireframes.md` dizem o que a tela faz e quais estados ela tem; o Figma diz como ela é. Onde os dois divergem, vale o Figma, e o wireframe é corrigido na mesma mudança.
- Todo item que cria ou altera uma tela: marca as frames do Figma como **binding** nas `## Sources` do plano, roda o `tlc-spec-lean` no perfil **`ui`** (e não `standard`), e tem um critério EARS nomeando a frame de cada estado. Sem isso o Verifier pula o passo que compara a tela com o desenho, e a diferença de composição só aparece em produção.
- Frames das telas já desenhadas, na página "Telas" (`4:2`): T-01 `8:176` e `8:226`, T-02 `8:121`, T-03 `8:283` e `31:1240`, T-04 `8:335` e `8:377`, T-05 `9:195` e `9:292`, T-06 `9:334` e `31:1333`, T-07 `10:501`, `75:1041` (nada marcado), `78:1083` (carregando), `79:1134` (sem PDF pronto) e `80:1168` (falha ao carregar), T-08 `10:588`, `10:638` e `74:1008` (falha na geração), T-09 `10:709`, `10:791` e `10:896`, T-10 `10:980`, T-11 `16:1012`, T-12 `16:1121`, T-13 `9:552`. O sistema de design é a página `0:1`.

## tlc-spec-lean

profile: standard
budget: 150k

O perfil sobe para `ui` em todo item que cria ou altera uma tela, pela regra de design acima.
