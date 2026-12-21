package usecase

import (
	"cinema/internal/entity"
	"context"
	"strings"
)

type MovieRepository interface {
	Create(ctx context.Context, movie entity.Movie) (entity.Movie, error)
}

type MovieUsecase struct {
	tm TxManager
	r  MovieRepository
}

func NewMovieUsecase(tm TxManager, r MovieRepository) *MovieUsecase {
	return &MovieUsecase{tm: tm, r: r}
}

func (u MovieUsecase) Create(ctx context.Context, title string) (entity.Movie, error) {
	if strings.Trim(title, " ") == "" {
		return entity.Movie{}, entity.ErrMovieTitleNotDefined
	}

	var created entity.Movie

	err := u.tm.Do(ctx, func(txCtx context.Context) error {
		var err error
		created, err = u.r.Create(txCtx, entity.Movie{Title: title})
		return err
	})

	return created, err
}
