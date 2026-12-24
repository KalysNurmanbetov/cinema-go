package usecase_test

import (
	"cinema/internal/entity"
	"cinema/internal/usecase"
	"context"
	"errors"
	"slices"
	"testing"
	"time"
)

type txKey struct{}

type mockTxManager struct{}

func (mockTxManager) Do(ctx context.Context, fn func(txCtx context.Context) error) error {
	return fn(context.WithValue(ctx, txKey{}, true))
}

type mockClock struct {
}

var systemNow = time.Date(2026, time.January, 1, 10, 0, 0, 0, time.UTC)

func (c mockClock) Now() time.Time {
	return systemNow
}

type mockRepo struct {
	calls []string

	expireCtx        context.Context
	expireScreenigId int
	expireSeats      []entity.BookingSeat
	expireErr        error

	createCtx context.Context
	createdId int

	getByIdCtx     context.Context
	getByIdBooking entity.Booking
	getByIdErr     error

	updateStatusCtx context.Context
	updatedStatus   entity.BookingStatus
}

const (
	GET_BY_ID_REPO_CALL     = "get by id"
	CREATE_REPO_CALL        = "create"
	EXPIRE_REPO_CALL        = "expire"
	UPDATE_STATUS_REPO_CALL = "update status"
)

func (r *mockRepo) Create(ctx context.Context, booking entity.Booking) (entity.Booking, error) {
	r.calls = append(r.calls, CREATE_REPO_CALL)
	r.createCtx = ctx
	booking.Id = r.createdId
	return booking, nil
}

func (r *mockRepo) ExpireConflictingPendingBookingsBySeats(
	ctx context.Context,
	screeningId int,
	seats []entity.BookingSeat,
	now time.Time,
) error {
	r.calls = append(r.calls, EXPIRE_REPO_CALL)
	r.expireCtx = ctx
	r.expireScreenigId = screeningId
	r.expireSeats = slices.Clone(seats)
	return r.expireErr
}

func (r *mockRepo) GetByIdForUpdate(ctx context.Context, id int) (entity.Booking, error) {
	r.calls = append(r.calls, GET_BY_ID_REPO_CALL)
	r.getByIdCtx = ctx
	return r.getByIdBooking, r.getByIdErr
}

func (r *mockRepo) UpdatePendingBookingStatus(ctx context.Context, id int, newStatus entity.BookingStatus) error {
	r.calls = append(r.calls, UPDATE_STATUS_REPO_CALL)
	r.updateStatusCtx = ctx
	r.updatedStatus = newStatus
	return nil
}

/** Tests */

func TestCreate_ExpiresConflictBeforeCreate(t *testing.T) {
	repo := &mockRepo{createdId: 42}
	uc := usecase.NewBookingUseCase(mockTxManager{}, mockClock{}, repo)
	screeningId := 7

	b, err := uc.Create(t.Context(), usecase.CreateBookingInput{
		ScreeningId: screeningId,
		Seats: []entity.BookingSeat{
			{RowNumber: 2, ColumnNumber: 1},
			{RowNumber: 1, ColumnNumber: 3},
			{RowNumber: 1, ColumnNumber: 2},
		},
	})
	if err != nil {
		t.Fatalf("unexepected error: %v", err)
	}

	if !slices.Equal(repo.calls, []string{EXPIRE_REPO_CALL, CREATE_REPO_CALL}) {
		t.Fatalf("calls = %v, want [expire create]", repo.calls)
	}

	if repo.expireScreenigId != screeningId {
		t.Fatalf("expire got screeningId %d, want %d", repo.expireScreenigId, screeningId)
	}

	want := []entity.BookingSeat{
		{RowNumber: 1, ColumnNumber: 2},
		{RowNumber: 1, ColumnNumber: 3},
		{RowNumber: 2, ColumnNumber: 1}}
	if !slices.Equal(repo.expireSeats, want) {
		t.Errorf("expire steas = %v, want %v", repo.expireSeats, want)
	}

	if repo.expireCtx.Value(txKey{}) == nil || repo.createCtx.Value(txKey{}) == nil {
		t.Errorf("repo calls must receieve txCtx")
	}

	if b.Id != repo.createdId {
		t.Errorf("create id = %v, want %v", b.Id, repo.createdId)
	}
}

func TestCreate_ExpireError_StopsBeforeCreate(t *testing.T) {
	expireErr := errors.New("boom")
	repo := &mockRepo{expireErr: expireErr}
	uc := usecase.NewBookingUseCase(mockTxManager{}, mockClock{}, repo)

	_, err := uc.Create(t.Context(), usecase.CreateBookingInput{
		ScreeningId: 7,
		Seats: []entity.BookingSeat{
			{RowNumber: 2, ColumnNumber: 1},
			{RowNumber: 1, ColumnNumber: 3},
			{RowNumber: 1, ColumnNumber: 2},
		},
	})

	if !errors.Is(err, expireErr) {
		t.Fatalf("err = %v, want %v", err, expireErr)
	}

	if !slices.Equal(repo.calls, []string{EXPIRE_REPO_CALL}) {
		t.Fatalf("calls = %v, want only [expire]", repo.calls)
	}
}

func TestTransition(t *testing.T) {
	var (
		beforeNow = systemNow.Add(-time.Minute)
		afterNow  = systemNow.Add(time.Minute)
		id        = 42

		confirm = (*usecase.BookingUsecase).Confirm
		cancel  = (*usecase.BookingUsecase).Cancel

		noStatusChanged = entity.BookingStatus{}
	)

	tests := []struct {
		name       string
		status     entity.BookingStatus
		expiresAt  time.Time
		action     func(*usecase.BookingUsecase, context.Context, int) error
		wantErr    error
		wantStatus entity.BookingStatus
	}{
		{"confirm pending booking", entity.BookingStatusPending, afterNow, confirm, nil, entity.BookingStatusConfirmed},
		{"confirm pending booking that expired", entity.BookingStatusPending, beforeNow, confirm, entity.ErrBookingAlreadyExpired, entity.BookingStatusExpired},
		{"confirm pending booking at expiring date", entity.BookingStatusPending, systemNow, confirm, entity.ErrBookingAlreadyExpired, entity.BookingStatusExpired},
		{"confirm confirmed booking", entity.BookingStatusConfirmed, afterNow, confirm, entity.ErrBookingAlreadyConfirmed, noStatusChanged},
		{"confirm canceled booking", entity.BookingStatusCanceled, afterNow, confirm, entity.ErrBookingAlreadyCanceled, noStatusChanged},
		{"confirm expired booking", entity.BookingStatusExpired, beforeNow, confirm, entity.ErrBookingAlreadyExpired, noStatusChanged},

		{"cancel pending booking", entity.BookingStatusPending, afterNow, cancel, nil, entity.BookingStatusCanceled},
		{"cancel pending booking that expired", entity.BookingStatusPending, beforeNow, cancel, entity.ErrBookingAlreadyExpired, entity.BookingStatusExpired},
		{"cancel pending booking at expiring date", entity.BookingStatusPending, systemNow, cancel, entity.ErrBookingAlreadyExpired, entity.BookingStatusExpired},
		{"cancel confirmed booking", entity.BookingStatusConfirmed, afterNow, cancel, entity.ErrBookingAlreadyConfirmed, noStatusChanged},
		{"cancel canceled booking", entity.BookingStatusCanceled, afterNow, cancel, entity.ErrBookingAlreadyCanceled, noStatusChanged},
		{"cancel expired booking", entity.BookingStatusExpired, beforeNow, cancel, entity.ErrBookingAlreadyExpired, noStatusChanged},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := mockRepo{
				getByIdBooking: entity.Booking{
					Id:        id,
					Status:    tt.status,
					ExpiresAt: tt.expiresAt,
				},
			}
			uc := usecase.NewBookingUseCase(mockTxManager{}, mockClock{}, &repo)

			err := tt.action(uc, t.Context(), id)

			if !errors.Is(err, tt.wantErr) {
				t.Errorf("err = %v, want %v", err, tt.wantErr)
			}

			wantCalls := []string{GET_BY_ID_REPO_CALL}
			if tt.wantStatus != noStatusChanged {
				wantCalls = append(wantCalls, UPDATE_STATUS_REPO_CALL)
			}

			if !slices.Equal(wantCalls, repo.calls) {
				t.Errorf("calls = %v, want %v", repo.calls, wantCalls)
			}

			if repo.updatedStatus != tt.wantStatus {
				t.Errorf("status = %v, want %v", repo.updatedStatus, tt.wantStatus)
			}

			if repo.getByIdCtx.Value(txKey{}) == nil {
				t.Errorf("get by id repo call must receieve txCtx")
			}

			if repo.updatedStatus != noStatusChanged && repo.updateStatusCtx.Value(txKey{}) == nil {
				t.Errorf("update status repo call must receieve txCtx")
			}

		})
	}

}

func TestNotFoundTransition(t *testing.T) {
	id := 42
	tests := []struct {
		name   string
		action func(*usecase.BookingUsecase, context.Context, int) error
	}{
		{"confrim not found", (*usecase.BookingUsecase).Confirm},
		{"cancel not found", (*usecase.BookingUsecase).Cancel},
	}

	repo := mockRepo{getByIdErr: entity.ErrBookingNotFound}
	uc := usecase.NewBookingUseCase(mockTxManager{}, mockClock{}, &repo)

	for _, tt := range tests {
		err := tt.action(uc, t.Context(), id)

		if !errors.Is(err, entity.ErrBookingNotFound) {
			t.Errorf("err = %v, want %v", err, entity.ErrBookingNotFound)
		}
	}

}
