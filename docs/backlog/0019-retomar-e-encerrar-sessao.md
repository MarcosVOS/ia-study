# 0019. Retomar e encerrar sessão

| Campo      | Valor |
| ---------- | ----- |
| Fase       | 2. Sessão de questões |
| Stories    | US-16, US-17 |
| Depende de | 0018 |

## Objetivo

O aluno volta a uma sessão em andamento de onde parou, ou a encerra.

## Entrega

- Retomar: o bloco da sessão em andamento na T-06 e na M-04 leva à T-09 na primeira questão sem resposta, mostrando antes quantas faltam (RF-31).
- Encerrar: a rota `PATCH /api/quizzes/{quiz_id}` com `{ status: "completed" }` e a M-05. A sessão passa a concluída e as questões sem resposta voltam a ser inéditas; sem nenhuma resposta, a sessão é apagada (RF-32).

## Pronto quando

- [ ] Os critérios de aceite de US-16 e US-17 passam.
- [ ] Depois de encerrar, as questões sem resposta aparecem numa sessão nova do tipo `new`.

## Referências

`docs/sequence-diagrams.md#fluxos-sem-diagrama`; `docs/api-map.md#sessão-de-questões`; `docs/wireframes.md` (M-04, M-05); `docs/domain-model.md#sessão`.
