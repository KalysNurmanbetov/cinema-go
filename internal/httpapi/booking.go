package httpapi

import (
	"cinema/internal/entity"
	"cinema/internal/logger"
	"cinema/internal/usecase"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
)

type BookingHanlder struct {
	uc *usecase.BookingUsecase
}

func NewBookingHandler(uc *usecase.BookingUsecase) *BookingHanlder {
	return &BookingHanlder{uc: uc}
}

func (h *BookingHanlder) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /bookings", h.CreateBooking)
	mux.HandleFunc("POST /bookings/{id}/confirm", h.ConfirmBooking)
	mux.HandleFunc("POST /bookings/{id}/cancel", h.CancelBooking)
}

func (h *BookingHanlder) CreateBooking(w http.ResponseWriter, r *http.Request) {
	slog := logger.FromContext(r.Context())

	var dto CreateBookingDto

	if err := json.NewDecoder(r.Body).Decode(&dto); err != nil {
		slog.Warn("invalid request", "err", err)
		ResponseWithErrorMessage(w, err, http.StatusBadRequest)
		return
	}

	input := usecase.CreateBookingInput{
		ScreeningId: dto.ScreeningId,
		Seats:       []entity.BookingSeat{},
	}

	for _, s := range dto.Seats {
		input.Seats = append(input.Seats, entity.BookingSeat{RowNumber: s.Row, ColumnNumber: s.Column})
	}

	if b, err := h.uc.Create(r.Context(), input); err != nil {
		var code int

		switch {
		case errors.Is(err, entity.ErrBookingSeatsAreEmpty):
			slog.Warn("booking create is failed", "err", err)
			code = http.StatusBadRequest
		case errors.Is(err, entity.ErrBookingSeatsTaken):
			slog.Warn("booking create is failed", "err", err)
			code = http.StatusConflict
		default:
			slog.Error("fatal: booking create is failed", "err", err)
			err = errors.New("internal server error")
			code = http.StatusInternalServerError
		}
		ResponseWithErrorMessage(w, err, code)
	} else {
		ResponseWithJsonBody(w, CreatedBookingDto{Id: b.Id}, http.StatusCreated)
	}
}

func (h *BookingHanlder) ConfirmBooking(w http.ResponseWriter, r *http.Request) {
	slog := logger.FromContext(r.Context())

	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		slog.Warn("invalid request", "err", err)
		ResponseWithErrorMessage(w, err, http.StatusBadRequest)
		return
	}

	if err = h.uc.Confirm(r.Context(), id); err != nil {
		code := http.StatusConflict

		switch {
		case errors.Is(err, entity.ErrBookingAlreadyCanceled),
			errors.Is(err, entity.ErrBookingAlreadyConfirmed),
			errors.Is(err, entity.ErrBookingAlreadyExpired):
			slog.Warn("booking confirmation is failed", "err", err)
			code = http.StatusConflict
		case errors.Is(err, entity.ErrBookingNotFound):
			slog.Warn("booking confirmation is failed", "err", err)
			code = http.StatusNotFound
		default:
			slog.Error("fatal: booking confirmation is falied", "err", err)
			err = errors.New("internal server error")
			code = http.StatusInternalServerError
		}
		ResponseWithErrorMessage(w, err, code)

	} else {
		ResponseWithJsonBody(w, BookigWithStatus{Id: id, Status: entity.BookingStatusConfirmed.GetValue()}, http.StatusOK)
	}
}

func (h *BookingHanlder) CancelBooking(w http.ResponseWriter, r *http.Request) {
	slog := logger.FromContext(r.Context())

	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		slog.Warn("invalid request", "err", err)
		ResponseWithErrorMessage(w, err, http.StatusBadRequest)
		return
	}

	if err = h.uc.Cancel(r.Context(), id); err != nil {
		code := http.StatusConflict

		switch {
		case errors.Is(err, entity.ErrBookingAlreadyCanceled),
			errors.Is(err, entity.ErrBookingAlreadyConfirmed),
			errors.Is(err, entity.ErrBookingAlreadyExpired):
			slog.Warn("booking cancel is failed", "err", err)
			code = http.StatusConflict
		case errors.Is(err, entity.ErrBookingNotFound):
			slog.Warn("booking cancel is failed", "err", err)
			code = http.StatusNotFound
		default:
			slog.Error("fatal: booking cancel is falied", "err", err)
			err = errors.New("internal server error")
			code = http.StatusInternalServerError
		}
		ResponseWithErrorMessage(w, err, code)

	} else {
		ResponseWithJsonBody(w, BookigWithStatus{Id: id, Status: entity.BookingStatusCanceled.GetValue()}, http.StatusOK)
	}
}
