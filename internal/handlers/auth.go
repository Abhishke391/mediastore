package handlers

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"time"

	"github.com/Abhishke391/mediastore/internal/models"
	"github.com/Abhishke391/mediastore/internal/services"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type AuthHandler struct {
	AuthService  *services.AuthService
	DB           *gorm.DB
	emailService *services.EmailService
}

func NewAuthHandler(authService *services.AuthService, db *gorm.DB, emailService *services.EmailService) *AuthHandler {
	return &AuthHandler{
		AuthService:  authService,
		DB:           db,
		emailService: emailService,
	}
}

func generateToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

// Register creates a new user account
func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Email    string `json:"email"`
		Password string `json:"password"`
		Name     string `json:"name"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":"Invalid request"}`, http.StatusBadRequest)
		return
	}

	// Validation
	if req.Name == "" || req.Email == "" || req.Password == "" {
		http.Error(w, `{"error":"All fields are required"}`, http.StatusBadRequest)
		return
	}

	if len(req.Password) < 8 {
		http.Error(w, `{"error":"Password must be at least 8 characters"}`, http.StatusBadRequest)
		return
	}

	// Check if user exists
	var existingUser models.User
	if err := h.DB.Where("email = ?", req.Email).First(&existingUser).Error; err == nil {
		http.Error(w, `{"error":"Email already registered"}`, http.StatusConflict)
		return
	}

	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		http.Error(w, `{"error":"Failed to process password"}`, http.StatusInternalServerError)
		return
	}

	// Generate verification token
	verificationToken, err := generateToken()
	if err != nil {
		http.Error(w, `{"error":"Failed to generate verification token"}`, http.StatusInternalServerError)
		return
	}

	// Create user (unverified)
	user := models.User{
		Name:                   req.Name,
		Email:                  req.Email,
		Password:               string(hashedPassword),
		Role:                   "user",
		IsActive:               false, // Not active until verified
		EmailVerified:          false,
		EmailVerificationToken: verificationToken,
		TokenExpiresAt:         time.Now().Add(24 * time.Hour), // Token valid for 24 hours
		StorageLimit:           1073741824,                     // 1GB
	}

	if err := h.DB.Create(&user).Error; err != nil {
		http.Error(w, `{"error":"Failed to create account"}`, http.StatusInternalServerError)
		return
	}

	// Send verification email
	if err := h.emailService.SendVerificationEmail(user.Email, verificationToken); err != nil {
		// Log error but don't fail registration
		// User can resend verification email later
		// TODO: Add logging
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Account created! Please check your email to verify your account.",
		"user": map[string]interface{}{
			"id":    user.ID,
			"name":  user.Name,
			"email": user.Email,
			"role":  user.Role,
		},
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
