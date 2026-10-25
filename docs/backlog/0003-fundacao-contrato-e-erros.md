# 0003. Fundação: contrato e erros

| Campo      | Valor |
| ---------- | ----- |
| Fase       | 2. Fundação, contas, disciplinas e PDFs |
| Stories    | — |
| Depende de | 0002 |

## Objetivo

O contrato gera os dois lados, e todo erro sai no mesmo formato, provado numa rota real.

## Entrega

- O `openapi.yaml` em OpenAPI 3.0, com o schema de Problem Details (`type`, `title`, `status`, `detail`, `code`, `errors`, `request_id`) e o enum de `code` de `docs/api-map.md#códigos-de-erro` (ADR-0013).
- A `api` implementa a interface gerada pelo `oapi-codegen`; o `web` usa o cliente gerado pelo `openapi-typescript` e pelo `openapi-fetch` (ADR-0010).
- O Scalar exibe o `openapi.yaml` (ADR-0002).
- A primeira rota, `POST /api/client_errors`: pública e limitada por IP, grava o erro no log com o `request_id`. O `web` captura os erros de JavaScript não tratados e os envia para ela, sem dados digitados pelo aluno (ADR-0015).
- O tratador único de erros no `web`, que escolhe a mensagem pelo `code` e marca os campos pelo `errors` (ADR-0013). Um `500` responde com `detail` genérico; o erro real vai só para o log.

## Decidir ao construir

O limite por IP de `POST /api/client_errors`: nenhum documento dá o número. Um valor razoável, anotado no `docs/requirements.md` como RNF.

## Pronto quando

- [ ] Mudar o `openapi.yaml` sem gerar o código de novo é detectado (a verificação de código gerado do ADR-0010).
- [ ] `POST /api/client_errors` responde `204`; corpo inválido, `422` com `errors`; acima do limite, `429` com `Retry-After`; todos em Problem Details com `request_id`.
- [ ] Um erro lançado de propósito no `web` aparece no log da `api`.
- [ ] O Scalar mostra a rota.

## Referências

ADR-0002, ADR-0010, ADR-0013, ADR-0015; `docs/api-map.md#canal-de-eventos`.
