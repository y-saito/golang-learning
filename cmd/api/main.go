package main

import (
	"log/slog"
	"os"

	"golang-learning/internal/app/httpapp"
	"golang-learning/internal/config"
	"golang-learning/internal/logger"
)

func main() {
	// main は最小の起動処理だけを担当します。
	// 詳細な DI 配線やルート登録は internal/app/httpapp に委譲します。
	settings := config.Load()
	_, closeLogger, err := logger.Setup(settings)
	if err != nil {
		slog.Error("logger setup failed", "error", err)
		os.Exit(1)
	}
	defer func() { _ = closeLogger() }()

	slog.Debug("configuration loaded", "log_level", settings.LogLevel, "log_format", settings.LogFormat, "log_output", settings.LogOutput)
	server, err := httpapp.NewServer(settings)
	if err != nil {
		slog.Error("server init failed", "error", err)
		os.Exit(1)
	}

	slog.Info("server starting", "app", settings.AppName, "version", settings.AppVersion, "addr", server.Addr)
	if err := server.ListenAndServe(); err != nil {
		slog.Error("server failed", "error", err)
		os.Exit(1)
	}
}
