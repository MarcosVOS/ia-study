# 0006. Autenticação por sessão no servidor

| Campo  | Valor      |
| ------ | ---------- |
| Status | Aceito     |
| Data   | 2026-10-24 |

## Contexto

O aluno entra com e-mail e senha (US-01 a US-05). Três requisitos pedem que uma sessão de login possa ser encerrada a qualquer momento pelo servidor:

- o logout encerra a sessão de login (RF-04);
- redefinir a senha encerra **todas** as sessões de login do aluno (RF-07);
- uma sessão de login sem uso expira em 30 dias (RNF-22).

O RNF-16 pede que a senha seja guardada só como hash, com o algoritmo escolhido aqui. O RNF-19 limita as tentativas de login. O modelo de domínio já tem a entidade Sessão de login (`session`) e o Link de recuperação de senha (`password_reset`). A API é consumida só pelo front-end web do próprio produto (ADR-0002).

## Decisão

**Sessão de login no servidor, identificada por um cookie.**

- No login, o servidor cria uma sessão de login no PostgreSQL (ADR-0001) e devolve o id dela num cookie `HttpOnly`, `Secure` (em produção) e `SameSite=Lax`.
- O id é aleatório, com 256 bits. O banco guarda só o hash do id, e não o id em si: quem ler o banco não consegue se passar por um aluno.
- Cada requisição autenticada procura a sessão de login pelo hash. A data de último uso é atualizada no máximo uma vez por hora, e uma sessão de login sem uso há 30 dias é recusada e apagada.
- O logout apaga a sessão de login. Redefinir a senha apaga todas as sessões de login do aluno.
- As requisições que alteram dados (`POST`, `PATCH`, `DELETE`) também conferem o cabeçalho `Origin`, além do `SameSite`, contra CSRF.

**Senha com Argon2id**, na configuração mínima recomendada pela OWASP (19 MiB de memória, 2 iterações, paralelismo 1), com salt por senha.

**Link de recuperação de senha** com um token aleatório de 256 bits. O banco guarda só o hash do token, com a validade de 1 hora e a data de uso (RNF-21).

**Limite de tentativas de login** (RNF-19) contado no PostgreSQL, por e-mail, numa janela de 15 minutos.

Tabelas que esta decisão cria: `sessions`, `password_resets` e `login_attempts`.

## Alternativas consideradas

- **JWT com refresh token.** Evita consultar o banco a cada requisição, mas o RF-04, o RF-07 e o RNF-22 exigem revogar sessões. Isso traz de volta uma tabela de refresh tokens e uma lista de revogação, com mais peças para chegar ao mesmo resultado. Com um único back-end e 50 alunos simultâneos (RNF-09), a consulta por requisição não pesa.
- **Login social (Google e similares).** Tira a senha do sistema, mas as stories pedem e-mail e senha, e o login social traz contas vinculadas e um provedor externo no caminho do login.
- **bcrypt em vez de Argon2id.** Também aceitável, mas limita a senha a 72 bytes e não é a primeira recomendação da OWASP.

## Consequências

- Encerrar sessões de login é apagar linhas, sem lista de revogação.
- Toda requisição autenticada faz uma consulta por índice no banco.
- O front-end e a API precisam ficar no mesmo site para o cookie `SameSite=Lax` funcionar. Isso entra como restrição na escolha da hospedagem.
- A limpeza de sessões de login expiradas, links vencidos e tentativas antigas é uma tarefa periódica (ADR-0008).
