CREATE SCHEMA spotify_data;

CREATE TABLE spotify_data.artists (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    spotify_id TEXT NOT NULL UNIQUE,
    name TEXT NOT NULL,
    image_url TEXT,
    followers INT,
    popularity INT,
    genres TEXT [],
    last_updated TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE spotify_data.artist_history (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    artist_id BIGINT NOT NULL REFERENCES spotify_data.artists(id),
    name TEXT NOT NULL,
    image_url TEXT,
    followers INT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE spotify_data.albums (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    spotify_id TEXT NOT NULL UNIQUE,
    name TEXT NOT NULL,
    image_url TEXT,
    release_date DATE,
    total_tracks INT NOT NULL,
    last_updated TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE spotify_data.tracks (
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

CREATE TABLE spotify_data.track_artist (
    track_id BIGINT NOT NULL REFERENCES spotify_data.tracks(id),
    artist_id BIGINT NOT NULL REFERENCES spotify_data.artists(id),
    position INT NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (track_id, artist_id)
);

CREATE TABLE spotify_data.album_artist (
    album_id BIGINT NOT NULL REFERENCES spotify_data.albums(id),
    artist_id BIGINT NOT NULL REFERENCES spotify_data.artists(id),
    position INT NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (album_id, artist_id)
);

CREATE SCHEMA user_history;

CREATE TABLE user_history.streams (
    user_id TEXT NOT NULL,
    track_id BIGINT NOT NULL REFERENCES spotify_data.tracks(id),
    played_at TIMESTAMPTZ NOT NULL,
    ms_played INT NOT NULL,
    PRIMARY KEY (user_id, played_at)
);

SELECT create_hypertable('user_history.streams', 'played_at');