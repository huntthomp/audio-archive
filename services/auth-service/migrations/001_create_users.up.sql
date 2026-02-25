CREATE SCHEMA IF NOT EXISTS users;

CREATE TABLE IF NOT EXISTS users.users (
    id UUID PRIMARY KEY,
    spotify_user_id TEXT UNIQUE NOT NULL,
    display_name TEXT,
    profile_image_url TEXT,
    email TEXT,
    country TEXT,
    product TEXT,
    account_status TEXT NOT NULL DEFAULT 'active',
    last_login TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS users.spotify_credentials (
    user_id UUID PRIMARY KEY REFERENCES users.users(id),
    access_token TEXT NOT NULL,
    refresh_token TEXT NOT NULL,
    expires_in INT NOT NULL,
    expires_at TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    last_updated TIMESTAMPTZ NOT NULL DEFAULT NOW()
);