package config

import (
	"os"
	"strings"
)

const (
	defaultDatabaseURL = "postgres://stockflow:stockflow@localhost:5432/stockflow?sslmode=disable"
	defaultAPIAddr     = ":8080"
)

// Config holds runtime settings loaded from environment variables.
type Config struct {
	DatabaseURL string
	APIAddr     string
}

// Load reads configuration from the environment with safe local defaults.
func Load() Config {
	dbURL := strings.TrimSpace(os.Getenv("DATABASE_URL"))
	if dbURL == "" {
		dbURL = defaultDatabaseURL
	}

	addr := strings.TrimSpace(os.Getenv("API_ADDR"))
	if addr == "" {
		addr = defaultAPIAddr
	}

	return Config{
		DatabaseURL: dbURL,
		APIAddr:     addr,
	}
}
