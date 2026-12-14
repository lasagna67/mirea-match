-- Explicit dev-only migration; never include this directory in production migrations.
-- Passwords use Auth's PBKDF2-SHA256: 600000 iterations, 16-byte salt, 32-byte key.
-- +goose Up
CREATE TEMP TABLE seed_accounts (id uuid, email text, role text, password_hash text) ON COMMIT DROP;
INSERT INTO seed_accounts VALUES
('de000000-0000-4000-8000-000000000001', 'student1@dev.mirea.test', 'student', 'pbkdf2-sha256$600000$eda97ccfdba29fd3438d1031530c90d5$86b6ae695e51d1d57c758a0f42a4b41b281b2d3688be07d4ef3905045f83718c'),
('de000000-0000-4000-8000-000000000002', 'student2@dev.mirea.test', 'student', 'pbkdf2-sha256$600000$9e881ca05644768fb50967475c515259$1ee75430afbb375dd12b1ecb164916538a8b5a2c4b99a540de3608e4946fd96c'),
('de000000-0000-4000-8000-000000000003', 'student3@dev.mirea.test', 'student', 'pbkdf2-sha256$600000$072125584c4509d751654bf1249b4f35$98e9f016e80ced9b532afd3a3942b597f66db1b92e9a13c31b42bd8922c7c2f8'),
('de000000-0000-4000-8000-000000000004', 'student4@dev.mirea.test', 'student', 'pbkdf2-sha256$600000$58c3086db4c391b9b638c08e65d55aa1$5f452fdb417c10355ab38ee08f93de16346e5351968d178a70d0eb6b748a94d4'),
('de000000-0000-4000-8000-000000000005', 'student5@dev.mirea.test', 'student', 'pbkdf2-sha256$600000$1ee0207e8d91076fe998f2d411724b49$01bfb2fc952f694df1891fd4c31ad5cf3ad01a6cf90f34d1a09c745467c6f948'),
('de000000-0000-4000-8000-000000000006', 'teacher@dev.mirea.test', 'teacher', 'pbkdf2-sha256$600000$eea5c124aecc6a7e90a44137547a5fcb$cb32bd8f1e30487bcde1b7a2419aac360abb478eab54316769da5e70a4c12961'),
('de000000-0000-4000-8000-000000000007', 'admin@dev.mirea.test', 'admin', 'pbkdf2-sha256$600000$b4cba3d9fe5282db9e62d5a3c931f0d7$22ae884d4b8fee1886d3e7ba02edca355a2c78ae5588d7c1efb8d387aac12457');

INSERT INTO users (id, email, role, password_hash)
SELECT id, email, role, password_hash FROM seed_accounts
ON CONFLICT DO NOTHING;

-- Refuse UUID/email collisions rather than linking a profile to a different account.
-- +goose StatementBegin
DO $$
BEGIN
    IF EXISTS (
        SELECT 1 FROM seed_accounts s LEFT JOIN users u ON u.id = s.id
        WHERE u.id IS NULL OR lower(u.email) <> s.email OR u.role <> s.role
    ) THEN
        RAISE EXCEPTION 'Dev seed UUID/email/role collision: existing accounts were not changed';
    END IF;
END $$;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DO $$ BEGIN
    RAISE EXCEPTION 'Dev seed rollback is disabled to preserve user data';
END $$;
-- +goose StatementEnd
