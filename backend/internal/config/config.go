package config

import (
	"log/slog"
	"os"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	Port             string
	AppEnv           string
	DBUrl            string
	JWTAccessSecret  string
	JWTRefreshSecret string
	AllowedOrigins   []string
}

func LoadConfig() *Config {
	if err := godotenv.Load(); err != nil {
		slog.Warn("No .env file found, falling back to system environment variables")
	}

	cfg := &Config{
		Port:             getEnv("PORT", "6060"),
		AppEnv:           getEnv("APP_ENV", "development"),
		DBUrl:            mustGetEnv("DATABASE_URL"),
		JWTAccessSecret:  mustGetEnv("JWT_ACCESS_SECRET"),
		JWTRefreshSecret: mustGetEnv("JWT_REFRESH_SECRET"),
		AllowedOrigins:   splitList(getEnv("CORS_ALLOWED_ORIGINS", "")),
	}

	return cfg
}

// IsProduction reports whether the service runs with production settings.
func (c *Config) IsProduction() bool {
	if c == nil {
		return false
	}
	return strings.EqualFold(strings.TrimSpace(c.AppEnv), "production")
}

func getEnv(key, defaultValue string) string {
	val := strings.TrimSpace(os.Getenv(key))
	if val == "" {
		return defaultValue
	}
	return val
}

func mustGetEnv(key string) string {
	val := strings.TrimSpace(os.Getenv(key))
	if val == "" {
		slog.Error("Required environment variable is not set", "key", key)
		os.Exit(1)
	}
	return val
}

// splitList parses a comma separated environment value into a clean slice.
// Empty values and blank entries are dropped, so "a, ,b" becomes ["a", "b"].
func splitList(raw string) []string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return nil
	}

	parts := strings.Split(trimmed, ",")
	values := make([]string, 0, len(parts))
	for _, part := range parts {
		if value := strings.TrimSpace(part); value != "" {
			values = append(values, value)
		}
	}

	if len(values) == 0 {
		return nil
	}
	return values
}
