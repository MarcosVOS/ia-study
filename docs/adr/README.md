# Registros de decisão de arquitetura (ADRs)

Um ADR por decisão difícil de reverter. Um ADR aceito não é editado para mudar a decisão: uma decisão nova vira outro ADR, que marca o antigo como substituído.

| ADR | Decisão | Status |
| --- | ------- | ------ |
| [0001](0001-postgresql.md) | PostgreSQL como banco de dados | Aceito |
| [0002](0002-rest-api-openapi-scalar.md) | API HTTP REST com contrato OpenAPI exibido no Scalar | Aceito |
| [0003](0003-versioned-migrations.md) | Migrations versionadas desde o primeiro dia | Aceito |
| [0004](0004-mermaid-diagrams.md) | Diagramas em Mermaid, versionados junto do código | Aceito |
| [0005](0005-environment-configuration.md) | Configuração por variáveis de ambiente e só o ambiente DEV até o deploy | Aceito |
| [0006](0006-server-side-sessions.md) | Autenticação por sessão no servidor | Aceito |
| [0007](0007-pdf-object-storage.md) | PDFs num armazenamento compatível com S3 e texto das páginas no PostgreSQL | Aceito; MinIO substituído pelo SeaweedFS (0022) |
| [0008](0008-postgresql-job-queue.md) | Fila de jobs no PostgreSQL com dois workers | Aceito; tabela `jobs` substituída pelo River (0009) |
| [0009](0009-go-backend.md) | Go no back-end e nos workers | Aceito |
| [0010](0010-contract-first-openapi.md) | Contrato OpenAPI escrito antes do código | Aceito |
| [0011](0011-svelte-frontend.md) | Front-end em Svelte com TypeScript e Vite, como SPA | Aceito |
| [0012](0012-uuidv7-ids.md) | UUIDv7 como id das entidades | Aceito |
| [0013](0013-problem-details-errors.md) | Erros da API no formato Problem Details (RFC 9457) | Aceito |
| [0014](0014-cursor-pagination.md) | Paginação por cursor em todas as listas | Aceito |
| [0015](0015-observability.md) | Observabilidade com OpenTelemetry | Aceito |
| [0016](0016-monorepo.md) | Monorepo com back-end, front-end e contrato | Aceito |
| [0017](0017-testing-strategy.md) | Testes de unidade e de integração contra serviços reais | Aceito |
| [0018](0018-server-sent-events.md) | Server-Sent Events para os estados em segundo plano | Aceito |
| [0019](0019-github-actions-ci.md) | CI no GitHub Actions, com merge só por pull request | Aceito |
| [0020](0020-containers.md) | Containers: dependências no Docker Compose, aplicação direto na máquina no DEV | Aceito; MinIO substituído pelo SeaweedFS (0022) |
| [0021](0021-hexagonal-architecture.md) | Arquitetura hexagonal no back-end | Aceito |
| [0022](0022-seaweedfs-dev-storage.md) | SeaweedFS no lugar do MinIO no DEV e nos testes, com o aws-sdk-go-v2 | Aceito |
| [0023](0023-pdftotext-text-extraction.md) | `pdftotext` do Poppler para extrair o texto das páginas do PDF | Aceito |
| [0024](0024-provedor-e-modelo-de-ia.md) | Provedor e modelo de IA para gerar as questões | Proposto — método fixado, medição pendente |

## Modelo

```markdown
# NNNN. Título da decisão

| Campo  | Valor                                  |
| ------ | -------------------------------------- |
| Status | Proposto, Aceito ou Substituído por NNNN |
| Data   | AAAA-MM-DD                             |

## Contexto

O problema e as forças em jogo, com links para os documentos de produto.

## Decisão

O que foi decidido, numa frase, e os detalhes que fazem parte dela.

## Alternativas consideradas

Cada uma com o motivo de não ter sido escolhida.

## Consequências

O que fica mais fácil, o que fica mais difícil e o que passa a ser obrigatório.
```
