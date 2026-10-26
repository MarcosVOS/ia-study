-- Accent-insensitive comparison of subject and PDF names (ADR-0001).

-- +goose Up
CREATE EXTENSION IF NOT EXISTS unaccent;

-- +goose Down
DROP EXTENSION IF EXISTS unaccent;
