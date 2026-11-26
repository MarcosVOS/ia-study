-- Invariant 8 is the "or" between two tables - one session in progress or one
-- preparation running - and no index reaches across both. So creating either one locks
-- the subject's row first and reads the two tables under that lock: two requests of the
-- same subject are then serialised by the row, and whichever loses the race finds what
-- the winner wrote. The indexes of migration 00007 are the second line, for a write that
-- somehow arrives without the lock.
-- name: LockUserSubject :one
SELECT id FROM subjects WHERE user_id = $1 AND id = $2 FOR UPDATE;

-- name: FindSubjectQuizInProgress :one
SELECT id, kind, requested_count, created_at FROM quizzes
WHERE subject_id = $1 AND status = 'in_progress';

-- name: FindSubjectQuizPreparation :one
SELECT id, subject_id, status, requested_count, created_at FROM quiz_preparations
WHERE subject_id = $1;

-- The notice of a preparation that ended without a session does not block the next one:
-- it is replaced by it, which is what "Tentar de novo" does (invariant 8, RF-22).
-- name: DeleteFinishedQuizPreparations :execrows
DELETE FROM quiz_preparations WHERE subject_id = $1 AND status <> 'running';

-- name: CreateQuizPreparation :exec
INSERT INTO quiz_preparations (id, subject_id, requested_count) VALUES ($1, $2, $3);

-- name: AddQuizPreparationDocuments :exec
INSERT INTO quiz_preparation_documents (quiz_preparation_id, document_id)
SELECT sqlc.arg(quiz_preparation_id), unnest(sqlc.arg(document_ids)::uuid[]);

-- Which of the chosen ids are ready PDFs of this subject. The use case compares what
-- comes back with what was asked for, so a PDF that is processing, refused, of another
-- subject or of nobody is one answer and not four (invariant 2).
-- name: UsableDocumentIDs :many
SELECT id FROM documents
WHERE subject_id = sqlc.arg(subject_id) AND status = 'ready'
  AND id = ANY(sqlc.arg(document_ids)::uuid[]);

-- name: QuizPreparationDocumentIDs :many
SELECT document_id FROM quiz_preparation_documents
WHERE quiz_preparation_id = $1 ORDER BY document_id;

-- The preparation of one student, locked until the transaction ends, so the status the
-- close reads is the status it refuses or removes. Another student's id and one nobody
-- has both come back as no row (RF-39).
-- name: LockUserQuizPreparation :one
SELECT p.id, p.subject_id, p.status, p.requested_count, p.created_at
FROM quiz_preparations p JOIN subjects s ON s.id = p.subject_id
WHERE s.user_id = $1 AND p.id = $2
FOR UPDATE OF p;

-- name: DeleteQuizPreparation :execrows
DELETE FROM quiz_preparations WHERE id = $1;
