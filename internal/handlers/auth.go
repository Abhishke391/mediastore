package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/Abhishke391/mediastore/internal/models"
	"github.com/Abhishke391/mediastore/internal/services"
	"golang.org/x/crypto/bcrypt"
)

type AuthHandler struct {
	AuthService *services.AuthService
}

func NewAuthHandler(authService *services.AuthService) *AuthHandler {
	return &AuthHandler{
		AuthService: authService,
	}
}

func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {

	var req struct {
		Email	string `json:"email"`
		Password string `json:"password"`
		Name string `json:"name"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if req.Email == "" || req.Password == "" {
		respondError(w, "Email and password are required", http.StatusBadRequest)
		return
	}

	if len(req.Password) < 8 {
		respondError(w, "Password must be at least 8 characters", http.StatusBadRequest)
		return
	}

	//check if user already exists
	var existingUser models.User
	if err := h.AuthService.DB.Where("email = ?", req.Email).First(&existingUser).Error; err == nil {
		respondError(w, "User with this email already exists", http.StatusConflict)
		return
	}

	hasedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		respondError(w, "Failed to hash password", http.StatusInternalServerError)
		return
	}

	//create user 
	user := models.User{
		Email: req.Email,
		Password: string(hasedPassword),
		Name: req.Name,
		StorageLimit: 1073741824,
		IsActive: true,
		Role: "user",
	}

	if err := h.AuthService.DB.Create(&user).Error; err != nil {
		respondError(w, "Failed to create user", http.StatusInternalServerError)
		return
	}

	apiKey, err := h.AuthService.GenerateAPIKey(user.ID, "Default Key")
	if err != nil {
		respondError(w, "Failed to generate API key", http.StatusInternalServerError)
		return
	}

	respondJSON(w, map[string]interface{}{
		"success": true,
		"message": "Account created successfully",
		"user": map[string]interface{}{
			"id":    user.ID,
			"email": user.Email,
			"name":  user.Name,
		},
		"api_key": apiKey.Key,
	})

}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {

	var req struct {
		Email	string `json:"email"`
		Password string `json:"password"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	user, err := h.AuthService.Login(req.Email, req.Password)
	if err != nil {
		respondError(w, "Invalid credentials", http.StatusBadRequest)
		return
	}

	// var apiKeys []map[string]interface{}

	respondJSON(w, map[string]interface{}{
		"success": true,
		"user": map[string]interface{}{
			"id": user.ID,
			"email": user.Email,
			"created_at": user.CreatedAt,
		},
		"message": "Login successful, use your api key to access the service",
	})

}

