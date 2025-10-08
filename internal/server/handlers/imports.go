package handlers

import (
	"context"
	"dev-insights/internal/server/middleware"
	"dev-insights/internal/server/services/imports"
	util "dev-insights/internal/server/utils"
	"net/http"
	"strings"
	"time"

	"github.com/hibiken/asynq"
	"github.com/jackc/pgx/v5/pgxpool"
)

type ImportHandler struct {
	db            *pgxpool.Pool
	queue         *asynq.Client
	ImportService *imports.ImportService
}

func NewImportsHandler(db *pgxpool.Pool, queue *asynq.Client) *ImportHandler {
	return &ImportHandler{db: db, ImportService: imports.NewImportService(db), queue: queue}
}

func (s *ImportHandler) GetOrgs(w http.ResponseWriter, r *http.Request) {
	groupId, _ := r.Context().Value(middleware.GroupId).(string)
	toolId := r.URL.Query().Get("tool_id")
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	orgs, err := s.ImportService.GetOrgs(ctx, toolId, groupId)
	if err != nil {
		util.RespondWithError(w, err)
		return
	}
	response := make(map[string]any)
	response["success"] = true
	response["message"] = "Orgs fetched successfully"
	response["data"] = orgs
	util.RespondWithJson(w, 200, response)
}

func (s *ImportHandler) GetProjects(w http.ResponseWriter, r *http.Request) {
	groupId := r.Context().Value(middleware.GroupId).(string)
	toolId := r.URL.Query().Get("tool_id")
	orgIds := strings.Split(r.URL.Query().Get("org_ids"), ",")
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	projects, err := s.ImportService.GetProjects(ctx, groupId, toolId, orgIds)
	if err != nil {
		util.RespondWithError(w, err)
		return
	}
	response := make(map[string]any)
	response["message"] = "Projects fetched successfully"
	response["success"] = true
	response["data"] = projects
	util.RespondWithJson(w, 200, response)
}
