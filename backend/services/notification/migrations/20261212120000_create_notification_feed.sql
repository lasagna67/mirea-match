-- +goose Up
CREATE TABLE notification_categories (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    code text NOT NULL UNIQUE CHECK (code ~ '^[a-zA-Z0-9][a-zA-Z0-9_-]{0,63}$'),
    title text NOT NULL
);

CREATE TABLE notifications (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    receiver_id uuid NOT NULL,
    category_id uuid NOT NULL REFERENCES notification_categories (id),
    title text NOT NULL CHECK (char_length(title) BETWEEN 1 AND 120),
    content text CHECK (char_length(content) <= 500),
    payload jsonb NOT NULL DEFAULT '{}'::jsonb CHECK (jsonb_typeof(payload) = 'object'),
    created_at timestamptz NOT NULL DEFAULT now(),
    read_at timestamptz CHECK (read_at >= created_at)
);

CREATE INDEX notifications_receiver_feed_idx
    ON notifications (receiver_id, created_at DESC, id DESC);

CREATE INDEX notifications_receiver_unread_idx
    ON notifications (receiver_id, created_at DESC, id DESC)
    WHERE read_at IS NULL;

-- +goose Down
DROP TABLE notifications;
DROP TABLE notification_categories;
