package main

import (
	"aulstay/internal/config"
	"aulstay/internal/handler"
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/joho/godotenv"
)

func main() {

	if err := godotenv.Load(); err != nil {
		log.Fatal("Error while reading .env: ", err.Error())
	}

	cfg := config.Load()

	homeHandler := handler.NewHomeHandler(nil)       // todo
	bookingHandler := handler.NewBookingHandler(nil) // todo

	router := chi.NewRouter()
	router.Route("/api/v1", func(r chi.Router) {
		r.Route("/homes", func(r chi.Router) {
			r.Get("/", homeHandler.GetAll)
			r.Get("/{id}", homeHandler.GetOne)
			r.Get("/{id}/calendar", homeHandler.Calendar)
		})

		r.Post("/bookings", bookingHandler.Create)
	})

	router.Route("/admin/v1", func(r chi.Router) {
		// r.Use() // check header

		r.Post("/homes", homeHandler.CreateOne)

		r.Get("/bookings", bookingHandler.GetAll)
		r.Post("/bookings/{id}/confirm", bookingHandler.Confirm)
		r.Post("/bookings/{id}/cancel", bookingHandler.Cancel)
		r.Post("/bookings/{id}/complete", bookingHandler.Complete)
	})

	if err := http.ListenAndServe(":"+cfg.Port, router); err != nil {
		log.Fatal("Error while connect to http server: ", err.Error())
	}
}
