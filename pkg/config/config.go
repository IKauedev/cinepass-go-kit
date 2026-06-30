package config

import (
	"os"
	"strconv"
)

// Config holds all application configuration loaded from environment variables.
type Config struct {
	AppName  string
	Env      string
	Port     int
	LogLevel string
}

// Load reads configuration from environment variables with fallback defaults.
func Load() *Config {
	return &Config{
		AppName:  getEnv("APP_NAME", "cinepass-service"),
		Env:      getEnv("APP_ENV", "development"),
		Port:     getEnvInt("APP_PORT", 8080),
		LogLevel: getEnv("LOG_LEVEL", "info"),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	if v := os.Getenv(key); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return fallback
}
