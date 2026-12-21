-- +goose Up
CREATE TYPE booking_status AS ENUM(
    'pending',
    'expired',
    'confirmed',
    'canceled'
);

ALTER TABLE bookings
    ADD COLUMN status booking_status NOT NULL DEFAULT 'pending',
    ADD COLUMN expires_at TIMESTAMPTZ NOT NULL;

-- +goose Down
ALTER TABLE bookings
    DROP COLUMN expires_at,
    DROP COLUMN status;

DROP TYPE booking_status;

