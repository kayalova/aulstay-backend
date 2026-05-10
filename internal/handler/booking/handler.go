package booking

import (
	"aulstay/internal/domain"
	"aulstay/internal/handler"
	"aulstay/internal/pagination"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"time"
)

type service interface {
	Create(context.Context, domain.Booking) (string, error)
	GetAll(context.Context, pagination.Query) ([]domain.BookingSummary, error)
}

type Handler struct {
	service service
}

func New(service service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) GetAll(w http.ResponseWriter, r *http.Request) {
	query, err := pagination.ParseQuery(r)
	if err != nil {
		// todo: алерты на ошибки, подумать отдельно
		handler.JSONError(w, err.Error(), http.StatusBadRequest)
		return
	}

	bookings, err := h.service.GetAll(r.Context(), query) // todo err
	if err != nil {
		handler.JSONError(w, handler.ErrServerError.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(bookings)
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	var req CreateBookingRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		handler.JSONError(w, "invalid json", http.StatusBadRequest)
		return
	}
	if err := validateCreate(req); err != nil {
		handler.JSONError(w, "Validation err:"+err.Error(), http.StatusBadRequest)
		return
	}

	checkIn, _ := time.Parse("2006-01-02", req.CheckIn)
	checkOut, _ := time.Parse("2006-01-02", req.CheckOut)

	booking := domain.Booking{
		HomeID:     req.HomeID,
		GuestName:  req.GuestName,
		GuestPhone: req.GuestPhone,
		GuestEmail: req.GuestEmail,
		GuestCount: req.GuestCount,
		CheckIn:    checkIn,
		CheckOut:   checkOut,
		Comment:    req.Comment,
	}

	_, err := h.service.Create(r.Context(), booking)

	if errors.Is(err, domain.ErrHomeNotFound) { // todo: подумать
		handler.JSONError(w, "К сожалению, домик не найден.", http.StatusNotFound)
		return
	}

	if errors.Is(err, domain.ErrDatesUnavailable) {
		handler.JSONError(w, "Домик уже забронирован на эти даты.", http.StatusConflict)
		return
	}

	if err != nil {
		handler.JSONError(w, handler.ErrServerError.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
}

func (h *Handler) Cancel(w http.ResponseWriter, r *http.Request) {

}

func (h *Handler) Confirm(w http.ResponseWriter, r *http.Request) {

}

func (h *Handler) Complete(w http.ResponseWriter, r *http.Request) {

}
