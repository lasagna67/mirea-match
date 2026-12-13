-- +goose Up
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

-- +goose Down
DROP TABLE goal_templates;
DROP TABLE tag_templates;
