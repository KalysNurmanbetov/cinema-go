package postgres

import (
	"cinema/internal/entity"
	"cinema/pkg/postgres"
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5/pgconn"
)

type ScreeningRepository struct {
	tm *postgres.TxManager
}

func NewScreeningRepository(tm *postgres.TxManager) *ScreeningRepository {
	return &ScreeningRepository{tm: tm}
}

func (r *ScreeningRepository) Create(ctx context.Context, screening entity.Screening) (entity.Screening, error) {

	query := "INSERT INTO screenings (room_id, movie_id, starts_at, ends_at) VALUES ($1, $2, $3, $4) RETURNING ID"

	db := r.tm.ExtractExecutor(ctx)

	var newId int

	if err := db.QueryRow(ctx, query,
		screening.RoomId,
		screening.MovieId,
		screening.StartsAt,
		screening.EndsAt,
	).Scan(&newId); err != nil {
		if pgError, ok := errors.AsType[*pgconn.PgError](err); ok {
			if pgError.ConstraintName == "check_screening_times" {
				err = entity.ErrScreeningStartAfterEnd
			}
			if pgError.ConstraintName == "no_overlapping_screenings" {
				err = entity.ErrScreeningOverlap
			}
			if pgError.Code == "23503" {
				err = entity.ErrScreeningMovieOrRoomNotFound
			}
			return entity.Screening{}, err
		}
		return entity.Screening{}, fmt.Errorf("failed to create screening: %w", err)

	}

	screening.Id = newId
	return screening, nil
}
