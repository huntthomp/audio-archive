-- name: GetUnpublishedOutboxEvents :many
SELECT * FROM infra.outbox_events
WHERE status != 'published'
ORDER BY created_at;