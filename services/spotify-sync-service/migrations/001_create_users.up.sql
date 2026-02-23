CREATE SCHEMA IF NOT EXISTS spotify_sync;

CREATE TABLE IF NOT EXISTS spotify_sync.users (
    id UUID PRIMARY KEY,
    spotify_user_id TEXT UNIQUE NOT NULL,
    account_status TEXT NOT NULL,
    last_history_update TIMESTAMPTZ NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);