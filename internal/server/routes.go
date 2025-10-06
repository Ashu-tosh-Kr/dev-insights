package server

import (
	"dev-insights/internal/server/handlers"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
)

func (s *Server) RegisterRoutes() http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.Logger)

	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"https://*", "http://*"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS", "PATCH"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type"},
		AllowCredentials: true,
		MaxAge:           300,
	}))

	r.Mount("/api", s.apiRoutes())

	return r
}

func (s *Server) apiRoutes() http.Handler {
	r := chi.NewRouter()
	baseHandler := handlers.NewBaseHandler(s.db)

	r.Get("/health", baseHandler.HealthHandler)
	r.Get("/websocket", baseHandler.WebsocketHandler)
	r.Mount("/auth", func() http.Handler {
		r := chi.NewRouter()
		r.Post("/signup", baseHandler.Signup)
		r.Post("/signin", baseHandler.Signin)
		return r
	}())

	return r
}
