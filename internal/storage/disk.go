package storage

import (
	"fmt"
	"os"
	"path/filepath"
)

type DiskStorage struct {
	BasePath string
}

func NewDiskStorage(basePath string) *DiskStorage {
	os.MkdirAll(basePath, 0755)
	return &DiskStorage{
		BasePath: basePath,
	}
}

func (d *DiskStorage) Save(filename string, data []byte) (string, error) {
	fullPath := filepath.Join(d.BasePath, filename)

	err := os.WriteFile(fullPath, data, 0644) 
	if err != nil {
		return "", fmt.Errorf("failed to save file: %w", err)
	}
	return fullPath, nil
}

func (d *DiskStorage) Get(filename string) ([]byte, error) {
	fullPath := filepath.Join(d.BasePath, filename)

	data, err := os.ReadFile(fullPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read file: %w", err)
	}
	return data, nil
}

func (d *DiskStorage) Delete(filename string) error {
	fullPath := filepath.Join(d.BasePath, filename)
	err := os.Remove(fullPath)
	if err != nil {
		return fmt.Errorf("failed to delete file: %w", err)
	}
	return nil
}

func (d *DiskStorage) Exists(filename string) bool {
	path := filepath.Join(d.BasePath, filename)
	_, err := os.Stat(path)
	return !os.IsNotExist(err)
}

func (d *DiskStorage) GetBasePath() string {
	return d.BasePath
}