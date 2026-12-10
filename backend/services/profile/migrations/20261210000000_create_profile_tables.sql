-- +goose Up
CREATE TYPE profile_access_mode AS ENUM ('LINKS', 'MATCHES_ONLY');

CREATE TABLE profiles (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id uuid NOT NULL UNIQUE,
    first_name text NOT NULL,
    last_name text NOT NULL,
    academic_group text,
    course int,
    institute text,
    description text,
    image_s3_link text,
    resume_s3_link text,
    profile_access profile_access_mode NOT NULL DEFAULT 'MATCHES_ONLY',
    discovery_enabled boolean NOT NULL DEFAULT true,
    show_academic_group boolean NOT NULL DEFAULT false,
    discovery_paused boolean NOT NULL DEFAULT false,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE tags (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    title text NOT NULL,
    event_id uuid,
    origin text NOT NULL DEFAULT 'SYSTEM' CHECK (origin IN ('SYSTEM', 'USER')),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE goals (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    title text NOT NULL,
    event_id uuid,
    origin text NOT NULL DEFAULT 'SYSTEM' CHECK (origin IN ('SYSTEM', 'USER')),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX tags_global_title_idx ON tags (lower(btrim(title))) WHERE event_id IS NULL;
CREATE UNIQUE INDEX tags_event_title_idx ON tags (event_id, lower(btrim(title))) WHERE event_id IS NOT NULL;
CREATE UNIQUE INDEX goals_global_title_idx ON goals (lower(btrim(title))) WHERE event_id IS NULL;
CREATE UNIQUE INDEX goals_event_title_idx ON goals (event_id, lower(btrim(title))) WHERE event_id IS NOT NULL;

CREATE TABLE profile_tags (
    profile_id uuid NOT NULL REFERENCES profiles (id),
    tag_id uuid NOT NULL REFERENCES tags (id),
    position int NOT NULL DEFAULT 0,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (profile_id, tag_id)
);

CREATE TABLE profile_goals (
    profile_id uuid NOT NULL REFERENCES profiles (id),
    goal_id uuid NOT NULL REFERENCES goals (id),
    position int NOT NULL DEFAULT 0,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (profile_id, goal_id)
);

CREATE TABLE custom_tags (
    profile_id uuid NOT NULL REFERENCES profiles (id),
    event_id uuid NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (profile_id, event_id)
);

-- +goose Down
DROP TABLE custom_tags;
DROP TABLE profile_goals;
DROP TABLE profile_tags;
DROP TABLE goals;
DROP TABLE tags;
DROP TABLE profiles;
DROP TYPE profile_access_mode;
