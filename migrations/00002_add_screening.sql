-- +goose Up
CREATE EXTENSION IF NOT EXISTS btree_gist;

-- prettier-ignore
CREATE TABLE screenings(
    id INTEGER PRIMARY KEY GENERATED ALWAYS AS IDENTITY,
    movie_id INTEGER NOT NULL REFERENCES movies(id) ON DELETE CASCADE,
    room_id INTEGER NOT NULL REFERENCES rooms(id) ON DELETE CASCADE,
    starts_at TIMESTAMPTZ NOT NULL,
    ends_at TIMESTAMPTZ NOT NULL,
    CONSTRAINT check_screening_times CHECK (starts_at < ends_at),
    CONSTRAINT no_overlapping_screenings EXCLUDE USING gist(
        room_id WITH =, 
        tstzrange(starts_at, ends_at, '[)') WITH &&)
);

-- +goose Down
DROP TABLE screenings;

DROP EXTENSION IF EXISTS btree_gist CASCADE;

