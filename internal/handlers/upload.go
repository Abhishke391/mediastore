package handlers

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"time"

	"github.com/Abhishke391/mediastore/internal/models"
	"github.com/Abhishke391/mediastore/internal/storage"
	"github.com/google/uuid"
	"github.com/gorilla/mux"
)

type UploadHandler struct {
	Storage storage.Storage
}

func NewUploadHandler(storage storage.Storage) *UploadHandler {
	return &UploadHandler{
		Storage: storage,
	}
}

func (h *UploadHandler) Upload(w http.ResponseWriter, r *http.Request) {
	err := r.ParseMultipartForm(10 << 20)
	if err != nil {
		respondError(w, "File too large", http.StatusBadRequest)
		return
	}

	file, header, err := r.FormFile("file")
	if err != nil {
		respondError(w, "Failed to read file", http.StatusBadRequest)
		return
	}
	defer file.Close()

	data, err := io.ReadAll(file)
	if err != nil {
		respondError(w, "Failed to read file", http.StatusInternalServerError)
		return
	}
	fileID := uuid.New().String()
	ext := filepath.Ext(header.Filename)
	storedFilename := fileID + ext

	storagePath, err := h.Storage.Save(storedFilename, data)
	if err != nil {
		respondError(w, "Failed to save file", http.StatusInternalServerError)
		return
	}

	fileModel := models.File{
		ID:           fileID,
		OriginalName: header.Filename,
		Size:         header.Size,
		FileType:     header.Header.Get("Content-Type"),
		UploadedAt:   time.Now(),
		StoragePath:  storagePath,
		UserID:       "user_123",
	}

	respondJSON(w, map[string]interface{}{
		"success": true,
		"file": map[string]interface{}{
			"id":            fileModel.ID,
			"original_name": fileModel.OriginalName,
			"size":          fileModel.Size,
			"size_mb":       fileModel.SizeInMB(),
			"type":          fileModel.FileType,
			"url":           fmt.Sprintf("http://localhost:8080/files/%s", fileModel.ID+ext),
			"uploaded_at":   fileModel.UploadedAt,
		},
	})
}

func (h *UploadHandler) ServeFile(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	filename := vars["filename"]

	if filename == "" {
		respondError(w, "Filename is required", http.StatusBadRequest)
		return
	}

	if !h.Storage.Exists(filename) {
		respondError(w, "File not found", http.StatusNotFound)
		return
	}

	data, err := h.Storage.Get(filename)
	if err != nil {
		respondError(w, "Failed to read file", http.StatusInternalServerError)
		return
	}

	contentType := detectContentType(filename)

	w.Header().Set("Content-Type", contentType)
	w.Write(data)
}

func (h *UploadHandler) ListFiles(w http.ResponseWriter, r *http.Request) {
	// For now, just return a simple message
	// Later we'll add database to track all files
	respondJSON(w, map[string]interface{}{
		"success": true,
		"message": "File listing coming soon - need database first!",
	})
}

func detectContentType(filename string) string {
	ext := filepath.Ext(filename)
	switch ext {
	case ".jpg", ".jpeg":
		return "image/jpeg"
	case ".png":
		return "image/png"
	case ".gif":
		return "image/gif"
	case ".pdf":
		return "application/pdf"
	case ".txt":
		return "text/plain"
	default:
		return "application/octet-stream"
	}
}

func respondJSON(w http.ResponseWriter, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(data)
}

func respondError(w http.ResponseWriter, message string, statusCode int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": false,
		"error":   message,
	})
}
