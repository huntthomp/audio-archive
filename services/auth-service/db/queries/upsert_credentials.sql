-- name: UpsertSpotifyCredentials :one
INSERT INTO
    users.spotify_credentials (user_id, access_token, refresh_token, expires_in, expires_at)
VALUES
    ($1, $2, $3, $4, $5) ON CONFLICT (user_id) DO
UPDATE
SET
    access_token = EXCLUDED.access_token,
    refresh_token = EXCLUDED.refresh_token,
    expires_in = EXCLUDED.expires_in,
    expires_at = EXCLUDED.expires_at,
    last_updated = NOW() RETURNING *;