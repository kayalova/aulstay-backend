package handler

import "net/http"

type HomeService interface{}
type HomeHandler struct {
	service HomeService
}

func NewHomeHandler(service HomeService) *HomeHandler {
	return &HomeHandler{service: service}
}

func (h *HomeHandler) GetAll(w http.ResponseWriter, r *http.Request) {

}

func (h *HomeHandler) GetOne(w http.ResponseWriter, r *http.Request) {

}

func (h *HomeHandler) CreateOne(w http.ResponseWriter, r *http.Request) {

}

func (h *HomeHandler) Calendar(w http.ResponseWriter, r *http.Request) {

}
