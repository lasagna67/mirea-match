-- +goose Up
CREATE TABLE event_create_requests (
    author_id uuid NOT NULL,
    idempotency_key text NOT NULL CHECK (char_length(idempotency_key) BETWEEN 1 AND 128),
    payload_hash bytea NOT NULL,
    response jsonb NOT NULL,
    PRIMARY KEY (author_id, idempotency_key)
);

ALTER TABLE event_members ADD COLUMN id uuid NOT NULL DEFAULT gen_random_uuid() UNIQUE;
CREATE INDEX event_members_event_page_idx ON event_members (event_id, created_at, id);

-- +goose Down
DROP INDEX event_members_event_page_idx;
ALTER TABLE event_members DROP COLUMN id;
DROP TABLE event_create_requests;
