# 0007. Recuperar senha

| Campo      | Valor |
| ---------- | ----- |
| Fase       | 1. Fundação, contas, disciplinas e PDFs |
| Stories    | US-04 |
| Depende de | 0006 |

## Objetivo

O aluno que esqueceu a senha a redefine pelo link de recuperação de senha. É também o primeiro job da fila.

## Entrega

- A tabela `password_resets` e as rotas `POST /api/password_resets`, `POST /api/password_resets/verification` e `POST /api/password_resets/redemption`.
- O primeiro job: a fila `email`, o `worker` registrando as filas e vagas do `.env` (ADR-0008) e o adaptador de e-mail por SMTP (Mailpit no DEV). O trace da requisição continua no job (ADR-0015).
- O link de recuperação de senha vale uma vez e por 1 hora (RNF-21). Acima de 3 pedidos por hora para o mesmo e-mail, a resposta é a mesma e nenhum e-mail sai (RNF-20). Redefinir a senha encerra todas as sessões de login do aluno (RF-07).
- As telas T-03 e T-04.

## Pronto quando

- [ ] Os critérios de aceite de US-04 passam.
- [ ] O e-mail com o link chega ao Mailpit.
- [ ] `POST /api/password_resets` responde `202` igual, inclusive no tempo, exista a conta ou não.
- [ ] Link usado, vencido ou inexistente responde `404 password_reset_invalid`.
- [ ] Um teste confere que o link não aparece em log nem em span.

## Referências

`docs/sequence-diagrams.md#recuperar-senha-us-04`; `docs/api-map.md#contas`; `docs/wireframes.md` (T-03, T-04); ADR-0008, ADR-0015.
