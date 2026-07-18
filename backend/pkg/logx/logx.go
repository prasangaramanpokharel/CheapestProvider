// Package logx builds the application's slog.Logger. It centralizes handler
// choice so every entrypoint logs in one consistent format.
package logx

import (
	"log/slog"
	"os"
	"strings"
)

// New returns a logger for the given environment. Production ("production" or
// "prod") logs JSON; everything else logs human-readable text.
func New(env string) *slog.Logger {
	switch strings.ToLower(env) {
	case "production", "prod":
		return slog.New(slog.NewJSONHandler(os.Stdout, nil))
	default:
		return slog.New(slog.NewTextHandler(os.Stdout, nil))
	}
}
