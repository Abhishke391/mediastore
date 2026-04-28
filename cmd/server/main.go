package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/Abhishke391/mediastore/internal/config"
	"github.com/Abhishke391/mediastore/internal/database"
	"github.com/Abhishke391/mediastore/internal/handlers"
	"github.com/Abhishke391/mediastore/internal/middleware"
	"github.com/Abhishke391/mediastore/internal/services"
	"github.com/Abhishke391/mediastore/internal/storage"
	"github.com/gorilla/mux"
	"github.com/joho/godotenv"
)

func main() {

	dotenvErr := godotenv.Load()
	if dotenvErr != nil {
		log.Println("No .env file found, relying on environment variables")
	}

	cfg := config.LoadConfig()

	err := database.Connect(cfg.DatabasePath)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	var fileStorage storage.Storage
	if cfg.UseAppwrite {
		appStorage := storage.NewAppwriteStorage(
			cfg.AppwriteEndpoint,
			cfg.AppwriteProjectID,
			cfg.AppwriteAPIKey,
			cfg.AppwriteBucketID,
		)
		if err := appStorage.TestConnection(); err != nil {
			log.Fatal("Failed to connect to Appwrite:", err)
		}
		fileStorage = appStorage
	} else {
		log.Println("Using local disk storage")
		fileStorage = storage.NewDiskStorage(cfg.UploadPath)
	}

	// diskStorage := storage.NewDiskStorage("./uploads")
	authService := services.NewAuthService(database.GetDB())
	jwtService := services.NewJWTService(cfg)
	imageService := services.NewImageService(cfg.UploadPath)
	loggerService := services.NewLoggerService(database.GetDB())
	transformService := services.NewTransformService("./uploads/cache")
	emailService, err := services.NewEmailService(cfg)
	if err != nil {
		log.Fatal("Failed to create email service:", err)
	}

	authHandler := handlers.NewAuthHandler(authService, jwtService, database.GetDB(), emailService)
	accountHandler := handlers.NewAccountHandler(database.GetDB())
	uploadHandler := &handlers.UploadHandler{
		Storage:          fileStorage,
		DB:               database.GetDB(),
		BaseURL:          cfg.BaseURL,
		ImageService:     imageService,
		TransformService: transformService,
	}
	apiKeyHandler := handlers.NewAPIKeyHandler(authService, database.GetDB())
	logsHandler := handlers.NewLogsHandler(database.GetDB())
	adminHandler := handlers.NewAdminHandler(database.GetDB())

	router := mux.NewRouter()

	router.Use(middleware.SecurityHeadersMiddleware)
	router.Use(middleware.LoggingMiddleware(loggerService))
	router.Use(middleware.RateLimitMiddleware())

	router.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"ok","message":"MediaStore is running"}`))
	}).Methods("GET")

	//public routes
	router.HandleFunc("/files/{filename}", uploadHandler.ServeFile).Methods("GET")
	router.HandleFunc("/api/auth/login", authHandler.Login).Methods("POST")
	router.HandleFunc("/api/auth/register", authHandler.Register).Methods("POST")
	router.HandleFunc("/api/auth/verify-email", authHandler.VerifyEmail).Methods("POST")
	router.HandleFunc("/api/auth/resend-verification", authHandler.ResendVerification).Methods("POST")
	router.HandleFunc("/api/auth/forgot-password", authHandler.ForgotPassword).Methods("POST")
	router.HandleFunc("/api/auth/reset-password", authHandler.ResetPassword).Methods("POST")
	router.HandleFunc("/api/auth/refresh", authHandler.RefreshToken).Methods("POST")
	router.HandleFunc("/api/auth/logout", authHandler.Logout).Methods("POST")

	// protected routes
	protected := router.PathPrefix("/api").Subrouter()
	protected.Use(middleware.AuthMiddleware(authService, jwtService))

	// file operations
	fileRoute := protected.PathPrefix("").Subrouter()
	fileRoute.Use(middleware.APIRateLimitMiddleware())
	fileRoute.HandleFunc("/upload", uploadHandler.Upload).Methods("POST")
	fileRoute.HandleFunc("/file/{id}", uploadHandler.UpdateFile).Methods("PATCH")
	fileRoute.HandleFunc("/files/{id}", uploadHandler.DeleteFile).Methods("DELETE")

	// account and files
	protected.HandleFunc("/account", accountHandler.GetAccount).Methods("GET")
	protected.HandleFunc("/account/stats", accountHandler.GetUsageStats).Methods("GET")
	protected.HandleFunc("/files", uploadHandler.ListFiles).Methods("GET")
	protected.HandleFunc("/account/profile", accountHandler.SaveProfileInfo).Methods("PUT")
	protected.HandleFunc("/account/password", accountHandler.ResetPassword).Methods("PUT")

	// api key management
	protected.HandleFunc("/keys", apiKeyHandler.ListAPIKeys).Methods("GET")
	protected.HandleFunc("/keys", apiKeyHandler.GenerateAPIKey).Methods("POST")
	protected.HandleFunc("/keys/{id}", apiKeyHandler.RevokeAPIKey).Methods("DELETE")
	protected.HandleFunc("/keys/{id}", apiKeyHandler.UpdateKeyName).Methods("PATCH")
	protected.HandleFunc("/view/key/{id}", apiKeyHandler.ViewAPIKey).Methods("GET")

	// admin routes
	admin := router.PathPrefix("/api/admin").Subrouter()
	admin.Use(middleware.AuthMiddleware(authService, jwtService))
	admin.Use(middleware.AdminMiddleware)

	admin.HandleFunc("/users", adminHandler.GetAllUsers).Methods("GET")
	admin.HandleFunc("/users/{id}", adminHandler.GetUserDetails).Methods("GET")
	admin.HandleFunc("/users/{id}", adminHandler.UpdateUser).Methods("PATCH")
	admin.HandleFunc("/users/{id}", adminHandler.DeleteUser).Methods("DELETE")
	admin.HandleFunc("/stats", adminHandler.GetSystemStats).Methods("GET")
	admin.HandleFunc("/activity", adminHandler.GetRecentLogs).Methods("GET")

	protected.HandleFunc("/logs", logsHandler.GetLogs).Methods("GET")

	fmt.Println("Server ready")
	fmt.Println("✓ Upload endpoint: http://localhost:8081/api/upload")
	fmt.Println("✓ Health check: http://localhost:8081/health")

	log.Fatal(http.ListenAndServe(":"+cfg.Port, middleware.CORSMiddleware(router)))

}
