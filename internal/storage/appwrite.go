package storage

import (
	"fmt"
	"log"
	"os"

	"github.com/appwrite/sdk-for-go/appwrite"
	"github.com/appwrite/sdk-for-go/client"
	"github.com/appwrite/sdk-for-go/file"
	"github.com/appwrite/sdk-for-go/id"
	"github.com/appwrite/sdk-for-go/storage"
)

type AppwriteStorage struct {
	client   client.Client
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
		client:   cl,
		storage:  storage.New(cl),
		bucketID: bucketID,
		endpoint: endpoint,
	}
}

// Save now returns the Appwrite file ID (so you can store it in DB)
func (a *AppwriteStorage) Save(filename string, data []byte) (string, error) {
	tempFile, err := os.CreateTemp("", "upload-*")
	if err != nil {
		return "", fmt.Errorf("failed to create temp file: %w", err)
	}
	defer os.Remove(tempFile.Name())
	defer tempFile.Close()

	if _, err := tempFile.Write(data); err != nil {
		return "", fmt.Errorf("failed to write to temp file: %w", err)
	}

	inputFile := file.NewInputFile(tempFile.Name(), filename)

	// Use functional option (this works with your current SDK version)
	setParams := func(o *storage.CreateFileOptions) {
		o.Permissions = []string{`read("any")`}
	}

	uploadedFile, err := a.storage.CreateFile(
		a.bucketID,
		id.Unique(),
		inputFile,
		setParams,
	)
	if err != nil {
		return "", fmt.Errorf("failed to upload to Appwrite: %w", err)
	}

	return uploadedFile.Id, nil
}

// NEW: Required by Storage interface
func (a *AppwriteStorage) Get(filename string) ([]byte, error) {
	// filename = Appwrite file ID
	fileBytes, err := a.storage.GetFileDownload(a.bucketID, filename)
	if err != nil {
		return nil, fmt.Errorf("failed to download file from Appwrite: %w", err)
	}
	return *fileBytes, nil
}

// NEW: Required by Storage interface
func (a *AppwriteStorage) Exists(filename string) bool {
	// filename = Appwrite file ID
	_, err := a.storage.GetFile(a.bucketID, filename)
	return err == nil
}

func (a *AppwriteStorage) Delete(filename string) error {
	// filename = Appwrite file ID
	_, err := a.storage.DeleteFile(a.bucketID, filename)
	if err != nil {
		return fmt.Errorf("failed to delete file from Appwrite: %w", err)
	}
	return nil
}

func (a *AppwriteStorage) GetBasePath() string {
	return fmt.Sprintf("%s/storage/buckets/%s/files", a.endpoint, a.bucketID)
}

func (a *AppwriteStorage) GetFileURL(fileID string) string {
	return fmt.Sprintf("%s/storage/buckets/%s/files/%s/view", a.endpoint, a.bucketID, fileID)
}

func (a *AppwriteStorage) TestConnection() error {
	log.Println("Testing Appwrite connection...")
	_, err := a.storage.GetBucket(a.bucketID)
	if err != nil {
		return fmt.Errorf("failed to connect to Appwrite: %w", err)
	}
	log.Printf("✅ Appwrite bucket '%s' connected successfully!", a.bucketID)
	return nil
}
