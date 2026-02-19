package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/Abhishke391/mediastore/internal/config"
	"github.com/Abhishke391/mediastore/internal/database"
	"github.com/Abhishke391/mediastore/internal/handlers"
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
	store := storage.NewDiskStorage(cfg.UploadPath)

	authHandler := handlers.NewAuthHandler(authService)
	uploadHandler := handlers.NewUploadHandler(store, database.GetDB(), cfg.BaseURL)

	router := mux.NewRouter()

	router.HandleFunc("/api/upload", uploadHandler.Upload).Methods("POST")
	router.HandleFunc("/files/{filename}", uploadHandler.ServeFile).Methods("GET")
	router.HandleFunc("/api/files", uploadHandler.ListFiles).Methods("GET")
	router.HandleFunc("/health", healthCheck).Methods("GET")
	router.HandleFunc("/api/auth/login", authHandler.Login).Methods("POST")
	router.HandleFunc("/api/auth/register", authHandler.Register).Methods("POST")

	fmt.Println("Server ready")
	fmt.Println("✓ Upload endpoint: http://localhost:8080/api/upload")
	fmt.Println("✓ Health check: http://localhost:8080/health")

	log.Fatal(http.ListenAndServe(":"+cfg.Port, router))

}

func healthCheck(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte(`{"status":"healthy","service":"mediastore"}`))
}
