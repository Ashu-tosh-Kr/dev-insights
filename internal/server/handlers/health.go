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

	// Test database connection with a simple ping
	err := s.db.Ping(ctx)
	if err != nil {
		log.Printf("database health check failed: %v", err)
		w.WriteHeader(http.StatusServiceUnavailable)
		jsonResp, _ := json.Marshal(map[string]string{
			"message": "Database unavailable",
			"error":   err.Error(),
		})
		_, _ = w.Write(jsonResp)
		return
	}

	w.WriteHeader(http.StatusOK)
	jsonResp, _ := json.Marshal(map[string]string{
		"message":  "It's healthy",
		"database": "connected",
	})
	_, _ = w.Write(jsonResp)
}
