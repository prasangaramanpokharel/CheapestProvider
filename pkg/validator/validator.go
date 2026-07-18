// Package validator wraps go-playground/validator with a shared instance and a
// concise first-error message suitable for API responses.
package validator

import (
	"strings"

	"github.com/go-playground/validator/v10"
)

var v = validator.New(validator.WithRequiredStructEnabled())

// Struct validates s by its `validate` tags, returning a single human-readable
// message for the first failing field, or "" when valid.
func Struct(s any) string {
	err := v.Struct(s)
	if err == nil {
		return ""
	}
	var ve validator.ValidationErrors
	if !asValidationErrors(err, &ve) || len(ve) == 0 {
		return "invalid request"
	}
	return message(ve[0])
}

func asValidationErrors(err error, dst *validator.ValidationErrors) bool {
	if ve, ok := err.(validator.ValidationErrors); ok {
		*dst = ve
		return true
	}
	return false
}

func message(fe validator.FieldError) string {
	field := strings.ToLower(fe.Field())
	switch fe.Tag() {
	case "required":
		return field + " is required"
	case "email":
		return field + " must be a valid email"
	case "min":
		return field + " must be at least " + fe.Param() + " characters"
	case "max":
		return field + " must be at most " + fe.Param() + " characters"
	default:
		return field + " is invalid"
	}
}
