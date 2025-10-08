package handlers

import (
	"context"
	"dev-insights/internal/server/middleware"
	util "dev-insights/internal/server/utils"
	"encoding/json"
	"net/http"
	"time"
)

// ConnectTool handles POST /connections
func (s *BaseHandler) ConnectTool(w http.ResponseWriter, r *http.Request) {
	var body struct {
		ToolID string                 `json:"tool_id"`
		Config map[string]interface{} `json:"config"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		util.RespondWithStatusAndError(w, 400, "Invalid request body")
		return
	}

	// Validate required fields
	if body.ToolID == "" {
		util.RespondWithStatusAndError(w, 400, "tool_id is required")
		return
	}
	if body.Config == nil {
		util.RespondWithStatusAndError(w, 400, "config is required")
		return
	}

	// Middleware guarantees these values exist
	groupID, _ := r.Context().Value(middleware.GroupId).(string)

	// Use shared service
	ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
	defer cancel()

	connection, err := s.ConnectionService.CreateConnection(ctx, body.ToolID, body.Config, groupID)
	if err != nil {
		util.RespondWithStatusAndError(w, 400, err.Error())
		return
	}

	// Return success response
	apiResponse := map[string]interface{}{
		"message":       "Tool connected successfully",
		"connection_id": connection.ID,
		"tool_id":       connection.ToolID,
		"status":        connection.Status,
		"created_at":    connection.CreatedAt.Format(time.RFC3339),
	}

	util.RespondWithJson(w, 201, apiResponse)
}
