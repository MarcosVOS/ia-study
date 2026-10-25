# 0023. Refazer as que errei

| Campo      | Valor |
| ---------- | ----- |
| Fase       | 3. Histórico e refazer |
| Stories    | US-20 |
| Depende de | 0020 |

## Objetivo

O aluno refaz as questões a refazer da disciplina. Com isso, o critério do piloto fica mensurável.

## Entrega

- A rota `POST /api/subjects/{subject_id}/quizzes` com `{ kind: "retry", requested_count }`: cria na hora, sem preparação nem job, uma sessão do tipo `retry` com 5, 10 ou 20 questões a refazer, ou com as que existem se forem menos (RF-38).
- `Subject.retry_question_count`: questões cuja última resposta foi um erro, em todas as sessões da disciplina, sem as reportadas (RF-37).
- A M-07 e os atalhos "Refazer as que errei" na T-06 e na T-10.
- Vale a regra de uma sessão em andamento ou preparação por disciplina (RF-25).

## Pronto quando

- [ ] Os critérios de aceite de US-20 passam.
- [ ] Acertar uma questão numa sessão `retry` a tira das questões a refazer; errar de novo a mantém.
- [ ] Sem questões a refazer, a ação fica indisponível, e a rota responde `409 no_questions_to_retry`.

## Referências

`docs/sequence-diagrams.md#fluxos-sem-diagrama`; `docs/api-map.md#sessão-de-questões`; `docs/wireframes.md#m-07-refazer-as-que-errei`; `docs/domain-model.md#conceitos-derivados`; RNF-04.
