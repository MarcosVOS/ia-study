-- The password reset links of the User aggregate (item 0007, ADR-0006). Columns as in
-- docs/data-model.md. The token and its expiry are written by the worker when it sends the email.

-- +goose Up
CREATE TABLE password_resets (
  id uuid PRIMARY KEY,
  user_id uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
  token_hash bytea,
  expires_at timestamptz,
  used_at timestamptz,
  created_at timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT password_resets_token_hash_key UNIQUE (token_hash),
  CONSTRAINT password_resets_token_expiry_check CHECK ((token_hash IS NULL) = (expires_at IS NULL))
);
CREATE INDEX password_resets_user_id_created_at_idx ON password_resets (user_id, created_at);

-- +goose Down
DROP TABLE password_resets;
