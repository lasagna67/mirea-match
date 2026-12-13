-- +goose Up
CREATE INDEX IF NOT EXISTS chats_match_id_idx ON chats (match_id) WHERE match_id IS NOT NULL;

-- +goose Down
DROP INDEX IF EXISTS chats_match_id_idx;
