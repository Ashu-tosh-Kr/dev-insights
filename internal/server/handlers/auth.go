package handlers

import (
	"context"
	"dev-insights/internal/util"
	"encoding/json"
	"fmt"
	"net/http"

	"golang.org/x/crypto/bcrypt"
	"google.golang.org/api/iterator"
)

func (s *BaseHandler) Signin(w http.ResponseWriter, r *http.Request) {
	// Handler logic to get user

}

func (s *BaseHandler) Signup(w http.ResponseWriter, r *http.Request) {

	type Body struct {
		Name     string `json:"name" firestore:"name"`
		Email    string `json:"email" firestore:"email"`
		Password string `json:"password" firestore:"password"`
	}
	var body Body
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		util.RespondWithError(w, 400, fmt.Sprintf("Request body is malformed: %v", err))
	}

	ctx := context.Background()
	iter := s.db.Collection("users").Where("email", "==", body.Email).Documents(ctx)
	defer iter.Stop()

	if doc, err := iter.Next(); err == nil && doc.Exists() {
		util.RespondWithError(w, 403, "A user with this email already exists")
		return
	} else if err != iterator.Done && err != nil {
		util.RespondWithError(w, 500, fmt.Sprintf("Error checking for existing email: %v", err))
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(body.Password), 10)
	if err != nil {
		util.RespondWithError(w, 500, fmt.Sprintf("Error generating hash: %v", err))
	}

	body.Password = string(hash)
	_, res, err := s.db.Collection("users").Add(ctx, body)
	if err != nil {
		util.RespondWithError(w, 400, fmt.Sprintf("Error writing to db: %v", err))
	}

	util.RespondWithJson(w, 201, res)

}
