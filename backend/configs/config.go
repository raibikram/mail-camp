package configs

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

const defaultJWTSecret = "change-me-in-production"

// Config holds all application configuration loaded from environment variables.
type Config struct {
	DatabaseURL string
	SMTPHost    string
	SMTPPort    string
	SenderEmail string
	ServerAddr  string
	WorkerCount int
	JWTSecret   string
	CORSOrigins []string
}

// Load reads configuration from backend/.env (run API and CLI from the backend/
// directory) and from process environment variables.
func Load() *Config {
	_ = godotenv.Load(".env")

	return &Config{
		DatabaseURL: getEnv("DATABASE_URL", "host=localhost user=postgres password=postgres dbname=email_camp port=5433 sslmode=disable"),
		SMTPHost:    getEnv("SMTP_HOST", "localhost"),
		SMTPPort:    getEnv("SMTP_PORT", "1026"),
		SenderEmail: getEnv("SENDER_EMAIL", "noreply@email-camp.io"),
		ServerAddr:  getEnv("SERVER_ADDR", ":"+getEnv("PORT", "8085")),
		WorkerCount: getEnvInt("WORKER_COUNT", 5),
		JWTSecret:   getEnv("JWT_SECRET", defaultJWTSecret),
		CORSOrigins: splitCSV(getEnv("CORS_ORIGINS", "http://localhost:3000")),
	}
}

// Validate enforces production-safe settings before the server starts.
func (c *Config) Validate() error {
	if c.JWTSecret == "" || c.JWTSecret == defaultJWTSecret {
		return fmt.Errorf("JWT_SECRET must be set to a strong non-default value (openssl rand -hex 32)")
	}
	if len(c.JWTSecret) < 32 {
		return fmt.Errorf("JWT_SECRET must be at least 32 characters")
	}
	if c.WorkerCount < 1 {
		return fmt.Errorf("WORKER_COUNT must be >= 1")
	}
	return nil
}

func getEnv(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	raw := os.Getenv(key)
	if raw == "" {
		return fallback
	}
	n, err := strconv.Atoi(raw)
	if err != nil {
		return fallback
	}
	return n
}

func splitCSV(raw string) []string {
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}
