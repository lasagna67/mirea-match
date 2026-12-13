-- +goose Up
INSERT INTO tags (id, title, type, origin)
SELECT id, title, type, 'SYSTEM' FROM tag_templates
ON CONFLICT (type, (lower(btrim(title)))) WHERE event_id IS NULL DO NOTHING;

INSERT INTO goals (id, title, origin)
SELECT id, title, 'SYSTEM' FROM goal_templates
ON CONFLICT ((lower(btrim(title)))) WHERE event_id IS NULL DO NOTHING;

DROP TABLE goal_templates;
DROP TABLE tag_templates;

-- +goose Down
CREATE TABLE tag_templates (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    title text NOT NULL,
    type text NOT NULL CHECK (type IN ('INTEREST', 'SKILL'))
);

CREATE UNIQUE INDEX tag_templates_type_title_idx ON tag_templates (type, lower(btrim(title)));

CREATE TABLE goal_templates (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    title text NOT NULL
);

CREATE UNIQUE INDEX goal_templates_title_idx ON goal_templates (lower(btrim(title)));

INSERT INTO tag_templates (id, title, type)
SELECT id, title, type FROM tags WHERE event_id IS NULL AND origin = 'SYSTEM';

INSERT INTO goal_templates (id, title)
SELECT id, title FROM goals WHERE event_id IS NULL AND origin = 'SYSTEM';
