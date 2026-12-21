package postgres

import (
	"cinema/internal/entity"
	"cinema/pkg/postgres"
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

type BookingRepository struct {
	tm *postgres.TxManager
}

func NewBookingRepository(tm *postgres.TxManager) *BookingRepository {
	return &BookingRepository{tm: tm}
}

func (r *BookingRepository) Create(ctx context.Context, booking entity.Booking) (entity.Booking, error) {
	const insertNewBooking = `
		INSERT INTO bookings (screening_id, status, expires_at) 
		VALUES ($1, $2, $3) 
		RETURNING id;
	`
	const insertBookingSeats = `
		INSERT INTO booking_seats (booking_id, screening_id, row_number, column_number) 
		VALUES ($1, $2, $3, $4);
	`
	db := r.tm.ExtractExecutor(ctx)

	var bookingId int

	if err := db.QueryRow(ctx, insertNewBooking,
		booking.ScreeningId,
		booking.Status.GetValue(),
		booking.ExpiresAt,
	).Scan(&bookingId); err != nil {
		return entity.Booking{}, fmt.Errorf("insert new booking failed: %w", err)
	}

	for _, seat := range booking.Seats {
		_, err := db.Exec(
			ctx,
			insertBookingSeats,
			bookingId,
			booking.ScreeningId,
			seat.RowNumber,
			seat.ColumnNumber,
		)

		if err != nil {
			if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok {
				if pgErr.ConstraintName == "unique_booking_seat_key" {
					return entity.Booking{}, entity.ErrBookingSeatsTaken
				}
				if pgErr.ConstraintName == "fk_booking_screening" {
					return entity.Booking{}, entity.ErrBookingSeatsScreeningMismatch
				}
			}

			return entity.Booking{}, fmt.Errorf("insert booking seat failed: %w", err)
		}
	}
	booking.Id = bookingId

	return booking, nil

}

func (r BookingRepository) ExpireConflictingPendingBookingsBySeats(
	ctx context.Context,
	screeningId int,
	seats []entity.BookingSeat,
	now time.Time,
) error {
	const expireConflictingBookingsQuery = `
		UPDATE bookings
		SET status = 'expired'
		WHERE screening_id = $1
			AND status = 'pending'
			AND expires_at <= $4
			AND id IN (
				SELECT booking_id FROM booking_seats
				WHERE screening_id = $1
					AND (row_number, column_number) IN (
						SELECT * FROM unnest($2::int[], $3::int[])	
					)
			)
		RETURNING id;
	`
	const deleteExpiredBookingSeats = `
		DELETE FROM booking_seats
		WHERE screening_id = $1
			AND booking_id IN (
				SELECT * FROM unnest($2::int[])
			);
	`

	db := r.tm.ExtractExecutor(ctx)

	rows := []int{}
	columns := []int{}

	for _, bs := range seats {
		rows = append(rows, bs.RowNumber)
		columns = append(columns, bs.ColumnNumber)
	}

	queryRows, err := db.Query(
		ctx,
		expireConflictingBookingsQuery,
		screeningId,
		rows,
		columns,
		now,
	)

	if err != nil {
		return fmt.Errorf("expire conflicting bookings failed: %w", err)
	}

	expiredBookingIds, err := pgx.CollectRows(queryRows, pgx.RowTo[int64])
	if err != nil {
		return fmt.Errorf("collect expired booking ids failed: %w", err)
	}

	if len(expiredBookingIds) > 0 {
		if _, err := db.Exec(
			ctx,
			deleteExpiredBookingSeats,
			screeningId,
			expiredBookingIds,
		); err != nil {
			return fmt.Errorf("delete expired booking seats failed: %w", err)
		}
	}

	return nil
}

func (r BookingRepository) GetByIdForUpdate(ctx context.Context, id int) (entity.Booking, error) {
	const selectBooking = `
		SELECT id, screening_id, status, expires_at 
		FROM bookings
		WHERE id = $1
		FOR NO KEY UPDATE 
	`
	const selectBookingSeats = `
		SELECT row_number, column_number
		FROM booking_seats
		WHERE booking_id = $1
	`
	db := r.tm.ExtractExecutor(ctx)
	var booking entity.Booking
	var bookingStatus string

	err := db.QueryRow(ctx, selectBooking, id).Scan(
		&booking.Id,
		&booking.ScreeningId,
		&bookingStatus,
		&booking.ExpiresAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return entity.Booking{}, entity.ErrBookingNotFound
		}
		return entity.Booking{}, fmt.Errorf("select booking failed: %w", err)
	}
	booking.Status, err = entity.GetBookingStatusFromString(bookingStatus)
	if err != nil {
		return entity.Booking{}, err
	}

	queryRows, err := db.Query(ctx, selectBookingSeats, id)
	if err != nil {
		return entity.Booking{}, fmt.Errorf("select booking seats failed: %w", err)
	}
	defer queryRows.Close()

	for queryRows.Next() {
		var seat entity.BookingSeat
		if err := queryRows.Scan(&seat.RowNumber, &seat.ColumnNumber); err != nil {
			return entity.Booking{}, fmt.Errorf("select booking seats failed: %w", err)
		}
		booking.Seats = append(booking.Seats, seat)
	}

	if err := queryRows.Err(); err != nil {
		return entity.Booking{}, fmt.Errorf("select booking seats failed: %w", err)
	}

	return booking, nil

}
func (r BookingRepository) UpdatePendingBookingStatus(
	ctx context.Context,
	id int,
	newStatus entity.BookingStatus,
) error {
	const updateStatusQuery = `
		UPDATE bookings
		SET status = $2
		WHERE id = $1
			AND status = 'pending'
	`
	const deleteSeatsQuery = `
		DELETE FROM booking_seats
		WHERE booking_id = $1
	`
	if newStatus == entity.BookingStatusPending {
		return errors.New("booking tends to be already in pending")
	}

	db := r.tm.ExtractExecutor(ctx)

	tag, err := db.Exec(ctx, updateStatusQuery, id, newStatus.GetValue())
	if err != nil {
		return fmt.Errorf("update status failed: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return errors.New("booking status conflict")
	}

	if newStatus != entity.BookingStatusConfirmed {
		if _, err := db.Exec(ctx, deleteSeatsQuery, id); err != nil {
			return fmt.Errorf("delete booking seats failed: %w", err)
		}
	}

	return nil
}
