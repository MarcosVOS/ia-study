# 0005. Fundação: CI e imagem

| Campo      | Valor |
| ---------- | ----- |
| Fase       | 1. Fundação, contas, disciplinas e PDFs |
| Stories    | — |
| Depende de | 0003, 0004 |

## Objetivo

Nenhum commit chega ao `main` sem o CI verde, e a imagem da aplicação existe desde o começo.

## Pré-requisito

O repositório remoto no GitHub, criado pelo autor. Até lá vale o merge local com `--no-ff` (ADR-0019).

## Entrega

- Os workflows do GitHub Actions com os jobs do ADR-0019, filtrados pelos caminhos alterados: Contrato, Código gerado, Go, Vulnerabilidades Go (também uma vez por semana no `main`), Testes Go, Migrations, Front-end e Título do PR.
- O `depguard` no `golangci-lint`, com as camadas do ADR-0021.
- O `main` protegido: só pull request, modo merge commit, checks obrigatórios do ADR-0019, branch apagado depois do merge.
- O Dockerfile em vários estágios, com a `api` e o `worker` numa imagem só; o job de CI que constrói a imagem em todo PR que muda `api/`; o profile `app` do Compose (ADR-0020). O Poppler entra na imagem se o ADR do spike 0010 o confirmar.
- O workflow de release: tag `v*` roda todos os jobs e, verde, cria o release no GitHub com o changelog do `git-cliff`.
- A regra de Git do `CLAUDE.md` passa a dizer que o merge é por pull request.

## Pronto quando

- [ ] Um PR com um import de `adapters/` dentro de `domain/` falha no CI.
- [ ] Um PR com título fora do Conventional Commits falha no CI.
- [ ] O profile `app` sobe a `api` e o `worker` a partir da imagem, com o `/readyz` respondendo `200`.

## Referências

ADR-0016, ADR-0019, ADR-0020, ADR-0021.
