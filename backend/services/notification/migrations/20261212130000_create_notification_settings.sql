-- +goose Up
CREATE TABLE notification_settings (
    user_id uuid NOT NULL,
    category_id uuid NOT NULL REFERENCES notification_categories (id),
    is_enabled boolean NOT NULL,
    PRIMARY KEY (user_id, category_id)
);

INSERT INTO notification_categories (code, title) VALUES
    ('new_match', 'Новые мэтчи'),
    ('new_message', 'Новые сообщения'),
    ('new_event', 'Новые мероприятия')
ON CONFLICT (code) DO NOTHING;

-- +goose Down
DROP TABLE notification_settings;
-- Keep catalog entries because persisted notifications may reference them.
