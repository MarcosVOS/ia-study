-- Invariant 8 is the "or" between two tables - one session in progress or one
-- preparation running - and no index reaches across both. So creating either one locks
-- the subject's row first and reads the two tables under that lock: two requests of the
-- same subject are then serialised by the row, and whichever loses the race finds what
-- the winner wrote. The indexes of migration 00007 are the second line, for a write that
-- somehow arrives without the lock.
-- name: LockUserSubject :one
SELECT id FROM subjects WHERE user_id = $1 AND id = $2 FOR UPDATE;

-- The counts T-06, M-04 and M-05 show are the session's own, read from its rows and
-- never stored (docs/api-map.md#recursos). A reported question is neither answered nor
-- left to answer: the answer to it does not count (RF-36) and it never comes back to the
-- student (invariant 18), so what is left is counted here and not subtracted from the
-- questions.
-- name: FindSubjectQuizInProgress :one
SELECT z.id, z.kind, z.requested_count, z.created_at,
  (SELECT count(*) FROM quiz_questions qq WHERE qq.quiz_id = z.id)::int AS question_count,
  (SELECT count(*) FROM quiz_questions qq JOIN answers a ON a.quiz_question_id = qq.id
   WHERE qq.quiz_id = z.id
     AND NOT EXISTS (SELECT 1 FROM reports r WHERE r.question_id = qq.question_id))::int AS answered_count,
  (SELECT count(*) FROM quiz_questions qq
   WHERE qq.quiz_id = z.id
     AND NOT EXISTS (SELECT 1 FROM answers a WHERE a.quiz_question_id = qq.id)
     AND NOT EXISTS (SELECT 1 FROM reports r WHERE r.question_id = qq.question_id))::int AS remaining_count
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

-- A question is unseen when no session in progress holds it, nobody has answered it and
-- nobody has reported it (derived concept "questão inédita", invariant 18). Oldest
-- first, with the id as the tie-breaker, so the reuse is the same on every run.
-- name: UnseenQuestions :many
SELECT q.id, q.document_id, q.statement, q.explanation, q.cited_page_number, q.created_at
FROM questions q
WHERE q.document_id = ANY(sqlc.arg(document_ids)::uuid[])
  AND NOT EXISTS (
    SELECT 1 FROM quiz_questions qq JOIN quizzes z ON z.id = qq.quiz_id
    WHERE qq.question_id = q.id AND z.status = 'in_progress'
  )
  AND NOT EXISTS (SELECT 1 FROM answers a WHERE a.question_id = q.id)
  AND NOT EXISTS (SELECT 1 FROM reports r WHERE r.question_id = q.id)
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

-- The reads and writes of answering (item 0018).

-- One session of the student, with the name of its subject for the way back of T-09.
-- name: QuizDetail :one
SELECT z.id, z.kind, z.status, z.requested_count, z.created_at, s.id AS subject_id, s.name AS subject_name
FROM quizzes z JOIN subjects s ON s.id = z.subject_id
WHERE z.id = $1 AND s.user_id = $2;

-- The questions of a session in order, each with its answer when it has one, and with
-- the explanation and the citation only then: a question without an answer carries
-- neither, so nobody reads the key before answering (door 4).
-- name: QuizQuestionsOfQuiz :many
SELECT qq.id, qq.position, q.id AS question_id, q.statement,
  a.option_id, a.is_correct, a.answered_at,
  -- Invariant 18: a reported question stays in the session's rows and leaves the
  -- student's screen, the counts and the result (RF-36).
  EXISTS (SELECT 1 FROM reports r WHERE r.question_id = q.id) AS reported,
  -- Empty rather than null while the question has no answer: a.is_correct says which
  -- of the two it is, and the scan stays a plain string.
  (CASE WHEN a.id IS NULL THEN '' ELSE q.explanation END)::text AS explanation,
  (CASE WHEN a.id IS NULL THEN '' ELSE d.name END)::text AS document_name,
  (CASE WHEN a.id IS NULL THEN 0 ELSE q.cited_page_number END)::integer AS page_number,
  (CASE WHEN a.id IS NULL THEN NULL ELSE
    (SELECT o.id FROM options o WHERE o.question_id = q.id AND o.is_answer_key) END)::uuid AS answer_key_option_id
FROM quiz_questions qq
  JOIN questions q ON q.id = qq.question_id
  JOIN documents d ON d.id = q.document_id
  LEFT JOIN answers a ON a.quiz_question_id = qq.id
WHERE qq.quiz_id = $1
ORDER BY qq.position;

-- The options of the questions of a session, in label order. is_answer_key never leaves
-- here: the key reaches the student through the answer (door 4).
-- name: QuizQuestionOptions :many
SELECT qq.id AS quiz_question_id, o.id, o.label, o.text
FROM quiz_questions qq JOIN options o ON o.question_id = qq.question_id
WHERE qq.quiz_id = $1
ORDER BY qq.position, o.label;

-- Invariant 16: the state the answer is refused or accepted against is the one this
-- lock holds until the transaction ends.
-- name: LockQuizOfQuizQuestion :one
SELECT qq.quiz_id, qq.question_id, z.status
FROM quiz_questions qq
  JOIN quizzes z ON z.id = qq.quiz_id
  JOIN subjects s ON s.id = z.subject_id
WHERE qq.id = $1 AND s.user_id = $2
FOR UPDATE OF z;

-- Invariant 14: whether that question of the session already has an answer, which is
-- what tells "already answered" from "out of order" for the student (RF-27).
-- name: AnswerExists :one
SELECT EXISTS (SELECT 1 FROM answers WHERE quiz_question_id = $1);

-- RF-26: the questions are answered in order, so only the first without an answer may
-- be answered. A reported one is never that question: it left the session, so the one
-- after it is the first (invariant 18).
-- name: FirstUnansweredQuizQuestion :one
SELECT qq.id FROM quiz_questions qq
WHERE qq.quiz_id = $1
  AND NOT EXISTS (SELECT 1 FROM answers a WHERE a.quiz_question_id = qq.id)
  AND NOT EXISTS (SELECT 1 FROM reports r WHERE r.question_id = qq.question_id)
ORDER BY qq.position
LIMIT 1;

-- Invariant 15: the chosen option is one of the answered question's own, which the
-- composite key also carries; this is the 422 the student reads.
-- name: FindQuestionOption :one
SELECT is_answer_key FROM options WHERE question_id = $1 AND id = $2;

-- name: CreateAnswer :exec
INSERT INTO answers (id, quiz_question_id, question_id, option_id, is_correct, answered_at)
VALUES ($1, $2, $3, $4, $5, $6);

-- RF-30: the session concludes when no question of it is left without an answer, the
-- reported ones not counting, because they left the session (invariant 18). It runs in
-- the transaction that wrote the answer or the report, so the two never disagree.
-- name: CompleteQuizIfAnswered :execrows
UPDATE quizzes z SET status = 'completed', completed_at = now()
WHERE z.id = $1 AND z.status = 'in_progress'
  AND NOT EXISTS (
    SELECT 1 FROM quiz_questions qq
    WHERE qq.quiz_id = $1
      AND NOT EXISTS (SELECT 1 FROM answers a WHERE a.quiz_question_id = qq.id)
      AND NOT EXISTS (SELECT 1 FROM reports r WHERE r.question_id = qq.question_id)
  );

-- What a wrong answer is shown: the key, why it is the key, and the PDF and page it came
-- from (RF-29, US-15).
-- name: QuestionCorrection :one
SELECT o.id AS answer_key_option_id, q.explanation, d.name AS document_name, q.cited_page_number
FROM questions q
  JOIN documents d ON d.id = q.document_id
  JOIN options o ON o.question_id = q.id AND o.is_answer_key
WHERE q.id = $1;

-- The reads and writes of ending a session (item 0019).

-- Invariant 16 seen from the end: the status the end is refused or accepted against is
-- the one this lock holds until the transaction ends, so an answer arriving at the same
-- time waits and then reads what the end left.
-- name: LockQuiz :one
SELECT z.status
FROM quizzes z JOIN subjects s ON s.id = z.subject_id
WHERE z.id = $1 AND s.user_id = $2
FOR UPDATE OF z;

-- Whether the session has any answer, which is what tells a session that is completed
-- from one that is deleted (RF-32).
-- name: QuizHasAnswers :one
SELECT EXISTS (
  SELECT 1 FROM quiz_questions qq JOIN answers a ON a.quiz_question_id = qq.id
  WHERE qq.quiz_id = $1
);

-- RF-32: ending takes the questions with no answer out of the session, which is what
-- makes them unseen again - no session in progress holds them and they carry no answer.
-- name: DeleteUnansweredQuizQuestions :execrows
DELETE FROM quiz_questions qq
WHERE qq.quiz_id = $1
  AND NOT EXISTS (SELECT 1 FROM answers a WHERE a.quiz_question_id = qq.id);

-- name: CompleteQuiz :exec
UPDATE quizzes SET status = 'completed', completed_at = now() WHERE id = $1;

-- RF-32: a session ended with no answer at all is deleted, and its questions go with it
-- (docs/domain-model.md#exclusões).
-- name: DeleteQuiz :exec
DELETE FROM quizzes WHERE id = $1;

-- The reads and writes of reporting a question (item 0020).

-- Invariant 17: whether the question already carries a report, which is the 409 the
-- student reads. The unique column is the second line, for two reports racing.
-- name: ReportExists :one
SELECT EXISTS (SELECT 1 FROM reports WHERE question_id = $1);

-- name: CreateReport :exec
INSERT INTO reports (id, question_id, reason) VALUES ($1, $2, $3);

-- The reads and writes of apagar PDF (item 0021). Deleting a PDF takes its questions
-- down the cascade of migration 00007, and these are what leaves the sessions that held
-- them in a state a student can read (docs/sequence-diagrams.md#apagar-pdf-us-12).

-- The sessions that present a question of this PDF, read before the delete, because the
-- cascade is what takes the rows that join them. Invariant 2 keeps them all inside the
-- PDF's own subject; nothing here depends on that.
-- name: QuizIDsOfDocument :many
SELECT DISTINCT qq.quiz_id
FROM quiz_questions qq JOIN questions q ON q.id = qq.question_id
WHERE q.document_id = $1
ORDER BY qq.quiz_id;

-- Those sessions locked until the transaction ends, which is invariant 16 seen from
-- apagar PDF: an answer or a report arriving at the same time waits, so the counts the
-- outcome is decided on never read a write half way.
-- name: LockQuizzes :many
SELECT id FROM quizzes WHERE id = ANY(sqlc.arg(quiz_ids)::uuid[])
ORDER BY id
FOR UPDATE;

-- What the session still holds, after the cascade: its questions, how many of them are
-- still to answer - no answer and no report, the "questões que faltam" of the glossary -
-- and how many carry an answer. The three counts quiz.AfterDocumentDeleted decides on.
-- name: QuizAftermath :one
SELECT
  count(*)::int AS remaining,
  count(*) FILTER (
    WHERE NOT EXISTS (SELECT 1 FROM answers a WHERE a.quiz_question_id = qq.id)
      AND NOT EXISTS (SELECT 1 FROM reports r WHERE r.question_id = qq.question_id)
  )::int AS left_to_answer,
  count(*) FILTER (
    WHERE EXISTS (SELECT 1 FROM answers a WHERE a.quiz_question_id = qq.id)
  )::int AS answered
FROM quiz_questions qq WHERE qq.quiz_id = $1;

-- Invariant 11 after questions left the middle of a session: the positions that remain
-- become 1 to n, in the order they already had. One statement over the window function,
-- which passes through a position another row still holds - the unique index of
-- migration 00007 is DEFERRABLE INITIALLY DEFERRED for exactly this (door 3).
-- name: RenumberQuizQuestions :execrows
UPDATE quiz_questions qq SET position = ordered.rn
FROM (
  SELECT inner_qq.id, row_number() OVER (ORDER BY inner_qq.position) AS rn
  FROM quiz_questions inner_qq WHERE inner_qq.quiz_id = $1
) ordered
WHERE qq.id = ordered.id AND qq.position <> ordered.rn;

-- The read of the history (item 0022).

-- One page of a subject's sessions, newest first, by the index
-- quizzes (subject_id, created_at DESC, id DESC) (RF-19, RF-34, ADR-0014). The keyset
-- position is the created_at and the id of the last session of the previous page; the
-- first page passes infinity, which no row carries, so one statement serves both.
--
-- The two counts leave the reported questions out, and the answers to them with them: a
-- reported question counts for nothing, in the denominator or in the score (RF-36,
-- invariant 18).
-- name: ListQuizzes :many
SELECT z.id, z.kind, z.status, z.created_at,
  (SELECT count(*) FROM quiz_questions qq JOIN answers a ON a.quiz_question_id = qq.id
     WHERE qq.quiz_id = z.id
       AND NOT EXISTS (SELECT 1 FROM reports r WHERE r.question_id = qq.question_id)
  ) AS answered_count,
  (SELECT count(*) FROM quiz_questions qq JOIN answers a ON a.quiz_question_id = qq.id
     WHERE qq.quiz_id = z.id AND a.is_correct
       AND NOT EXISTS (SELECT 1 FROM reports r WHERE r.question_id = qq.question_id)
  ) AS correct_count
FROM quizzes z JOIN subjects s ON s.id = z.subject_id
WHERE s.user_id = sqlc.arg(user_id)
  AND z.subject_id = sqlc.arg(subject_id)
  AND (z.created_at, z.id) < (sqlc.arg(after_created_at)::timestamptz, sqlc.arg(after_id)::uuid)
ORDER BY z.created_at DESC, z.id DESC
LIMIT sqlc.arg(page_limit);
