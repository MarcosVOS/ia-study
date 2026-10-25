# 0022. Histórico

| Campo      | Valor |
| ---------- | ----- |
| Fase       | 4. Histórico e refazer |
| Stories    | US-19 |
| Depende de | 0020 |

## Objetivo

O aluno revê as sessões de uma disciplina e o que respondeu em cada uma.

## Entrega

- A rota `GET /api/subjects/{subject_id}/quizzes`, paginada, da mais recente para a mais antiga.
- O detalhe da sessão lê `GET /api/quizzes/{quiz_id}` (0018) e mostra só as questões respondidas e não reportadas, com a explicação também nos acertos.
- As questões reportadas e as respostas a elas ficam fora do histórico e dos acertos (RF-36).
- As telas T-11 e T-12.

## Pronto quando

- [ ] Os critérios de aceite de US-19 passam.
- [ ] Uma sessão com uma questão reportada mostra os acertos sem ela.

## Referências

`docs/sequence-diagrams.md#fluxos-sem-diagrama`; `docs/api-map.md#histórico`; `docs/wireframes.md` (T-11, T-12).
