package config

import (
	"os"
	"strconv"
)

type Config struct {
	Port         string
	UploadPath   string
	MaxFileSize  int64
	DatabasePath string
	BaseURL      string
	SMTPHost     string
	SMTPPort     int
	SMTPUser     string
	SMTPPass     string
	SMTPAuth     string
	SMTPSender   string
}

func LoadConfig() *Config {
	smtpPort, _ := strconv.Atoi(getEnv("SMTP_PORT", "587"))
	return &Config{
		Port:         getEnv("PORT", "8081"),
		UploadPath:   getEnv("UPLOAD_PATH", "./uploads"),
		MaxFileSize:  10 * 1024 * 1024,
		DatabasePath: getEnv("DATABASE_PATH", "./mediastore.db"),
		BaseURL:      getEnv("BASE_URL", "http://localhost:8081"),
		SMTPHost:     getEnv("SMTP_HOST", "localhost"),
		SMTPPort:     smtpPort,
		SMTPUser:     getEnv("SMTP_USER", ""),
		SMTPPass:     getEnv("SMTP_PASS", ""),
		SMTPAuth:     getEnv("SMTP_AUTH", "plain"),
		SMTPSender:   getEnv("SMTP_SENDER", "noreply@localhost"),
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
