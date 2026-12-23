// Package response writes the JSON answers shared by every endpoint.
package response

import (
	"encoding/json"
	"log/slog"
	"net/http"
)

type errorBody struct {
	Error errorDetail `json:"error"`
}

type errorDetail struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Field   string `json:"field,omitempty"`
}

// JSON writes body with the given status.
func JSON(rw http.ResponseWriter, status int, body any) {
	rw.Header().Set("Content-Type", "application/json")
	// Browsers must not guess another type, and run an answer as a script.
	rw.Header().Set("X-Content-Type-Options", "nosniff")
	rw.WriteHeader(status)

	if err := json.NewEncoder(rw).Encode(body); err != nil {
		slog.Error("unable to write response", "error", err)
	}
}

// Error writes an error. The code is stable and meant for programs, the message is meant for developers.
func Error(rw http.ResponseWriter, status int, code, message string) {
	JSON(rw, status, errorBody{Error: errorDetail{Code: code, Message: message}})
}

// FieldError writes a 400 pointing at the invalid field of the request.
func FieldError(rw http.ResponseWriter, field, message string) {
	JSON(rw, http.StatusBadRequest, errorBody{Error: errorDetail{Code: "INVALID_FIELD", Message: message, Field: field}})
}
