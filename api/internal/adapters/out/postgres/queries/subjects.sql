-- name: CreateSubject :exec
INSERT INTO subjects (id, user_id, name) VALUES ($1, $2, $3);

-- name: FindSubject :one
SELECT id, user_id, name FROM subjects WHERE user_id = $1 AND id = $2;

-- name: RenameSubject :one
UPDATE subjects SET name = $3 WHERE user_id = $1 AND id = $2
RETURNING id, user_id, name;

-- One page of a student's subjects, in the order of RF-19 with the id as the
-- tie-breaker (ADR-0014). The keyset position is empty on the first page, and every
-- name_key is non-empty, so the same statement serves both. A term matches part of
-- name_key, normalised by the expression that generates the column, and every term must
-- appear (RF-18); strpos and not LIKE, so % and _ in a term match themselves.
-- name: ListSubjects :many
SELECT id, user_id, name, name_key FROM subjects
WHERE user_id = sqlc.arg(user_id)
  AND (name_key, id) > (sqlc.arg(after_name_key)::text, sqlc.arg(after_id)::uuid)
  AND NOT EXISTS (
    SELECT 1 FROM unnest(sqlc.arg(terms)::text[]) AS term
    WHERE strpos(name_key, immutable_unaccent(lower(term))) = 0
  )
ORDER BY name_key, id
LIMIT sqlc.arg(page_limit);
