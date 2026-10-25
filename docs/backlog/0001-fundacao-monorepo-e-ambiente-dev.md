# 0001. Fundação: monorepo e ambiente DEV

| Campo      | Valor |
| ---------- | ----- |
| Fase       | 1. Fundação, contas, disciplinas e PDFs |
| Stories    | — |
| Depende de | — |

## Objetivo

Quem acabou de clonar o repositório sobe o ambiente DEV seguindo só o `readme.md`.

## Entrega

- A estrutura do monorepo (ADR-0016): `api/`, o módulo Go com os executáveis `api` e `worker` e as camadas `domain/`, `app/` e `adapters/` do ADR-0021, ainda vazias; `web/`, o SvelteKit em modo SPA, com o servidor do Vite repassando `/api` para a API (ADR-0011).
- O Docker Compose na raiz com PostgreSQL 18, SeaweedFS (bucket privado) e Mailpit, em versões fixas e com volumes (ADR-0020, ADR-0022).
- `.env.example` com todas as variáveis e valores de exemplo; `.env` fora do controle de versão (ADR-0005, RNF-24).
- `GET /healthz` e `GET /readyz` numa porta interna, na `api` e no `worker`. O `/readyz` responde `503` quando não alcança o PostgreSQL ou o bucket do armazenamento de PDFs (ADR-0015). Os serviços do Compose usam os health checks.
- A seção "Como rodar localmente" no `readme.md`: versões de Docker, Go e Node.js, copiar o `.env.example`, os comandos de start. Fecha o item de mesmo nome em `docs/to-do.md`.

## Fora do escopo

O profile `observability` (0002), o profile `app` e o Dockerfile (0005).

## Pronto quando

- [ ] Num clone limpo, seguindo só o `readme.md`, um comando sobe as dependências, e todas ficam saudáveis.
- [ ] A `api` e o `worker` sobem com `go run`, e o `/readyz` dos dois responde `200`; com o PostgreSQL parado, responde `503`.
- [ ] O servidor do Vite abre a página inicial do `web/`.
- [ ] Nenhum segredo versionado.

## Referências

ADR-0005, ADR-0009, ADR-0011, ADR-0015, ADR-0016, ADR-0020, ADR-0021, ADR-0022; `docs/architecture.md#containers-c4-nível-2`.
