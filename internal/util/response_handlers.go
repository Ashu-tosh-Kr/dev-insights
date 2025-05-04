package util

import (
	"encoding/json"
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

func RespondWithError(w http.ResponseWriter, code int, err string) {
	RespondWithJson(w, code, struct {
		success bool
		message string
	}{
		success: false,
		message: err,
	})
}
