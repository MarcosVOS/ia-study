-- The Document aggregate (ADR-0021): the PDFs of a subject and the text of their
-- pages. Columns as in docs/data-model.md. name_key reuses the immutable_unaccent
-- wrapper of migration 00005, so the comparison of a PDF name is the one of a
-- subject name (RF-18).

-- +goose Up
CREATE TABLE documents (
  id uuid PRIMARY KEY,
  subject_id uuid NOT NULL REFERENCES subjects (id) ON DELETE CASCADE,
  name text NOT NULL,
  name_key text NOT NULL GENERATED ALWAYS AS (immutable_unaccent(lower(name))) STORED,
  status text NOT NULL DEFAULT 'processing',
  rejection_reason text,
  page_count integer,
  created_at timestamptz NOT NULL DEFAULT now(),
  -- The uploaded filename, trimmed, as docs/data-model.md fixes it.
  CONSTRAINT documents_name_length CHECK (char_length(name) BETWEEN 1 AND 255),
  CONSTRAINT documents_name_trimmed CHECK (name = btrim(name)),
  CONSTRAINT documents_status CHECK (status IN ('processing', 'ready', 'rejected')),
  -- RF-14: the five reasons, and one exactly when the PDF is rejected.
  CONSTRAINT documents_rejection_reason CHECK (
    rejection_reason IN ('scanned', 'corrupted', 'password_protected', 'too_many_pages', 'processing_failed')),
  CONSTRAINT documents_rejection_reason_with_status CHECK (
    (status = 'rejected') = (rejection_reason IS NOT NULL)),
  -- RNF-07 and invariant 19: 1 to 300 pages, counted only on a ready PDF.
  CONSTRAINT documents_page_count CHECK (page_count BETWEEN 1 AND 300),
  CONSTRAINT documents_page_count_with_status CHECK (
    (status = 'ready') = (page_count IS NOT NULL))
);
-- Invariant 4: the name is taken only by a processing or a ready PDF, so a rejected
-- one frees it for a new upload.
CREATE UNIQUE INDEX documents_subject_id_name_key_key ON documents (subject_id, name_key)
  WHERE status IN ('processing', 'ready');
-- The order of the PDF list of T-06 with the id as the tie-breaker (ADR-0014).
CREATE INDEX documents_subject_id_name_key_id_idx ON documents (subject_id, name_key, id);

CREATE TABLE pages (
  id uuid PRIMARY KEY,
  document_id uuid NOT NULL REFERENCES documents (id) ON DELETE CASCADE,
  number integer NOT NULL,
  text text NOT NULL,
  -- Invariant 19: numbered from 1, each number once in a PDF.
  CONSTRAINT pages_number CHECK (number >= 1),
  CONSTRAINT pages_document_id_number_key UNIQUE (document_id, number)
);

-- +goose Down
DROP TABLE pages;
DROP TABLE documents;
