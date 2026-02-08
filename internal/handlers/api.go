package handlers

import (
	"github.com/go-chi/chi"
	chimiddle "github.com/go-chi/chi/middleware"
	"go-api/internal/middleware"
)

func Handler(r *chi.Mux) {
	// global middleware
	r.Use(chimiddle.StripSlashes)

	r.Route("/account", func(router chi.Router) {
		
		// middleware for /account routes
		router.Use(middleware.Authorization)

		router.Get("/coins", GetCoinBalance)
	})
}