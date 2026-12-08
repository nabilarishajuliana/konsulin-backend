package config

import (
	"log/slog"
	"os"
)
// NewLogger membuat structured logger JSON dengan level sesuai parameter.
// Default info bila level tidak dikenali.
func NewLogger(level string) *slog.Logger {
	lv := slog.LevelInfo
	switch level {
	case "debug":
		lv = slog.LevelDebug
	case "warn":
		lv = slog.LevelWarn
	case "error":
		lv = slog.LevelError
	}
	return slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: lv}))
}
