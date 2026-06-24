package home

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
	GetAll(context.Context, pagination.Query) ([]domain.Home, error)
	GetById(ctx context.Context, id string, withCalendar bool) (domain.Home, []domain.BookedPeriod, error)
	Calendar(ctx context.Context, id string, from, to time.Time) ([]domain.BookedPeriod, error)
	Create(ctx context.Context, home domain.Home) (string, error)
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

	homes, err := h.service.GetAll(r.Context(), query)
	if err != nil {
		slog.ErrorContext(r.Context(), "getting all homes failed", "error", err)
		handler.JSONError(w, handler.ErrServerError.Error(), http.StatusInternalServerError)
		return
	}

	items := make([]GetAllResponseItem, len(homes))
	for i, h := range homes {
		items[i] = toListItem(h)
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(items)
}

func (h *Handler) GetOne(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	calendar := r.URL.Query().Get("withCalendar")

	home, periods, err := h.service.GetById(r.Context(), id, calendar == "true")

	if errors.Is(err, domain.ErrHomeNotFound) {
		slog.WarnContext(r.Context(), "attempt to get missing home", "home_id", id)
		handler.JSONError(w, "К сожалению, домик не найден.", http.StatusNotFound)
		return
	}

	if err != nil {
		slog.ErrorContext(r.Context(), "getting home failed", "error", err)
		handler.JSONError(w, handler.ErrServerError.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(toDetail(home, periods))
}

func (h *Handler) CreateOne(w http.ResponseWriter, r *http.Request) {
	var req CreateHomeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		handler.JSONError(w, "Некорректный формат запроса", http.StatusBadRequest)
		return
	}

	if err := validateCreateHome(req); err != nil {
		handler.JSONError(w, err.Error(), http.StatusBadRequest)
		return
	}

	home := domain.Home{
		HostName:      req.HostName,
		HostPhone:     req.HostPhone,
		Title:         req.Title,
		Description:   req.Description,
		District:      req.District,
		Village:       req.Village,
		PricePerNight: req.PricePerNight,
		MaxGuests:     req.MaxGuests,
		Amenities:     req.Amenities,
		Photos:        req.Photos,
	}

	id, err := h.service.Create(r.Context(), home)
	if err != nil {
		slog.ErrorContext(r.Context(), "creating home failed", "error", err)
		handler.JSONError(w, handler.ErrServerError.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(map[string]string{"id": id})
}
func (h *Handler) Calendar(w http.ResponseWriter, r *http.Request) {
	from, to, err := validateCalendarQuery(r.URL.Query())
	id := chi.URLParam(r, "id")
	if id == "" {
		handler.JSONError(w, "ID домика обязателен", http.StatusBadRequest)
		return
	}
	if err != nil {
		if errors.Is(err, ErrPastDate) || errors.Is(err, ErrDateRange) || errors.Is(err, ErrWrongDates) {
			handler.JSONError(w, err.Error(), http.StatusBadRequest)
		} else {
			handler.JSONError(w, "Неверный формат даты, используйте YYYY-MM-DD", http.StatusBadRequest)
		}
		return
	}

	periods, err := h.service.Calendar(r.Context(), id, from, to)
	if errors.Is(err, domain.ErrHomeNotFound) {
		slog.WarnContext(r.Context(), "attempt to get calendar for missing home", "home_id", id)
		handler.JSONError(w, "К сожалению, домик не найден.", http.StatusNotFound)
		return
	}

	if err != nil {
		slog.ErrorContext(r.Context(), "getting calendar for home failed", "error", err)
		handler.JSONError(w, handler.ErrServerError.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(toCalendar(id, periods))
}

func toListItem(home domain.Home) GetAllResponseItem {
	return GetAllResponseItem{
		ID:            home.ID,
		Title:         home.Title,
		Description:   home.Description,
		MaxGuests:     home.MaxGuests,
		District:      home.District,
		Village:       home.Village,
		PricePerNight: home.PricePerNight,
		Amenities:     home.Amenities,
		Photos:        home.Photos,
	}
}

func toCalendar(id string, periods []domain.BookedPeriod) CalendarResponse {
	periodsJSON := make([]BookedPeriod, len(periods))
	for i, p := range periods {
		periodsJSON[i] = BookedPeriod{
			CheckIn:  p.CheckIn.Format("2006-01-02"),
			CheckOut: p.CheckOut.Format("2006-01-02"),
		}
	}

	return CalendarResponse{ID: id, BookedPeriods: periodsJSON}
}

func toDetail(home domain.Home, periods []domain.BookedPeriod) GetOneResponse {
	bookedPeriods := make([]BookedPeriod, len(periods))
	for i, p := range periods {
		bookedPeriods[i] = BookedPeriod{
			CheckIn:  p.CheckIn.Format("2006-01-02"),
			CheckOut: p.CheckOut.Format("2006-01-02"),
		}
	}

	return GetOneResponse{
		ID:            home.ID,
		Title:         home.Title,
		Description:   home.Description,
		MaxGuests:     home.MaxGuests,
		District:      home.District,
		Village:       home.Village,
		PricePerNight: home.PricePerNight,
		Amenities:     home.Amenities,
		Photos:        home.Photos,
		BookedPeriods: bookedPeriods,
	}
}
