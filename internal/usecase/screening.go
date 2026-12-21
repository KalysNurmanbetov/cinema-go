package usecase

import (
	"cinema/internal/entity"
	"context"
	"time"
)

type ScreeningRepository interface {
	Create(ctx context.Context, screening entity.Screening) (entity.Screening, error)
}

type ScreeningUsecase struct {
	tm TxManager
	r  ScreeningRepository
}

func NewScreeningUsecase(tm TxManager, r ScreeningRepository) *ScreeningUsecase {
	return &ScreeningUsecase{tm: tm, r: r}
}

type CreateScreeningInput struct {
	MovieId  int
	RoomId   int
	StartsAt time.Time
	EndsAt   time.Time
}

func (u ScreeningUsecase) Create(ctx context.Context, input CreateScreeningInput) (entity.Screening, error) {
	if input.StartsAt.After(input.EndsAt) || input.StartsAt.Equal(input.EndsAt) {
		return entity.Screening{}, entity.ErrScreeningStartAfterEnd
	}

	var created entity.Screening

	err := u.tm.Do(ctx, func(txCtx context.Context) error {
		var err error

		created, err = u.r.Create(txCtx, entity.Screening{
			MovieId:  input.MovieId,
			RoomId:   input.RoomId,
			StartsAt: input.StartsAt,
			EndsAt:   input.EndsAt,
		})

		return err
	})

	return created, err
}
