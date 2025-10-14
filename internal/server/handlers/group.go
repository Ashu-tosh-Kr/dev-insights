package handlers

import (
	"dev-insights/internal/server/middleware"
	util "dev-insights/internal/server/utils"
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
)

// CreateGroup handles POST /group/create
func (s *BaseHandler) CreateGroup(w http.ResponseWriter, r *http.Request) {
	type Body struct {
		Name string `json:"name"`
	}

	var body Body
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		util.RespondWithStatusAndError(w, 400, "Malformed request body")
		return
	}

	if body.Name == "" {
		util.RespondWithStatusAndError(w, 400, "Group name is required")
		return
	}

	// Get user ID from context (set by JWT middleware)
	userID, ok := r.Context().Value(middleware.UserId).(string)
	if !ok {
		util.RespondWithStatusAndError(w, 401, "User not authenticated")
		return
	}

	// Check if user is already in a group
	var existingGroupID string
	err := s.db.QueryRow(r.Context(),
		"SELECT group_id FROM users WHERE id = $1 AND group_id IS NOT NULL", userID).Scan(&existingGroupID)
	if err == nil {
		util.RespondWithStatusAndError(w, 409, "User is already a member of another group")
		return
	} else if err != pgx.ErrNoRows {
		util.RespondWithStatusAndError(w, 500, "Error checking user's group membership")
		return
	}

	// Start a transaction
	tx, err := s.db.Begin(r.Context())
	if err != nil {
		util.RespondWithStatusAndError(w, 500, "Failed to start transaction")
		return
	}
	defer tx.Rollback(r.Context())

	// Create the group
	var groupID int64
	err = tx.QueryRow(r.Context(),
		"INSERT INTO groups (name, created_by) VALUES ($1, $2) RETURNING id",
		body.Name, userID).Scan(&groupID)
	if err != nil {
		util.RespondWithStatusAndError(w, 500, "Failed to create group")
		return
	}

	// Update the creator's group_id to join the group
	_, err = tx.Exec(r.Context(),
		"UPDATE users SET group_id = $1 WHERE id = $2",
		groupID, userID)
	if err != nil {
		util.RespondWithStatusAndError(w, 500, "Failed to add creator to group")
		return
	}

	// Commit the transaction
	if err = tx.Commit(r.Context()); err != nil {
		util.RespondWithStatusAndError(w, 500, "Failed to commit transaction")
		return
	}

	response := map[string]interface{}{
		"message": "Group created successfully",
		"group": map[string]interface{}{
			"id":         groupID,
			"name":       body.Name,
			"created_by": userID,
		},
	}

	util.RespondWithJson(w, 201, response)
}

// JoinGroup handles POST /groups/{groupID}/join
func (s *BaseHandler) JoinGroup(w http.ResponseWriter, r *http.Request) {
	// Get group ID from URL parameter
	groupID := chi.URLParam(r, "groupID")
	if groupID == "" {
		util.RespondWithStatusAndError(w, 400, "Group ID is required in URL")
		return
	}

	// Get user ID from context (set by JWT middleware)
	userID, ok := r.Context().Value(middleware.UserId).(string)
	if !ok {
		util.RespondWithStatusAndError(w, 401, "User not authenticated")
		return
	}

	// Check if group exists
	var groupName string
	err := s.db.QueryRow(r.Context(),
		"SELECT name FROM groups WHERE id = $1", groupID).Scan(&groupName)
	if err != nil {
		if err == pgx.ErrNoRows {
			util.RespondWithStatusAndError(w, 404, "Group not found")
		} else {
			util.RespondWithStatusAndError(w, 500, "Error checking group existence")
		}
		return
	}

	// Check if user is already in a group
	var existingGroupID string
	err = s.db.QueryRow(r.Context(),
		"SELECT group_id FROM users WHERE id = $1 AND group_id IS NOT NULL", userID).Scan(&existingGroupID)
	if err == nil {
		if existingGroupID == groupID {
			util.RespondWithStatusAndError(w, 409, "User is already a member of this group")
		} else {
			util.RespondWithStatusAndError(w, 409, "User is already a member of another group")
		}
		return
	} else if err != pgx.ErrNoRows {
		util.RespondWithStatusAndError(w, 500, "Error checking membership")
		return
	}

	// Add user to group by updating their group_id
	_, err = s.db.Exec(r.Context(),
		"UPDATE users SET group_id = $1 WHERE id = $2",
		groupID, userID)
	if err != nil {
		util.RespondWithStatusAndError(w, 500, "Failed to join group")
		return
	}

	response := map[string]interface{}{
		"message": "Successfully joined group",
		"group": map[string]interface{}{
			"id":   groupID,
			"name": groupName,
		},
	}

	util.RespondWithJson(w, 200, response)
}

// ListGroups handles GET /group/list
func (s *BaseHandler) ListGroups(w http.ResponseWriter, r *http.Request) {
	// Simple query to get all groups
	rows, err := s.db.Query(r.Context(), "SELECT id, name, created_by, created_at, updated_at FROM groups ORDER BY created_at DESC")
	if err != nil {
		util.RespondWithStatusAndError(w, 500, "Failed to fetch groups")
		return
	}
	defer rows.Close()

	var groups []map[string]interface{}
	for rows.Next() {
		var groupID int64
		var name, createdBy string
		var createdAt, updatedAt time.Time

		err := rows.Scan(&groupID, &name, &createdBy, &createdAt, &updatedAt)
		if err != nil {
			log.Println("Error scanning group row:", err)
			util.RespondWithStatusAndError(w, 500, "Error scanning group data")
			return
		}

		group := map[string]interface{}{
			"id":         groupID,
			"name":       name,
			"created_by": createdBy,
			"created_at": createdAt.Format(time.RFC3339),
			"updated_at": updatedAt.Format(time.RFC3339),
		}

		groups = append(groups, group)
	}

	if err = rows.Err(); err != nil {
		util.RespondWithStatusAndError(w, 500, "Error reading group data")
		return
	}

	response := map[string]interface{}{
		"message": "Groups fetched successfully",
		"groups":  groups,
	}

	util.RespondWithJson(w, 200, response)
}
