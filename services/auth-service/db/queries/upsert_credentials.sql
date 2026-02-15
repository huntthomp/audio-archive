-- name: UpsertSpotifyCredentials :one
INSERT INTO
    users.spotify_credentials (user_id, refresh_token)
VALUES
    ($1, $2) ON CONFLICT (user_id) DO
UPDATE
SET
    refresh_token = EXCLUDED.refresh_token,
    last_updated = NOW() RETURNING *;