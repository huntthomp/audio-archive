CREATE TABLE IF NOT EXISTS spotify_sync.user_history (
    user_id UUID NOT NULL REFERENCES spotify_sync.users(id),
    track BIGINT NOT NULL REFERENCES spotify_data.tracks(id),
    ms_played INT NOT NULL,
    played_at TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (user_id, played_at)
);

SELECT create_hypertable('spotify_sync.user_history', 'played_at');

