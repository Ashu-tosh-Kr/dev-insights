package main

import (
	"dev-insights/internal/consumer"
	"dev-insights/internal/database"
	"dev-insights/internal/shared/constants"
	"log"
	"os"

	_ "github.com/joho/godotenv/autoload"

	"github.com/hibiken/asynq"
)

func main() {

	// Connect to Redis
	r := asynq.RedisClientOpt{
		Addr:     os.Getenv("REDIS_ADDR"),
		Username: "default",
		Password: os.Getenv("REDIS_PASSWORD"),
	}

	// Create a new server
	srv := asynq.NewServer(r, asynq.Config{
		Concurrency: 10, // Number of workers
		Queues: map[string]int{
			"default":  6,
			"critical": 3,
			"low":      1,
		},
	})
	db := database.New()
	defer database.Close()
	database.NewBigQuery()
	defer database.CloseBigQueryDefault()
	importConsumer := consumer.NewImportConsumer(db)

	// Set up a mux to handle different task types
	mux := asynq.NewServeMux()
	mux.HandleFunc(constants.IMPORT_JOB, importConsumer.HandleImport)

	// Run the server
	if err := srv.Run(mux); err != nil {
		log.Fatalf("Could not run server: %v", err)
	}
}
