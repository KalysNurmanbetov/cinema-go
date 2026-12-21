package usecase

import (
	"cinema/internal/entity"
	"cmp"
	"context"
	"slices"
	"time"
)

type bookingRepository interface {
	Create(ctx context.Context, booking entity.Booking) (entity.Booking, error)
	ExpireConflictingPendingBookingsBySeats(ctx context.Context, screeningId int, seats []entity.BookingSeat, now time.Time) error
	GetByIdForUpdate(ctx context.Context, id int) (entity.Booking, error)
	UpdatePendingBookingStatus(ctx context.Context, id int, newStatus entity.BookingStatus) error
}

type CreateBookingInput struct {
	ScreeningId int
	Seats       []entity.BookingSeat
}

type BookingUsecase struct {
	tm    TxManager
	clock Clock
	repo  bookingRepository
}

func NewBookingUseCase(tm TxManager, clock Clock, r bookingRepository) *BookingUsecase {
	return &BookingUsecase{tm: tm, clock: clock, repo: r}
}

func (uc *BookingUsecase) Create(ctx context.Context, input CreateBookingInput) (entity.Booking, error) {
	if len(input.Seats) == 0 {
		return entity.Booking{}, entity.ErrBookingSeatsAreEmpty
	}

	now := uc.clock.Now()
	expiresAt := now.Add(entity.BookingDuration)

	slices.SortFunc(input.Seats, func(a, b entity.BookingSeat) int {
		rowCompare := cmp.Compare(a.RowNumber, b.RowNumber)
		if rowCompare == 0 {
			return cmp.Compare(a.ColumnNumber, b.ColumnNumber)
		}
		return rowCompare
	})

	booking := entity.Booking{
		ScreeningId: input.ScreeningId,
		Seats:       input.Seats,
		ExpiresAt:   expiresAt,
		Status:      entity.BookingStatusPending,
	}

	err := uc.tm.Do(ctx, func(txCtx context.Context) error {
		var err error

		err = uc.repo.ExpireConflictingPendingBookingsBySeats(
			txCtx,
			booking.ScreeningId,
			booking.Seats,
			now,
		)
		if err != nil {
			return err
		}

		booking, err = uc.repo.Create(txCtx, booking)

		return err
	})

	if err != nil {
		return entity.Booking{}, err
	}

	return booking, nil

}

func (us BookingUsecase) Confirm(ctx context.Context, id int) error {
	return us.transition(ctx, id, entity.BookingStatusConfirmed)
}

func (us BookingUsecase) Cancel(ctx context.Context, id int) error {
	return us.transition(ctx, id, entity.BookingStatusCanceled)
}

func (us *BookingUsecase) transition(ctx context.Context, id int, status entity.BookingStatus) error {
	now := us.clock.Now()
	expiredAfterPending := false

	if err := us.tm.Do(ctx, func(txCtx context.Context) error {
		booking, err := us.repo.GetByIdForUpdate(txCtx, id)

		if err != nil {
			return err
		}

		switch booking.Status {
		case entity.BookingStatusCanceled:
			return entity.ErrBookingAlreadyCanceled
		case entity.BookingStatusConfirmed:
			return entity.ErrBookingAlreadyConfirmed
		case entity.BookingStatusExpired:
			return entity.ErrBookingAlreadyExpired
		default:
			fallthrough
		case entity.BookingStatusPending:
			if !booking.ExpiresAt.After(now) {
				expiredAfterPending = true
				booking.Status = entity.BookingStatusExpired
			} else {
				booking.Status = status
			}
		}

		err = us.repo.UpdatePendingBookingStatus(txCtx, id, booking.Status)
		if err != nil {
			return err
		}
		return nil
	}); err != nil {
		return err
	}

	if expiredAfterPending {
		return entity.ErrBookingAlreadyExpired
	}
	return nil
}
