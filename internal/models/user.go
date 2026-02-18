package models

import "time"

type User struct {
	ID        uint `json:"id" gorm:"primaryKey"`
	Email     string `json:"email" gorm:"unique;not null"`
	Password  string `json:"-" gorm:"not null"`
	CreatedAt time.Time `json:"created_at"`
}

type APIKey struct {
	ID		uint `json:"id" gorm:"primaryKey"`
	UserID  uint `json:"user_id" gorm:"not null"`
	Key     string `json:"key" gorm:"unique;not null;index"`
	Name    string  `json:"name"`
	IsActive bool    `json:"is_active" gorm:"default:true"`
	LastUsedAt *time.Time `json:"last_used_at"`
	CreatedAt time.Time `json:"created_at"`
	User     User    `json:"user" gorm:"foreignKey:UserID"` 
}