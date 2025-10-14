package middleware

import (
	"context"
	util "dev-insights/internal/server/utils"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type ctxKeys string

var (
	UserId        = ctxKeys("user_id")
	GroupId       = ctxKeys("group_id")
	UserEmail     = ctxKeys("user_email")
	UserName      = ctxKeys("user_name")
	UserCreatedAt = ctxKeys("user_created_at")
	UserUpdatedAt = ctxKeys("user_updated_at")
)

// JWTAuth returns middleware that validates JWT tokens and enriches context with user & group info.
func JWTAuth(db *pgxpool.Pool) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Get token from Authorization header
			authHeader := r.Header.Get("Authorization")
			if authHeader == "" {
				util.RespondWithStatusAndError(w, 401, "Authorization header required")
				return
			}

			// Check if token starts with "Bearer "
			tokenParts := strings.Split(authHeader, " ")
			if len(tokenParts) != 2 || tokenParts[0] != "Bearer" {
				util.RespondWithStatusAndError(w, 401, "Invalid authorization header format")
				return
			}

			tokenString := tokenParts[1]

			// Validate token
			claims, err := util.ValidateJWT(tokenString)
			if err != nil {
				util.RespondWithStatusAndError(w, 401, "Invalid or expired token")
				return
			}

			// Fetch full user fields (single query) and store individually
			var name, email string
			var groupID *int64
			var createdAt, updatedAt *time.Time
			userRowFound := false
			if db != nil {
				if err := db.QueryRow(r.Context(), "SELECT name, email, group_id, created_at, updated_at FROM users WHERE id = $1", claims.UserID).
					Scan(&name, &email, &groupID, &createdAt, &updatedAt); err == nil {
					userRowFound = true
				}
			}

			// If user row not found in DB, reject (token might be stale) – ensures downstream can rely on presence
			if !userRowFound {
				util.RespondWithStatusAndError(w, 401, "User not found")
				return
			}

			// Require group membership for most routes, but allow exceptions for
			// routes under /groups (e.g., join/create/list flows)
			path := r.URL.Path
			exemptNoGroup := strings.Contains(path, "/groups")
			if !exemptNoGroup {
				if groupID == nil || *groupID == 0 {
					util.RespondWithStatusAndError(w, 400, "User must belong to a group")
					return
				}
			}

			// Build context (no fallbacks now that row is enforced)
			ctx := context.WithValue(r.Context(), UserId, claims.UserID)
			ctx = context.WithValue(ctx, UserEmail, email)
			ctx = context.WithValue(ctx, UserName, name)
			// Store GroupId as int64 directly (0 when absent/exempt)
			if groupID != nil {
				ctx = context.WithValue(ctx, GroupId, *groupID)
			} else {
				ctx = context.WithValue(ctx, GroupId, int64(0))
			}
			ctx = context.WithValue(ctx, UserCreatedAt, createdAt.Format(time.RFC3339))
			ctx = context.WithValue(ctx, UserUpdatedAt, updatedAt.Format(time.RFC3339))

			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}
