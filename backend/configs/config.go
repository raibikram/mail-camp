package configs

import (
	"os"

	"github.com/joho/godotenv"
)

// Config holds all application configuration loaded from environment variables.
type Config struct {
	DatabaseURL string
	RedisURL    string
	SMTPHost    string
	SMTPPort    string
	SenderEmail string
	ServerAddr  string
	WorkerCount int
	JWTSecret   string
}

// Load reads configuration from a .env file and environment variables.
func Load() *Config {
	_ = godotenv.Load(".env")
	_ = godotenv.Load("../.env")

	return &Config{
		DatabaseURL: getEnv("DATABASE_URL", "host=localhost user=postgres password=postgres dbname=email_camp port=5433 sslmode=disable"),
		RedisURL:    getEnv("REDIS_URL", "redis://localhost:6379"),
		SMTPHost:    getEnv("SMTP_HOST", "localhost"),
		SMTPPort:    getEnv("SMTP_PORT", "1026"),
		SenderEmail: getEnv("SENDER_EMAIL", "noreply@email-camp.io"),
		ServerAddr:  getEnv("SERVER_ADDR", ":"+getEnv("PORT", "8084")),
		WorkerCount: 5,
		JWTSecret:   getEnv("JWT_SECRET", "change-me-in-production"),
	}
}

func getEnv(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}
