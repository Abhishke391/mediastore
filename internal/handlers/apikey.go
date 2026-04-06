package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/Abhishke391/mediastore/internal/middleware"
	"github.com/Abhishke391/mediastore/internal/models"
	"github.com/Abhishke391/mediastore/internal/services"
	"github.com/gorilla/mux"
	"gorm.io/gorm"
)

type APIKeyHandler struct {
	AuthService *services.AuthService
	DB *gorm.DB
}

func NewAPIKeyHandler(authService *services.AuthService, db *gorm.DB) *APIKeyHandler {
	return &APIKeyHandler{
		AuthService: authService,
		DB: db,
	}
}

func (h *APIKeyHandler) ListAPIKeys(w http.ResponseWriter, r *http.Request) {

	user := middleware.GetUserFromContext(r)
	if user == nil {
		respondError(w, "Authentication error", http.StatusUnauthorized)
		return
	}

	var apiKeys []struct {
		ID         uint   `json:"id"`
		Key        string `json:"key"`
		Name       string `json:"name"`
		IsActive   bool   `json:"is_active"`
		LastUsedAt *string `json:"last_used_at"`
		CreatedAt  string `json:"created_at"`
	}

	err := h.DB.Table("api_keys").Select("id, key, name, is_active, last_used_at, created_at").Where("user_id = ?", user.ID).Order(
		"created_at DESC",
	).Scan(&apiKeys).Error

	if err != nil {
		respondError(w, "Failed to fetch api keys", http.StatusInternalServerError)
		return
	}

	for i := range apiKeys {
		if len(apiKeys[i].Key) > 0 {
			apiKeys[i].Key = "sk_live_..." + apiKeys[i].Key[len(apiKeys[i].Key)-8:]
		}
	}

	respondJSON(w, map[string]interface{}{
		"success": true,
		"count":   len(apiKeys),
		"keys":    apiKeys,
	})

} 

func (h *APIKeyHandler) GenerateAPIKey(w http.ResponseWriter, r *http.Request) {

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
		respondError(w, "Key name is required", http.StatusBadRequest)
		return
	}

	var keyCount int64
	h.DB.Model(&models.APIKey{}).Where("user_id = ?", user.ID).Count(&keyCount)

	if keyCount >= 5 {
		respondError(w, "Maximum API key limit reached(5 keys per user)", http.StatusForbidden)
		return
	}

	apiKey, err := h.AuthService.GenerateAPIKey(user.ID, req.Name)
	if err != nil {
		respondError(w, "Failed to generate API key", http.StatusInternalServerError)
		return
	}

	respondJSON(w, map[string]interface{}{
		"success": true,
		"message": "API key created successfully",
		"api_key": map[string]interface{}{
			"id":         apiKey.ID,
			"key":        apiKey.Key, // Show full key ONLY on creation!
			"name":       apiKey.Name,
			"is_active":  apiKey.IsActive,
			"created_at": apiKey.CreatedAt,
		},
		"warning": "Save this key securely. You won't be able to see it again!",
	})

}

func (h *APIKeyHandler) RevokeAPIKey(w http.ResponseWriter, r *http.Request) {

	user := middleware.GetUserFromContext(r)

	if user == nil {
		respondError(w, "Authentication error", http.StatusUnauthorized)
		return
	}

	vars := mux.Vars(r)
	keyID := vars["id"]

	if keyID == "" {
		respondError(w, "API key ID is required", http.StatusBadRequest)
		return
	}

	var apiKey models.APIKey
	result := h.DB.First(&apiKey, keyID)
	if result.Error != nil {
		respondError(w, "API key not found", http.StatusNotFound)
		return
	}

	currentKey := r.Header.Get("X-API-Key")
	if currentKey == "" {
		auth := r.Header.Get("Authorization")
		if len(auth) > 7 {
			currentKey = auth[7:] // Remove "Bearer " prefix
		}
	}

	if apiKey.Key == currentKey {
		respondError(w, "Cannot revoke the API key currently in use", http.StatusBadRequest)
		return
	}

	apiKey.IsActive = false
	if err := h.DB.Save(&apiKey).Error; err != nil {
		respondError(w, "Failed to revoke API key", http.StatusInternalServerError)
		return
	}

	respondJSON(w, map[string]interface{}{
		"success": true,
		"message": "API key revoked successfully",
	})
	
}

func (h *APIKeyHandler) UpdateKeyName(w http.ResponseWriter, r *http.Request) {
	user := middleware.GetUserFromContext(r)
	if user == nil {
		respondError(w, "Authorization failed", http.StatusUnauthorized)
		return
	}

	vars := mux.Vars(r)
	keyID := vars["id"]

	if keyID == "" {
		respondError(w, "API key ID is required", http.StatusBadRequest)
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
		respondError(w, "Key name is required", http.StatusBadRequest)
		return
	}

	var apiKey models.APIKey
	result := h.DB.First(&apiKey, keyID)
	if result.Error != nil {
		respondError(w, "Key is not found", http.StatusNotFound)
		return
	}

	if apiKey.UserID != user.ID {
		respondError(w, "Not authorized to update this key", http.StatusForbidden)
		return
	}

	apiKey.Name = req.Name
	if err := h.DB.Save(&apiKey).Error; err != nil {
		respondError(w, "Failed to update the key name", http.StatusInternalServerError)
		return
	}

	respondJSON(w, map[string]interface{}{
		"success": true,
		"message": "API key name updated successfully",
		"api_key": map[string]interface{}{
			"id":   apiKey.ID,
			"name": apiKey.Name,
		},
	})

}

func (h *APIKeyHandler) ViewAPIKey(w http.ResponseWriter, r *http.Request) {
	user := middleware.GetUserFromContext(r)
	if user == nil {
		respondError(w, "Authorization failed", http.StatusUnauthorized)
		return
	}
	vars := mux.Vars(r)
	keyID := vars["id"]

	if keyID == "" {
		respondError(w, "API key ID is required", http.StatusBadRequest)
		return
	}

	var apiKey models.APIKey
	if err := h.DB.First(&apiKey, keyID).Error; err != nil {
		respondError(w, "API key not found", http.StatusNotFound)
		return
	}

	if apiKey.UserID != user.ID {
		respondError(w, "Key is not belonged to the user", http.StatusForbidden)
		return
	}

	respondJSON(w, map[string]interface{}{
		"success": true,
		"key": apiKey,
	})

}