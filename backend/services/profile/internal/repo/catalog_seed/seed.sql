WITH seeded_tags AS (
    INSERT INTO tags (title, type, origin)
    SELECT title, 'SKILL', 'SYSTEM' FROM unnest($1::text[]) AS skills(title)
    UNION ALL
    SELECT title, 'INTEREST', 'SYSTEM' FROM unnest($2::text[]) AS interests(title)
    ON CONFLICT DO NOTHING
)
INSERT INTO goals (title, origin)
SELECT title, 'SYSTEM' FROM unnest($3::text[]) AS seed_goals(title)
ON CONFLICT DO NOTHING;
