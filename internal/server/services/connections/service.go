package connections

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type ConnectionService struct {
	db         *pgxpool.Pool
	strategies *StrategyFactory
}

func NewConnectionService(db *pgxpool.Pool, factory *StrategyFactory) *ConnectionService {
	return &ConnectionService{db: db, strategies: factory}
}

type Connection struct {
	ID           string                 `json:"id"`
	GroupID      string                 `json:"group_id"`
	ToolID       string                 `json:"tool_id"`
	Config       map[string]interface{} `json:"config"`
	Status       string                 `json:"status"`
	LastVerified time.Time              `json:"last_verified"`
	CreatedAt    time.Time              `json:"created_at"`
	UpdatedAt    time.Time              `json:"updated_at"`
}

// CreateConnection inserts a new tool connection scoped to (group, tool). Only one allowed per pair.
func (s *ConnectionService) CreateConnection(ctx context.Context, toolID string, config map[string]interface{}, groupID string) (*Connection, error) {
	strategy := s.strategies.Get(toolID)
	if strategy == nil {
		return nil, fmt.Errorf("unsupported tool_id: %s", toolID)
	}
	if config == nil {
		return nil, errors.New("config is required")
	}
	if _, err := strategy.Validate(ctx, config); err != nil {
		return nil, err
	}
	var existingID string
	if err := s.db.QueryRow(ctx, "SELECT id FROM tool_connections WHERE group_id = $1 AND tool_id = $2", groupID, toolID).Scan(&existingID); err == nil {
		return nil, fmt.Errorf("connection already exists for tool '%s' in this group", toolID)
	} else if err != pgx.ErrNoRows {
		return nil, err
	}
	cfgJSON, err := json.Marshal(config)
	if err != nil {
		return nil, err
	}
	var c Connection
	if err := s.db.QueryRow(ctx, `
		INSERT INTO tool_connections (group_id, tool_id, config, status)
		VALUES ($1,$2,$3,'active')
		RETURNING id, group_id, tool_id, status, last_verified, created_at, updated_at`,
		groupID, toolID, cfgJSON,
	).Scan(&c.ID, &c.GroupID, &c.ToolID, &c.Status, &c.LastVerified, &c.CreatedAt, &c.UpdatedAt); err != nil {
		return nil, err
	}
	c.Config = config
	return &c, nil
}
