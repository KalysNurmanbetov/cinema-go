package httpapi

import (
	"cinema/internal/entity"
	"cinema/internal/logger"
	"cinema/internal/usecase"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
)

type RoomHandler struct {
	roomUsecase *usecase.RoomUsecase
}

func NewRoomHandler(us *usecase.RoomUsecase) *RoomHandler {
	return &RoomHandler{roomUsecase: us}
}

func (h *RoomHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /rooms", h.CreateRoom)
}

func (h *RoomHandler) CreateRoom(w http.ResponseWriter, r *http.Request) {
	slog := logger.FromContext(r.Context())

	var dto CreateRoomDto

	if err := json.NewDecoder(r.Body).Decode(&dto); err != nil {
		slog.Warn("decode room dto failed", "err", err)
		ResponseWithErrorMessage(w, fmt.Errorf("invalid request: %w", err), http.StatusBadRequest)
		return
	}

	input := usecase.CreateRoomInput{Name: dto.Name, RowCount: dto.RowCount, ColumnCount: dto.ColumnCount}

	if room, err := h.roomUsecase.Create(r.Context(), input); err != nil {
		var code int

		switch {
		case errors.Is(err, entity.ErrRoomNameNotDefined), errors.Is(err, entity.ErrRoomColumnCountInvalid), errors.Is(err, entity.ErrRoomRowCountInvalid):
			slog.Warn("room create failed", "err", err)
			code = http.StatusBadRequest
		default:
			slog.Error("internal: room create failed", "err", err)
			err = errors.New("internal error")
			code = http.StatusInternalServerError
		}

		ResponseWithErrorMessage(w, err, code)

	} else {
		ResponseWithJsonBody(w, CreatedRoomDto{Id: room.Id, Name: room.Name}, http.StatusCreated)
	}
}
