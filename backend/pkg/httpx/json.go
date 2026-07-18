package httpx

import (
	"encoding/json"
	"net/http"

	"github.com/prasanga/ai-gateway/pkg/response"
)

// maxRequestBytes caps request-body decoding so a client cannot exhaust memory
// with an oversized payload. Chat/message bodies are the largest legitimate
// input and sit well under this.
const maxRequestBytes = 5 << 20 // 5 MiB

// WriteJSON encodes v as JSON with the given status code.
func WriteJSON(w http.ResponseWriter, status int, v any) {
	response.JSON(w, status, v)
}

// WriteError writes a standard error envelope.
func WriteError(w http.ResponseWriter, status int, code, message string) {
	response.Err(w, status, code, message)
}

// Decode reads and strictly decodes a JSON request body into dst. The body is
// capped at maxRequestBytes.
func Decode(r *http.Request, dst any) error {
	dec := json.NewDecoder(http.MaxBytesReader(nil, r.Body, maxRequestBytes))
	dec.DisallowUnknownFields()
	return dec.Decode(dst)
}

// DecodeLenient decodes a JSON body without rejecting unknown fields — used by
// wire-compatible endpoints where real clients send fields we don't consume.
// The body is capped at maxRequestBytes.
func DecodeLenient(r *http.Request, dst any) error {
	return json.NewDecoder(http.MaxBytesReader(nil, r.Body, maxRequestBytes)).Decode(dst)
}
