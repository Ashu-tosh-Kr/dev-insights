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

func (s *ImportHandler) TriggerImportJob(w http.ResponseWriter, r *http.Request) {
	var body map[string]any
	err := json.NewDecoder(r.Body).Decode(&body)
	if err != nil {
		util.RespondWithStatusAndError(w, 400, "Marlformed request body")
	}
	toolId := body["tool_id"].(string)
	payloadObj := jobs.ImportJobPayload{Projects: body["projects"].([]string), ToolId: toolId}

	_, ok := datasources.GetByID(toolId)
	if !ok {
		util.RespondWithStatusAndError(w, 404, "Invalid tool_id")
	}

	payload, err := json.Marshal(payloadObj)
	if err != nil {
		util.RespondWithStatusAndError(w, 500, "Something went wrong")
	}
	task := asynq.NewTask(constants.IMPORT_JOB, payload)
	s.queue.Enqueue(task)
	util.RespondWithJson(w, 200, "Import has been scheduled")
}
