-- +goose Up
ALTER TABLE chats ADD COLUMN event_id UUID;

-- +goose Down
ALTER TABLE chats DROP COLUMN event_id;
