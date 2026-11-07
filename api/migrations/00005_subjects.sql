-- The Subject aggregate (ADR-0021): the subjects of a student. Columns as in
-- docs/data-model.md. name_key is the name without case and accents, computed by the
-- database (ADR-0001): unaccent is STABLE, and a generated column and an index both
-- need an immutable expression, so it is wrapped.

-- +goose Up
-- +goose StatementBegin
CREATE FUNCTION immutable_unaccent(text) RETURNS text
  LANGUAGE sql IMMUTABLE PARALLEL SAFE STRICT AS
$$ SELECT unaccent('unaccent'::regdictionary, $1) $$;
-- +goose StatementEnd

CREATE TABLE subjects (
  id uuid PRIMARY KEY,
  user_id uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
  name text NOT NULL,
  name_key text NOT NULL GENERATED ALWAYS AS (immutable_unaccent(lower(name))) STORED,
  created_at timestamptz NOT NULL DEFAULT now(),
  -- Invariant 3: 1 to 100 characters, counted as characters, and not only spaces.
  CONSTRAINT subjects_name_length CHECK (char_length(name) BETWEEN 1 AND 100),
  CONSTRAINT subjects_name_trimmed CHECK (name = btrim(name)),
  CONSTRAINT subjects_user_id_name_key_key UNIQUE (user_id, name_key)
);
-- The order of T-05 with the id as the tie-breaker (ADR-0014, docs/data-model.md).
CREATE INDEX subjects_user_id_name_key_id_idx ON subjects (user_id, name_key, id);

-- +goose Down
DROP TABLE subjects;
DROP FUNCTION immutable_unaccent(text);
