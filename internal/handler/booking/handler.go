package booking

import (
	"aulstay/internal/domain"
	"aulstay/internal/handler"
	"aulstay/internal/pagination"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
)

type service interface {
	Create(context.Context, domain.Booking) (string, error)
	GetAll(context.Context, pagination.Query) ([]domain.BookingSummary, error)
	Complete(context.Context, string) error
	Confirm(context.Context, string) error
	Cancel(context.Context, string) error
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
		handler.JSONError(w, err.Error(), http.StatusBadRequest)
		return
	}

	bookings, err := h.service.GetAll(r.Context(), query)
	if err != nil {
		slog.ErrorContext(r.Context(), "failed to get bookings", "error", err)
		handler.JSONError(w, handler.ErrServerError.Error(), http.StatusInternalServerError)
		return
	}

	items := make([]BookingSummaryResponse, len(bookings))
	for i, b := range bookings {
		items[i] = toBookingSummary(b)
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(items)
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	var req CreateBookingRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		handler.JSONError(w, "Некорректный формат запроса", http.StatusBadRequest)
		return
	}
	if err := validateCreate(req); err != nil {
		handler.JSONError(w, err.Error(), http.StatusBadRequest)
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

	if errors.Is(err, domain.ErrHomeNotFound) {
		slog.WarnContext(r.Context(), "attempt to create booking for missing home", "home_id", req.HomeID)
		handler.JSONError(w, "К сожалению, домик не найден.", http.StatusNotFound)
		return
	}

	if errors.Is(err, domain.ErrDatesUnavailable) {
		handler.JSONError(w, "Домик уже забронирован на эти даты.", http.StatusConflict)
		return
	}

	if err != nil {
		slog.ErrorContext(r.Context(), "booking creation failed", "error", err)
		handler.JSONError(w, handler.ErrServerError.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
}

func (h *Handler) Cancel(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	err := h.service.Cancel(r.Context(), id)
	if errors.Is(err, domain.ErrBookingNotFound) {
		handler.JSONError(w, "Бронирование не найдено", http.StatusNotFound)
		return
	}

	if errors.Is(err, domain.ErrInvalidBookingStatusTransition) {
		handler.JSONError(w, "Невозможно отменить бронирование в текущем статусе", http.StatusConflict)
		return
	}

	if err != nil {
		slog.ErrorContext(r.Context(), "cancel booking failed", "error", err, "booking_id", id)
		handler.JSONError(w, handler.ErrServerError.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}

func (h *Handler) Confirm(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	err := h.service.Confirm(r.Context(), id)

	if errors.Is(err, domain.ErrBookingNotFound) {
		handler.JSONError(w, "Бронирование не найдено", http.StatusNotFound)
		return
	}

	if errors.Is(err, domain.ErrInvalidBookingStatusTransition) {
		handler.JSONError(w, "Невозможно подтвердить бронирование в текущем статусе", http.StatusConflict)
		return
	}

	if err != nil {
		slog.ErrorContext(r.Context(), "confirm booking failed", "error", err, "booking_id", id)
		handler.JSONError(w, handler.ErrServerError.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}

func (h *Handler) Complete(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	err := h.service.Complete(r.Context(), id)
	if errors.Is(err, domain.ErrBookingNotFound) {
		handler.JSONError(w, "Бронирование не найдено", http.StatusNotFound)
		return
	}

	if errors.Is(err, domain.ErrInvalidBookingStatusTransition) {
		handler.JSONError(w, "Невозможно завершить бронирование в текущем статусе", http.StatusConflict)
		return
	}

	if err != nil {
		slog.ErrorContext(r.Context(), "completing booking failed", "error", err, "booking_id", id)
		handler.JSONError(w, handler.ErrServerError.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}

func toBookingSummary(b domain.BookingSummary) BookingSummaryResponse {
	return BookingSummaryResponse{
		ID:         b.ID,
		HomeTitle:  b.HomeTitle,
		GuestName:  b.GuestName,
		GuestPhone: b.GuestPhone,
		GuestCount: b.GuestCount,
		CheckIn:    b.CheckIn.Format("2006-01-02"),
		CheckOut:   b.CheckOut.Format("2006-01-02"),
		TotalPrice: b.TotalPrice,
		Status:     b.Status,
		Comment:    b.Comment,
		CreatedAt:  b.CreatedAt.Format(time.RFC3339),
	}
}
