// Package log provides a pre-configured *slog.Logger for the application.
package log

import (
	"log/slog"
	"os"
	"strings"
)

// New builds a JSON-structured logger at the given level.
func New(level string) *slog.Logger {
	opts := &slog.HandlerOptions{Level: parseLevel(level, slog.LevelInfo)}

	var handler slog.Handler
	handler = slog.NewJSONHandler(os.Stdout, opts)

	return slog.New(handler)
}

// parseLevel maps a textual level to a slog.Level, defaulting to def.
func parseLevel(level string, def slog.Level) slog.Level {
	switch strings.ToLower(strings.TrimSpace(level)) {
	case "debug":
		return slog.LevelDebug
	case "warn", "warning":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	case "":
		return def
	default:
		return def
	}
}
