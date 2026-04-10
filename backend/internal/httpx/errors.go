// Package httpx holds HTTP helpers shared across handlers: standardized
// error responses, middleware, and request validation. Named httpx to avoid
// a naming conflict with the stdlib net/http package at the import level.
package httpx

import (
	"encoding/json"
	"log/slog"
	"net/http"
)

// ErrorResponse is the standard error shape: {"error": "<message>"}.
type ErrorResponse struct {
	Error string `json:"error"`
}

// ValidationErrorResponse extends ErrorResponse with a fields map for 400
// validation failures, per the assignment's required shape:
//
//	{"error": "validation failed", "fields": {"email": "is required"}}
type ValidationErrorResponse struct {
	Error  string            `json:"error"`
	Fields map[string]string `json:"fields"`
}

// RespondJSON writes any value as JSON with the given status code.
func RespondJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		slog.Error("failed to encode response", "error", err)
	}
}

// RespondError writes a standard error response with the given status.
func RespondError(w http.ResponseWriter, status int, message string) {
	RespondJSON(w, status, ErrorResponse{Error: message})
}

// RespondValidationError writes a 400 with the standardized validation shape.
func RespondValidationError(w http.ResponseWriter, fields map[string]string) {
	RespondJSON(w, http.StatusBadRequest, ValidationErrorResponse{
		Error:  "validation failed",
		Fields: fields,
	})
}

// Common error shortcuts used by handlers.

func BadRequest(w http.ResponseWriter, message string) {
	RespondError(w, http.StatusBadRequest, message)
}

func Unauthorized(w http.ResponseWriter) {
	RespondError(w, http.StatusUnauthorized, "unauthorized")
}

func InvalidCredentials(w http.ResponseWriter) {
	RespondError(w, http.StatusUnauthorized, "invalid credentials")
}

func Forbidden(w http.ResponseWriter) {
	RespondError(w, http.StatusForbidden, "forbidden")
}

func NotFound(w http.ResponseWriter) {
	RespondError(w, http.StatusNotFound, "not found")
}

// InternalError logs the underlying error and returns a generic 500 response.
// The actual error is never sent to the client.
func InternalError(w http.ResponseWriter, err error) {
	slog.Error("internal server error", "error", err)
	RespondError(w, http.StatusInternalServerError, "internal server error")
}
