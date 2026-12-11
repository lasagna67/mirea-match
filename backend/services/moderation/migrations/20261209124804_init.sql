-- +goose Up
CREATE TYPE report_reason AS ENUM(
  'spam',
  'insult',
  'fake_profile',
  'inappropriate_content',
  'other'
);


CREATE TYPE report_status AS ENUM('open', 'in_review', 'resolved', 'dismissed');


CREATE TABLE
  reports (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid (),
    reporter_id UUID NOT NULL,
    reported_user_id UUID NOT NULL,
    reason report_reason NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    status report_status NOT NULL DEFAULT 'open',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT reports_no_self_report CHECK (reporter_id <> reported_user_id)
  );


CREATE INDEX idx_reports_created_at_id ON reports (created_at DESC, id DESC);


CREATE INDEX idx_reports_status_created_at_id ON reports (status, created_at DESC, id DESC);


-- +goose Down
DROP TABLE IF EXISTS reports;


DROP TYPE IF EXISTS report_status;


DROP TYPE IF EXISTS report_reason;
