package services

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"

	"github.com/Abhishke391/mediastore/internal/models"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type AuthService struct {
	DB *gorm.DB
}

func NewAuthService(db *gorm.DB) *AuthService {
	return &AuthService{DB: db}
}

func (s *AuthService) RegisterUser(email, password string) (*models.User, *models.APIKey, error) {

	var existingUser models.User
	result := s.DB.Where("email = ?", email).First(&existingUser)
	if result.Error == nil {
		return nil, nil, fmt.Errorf("Email already registered")
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)

	if err != nil {
		return nil, nil, fmt.Errorf("Failed to hash password: %w", err)
	}

	user := models.User{
		Email:    email,
		Password: string(hashedPassword),
	}

	if err := s.DB.Create(&user).Error; err != nil {
		return nil, nil, fmt.Errorf("failed to create user: %w", err)
	}

	apikey, err := s.GenerateAPIKey(user.ID, "Default")
	if err != nil {
		return nil, nil, fmt.Errorf("Failed to generate API key: %w", err)
	}

	return &user, apikey, nil

}

func (s *AuthService) GenerateAPIKey(userID uint, name string) (*models.APIKey, error) {

	keyBytes := make([]byte, 16)
	if _, err := rand.Read(keyBytes); err != nil {
		return nil, fmt.Errorf("Failed to generate random key: %w", err)
	}

	key := "sk_live_" + hex.EncodeToString(keyBytes)

	apiKey := models.APIKey{
		UserID:   userID,
		Key:      key,
		Name:     name,
		IsActive: true,
	}

	if err := s.DB.Create(&apiKey).Error; err != nil {
		return nil, fmt.Errorf("Failed to create API key: %w", err)
	}

	return &apiKey, nil

}

func (s *AuthService) ValidateAPIKey(key string) (*models.User, error) {
	var apiKey models.APIKey

	result := s.DB.Preload("User").Where("Key = ? AND is_active = ?", key, true).First(&apiKey)

	if result.Error != nil {
		return nil, fmt.Errorf("Invalid API key")
	}

	now := &apiKey.LastUsedAt
	s.DB.Model(&apiKey).Update("last_used_at", now)

	return &apiKey.User, nil
}

func (s *AuthService) Login(email, password string) (*models.User, error) {
	var user models.User

	result := s.DB.Where("email = ?", email).First(&user)
	if result.Error != nil {
		return nil, fmt.Errorf("Invalid credentials")
	}

	err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password))
	if err != nil {
		return nil, fmt.Errorf("Invalid credentials")
	}
	return &user, nil
}

func (a *AuthService) GetDB() *gorm.DB {
	return a.DB
}
