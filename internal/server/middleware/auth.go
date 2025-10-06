package middleware

import (
	"context"
	util "dev-insights/internal/server/utils"
	"net/http"
	"strings"
)

// JWTAuth middleware validates JWT tokens
func JWTAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Get token from Authorization header
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			util.RespondWithError(w, 401, "Authorization header required")
			return
		}

		// Check if token starts with "Bearer "
		tokenParts := strings.Split(authHeader, " ")
		if len(tokenParts) != 2 || tokenParts[0] != "Bearer" {
			util.RespondWithError(w, 401, "Invalid authorization header format")
			return
		}

		tokenString := tokenParts[1]

		// Validate token
		claims, err := util.ValidateJWT(tokenString)
		if err != nil {
			util.RespondWithError(w, 401, "Invalid or expired token")
			return
		}

		// Add user info to request context
		ctx := context.WithValue(r.Context(), "user_id", claims.UserID)
		ctx = context.WithValue(ctx, "user_email", claims.Email)
		ctx = context.WithValue(ctx, "user_name", claims.Name)

		// Call next handler with updated context
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
