-- +goose Up
ALTER TABLE event_members
    ADD COLUMN status text NOT NULL DEFAULT 'JOINED'
    CHECK (status IN ('JOINED', 'REJECTED'));

-- +goose Down
DELETE FROM event_members WHERE status = 'REJECTED';
ALTER TABLE event_members DROP COLUMN status;
