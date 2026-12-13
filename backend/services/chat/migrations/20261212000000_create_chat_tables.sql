-- +goose Up
CREATE TYPE chat_type AS ENUM ('DIRECT', 'GROUP');

CREATE TABLE chats (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    type chat_type NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE chat_members (
    chat_id UUID REFERENCES chats(id),
    user_id UUID NOT NULL,
    joined_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    last_read_message_id UUID,
    PRIMARY KEY (chat_id, user_id)
);

CREATE TABLE messages (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    chat_id UUID NOT NULL REFERENCES chats(id),
    sender_id UUID NOT NULL,
    client_message_id UUID NOT NULL,
    reply_to_id UUID,
    text TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    FOREIGN KEY (chat_id, sender_id) REFERENCES chat_members(chat_id, user_id),
    UNIQUE (sender_id, client_message_id)
);

CREATE INDEX idx_messages_chat_id ON messages(chat_id, id DESC);
CREATE INDEX chats_match_id_idx ON chats (match_id) WHERE match_id IS NOT NULL;


-- +goose Down
DROP TABLE messages;
DROP TABLE chat_members;
DROP TABLE chats;
DROP TYPE chat_type;
DROP INDEX chats_match_id_idx;
