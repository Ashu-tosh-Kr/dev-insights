package controllers

import (
	"context"
	"dev-insights/internal/util"
	"encoding/json"
	"fmt"
	"net/http"
)

type User struct {
	Name     string `json:"name" firestore:"name"`
	Email    string `json:"email" firestore:"email"`
	Password string `json:"password" firestore:"password"`
}

func (s *Controller) GetUserHandler(w http.ResponseWriter, r *http.Request) {
	// Handler logic to get user

}

func (s *Controller) CreateUserHandler(w http.ResponseWriter, r *http.Request) {

	var user User
	if err := json.NewDecoder(r.Body).Decode(&user); err != nil {
		util.RespondWithError(w, 400, fmt.Sprintf("Request body is malformed: %v", err))
	}
	ctx := context.Background()
	_, res, err := s.db.Collection("users").Add(ctx, user)
	if err != nil {
		util.RespondWithError(w, 400, fmt.Sprintf("Error writing to db: %v", err))
	}

	util.RespondWithJson(w, 201, res)

}
