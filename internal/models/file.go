package models

import "time"

type File struct {
	ID		string      `json:"id"`
	OriginalName	string	`json:"original_name"`
	Size		int64       `json:"size"`
	StoragePath	string	`json:"storage_path"`
	FileType	string	`json:"file_type"`
	UploadedAt	time.Time   `json:"uploaded_at"`
	UserID		string      `json:"user_id"`
}

func (f File) SizeInMB() float64 {
	return float64(f.Size) / (1024 * 1024)
}