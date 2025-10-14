package consumer

import (
	"context"
	"dev-insights/internal/shared/jobs"
	"dev-insights/internal/tools"
	"encoding/json"
	"fmt"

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
	var p jobs.ImportJobPayload
	if err := json.Unmarshal(t.Payload(), &p); err != nil {
		return fmt.Errorf("json unmarshal failed: %s: %w", err, asynq.SkipRetry)
	}
	strategy, err := tools.GetToolStrategy(p.ToolId)
	if err != nil {
		return fmt.Errorf("tool not found %w", asynq.SkipRetry)
	}
	data, cursor, err := strategy.Fetch()
	if err != nil {
		return err
	}
	// TODO: SaveToDB, Transform, SaveToBQ. For now, avoid unused compile errors.
	_ = data
	_ = cursor
	return nil
}
