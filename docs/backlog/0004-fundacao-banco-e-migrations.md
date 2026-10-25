# 0004. Fundação: banco e migrations

| Campo      | Valor |
| ---------- | ----- |
| Fase       | 1. Fundação, contas, disciplinas e PDFs |
| Stories    | — |
| Depende de | 0002 |

## Objetivo

Toda escrita do back-end tem um caminho pronto: migration versionada, transação pela `UnitOfWork` com a fila de jobs dentro dela, e testes contra o PostgreSQL real.

## Entrega

- O `goose` com a primeira migration: a extensão `unaccent` (ADR-0001) e as tabelas do River (ADR-0008). As tabelas do domínio entram com o item que as usa.
- O `sqlc` configurado e o `pgx` instrumentado, com um span por consulta (ADR-0015).
- A porta `UnitOfWork` em `app/` e o adaptador do PostgreSQL que abre a transação e entrega, ligados a ela, os repositórios e a fila de jobs (ADR-0021, regra 2).
- A tradução das violações de restrição do banco para erros de domínio, num lugar só (ADR-0021, regra 4).
- A base dos testes de integração: PostgreSQL 18 pelo Testcontainers, com todas as migrations aplicadas (ADR-0017).

## Pronto quando

- [ ] Num banco vazio, todas as migrations sobem, e desfazer a última funciona.
- [ ] Um teste de integração confere que um job inserido numa transação desfeita não existe na fila.

## Referências

ADR-0001, ADR-0003, ADR-0008, ADR-0017, ADR-0021; `docs/data-model.md#convenções`.
