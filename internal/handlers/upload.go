package handlers

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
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
	Storage          storage.Storage
	DB               *gorm.DB
	BaseURL          string
	ImageService     *services.ImageService
	TransformService *services.TransformService
	FileValidator    *services.FileValidator
}

func NewUploadHandler(storage storage.Storage, db *gorm.DB, baseURL string, imageService *services.ImageService) *UploadHandler {
	return &UploadHandler{
		Storage:      storage,
		DB:           db,
		BaseURL:      baseURL,
		ImageService: imageService,
	}
}

func (h *UploadHandler) Upload(w http.ResponseWriter, r *http.Request) {
	user := middleware.GetUserFromContext(r)
	if user == nil {
		respondError(w, "Authentication error", http.StatusUnauthorized)
		return
	}
	if err := r.ParseMultipartForm(50 << 20); err != nil {
		respondError(w, "file is too large or invalid form", http.StatusBadRequest)
		return
	}
	// 2. Get the file from form
	file, header, err := r.FormFile("file")
	if err != nil {
		respondError(w, "No file provided", http.StatusBadRequest)
		return
	}
	defer file.Close()

	// 3. Read file data
	data, err := io.ReadAll(file)
	if err != nil {
		respondError(w, "Failed to read file", http.StatusInternalServerError)
		return
	}
	userPlan := "free"
	//TODO get user plan from the database

	//security validations
	if err := h.FileValidator.ValidateFile(header.Filename, data, userPlan); err != nil {
		respondError(w, err.Error(), http.StatusBadRequest)
		return
	}
	fileSize := int64(len(data))
	if user.StorageUsed+fileSize > user.StorageLimit {
		respondError(w, "Storage limit exceeded", http.StatusForbidden)
		return
	}

	ext := strings.ToLower(filepath.Ext(header.Filename))
	storedFilename := fmt.Sprintf("%s%s", uuid.New().String(), ext)

	fileID, err := h.Storage.Save(storedFilename, data)
	if err != nil {
		respondError(w, "Failed to save file", http.StatusInternalServerError)
		return
	}

	mimeType := http.DetectContentType(data)

	var fileURL string
	if appwriteStorage, ok := h.Storage.(*storage.AppwriteStorage); ok {
		// Using Appwrite - use GetFileURL with file ID
		fileURL = appwriteStorage.GetFileURL(fileID)
	} else {
		// Using disk storage - use filename
		fileURL = fmt.Sprintf("%s/files/%s", h.BaseURL, storedFilename)
	}
	fileRecord := models.File{
		UserID:         user.ID,
		Filename:       storedFilename,
		OriginalName:   header.Filename,
		AppwriteFileID: fileID, // Store the file ID (Appwrite ID or filename for disk)
		Size:           fileSize,
		FileType:       mimeType,
		StoragePath:    fileURL,
		UploadedAt:     time.Now(),
	}

	// 8. Save to database (within a transaction for safety)
	tx := h.DB.Begin()

	if err := tx.Create(&fileRecord).Error; err != nil {
		tx.Rollback()
		h.Storage.Delete(storedFilename)
		respondError(w, "Failed to save file metadata", http.StatusInternalServerError)
		return
	}

	// 9. Update user's storage usage
	if err := tx.Model(&models.User{}).Where("id = ?", user.ID).
		Update("storage_used", gorm.Expr("storage_used + ?", header.Size)).Error; err != nil {
		tx.Rollback()
		h.Storage.Delete(storedFilename)
		respondError(w, "Failed to update storage quota", http.StatusInternalServerError)
		return
	}

	tx.Commit()

	// 10. If it's an image, process variants in parallel! 🚀
	var variants []services.ImageVariant
	if h.ImageService.IsImage(storedFilename) {
		variants, err = h.ImageService.ProcessImageVariants(fileURL, storedFilename)
		if err != nil {
			// Don't fail the upload if variant processing fails
			// Just log the error
			fmt.Printf("Warning: Failed to create image variants: %v\n", err)
		}
	}

	// 11. Build response with all variants
	response := map[string]interface{}{
		"id":            fileRecord.ID,
		"original_name": fileRecord.OriginalName,
		"size":          fileRecord.Size,
		"size_mb":       fileRecord.SizeInMB(),
		"type":          fileRecord.FileType,
		"url":           fileRecord.PublicURL(h.BaseURL),
		"uploaded_at":   fileRecord.UploadedAt,
	}

	// Add variants if image
	if len(variants) > 0 {
		variantURLs := make(map[string]string)
		for _, variant := range variants {
			variantURLs[variant.Name] = h.BaseURL + "/files/" + variant.Filename
		}
		response["variants"] = variantURLs
	}

	// 12. Respond with success
	respondJSON(w, map[string]interface{}{
		"success": true,
		"file":    response,
	})
}

func (h *UploadHandler) ServeFile(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	filename := vars["filename"]

	// Build file path
	filePath := filepath.Join(h.Storage.GetBasePath(), filename)

	// Check if file exists
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		http.Error(w, "File not found", http.StatusNotFound)
		return
	}

	// Check if there are transformation parameters
	if len(r.URL.Query()) > 0 {
		// Only transform images
		if h.ImageService.IsImage(filename) {
			h.serveTransformedImage(w, r, filePath)
			return
		}
	}

	// Serve original file
	http.ServeFile(w, r, filePath)
}

func (h *UploadHandler) serveTransformedImage(w http.ResponseWriter, r *http.Request, originalPath string) {
	params := services.ParseTransformParams(r.URL.Query())

	transfromedPath, err := h.TransformService.Transform(originalPath, params)
	if err != nil {
		log.Printf("Transform error: %v", err)
		http.Error(w, "Failed to transform image", http.StatusInternalServerError)
		return
	}

	http.ServeFile(w, r, transfromedPath)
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
	user := middleware.GetUserFromContext(r)
	if user == nil {
		respondError(w, "Authentication error", http.StatusUnauthorized)
		return
	}
	// 1. Get file ID from URL
	vars := mux.Vars(r)
	fileID := vars["id"]

	if fileID == "" {
		respondError(w, "File ID required", http.StatusBadRequest)
		return
	}

	// 2. Get file from database
	var file models.File
	result := h.DB.First(&file, fileID)
	if result.Error != nil {
		respondError(w, "File not found", http.StatusNotFound)
		return
	}

	storageFileID := file.AppwriteFileID
	if storageFileID == "" {
		storageFileID = file.Filename
	}

	// 3. Check ownership (important for security!)
	userID := getUserID(r)
	if file.UserID != userID {
		respondError(w, "Not authorized to delete this file", http.StatusForbidden)
		return
	}

	// 4. Delete original file from storage
	err := h.Storage.Delete(file.StoredFilename)
	if err != nil {
		// Log error but continue - file might already be deleted
		fmt.Printf("Warning: Failed to delete file from storage with name: %v\n", err)
		// try with storageFileID
		err := h.Storage.Delete(storageFileID)
		if err != nil {
			respondError(w, "Failed to delete file from storage", http.StatusInternalServerError)
			return
		}
	}

	// 5. If image, delete all variants too
	if h.ImageService.IsImage(file.StoredFilename) {
		h.deleteImageVariants(file.StoredFilename)
	}

	// 6. Delete from database and return storage (transaction for safety)
	tx := h.DB.Begin()

	// Delete file record
	if err := tx.Delete(&file).Error; err != nil {
		tx.Rollback()
		respondError(w, "Failed to delete file record", http.StatusInternalServerError)
		return
	}

	// Return storage to user (decrement storage_used)
	if err := tx.Model(&models.User{}).Where("id = ?", userID).
		Update("storage_used", gorm.Expr("storage_used - ?", file.Size)).Error; err != nil {
		tx.Rollback()
		respondError(w, "Failed to update storage quota", http.StatusInternalServerError)
		return
	}

	tx.Commit()

	// 7. Success response
	respondJSON(w, map[string]interface{}{
		"success":          true,
		"message":          "File deleted successfully",
		"storage_freed_mb": float64(file.Size) / 1024 / 1024,
	})
}

func (h *UploadHandler) deleteImageVariants(storedFilename string) {
	ext := filepath.Ext(storedFilename)
	nameWithoutExt := storedFilename[:len(storedFilename)-len(ext)]

	variants := []string{"thumbnail", "medium", "large"}
	for _, variant := range variants {
		variantFilename := fmt.Sprintf("%s_%s%s", nameWithoutExt, variant, ext)
		err := h.Storage.Delete(variantFilename)
		if err != nil {
			// Log but don't fail - variant might not exist
			fmt.Printf("Warning: Failed to delete variant %s: %v\n", variant, err)
		}
	}
}

func (h *UploadHandler) UpdateFile(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	fileID := vars["id"]

	if fileID == "" {
		respondError(w, "ID must be required", http.StatusBadRequest)
		return
	}

	var req struct {
		OrginalName string `json:"original_name"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, "Original name cannot be empty", http.StatusBadRequest)
		return
	}

	var file models.File
	result := h.DB.First(&file, fileID)
	if result.Error != nil {
		respondError(w, "File not found", http.StatusNotFound)
		return
	}

	userId := getUserID(r)
	if file.UserID != userId {
		respondError(w, "Not authorized to update this file", http.StatusForbidden)
		return
	}

	tx := h.DB.Begin()

	if err := tx.Model(&file).Where("id = ?", fileID).Update("original_name", req.OrginalName).Error; err != nil {
		tx.Rollback()
		respondError(w, "Failed to update file name", http.StatusInternalServerError)
		return
	}

	tx.Commit()

	response := map[string]interface{}{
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
			response["variants"] = variants
		}
	}

	respondJSON(w, map[string]interface{}{
		"success": true,
		"message": "File uploaded successfully",
		"file":    response,
	})

}
