package handlers

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"time"
)

func (s *BaseHandler) HealthHandler(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
	defer cancel()

	_, err := s.db.Collection("health-check").Doc("ping").Get(ctx)
	if err != nil {
		log.Fatalf("db down: %v", err)
	}

	jsonResp, _ := json.Marshal(map[string]string{
		"message": "It's healthy",
	})
	_, _ = w.Write(jsonResp)

}
