-- name: BatchUpdateSpotifyCredentials :exec
UPDATE users.spotify_credentials
SET
    access_token = updates.access_token,
    expires_in   = updates.expires_in,
    expires_at   = CASE
                       WHEN users.spotify_credentials.access_token != updates.access_token
                       THEN NOW() + updates.expires_in * INTERVAL '1 second'
                       ELSE users.spotify_credentials.expires_at
                   END,
    last_updated = NOW()
FROM (
    SELECT
        UNNEST(@user_ids::uuid[])     AS user_id,
        UNNEST(@access_tokens::text[]) AS access_token,
        UNNEST(@expires_in::int[])    AS expires_in
) AS updates
WHERE users.spotify_credentials.user_id = updates.user_id;