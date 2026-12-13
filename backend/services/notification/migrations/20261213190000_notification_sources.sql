-- +goose Up
INSERT INTO notification_categories (code, title) VALUES
    ('new_like', 'Новые лайки'),
    ('match_cancelled', 'Отмена мэтча')
ON CONFLICT (code) DO NOTHING;

ALTER TABLE notifications
    ADD COLUMN source_event_id UUID,
    ADD CONSTRAINT notifications_source_unique UNIQUE (receiver_id, category_id, source_event_id);

-- +goose Down
ALTER TABLE notifications DROP COLUMN source_event_id;
-- Keep categories referenced by existing notifications and settings.
