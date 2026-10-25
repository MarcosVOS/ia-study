# 0010. Spike: extração de texto do PDF

| Campo      | Valor |
| ---------- | ----- |
| Fase       | 1. Fundação, contas, disciplinas e PDFs |
| Stories    | — |
| Depende de | — (pode correr em paralelo; precisa terminar antes de 0011) |

## Objetivo

Decidir, num ADR, como o texto de cada página é extraído. É a pendência de `docs/architecture.md#pendências` que bloqueia o adaptador `TextExtractor`.

## Pergunta

O `pdftotext`, a candidata do ADR-0009, extrai o texto de cada página dos PDFs reais da disciplina com fidelidade suficiente para gerar questões e citar a página certa? E permite reconhecer os motivos de recusa do RF-14 (escaneado, corrompido, protegido por senha, acima do limite de páginas)?

## Amostra

PDFs reais de _Gestão e Qualidade de Software_, incluindo slides exportados, mais um escaneado, um protegido por senha, um corrompido e um no limite do RNF-07 (20 MB ou 300 páginas).

## O que cada resposta muda

- **Sim:** o ADR escolhe o `pdftotext`, e o Poppler entra na imagem (ADR-0020).
- **Não:** testar uma segunda opção com a mesma amostra antes de escrever o ADR.

## Para quando

O ADR está escrito com a regra que reconhece um PDF escaneado e o tempo medido do PDF no limite, comparado aos 10 s do RNF-05. `docs/to-do.md` e as pendências de `docs/architecture.md` são atualizados.

## Referências

ADR-0009, ADR-0020; RF-14, RNF-05, RNF-07.
