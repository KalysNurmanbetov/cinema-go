package usecase

import (
	"cinema/internal/entity"
	"context"
	"strings"
)

type RoomRepository interface {
	Create(ctx context.Context, room entity.Room) (entity.Room, error)
}

type RoomUsecase struct {
	tm TxManager
	r  RoomRepository
}

func NewRoomUseCase(tm TxManager, r RoomRepository) *RoomUsecase {
	return &RoomUsecase{tm: tm, r: r}
}

type CreateRoomInput struct {
	Name        string
	RowCount    int
	ColumnCount int
}

func (uc *RoomUsecase) Create(ctx context.Context, input CreateRoomInput) (entity.Room, error) {

	if strings.Trim(input.Name, " ") == "" {
		return entity.Room{}, entity.ErrRoomNameNotDefined
	}
	if input.RowCount < 0 || input.RowCount > entity.RoomMaxRowCount {
		return entity.Room{}, entity.ErrRoomRowCountInvalid
	}
	if input.ColumnCount < 0 || input.ColumnCount > entity.RoomMaxColumnCount {
		return entity.Room{}, entity.ErrRoomColumnCountInvalid
	}

	var created entity.Room

	err := uc.tm.Do(ctx, func(txCtx context.Context) error {
		var err error

		created, err = uc.r.Create(txCtx, entity.Room{
			Name:        input.Name,
			RowCount:    input.RowCount,
			ColumnCount: input.ColumnCount,
		})

		return err
	})

	return created, err
}
