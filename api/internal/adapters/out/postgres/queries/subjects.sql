-- name: CreateSubject :exec
INSERT INTO subjects (id, user_id, name) VALUES ($1, $2, $3);

-- The counts of docs/api-map.md#recursos are read here and never stored, so they cannot
-- drift from the tables that hold the data.
-- name: FindSubject :one
SELECT s.id, s.user_id, s.name,
  (SELECT count(*) FROM documents d WHERE d.subject_id = s.id)::int AS document_count,
  (SELECT count(*) FROM quizzes z WHERE z.subject_id = s.id)::int AS quiz_count
FROM subjects s WHERE s.user_id = $1 AND s.id = $2;

-- name: RenameSubject :one
UPDATE subjects SET name = sqlc.arg(name) WHERE user_id = sqlc.arg(user_id) AND subjects.id = sqlc.arg(id)
RETURNING subjects.id, subjects.user_id, subjects.name,
  (SELECT count(*) FROM documents d WHERE d.subject_id = subjects.id)::int AS document_count,
  (SELECT count(*) FROM quizzes z WHERE z.subject_id = subjects.id)::int AS quiz_count;

-- One page of a student's subjects, in the order of RF-19 with the id as the
-- tie-breaker (ADR-0014). The keyset position is empty on the first page, and every
-- name_key is non-empty, so the same statement serves both. A term matches part of
-- name_key, normalised by the expression that generates the column, and every term must
-- appear (RF-18); strpos and not LIKE, so % and _ in a term match themselves.
-- name: ListSubjects :many
SELECT s.id, s.user_id, s.name, s.name_key,
  (SELECT count(*) FROM documents d WHERE d.subject_id = s.id AND d.status = 'ready')::int AS ready_document_count,
  -- True for both states that make "Nova sessão" open M-04: a session to finish and a
  -- session being prepared (RF-25).
  (EXISTS (SELECT 1 FROM quizzes z WHERE z.subject_id = s.id AND z.status = 'in_progress')
   OR EXISTS (SELECT 1 FROM quiz_preparations p WHERE p.subject_id = s.id AND p.status = 'running'))
   AS has_quiz_in_progress
FROM subjects s
WHERE s.user_id = sqlc.arg(user_id)
  AND (s.name_key, s.id) > (sqlc.arg(after_name_key)::text, sqlc.arg(after_id)::uuid)
  AND NOT EXISTS (
    SELECT 1 FROM unnest(sqlc.arg(terms)::text[]) AS term
    WHERE strpos(s.name_key, immutable_unaccent(lower(term))) = 0
  )
ORDER BY s.name_key, s.id
LIMIT sqlc.arg(page_limit);

-- The delete of US-09: the row goes and `documents`, and `pages` under them, follow it
-- through the cascades of migration 00006. One statement, scoped to the owner, so there
-- is no window between reading who owns the subject and taking it away: another
-- student's id, an id nobody has and one already deleted all come back as no row
-- deleted (RF-39), and two requests racing each other are told apart by the row the
-- DELETE removed.
-- name: DeleteUserSubject :execrows
DELETE FROM subjects WHERE user_id = $1 AND id = $2;
