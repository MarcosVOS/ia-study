-- The report of one question (item 0020): what the student found wrong with it, and
-- when. Columns as in docs/data-model.md#reports.
--
-- Three one-way doors of item 0020 are here, because each carries something the
-- application cannot: one report per question (invariant 17), the report belonging to
-- the question itself rather than to the row of the session that presented it, so a
-- reported question never comes back (invariant 18), and the reason being one of three,
-- which is what the early signal of the PRD is read by.

-- +goose Up

CREATE TABLE reports (
  id uuid PRIMARY KEY,
  -- Invariant 17: one report per question, and RF-33: it cannot be undone. A second
  -- report of the same question is refused here, not by a check the service runs before
  -- writing, which two simultaneous requests both pass.
  --
  -- Invariant 18: the report is of the question, not of quiz_questions. Keyed by the row
  -- of the session, the same question would come back as unseen in the next one, because
  -- there the row is another.
  question_id uuid NOT NULL UNIQUE REFERENCES questions (id) ON DELETE CASCADE,
  reason text NOT NULL,
  -- RF-33 and the early signal of the PRD, which is read by reason.
  created_at timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT reports_reason CHECK (reason IN ('wrong_answer_key', 'out_of_material', 'confusing'))
);

-- +goose Down
DROP TABLE reports;
