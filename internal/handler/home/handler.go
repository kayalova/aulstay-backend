package home

import (
	"aulstay/internal/domain"
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/go-chi/chi/v5"
)

type service interface {
	GetAll(context.Context, HomeQuery) ([]domain.Home, error)
	GetById(context.Context, string) (domain.Home, error)
}
type Handler struct {
	service service
}

func New(service service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) GetAll(w http.ResponseWriter, r *http.Request) {
	query, err := parseHomeQuery(r)
	fmt.Println("query", query)
	if err != nil {
		fmt.Println("err")
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	homes, _ := h.service.GetAll(r.Context(), query) // todo err
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(homes)
}

func (h *Handler) GetOne(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	home, err := h.service.GetById(r.Context(), id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(home)
}

func (h *Handler) CreateOne(w http.ResponseWriter, r *http.Request) {

}

func (h *Handler) Calendar(w http.ResponseWriter, r *http.Request) {

}
