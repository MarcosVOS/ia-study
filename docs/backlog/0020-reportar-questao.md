# 0020. Reportar questão

| Campo      | Valor |
| ---------- | ----- |
| Fase       | 3. Sessão de questões |
| Stories    | US-18 |
| Depende de | 0018 |

## Objetivo

O aluno reporta uma questão com problema, e o piloto passa a medir o sinal precoce.

## Entrega

- A tabela `reports` e a rota `POST /api/quiz_questions/{quiz_question_id}/report`, com o motivo `wrong_answer_key`, `out_of_material` ou `confusing`.
- A questão reportada nunca mais aparece, a resposta a ela não conta nos acertos, e a sessão conclui se não sobra questão sem resposta (RF-33, RF-36).
- A M-06.
- A métrica de reportes por motivo (ADR-0015) e a consulta ao banco que calcula a proporção de questões reportadas, o sinal precoce do PRD, guardada no repositório para a revisão do piloto.

## Pronto quando

- [ ] Os critérios de aceite de US-18 passam.
- [ ] Reportar a última questão sem resposta conclui a sessão e leva à T-10.
- [ ] A consulta do sinal precoce roda contra o banco do DEV.

## Referências

`docs/sequence-diagrams.md#fluxos-sem-diagrama`; `docs/api-map.md#sessão-de-questões`; `docs/wireframes.md#m-06-reportar-questão`; `docs/prd.md#sucesso`; ADR-0015.
