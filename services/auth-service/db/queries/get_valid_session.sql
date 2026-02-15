-- name: GetValidSession :one
SELECT * FROM users.sessions
WHERE refresh_token_hash = $1
  AND session_status = 'active'
  AND expiration > NOW()
LIMIT 1;