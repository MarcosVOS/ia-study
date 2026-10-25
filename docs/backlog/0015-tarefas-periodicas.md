# 0015. Tarefas periódicas

| Campo      | Valor |
| ---------- | ----- |
| Fase       | 1. Fundação, contas, disciplinas e PDFs |
| Stories    | — |
| Depende de | 0007, 0013 |

## Objetivo

O que nenhuma requisição limpa é limpo de hora em hora.

## Entrega

Uma tarefa periódica, de hora em hora, na fila `documents` (ADR-0008, regra 7), que apaga:

- sessões de login sem uso há 30 dias (RNF-22);
- links de recuperação de senha vencidos ou usados;
- `login_attempts` com mais de 15 minutos;
- objetos do armazenamento com mais de 24 horas que não têm PDF (ADR-0007).

## Pronto quando

- [ ] Cada limpeza tem um teste de integração com um dado vencido, que some, e um válido, que fica.

## Referências

`docs/sequence-diagrams.md#tarefas-periódicas`; ADR-0007, ADR-0008.
