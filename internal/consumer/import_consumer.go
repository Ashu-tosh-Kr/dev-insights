package consumer

import (
	"context"

	"github.com/hibiken/asynq"
	"github.com/jackc/pgx/v5/pgxpool"
)

type ImportConsumer struct {
	db *pgxpool.Pool
}

func NewImportConsumer(db *pgxpool.Pool) *ImportConsumer {
	return &ImportConsumer{db: db}
}

func (s *ImportConsumer) HandleImport(ctx context.Context, t *asynq.Task) error {

	return nil
}
