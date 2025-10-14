package handlers

import (
	"context"
	"dev-insights/internal/server/middleware"
	"dev-insights/internal/server/services/imports"
	util "dev-insights/internal/server/utils"
	"dev-insights/internal/shared/constants"
	"dev-insights/internal/shared/datasources"
	"dev-insights/internal/shared/jobs"
	"encoding/json"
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
	groupId, _ := r.Context().Value(middleware.GroupId).(int64)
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
	groupId := r.Context().Value(middleware.GroupId).(int64)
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

func (s *ImportHandler) TriggerImportJob(w http.ResponseWriter, r *http.Request) {
	// Decode into a typed struct so projects is []string
	var body struct {
		ToolID   string   `json:"tool_id"`
		Projects []string `json:"projects"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		util.RespondWithStatusAndError(w, 400, "Malformed request body")
		return
	}
	if body.ToolID == "" {
		util.RespondWithStatusAndError(w, 400, "tool_id is required")
		return
	}
	if len(body.Projects) == 0 {
		util.RespondWithStatusAndError(w, 400, "projects must be a non-empty array of strings")
		return
	}

	if _, ok := datasources.GetByID(body.ToolID); !ok {
		util.RespondWithStatusAndError(w, 404, "Invalid tool_id")
		return
	}

	payloadObj := jobs.ImportJobPayload{Projects: body.Projects, ToolId: body.ToolID}
	payload, err := json.Marshal(payloadObj)
	if err != nil {
		util.RespondWithStatusAndError(w, 500, "Failed to marshal job payload")
		return
	}
	task := asynq.NewTask(constants.IMPORT_JOB, payload)
	if _, err := s.queue.Enqueue(task); err != nil {
		util.RespondWithStatusAndError(w, 500, err.Error())
		return
	}
	util.RespondWithJson(w, 200, map[string]any{"message": "Import has been scheduled"})
}
