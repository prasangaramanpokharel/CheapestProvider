package httpx

import (
	"encoding/json"
	"net/http"

	"github.com/prasanga/ai-gateway/pkg/response"
)

// WriteJSON encodes v as JSON with the given status code.
func WriteJSON(w http.ResponseWriter, status int, v any) {
	response.JSON(w, status, v)
}

// WriteError writes a standard error envelope.
func WriteError(w http.ResponseWriter, status int, code, message string) {
	response.Err(w, status, code, message)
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
