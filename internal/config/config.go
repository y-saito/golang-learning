package config

import (
	"os"
)

type Settings struct {
	AppName    string
	AppVersion string
	APIPrefix  string
	Port       string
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
	}
}
