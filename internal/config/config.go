package config

import (
	"os"
)

type Settings struct {
	AppName    string
	AppVersion string
	APIPrefix  string
	Port       string
	GRPCPort   string
	LogLevel   string
	LogFormat  string
	LogOutput  string
	LogFile    string
	JWTSecret  string
}

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func Load() Settings {
	return Settings{
		AppName:    getEnv("APP_NAME", "golang-learning"),
		AppVersion: getEnv("APP_VERSION", "0.1.0"),
		APIPrefix:  getEnv("API_PREFIX", "/api"),
		Port:       getEnv("APP_PORT", "8000"),
		GRPCPort:   getEnv("GRPC_PORT", "50051"),
		LogLevel:   getEnv("LOG_LEVEL", "info"),
		LogFormat:  getEnv("LOG_FORMAT", "json"),
		LogOutput:  getEnv("LOG_OUTPUT", "stdout"),
		LogFile:    getEnv("LOG_FILE_PATH", "/workspace/logs/app.log"),
		JWTSecret:  getEnv("JWT_SECRET", "dev-jwt-secret"),
	}
}
