package controllers

import (
	"cloud.google.com/go/firestore"
)

type Controller struct {
	db *firestore.Client
}

func NewController(db *firestore.Client) *Controller {
	return &Controller{
		db: db,
	}
}
