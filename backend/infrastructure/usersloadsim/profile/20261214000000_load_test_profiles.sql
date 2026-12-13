-- +goose Up
CREATE TEMP TABLE usersloadsim_profiles ON COMMIT DROP AS
WITH clean(account_number, first_name, last_name, institute, course, academic_group) AS (VALUES
    (1, 'Ирина', 'Соколова', 'ИИТ', 1, 'ИКБО-01-26'),
    (2, 'Максим', 'Белов', 'ИИТ', 2, 'ИКБО-02-25'),
    (3, 'Дарья', 'Крылова', 'ИКБ', 2, 'БСБО-01-25'),
    (4, 'Артём', 'Котов', 'ИРИ', 3, 'РСБО-01-24'),
    (5, 'Ксения', 'Мельникова', 'ИТУ', 4, 'УБО-01-23')
), examples(slot, institute, group_prefix, bio, interests, skills, goals) AS (VALUES
    (0, 'ИИТ', 'ИКБО',
        'Пишу небольшие сервисы на Go. По вечерам собираю друзей на настолки.',
        ARRAY['Программирование', 'Настольные игры'], ARRAY['Go', 'SQL'],
        ARRAY['Найти единомышленников по увлечениям', 'Вступить в студенческое объединение']),
    (1, 'ИИТ', 'ИКБО',
        'Делаю фронтенд для студенческих проектов и снимаю на плёнку.',
        ARRAY['Веб-разработка', 'Фотография'], ARRAY['TypeScript', 'Figma'],
        ARRAY['Найти новых друзей', 'Найти компанию на выходные']),
    (2, 'ИКБ', 'БСБО',
        'Разбираю задачки по безопасности. Ищу компанию для утренних пробежек.',
        ARRAY['Кибербезопасность', 'Бег'], ARRAY['Python', 'Docker'],
        ARRAY['Найти друзей на своём курсе']),
    (3, 'ИРИ', 'РСБО',
        'Собираю маленького робота для команды, люблю объяснять электронику новичкам.',
        ARRAY['Робототехника', 'Электроника'], ARRAY['Python', 'Обработка изображений'],
        ARRAY['Помочь первокурсникам адаптироваться', 'Вступить в студенческое объединение']),
    (4, 'ИТУ', 'УБО',
        'Помогаю с университетскими событиями, рисую афиши и люблю джаз.',
        ARRAY['Волонтёрство', 'Рисование', 'Джаз'], ARRAY['Figma', 'TypeScript'],
        ARRAY['Стать организатором студенческих мероприятий']),
    (5, 'ИИТ', 'ИКБО',
        'После пар работаю над игрой и люблю разбирать, как устроены базы данных.',
        ARRAY['Разработка игр', 'Настольные игры'], ARRAY['Go', 'PostgreSQL'],
        ARRAY['Найти единомышленников по увлечениям', 'Найти новых друзей']),
    (6, 'ИКБ', 'БСБО',
        'Автоматизирую учебные задачи, а в выходные гуляю и фотографирую.',
        ARRAY['Кибербезопасность', 'Фотография'], ARRAY['Docker', 'SQL'],
        ARRAY['Найти компанию для прогулок', 'Помочь первокурсникам адаптироваться']),
    (7, 'ИРИ', 'РСБО',
        'Пишу приложение для своей лаборатории и ищу людей для совместных проектов.',
        ARRAY['Мобильные приложения', 'Робототехника'], ARRAY['Kotlin', 'Python'],
        ARRAY['Вступить в студенческое объединение', 'Найти новых друзей'])
), candidates AS (
    SELECT number + 101 AS account_number,
           (ARRAY['Анна', 'Софья', 'Мария', 'Елена', 'Ксения',
                  'Илья', 'Никита', 'Павел', 'Денис', 'Артём'])[1 + number % 10] AS first_name,
           (ARRAY['Волков', 'Савин', 'Белов', 'Зорин', 'Орлов',
                  'Лебедев', 'Громов', 'Романов', 'Миронов', 'Крылов'])[1 + number / 10]
               || CASE WHEN number % 10 < 5 THEN 'а' ELSE '' END AS last_name,
           institute, 1 + (number + number / 8) % 6 AS course,
           group_prefix, bio, interests, skills, goals,
           CASE WHEN number % 3 = 0 THEN '@mirea_sim_' || (1 + number) END AS telegram
    FROM generate_series(0, 99) AS ids(number)
    JOIN examples ON slot = number % 8
), fixtures AS (
    SELECT clean.*, NULL::text AS bio, NULL::text[] AS interests, NULL::text[] AS skills,
           NULL::text[] AS goals, NULL::text AS telegram
    FROM clean
    UNION ALL
    SELECT account_number, first_name, last_name, institute, course,
           format('%s-%s-%s', group_prefix, lpad((1 + account_number % 9)::text, 2, '0'), 27 - course),
           bio, interests, skills, goals, telegram
    FROM candidates
)
SELECT ('7e2961ba-21e8-4547-a352-' || lpad(account_number::text, 12, '0'))::uuid AS user_id,
       fixtures.*
FROM fixtures;

INSERT INTO profiles (user_id, first_name, last_name, institute, course, academic_group,
                      description, telegram, portfolio_url, profile_access)
SELECT user_id, first_name, last_name, institute, course, academic_group, bio, telegram,
       CASE WHEN telegram IS NOT NULL THEN 'https://example.test/portfolio/sim-' || account_number END,
       CASE WHEN bio IS NOT NULL THEN 'LINKS'::profile_access_mode ELSE 'MATCHES_ONLY'::profile_access_mode END
FROM usersloadsim_profiles;

INSERT INTO profile_photos (profile_id, position, image_s3_link)
SELECT profiles.id, 1, '/Scream.jpg'
FROM profiles JOIN usersloadsim_profiles USING (user_id)
WHERE usersloadsim_profiles.bio IS NOT NULL;

CREATE TEMP VIEW usersloadsim_tags AS
SELECT user_id, 'INTEREST' AS type, unnest(interests) AS title FROM usersloadsim_profiles
UNION ALL
SELECT user_id, 'SKILL', unnest(skills) FROM usersloadsim_profiles;

INSERT INTO tags (title, type, origin)
SELECT DISTINCT title, type, 'SYSTEM' FROM usersloadsim_tags
ON CONFLICT DO NOTHING;

INSERT INTO goals (title, origin)
SELECT DISTINCT title, 'SYSTEM'
FROM usersloadsim_profiles CROSS JOIN LATERAL unnest(goals) AS goal(title)
ON CONFLICT DO NOTHING;

INSERT INTO profile_tags (profile_id, tag_id, position)
SELECT profiles.id, tags.id, row_number() OVER (PARTITION BY profiles.id ORDER BY fixture.type, fixture.title)
FROM usersloadsim_tags AS fixture
JOIN profiles USING (user_id)
JOIN tags ON tags.type = fixture.type AND tags.event_id IS NULL
    AND lower(btrim(tags.title)) = lower(btrim(fixture.title));

INSERT INTO profile_goals (profile_id, goal_id, position)
SELECT profiles.id, goals.id, fixture_goal.position
FROM usersloadsim_profiles AS fixture
JOIN profiles USING (user_id)
CROSS JOIN LATERAL unnest(fixture.goals) WITH ORDINALITY AS fixture_goal(title, position)
JOIN goals ON goals.event_id IS NULL AND lower(btrim(goals.title)) = lower(btrim(fixture_goal.title));

DROP VIEW usersloadsim_tags;

-- +goose Down
CREATE TEMP TABLE usersloadsim_delete ON COMMIT DROP AS
SELECT id, user_id FROM profiles
WHERE user_id::text IN (
    SELECT '7e2961ba-21e8-4547-a352-' || lpad(account_number::text, 12, '0')
    FROM (
        SELECT generate_series(1, 5)
        UNION ALL
        SELECT generate_series(101, 200)
    ) AS accounts(account_number)
);

DELETE FROM profile_tags WHERE profile_id IN (SELECT id FROM usersloadsim_delete);
DELETE FROM profile_goals WHERE profile_id IN (SELECT id FROM usersloadsim_delete);
DELETE FROM custom_tags WHERE profile_id IN (SELECT id FROM usersloadsim_delete);
DELETE FROM profile_blocks
WHERE blocker_user_id IN (SELECT user_id FROM usersloadsim_delete)
   OR blocked_user_id IN (SELECT user_id FROM usersloadsim_delete);
DELETE FROM profiles WHERE id IN (SELECT id FROM usersloadsim_delete);
