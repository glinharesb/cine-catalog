CREATE TABLE IF NOT EXISTS episodes (
    id           UUID PRIMARY KEY,
    title_id     UUID         NOT NULL REFERENCES titles(id) ON DELETE CASCADE,
    season       INT          NOT NULL CHECK (season >= 1),
    number       INT          NOT NULL CHECK (number >= 1),
    name         VARCHAR(500) NOT NULL,
    duration_min INT          NOT NULL DEFAULT 0 CHECK (duration_min >= 0),
    air_date     DATE         NOT NULL,
    created_at   TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    UNIQUE (title_id, season, number)
);

CREATE INDEX IF NOT EXISTS idx_episodes_title_season ON episodes(title_id, season);
