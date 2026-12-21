package postgres

import (
	"cinema/internal/entity"
	"cinema/pkg/postgres"
	"context"
	"fmt"

	"errors"

	"github.com/jackc/pgx/v5/pgconn"
)

type RoomRepository struct {
	tm *postgres.TxManager
}

func NewRoomRepository(tm *postgres.TxManager) *RoomRepository {
	return &RoomRepository{tm: tm}
}

func (r RoomRepository) Create(ctx context.Context, room entity.Room) (entity.Room, error) {
	db := r.tm.ExtractExecutor(ctx)

	query := `INSERT INTO rooms (room_name, row_amount, column_amount) VALUES ($1, $2, $3) RETURNING id`

	var newId int
	err := db.QueryRow(ctx, query, room.Name, room.RowCount, room.ColumnCount).Scan(&newId)

	if err != nil {
		if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok {
			switch pgErr.Code {
			case "23514":
				switch pgErr.ConstraintName {
				case "check_row_range":
					return entity.Room{}, entity.ErrRoomRowCountInvalid
				case "check_column_range":
					return entity.Room{}, entity.ErrRoomColumnCountInvalid
				}
			}
		}

		return entity.Room{}, fmt.Errorf("failed to create the room: %w", err)
	}
	room.Id = newId

	return room, nil
}
