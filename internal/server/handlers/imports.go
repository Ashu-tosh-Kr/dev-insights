package handlers

import (
	"context"
	"dev-insights/internal/server/middleware"
	"dev-insights/internal/server/services/imports"
	util "dev-insights/internal/server/utils"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type ImportHandler struct {
	db            *pgxpool.Pool
	ImportService *imports.ImportService
}

func NewImportsHandler(db *pgxpool.Pool) *ImportHandler {
	return &ImportHandler{db: db, ImportService: imports.NewImportService(db)}
}

func (s *ImportHandler) GetOrgs(w http.ResponseWriter, r *http.Request) {
	groupId, _ := r.Context().Value(middleware.GroupId).(string)
	toolId := r.URL.Query().Get("tool_id")
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	orgs, err := s.ImportService.GetOrgs(ctx, toolId, groupId)
	if err != nil {
		util.RespondWithStatusAndError(w, 500, err.Error())
		return
	}
	util.RespondWithJson(w, 200, orgs)
}
