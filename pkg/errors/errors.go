// Package errors defines typed API errors carrying an HTTP status, a stable
// machine code, and a client-safe message. HTTP layers render them into the
// standard error envelope; no business logic lives here.
package errors

import "fmt"

// Error is a typed API error. Status is the HTTP status, Code is the stable
// machine-readable code (e.g. "not_found"), Message is client-safe text.
type Error struct {
	Status  int
	Code    string
	Message string
}

func (e *Error) Error() string { return fmt.Sprintf("%s: %s", e.Code, e.Message) }

// New builds an Error with an explicit status, code, and message.
func New(status int, code, message string) *Error {
	return &Error{Status: status, Code: code, Message: message}
}

// As reports whether err is an *Error and returns it.
func As(err error) (*Error, bool) {
	e, ok := err.(*Error)
	return e, ok
}

// Constructors for the common store-mapped failures. Codes match those already
// returned by the API so responses stay wire-compatible. Use New for any other
// status/code the store mapping doesn't cover.

func NotFound(message string) *Error { return New(404, "not_found", message) }
func Conflict(message string) *Error { return New(409, "conflict", message) }
func Internal(message string) *Error { return New(500, "internal_error", message) }
