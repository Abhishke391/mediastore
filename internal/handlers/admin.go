package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/Abhishke391/mediastore/internal/models"
	"github.com/gorilla/mux"
	"gorm.io/gorm"
)

type AdminHandler struct {
	DB *gorm.DB
}

func NewAdminHandler(db *gorm.DB) *AdminHandler {
	return &AdminHandler{
		DB: db,
	}
}

func (h *AdminHandler) GetAllUsers(w http.ResponseWriter, r *http.Request) {
	// var users []models.User
	page := 1
	limit := 20

	if p := r.URL.Query().Get("page"); p != "" {
		if val, err := strconv.Atoi(p); err == nil && val > 0 {
			page = val
		}
	}
	if l := r.URL.Query().Get("limit"); l != "" {
		if val, err := strconv.Atoi(l); err == nil && val > 0 && val <= 100 {
			limit = val
		}
 	}
	offset := (page - 1) * limit

	//count total users 
	var total int64
	h.DB.Model(&models.User{}).Count(&total)

	type UserWithStats struct {
		models.User
		FileCount int64 `json:"file_count"`
		APIKeyCount int64 `json:"api_key_count"`
	}

	var userStats []UserWithStats
	h.DB.Model(&models.User{}).
		Select("users.*, COUNT(DISTINCT files.id) AS file_count, COUNT(DISTINCT api_keys.id) AS api_key_count").
		Joins("LEFT JOIN files ON files.user_id = users.id").
		Joins("LEFT JOIN api_keys ON api_keys.user_id = users.id").
		Group("users.id").
		Limit(limit).
		Offset(offset).
		Scan(&userStats)

	respondJSON(w, map[string]interface{}{
		"success": true,
		"users": userStats,
		"pagination": map[string]interface{}{
			"page": page,
			"limit": limit,
			"total": total,
			"total_pages": (total + int64(limit) - 1) / int64(limit),
		},
	})
}

func (h *AdminHandler) GetUserDetails(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	userID := vars["id"]

	var user models.User
	if err := h.DB.First(&user, userID).Error; err != nil {
		respondError(w, "User not found", http.StatusNotFound)
		return
	}
	
	//get user's files 
	var files []models.File
	h.DB.Where("user_id = ?", userID).Order("created_at DESC").Limit(10).Find(&files)

	//get user's api keys 
	var apiKeys []models.APIKey
	h.DB.Where("user_id = ?", userID).Find(&apiKeys)

	//get recent logs of user
	var logs []models.LogEntry
	h.DB.Where("user_id = ?", userID).Order("timestamp DESC").Limit(20).Find(&logs)

	respondJSON(w, map[string]interface{}{
		"success": true,
		"user": user,
		"files": files,
		"api_keys": apiKeys,
		"logs": logs,
	})
}

func (h *AdminHandler) UpdateUser(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	userID := vars["id"]

	var req struct {
		StorageLimit *int64 `json:"storage_limit"`
		IsActive     *bool  `json:"is_active"`
		Role         *string `json:"role"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, "Invalid request Body", http.StatusBadRequest)
		return
	}

	var user models.User
	if err := h.DB.First(&user, userID).Error; err != nil {
		respondError(w, "User not found", http.StatusNotFound)
		return
	}

	//update fields if provided
	updates := make(map[string]interface{})
	if req.StorageLimit != nil {
		updates["storage_limit"] = *req.StorageLimit
	}
	if req.IsActive != nil {
		updates["is_active"] = *req.IsActive
	}
	if req.Role != nil {
		if *req.Role != "user" && *req.Role != "admin" {
			respondError(w, "Invalid role value", http.StatusBadRequest)
			return
		}
		updates["role"] = *req.Role
	}

	if err := h.DB.Model(&user).Updates(updates).Error; err != nil {
		respondError(w, "Failed to update the user", http.StatusInternalServerError)
		return
	}

	h.DB.First(&user,userID)
	respondJSON(w, map[string]interface{}{
		"success": true, 
		"user": user,
	})
}

// delete the user
func (h *AdminHandler) DeleteUser(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	userID := vars["id"]

	var user models.User
	if err := h.DB.First(&user, userID).Error; err != nil {
		respondError(w, "User not found", http.StatusNotFound)
		return
	}

	if err := h.DB.Model(&user).Update("is_active", false).Error; err != nil {
		respondError(w, "Failed to deactivate the user", http.StatusInternalServerError)
		return
	}

	respondJSON(w, map[string]interface{}{
		"success": true,
		"message": "User deactivated success",
	})
}

func (h *AdminHandler) GetSystemStats(w http.ResponseWriter, r *http.Request) {
	var stats struct {
		TotalUsers int64 `json:"total_users"`
		ActiveUsers      int64   `json:"active_users"`
		TotalFiles       int64   `json:"total_files"`
		TotalStorageUsed int64   `json:"total_storage_used"`
		TotalStorageGB   float64 `json:"total_storage_gb"`
		TotalAPIKeys     int64   `json:"total_api_keys"`
	}

	h.DB.Model(&models.User{}).Count(&stats.TotalUsers)
	h.DB.Model(&models.User{}).Where("is_active = ?", true).Count(&stats.ActiveUsers)
	h.DB.Model(&models.File{}).Count(&stats.TotalFiles)
	h.DB.Model(&models.APIKey{}).Count(&stats.TotalAPIKeys)

	//sum total storage used
	h.DB.Model(&models.User{}).Select("COALESCE(SUM(storage_used), 0)").Scan(&stats.TotalStorageUsed)
	stats.TotalStorageGB = float64(stats.TotalStorageUsed) / (1024 * 1024 * 1024)

	//get recent sign ups 
	thirtyDaysAgo := time.Now().AddDate(0, 0 , -30)
	var recentSingUps []models.User
	h.DB.Model(&models.User{}).Where("created_at > ?", thirtyDaysAgo).Find(&recentSingUps)

	respondJSON(w, map[string]interface{}{
		"success": true,
		"stats": stats,
		"recent_signups": recentSingUps,
	})
}

//get recent logs 
func (h *AdminHandler) GetRecentLogs(w http.ResponseWriter, r *http.Request) {
	var logs []models.LogEntry
	h.DB.Preload("User").Order("timestamp DESC").Limit(50).Find(&logs)
	respondJSON(w, map[string]interface{}{
		"success": true,
		"logs": logs,
	})
}