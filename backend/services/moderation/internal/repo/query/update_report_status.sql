UPDATE reports
SET
    status = $1,
    updated_at = NOW()
WHERE
    id = $2
    AND status = $3
RETURNING
    id,
    reporter_id,
    reported_user_id,
    reason,
    description,
    status,
    created_at,
    updated_at;