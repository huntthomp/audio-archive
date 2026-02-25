-- name: GetUsersByIds :many
SELECT * FROM users.spotify_credentials
WHERE user_id = ANY($1::uuid[]);