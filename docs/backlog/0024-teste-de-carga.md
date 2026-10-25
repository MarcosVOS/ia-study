# 0024. Teste de carga no DEV

| Campo      | Valor |
| ---------- | ----- |
| Fase       | 4. Deploy em produção |
| Stories    | — |
| Depende de | 0023 |

## Objetivo

Saber, antes do deploy, se o produto cumpre os alvos de desempenho com 50 alunos simultâneos. Os números de verdade só existem em produção; no DEV, eles são o alvo dos testes de carga (`docs/requirements.md#não-funcionais`).

## Entrega

- Um teste de carga versionado que simula 50 alunos simultâneos (RNF-06, RNF-09) percorrendo as telas e ações do MVP.
- O resultado de cada alvo, lido nas métricas do ADR-0015: telas (RNF-01), resposta (RNF-02), preparação (RNF-03), sessão `retry` (RNF-04) e processamento de PDF (RNF-05).

## Decidir ao planejar

- A ferramenta do teste de carga: nenhum ADR a escolhe.
- Como medir o RNF-03 com 50 alunos sem estourar o custo de IA do piloto (RNF-15): o gerador falso não mede o tempo da IA de verdade.

## Pronto quando

- [ ] Cada alvo do RNF-01 ao RNF-05 tem o p95 medido, registrado junto do teste.
- [ ] Cada alvo não cumprido virou um item novo neste backlog, antes de 0026.

## Referências

`docs/requirements.md#desempenho`; ADR-0015.
