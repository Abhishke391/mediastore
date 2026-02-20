package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/Abhishke391/mediastore/internal/services"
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
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if req.Email == "" || req.Password == "" {
		respondError(w, "Email and password are required", http.StatusBadRequest)
		return
	}

	if len(req.Password) < 6 {
		respondError(w, "Password must be at least 6 characters", http.StatusBadRequest)
		return
	}

	user, apiKey, err := h.AuthService.RegisterUser(req.Email, req.Password)
	if err != nil {
		respondError(w, err.Error(), http.StatusBadRequest)
		return
	}

	respondJSON(w, map[string]interface{}{
		"success": true,
		"message": "Account created successfully",
		"user": map[string]interface{}{
			"id": user.ID,
			"email": user.Email,
			"created_at": user.CreatedAt,
		},
		"api_key": map[string]interface{}{
			"key": apiKey.Key,
			"name": apiKey.Name,
			"created_at": apiKey.CreatedAt,
		},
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