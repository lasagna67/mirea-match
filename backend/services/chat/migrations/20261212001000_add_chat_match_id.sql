-- +goose Up
ALTER TABLE chats ADD COLUMN match_id UUID;

-- +goose Down
ALTER TABLE chats DROP COLUMN match_id;
