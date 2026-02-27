CREATE TABLE IF NOT EXISTS titles (
    id           UUID PRIMARY KEY,
    title        VARCHAR(500)  NOT NULL,
    kind         VARCHAR(10)   NOT NULL CHECK (kind IN ('movie', 'series')),
    description  TEXT          NOT NULL DEFAULT '',
    release_year INT           NOT NULL,
    rating       DECIMAL(3,1)  NOT NULL DEFAULT 0 CHECK (rating >= 0 AND rating <= 10),
    duration_min INT           NOT NULL DEFAULT 0 CHECK (duration_min >= 0),
    created_at   TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
    updated_at   TIMESTAMPTZ   NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_titles_kind ON titles(kind);
CREATE INDEX IF NOT EXISTS idx_titles_release_year ON titles(release_year);
CREATE INDEX IF NOT EXISTS idx_titles_rating ON titles(rating DESC);
CREATE INDEX IF NOT EXISTS idx_titles_title_trgm ON titles USING gin(title gin_trgm_ops);
