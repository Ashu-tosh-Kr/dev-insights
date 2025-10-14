package server

import (
	"dev-insights/internal/server/handlers"
	"dev-insights/internal/server/middleware"
	"net/http"
	"os"

	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/hibiken/asynq"
	"github.com/hibiken/asynqmon"
)

func (s *Server) RegisterRoutes() http.Handler {
	r := chi.NewRouter()
	r.Use(chimiddleware.Logger)

	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"https://*", "http://*"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS", "PATCH"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type"},
		AllowCredentials: true,
		MaxAge:           300,
	}))

	r.Mount("/api", s.apiRoutes())

	// Asynqmon UI for queue monitoring (dev-use; consider protecting in prod)
	asynqmonSrv := asynqmon.New(asynqmon.Options{
		RootPath: "/asynqmon",
		RedisConnOpt: asynq.RedisClientOpt{
			Addr:     os.Getenv("REDIS_ADDR"),
			Username: "default",
			Password: os.Getenv("REDIS_PASSWORD"),
		},
	})
	r.Mount("/asynqmon", asynqmonSrv)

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

	// Protected group routes - require JWT authentication
	r.Route("/groups", func(r chi.Router) {
		r.Use(middleware.JWTAuth(s.db))
		r.Post("/", baseHandler.CreateGroup)             // POST /api/groups
		r.Get("/", baseHandler.ListGroups)               // GET /api/groups
		r.Post("/{groupID}/join", baseHandler.JoinGroup) // POST /api/groups/{groupID}/join
	})

	// Data sources routes - require JWT authentication
	r.Route("/data-sources", func(r chi.Router) {
		r.Use(middleware.JWTAuth(s.db))
		r.Get("/", baseHandler.GetDataSources) // GET /api/data-sources?category=SCM
	})

	// Tool connections routes - only POST (create); listing handled via /data-sources enrichment
	r.Route("/connections", func(r chi.Router) {
		r.Use(middleware.JWTAuth(s.db))
		r.Post("/", baseHandler.ConnectTool) // POST /api/connections
	})

	importHandler := handlers.NewImportsHandler(s.db, s.queue)
	r.Route("/imports", func(r chi.Router) {
		r.Use(middleware.JWTAuth(s.db))
		r.Get("/orgs", importHandler.GetOrgs)
		r.Get("/projects", importHandler.GetProjects)
		r.Post("/items", importHandler.TriggerImportJob)
	})

	return r
}
