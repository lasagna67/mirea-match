-- +goose Up
CREATE TYPE swipe_type AS ENUM ('LIKE', 'DISLIKE');
CREATE TYPE match_status AS ENUM ('CONFIRMED', 'CANCELED');

CREATE TABLE swipes (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    sender_id       uuid NOT NULL,
    receiver_id     uuid NOT NULL,
    type            swipe_type NOT NULL,
    created_at      timestamptz NOT NULL DEFAULT now(),
    -- For DISLIKE, updated_at is the start of the current seven-day window.
    updated_at      timestamptz NOT NULL DEFAULT now(),

    CONSTRAINT swipes_distinct_users CHECK (sender_id <> receiver_id),
    CONSTRAINT swipes_directed_pair_key UNIQUE (sender_id, receiver_id)
);

CREATE INDEX swipes_incoming_likes_idx ON swipes (receiver_id, created_at DESC, id DESC) WHERE type = 'LIKE';

CREATE TABLE matches (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    sender_id       uuid NOT NULL,
    receiver_id     uuid NOT NULL,
    status          match_status NOT NULL DEFAULT 'CONFIRMED',
    created_at      timestamptz NOT NULL DEFAULT now(),
    updated_at      timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT matches_distinct_users CHECK (sender_id <> receiver_id)
);

CREATE UNIQUE INDEX matches_pair_key ON matches (LEAST(sender_id, receiver_id), GREATEST(sender_id, receiver_id));
CREATE INDEX matches_confirmed_sender_idx ON matches (sender_id, created_at DESC, id DESC) WHERE status = 'CONFIRMED';
CREATE INDEX matches_confirmed_receiver_idx ON matches (receiver_id, created_at DESC, id DESC) WHERE status = 'CONFIRMED';

CREATE TABLE outbox (
    id              bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    match_id        uuid NOT NULL REFERENCES matches (id),
    event_type      text NOT NULL CHECK (event_type IN ('MATCH_CONFIRMED', 'MATCH_CANCELED')),
    payload         jsonb NOT NULL CHECK (jsonb_typeof(payload) = 'object'),
    created_at      timestamptz NOT NULL DEFAULT now(),
    published_at    timestamptz,
    CONSTRAINT outbox_match_event_key UNIQUE (match_id, event_type)
);

CREATE INDEX outbox_unpublished_idx ON outbox (id) WHERE published_at IS NULL;

-- +goose Down
DROP TABLE outbox;
DROP TABLE matches;
DROP TABLE swipes;
DROP TYPE match_status;
DROP TYPE swipe_type;
