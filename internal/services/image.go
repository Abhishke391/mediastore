package services

import (
	"fmt"
	"path/filepath"
	"sync"

	"github.com/disintegration/imaging"
	
)

type ImageVariant struct {
	Name     string `json:"name"`      // "thumbnail", "medium", "large"
	Width    int    `json:"width"`
	Height   int    `json:"height"`
	Filename string `json:"filename"`  // Stored filename
	Path     string `json:"path"`
}

type ImageService struct {
	StoragePath string
}

func NewImageService(storagePath string) *ImageService {
	return &ImageService{
		StoragePath: storagePath,
	}
}

func (s *ImageService) ProcessImageVariants(originalPath, basefileName string) ([]ImageVariant, error) {

	img, err := imaging.Open(originalPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open the image: %w", err)
	}

	variants := []struct {
		name string
		width int
		height int
	}{
		{"thumbnail", 300, 300},
		{"medium", 800, 800},
		{"large", 1200, 1200},
	}

	resultChan := make(chan ImageVariant, len(variants))
	errorChan := make(chan error, len(variants))

	var wg sync.WaitGroup
	wg.Add(len(variants))

	for _, v := range variants {
		
		variantName := v.name
		variantWidth := v.width
		variantHeight := v.height

		go func() {
			defer wg.Done()

			ext := filepath.Ext(basefileName)
			nameWithoutExt := basefileName[:len(basefileName)-len(ext)]
			variantFilename := fmt.Sprintf("%s_%s%s", nameWithoutExt, variantName, ext)
			variantPath := filepath.Join(s.StoragePath, variantFilename)

			resizedImg := imaging.Fit(img, variantWidth, variantHeight, imaging.Lanczos)

			err := imaging.Save(resizedImg, variantPath)
			if err != nil {
				errorChan <- fmt.Errorf("failed to save %s variant: %w", variantName, err)
				return 
			}

			resultChan <- ImageVariant{
				Name: variantName,
				Width: variantWidth,
				Height: variantHeight,
				Filename: variantFilename,
				Path: variantPath,
			}

		}()
	}

	wg.Wait()
	close(resultChan)
	close(errorChan)

	if len(errorChan) > 0 {
		err := <- errorChan
		return nil, err
	}

	results := []ImageVariant{}
	for variant := range resultChan {
		results = append(results, variant)
	}
	
	return results, nil
} 

func (s *ImageService) IsImage(filename string) bool {
	ext := filepath.Ext(filename)
	imageExts := []string{".jpg", ".jpeg", ".png", ".gif", ".webp", ".bmp"}
	for _, imgExt := range imageExts {
		if ext == imgExt {
			return true
		}
	}
	return false
}