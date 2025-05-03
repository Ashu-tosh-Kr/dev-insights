package controllers

import "dev-insights/internal/database"

type Controller struct {
	db database.Service
}

func NewController(db database.Service) *Controller {
	return &Controller{
		db: db,
	}
}
