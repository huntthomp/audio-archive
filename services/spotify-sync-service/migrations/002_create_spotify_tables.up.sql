CREATE SCHEMA IF NOT EXISTS spotify_data;

CREATE TABLE IF NOT EXISTS spotify_data.artists(
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    spotify_id TEXT NOT NULL UNIQUE,
    name TEXT NOT NULL,
    image_url TEXT,
    genres TEXT [],
    last_updated TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS spotify_data.albums(
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    spotify_id TEXT NOT NULL UNIQUE,
    name TEXT NOT NULL,
    image_url TEXT,
    release_date TEXT NOT NULL,
    total_tracks INT NOT NULL,
    last_updated TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS spotify_data.tracks(
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    spotify_id TEXT NOT NULL UNIQUE,
    name TEXT NOT NULL,
    album_id BIGINT NOT NULL REFERENCES spotify_data.albums(id),
    duration_ms INT NOT NULL,
    track_number INT NOT NULL,
    disk_number INT NOT NULL,
    last_updated TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Table to track changes in an artist's name and profile image
-- Followers not included due to Spotify's new Feb 2026 API 
-- changes removing followers field
CREATE TABLE IF NOT EXISTS spotify_data.artist_history (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    artist_id BIGINT NOT NULL REFERENCES spotify_data.artists(id),
    name TEXT NOT NULL,
    image_url TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Relational tables
CREATE TABLE IF NOT EXISTS spotify_data.track_artist (
    track_id BIGINT NOT NULL REFERENCES spotify_data.tracks(id),
    artist_id BIGINT NOT NULL REFERENCES spotify_data.artists(id),
    position INT NOT NULL DEFAULT 0,
    last_updated TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (track_id, artist_id)
);

CREATE TABLE IF NOT EXISTS spotify_data.album_artist (
    album_id BIGINT NOT NULL REFERENCES spotify_data.albums(id),
    artist_id BIGINT NOT NULL REFERENCES spotify_data.artists(id),
    position INT NOT NULL DEFAULT 0,
    last_updated TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (album_id, artist_id)
);