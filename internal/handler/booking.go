package handler

import "net/http"

type BookingService interface{}

type BookingHandler struct {
	service BookingService
}

func NewBookingHandler(service BookingService) *BookingHandler {
	return &BookingHandler{service: service}
}

func (h *BookingHandler) GetAll(w http.ResponseWriter, r *http.Request) {

}

func (h *BookingHandler) Create(w http.ResponseWriter, r *http.Request) {

}

func (h *BookingHandler) Cancel(w http.ResponseWriter, r *http.Request) {

}

func (h *BookingHandler) Confirm(w http.ResponseWriter, r *http.Request) {

}

func (h *BookingHandler) Complete(w http.ResponseWriter, r *http.Request) {

}
