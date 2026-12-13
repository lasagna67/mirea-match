-- +goose Up
ALTER TABLE events ADD COLUMN deleted_at TIMESTAMPTZ;
CREATE TABLE event_tags (
    event_id UUID NOT NULL REFERENCES events(id) ON DELETE CASCADE,
    tag_id UUID NOT NULL,
    PRIMARY KEY (event_id, tag_id)
);
CREATE INDEX event_tags_tag_event_idx ON event_tags(tag_id, event_id);

-- +goose Down
DROP TABLE event_tags;
ALTER TABLE events DROP COLUMN deleted_at;
