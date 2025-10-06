package handlers

import (
	"github.com/jackc/pgx/v5/pgxpool"
)

type BaseHandler struct {
	db *pgxpool.Pool
}

func NewBaseHandler(db *pgxpool.Pool) *BaseHandler {
	return &BaseHandler{
		db: db,
	}
}
