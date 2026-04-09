package storage

import (
	"fmt"

	"github.com/appwrite/sdk-for-go/appwrite"
	"github.com/appwrite/sdk-for-go/client"
	"github.com/appwrite/sdk-for-go/storage"
)

type AppwriteStorage struct {
	client   *client.Client
	storage  *storage.Storage
	bucketID string
	endpoint string
}

func NewAppwriteStorage(endpoint, projectID, apiKey, bucketID string) *AppwriteStorage {
	cl := appwrite.NewClient(
		appwrite.WithEndpoint(endpoint),
		appwrite.WithProject(projectID),
		appwrite.WithKey(apiKey),
	)

	return &AppwriteStorage{
		client:   &cl,
		storage:  storage.New(&cl),
		bucketID: bucketID,
		endpoint: endpoint,
	}
}

func (a *AppwriteStorage) Save(filename string, data []byte) error {
	// Create temp file
	tempFile, err := os.CreateTemp("", "upload-*")
	if err != nil {
		return fmt.Errorf("failed to create temp file: %w", err)
	}
	defer os.Remove(tempFile.Name())
	defer tempFile.Close()

	// Write data to temp file
	if _, err := tempFile.Write(data); err != nil {
		return fmt.Errorf("failed to write to temp file: %w", err)
	}

	// Reset file pointer
	if _, err := tempFile.Seek(0, 0); err != nil {
		return err
	}

	// Upload to Appwrite
	_, err = a.storage.CreateFile(
		a.bucketID,
		appwrite.ID.Unique(), // Generate unique ID
		tempFile,
		storage.WithCreateFilePermissions([]string{"read(\"any\")"}), // Public read
	)

	if err != nil {
		return fmt.Errorf("failed to upload to Appwrite: %w", err)
	}

	return nil
}

func (a *AppwriteStorage) Delete(filename string) error {
	// Extract file ID from filename (you'll need to store this mapping)
	// For now, return not implemented
	return fmt.Errorf("delete not implemented - need file ID mapping")
}

func (a *AppwriteStorage) GetBasePath() string {
	return fmt.Sprintf("%s/storage/buckets/%s/files", a.endpoint, a.bucketID)
}

// GetFileURL returns the public URL for a file
func (a *AppwriteStorage) GetFileURL(fileID string) string {
	return fmt.Sprintf("%s/storage/buckets/%s/files/%s/view", a.endpoint, a.bucketID, fileID)
}
