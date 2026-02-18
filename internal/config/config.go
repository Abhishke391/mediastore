package config

import "os"

type Config struct {
	Port	string 
	UploadPath string
	MaxFileSize int64
}

func LoadConfig() *Config {
	return &Config{
		Port: getEnv("PORT", "8080"),
		UploadPath: getEnv("UPLOAD_PATH", "./uploads"),
		MaxFileSize: 10 * 1024 * 1024,
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}