-- +goose Up
-- Keep historical rows intact while allowing only confirmations for new writes.
ALTER TABLE matches ADD CONSTRAINT matches_confirmed_only CHECK (status = 'CONFIRMED') NOT VALID;
ALTER TABLE outbox ADD CONSTRAINT outbox_confirmations_only CHECK (event_type = 'MATCH_CONFIRMED') NOT VALID;

-- +goose Down
ALTER TABLE outbox DROP CONSTRAINT outbox_confirmations_only;
ALTER TABLE matches DROP CONSTRAINT matches_confirmed_only;
