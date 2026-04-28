package models

import "time"

type File struct {
	ID             uint      `json:"id" gorm:"primaryKey"`
	UserID         uint      `json:"user_id" gorm:"not null;index"`
	OriginalName   string    `json:"original_name" gorm:"not null"`
	StoredFilename string    `json:"stored_filename" gorm:"unique;not null"`
	StoragePath    string    `json:"storage_path" gorm:"not null"`
	FileType       string    `json:"file_type"`
	Size           int64     `json:"size"`
	UploadedAt     time.Time `json:"uploaded_at"`
	AppwriteFileID string    `json:"appwrite_file_id" gorm:"index"`
	User           User      `json:"user" gorm:"foreignKey:UserID"`
	Filename       string    `json:"filename"`
}

func (f File) SizeInMB() float64 {
	return float64(f.Size) / (1024 * 1024)
}

func (f File) PublicURL(baseURL string) string {
	return baseURL + "/files/" + f.StoredFilename
}
