-- Explicit dev-only migration. Profile must have initialized its bundled catalog first.
-- +goose Up
CREATE TEMP TABLE seed_profiles (
    id uuid, user_id uuid, first_name text, last_name text,
    interest text, skill text, goal text
) ON COMMIT DROP;
INSERT INTO seed_profiles VALUES
('de100000-0000-4000-8000-000000000001', 'de000000-0000-4000-8000-000000000001', 'Анна', 'Смирнова', 'Программирование', 'Go', 'Найти новых друзей'),
('de100000-0000-4000-8000-000000000002', 'de000000-0000-4000-8000-000000000002', 'Мария', 'Соколова', 'Веб-разработка', 'TypeScript', 'Расширить круг общения'),
('de100000-0000-4000-8000-000000000003', 'de000000-0000-4000-8000-000000000003', 'Иван', 'Петров', 'Мобильные приложения', 'Kotlin', 'Познакомиться со студентами других институтов'),
('de100000-0000-4000-8000-000000000004', 'de000000-0000-4000-8000-000000000004', 'Дмитрий', 'Волков', 'Искусственный интеллект', 'Python', 'Найти единомышленников по увлечениям'),
('de100000-0000-4000-8000-000000000005', 'de000000-0000-4000-8000-000000000005', '', '', '', '', ''),
('de100000-0000-4000-8000-000000000006', 'de000000-0000-4000-8000-000000000006', 'Елена', 'Морозова', 'Робототехника', 'C++', 'Познакомиться со старшекурсниками'),
('de100000-0000-4000-8000-000000000007', 'de000000-0000-4000-8000-000000000007', 'Алексей', 'Орлов', 'Кибербезопасность', 'Rust', 'Найти друзей на своём курсе');

-- Use canonical catalog entries; a missing catalog is a setup error, not a partial seed.
-- +goose StatementBegin
DO $$
BEGIN
    IF EXISTS (
        SELECT 1 FROM seed_profiles s WHERE s.interest <> '' AND (
            NOT EXISTS (SELECT 1 FROM tags WHERE event_id IS NULL AND origin = 'SYSTEM' AND type = 'INTEREST' AND title = s.interest) OR
            NOT EXISTS (SELECT 1 FROM tags WHERE event_id IS NULL AND origin = 'SYSTEM' AND type = 'SKILL' AND title = s.skill) OR
            NOT EXISTS (SELECT 1 FROM goals WHERE event_id IS NULL AND origin = 'SYSTEM' AND title = s.goal)
        )
    ) THEN
        RAISE EXCEPTION 'Start Profile and wait for its bundled catalog before make seed-dev';
    END IF;
END $$;
-- +goose StatementEnd

-- Only attach tags, goals and photos to profiles inserted by this run.
CREATE TEMP TABLE seed_new_profiles ON COMMIT DROP AS
WITH inserted AS (
    INSERT INTO profiles (
        id, user_id, first_name, last_name, academic_group, course, institute,
        description, image_s3_link, profile_access
    )
    SELECT id, user_id, first_name, last_name,
        CASE WHEN interest <> '' THEN 'ИКБО-01-24' END,
        CASE WHEN interest <> '' THEN 2 END,
        CASE WHEN interest <> '' THEN 'Институт информационных технологий' END,
        CASE WHEN interest <> '' THEN 'Dev-анкета: ' || interest || ', ' || skill || '. ' || goal || '.' END,
        CASE WHEN interest <> '' THEN 'avatars/user-' || user_id || '/photo-dev-seed.jpg' END,
        'LINKS'::profile_access_mode
    FROM seed_profiles
    ON CONFLICT (user_id) DO NOTHING
    RETURNING id
)
SELECT s.* FROM seed_profiles s JOIN inserted i ON i.id = s.id;

INSERT INTO profile_tags (profile_id, tag_id, position)
SELECT s.id, t.id, CASE t.type WHEN 'INTEREST' THEN 0 ELSE 1 END
FROM seed_new_profiles s JOIN tags t ON t.event_id IS NULL AND t.origin = 'SYSTEM'
    AND ((t.type = 'INTEREST' AND t.title = s.interest) OR (t.type = 'SKILL' AND t.title = s.skill));

INSERT INTO profile_goals (profile_id, goal_id, position)
SELECT s.id, g.id, 0 FROM seed_new_profiles s
JOIN goals g ON g.event_id IS NULL AND g.origin = 'SYSTEM' AND g.title = s.goal;

INSERT INTO profile_photos (profile_id, position, image_s3_link)
SELECT id, 1, 'avatars/user-' || user_id || '/photo-dev-seed.jpg'
FROM seed_new_profiles WHERE interest <> '';

-- +goose Down
-- +goose StatementBegin
DO $$ BEGIN
    RAISE EXCEPTION 'Dev seed rollback is disabled to preserve user data';
END $$;
-- +goose StatementEnd
