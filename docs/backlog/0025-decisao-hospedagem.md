# 0025. Decisão: hospedagem

| Campo      | Valor |
| ---------- | ----- |
| Fase       | 4. Deploy em produção |
| Stories    | — |
| Depende de | — (pode correr em paralelo; precisa terminar antes de 0026) |

## Objetivo

Decidir, num ADR, onde o produto roda em produção. É a última pendência de `docs/architecture.md#pendências` e a condição do ADR-0005 para existir um ambiente além do DEV.

## O que o ADR precisa responder

- Onde rodam a `api`, os dois workers e o PostgreSQL 18; o registry da imagem (ADR-0020).
- O armazenamento de PDFs compatível com S3 (ADR-0007), o provedor de e-mail e o destino da telemetria e o canal dos alertas (ADR-0015).
- Como os arquivos estáticos do `web` são servidos no mesmo site da API (ADR-0006, ADR-0011).
- HTTPS (RNF-17), segredos vindos do ambiente (RNF-24) e backups diários guardados por 7 dias, com restauração em até 4 horas (RNF-13).
- O custo mensal, comparado ao porte do RNF-08 e do RNF-10.

## Para quando

O ADR está aceito, e o `docs/architecture.md` não tem mais "a decidir com a hospedagem".

## Referências

`docs/architecture.md#integrações-externas`; ADR-0005, ADR-0006, ADR-0007, ADR-0015, ADR-0020; RNF-08 a RNF-13, RNF-17, RNF-24.
