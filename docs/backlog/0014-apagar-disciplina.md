# 0014. Apagar disciplina

| Campo      | Valor |
| ---------- | ----- |
| Fase       | 1. Fundação, contas, disciplinas e PDFs |
| Stories    | US-09 |
| Depende de | 0013 |

## Objetivo

O aluno apaga uma disciplina e tudo dela, sabendo antes quanto vai sumir.

## Entrega

- A rota `DELETE /api/subjects/{subject_id}` e a M-02, com a contagem de PDFs de `Subject.document_count`.
- A cascata a partir de `subjects` e o job que apaga os objetos dos PDFs, como em 0013.
- A contagem de sessões (`Subject.quiz_count`) entra na M-02 em 0017, junto da tabela `quizzes`; a cascata já a cobre, pela chave estrangeira.

## Pronto quando

- [ ] Os critérios de aceite de US-09 passam, com a contagem de PDFs.
- [ ] Os objetos dos PDFs da disciplina somem do armazenamento.

## Referências

`docs/sequence-diagrams.md#fluxos-sem-diagrama`; `docs/api-map.md#disciplinas`; `docs/wireframes.md#m-02-apagar-disciplina`; `docs/domain-model.md#exclusões`.
