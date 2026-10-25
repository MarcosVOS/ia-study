# 0019. CI no GitHub Actions, com merge só por pull request

| Campo  | Valor      |
| ------ | ---------- |
| Status | Aceito     |
| Data   | 2026-10-25 |

## Contexto

O `main` precisa estar sempre pronto para release (`CLAUDE.md`). Até aqui, o merge dos branches `feature/*` é feito localmente, com `--no-ff`, e nada impede que um `main` quebrado chegue a ele. Os ADRs anteriores definem o que precisa ser verificado: o contrato e o código gerado dele (ADR-0010), o Go (ADR-0009), as migrations (ADR-0003), o front-end (ADR-0011) e os testes de unidade e de integração com containers (ADR-0017). O ADR-0016 põe tudo num monorepo.

O repositório remoto ainda não existe.

## Decisão

**O código fica no GitHub, e o CI roda no GitHub Actions.**

**O merge no `main` passa a ser só por pull request:**

- O `main` é protegido: sem push direto e sem merge com checks falhando.
- O PR é integrado no modo **merge commit**, equivalente ao `--no-ff`. O título do merge commit é o título do PR, que segue o Conventional Commits, e o branch é apagado depois do merge.
- **Enquanto o repositório remoto não existir**, vale o fluxo atual: merge local com `--no-ff`. O CI começa a valer quando o repositório for criado.

**Jobs do CI em todo pull request para o `main`**, filtrados pelos caminhos alterados (ADR-0016):

| Job | Roda quando muda | Verifica |
| --- | ---------------- | -------- |
| Contrato | `openapi.yaml` | O contrato é OpenAPI 3.0 válido, segundo um linter. |
| Código gerado | `openapi.yaml`, `api/`, `web/` | Gerar de novo o código do `sqlc`, do `oapi-codegen` e do `openapi-typescript` não muda nenhum arquivo. |
| Go | `api/`, `openapi.yaml` | `gofmt`, `go vet`, `golangci-lint` e o build da `api` e do `worker`. |
| Vulnerabilidades Go | `api/` | `govulncheck` não encontra vulnerabilidade conhecida em código que o projeto de fato chama. |
| Testes Go | `api/`, `openapi.yaml` | Testes de unidade e de integração, com PostgreSQL e MinIO pelo Testcontainers (ADR-0017), inclusive o teste de isolamento do RNF-18. |
| Migrations | `api/` (migrations) | Aplicar todas num banco vazio e desfazer a última. |
| Front-end | `web/`, `openapi.yaml` | `svelte-check`, lint, Vitest e o build. |
| Título do PR | sempre | O título segue o Conventional Commits, porque vira a mensagem do merge commit. |

Os jobs de "Código gerado", "Go", "Vulnerabilidades Go", "Testes Go", "Migrations" e "Front-end" são checks obrigatórios para o merge. Um job pulado pelo filtro de caminhos conta como aprovado.

O job "Vulnerabilidades Go" também roda uma vez por semana no `main`, porque uma vulnerabilidade nova pode ser publicada sem nenhuma mudança no código.

**Release:** quando uma tag `v*` chega ao GitHub, o CI roda todos os jobs no commit da tag e, com tudo verde, cria o release no GitHub com o changelog gerado a partir dos commits desde a tag anterior (com o `git-cliff`). A tag continua sendo criada à mão, como manda o `CLAUDE.md`. O build de imagens e o deploy entram quando a hospedagem for decidida.

## Alternativas consideradas

- **Manter o merge local e rodar o CI no push do branch.** O merge só aconteceria com o CI verde por disciplina, sem nada que impeça o contrário.
- **Rodar o CI só no `main`, depois do merge.** Avisa do erro, mas não o impede.
- **GitLab CI ou outro serviço.** Fariam o mesmo papel; o GitHub foi escolhido pelo `gh` já disponível e pelos runners Linux, que rodam os containers do Testcontainers direto.

## Consequências

- Nenhum commit chega ao `main` sem o CI verde.
- A regra de Git do `CLAUDE.md` passa a dizer que o merge é por pull request quando o repositório remoto existir.
- Os arquivos de workflow do GitHub Actions são criados junto com o código que eles verificam, e não antes.
- Os runners precisam de Docker para o Testcontainers, o que os runners Linux do GitHub já têm.
