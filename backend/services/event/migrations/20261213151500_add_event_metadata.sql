-- +goose Up
ALTER TABLE events
    ADD COLUMN is_tag BOOLEAN NOT NULL DEFAULT false,
    ADD COLUMN updated_at TIMESTAMPTZ;

UPDATE events SET updated_at = created_at;

ALTER TABLE events ALTER COLUMN updated_at SET DEFAULT now();

-- +goose Down
ALTER TABLE events
    DROP COLUMN updated_at,
    DROP COLUMN is_tag;
