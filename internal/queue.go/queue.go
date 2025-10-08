package queue

import (
	"os"

	"github.com/hibiken/asynq"
)

func NewQueue() *asynq.Client {
	return asynq.NewClient(asynq.RedisClientOpt{
		Addr:     os.Getenv("REDIS_ADDR"),
		Username: "default",
		Password: os.Getenv("REDIS_PASSWORD"),
	})
}
