CREATE TABLE IF NOT EXISTS title_genres (
    title_id UUID NOT NULL REFERENCES titles(id) ON DELETE CASCADE,
    genre_id UUID NOT NULL REFERENCES genres(id) ON DELETE CASCADE,
    PRIMARY KEY (title_id, genre_id)
);

CREATE INDEX IF NOT EXISTS idx_title_genres_genre ON title_genres(genre_id);
