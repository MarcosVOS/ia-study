# 0017. Preparar sessão

| Campo      | Valor |
| ---------- | ----- |
| Fase       | 2. Sessão de questões |
| Stories    | US-13 |
| Depende de | 0012, 0016 |

## Objetivo

O aluno escolhe PDFs e quantidade, e o sistema prepara em segundo plano uma sessão do tipo `new` com questões inéditas.

## Entrega

- As tabelas `quiz_preparations`, `quiz_preparation_documents`, `questions`, `options`, `quizzes` e `quiz_questions`.
- As rotas `POST /api/subjects/{subject_id}/quiz_preparations` e `DELETE /api/quiz_preparations/{quiz_preparation_id}`. `Subject` ganha `quiz_preparation`, `quiz_in_progress` e `quiz_count` (este também na M-02 de 0014); `SubjectSummary` ganha `has_quiz_in_progress`.
- O job da fila `quiz_preparation`, no worker de questões: gera as questões pela porta `QuestionGenerator`, com o adaptador decidido em 0016, valida cada uma e cria a sessão com as questões inéditas. Material esgotado em parte cria a sessão com as que restam; esgotado de todo termina em `exhausted`. Falha depois das novas tentativas termina em `failed` (RF-24).
- No máximo uma sessão em andamento ou preparação por disciplina, de qualquer tipo (RF-25).
- Tokens e custo gravados por preparação; métricas de duração e de resultado da preparação; evento `quiz_preparation.updated` no canal de 0012 (ADR-0015, ADR-0018).
- As telas T-07, T-08 e M-04, e os avisos de preparação na T-06.

## Fora do escopo

Responder as questões: a T-08 leva à T-09, que entra em 0018.

## Pronto quando

- [ ] Os critérios de aceite de US-13 passam.
- [ ] Com o gerador falso (ADR-0017): resposta inválida da IA é descartada; falha seguida de sucesso cria a sessão; falhas esgotadas terminam em `failed`; esgotado em parte e de todo.
- [ ] Duas preparações simultâneas na mesma disciplina: uma é criada, a outra recebe `409`.
- [ ] Sair da T-08 e voltar mostra o estado da preparação.

## Referências

`docs/sequence-diagrams.md#preparar-sessão-us-13`; `docs/api-map.md#sessão-de-questões`; `docs/wireframes.md` (T-07, T-08, M-04); `docs/domain-model.md#preparação`; ADR-0008, ADR-0015, ADR-0017, ADR-0018.
