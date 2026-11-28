-- The Quiz aggregate (ADR-0021): the preparation of a session, the questions generated
-- from a PDF with their options, and the session with its questions in order. Columns as
-- in docs/data-model.md.
--
-- Three indexes here are one-way doors of item 0017, because they are what carries an
-- invariant the application cannot: at most one preparation and one session in progress
-- per subject (invariant 8), and positions with no gap inside a session (invariant 11),
-- which has to stay deferred so apagar PDF can renumber (item 0021).

-- +goose Up

-- A question belongs to the PDF it was generated from, and its citation points at a page
-- of that same PDF: the composite foreign key is invariant 6, which no single column
-- reaches.
CREATE TABLE questions (
  id uuid PRIMARY KEY,
  document_id uuid NOT NULL REFERENCES documents (id) ON DELETE CASCADE,
  statement text NOT NULL,
  explanation text NOT NULL,
  cited_page_number integer NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT questions_statement_not_blank CHECK (btrim(statement) <> ''),
  CONSTRAINT questions_explanation_not_blank CHECK (btrim(explanation) <> ''),
  CONSTRAINT questions_cited_page_number CHECK (cited_page_number >= 1),
  CONSTRAINT questions_citation_in_the_same_document FOREIGN KEY (document_id, cited_page_number)
    REFERENCES pages (document_id, number) ON DELETE CASCADE
);
-- The questions of the chosen PDFs, which the preparation reads to reuse the unseen ones.
CREATE INDEX questions_document_id_created_at_id_idx ON questions (document_id, created_at, id);

-- Invariant 5: the label is one of four, each once in a question, so a question can hold
-- no fifth option; and at most one of them is the answer key.
CREATE TABLE options (
  id uuid PRIMARY KEY,
  question_id uuid NOT NULL REFERENCES questions (id) ON DELETE CASCADE,
  label text NOT NULL,
  text text NOT NULL,
  is_answer_key boolean NOT NULL DEFAULT false,
  CONSTRAINT options_label CHECK (label IN ('A', 'B', 'C', 'D')),
  CONSTRAINT options_text_not_blank CHECK (btrim(text) <> ''),
  CONSTRAINT options_question_id_label_key UNIQUE (question_id, label),
  -- For the composite foreign key of answers (item 0018): the chosen option is one of
  -- the answered question's own options (invariant 15).
  CONSTRAINT options_question_id_id_key UNIQUE (question_id, id)
);
CREATE UNIQUE INDEX options_question_id_answer_key_key ON options (question_id)
  WHERE is_answer_key;

-- One preparation per subject, in any state: the failed and exhausted notices occupy the
-- row until the student closes them, and the next preparation replaces it (invariant 8).
CREATE TABLE quiz_preparations (
  id uuid PRIMARY KEY,
  subject_id uuid NOT NULL REFERENCES subjects (id) ON DELETE CASCADE,
  status text NOT NULL DEFAULT 'running',
  requested_count smallint NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT quiz_preparations_status CHECK (status IN ('running', 'failed', 'exhausted')),
  CONSTRAINT quiz_preparations_requested_count CHECK (requested_count IN (5, 10, 20)),
  CONSTRAINT quiz_preparations_subject_id_key UNIQUE (subject_id)
);

-- The PDFs the student chose. Deleting either side takes the row, which is how a deleted
-- PDF leaves the choice (US-12).
CREATE TABLE quiz_preparation_documents (
  quiz_preparation_id uuid NOT NULL REFERENCES quiz_preparations (id) ON DELETE CASCADE,
  document_id uuid NOT NULL REFERENCES documents (id) ON DELETE CASCADE,
  PRIMARY KEY (quiz_preparation_id, document_id)
);
-- The other direction of the same pair, for the cascade of a deleted PDF.
CREATE INDEX quiz_preparation_documents_document_id_idx ON quiz_preparation_documents (document_id);

CREATE TABLE quizzes (
  id uuid PRIMARY KEY,
  subject_id uuid NOT NULL REFERENCES subjects (id) ON DELETE CASCADE,
  kind text NOT NULL,
  status text NOT NULL DEFAULT 'in_progress',
  requested_count smallint NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  completed_at timestamptz,
  ai_model text,
  ai_input_tokens integer,
  ai_output_tokens integer,
  ai_cost_usd numeric(10, 6),
  CONSTRAINT quizzes_kind CHECK (kind IN ('new', 'retry')),
  CONSTRAINT quizzes_status CHECK (status IN ('in_progress', 'completed')),
  CONSTRAINT quizzes_requested_count CHECK (requested_count IN (5, 10, 20)),
  CONSTRAINT quizzes_completed_at_with_status CHECK (
    (status = 'completed') = (completed_at IS NOT NULL)),
  -- The four columns of ADR-0015 move together: a preparation that called a provider has
  -- all four, and one that only reused questions the PDFs already had called nobody and
  -- has none of them (item 0017).
  CONSTRAINT quizzes_ai_usage_moves_together CHECK (
    num_nulls(ai_model, ai_input_tokens, ai_output_tokens, ai_cost_usd) IN (0, 4)),
  CONSTRAINT quizzes_ai_usage_only_on_new CHECK (kind = 'new' OR ai_model IS NULL),
  CONSTRAINT quizzes_ai_tokens CHECK (
    ai_input_tokens >= 0 AND ai_output_tokens >= 0 AND ai_cost_usd >= 0)
);
-- Invariant 8: one session in progress per subject. A completed one does not occupy it.
CREATE UNIQUE INDEX quizzes_subject_id_in_progress_key ON quizzes (subject_id)
  WHERE status = 'in_progress';
-- The history of T-11, newest first (RF-19, RF-34).
CREATE INDEX quizzes_subject_id_created_at_id_idx ON quizzes (subject_id, created_at DESC, id DESC);

CREATE TABLE quiz_questions (
  id uuid PRIMARY KEY,
  quiz_id uuid NOT NULL REFERENCES quizzes (id) ON DELETE CASCADE,
  question_id uuid NOT NULL REFERENCES questions (id) ON DELETE CASCADE,
  position smallint NOT NULL,
  -- Invariant 10: a session holds 1 to 20 questions.
  CONSTRAINT quiz_questions_position CHECK (position BETWEEN 1 AND 20),
  -- Invariant 11: the positions of a session have no repetition, checked only at the end
  -- of the transaction so apagar PDF can renumber by moving rows through a position that
  -- is still occupied (item 0021).
  CONSTRAINT quiz_questions_quiz_id_position_key UNIQUE (quiz_id, position)
    DEFERRABLE INITIALLY DEFERRED,
  -- A question appears once in a session.
  CONSTRAINT quiz_questions_quiz_id_question_id_key UNIQUE (quiz_id, question_id),
  -- For the composite foreign key of answers (item 0018): the answer is to the question
  -- that this row of the session presents (invariant 15).
  CONSTRAINT quiz_questions_id_question_id_key UNIQUE (id, question_id)
);
-- The questions of a session in their order, and the other direction for the cascade of a
-- deleted PDF.
CREATE INDEX quiz_questions_question_id_idx ON quiz_questions (question_id);

-- +goose Down
DROP TABLE quiz_questions;
DROP TABLE quizzes;
DROP TABLE quiz_preparation_documents;
DROP TABLE quiz_preparations;
DROP TABLE options;
DROP TABLE questions;
