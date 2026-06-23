// Package config loads runtime configuration from environment variables,
// applying safe defaults so the service runs with zero setup.
package config

import (
	"log/slog"
	"os"

	"github.com/joho/godotenv"
)

// Application metadata surfaced by the health endpoint and startup logs.
const (
	ServiceName = "EV Battery Health Copilot API"
	Version     = "0.1.0"
)

// Config holds all runtime configuration for the backend.
type Config struct {
	// Port is the TCP port the HTTP server listens on.
	Port string
	// FrontendOrigin is the allowed CORS origin for the React app.
	FrontendOrigin string
	// OpenAIAPIKey enables the LLM agent. When empty, the mock agent is used.
	OpenAIAPIKey string
	// OpenAIModel is the chat model used when OpenAIAPIKey is set.
	OpenAIModel string
	// DatabasePath is the SQLite file path for saved reports.
	DatabasePath string
}

// Load reads configuration from the environment. If a .env file is present in
// the working directory it is loaded first; real environment variables always
// take precedence. Missing values fall back to safe defaults.
func Load() *Config {
	// .env is optional. Only warn when a file exists but cannot be parsed.
	if err := godotenv.Load(); err != nil && !os.IsNotExist(err) {
		slog.Warn("could not load .env file", "error", err)
	}

	return &Config{
		Port:           getEnv("PORT", "8080"),
		FrontendOrigin: getEnv("FRONTEND_ORIGIN", "http://localhost:5173"),
		OpenAIAPIKey:   getEnv("OPENAI_API_KEY", ""),
		OpenAIModel:    getEnv("OPENAI_MODEL", "gpt-4o-mini"),
		DatabasePath:   getEnv("DATABASE_PATH", "./data/reports.db"),
	}
}

// getEnv returns the value of the environment variable named by key, or
// fallback when the variable is unset or empty.
func getEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok && value != "" {
		return value
	}
	return fallback
}
