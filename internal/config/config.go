package config

import (
	"os"
	"strconv"
	"time"
)

type Config struct {
	Port         string
	UploadPath   string
	MaxFileSize  int64
	DatabasePath string
	BaseURL      string

	SMTPHost    string
	SMTPPort    int
	SMTPUser    string
	SMTPPass    string
	SMTPFrom    string
	FrontendURL string

	// Appwrite configuration
	AppwriteEndpoint  string
	AppwriteProjectID string
	AppwriteAPIKey    string
	AppwriteBucketID  string
	UseAppwrite       bool

	//jwt
	JWTSecret            string
	JWTAccessExpiration  time.Duration
	JWTRefreshExpiration time.Duration
}

func LoadConfig() *Config {
	smtpPort, _ := strconv.Atoi(getEnv("SMTP_PORT", "587"))
	useAppWrite := true
	return &Config{
		Port:         getEnv("PORT", "8081"),
		UploadPath:   getEnv("UPLOAD_PATH", "./uploads"),
		MaxFileSize:  10 * 1024 * 1024,
		DatabasePath: getEnv("DATABASE_PATH", "./mediastore.db"),
		BaseURL:      getEnv("BASE_URL", "http://localhost:8081"),

		SMTPHost:    getEnv("SMTP_HOST", "localhost"),
		SMTPPort:    smtpPort,
		SMTPUser:    getEnv("SMTP_USER", ""),
		SMTPPass:    getEnv("SMTP_PASS", ""),
		SMTPFrom:    getEnv("SMTP_FROM", "noreply@localhost"),
		FrontendURL: getEnv("FRONTEND_URL", "http://localhost:3000"),

		// Appwrite
		UseAppwrite:       useAppWrite,
		AppwriteEndpoint:  getEnv("APPWRITE_ENDPOINT", "https://cloud.appwrite.io/v1"),
		AppwriteProjectID: getEnv("APPWRITE_PROJECT_ID", ""),
		AppwriteAPIKey:    getEnv("APPWRITE_API_KEY", ""),
		AppwriteBucketID:  getEnv("APPWRITE_BUCKET_ID", ""),

		//jwt
		JWTSecret:            getEnv("JWT_SECRET", "mediastore_secret"),
		JWTAccessExpiration:  15 * time.Minute,
		JWTRefreshExpiration: 7 * 24 * time.Hour,
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
