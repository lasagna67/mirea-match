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
WHERE
    ($1::report_status IS NULL OR status = $1)
    AND (
        $2::timestamptz IS NULL
        OR (created_at, id) < ($2::timestamptz, $3::uuid)
    )
ORDER BY created_at DESC, id DESC
LIMIT $4;