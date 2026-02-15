CREATE SCHEMA IF NOT EXISTS users;

CREATE TABLE IF NOT EXISTS users.users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    spotify_user_id TEXT UNIQUE NOT NULL,
    display_name TEXT,
    profile_image_url TEXT,
    email TEXT,
    country TEXT,
    product TEXT,
    account_status TEXT NOT NULL DEFAULT 'active',
    last_login TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS users.spotify_credentials (
    user_id UUID PRIMARY KEY REFERENCES users.users(id),
    refresh_token TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    last_updated TIMESTAMPTZ NOT NULL DEFAULT NOW()
);