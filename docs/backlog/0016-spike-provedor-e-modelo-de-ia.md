# 0016. Spike: provedor e modelo de IA

| Campo      | Valor |
| ---------- | ----- |
| Fase       | 3. Sessão de questões |
| Stories    | — |
| Depende de | Fase 1 do roadmap (pré-requisito), 0010 (pode correr em paralelo aos itens da fase 2) |

## Objetivo

Decidir, num ADR, o provedor e o modelo de IA. É a pendência de `docs/architecture.md#pendências` que bloqueia o adaptador `ai` e as vagas do worker de questões.

## Pergunta

Qual provedor e modelo gera, a partir do texto das páginas extraído como decidido em 0010, questões no formato que a validação exige (4 alternativas, um gabarito, explicação, página citada que existe), dentro do custo do RNF-14 e do tempo do RNF-03?

## Entrada

O resultado do teste manual da fase 1: quais erros apareceram e com que frequência.

## O que cada resposta muda

O ADR fixa o adaptador `ai`, as vagas da fila `quiz_preparation` (ADR-0008) e o cálculo do custo gravado por preparação (ADR-0015). Se nenhum modelo cumpre custo e tempo juntos, o conflito volta ao autor antes de 0017: rever o RNF-03, o RNF-14 ou a quantidade de questões por chamada.

## Para quando

O ADR está escrito com custo e tempo medidos para 5, 10 e 20 questões num PDF real da disciplina, e `docs/to-do.md` e as pendências de `docs/architecture.md` são atualizados.

## Referências

`docs/prd.md#risco-principal`; ADR-0008, ADR-0015, ADR-0017; RNF-03, RNF-12, RNF-14, RNF-15.
