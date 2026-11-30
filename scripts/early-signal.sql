-- The early signal of the PRD (docs/prd.md#sucesso): the proportion of reported
-- questions in the first sessions. Above about 20% the problem is in the generation of
-- the questions, not in the rest of the product, and improving it becomes the project.
--
-- The window is the first 10 sessions, which is when the PRD reviews the pilot. The
-- questions are counted once each, because one question may be presented by more than
-- one session, and the proportion is of questions, not of rows of a session.
--
-- Run it against the DEV database with:
--   make early-signal
--
-- It always answers exactly one row: with no session at all the counts are zero and the
-- proportion is null, which is "nothing to read yet" and not "zero reports".

WITH first_quizzes AS (
  SELECT id FROM quizzes ORDER BY created_at, id LIMIT 10
), presented AS (
  SELECT DISTINCT qq.question_id
  FROM quiz_questions qq JOIN first_quizzes z ON z.id = qq.quiz_id
)
SELECT
  (SELECT count(*) FROM first_quizzes)::int AS quizzes,
  count(*)::int AS questions,
  count(r.question_id)::int AS reported,
  round(100.0 * count(r.question_id) / nullif(count(*), 0), 1) AS reported_percent
FROM presented p LEFT JOIN reports r ON r.question_id = p.question_id;
