-- name: UpdateUserSession :one
UPDATE users.sessions
SET
    refresh_token_hash = $1,
    ip_address = $2,
    user_agent = $3,
    expiration = $4,
    last_activity = NOW()
WHERE id = $5
RETURNING *;