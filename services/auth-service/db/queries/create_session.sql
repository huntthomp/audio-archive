-- name: CreateUserSession :one
INSERT INTO users.sessions (
    id,
    user_id,
    refresh_token_hash,
    ip_address,
    user_agent,
    expiration
) VALUES (
    $1, $2, $3, $4, $5, $6
)
RETURNING *;