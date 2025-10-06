package handlers

import (
	util "dev-insights/internal/server/utils"
	"dev-insights/internal/shared/datasources"
	"net/http"
)

// GetDataSources handles GET /data-sources
func (s *BaseHandler) GetDataSources(w http.ResponseWriter, r *http.Request) {
	category := r.URL.Query().Get("category")

	var dataSources []datasources.DataSource
	if category != "" {
		dataSources = datasources.GetByCategory(category)
	} else {
		dataSources = datasources.GetAll()
	}

	response := map[string]interface{}{
		"message":      "Data sources fetched successfully",
		"data_sources": dataSources,
		"categories":   datasources.GetCategories(),
	}

	if category != "" {
		response["category"] = category
		response["count"] = len(dataSources)
	}

	util.RespondWithJson(w, 200, response)
}
