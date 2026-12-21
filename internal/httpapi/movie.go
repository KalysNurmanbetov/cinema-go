package httpapi

import (
	"cinema/internal/entity"
	"cinema/internal/logger"
	"cinema/internal/usecase"
	"encoding/json"
	"errors"
	"net/http"
)

type MovieHandler struct {
	movieUsecase *usecase.MovieUsecase
}

func NewMovieHandler(us *usecase.MovieUsecase) *MovieHandler {
	return &MovieHandler{movieUsecase: us}
}

func (h *MovieHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /movies", h.CreateMovie)
}

func (h *MovieHandler) CreateMovie(w http.ResponseWriter, r *http.Request) {
	slog := logger.FromContext(r.Context())

	var dto CreateMovieInputDto

	if err := json.NewDecoder(r.Body).Decode(&dto); err != nil {
		slog.Warn("decode movie dto failed", "err", err)
		ResponseWithErrorMessage(w, err, http.StatusBadRequest)
		return
	}

	if movie, err := h.movieUsecase.Create(r.Context(), dto.Title); err != nil {
		if errors.Is(err, entity.ErrMovieDuplicateTitle) {
			slog.Warn("movie create is failed", "err", err)
			ResponseWithErrorMessage(w, err, http.StatusConflict)
			return
		}

		slog.Error("internal: movie create is failed", "err", err)
		ResponseWithErrorMessage(w, errors.New("internal error"), http.StatusInternalServerError)
	} else {
		ResponseWithJsonBody(w, CreatedMovieResponseDto{Id: movie.Id, Title: movie.Title}, http.StatusCreated)
	}
}
