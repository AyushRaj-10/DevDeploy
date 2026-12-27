package config

import (
	"errors"
	"fmt"
	"net/url"
	"os"
	"strings"

	"github.com/joho/godotenv"
)

// Config holds application and database configuration.
type Config struct {
	Port        string
	Environment string
	DatabaseURL string
}

// LoadConfig loads environment variables from .env (if present) and validates required settings.
func LoadConfig() (*Config, error) {
	if err := godotenv.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("failed to load .env file: %w", err)
	}

	port := strings.TrimSpace(os.Getenv("APP_PORT"))
	if port == "" {
		port = "8080"
	}

	environment := strings.TrimSpace(os.Getenv("APP_ENV"))
	if environment == "" {
		environment = "development"
	}

	databaseURL, err := normalizeDatabaseURL(os.Getenv("DATABASE_URL"))
	if err != nil {
		return nil, err
	}

	return &Config{
		Port:        port,
		Environment: environment,
		DatabaseURL: databaseURL,
	}, nil
}

// normalizeDatabaseURL validates DATABASE_URL and ensures sslmode=require is set for Neon.
// Error messages intentionally avoid echoing the connection string to protect credentials.
func normalizeDatabaseURL(raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", errors.New("missing required environment variable: DATABASE_URL")
	}

	parsed, err := url.Parse(trimmed)
	if err != nil || parsed.Host == "" || (parsed.Scheme != "postgres" && parsed.Scheme != "postgresql") {
		return "", errors.New("DATABASE_URL must be a valid postgres:// or postgresql:// connection string")
	}

	query := parsed.Query()
	if query.Get("sslmode") != "require" {
		query.Set("sslmode", "require")
		parsed.RawQuery = query.Encode()
	}

	return parsed.String(), nil
}
