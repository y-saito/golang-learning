package main

import (
	"log/slog"
	"os"

	"golang-learning/internal/app/grpcapp"
	"golang-learning/internal/config"
	"golang-learning/internal/logger"
)

func main() {
	settings := config.Load()
	_, closeLogger, err := logger.Setup(settings)
	if err != nil {
		slog.Error("logger setup failed", "error", err)
		os.Exit(1)
	}
	defer func() { _ = closeLogger() }()

	srv, lis, err := grpcapp.NewServer(settings)
	if err != nil {
		slog.Error("grpc server init failed", "error", err)
		os.Exit(1)
	}

	slog.Info("grpc server starting", "app", settings.AppName, "version", settings.AppVersion, "addr", lis.Addr().String())
	if err := srv.Serve(lis); err != nil {
		slog.Error("grpc server failed", "error", err)
		os.Exit(1)
	}
}
