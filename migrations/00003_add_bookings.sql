-- +goose Up
CREATE TABLE bookings(
    id INTEGER PRIMARY KEY GENERATED ALWAYS AS IDENTITY,
    screening_id INTEGER NOT NULL REFERENCES screenings(id),
    CONSTRAINT unique_booking_screening UNIQUE (id, screening_id)
);

CREATE TABLE booking_seats(
    booking_id INTEGER NOT NULL,
    screening_id INTEGER NOT NULL,
    row_number INTEGER NOT NULL,
    column_number INTEGER NOT NULL,
    CONSTRAINT unique_booking_seat_key PRIMARY KEY (screening_id, row_number, column_number),
    CONSTRAINT fk_booking_screening FOREIGN KEY (booking_id, screening_id) REFERENCES bookings(id, screening_id) ON DELETE CASCADE
);

-- +goose Down
DROP TABLE booking_seats;

DROP TABLE bookings;

