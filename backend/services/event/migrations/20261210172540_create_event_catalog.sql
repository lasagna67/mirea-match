-- +goose Up
CREATE TABLE events (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    title text NOT NULL CHECK (char_length(title) BETWEEN 1 AND 120),
    description text NOT NULL CHECK (char_length(description) BETWEEN 1 AND 1500),
    date date NOT NULL,
    author_id uuid NOT NULL,
    author_name text NOT NULL CHECK (char_length(author_name) BETWEEN 1 AND 161),
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX events_date_id_idx ON events (date, id);
CREATE INDEX events_author_date_id_idx ON events (author_id, date, id);

CREATE TABLE event_members (
    event_id uuid NOT NULL REFERENCES events (id) ON DELETE CASCADE,
    user_id uuid NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (event_id, user_id)
);

CREATE INDEX event_members_user_event_idx ON event_members (user_id, event_id);

-- +goose Down
DROP TABLE event_members;
DROP TABLE events;
