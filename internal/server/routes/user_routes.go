package routes

import (
	"dev-insights/internal/server/controllers"
	"net/http"

	"cloud.google.com/go/firestore"
	"github.com/go-chi/chi/v5"
)

func UserRoutes(db *firestore.Client) http.Handler {
	r := chi.NewRouter()

	newUserController := controllers.NewController(db) // Pass the database service if needed
	r.Get("/", newUserController.GetUserHandler)
	r.Post("/", newUserController.CreateUserHandler)

	return r
}
