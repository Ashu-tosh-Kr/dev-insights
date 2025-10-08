package handlers

import (
	"context"
	util "dev-insights/internal/server/utils"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/jackc/pgx/v5"
	"golang.org/x/crypto/bcrypt"
)

func (s *BaseHandler) Signin(w http.ResponseWriter, r *http.Request) {
	type Body struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	var body Body
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		util.RespondWithStatusAndError(w, 400, "Malformed body")
		return
	}

	ctx := context.Background()

	var storedPassword string
	var userID string
	var userName string

	err := s.db.QueryRow(ctx,
		"SELECT id, name, password FROM users WHERE email = $1",
		body.Email).Scan(&userID, &userName, &storedPassword)

	if err != nil {
		if err == pgx.ErrNoRows {
			util.RespondWithStatusAndError(w, 401, "User not found")
		} else {
			util.RespondWithStatusAndError(w, 500, "Error fetching user data")
		}
		return
	}

	// Compare the provided password with the stored hash
	if err := bcrypt.CompareHashAndPassword([]byte(storedPassword), []byte(body.Password)); err != nil {
		util.RespondWithStatusAndError(w, 401, "Incorrect password")
		return
	}

	// Generate JWT token
	token, err := util.GenerateJWT(userID, body.Email, userName)
	if err != nil {
		util.RespondWithStatusAndError(w, 500, "Failed to generate token")
		return
	}

	// Return success response with user info and token
	response := map[string]interface{}{
		"message": "Sign in successful",
		"token":   token,
		"user": map[string]string{
			"id":    userID,
			"name":  userName,
			"email": body.Email,
		},
	}

	util.RespondWithJson(w, 200, response)
}

func (s *BaseHandler) Signup(w http.ResponseWriter, r *http.Request) {
	type Body struct {
		Name     string `json:"name"`
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	var body Body
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		util.RespondWithStatusAndError(w, 400, fmt.Sprintf("Request body is malformed: %v", err))
		return
	}

	ctx := context.Background()

	// Check if user already exists
	var existingUserID string
	err := s.db.QueryRow(ctx, "SELECT id FROM users WHERE email = $1", body.Email).Scan(&existingUserID)
	if err == nil {
		util.RespondWithStatusAndError(w, 403, "A user with this email already exists")
		return
	} else if err != pgx.ErrNoRows {
		util.RespondWithStatusAndError(w, 500, fmt.Sprintf("Error checking for existing email: %v", err))
		return
	}

	// Hash the password
	hash, err := bcrypt.GenerateFromPassword([]byte(body.Password), 10)
	if err != nil {
		util.RespondWithStatusAndError(w, 500, fmt.Sprintf("Error generating hash: %v", err))
		return
	}

	// Insert new user
	var newUserID string
	err = s.db.QueryRow(ctx,
		"INSERT INTO users (name, email, password) VALUES ($1, $2, $3) RETURNING id",
		body.Name, body.Email, string(hash)).Scan(&newUserID)
	if err != nil {
		util.RespondWithStatusAndError(w, 400, fmt.Sprintf("Error writing to db: %v", err))
		return
	}

	response := map[string]interface{}{
		"message": "User created successfully",
		"user": map[string]string{
			"id":    newUserID,
			"name":  body.Name,
			"email": body.Email,
		},
	}

	util.RespondWithJson(w, 201, response)
}
