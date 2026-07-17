package config

import (
	"os"

	"github.com/joho/godotenv"
)

// Config holds all application configuration loaded from environment variables.
type Config struct {
	DatabaseURL string
	SMTPHost    string
	SMTPPort    string
	SenderEmail string
	ServerAddr  string
	WorkerCount int
}

// Load reads configuration from a .env file and environment variables.
func Load() *Config {
	_ = godotenv.Load()

	return &Config{
		DatabaseURL: getEnv("DATABASE_URL", "host=localhost user=postgres password=postgres dbname=email_camp port=5432 sslmode=disable"),
		SMTPHost:    getEnv("SMTP_HOST", "localhost"),
		SMTPPort:    getEnv("SMTP_PORT", "1025"),
		SenderEmail: getEnv("SENDER_EMAIL", "noreply@email-camp.io"),
		ServerAddr:  getEnv("SERVER_ADDR", ":8080"),
		WorkerCount: 5,
	}
}

func getEnv(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}
