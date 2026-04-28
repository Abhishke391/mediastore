package storage

import (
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
	path := filepath.Join(d.BasePath, filename)
	err := os.WriteFile(path, data, 0644)
	if err != nil {
		return "", err
	}
	// For disk storage, filename IS the ID
	return filename, nil
}

func (d *DiskStorage) Delete(filename string) error {
	path := filepath.Join(d.BasePath, filename)
	return os.Remove(path)
}

func (d *DiskStorage) Exists(filename string) bool {
	path := filepath.Join(d.BasePath, filename)
	_, err := os.Stat(path)
	return !os.IsNotExist(err)
}

func (d *DiskStorage) GetBasePath() string {
	return d.BasePath
}
