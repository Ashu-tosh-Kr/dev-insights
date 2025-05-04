package routes

import (
	"dev-insights/internal/database"
	"dev-insights/internal/server/controllers"
	"net/http"

	"github.com/go-chi/chi/v5"
)

func UserRoutes(db database.Service) http.Handler {
	r := chi.NewRouter()

	newUserController := controllers.NewController(db) // Pass the database service if needed
	r.Get("/", newUserController.GetUserHandler)

	return r
}
