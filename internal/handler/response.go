package handler

import (
	"encoding/json"
	"errors"
	"net/http"
)

var ErrServerError = errors.New("internal server error")

type ErrorResponse struct {
	Error string `json:"error"`
}

func JSONError(w http.ResponseWriter, message string, code int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(ErrorResponse{Error: message})
}
