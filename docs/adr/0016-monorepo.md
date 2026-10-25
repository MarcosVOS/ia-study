# 0016. Monorepo com back-end, front-end e contrato

| Campo  | Valor      |
| ------ | ---------- |
| Status | Aceito     |
| Data   | 2026-10-25 |

## Contexto

O contrato OpenAPI é escrito antes e gera código nos dois lados (ADR-0010): as interfaces do servidor Go (ADR-0009) e o cliente TypeScript (ADR-0011). Uma mudança no contrato precisa chegar às duas pontas na mesma mudança. O projeto segue um único fluxo de branches e um único versionamento SemVer, com tags no `main` (`CLAUDE.md`).

## Decisão

Um só repositório, com esta estrutura na raiz:

| Caminho | Conteúdo |
| ------- | -------- |
| `api/` | O módulo Go: os executáveis `api` e `worker`, as migrations (ADR-0003) e as consultas do `sqlc`. |
| `web/` | O front-end SvelteKit (ADR-0011). |
| `openapi.yaml` | O contrato (ADR-0010), fonte do código gerado em `api/` e em `web/`. |
| `docs/` | A documentação do produto e os ADRs. |

O arquivo que sobe as dependências do ambiente DEV (PostgreSQL, MinIO e servidor SMTP local; a API e os workers só num profile opcional, ADR-0020) também fica na raiz.

Uma tag de versão vale para o produto inteiro: back-end, front-end e contrato saem juntos.

## Alternativas consideradas

- **Um repositório para o back-end e outro para o front-end.** O contrato teria de ser copiado ou publicado como pacote, e uma mudança de rota viraria duas mudanças, em dois repositórios, que podem sair em versões diferentes.

## Consequências

- Uma mudança no contrato, no back-end e no front-end é um único commit e um único review.
- O CI roda os testes das duas partes; para não rodar tudo sempre, pode filtrar pelos caminhos alterados.
- `api/` e `web/` têm ferramentas e dependências próprias, cada uma no seu diretório.
