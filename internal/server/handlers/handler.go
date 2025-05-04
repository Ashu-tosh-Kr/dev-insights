package handlers

import (
	"cloud.google.com/go/firestore"
)

type BaseHandler struct {
	db *firestore.Client
}

func NewBaseHandler(db *firestore.Client) *BaseHandler {
	return &BaseHandler{
		db: db,
	}
}
