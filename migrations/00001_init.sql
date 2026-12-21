-- +goose Up
CREATE TABLE movies(
    id BIGINT PRIMARY KEY GENERATED ALWAYS AS IDENTITY,
    title TEXT NOT NULL UNIQUE
);

CREATE TABLE rooms(
    id BIGINT PRIMARY KEY GENERATED ALWAYS AS IDENTITY,
    room_name TEXT NOT NULL,
    row_amount INTEGER NOT NULL CONSTRAINT check_row_range CHECK (row_amount >= 0 AND row_amount <= 10),
    column_amount INTEGER NOT NULL CONSTRAINT check_column_range CHECK (column_amount >= 0 AND column_amount <= 15)
);

-- +goose Down
DROP TABLE rooms;

DROP TABLE movies;
