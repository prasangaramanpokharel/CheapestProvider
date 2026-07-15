// Package httpx holds small HTTP helpers shared across handlers.
package httpx

import (
	"encoding/json"
	"net/http"
)

// ErrorBody is the standard error envelope: {"error": {"code","message"}}.
type ErrorBody struct {
	Error ErrorDetail `json:"error"`
}

// ErrorDetail describes a single error.
type ErrorDetail struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// WriteJSON encodes v as JSON with the given status code.
func WriteJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if v != nil {
		_ = json.NewEncoder(w).Encode(v)
	}
}

// WriteError writes a standard error envelope.
func WriteError(w http.ResponseWriter, status int, code, message string) {
	WriteJSON(w, status, ErrorBody{Error: ErrorDetail{Code: code, Message: message}})
}

// Decode reads and strictly decodes a JSON request body into dst.
func Decode(r *http.Request, dst any) error {
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	return dec.Decode(dst)
}

// DecodeLenient decodes a JSON body without rejecting unknown fields — used by
// wire-compatible endpoints where real clients send fields we don't consume.
func DecodeLenient(r *http.Request, dst any) error {
	return json.NewDecoder(r.Body).Decode(dst)
}
