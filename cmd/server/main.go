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

	authService := services.NewAuthService(database.GetDB())
	imageService := services.NewImageService(cfg.UploadPath)
	store := storage.NewDiskStorage(cfg.UploadPath)

	authHandler := handlers.NewAuthHandler(authService)
	accountHandler := handlers.NewAccountHandler(database.GetDB())
	uploadHandler := handlers.NewUploadHandler(store, database.GetDB(), cfg.BaseURL, imageService)
	apiKeyHandler := handlers.NewAPIKeyHandler(authService, database.GetDB())

	router := mux.NewRouter()

	router.HandleFunc("/files/{filename}", uploadHandler.ServeFile).Methods("GET")
	router.HandleFunc("/health", healthCheck).Methods("GET")
	router.HandleFunc("/api/auth/login", authHandler.Login).Methods("POST")
	router.HandleFunc("/api/auth/register", authHandler.Register).Methods("POST")

	// protected routes 
	protected := router.PathPrefix("/api").Subrouter()
	protected.Use(middleware.AuthMiddleware(authService))
	protected.HandleFunc("/upload", uploadHandler.Upload).Methods("POST")
	protected.HandleFunc("/files", uploadHandler.ListFiles).Methods("GET")
	protected.HandleFunc("/file/{id}", uploadHandler.UpdateFile).Methods("PATCH")
	protected.HandleFunc("/files/{id}", uploadHandler.DeleteFile).Methods("DELETE")

	protected.HandleFunc("/account", accountHandler.GetAccount).Methods("GET")
	protected.HandleFunc("/account/stats", accountHandler.GetUsageStats).Methods("GET") 

	protected.HandleFunc("/keys", apiKeyHandler.ListAPIKeys).Methods("GET")           
	protected.HandleFunc("/keys", apiKeyHandler.GenerateAPIKey).Methods("POST")       
	protected.HandleFunc("/keys/{id}", apiKeyHandler.RevokeAPIKey).Methods("DELETE")  
	protected.HandleFunc("/keys/{id}", apiKeyHandler.UpdateKeyName).Methods("PATCH")
	



	fmt.Println("Server ready")
	fmt.Println("✓ Upload endpoint: http://localhost:8080/api/upload")
	fmt.Println("✓ Health check: http://localhost:8080/health")

	log.Fatal(http.ListenAndServe(":"+cfg.Port, router))

}

func healthCheck(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte(`{"status":"healthy","service":"mediastore"}`))
}
