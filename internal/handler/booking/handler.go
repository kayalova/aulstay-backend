package booking

import "net/http"

type service interface{}

type Handler struct {
	service service
}

func New(service service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) GetAll(w http.ResponseWriter, r *http.Request) {

}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {

}

func (h *Handler) Cancel(w http.ResponseWriter, r *http.Request) {

}

func (h *Handler) Confirm(w http.ResponseWriter, r *http.Request) {

}

func (h *Handler) Complete(w http.ResponseWriter, r *http.Request) {

}
