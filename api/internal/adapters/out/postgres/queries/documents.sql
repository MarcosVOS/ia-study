-- name: CreateDocument :exec
INSERT INTO documents (id, subject_id, name) VALUES ($1, $2, $3);

-- The student's PDF, by the subject that holds it: another student's id answers no row,
-- exactly as an id nobody has (RF-39).
-- name: FindDocument :one
SELECT d.id, d.subject_id, d.name, d.status, d.rejection_reason, d.page_count, d.created_at
FROM documents d JOIN subjects s ON s.id = d.subject_id
WHERE s.user_id = $1 AND d.id = $2;

-- The worker's read: by id alone, because a job belongs to no student, and locked so the
-- terminal write and the job's completion are decided together (ADR-0008, rule 2).
-- name: LockDocument :one
SELECT id, subject_id, name, status, rejection_reason, page_count, created_at
FROM documents WHERE id = $1 FOR UPDATE;

-- One page of a subject's PDFs, in every status, ordered as in ListSubjects: the search
-- and the keyset position work the same way (RF-18, RF-19, ADR-0014). The join keeps the
-- page scoped to the owner even though the caller already checked the subject.
-- name: ListDocuments :many
SELECT d.id, d.subject_id, d.name, d.name_key, d.status, d.rejection_reason, d.page_count, d.created_at
FROM documents d JOIN subjects s ON s.id = d.subject_id
WHERE s.user_id = sqlc.arg(user_id)
  AND d.subject_id = sqlc.arg(subject_id)
  AND (d.name_key, d.id) > (sqlc.arg(after_name_key)::text, sqlc.arg(after_id)::uuid)
  AND NOT EXISTS (
    SELECT 1 FROM unnest(sqlc.arg(terms)::text[]) AS term
    WHERE strpos(d.name_key, immutable_unaccent(lower(term))) = 0
  )
ORDER BY d.name_key, d.id
LIMIT sqlc.arg(page_limit);

-- name: SetDocumentReady :exec
UPDATE documents SET status = 'ready', rejection_reason = NULL, page_count = $2 WHERE id = $1;

-- name: SetDocumentRejected :exec
UPDATE documents SET status = 'rejected', rejection_reason = $2, page_count = NULL WHERE id = $1;

-- name: DeleteDocumentPages :exec
DELETE FROM pages WHERE document_id = $1;

-- One statement for every page of the PDF: a 300-page PDF is one round trip, inside the
-- transaction that leaves it ready (invariant 19).
-- name: InsertPages :exec
INSERT INTO pages (id, document_id, number, text)
SELECT unnest(sqlc.arg(ids)::uuid[]), sqlc.arg(document_id), unnest(sqlc.arg(numbers)::int[]), unnest(sqlc.arg(texts)::text[]);

-- Invariant 4: the name is held by a processing or a ready PDF of the subject, with the
-- comparison of the generated column.
-- name: DocumentNameTaken :one
SELECT EXISTS (
  SELECT 1 FROM documents
  WHERE subject_id = sqlc.arg(subject_id) AND name_key = immutable_unaccent(lower(sqlc.arg(name)::text))
    AND status IN ('processing', 'ready')
);

-- The notice that a PDF changed, emitted inside the transaction that wrote the change, so
-- it reaches the API only if that transaction commits (ADR-0018, item 0012 door 1). The
-- join carries the owner, so the API filters the event by owner without a read of its own,
-- and the status is read from the row, so the payload cannot disagree with it.
-- name: NotifyDocumentUpdated :exec
SELECT pg_notify('events', json_build_object(
  'event', 'document.updated',
  'user_id', s.user_id,
  'data', json_build_object('id', d.id, 'subject_id', d.subject_id, 'status', d.status)
)::text)
FROM documents d JOIN subjects s ON s.id = d.subject_id
WHERE d.id = $1;

-- The delete of US-12: the row goes and `pages` follows it through the cascade of
-- migration 00006. One statement, scoped to the owner, so there is no window between
-- reading who owns the PDF and taking it away: another student's id, an id nobody has
-- and one already deleted all come back as no row deleted (RF-39), and two requests
-- racing each other are told apart by the row the DELETE removed.
-- name: DeleteUserDocument :execrows
DELETE FROM documents d
USING subjects s
WHERE d.subject_id = s.id AND s.user_id = $1 AND d.id = $2;

-- Every PDF of one student, for the job that removes their objects when the account is
-- deleted (RNF-23). Read inside the transaction that deletes the rows, before they go.
-- name: ListUserDocumentIDs :many
SELECT d.id FROM documents d JOIN subjects s ON s.id = d.subject_id WHERE s.user_id = $1;

-- Every PDF of one subject of the student, for the jobs that remove their objects when
-- the subject is deleted (US-09, RNF-23). Read inside the transaction that deletes the
-- subject, before the cascade takes them.
-- name: ListSubjectDocumentIDs :many
SELECT d.id FROM documents d JOIN subjects s ON s.id = d.subject_id
WHERE s.user_id = $1 AND d.subject_id = $2;

-- Which of these ids still have a PDF, for the periodic cleanup to tell an object its
-- PDF owns from one nobody can reach (ADR-0007, item 0015). It belongs to no student:
-- the sweep runs for the system.
-- name: ExistingDocumentIDs :many
SELECT id FROM documents WHERE id = ANY(sqlc.arg(ids)::uuid[]);
