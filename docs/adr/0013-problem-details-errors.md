# 0013. Erros da API no formato Problem Details (RFC 9457)

| Campo  | Valor      |
| ------ | ---------- |
| Status | Aceito     |
| Data   | 2026-10-25 |

## Contexto

Toda tela tem estados de erro (`docs/wireframes.md`): erro num campo, "não encontrado", nome repetido, sessão em andamento, "muitas tentativas", falha inesperada. O front-end precisa reconhecer cada caso sem interpretar texto, e o contrato (ADR-0010) precisa descrever as respostas de erro de todas as rotas do mesmo jeito.

## Decisão

Toda resposta de erro tem `Content-Type: application/problem+json` e o corpo da RFC 9457, com duas extensões:

| Campo | Conteúdo |
| ----- | -------- |
| `type` | URI do tipo de erro, `/errors/<code>`. |
| `title` | Resumo do tipo de erro, fixo para cada `code`. |
| `status` | O código HTTP, repetido no corpo. |
| `detail` | Explicação para quem lê o log ou depura; o front-end não a mostra. |
| `code` | **Extensão.** Identificador estável do erro, em `snake_case` (ex.: `subject_name_taken`). É o que o front-end usa para escolher a mensagem da tela. |
| `errors` | **Extensão**, só em erros de validação: lista de `{ field, code }`, um por campo inválido. |
| `request_id` | **Extensão.** O id da requisição: o id do trace, o mesmo dos logs (ADR-0015). |

Códigos HTTP usados:

| Status | Quando |
| ------ | ------ |
| `400` | Requisição malformada (JSON inválido, parâmetro de tipo errado, cursor inválido). |
| `401` | Sem sessão de login válida (`code: unauthenticated`); o front-end leva ao login (RF-05). Login com e-mail ou senha errados (`code: invalid_credentials`). |
| `404` | Recurso inexistente **ou de outro aluno**, sem distinção (RF-39). |
| `409` | Conflito com o estado atual: nome repetido, sessão em andamento ou sendo preparada, resposta já gravada. |
| `413` | PDF acima do limite de tamanho (RNF-07). |
| `415` | Arquivo que não é PDF. |
| `422` | Campos inválidos, com a lista em `errors`. |
| `429` | Limite de tentativas atingido (RNF-19), com o cabeçalho `Retry-After`. |
| `500` | Falha inesperada. O `detail` é genérico; o erro real vai só para o log, ligado pelo `request_id`. |

As mensagens que o aluno lê ficam no front-end, indexadas por `code`. Cada `code` existe no contrato (ADR-0010) como valor de um enum.

A recuperação de senha (US-04) nunca devolve erro por e-mail inexistente: responde `202` igual em todos os casos.

## Alternativas consideradas

- **Formato próprio (`{ "error": "..." }`).** Cada rota acabaria com uma variação, e o front-end teria de tratar cada uma.
- **Mensagem de tela vinda da API.** Junta texto de interface ao back-end e impede ajustar a mensagem sem mexer na API.

## Consequências

- O front-end tem um único tratador de erros, que lê `code` e `errors`.
- Um erro novo exige um `code` novo no contrato e uma mensagem nova no front-end.
- Nenhum detalhe interno (pilha, SQL, nome de tabela) chega à resposta.
