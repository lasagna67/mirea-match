-- +goose Up
ALTER TABLE tags
    ADD COLUMN type text NOT NULL DEFAULT 'INTEREST'
    CHECK (type IN ('INTEREST', 'SKILL'));

DROP INDEX tags_global_title_idx;
DROP INDEX tags_event_title_idx;
CREATE UNIQUE INDEX tags_global_title_idx ON tags (type, lower(btrim(title))) WHERE event_id IS NULL;
CREATE UNIQUE INDEX tags_event_title_idx ON tags (event_id, type, lower(btrim(title))) WHERE event_id IS NOT NULL;

-- +goose Down
DROP INDEX tags_global_title_idx;
DROP INDEX tags_event_title_idx;
CREATE UNIQUE INDEX tags_global_title_idx ON tags (lower(btrim(title))) WHERE event_id IS NULL;
CREATE UNIQUE INDEX tags_event_title_idx ON tags (event_id, lower(btrim(title))) WHERE event_id IS NOT NULL;

ALTER TABLE tags DROP COLUMN type;
