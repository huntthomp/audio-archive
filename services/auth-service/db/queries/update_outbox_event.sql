-- name: UpdateOutboxEvent :one
UPDATE infra.outbox_events
SET
    status = $1,
    retry_count = $2,
    last_attempt_at = $3,
    published_at = $4
WHERE
    id = $5
RETURNING *;