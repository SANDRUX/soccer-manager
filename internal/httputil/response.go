// Package httputil provides helpers for writing consistent JSON responses.
// Both handler and middleware packages import this; it must not import either.
package httputil

import (
	"encoding/json"
	"net/http"
)

// envelope is the standard JSON wrapper for all API responses.
type envelope struct {
	Data    any    `json:"data,omitempty"`
	Message string `json:"message,omitempty"`
	Error   string `json:"error,omitempty"`
}

// WriteJSON serialises v as JSON with the given HTTP status code.
func WriteJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// WriteSuccess writes a successful response with an optional human-readable message.
func WriteSuccess(w http.ResponseWriter, status int, message string, data any) {
	WriteJSON(w, status, envelope{Data: data, Message: message})
}

// WriteError writes a structured error response.
func WriteError(w http.ResponseWriter, status int, message string) {
	WriteJSON(w, status, envelope{Error: message})
}
