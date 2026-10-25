# 0009. Disciplinas: criar, listar, buscar e renomear

| Campo      | Valor |
| ---------- | ----- |
| Fase       | 2. Fundação, contas, disciplinas e PDFs |
| Stories    | US-06, US-07, US-08 |
| Depende de | 0006 |

## Objetivo

O aluno organiza as disciplinas. É a primeira rota com id e a primeira lista paginada.

## Entrega

- A tabela `subjects`, com `name_key` calculado pelo banco e o índice único `(user_id, name_key)`.
- As rotas `GET /api/subjects`, `POST /api/subjects`, `GET /api/subjects/{subject_id}` e `PATCH /api/subjects/{subject_id}`. `Subject` e `SubjectSummary` ganham cada campo no item que cria o dado dele: as contagens de PDFs em 0011, os da sessão e da preparação em 0017, `retry_question_count` em 0023.
- A paginação por cursor (ADR-0014) e a busca do RF-18.
- As telas T-05 e M-01, e a T-06 com o nome e o "Renomear".
- O teste de isolamento do RNF-18, que percorre as rotas do contrato que recebem um id (ADR-0017). Nasce aqui, com a primeira rota com id.

## Pronto quando

- [ ] Os critérios de aceite de US-06, US-07 e US-08 passam.
- [ ] "gestao qualidade" e "qualidade" encontram _Gestão e Qualidade de Software_.
- [ ] Dois envios simultâneos do mesmo nome: um cria, o outro recebe `409 subject_name_taken` pelo índice único.
- [ ] Um cursor adulterado responde `400 invalid_cursor`.

## Referências

`docs/sequence-diagrams.md#fluxos-sem-diagrama`; `docs/api-map.md#disciplinas`; `docs/wireframes.md` (T-05, M-01, T-06); `docs/data-model.md#subjects`; ADR-0014.
