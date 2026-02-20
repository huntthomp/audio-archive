-- name: CreateOutboxEvent :one
INSERT INTO infra.outbox_events (
    id,
    event_type,
    payload
) VALUES (
    $1, $2, $3
)
RETURNING *;