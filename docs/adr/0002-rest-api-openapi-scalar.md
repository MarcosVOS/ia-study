# 0002. API HTTP REST com contrato OpenAPI exibido no Scalar

| Campo  | Valor      |
| ------ | ---------- |
| Status | Aceito     |
| Data   | 2026-10-24 |

## Contexto

O IA Study é uma plataforma web (`docs/prd.md`): as telas dos wireframes (`docs/wireframes.md`) leem e alteram dados por uma API. O inventário de endpoints (`docs/api-map.md`) planeja essa API tela por tela, e o planejamento precisa de um contrato que o front-end e o back-end consultem.

## Decisão

- A API é HTTP no estilo REST. O que uma tela mostra é um `GET`; o que o aluno cria, muda ou apaga é um `POST`, `PATCH` ou `DELETE`.
- As rotas usam os identificadores em inglês do glossário (`docs/glossary.md`).
- O contrato da API é um documento OpenAPI, exibido no Scalar para leitura e teste.
- O `docs/api-map.md` é o planejamento; o OpenAPI é o contrato e prevalece quando os dois divergem.

Fica em aberto, para um ADR próprio, se o OpenAPI é gerado do código ou escrito antes dele.

## Alternativas consideradas

- **GraphQL.** As telas leem poucos recursos, bem definidos, e não há vários clientes com necessidades diferentes; o custo de um esquema e de um servidor GraphQL não se paga.
- **RPC (tRPC, gRPC).** Amarra o contrato à linguagem ou exige ferramentas próprias no navegador; o OpenAPI é independente da linguagem, ainda não escolhida.
- **Swagger UI ou Redoc** para exibir o contrato. Fazem o mesmo papel, e trocar é barato: o contrato é o mesmo OpenAPI, só muda a página que o exibe.

## Consequências

- Todo endpoint aparece no OpenAPI antes de ser considerado pronto.
- A escolha da linguagem precisa levar em conta o suporte a OpenAPI.
- Cada estado não feliz das telas (vazio, erro, não encontrado) precisa de uma resposta da API que o sinalize, descrita no contrato.
