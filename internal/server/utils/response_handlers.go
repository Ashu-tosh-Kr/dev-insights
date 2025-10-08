package util

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
)

func RespondWithJson(w http.ResponseWriter, code int, payload interface{}) {
	dat, err := json.Marshal(payload)
	if err != nil {
		log.Fatal("Error converting payload to json")
	}
	w.Header().Add("Content-Type", "application/json")
	w.WriteHeader(code)
	w.Write(dat)

}

func RespondWithStatusAndError(w http.ResponseWriter, code int, err string) {
	RespondWithJson(w, code, struct {
		Success bool   `json:"success"`
		Message string `json:"message"`
	}{
		Success: false,
		Message: err,
	})
}

func RespondWithError(w http.ResponseWriter, err error) {
	if errors.Is(err, Error400{}) {
		RespondWithStatusAndError(w, 400, err.Error())
	} else if errors.Is(err, Error401{}) {
		RespondWithStatusAndError(w, 401, err.Error())
	} else if errors.Is(err, Error403{}) {
		RespondWithStatusAndError(w, 403, err.Error())
	} else if errors.Is(err, Error404{}) {
		RespondWithStatusAndError(w, 404, err.Error())
	} else if errors.Is(err, Error429{}) {
		RespondWithStatusAndError(w, 429, err.Error())
	} else {
		RespondWithStatusAndError(w, 500, err.Error())
	}
}
