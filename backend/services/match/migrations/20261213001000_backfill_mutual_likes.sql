-- +goose Up
WITH mutual_matches AS (
    INSERT INTO matches (sender_id, receiver_id, created_at)
    SELECT s.sender_id, s.receiver_id, GREATEST(s.created_at, reverse.created_at)
    FROM swipes s JOIN swipes reverse ON reverse.sender_id = s.receiver_id AND reverse.receiver_id = s.sender_id
    WHERE s.sender_id < s.receiver_id AND s.type = 'LIKE' AND reverse.type = 'LIKE'
    ON CONFLICT DO NOTHING
    RETURNING id, sender_id, receiver_id
)
INSERT INTO outbox (match_id, event_type, payload)
SELECT id, 'MATCH_CONFIRMED', jsonb_build_object('match_id', id, 'first_user_id', sender_id, 'second_user_id', receiver_id)
FROM mutual_matches;

-- +goose Down
-- The matches may already have published events or live chats.
SELECT 1;
