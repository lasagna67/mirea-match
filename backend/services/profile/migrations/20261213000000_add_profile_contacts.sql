-- +goose Up
ALTER TABLE profiles
    ADD COLUMN telegram text,
    ADD COLUMN portfolio_url text;

-- +goose Down
ALTER TABLE profiles
    DROP COLUMN portfolio_url,
    DROP COLUMN telegram;
