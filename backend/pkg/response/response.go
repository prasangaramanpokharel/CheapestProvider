// Package response centralizes writing HTTP responses in the gateway's standard
// wire format: success bodies are encoded as-is; errors use the envelope
// {"error":{"code","message"}}. No handler should build this JSON by hand.
package response

import (
	"encoding/json"
	"net/http"

	apperr "github.com/prasanga/ai-gateway/pkg/errors"
)

// ErrorBody is the standard error envelope.
type ErrorBody struct {
	Error ErrorDetail `json:"error"`
}

// ErrorDetail describes a single error.
type ErrorDetail struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// JSON encodes v with the given status. A nil v writes only the status line.
func JSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if v != nil {
		_ = json.NewEncoder(w).Encode(v)
	}
}

// Err writes the standard error envelope with an explicit status/code/message.
func Err(w http.ResponseWriter, status int, code, message string) {
	JSON(w, status, ErrorBody{Error: ErrorDetail{Code: code, Message: message}})
}

// Fail renders a typed *errors.Error (falling back to 500) into the envelope.
func Fail(w http.ResponseWriter, err error) {
	if e, ok := apperr.As(err); ok {
		Err(w, e.Status, e.Code, e.Message)
		return
	}
	Err(w, http.StatusInternalServerError, "internal_error", "internal server error")
}
