package logger

import (
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strings"

	"golang-learning/internal/config"
)

// Setup configures slog as the default logger.
func Setup(settings config.Settings) (*slog.Logger, func() error, error) {
	logLevel := parseLevel(settings.LogLevel)
	w, closeFn, err := buildWriter(settings.LogOutput, settings.LogFile)
	if err != nil {
		return nil, nil, err
	}

	opts := &slog.HandlerOptions{Level: logLevel}
	var h slog.Handler
	if strings.EqualFold(strings.TrimSpace(settings.LogFormat), "text") {
		h = slog.NewTextHandler(w, opts)
	} else {
		h = slog.NewJSONHandler(w, opts)
	}

	l := slog.New(h)
	slog.SetDefault(l)
	return l, closeFn, nil
}

func parseLevel(level string) slog.Level {
	switch strings.ToLower(strings.TrimSpace(level)) {
	case "debug":
		return slog.LevelDebug
	case "warn", "warning":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}

func buildWriter(output, filePath string) (io.Writer, func() error, error) {
	if !strings.EqualFold(strings.TrimSpace(output), "file") {
		return os.Stdout, func() error { return nil }, nil
	}

	dir := filepath.Dir(filePath)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, nil, err
	}

	f, err := os.OpenFile(filePath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return nil, nil, err
	}
	return f, f.Close, nil
}
