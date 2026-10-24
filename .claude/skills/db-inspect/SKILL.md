---
name: db-inspect
description: Read-only inspection of the local PostgreSQL from compose.yaml with psql - list tables, describe schema, browse rows, and run the SELECT queries from backend/queries/. Use when the user asks to see, inspect, browse, or query data in the local database, check what a table holds, or run a named query like ListSubjects. Do NOT use to write data, seed, or run migrations.
---

# db-inspect

Look at the data in the local dev database. Read-only, always.

## Connect

The database is the `postgres` service in `compose.yaml`.

```bash
PGOPTIONS='-c default_transaction_read_only=on' \
  psql "postgresql://iastudy:iastudy@localhost:5432/iastudy" -v ON_ERROR_STOP=1 -X -c '<sql>'
```

- Always set `PGOPTIONS='-c default_transaction_read_only=on'`. The server then refuses any write, so a copied `DELETE` fails instead of deleting.
- No local `psql`: use `docker compose exec -T -e PGOPTIONS='-c default_transaction_read_only=on' postgres psql -U iastudy -d iastudy -v ON_ERROR_STOP=1 -X -c '<sql>'`.
- Connection refused: the container is down. Tell the user to run `docker compose up -d`; do not start it yourself.

## Schema source of truth

The real schema is `backend/migrations/` plus the live database (`\dt`, `\d <table>`). `docs/entities.mmd` is a conceptual map with Portuguese names, and most of its entities have no table yet. Map them like this, and confirm against `backend/migrations/` because new tables land there:

| entities.mmd | table |
|---|---|
| USUARIO | `users` |
| SESSAO | `sessions` |
| TOKEN_REDEFINICAO_SENHA | `password_reset_tokens` |
| DISCIPLINA | `subjects` |
| TEMA | `topics` |

An entity the user asks for that has no table in `backend/migrations/` is not migrated yet. Say so instead of guessing a table name.

A table that is in `backend/migrations/` but missing from `\dt` means the local database is behind: compare with `SELECT version_id FROM goose_db_version ORDER BY id DESC LIMIT 1;` and tell the user to apply the pending migrations. Do not apply them yourself.

## Common looks

- Tables: `\dt`
- Columns, indexes, FKs: `\d <table>`
- Rows: `SELECT * FROM <table> ORDER BY created_at DESC LIMIT 20;`
- Counts: `SELECT count(*) FROM <table>;`
- Wide rows: add `-x` for expanded output.

Always add `LIMIT` when browsing rows. Never print `password_hash` or `token_hash` values; select the other columns instead.

## Named queries

`backend/queries/*.sql` holds sqlc queries, each starting with `-- name: <Name> :<kind>`.

1. Find the block for the requested name; it ends at the next `-- name:` or end of file.
2. Replace the positional placeholders (a dollar sign followed by 1, 2, …) with the values the user gave, quoted as SQL literals. Missing values: ask, or look one up first (e.g. a `users.id` for `ListSubjects`).
3. Run it with the command above.

Only `SELECT` queries work. Writes (`INSERT`, `UPDATE`, `DELETE`) fail on the read-only transaction - report that and do not retry without the read-only option.
