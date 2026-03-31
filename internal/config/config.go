package config

import (
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	ServerPort        string
	RabbitMQURL       string
	PostgresURL       string
	SMTPHost          string
	SMTPPort          int
	SMTPUser          string
	SMTPPass          string
	SMTPFrom          string
	MaxRetryAttempts  int
	RetryDelaySeconds int
}

func Load() (*Config, error) {
	_ = godotenv.Load()

	smtpPort, _ := strconv.Atoi(getEnv("SMTP_PORT", "587"))
	maxRetry, _ := strconv.Atoi(getEnv("MAX_RETRY_ATTEMPTS", "3"))
	retryDelay, _ := strconv.Atoi(getEnv("RETRY_DELAY_SECONDS", "30"))

	return &Config{
		ServerPort:        getEnv("SERVER_PORT", "8080"),
		RabbitMQURL:       getEnv("RABBITMQ_URL", "amqp://guest:guest@localhost:5672/"),
		PostgresURL:       getEnv("POSTGRES_URL", "postgres://user:pass@localhost:5432/notifier?sslmode=disable"),
		SMTPHost:          getEnv("SMTP_HOST", "smtp.mailtrap.io"),
		SMTPPort:          smtpPort,
		SMTPUser:          getEnv("SMTP_USER", ""),
		SMTPPass:          getEnv("SMTP_PASS", ""),
		SMTPFrom:          getEnv("SMTP_FROM", "noreply@hermes.local"),
		MaxRetryAttempts:  maxRetry,
		RetryDelaySeconds: retryDelay,
	}, nil
}

func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
