// Package config — environment-driven configuration loader
package config

import (
	"log/slog"
	"os"
	"strings"

	"github.com/joho/godotenv"
)

// Config holds runtime settings loaded from env vars.
type Config struct {
	APIPort        string
	DatabaseURL    string
	RedisURL       string
	AnthropicKey   string
	ClaudeModel    string
	FrontendOrigin string
	logLevel       string
}

// Load reads .env (if present) + env vars and returns Config.
// Missing critical vars don't panic — Faz B-B1 iskeleti çalışabilsin diye lenient.
func Load() *Config {
	_ = godotenv.Load() // .env yoksa sessizce devam

	c := &Config{
		APIPort:        getEnv("API_PORT", "8080"),
		DatabaseURL:    getEnv("DATABASE_URL", ""),
		RedisURL:       getEnv("REDIS_URL", "redis://localhost:6379/0"),
		AnthropicKey:   getEnv("ANTHROPIC_API_KEY", ""),
		ClaudeModel:    getEnv("CLAUDE_MODEL", "claude-sonnet-4-5"),
		FrontendOrigin: getEnv("FRONTEND_ORIGIN", "http://localhost:3000"),
		logLevel:       getEnv("LOG_LEVEL", "info"),
	}

	return c
}

// LogLevel parses LOG_LEVEL into slog.Level
func (c *Config) LogLevel() slog.Level {
	switch strings.ToLower(c.logLevel) {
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

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
