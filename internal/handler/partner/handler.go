package partner

import (
	"aulstay/internal/domain"
	"aulstay/internal/handler"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
)

type service interface {
	GetByID(ctx context.Context, id string) (domain.Partner, error)
	Create(ctx context.Context, partner domain.Partner) (string, error)
}

type Handler struct {
	service service
}

func New(service service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	var req CreatePartnerRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		handler.JSONError(w, "Некорректный формат запроса", http.StatusBadRequest)
		return
	}

	if err := validateCreatePartner(req); err != nil {
		handler.JSONError(w, err.Error(), http.StatusBadRequest)
		return
	}

	home := domain.Partner{
		Name:  req.Name,
		Phone: req.Phone,
		Email: req.Email,
	}

	_, err := h.service.Create(r.Context(), home)
	if err != nil {
		slog.ErrorContext(r.Context(), "creating partner request failed", "error", err)
		handler.JSONError(w, handler.ErrServerError.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
}

func (h *Handler) GetByID(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	partner, err := h.service.GetByID(r.Context(), id)

	if errors.Is(err, domain.ErrPartnerNotFound) {
		slog.WarnContext(r.Context(), "attempt to get missing partner", "partner_id", id)
		handler.JSONError(w, "К сожалению, запрос на партнерство не найден.", http.StatusNotFound)
		return
	}

	if err != nil {
		slog.ErrorContext(r.Context(), "getting partner failed", "error", err)
		handler.JSONError(w, handler.ErrServerError.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(toPartner(partner))
}

func toPartner(p domain.Partner) Partner {
	return Partner{
		ID:        p.ID,
		Name:      p.Name,
		Email:     p.Email,
		Phone:     p.Phone,
		Status:    p.Status,
		CreatedAt: p.CreatedAt.Format(time.RFC3339),
	}
}
