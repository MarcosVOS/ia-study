# 0008. Excluir conta

| Campo      | Valor |
| ---------- | ----- |
| Fase       | 2. Fundação, contas, disciplinas e PDFs |
| Stories    | US-05 |
| Depende de | 0006 |

## Objetivo

O aluno exclui a conta, e todos os dados dele somem.

## Entrega

- A rota `POST /api/users/me/deletion`, com a senha, e as telas T-13 e M-08.
- Excluir a conta apaga o aluno e, em cascata, tudo o que é dele, mais as `login_attempts` do e-mail, e libera o e-mail para uma conta nova (RF-08).
- O teste de integração da exclusão, que cada item seguinte estende com as tabelas que cria (ver "Valem para todos os itens" no `README.md`).

## Fora do escopo

Apagar os PDFs do aluno do armazenamento entra em 0013, quando existem PDFs.

## Pronto quando

- [ ] Os critérios de aceite de US-05 passam.
- [ ] Senha errada responde `422` com `invalid_password`, e o aluno continua logado.
- [ ] Depois de excluir, criar uma conta com o mesmo e-mail funciona.

## Referências

`docs/sequence-diagrams.md#excluir-conta-us-05`; `docs/api-map.md#contas`; `docs/wireframes.md` (T-13, M-08); RNF-23.
