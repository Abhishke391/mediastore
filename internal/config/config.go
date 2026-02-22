package config

import "os"

type Config struct {
	Port	string 
	UploadPath string
	MaxFileSize int64
	DatabasePath string
	BaseURL     string
}

func LoadConfig() *Config {
	return &Config{
		Port: getEnv("PORT", "8081"),
		UploadPath: getEnv("UPLOAD_PATH", "./uploads"),
		MaxFileSize: 10 * 1024 * 1024,
		DatabasePath: getEnv("DATABASE_PATH", "./mediastore.db"),
		BaseURL: getEnv("BASE_URL", "http://localhost:8080"),
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}