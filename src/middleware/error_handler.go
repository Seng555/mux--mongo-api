package middleware

import (
	"encoding/json"
	"net/http"

	"mux-mongo-api/src/model"
)

func HandleUnauthorized(w http.ResponseWriter, message string) {
	w.Header().Set("WWW-Authenticate", "Bearer")
	writeError(w, http.StatusUnauthorized, message)
}

func HandleBadRequest(w http.ResponseWriter, message string) {
	writeError(w, http.StatusBadRequest, message)
}

func HandleServerError(w http.ResponseWriter, message string) {
	writeError(w, http.StatusInternalServerError, message)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeResponse(w, model.NewErrorResponse(status, message), status)
}

func writeResponse(w http.ResponseWriter, response *model.Response, status int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	if err := json.NewEncoder(w).Encode(response); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

// WriteJSON is used by the controllers for successful responses.
func WriteJSON(w http.ResponseWriter, response *model.Response, status int) {
	writeResponse(w, response, status)
}
