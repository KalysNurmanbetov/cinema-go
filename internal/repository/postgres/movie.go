package postgres

import (
	"cinema/internal/entity"
	"cinema/pkg/postgres"
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5/pgconn"
)

type MovieRepository struct {
	tm *postgres.TxManager
}

func NewMovieRepository(tm *postgres.TxManager) *MovieRepository {
	return &MovieRepository{tm: tm}
}

func (mr MovieRepository) Create(ctx context.Context, movie entity.Movie) (entity.Movie, error) {
	query := `INSERT INTO movies (title) VALUES ($1) RETURNING id`

	db := mr.tm.ExtractExecutor(ctx)

	var newId int
	err := db.QueryRow(ctx, query, movie.Title).Scan(&newId)
	if err != nil {
		if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok {
			switch pgErr.Code {
			case "23505":
				return entity.Movie{}, entity.ErrMovieDuplicateTitle
			}
		}

		return entity.Movie{}, fmt.Errorf("create movie failed: %w", err)
	}
	movie.Id = newId

	return movie, nil
}
