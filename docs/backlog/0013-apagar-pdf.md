# 0013. Apagar PDF

| Campo      | Valor |
| ---------- | ----- |
| Fase       | 2. Fundação, contas, disciplinas e PDFs |
| Stories    | US-12 (parte), US-10 ("Fechar" de um recusado) |
| Depende de | 0008, 0011 |

## Objetivo

O aluno apaga um PDF, e o arquivo some também do armazenamento.

## Entrega

- A rota `DELETE /api/documents/{document_id}`, a M-03 e o "Fechar" de um PDF recusado na T-06.
- O PDF e as páginas somem do banco na hora; o objeto some do armazenamento logo depois, por um job na fila `documents` com novas tentativas (ADR-0007, RNF-23).
- Excluir conta (0008) passa a enfileirar a remoção dos objetos dos PDFs do aluno.

## Fora do escopo

Apagar as questões, as respostas e os reportes do PDF, e ajustar a sessão em andamento (RF-17), entra em 0021, quando essas tabelas existem.

## Pronto quando

- [ ] Os critérios de aceite de US-12 que não envolvem sessão passam, e o "Fechar" de US-10.
- [ ] Com o armazenamento fora do ar, o PDF some da lista e o job tenta de novo até apagar o objeto.
- [ ] Excluir uma conta com PDFs apaga os objetos.

## Referências

`docs/sequence-diagrams.md#apagar-pdf-us-12`; `docs/api-map.md#pdfs`; `docs/wireframes.md#m-03-apagar-pdf`; ADR-0007.
