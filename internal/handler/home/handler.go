package home

import (
	"aulstay/internal/domain"
	"aulstay/internal/pagination"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
)

type service interface {
	GetAll(context.Context, pagination.HomeQuery) ([]domain.Home, error)
	GetById(ctx context.Context, id string, withCalendar bool) (domain.Home, []domain.BookedPeriod, error)
}
type Handler struct {
	service service
}

func New(service service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) GetAll(w http.ResponseWriter, r *http.Request) {
	query, err := parseHomeQuery(r)
	if err != nil {
		fmt.Println("err") // todo: алерты на ошибки, подумать отдельно
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	homes, err := h.service.GetAll(r.Context(), query) // todo err
	if err != nil {
		http.Error(w, "internal server error", http.StatusInternalServerError)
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

	home, periods, err := h.service.GetById(r.Context(), id, calendar != "")
	if errors.Is(err, pgx.ErrNoRows) {
		http.Error(w, "home not found", http.StatusNotFound)
		return
	}

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(toDetail(home, periods))
}

func (h *Handler) CreateOne(w http.ResponseWriter, r *http.Request) {

}

func (h *Handler) Calendar(w http.ResponseWriter, r *http.Request) {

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
