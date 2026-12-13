-- +goose Up
-- +goose ENVSUB ON
WITH credentials AS (
    SELECT key::int AS account_number, value AS password_hash
    FROM jsonb_each_text('${USERSLOADSIM_HASHES}'::jsonb)
)
INSERT INTO users (id, email, password_hash, role)
SELECT ('7e2961ba-21e8-4547-a352-' || lpad(account_number::text, 12, '0'))::uuid,
       CASE WHEN account_number < 100
           THEN 'sim-clean-' || lpad(account_number::text, 2, '0') || '@example.test'
           ELSE 'sim-profile-' || lpad((account_number - 100)::text, 3, '0') || '@example.test'
       END,
       password_hash, 'student'
FROM credentials;
-- +goose ENVSUB OFF

-- +goose Down
DELETE FROM users
WHERE id::text IN (
    SELECT '7e2961ba-21e8-4547-a352-' || lpad(account_number::text, 12, '0')
    FROM (
        SELECT generate_series(1, 5)
        UNION ALL
        SELECT generate_series(101, 200)
    ) AS accounts(account_number)
);
