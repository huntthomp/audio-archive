CREATE TABLE IF NOT EXISTS users.sessions (
    id UUID PRIMARY KEY,
    user_id UUID NOT NULL REFERENCES users.users(id),
    refresh_token_hash TEXT NOT NULL UNIQUE,
    session_status TEXT NOT NULL DEFAULT 'active',
    ip_address TEXT NOT NULL,
    user_agent TEXT NOT NULL,
    expiration TIMESTAMPTZ NOT NULL,
    last_activity TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);