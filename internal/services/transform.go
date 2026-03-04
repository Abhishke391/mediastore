package services

import (
	"fmt"
	"image"
	"image/jpeg"
	"image/png"
	"log"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/disintegration/imaging"
)

type TransformParams struct {
	Width      int
	Height     int
	Fit        string  
	Quality    int     
	Blur       float64 
	Grayscale  bool
	Brightness float64 
	Contrast   float64 
}

type TransformService struct {
	cacheDir string
}

func NewTransformService(cacheDir string) *TransformService {

	if err := os.MkdirAll(cacheDir, 0755); err != nil {
		log.Printf("Failed to create cache directory: %v", err)
	}

	log.Println("✓ Image transform service initialized")
	return &TransformService{cacheDir: cacheDir}

}

func (s *TransformService) Transform(sourcePath string, params TransformParams) (string, error) {

	cacheKey := s.generateCacheKey(sourcePath, params)
	cachedPath := filepath.Join(s.cacheDir, cacheKey)

	if _, err := os.Stat(cachedPath); err == nil {
		log.Printf("✓ Serving cached transformed image: %s", cacheKey)
		return cachedPath, nil
	}

	src, err := imaging.Open(sourcePath)
	if err != nil {
		return "", fmt.Errorf("failed to open image: %w", err)
	}

	img := s.applyTransformations(src, params)

	if err := s.saveImage(img, cachedPath, params.Quality); err != nil {
		return "", fmt.Errorf("failed to save transformed image: %w", err)
	}

	log.Printf("✓ Created transformed image: %s", cacheKey)
	return cachedPath, nil

}

func (s *TransformService) applyTransformations(src image.Image, params TransformParams) image.Image {

	img := src

	if params.Width > 0 || params.Height > 0 {
		img = s.resize(img, params)
	}

	if params.Grayscale {
		img = imaging.Grayscale(img)
	}

	// Apply grayscale
	if params.Grayscale {
		img = imaging.Grayscale(img)
	}

	// Apply blur
	if params.Blur > 0 {
		img = imaging.Blur(img, params.Blur)
	}

	// Apply brightness
	if params.Brightness != 0 {
		img = imaging.AdjustBrightness(img, params.Brightness)
	}

	// Apply contrast
	if params.Contrast != 0 {
		img = imaging.AdjustContrast(img, params.Contrast)
	}

	return img

}

func (s *TransformService) resize(img image.Image, params TransformParams) image.Image {
	width := params.Width
	height := params.Height

	// Get original dimensions
	bounds := img.Bounds()
	origWidth := bounds.Dx()
	origHeight := bounds.Dy()

	// If only width specified, calculate height maintaining aspect ratio
	if width > 0 && height == 0 {
		height = int(float64(width) * float64(origHeight) / float64(origWidth))
	}

	// If only height specified, calculate width maintaining aspect ratio
	if height > 0 && width == 0 {
		width = int(float64(height) * float64(origWidth) / float64(origHeight))
	}

	// Apply fit mode
	switch params.Fit {
	case "cover":
		// Crop to fill exact dimensions
		return imaging.Fill(img, width, height, imaging.Center, imaging.Lanczos)
	case "contain":
		// Fit within dimensions, may have letterboxing
		return imaging.Fit(img, width, height, imaging.Lanczos)
	default:
		// Default: resize to exact dimensions (may distort)
		return imaging.Resize(img, width, height, imaging.Lanczos)
	}
}

func (s *TransformService) saveImage(img image.Image, path string, quality int) error {
	// Create directory if needed
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	// Create file
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()

	// Determine format from extension
	ext := strings.ToLower(filepath.Ext(path))

	switch ext {
	case ".jpg", ".jpeg":
		// Default quality to 85 if not specified
		if quality == 0 {
			quality = 85
		}
		return jpeg.Encode(file, img, &jpeg.Options{Quality: quality})
	case ".png":
		return png.Encode(file, img)
	default:
		// Default to JPEG
		if quality == 0 {
			quality = 85
		}
		return jpeg.Encode(file, img, &jpeg.Options{Quality: quality})
	}
}

func (s *TransformService) generateCacheKey(sourcePath string, params TransformParams) string {
	// Get original filename without extension
	base := filepath.Base(sourcePath)
	ext := filepath.Ext(base)
	name := strings.TrimSuffix(base, ext)

	// Build transformation suffix
	var parts []string

	if params.Width > 0 {
		parts = append(parts, fmt.Sprintf("w%d", params.Width))
	}
	if params.Height > 0 {
		parts = append(parts, fmt.Sprintf("h%d", params.Height))
	}
	if params.Fit != "" {
		parts = append(parts, fmt.Sprintf("fit_%s", params.Fit))
	}
	if params.Quality > 0 {
		parts = append(parts, fmt.Sprintf("q%d", params.Quality))
	}
	if params.Blur > 0 {
		parts = append(parts, fmt.Sprintf("blur%.1f", params.Blur))
	}
	if params.Grayscale {
		parts = append(parts, "gray")
	}
	if params.Brightness != 0 {
		parts = append(parts, fmt.Sprintf("br%.0f", params.Brightness))
	}
	if params.Contrast != 0 {
		parts = append(parts, fmt.Sprintf("ct%.0f", params.Contrast))
	}

	// Combine into cache key
	if len(parts) == 0 {
		return base // No transformations, return original
	}

	suffix := strings.Join(parts, "_")
	return fmt.Sprintf("%s_%s%s", name, suffix, ext)
}

// ParseTransformParams parses query parameters into TransformParams
func ParseTransformParams(queryParams map[string][]string) TransformParams {
	params := TransformParams{}

	// Width
	if w := getQueryParam(queryParams, "w", "width"); w != "" {
		if val, err := strconv.Atoi(w); err == nil && val > 0 && val <= 4000 {
			params.Width = val
		}
	}

	// Height
	if h := getQueryParam(queryParams, "h", "height"); h != "" {
		if val, err := strconv.Atoi(h); err == nil && val > 0 && val <= 4000 {
			params.Height = val
		}
	}

	// Fit mode
	if fit := getQueryParam(queryParams, "fit"); fit != "" {
		if fit == "cover" || fit == "contain" || fit == "fill" {
			params.Fit = fit
		}
	}

	// Quality
	if q := getQueryParam(queryParams, "q", "quality"); q != "" {
		if val, err := strconv.Atoi(q); err == nil && val > 0 && val <= 100 {
			params.Quality = val
		}
	}

	// Blur
	if blur := getQueryParam(queryParams, "blur"); blur != "" {
		if val, err := strconv.ParseFloat(blur, 64); err == nil && val > 0 && val <= 20 {
			params.Blur = val
		}
	}

	// Grayscale
	if gray := getQueryParam(queryParams, "grayscale", "gray", "greyscale"); gray != "" {
		params.Grayscale = gray == "true" || gray == "1"
	}

	// Brightness
	if br := getQueryParam(queryParams, "brightness", "br"); br != "" {
		if val, err := strconv.ParseFloat(br, 64); err == nil && val >= -100 && val <= 100 {
			params.Brightness = val
		}
	}

	// Contrast
	if ct := getQueryParam(queryParams, "contrast", "ct"); ct != "" {
		if val, err := strconv.ParseFloat(ct, 64); err == nil && val >= -100 && val <= 100 {
			params.Contrast = val
		}
	}

	return params
}

// getQueryParam gets a query parameter by multiple possible keys
func getQueryParam(params map[string][]string, keys ...string) string {
	for _, key := range keys {
		if vals, ok := params[key]; ok && len(vals) > 0 {
			return vals[0]
		}
	}
	return ""
}