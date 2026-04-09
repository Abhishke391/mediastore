package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/Abhishke391/mediastore/internal/models"
	"github.com/Abhishke391/mediastore/internal/services"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type AuthHandler struct {
	AuthService  *services.AuthService
	DB           *gorm.DB
	EmailService *services.EmailService
}

func NewAuthHandler(authService *services.AuthService, db *gorm.DB, emailService *services.EmailService) *AuthHandler {
	return &AuthHandler{
		AuthService:  authService,
		DB:           db,
		EmailService: emailService,
	}
}

// Register creates a new user account
func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Email    string `json:"email"`
		Password string `json:"password"`
		Name     string `json:"name"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Validate
	if req.Email == "" || req.Password == "" {
		respondError(w, "Email and password are required", http.StatusBadRequest)
		return
	}

	if len(req.Password) < 8 {
		respondError(w, "Password must be at least 8 characters", http.StatusBadRequest)
		return
	}

	// Check if user exists
	var existingUser models.User
	if err := h.DB.Where("email = ?", req.Email).First(&existingUser).Error; err == nil {
		respondError(w, "User already exists", http.StatusConflict)
		return
	}

	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		respondError(w, "Failed to hash password", http.StatusInternalServerError)
		return
	}

	// Create user
	user := models.User{
		Email:        req.Email,
		Password:     string(hashedPassword),
		Name:         req.Name,
		StorageLimit: 1073741824, // 1GB default
		IsActive:     true,
		Role:         "user",
	}

	if err := h.DB.Create(&user).Error; err != nil {
		respondError(w, "Failed to create user", http.StatusInternalServerError)
		return
	}

	// Generate initial API key
	apiKeyStr, err := h.AuthService.GenerateAPIKey(user.ID, "Default Key")
	if err != nil {
		respondError(w, "Failed to generate API key", http.StatusInternalServerError)
		return
	}

	// Send welcome email
	go h.EmailService.SendWelcomeEmail(&user)

	respondJSON(w, map[string]interface{}{
		"success": true,
		"message": "Account created successfully",
		"user": map[string]interface{}{
			"id":    user.ID,
			"email": user.Email,
			"name":  user.Name,
			"role":  user.Role,
		},
		"api_key": apiKeyStr,
	})
}

// Login authenticates a user
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Find user
	var user models.User
	if err := h.DB.Where("email = ?", req.Email).First(&user).Error; err != nil {
		respondError(w, "Invalid credentials", http.StatusUnauthorized)
		return
	}

	// Check if user is active
	if !user.IsActive {
		respondError(w, "Account is disabled", http.StatusForbidden)
		return
	}

	// Verify password
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		respondError(w, "Invalid credentials", http.StatusUnauthorized)
		return
	}

	// Get user's first active API key or generate one
	var apiKey models.APIKey
	if err := h.DB.Where("user_id = ? AND is_active = ?", user.ID, true).First(&apiKey).Error; err != nil {
		// No active key, generate one
		keyStr, err := h.AuthService.GenerateAPIKey(user.ID, "Auto-generated")
		if err != nil {
			respondError(w, "Failed to generate API key", http.StatusInternalServerError)
			return
		}
		apiKey.Key = keyStr.Key
	}

	respondJSON(w, map[string]interface{}{
		"success": true,
		"message": "Login successful",
		"user": map[string]interface{}{
			"id":    user.ID,
			"email": user.Email,
			"name":  user.Name,
			"role":  user.Role,
		},
		"api_key": apiKey.Key,
	})
}
