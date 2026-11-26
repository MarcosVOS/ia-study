-- Invariant 8 is the "or" between two tables - one session in progress or one
-- preparation running - and no index reaches across both. So creating either one locks
-- the subject's row first and reads the two tables under that lock: two requests of the
-- same subject are then serialised by the row, and whichever loses the race finds what
-- the winner wrote. The indexes of migration 00007 are the second line, for a write that
-- somehow arrives without the lock.
-- name: LockUserSubject :one
SELECT id FROM subjects WHERE user_id = $1 AND id = $2 FOR UPDATE;

-- The counts T-06, M-04 and M-05 show are the session's own, read from its rows and
-- never stored (docs/api-map.md#recursos). How many are answered and how many are left
-- also depend on answers and reports, which items 0018 and 0020 create; until then the
-- service answers 0 answered, in one place.
-- name: FindSubjectQuizInProgress :one
SELECT z.id, z.kind, z.requested_count, z.created_at,
  (SELECT count(*) FROM quiz_questions qq WHERE qq.quiz_id = z.id)::int AS question_count
FROM quizzes z WHERE z.subject_id = $1 AND z.status = 'in_progress';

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

-- The reads and writes of the worker of questions. It runs for no student, so these are
-- scoped by the preparation and by the PDFs it chose, never by an owner: the ownership
-- was decided when the preparation was created, and the row may have been deleted while
-- the job waited (ADR-0008 rule 2).

-- name: LockQuizPreparation :one
SELECT id, subject_id, status, requested_count, created_at FROM quiz_preparations
WHERE id = $1 FOR UPDATE;

-- name: SetQuizPreparationStatus :exec
UPDATE quiz_preparations SET status = $2 WHERE id = $1;

-- A question is unseen when no session in progress holds it (derived concept "questão
-- inédita"). The two other halves of that concept - no answer and no report - join this
-- NOT EXISTS in items 0018 and 0020, which create those tables. Oldest first, with the
-- id as the tie-breaker, so the reuse is the same on every run.
-- name: UnseenQuestions :many
SELECT q.id, q.document_id, q.statement, q.explanation, q.cited_page_number, q.created_at
FROM questions q
WHERE q.document_id = ANY(sqlc.arg(document_ids)::uuid[])
  AND NOT EXISTS (
    SELECT 1 FROM quiz_questions qq JOIN quizzes z ON z.id = qq.quiz_id
    WHERE qq.question_id = q.id AND z.status = 'in_progress'
  )
ORDER BY q.created_at, q.id
LIMIT sqlc.arg(question_limit);

-- name: QuestionStatements :many
SELECT statement FROM questions WHERE document_id = ANY(sqlc.arg(document_ids)::uuid[])
ORDER BY created_at, id;

-- The material of one call: the PDF's name and every page in order (ADR-0023).
-- name: DocumentMaterial :many
SELECT d.id AS document_id, d.name, p.number, p.text
FROM documents d JOIN pages p ON p.document_id = d.id
WHERE d.id = ANY(sqlc.arg(document_ids)::uuid[])
ORDER BY d.name, d.id, p.number;

-- name: CreateQuestion :exec
INSERT INTO questions (id, document_id, statement, explanation, cited_page_number)
VALUES ($1, $2, $3, $4, $5);

-- name: CreateOption :exec
INSERT INTO options (id, question_id, label, text, is_answer_key) VALUES ($1, $2, $3, $4, $5);

-- name: CreateQuiz :exec
INSERT INTO quizzes (id, subject_id, kind, requested_count, ai_model, ai_input_tokens, ai_output_tokens, ai_cost_usd)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8);

-- The questions of the session in their order, written from one array so the positions
-- are 1 to n with no gap and no repetition (invariant 11).
-- name: CreateQuizQuestions :exec
INSERT INTO quiz_questions (id, quiz_id, question_id, position)
SELECT uuidv7(), sqlc.arg(quiz_id), q.question_id, q.position
FROM unnest(sqlc.arg(question_ids)::uuid[]) WITH ORDINALITY AS q(question_id, position);

-- The event of ADR-0018 on the channel item 0012 opened: one channel for every kind, so
-- a kind added later needs no second LISTEN. The owner is read from the subject, because
-- a notification is delivered to the connections of one student.
-- name: NotifyQuizPreparationUpdated :exec
SELECT pg_notify('events', json_build_object(
  'event', 'quiz_preparation.updated',
  'user_id', s.user_id,
  'data', json_build_object('subject_id', s.id)
)::text)
FROM subjects s WHERE s.id = $1;
