CREATE TABLE IF NOT EXISTS artists (
    id   INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT    NOT NULL UNIQUE
);

CREATE TABLE IF NOT EXISTS genres (
    id   INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT    NOT NULL UNIQUE
);

CREATE TABLE IF NOT EXISTS songs (
    id              INTEGER PRIMARY KEY AUTOINCREMENT,
    title           TEXT    NOT NULL,
    artist_id       INTEGER REFERENCES artists(id),
    genre_id        INTEGER REFERENCES genres(id),
    difficulty      TEXT    NOT NULL DEFAULT '',
    has_music_score INTEGER NOT NULL DEFAULT 0,
    score_path      TEXT    NOT NULL DEFAULT '',
    has_midi_score  INTEGER NOT NULL DEFAULT 0,
    is_bassbuzz     INTEGER NOT NULL DEFAULT 0,
    learned         INTEGER NOT NULL DEFAULT 0,
    date_started    TEXT,
    date_learned    TEXT
);

CREATE INDEX IF NOT EXISTS idx_songs_artist_id  ON songs(artist_id);
CREATE INDEX IF NOT EXISTS idx_songs_learned     ON songs(learned);
CREATE INDEX IF NOT EXISTS idx_songs_difficulty  ON songs(difficulty);
