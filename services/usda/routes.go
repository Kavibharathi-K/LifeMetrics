package usda

import (
	"github.com/Kavibharathi-K/lifemetrics/services/auth"
	"github.com/go-chi/chi/v5"
	"log"
)

type Handler struct {
}

func NewHandler() *Handler {
	return &Handler{}
}

func RegisterRoutes(r chi.Router) {
	log.Printf("component=routes event=register_routes service=usda")

	handler := NewHandler()

	r.Route("/usda", func(r chi.Router) {
		r.Use(auth.AuthMiddleware)

		r.Get("/searchfoods", handler.SearchFoods)

	})
}
