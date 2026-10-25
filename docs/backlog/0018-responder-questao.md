# 0018. Responder questão e ver explicação

| Campo      | Valor |
| ---------- | ----- |
| Fase       | 3. Sessão de questões |
| Stories    | US-14, US-15 |
| Depende de | 0017 |

## Objetivo

O aluno responde as questões uma por vez, vê a explicação com a citação quando erra e vê o resultado no fim.

## Entrega

- A tabela `answers` e as rotas `GET /api/quizzes/{quiz_id}` e `POST /api/quiz_questions/{quiz_question_id}/answer`.
- A correção compara a resposta com o gabarito, sem IA (RF-28). As questões vêm na ordem, sem pular (RF-26); a resposta é gravada na confirmação e não muda depois (RF-27); a sessão conclui quando não resta questão sem resposta (RF-30).
- O gabarito, a explicação e a citação só saem numa questão já respondida (`docs/api-map.md#recursos`).
- As telas T-09 e T-10.

## Pronto quando

- [ ] Os critérios de aceite de US-14 e US-15 passam.
- [ ] Um teste confere que `GET /api/quizzes/{quiz_id}` não traz o gabarito nem a explicação de uma questão sem resposta.
- [ ] Reenviar uma resposta já gravada responde `409 answer_exists`, e a T-09 relê a sessão.

## Referências

`docs/sequence-diagrams.md#responder-questão-us-14-us-15`; `docs/api-map.md#sessão-de-questões`; `docs/wireframes.md` (T-09, T-10); `docs/domain-model.md#resposta`; RNF-02.
