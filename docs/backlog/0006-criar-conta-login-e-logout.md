# 0006. Criar conta, login e logout

| Campo      | Valor |
| ---------- | ----- |
| Fase       | 1. Fundação, contas, disciplinas e PDFs |
| Stories    | US-01, US-02, US-03 |
| Depende de | 0005 |

## Objetivo

O aluno cria a conta, entra e sai, e toda tela com login exige uma sessão de login válida.

## Entrega

- As tabelas `users`, `sessions` e `login_attempts`.
- As rotas `POST /api/users`, `POST /api/sessions`, `DELETE /api/sessions/current` e `GET /api/users/me`.
- Sessão de login no servidor, com cookie, e senha com Argon2id (ADR-0006, RNF-16). A sessão de login sem uso há 30 dias expira (RNF-22). Cinco falhas de login em 15 minutos por e-mail bloqueiam por 15 minutos, exista a conta ou não (RNF-19).
- A requisição autenticada: toda rota que não é pública responde `401 unauthenticated` sem sessão de login válida.
- As telas T-01 e T-02, o layout das telas com login, que chama `GET /api/users/me` e leva ao login guardando a tela que o aluno tentou abrir (RF-05), e o "Sair" no cabeçalho. Depois do login, o aluno chega à T-05, ainda sem a lista (0009).

## Pronto quando

- [ ] Os critérios de aceite de US-01, US-02 e US-03 passam.
- [ ] E-mail inexistente e senha errada dão a mesma resposta (RF-03).
- [ ] A sexta falha seguida responde `429 too_many_attempts` com `Retry-After`.
- [ ] Um teste confere que a senha não aparece em log nem em span.

## Referências

`docs/sequence-diagrams.md` (Requisição autenticada, Criar conta, Login, Logout); `docs/api-map.md#contas`; `docs/wireframes.md` (T-01, T-02); ADR-0006.
