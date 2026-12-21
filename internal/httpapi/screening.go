package httpapi

import (
	"cinema/internal/entity"
	"cinema/internal/logger"
	"cinema/internal/usecase"
	"encoding/json"
	"errors"
	"net/http"
)

type ScreeningHanler struct {
	us *usecase.ScreeningUsecase
}

func NewScreeningHandler(us *usecase.ScreeningUsecase) *ScreeningHanler {
	return &ScreeningHanler{us: us}
}

func (h *ScreeningHanler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /screenings", h.CreateScreening)
}

func (h *ScreeningHanler) CreateScreening(w http.ResponseWriter, r *http.Request) {
	slog := logger.FromContext(r.Context())

	var dto CreateScreeningDto

	if err := json.NewDecoder(r.Body).Decode(&dto); err != nil {
		slog.Warn("decode create screening dto failed", "err", err)
		ResponseWithErrorMessage(w, err, http.StatusBadRequest)
		return
	}

	if screening, err := h.us.Create(r.Context(), usecase.CreateScreeningInput{
		RoomId:   dto.RoomId,
		MovieId:  dto.MovieId,
		StartsAt: dto.StartsAt,
		EndsAt:   dto.EndsAt,
	},
	); err != nil {
		var code int

		switch {
		case errors.Is(err, entity.ErrScreeningStartAfterEnd):
			slog.Warn("screenign create failed", "err", err)
			code = http.StatusBadRequest
		case errors.Is(err, entity.ErrScreeningMovieOrRoomNotFound):
			slog.Warn("screening create failed", "err", err)
			code = http.StatusNotFound
		case errors.Is(err, entity.ErrScreeningOverlap):
			slog.Warn("screening create is failed", "err", err)
			code = http.StatusConflict
		default:
			slog.Error("internal: screening create is failed", "err", err)
			err = errors.New("internal error")
			code = http.StatusInternalServerError
		}
		ResponseWithErrorMessage(w, err, code)

	} else {
		ResponseWithJsonBody(w, CreteadScreeningDto{Id: screening.Id}, http.StatusCreated)
	}

}
