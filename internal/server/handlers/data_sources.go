package handlers

import (
	"dev-insights/internal/server/middleware"
	util "dev-insights/internal/server/utils"
	"dev-insights/internal/shared/datasources"
	"encoding/json"
	"net/http"
	"time"
)

// GetDataSources handles GET /data-sources
func (s *BaseHandler) GetDataSources(w http.ResponseWriter, r *http.Request) {
	category := r.URL.Query().Get("category")

	// Auth context
	groupID, _ := r.Context().Value(middleware.GroupId).(string)

	// Fetch data sources catalogue
	var catalogue []datasources.DataSource
	if category != "" {
		catalogue = datasources.GetByCategory(category)
	} else {
		catalogue = datasources.GetAll()
	}

	// Fetch connections for group (minimal columns) and group by tool
	rows, err := s.db.Query(r.Context(), `SELECT id, tool_id, status, last_verified, created_at, config FROM tool_connections WHERE group_id = $1::bigint`, groupID)
	if err != nil {
		util.RespondWithStatusAndError(w, 500, "Failed to fetch connections for enrichment")
		return
	}
	defer rows.Close()
	type rowConn struct {
		ID           string
		ToolID       string
		Status       string
		LastVerified string
		CreatedAt    string
		Config       map[string]interface{}
	}
	grouped := make(map[string][]rowConn)
	for rows.Next() {
		var id, toolID, status string
		var lastVerified, createdAt *time.Time
		var cfgBytes []byte
		if err := rows.Scan(&id, &toolID, &status, &lastVerified, &createdAt, &cfgBytes); err != nil {
			util.RespondWithStatusAndError(w, 500, "Failed to scan connection")
			return
		}
		var cfg map[string]interface{}
		_ = json.Unmarshal(cfgBytes, &cfg)
		rc := rowConn{ID: id, ToolID: toolID, Status: status}
		if lastVerified != nil {
			rc.LastVerified = lastVerified.Format("2006-01-02T15:04:05Z07:00")
		}
		if createdAt != nil {
			rc.CreatedAt = createdAt.Format("2006-01-02T15:04:05Z07:00")
		}
		rc.Config = cfg
		grouped[toolID] = append(grouped[toolID], rc)
	}
	if err := rows.Err(); err != nil {
		util.RespondWithStatusAndError(w, 500, "Failed to iterate connections")
		return
	}

	// Enrich data sources with connection info
	enriched := make([]map[string]interface{}, 0, len(catalogue))
	for _, ds := range catalogue {
		conns := grouped[ds.ID]
		// Build lightweight single connection summary (or empty) since only one allowed
		var connectionSummary map[string]interface{}
		if len(conns) == 1 {
			c := conns[0]
			connectionSummary = map[string]interface{}{
				"id":            c.ID,
				"status":        c.Status,
				"last_verified": c.LastVerified,
				"created_at":    c.CreatedAt,
			}
		}
		enriched = append(enriched, map[string]interface{}{
			"id":          ds.ID,
			"name":        ds.Name,
			"category":    ds.Category,
			"description": ds.Description,
			"auth_type":   ds.AuthType,
			"config":      ds.Config,
			"enabled":     ds.Enabled,
			"connected":   len(conns) == 1,
			"connection":  connectionSummary,
		})
	}

	resp := map[string]interface{}{
		"message":      "Data sources fetched successfully",
		"data_sources": enriched,
		"categories":   datasources.GetCategories(),
		"count":        len(enriched),
	}
	if category != "" {
		resp["category"] = category
	}
	util.RespondWithJson(w, 200, resp)
}
