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
	jwtService   *services.JWTService
	DB           *gorm.DB
	emailService *services.EmailService
}

func NewAuthHandler(authService *services.AuthService, jwtService *services.JWTService, db *gorm.DB, emailService *services.EmailService) *AuthHandler {
	return &AuthHandler{
		AuthService:  authService,
		jwtService:   jwtService,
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

	// Send verification email asynchronously (non-blocking)
	go func() {
		h.emailService.SendVerificationEmail(user.Email, verificationToken)
	}()

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Account created! Please check your email to verify your account.",
		"user": map[string]interface{}{
			"id":    user.ID,
			"name":  user.Name,
			"email": user.Email,
			"role":  user.Role,
		},
	}); err != nil {
		// Log error if needed
	}
}

// Login authenticates a user
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":"Invalid request"}`, http.StatusBadRequest)
		return
	}

	// Find user
	var user models.User
	if err := h.DB.Where("email = ?", req.Email).First(&user).Error; err != nil {
		http.Error(w, `{"error":"Invalid credentials"}`, http.StatusUnauthorized)
		return
	}

	// Check password
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		http.Error(w, `{"error":"Invalid credentials"}`, http.StatusUnauthorized)
		return
	}

	// Check if email is verified
	if !user.EmailVerified {
		http.Error(w, `{"error":"Please verify your email before logging in. Check your inbox for the verification link."}`, http.StatusForbidden)
		return
	}

	// Check if account is active
	if !user.IsActive {
		http.Error(w, `{"error":"Your account has been deactivated. Please contact support."}`, http.StatusForbidden)
		return
	}

	// Generate JWT tokens
	accessToken, err := h.jwtService.GenerateAccessToken(&user)
	if err != nil {
		http.Error(w, `{"error":"Failed to generate access token"}`, http.StatusInternalServerError)
		return
	}

	refreshToken, err := h.jwtService.GenerateRefreshToken(&user)
	if err != nil {
		http.Error(w, `{"error":"Failed to generate refresh token"}`, http.StatusInternalServerError)
		return
	}

	// Store refresh token in database
	user.RefreshToken = refreshToken
	user.RefreshTokenExpiresAt = time.Now().Add(7 * 24 * time.Hour)
	h.DB.Save(&user)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success":       true,
		"message":       "Login successful",
		"access_token":  accessToken,
		"refresh_token": refreshToken,
		"token_type":    "Bearer",
		"expires_in":    900, // 15 minutes in seconds
		"user": map[string]interface{}{
			"id":    user.ID,
			"name":  user.Name,
			"email": user.Email,
			"role":  user.Role,
		},
	})
}

func (h *AuthHandler) VerifyEmail(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Token string `json:"token"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":"Invalid request"}`, http.StatusBadRequest)
		return
	}
	if req.Token == "" {
		http.Error(w, `{"error":"Token is required"}`, http.StatusBadRequest)
		return
	}
	//find user by token
	var user models.User
	if err := h.DB.Where("email_verification_token = ?", req.Token).First(&user).Error; err != nil {
		http.Error(w, `{"error":"Invalid or expired verification token"}`, http.StatusBadRequest)
		return
	}
	//check for the token is expired
	if time.Now().After(user.TokenExpiresAt) {
		http.Error(w, `{"error":"Verification token has expired"}`, http.StatusBadRequest)
		return
	}
	//check for is email is verified
	if user.EmailVerified {
		http.Error(w, `{"error":"Email already verified"}`, http.StatusBadRequest)
		return
	}
	//update the user
	user.IsActive = true
	user.EmailVerified = true
	user.EmailVerificationToken = ""
	user.TokenExpiresAt = time.Time{}

	if err := h.DB.Save(&user).Error; err != nil {
		http.Error(w, `{"error":"Failed to verify email"}`, http.StatusInternalServerError)
		return
	}
	//send welcome email
	go func() {
		h.emailService.SendWelcomeEmail(user.Email, user.Name)
	}()
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Email verified successfully! You can now log in.",
	}); err != nil {
		// Log error if needed
	}
}

func (h *AuthHandler) ResendVerification(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Email string `json:"email"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":"Invalid request"}`, http.StatusBadRequest)
		return
	}
	if req.Email == "" {
		http.Error(w, `{"error":"Email is required"}`, http.StatusBadRequest)
		return
	}
	var user models.User
	if err := h.DB.Where("email = ?", req.Email).First(&user).Error; err != nil {
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(map[string]interface{}{
			"success": true,
			"message": "If this email is registered, you will receive a verification link.",
		}); err != nil {
			// Log error if needed
		}
		return
	}
	if user.EmailVerified {
		http.Error(w, `{"error":"Email is already verified"}`, http.StatusBadRequest)
		return
	}
	verificationToken, err := generateToken()
	if err != nil {
		http.Error(w, `{"error":"Failed to generate verification token"}`, http.StatusInternalServerError)
		return
	}
	user.EmailVerificationToken = verificationToken
	user.TokenExpiresAt = time.Now().Add(24 * time.Hour)
	if err := h.DB.Save(&user).Error; err != nil {
		http.Error(w, `{"error":"Failed to resend verification email"}`, http.StatusInternalServerError)
		return
	}
	// Send verification email asynchronously (non-blocking)
	go func() {
		h.emailService.SendVerificationEmail(user.Email, verificationToken)
	}()
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Verification email sent! Please check your inbox.",
	}); err != nil {
		// Log error if needed
	}
}

func (h *AuthHandler) ForgotPassword(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Email string `json:"email"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":"Invalid request"}`, http.StatusBadRequest)
		return
	}
	if req.Email == "" {
		http.Error(w, `{"error":"Email is required"}`, http.StatusBadRequest)
		return
	}
	var user models.User
	if err := h.DB.Where("email = ?", req.Email).First(&user).Error; err != nil {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": true,
			"message": "If this email is registered, you will receive a password reset link.",
		})
		return
	}
	resetToken, err := generateToken()
	if err != nil {
		http.Error(w, `{"error":"Failed to generate reset token"}`, http.StatusInternalServerError)
		return
	}
	user.PasswordResetToken = resetToken
	user.TokenExpiresAt = time.Now().Add(1 * time.Hour)
	if err := h.DB.Save(&user).Error; err != nil {
		http.Error(w, `{"error":"Failed to save reset token"}`, http.StatusInternalServerError)
		return
	}
	// Send reset email asynchronously (non-blocking)
	go func() {
		h.emailService.SendPasswordResetEmail(user.Email, resetToken)
	}()
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Password reset email sent! Please check your inbox.",
	})
}

func (h *AuthHandler) ResetPassword(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ResetToken      string `json:"reset_token"`
		NewPassword     string `json:"new_password"`
		ConfirmPassword string `json:"confirm_password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error": "Invalid request body"}`, http.StatusBadRequest)
		return
	}
	if req.ResetToken == "" || req.NewPassword == "" || req.ConfirmPassword == "" {
		http.Error(w, `{"error": "All fields are required"}`, http.StatusBadRequest)
		return
	}
	if req.NewPassword != req.ConfirmPassword {
		http.Error(w, `{"error": "Passwords do not match"}`, http.StatusBadRequest)
		return
	}
	if len(req.NewPassword) < 8 {
		http.Error(w, `{"error": "Password must be at least 8 characters"}`, http.StatusBadRequest)
		return
	}
	var user models.User
	if err := h.DB.Where("password_reset_token = ?", req.ResetToken).First(&user).Error; err != nil {
		http.Error(w, `{"error": "Invalid or expired reset token"}`, http.StatusBadRequest)
		return
	}
	if time.Now().After(user.TokenExpiresAt) {
		http.Error(w, `{"error": "Reset token has expired"}`, http.StatusBadRequest)
		return
	}
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		http.Error(w, `{"error": "Failed to hash new password"}`, http.StatusInternalServerError)
		return
	}
	user.Password = string(hashedPassword)
	user.PasswordResetToken = ""
	user.TokenExpiresAt = time.Time{}
	if err := h.DB.Save(&user).Error; err != nil {
		http.Error(w, `{"error": "Failed to save new password"}`, http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Password reset successful! You can now log in with your new password.",
	})
}

func (h *AuthHandler) RefreshToken(w http.ResponseWriter, r *http.Request) {
	var req struct {
		RefreshToken string `json:"refresh_token"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":"Invalid request"}`, http.StatusBadRequest)
		return
	}

	// Validate refresh token
	claims, err := h.jwtService.ValidateRefreshToken(req.RefreshToken)
	if err != nil {
		http.Error(w, `{"error":"Invalid or expired refresh token"}`, http.StatusUnauthorized)
		return
	}

	// Find user
	var user models.User
	if err := h.DB.First(&user, claims.UserID).Error; err != nil {
		http.Error(w, `{"error":"User not found"}`, http.StatusNotFound)
		return
	}

	// Verify refresh token matches stored token
	if user.RefreshToken != req.RefreshToken {
		http.Error(w, `{"error":"Invalid refresh token"}`, http.StatusUnauthorized)
		return
	}

	// Check if refresh token expired
	if time.Now().After(user.RefreshTokenExpiresAt) {
		http.Error(w, `{"error":"Refresh token expired. Please login again."}`, http.StatusUnauthorized)
		return
	}

	// Generate new access token
	accessToken, err := h.jwtService.GenerateAccessToken(&user)
	if err != nil {
		http.Error(w, `{"error":"Failed to generate access token"}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success":      true,
		"access_token": accessToken,
		"token_type":   "Bearer",
		"expires_in":   900, // 15 minutes
	})
}

// Logout invalidates refresh token
func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	var req struct {
		RefreshToken string `json:"refresh_token"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":"Invalid request"}`, http.StatusBadRequest)
		return
	}

	// Find user by refresh token and clear it
	h.DB.Model(&models.User{}).
		Where("refresh_token = ?", req.RefreshToken).
		Updates(map[string]interface{}{
			"refresh_token":            "",
			"refresh_token_expires_at": time.Time{},
		})

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Logged out successfully",
	})
}
