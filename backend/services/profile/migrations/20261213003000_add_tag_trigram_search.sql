-- +goose Up
CREATE EXTENSION IF NOT EXISTS pg_trgm;
CREATE INDEX tags_title_trgm_idx ON tags USING gin (lower(title) gin_trgm_ops);

-- +goose Down
DROP INDEX tags_title_trgm_idx;
