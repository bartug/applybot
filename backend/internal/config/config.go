// Package config — environment-driven configuration loader
package config

import (
	"log/slog"
	"os"
	"path/filepath"
	"strings"

	"github.com/joho/godotenv"
)

// Config holds runtime settings loaded from env vars.
type Config struct {
	APIPort        string
	DatabaseURL    string
	RedisURL       string
	FrontendOrigin string
	AnthropicKey   string
	ClaudeModel    string
	CVDir          string // ./storage/cvs — kullanıcı CV dosyalarını buraya bırakabilir

	// Job source API keys (opsiyonel)
	AdzunaAppID         string
	AdzunaAppKey        string
	JSearchRapidAPIKey  string

	logLevel string
}

// Load reads .env (if present) + env vars and returns Config.
// Missing critical vars don't panic — Faz B-B1 iskeleti çalışabilsin diye lenient.
// Critical vars (AnthropicKey vb.) eksikse runtime'da ilgili özellik devre dışı kalır.
func Load() *Config {
	// .env'i mevcut dizinde, parent'larda ve project root'ta ara
	loadEnvFromAncestors()

	c := &Config{
		APIPort:        getEnv("API_PORT", "8080"),
		DatabaseURL:    getEnv("DATABASE_URL", ""),
		RedisURL:       getEnv("REDIS_URL", "redis://localhost:6379/0"),
		FrontendOrigin: getEnv("FRONTEND_ORIGIN", "http://localhost:3000"),
		AnthropicKey:   getEnv("ANTHROPIC_API_KEY", ""),
		ClaudeModel:    getEnv("CLAUDE_MODEL", "claude-sonnet-4-5"),
		CVDir:          getEnv("CV_DIR", "./storage/cvs"),

		AdzunaAppID:        getEnv("ADZUNA_APP_ID", ""),
		AdzunaAppKey:       getEnv("ADZUNA_APP_KEY", ""),
		JSearchRapidAPIKey: getEnv("JSEARCH_RAPIDAPI_KEY", ""),

		logLevel: getEnv("LOG_LEVEL", "info"),
	}

	return c
}

// HasLLM tells whether Anthropic API is configured.
func (c *Config) HasLLM() bool {
	return c.AnthropicKey != ""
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

// loadEnvFromAncestors tries to load .env from cwd, parent, and parent-of-parent.
// Bu sayede hem proje root'tan (make dev-api) hem backend/'den (go run) çalışınca .env yüklenir.
func loadEnvFromAncestors() {
	dirs := []string{".", "..", "../..", "../../.."}
	for _, d := range dirs {
		p := filepath.Join(d, ".env")
		if _, err := os.Stat(p); err == nil {
			_ = godotenv.Load(p)
			return
		}
	}
}
