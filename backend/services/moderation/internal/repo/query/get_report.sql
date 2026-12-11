SELECT
    id,
    reporter_id,
    reported_user_id,
    reason,
    description,
    status,
    created_at,
    updated_at
FROM reports
WHERE id = $1;