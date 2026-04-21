package models

import "time"

type User struct {
	ID                     uint      `json:"id" gorm:"primaryKey"`
	Email                  string    `json:"email" gorm:"unique;not null;index"`
	Password               string    `json:"-" gorm:"not null"`
	Name                   string    `json:"name"`
	Role                   string    `json:"role" gorm:"default:'user';index"`
	IsActive               bool      `json:"is_active" gorm:"default:false"`
	EmailVerified          bool      `json:"email_verified" gorm:"default:false"`
	EmailVerificationToken string    `json:"-" gorm:"index"`
	PasswordResetToken     string    `json:"-" gorm:"index"`
	TokenExpiresAt         time.Time `json:"-"`
	RefreshToken           string    `json:"-" gorm:"index"`
	RefreshTokenExpiresAt  time.Time `json:"-"`
	StorageUsed            int64     `json:"storage_used" gorm:"default:0"`
	StorageLimit           int64     `json:"storage_limit" gorm:"default:1073741824"`
	CreatedAt              time.Time `json:"created_at"`
	UpdatedAt              time.Time `json:"updated_at"`
}

func (u User) StorageUsedMB() float64 {
	return float64(u.StorageUsed) / (1024 * 1024)
}

func (u User) StorageLimitMB() float64 {
	return float64(u.StorageLimit) / (1024 * 1024)
}

func (u User) StorageUsagePercent() float64 {
	if u.StorageLimit == 0 {
		return 0
	}
	return (float64(u.StorageUsed) / float64(u.StorageLimit)) * 100
}

func (u User) HasStorageSpace(fileSize int64) bool {
	return u.StorageUsed+fileSize <= u.StorageLimit
}

func (u User) IsAdmin() bool {
	return u.Role == "admin"
}

type APIKey struct {
	ID         uint       `json:"id" gorm:"primaryKey"`
	UserID     uint       `json:"user_id" gorm:"not null;index"`
	Key        string     `json:"key" gorm:"unique;not null;index"`
	Name       string     `json:"name"`
	IsActive   bool       `json:"is_active" gorm:"default:true"`
	LastUsedAt *time.Time `json:"last_used_at"`
	CreatedAt  time.Time  `json:"created_at"`
	User       User       `json:"user" gorm:"foreignKey:UserID"`
}

type LogEntry struct {
	ID         uint      `json:"id" gorm:"primaryKey"`
	UserID     *uint     `json:"user_id" gorm:"index"`
	Method     string    `json:"method"`
	RequestURI string    `json:"request_uri"`
	Status     int       `json:"status"`
	Duration   int64     `json:"duration"` // microseconds
	RemoteAddr string    `json:"remote_addr"`
	UserAgent  string    `json:"user_agent"`
	Timestamp  time.Time `json:"timestamp" gorm:"index"`
}

func (l LogEntry) DurationMS() float64 {
	return float64(l.Duration) / 1000000
}
