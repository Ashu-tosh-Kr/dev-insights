package handlers

import (
	"dev-insights/internal/server/services/connections"

	"github.com/jackc/pgx/v5/pgxpool"
)

type BaseHandler struct {
	db                *pgxpool.Pool
	ConnectionService *connections.ConnectionService
}

func NewBaseHandler(db *pgxpool.Pool) *BaseHandler {
	factory := connections.NewStrategyFactory()
	return &BaseHandler{db: db, ConnectionService: connections.NewConnectionService(db, factory)}
}
