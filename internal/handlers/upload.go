package handlers

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"time"

	"github.com/Abhishke391/mediastore/internal/middleware"
	"github.com/Abhishke391/mediastore/internal/models"
	"github.com/Abhishke391/mediastore/internal/services"
	"github.com/Abhishke391/mediastore/internal/storage"
	"github.com/google/uuid"
	"github.com/gorilla/mux"
	"gorm.io/gorm"
)

type UploadHandler struct {
	Storage storage.Storage
	DB 	*gorm.DB
	BaseURL string
	ImageService *services.ImageService
}

func NewUploadHandler(storage storage.Storage, db *gorm.DB, baseURL string, imageService *services.ImageService) *UploadHandler {
	return &UploadHandler{
		Storage: storage,
		DB: db,
		BaseURL: baseURL,
		ImageService: imageService,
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
		UserID:         getUserID(r), 
		OriginalName:   header.Filename,
		StoredFilename: storedFilename,
		StoragePath:    storagePath,
		FileType:       header.Header.Get("Content-Type"),
		Size:           header.Size,
		UploadedAt:     time.Now(),
	}

	result := h.DB.Create(&fileModel)
	if result.Error != nil {
		h.Storage.Delete(storedFilename)
		respondError(w, "Failed to save file metadata", http.StatusInternalServerError)
		return
	}

	//create image variants if it's an image
	var variants []services.ImageVariant
	if h.ImageService.IsImage(storedFilename) {
		variants, err = h.ImageService.ProcessImageVariants(storagePath, storedFilename)
		if err != nil {
			fmt.Printf("Warning: Failed to create image variants: %v\n", err)
		}
	}

	response := map[string]interface{}{
		"id":            fileModel.ID,
		"original_name": fileModel.OriginalName,
		"size":          fileModel.Size,
		"size_mb":       fileModel.SizeInMB(),
		"type":          fileModel.FileType,
		"url":           fileModel.PublicURL(h.BaseURL),
		"uploaded_at":   fileModel.UploadedAt,
	}

	if len(variants) > 0 {
		variantURLs := make(map[string]string)
		for _, variant := range variants {
			variantURLs[variant.Name] = h.BaseURL + "/files/" + variant.Filename
		}
		response["variants"] = variantURLs
	}
	respondJSON(w, map[string]interface{}{
		"success": true,
		"file":    response,
	})
}

func (h *UploadHandler) ServeFile(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	filename := vars["filename"]

	if filename == "" {
		respondError(w, "Filename required", http.StatusBadRequest)
		return
	}

	// 2. Check if file exists in database
	var file models.File
	result := h.DB.Where("stored_filename = ?", filename).First(&file)
	if result.Error != nil {
		respondError(w, "File not found", http.StatusNotFound)
		return
	}

	// 3. Get file data from storage
	data, err := h.Storage.Get(filename)
	if err != nil {
		respondError(w, "Failed to read file", http.StatusInternalServerError)
		return
	}

	// 4. Set content type
	contentType := detectContentType(filename)
	w.Header().Set("Content-Type", contentType)

	// 5. Send file
	w.Write(data)
}

func (h *UploadHandler) ListFiles(w http.ResponseWriter, r *http.Request) {
	var files []models.File

	userID := getUserID(r)
	result := h.DB.Where("user_id = ?", userID).Order("uploaded_at DESC").Find(&files)
	if result.Error != nil {
		respondError(w, "Failed to fetch files", http.StatusInternalServerError)
		return
	}

	// Build response
	fileList := make([]map[string]interface{}, len(files))
	for i, file := range files {
		fileInfo := map[string]interface{}{
			"id":            file.ID,
			"original_name": file.OriginalName,
			"size":          file.Size,
			"size_mb":       file.SizeInMB(),
			"type":          file.FileType,
			"url":           file.PublicURL(h.BaseURL),
			"uploaded_at":   file.UploadedAt,
		}
		if h.ImageService.IsImage(file.StoredFilename) {
			variants := h.buildVariantURLs(file.StoredFilename)
			if len(variants) > 0 {
				fileInfo["variants"] = variants
			}
		}
		fileList[i] = fileInfo
	}

	respondJSON(w, map[string]interface{}{
		"success": true,
		"count":   len(files),
		"files":   fileList,
	})
}

func getUserID(r *http.Request) uint {
	user := middleware.GetUserFromContext(r)
	if user == nil {
		return 0
	}
	return user.ID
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

func (h *UploadHandler) buildVariantURLs(storedFilename string) map[string]string {

	ext := filepath.Ext(storedFilename)
	nameWithoutExt := storedFilename[:len(storedFilename)-len(ext)]

	variants := map[string]string{}

	variantName := []string{"thumbnail", "medium", "large"}

	for _, variant := range variantName {
		variantFilename := fmt.Sprintf("%s_%s%s", nameWithoutExt, variant, ext)

		if h.Storage.Exists(variantFilename) {
			variants[variant] = h.BaseURL + "/files/" + variantFilename
		}
	}

	return variants

}

func (h *UploadHandler) DeleteFile(w http.ResponseWriter, r *http.Request) {

	vars := mux.Vars(r)
	fileID := vars["id"]

	if fileID == "" {
		respondError(w, "file id not found", http.StatusBadRequest)
		return
	}

	var file models.File
	results := h.DB.First(&file, fileID)

	if results.Error != nil {
		respondError(w, "Data not found", http.StatusNotFound)
		return
	}

	userID := getUserID(r)
	if file.UserID != userID {
		respondError(w, "Not authorized", http.StatusForbidden)
		return
	}

	err := h.Storage.Delete(file.StoredFilename)
	if err != nil {
		fmt.Printf("Warning: Failed to delete file from storage: %v\n", err)
	}

	if h.ImageService.IsImage(file.StoredFilename) {
		h.deleteImageVariants(file.StoredFilename)
	}

	result := h.DB.Delete(&file)
	if result.Error != nil {
		respondError(w, "Failed to delete file metadata", http.StatusInternalServerError)
		return
	}

	respondJSON(w, map[string]interface{}{
		"success": true,
		"message": "File deleted successfully",
	})

}

func (h *UploadHandler) deleteImageVariants(storedFilename string) {

	ext := filepath.Ext(storedFilename)
	nameWithoutEXT := storedFilename[:len(storedFilename)-len(ext)]

	variantName := []string{"thumbnail", "medium", "large"}

	for _, variant := range variantName {

		variantFilename := fmt.Sprintf("%s_%s%s", nameWithoutEXT, variant, ext)

		err := h.Storage.Delete(variantFilename)
		if err != nil {
			fmt.Printf("Warning: Failed to delete image variant %s: %v\n", variantFilename, err)
		}

	}

}