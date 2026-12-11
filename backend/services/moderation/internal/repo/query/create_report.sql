INSERT INTO reports (
    reporter_id,
    reported_user_id,
    reason,
    description,
    status
)
VALUES ($1, $2, $3, $4, $5)
RETURNING
    id,
    reporter_id,
    reported_user_id,
    reason,
    description,
    status,
    created_at,
    updated_at;