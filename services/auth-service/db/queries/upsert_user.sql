-- name: UpsertUser :one
INSERT INTO
    users.users (
        id,
        spotify_user_id,
        display_name,
        profile_image_url,
        email,
        country,
        product,
        last_login
    )
VALUES
    ($1, $2, $3, $4, $5, $6, $7, $8) ON CONFLICT (spotify_user_id) DO
UPDATE
SET
    display_name = EXCLUDED.display_name,
    profile_image_url = EXCLUDED.profile_image_url,
    email = EXCLUDED.email,
    country = EXCLUDED.country,
    product = EXCLUDED.product,
    last_login = EXCLUDED.last_login
    RETURNING *;