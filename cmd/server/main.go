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
)

func main() {
	
	cfg := config.LoadConfig()
	fmt.Printf("Starting MediaStore on port %s...\n", cfg.Port)

	err := database.Connect(cfg.DatabasePath)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	database.Migrate()

	diskStorage := storage.NewDiskStorage("./uploads")
	authService := services.NewAuthService(database.GetDB())
	imageService := services.NewImageService(cfg.UploadPath)
	loggerService := services.NewLoggerService(database.GetDB())
	transformService := services.NewTransformService("./uploads/cache")
	
	authHandler := handlers.NewAuthHandler(authService, database.GetDB())
	accountHandler := handlers.NewAccountHandler(database.GetDB())
	uploadHandler := &handlers.UploadHandler{
		Storage:          diskStorage,
		DB:               database.GetDB(),
		BaseURL:          cfg.BaseURL,
		ImageService:     imageService,
		TransformService: transformService, 
	}
	apiKeyHandler := handlers.NewAPIKeyHandler(authService, database.GetDB())
	logsHandler := handlers.NewLogsHandler(database.GetDB())

	router := mux.NewRouter()

	router.Use(middleware.LoggingMiddleware(loggerService))
	router.Use(middleware.SecurityHeadersMiddleware)
	router.Use(middleware.CORSMiddleware)
	router.Use(middleware.RateLimitMiddleware())

	router.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"ok","message":"MediaStore is running"}`))
	}).Methods("GET")

	router.HandleFunc("/files/{filename}", uploadHandler.ServeFile).Methods("GET")
	router.HandleFunc("/api/auth/login", authHandler.Login).Methods("POST")
	router.HandleFunc("/api/auth/register", authHandler.Register).Methods("POST")

	// protected routes 
	protected := router.PathPrefix("/api").Subrouter()
	protected.Use(middleware.AuthMiddleware(authService))

	fileRoute := protected.PathPrefix("").Subrouter()
	fileRoute.Use(middleware.APIRateLimitMiddleware())
	fileRoute.HandleFunc("/upload", uploadHandler.Upload).Methods("POST")
	fileRoute.HandleFunc("/file/{id}", uploadHandler.UpdateFile).Methods("PATCH")
	fileRoute.HandleFunc("/files/{id}", uploadHandler.DeleteFile).Methods("DELETE")

	protected.HandleFunc("/account", accountHandler.GetAccount).Methods("GET")
	protected.HandleFunc("/account/stats", accountHandler.GetUsageStats).Methods("GET") 

	protected.HandleFunc("/files", uploadHandler.ListFiles).Methods("GET")

	protected.HandleFunc("/keys", apiKeyHandler.ListAPIKeys).Methods("GET")           
	protected.HandleFunc("/keys", apiKeyHandler.GenerateAPIKey).Methods("POST")       
	protected.HandleFunc("/keys/{id}", apiKeyHandler.RevokeAPIKey).Methods("DELETE")  
	protected.HandleFunc("/keys/{id}", apiKeyHandler.UpdateKeyName).Methods("PATCH")

	protected.HandleFunc("/logs", logsHandler.GetLogs).Methods("GET")
	
	fmt.Println("Server ready")
	fmt.Println("✓ Upload endpoint: http://localhost:8081/api/upload")
	fmt.Println("✓ Health check: http://localhost:8081/health")

	log.Fatal(http.ListenAndServe(":"+cfg.Port, router))

}

