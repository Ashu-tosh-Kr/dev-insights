package server

import (
	"dev-insights/internal/server/controllers"
	"dev-insights/internal/server/routes"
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
	controller := controllers.NewController(s.db)

	r.Get("/health", controller.HealthHandler)
	r.Get("/websocket", controller.WebsocketHandler)
	r.Mount("/users", routes.UserRoutes(s.db))

	return r
}
