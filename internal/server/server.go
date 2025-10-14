package server

import (
	"fmt"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/hibiken/asynq"
	"github.com/jackc/pgx/v5/pgxpool"
	_ "github.com/joho/godotenv/autoload"

	"dev-insights/internal/database"
	"dev-insights/internal/queue.go"
)

type Server struct {
	port  int
	queue *asynq.Client
	db    *pgxpool.Pool
}

func NewServer() *http.Server {
	port, _ := strconv.Atoi(os.Getenv("PORT"))
	queue := queue.NewQueue()
	NewServer := &Server{
		port:  port,
		queue: queue,
		db:    database.New(),
	}

	// Initialize BigQuery (env-driven) and verify connectivity like Postgres
	// This will fatal if BQ env is misconfigured or the connectivity check fails
	database.NewBigQuery()

	// Declare Server config
	server := &http.Server{
		Addr:         fmt.Sprintf(":%d", NewServer.port),
		Handler:      NewServer.RegisterRoutes(),
		IdleTimeout:  time.Minute,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 30 * time.Second,
	}

	return server
}
