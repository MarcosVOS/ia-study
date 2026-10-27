# 0011. Enviar e listar PDFs

| Campo      | Valor |
| ---------- | ----- |
| Fase       | 1. Fundação, contas, disciplinas e PDFs |
| Stories    | US-10, US-11 |
| Depende de | 0009, 0010 |

## Objetivo

O aluno envia o material da disciplina, e cada PDF fica pronto ou recusado com o motivo.

## Entrega

- As tabelas `documents` e `pages`.
- As rotas `POST /api/subjects/{subject_id}/documents` (`multipart/form-data`), `GET /api/subjects/{subject_id}/documents` e `GET /api/documents/{document_id}`.
- A API grava o objeto no armazenamento (ADR-0007) e o job na fila `documents`, na mesma transação do PDF. O job extrai o texto de cada página com o adaptador decidido em 0010 e leva o PDF de _processando_ a _pronto_ ou _recusado_, com o motivo (RF-14).
- Recusa no envio: não é PDF (`415`), acima de 20 MB (`413`), nome repetido na disciplina (`409`). Acima de 300 páginas, recusado no processamento (RNF-07). Um envio interrompido não grava nada (RF-15).
- A métrica de duração do processamento (RNF-05).
- A T-06 com a lista de PDFs (estados, busca, paginação) e o "Enviar PDFs" com o progresso. `Subject.document_count` e `SubjectSummary.ready_document_count`.

## Fora do escopo

O estado ao vivo na tela (0012): até lá, a T-06 mostra o estado novo na próxima leitura. O "Fechar" de um PDF recusado usa a rota de apagar e entra em 0013.

## Pronto quando

- [ ] Os critérios de aceite de US-11 passam, e os de US-10, exceto o "Fechar".
- [ ] Cada motivo de recusa tem um teste com um PDF de exemplo.
- [ ] Um PDF no limite do RNF-07 fica pronto em até 10 s no DEV.

## Referências

`docs/sequence-diagrams.md#enviar-pdf-us-10`; `docs/api-map.md#pdfs`; `docs/wireframes.md#t-06-disciplina`; `docs/domain-model.md#pdf`; ADR-0007, ADR-0008.
