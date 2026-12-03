package httputils

import (
	"encoding/json"
	"log"
	"net/http"
	"strings"
	"time"
)

// RespondWithError sends an error response with the specified status code and message.
func RespondWithError(w http.ResponseWriter, code int, message string) {
	RespondWithJSON(w, code, map[string]string{"error": message})
}

// RespondWithJSON sends a JSON response with the specified status code and payload.
func RespondWithJSON(w http.ResponseWriter, code int, payload interface{}) {
	response, err := json.Marshal(payload)
	if err != nil {
		log.Printf("Error marshaling JSON response: %v", err)
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(`{"error":"Internal server error"}`))
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	w.Write(response)
}

// HandleError maps common error phrases to HTTP status codes.
func HandleError(w http.ResponseWriter, err error, defaultMessage string) {
	log.Printf("%s: %v", defaultMessage, err)

	if strings.Contains(strings.ToLower(err.Error()), "not found") {
		RespondWithError(w, http.StatusNotFound, err.Error())
		return
	}

	if isValidationError(err) {
		RespondWithError(w, http.StatusBadRequest, err.Error())
		return
	}

	RespondWithError(w, http.StatusInternalServerError, defaultMessage)
}

func isValidationError(err error) bool {
	validationPhrases := []string{
		"required",
		"invalid",
		"must be",
		"cannot be",
		"already exists",
		"format",
	}

	errMsg := strings.ToLower(err.Error())
	for _, phrase := range validationPhrases {
		if strings.Contains(errMsg, phrase) {
			return true
		}
	}
	return false
}

// GetCurrentDate returns the current time in UTC.
func GetCurrentDate() time.Time {
	return time.Now().UTC()
}
