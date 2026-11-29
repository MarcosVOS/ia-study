-- The answer of one question of a session (item 0018): which option the student chose,
-- whether it was the key, and when. Columns as in docs/data-model.md#answers.
--
-- Three one-way doors of item 0018 are here, because each carries something the
-- application cannot: one answer per question of the session (invariant 14, RF-27), the
-- chosen option being one of the answered question's own (invariant 15), and the
-- correctness stored rather than derived, so a key corrected later never rewrites what
-- the student was told (RF-28).

-- +goose Up

CREATE TABLE answers (
  id uuid PRIMARY KEY,
  -- Invariant 14: one answer per question of the session, and RF-27: it does not change.
  -- A second confirmation of the same question is refused here, not by a check the
  -- service runs before writing, which two simultaneous requests both pass.
  quiz_question_id uuid NOT NULL UNIQUE,
  question_id uuid NOT NULL,
  option_id uuid NOT NULL,
  -- RF-28: options.is_answer_key of the chosen option, read when the answer is written.
  is_correct boolean NOT NULL,
  answered_at timestamptz NOT NULL,
  -- Invariant 15, both halves: the answer is to the question that row of the session
  -- presents, and the chosen option is one of that same question's options. Neither
  -- reaches a single column, which is why item 0017 left the two composite keys.
  CONSTRAINT answers_quiz_question_id_question_id_fkey
    FOREIGN KEY (quiz_question_id, question_id)
    REFERENCES quiz_questions (id, question_id) ON DELETE CASCADE,
  CONSTRAINT answers_question_id_option_id_fkey
    FOREIGN KEY (question_id, option_id)
    REFERENCES options (question_id, id) ON DELETE CASCADE
);
-- RF-37: the questions to redo are the ones whose most recent answer is wrong, read by
-- question and by when it was answered (item 0023).
CREATE INDEX answers_question_id_answered_at_idx ON answers (question_id, answered_at DESC);

-- +goose Down
DROP TABLE answers;
