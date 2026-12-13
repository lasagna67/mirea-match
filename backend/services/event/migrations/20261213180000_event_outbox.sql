-- +goose Up
CREATE TABLE event_outbox (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    event_id UUID NOT NULL REFERENCES events(id) ON DELETE CASCADE,
    event_type TEXT NOT NULL,
    payload JSONB NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    published_at TIMESTAMPTZ,
    attempts INTEGER NOT NULL DEFAULT 0,
    next_attempt_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX event_outbox_created_unique ON event_outbox (event_id)
    WHERE event_type = 'event.created';
CREATE INDEX event_outbox_pending_idx ON event_outbox (next_attempt_at, created_at, id)
    WHERE published_at IS NULL;

-- +goose Down
DROP TABLE event_outbox;
