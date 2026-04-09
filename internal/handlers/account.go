package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/Abhishke391/mediastore/internal/middleware"
	"github.com/Abhishke391/mediastore/internal/models"
	"golang.org/x/crypto/bcrypt"

	"gorm.io/gorm"
)

// AccountHandler handles account-related endpoints
type AccountHandler struct {
	DB *gorm.DB
}

// NewAccountHandler creates a new account handler
func NewAccountHandler(db *gorm.DB) *AccountHandler {
	return &AccountHandler{
		DB: db,
	}
}

// GetAccount handles GET /api/account
func (h *AccountHandler) GetAccount(w http.ResponseWriter, r *http.Request) {
	// Get user from context
	user := middleware.GetUserFromContext(r)
	if user == nil {
		respondError(w, "Authentication error", http.StatusUnauthorized)
		return
	}

	// Return account info
	respondJSON(w, map[string]interface{}{
		"success": true,
		"account": map[string]interface{}{
			"id":                 user.ID,
			"email":              user.Email,
			"storage_used_mb":    user.StorageUsedMB(),
			"storage_limit_mb":   user.StorageLimitMB(),
			"storage_percentage": user.StorageUsagePercent(),
			"created_at":         user.CreatedAt,
		},
	})
}

// GetUsageStats handles GET /api/account/stats
func (h *AccountHandler) GetUsageStats(w http.ResponseWriter, r *http.Request) {
	// Get user from context
	user := middleware.GetUserFromContext(r)
	if user == nil {
		respondError(w, "Authentication error", http.StatusUnauthorized)
		return
	}

	// 1. Total files
	var totalFiles int64
	h.DB.Model(&models.File{}).Where("user_id = ?", user.ID).Count(&totalFiles)

	// 2. Total images (files with image types)
	var totalImages int64
	h.DB.Model(&models.File{}).
		Where("user_id = ? AND file_type LIKE ?", user.ID, "image%").
		Count(&totalImages)

	// 3. Total documents (PDFs, text, etc)
	var totalDocuments int64
	h.DB.Model(&models.File{}).
		Where("user_id = ? AND file_type NOT LIKE ?", user.ID, "image%").
		Count(&totalDocuments)

	// 4. Largest file
	var largestFile models.File
	h.DB.Where("user_id = ?", user.ID).
		Order("size DESC").
		Limit(1).
		First(&largestFile)

	// 5. Oldest file
	var oldestFile models.File
	h.DB.Where("user_id = ?", user.ID).
		Order("uploaded_at ASC").
		Limit(1).
		First(&oldestFile)

	// 6. Newest file
	var newestFile models.File
	h.DB.Where("user_id = ?", user.ID).
		Order("uploaded_at DESC").
		Limit(1).
		First(&newestFile)

	// 7. Files by type breakdown
	var filesByType []struct {
		FileType string `json:"type"`
		Count    int64  `json:"count"`
	}
	h.DB.Model(&models.File{}).
		Select("file_type as type, COUNT(*) as count").
		Where("user_id = ?", user.ID).
		Group("file_type").
		Scan(&filesByType)

	// 8. Recent uploads (last 7 days activity)
	var recentUploads []struct {
		Date  string `json:"date"`
		Count int64  `json:"count"`
	}
	h.DB.Model(&models.File{}).
		Select("DATE(uploaded_at) as date, COUNT(*) as count").
		Where("user_id = ? AND uploaded_at >= DATE('now', '-7 days')", user.ID).
		Group("DATE(uploaded_at)").
		Order("date DESC").
		Scan(&recentUploads)

	// get total active API keys 
	var activeAPIKeys int64
	h.DB.Model(&models.APIKey{}).Where("user_id = ? AND is_active = ?", user.ID, true).Count(&activeAPIKeys)


	// Build response
	stats := map[string]interface{}{
		"total_files":       totalFiles,
		"total_images":      totalImages,
		"total_documents":   totalDocuments,
		"storage_used_mb":   user.StorageUsedMB(),
		"storage_limit_mb":  user.StorageLimitMB(),
		"files_by_type":     filesByType,
		"recent_uploads":    recentUploads,
		"active_api_keys":   activeAPIKeys,
	}

	// Add largest file if exists
	if largestFile.ID != 0 {
		stats["largest_file"] = map[string]interface{}{
			"name":    largestFile.OriginalName,
			"size_mb": largestFile.SizeInMB(),
		}
	}

	// Add oldest file if exists
	if oldestFile.ID != 0 {
		stats["oldest_file"] = map[string]interface{}{
			"name":        oldestFile.OriginalName,
			"uploaded_at": oldestFile.UploadedAt,
		}
	}

	// Add newest file if exists
	if newestFile.ID != 0 {
		stats["newest_file"] = map[string]interface{}{
			"name":        newestFile.OriginalName,
			"uploaded_at": newestFile.UploadedAt,
		}
	}

	respondJSON(w, map[string]interface{}{
		"success": true,
		"stats":   stats,
	})
}

func (h *AccountHandler) SaveProfileInfo(w http.ResponseWriter, r *http.Request) {
	user := middleware.GetUserFromContext(r)
	if user == nil {
		respondError(w, "Authentication error", http.StatusUnauthorized)
		return
	}

	var req struct {
		Name string `json:"name"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if req.Name == "" {
		respondError(w, "Name is required", http.StatusBadRequest)
		return
	}

	//update user name
	if err := h.DB.Model(&user).Update("name", req.Name).Error; err != nil {
		respondError(w, "Failed to update profile", http.StatusInternalServerError)
		return
	}

	respondJSON(w, map[string]interface{}{
		"success": true,
		"user": user,
	})
}

// function to reset user password
func (h *AccountHandler) ResetPassword(w http.ResponseWriter, r *http.Request) {
	user := middleware.GetUserFromContext(r)
	if user == nil {
		respondError(w, "Authentication error", http.StatusUnauthorized)
		return
	}

	var req struct {
		CurrentPassword string `json:"current_password"`
		NewPassword     string `json:"new_password"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if req.CurrentPassword == "" || req.NewPassword == "" {
		respondError(w, "Current and new password are required", http.StatusBadRequest)
		return
	}

	//verify current password
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.CurrentPassword)); err != nil {
		respondError(w, "Current password is incorrect", http.StatusUnauthorized)
		return
	}

	if len(req.NewPassword) < 8 {
		respondError(w, "New password must be at least 8 characters", http.StatusBadRequest)
		return
	}

	//hash new password
	newHashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		respondError(w, "Failed to hash new password", http.StatusInternalServerError)
		return
	}

	//update password in database
	if err := h.DB.Model(&user).Update("password", string(newHashedPassword)).Error; err != nil {
		respondError(w, "Failed to update password", http.StatusInternalServerError)
		return
	}

	respondJSON(w, map[string]interface{}{
		"success": true,
		"message": "Password reset success",
	})
}