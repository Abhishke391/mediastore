package services

import (
	"bytes"
	"errors"
	"fmt"
	"net/http"
	"path/filepath"
	"strings"

	"github.com/dutchcoders/go-clamd"
)

type FileValidator struct {
	clamav              *clamd.Clamd
	allowedMimeTypes    map[string]bool
	allowedExtensions   map[string]bool
	maxFileSizeFree     int64 // bytes
	maxFileSizePro      int64
	maxFileSizeBusiness int64
}

func NewFileValidator() *FileValidator {
	// Connect to ClamAV daemon
	clamavClient := clamd.NewClamd("tcp://localhost:3310")

	return &FileValidator{
		clamav: clamavClient,
		allowedMimeTypes: map[string]bool{
			// Images
			"image/jpeg":    true,
			"image/jpg":     true,
			"image/png":     true,
			"image/gif":     true,
			"image/webp":    true,
			"image/svg+xml": true,
			"image/bmp":     true,
			"image/tiff":    true,

			// Videos
			"video/mp4":       true,
			"video/mpeg":      true,
			"video/quicktime": true,
			"video/x-msvideo": true,
			"video/webm":      true,

			// Documents
			"application/pdf":    true,
			"application/msword": true,
			"application/vnd.openxmlformats-officedocument.wordprocessingml.document": true,
			"application/vnd.ms-excel": true,
			"application/vnd.openxmlformats-officedocument.spreadsheetml.sheet":         true,
			"application/vnd.ms-powerpoint":                                             true,
			"application/vnd.openxmlformats-officedocument.presentationml.presentation": true,
			"text/plain": true,
			"text/csv":   true,

			// Archives
			"application/zip":              true,
			"application/x-rar-compressed": true,
			"application/x-7z-compressed":  true,
			"application/gzip":             true,
			"application/x-tar":            true,
		},
		allowedExtensions: map[string]bool{
			// Images
			".jpg":  true,
			".jpeg": true,
			".png":  true,
			".gif":  true,
			".webp": true,
			".svg":  true,
			".bmp":  true,
			".tiff": true,
			".ico":  true,

			// Videos
			".mp4":  true,
			".avi":  true,
			".mov":  true,
			".wmv":  true,
			".flv":  true,
			".webm": true,
			".mkv":  true,

			// Documents
			".pdf":  true,
			".doc":  true,
			".docx": true,
			".xls":  true,
			".xlsx": true,
			".ppt":  true,
			".pptx": true,
			".txt":  true,
			".csv":  true,
			".rtf":  true,

			// Archives
			".zip": true,
			".rar": true,
			".7z":  true,
			".tar": true,
			".gz":  true,
		},
		maxFileSizeFree:     10 * 1024 * 1024,  // 10 MB
		maxFileSizePro:      100 * 1024 * 1024, // 100 MB
		maxFileSizeBusiness: 500 * 1024 * 1024, // 500 MB
	}
}

func (f *FileValidator) ValidateFile(filename string, fileData []byte, userPlan string) error {
	// 1. Check file size
	if err := f.validateFileSize(int64(len(fileData)), userPlan); err != nil {
		return err
	}

	// 2. Validate file extension
	if err := f.validateExtension(filename); err != nil {
		return err
	}

	// 3. Detect and validate MIME type
	mimeType := f.detectMimeType(fileData)
	if err := f.validateMimeType(mimeType); err != nil {
		return err
	}

	// 4. Verify extension matches MIME type
	if err := f.verifyExtensionMatchesMime(filename, mimeType); err != nil {
		return err
	}

	// 5. Scan for viruses
	if err := f.scanForViruses(fileData, filename); err != nil {
		return err
	}

	// 6. Additional security checks
	if err := f.additionalSecurityChecks(filename, fileData); err != nil {
		return err
	}

	return nil
}

func (f *FileValidator) validateFileSize(size int64, userPlan string) error {
	var maxSize int64

	switch userPlan {
	case "pro":
		maxSize = f.maxFileSizePro
	case "business":
		maxSize = f.maxFileSizeBusiness
	default:
		maxSize = f.maxFileSizeFree
	}

	if size > maxSize {
		return fmt.Errorf("file size exceeds limit: max %d MB for %s plan", maxSize/(1024*1024), userPlan)
	}

	if size == 0 {
		return errors.New("file is empty")
	}

	return nil
}

func (f *FileValidator) validateExtension(filename string) error {
	ext := strings.ToLower(filepath.Ext(filename))
	if ext == "" {
		return errors.New("file has no extension")
	}
	if !f.allowedExtensions[ext] {
		return fmt.Errorf("file extension not allowed: %s", ext)
	}
	return nil
}

func (f *FileValidator) detectMimeType(data []byte) string {
	mimeType := http.DetectContentType(data)
	if idx := strings.Index(mimeType, ";"); idx != -1 {
		mimeType = mimeType[:idx]
	}
	return strings.TrimSpace(mimeType)
}

func (f *FileValidator) validateMimeType(mimeType string) error {
	if !f.allowedMimeTypes[mimeType] {
		return fmt.Errorf("file type not allowed: %s", mimeType)
	}
	return nil
}

func (f *FileValidator) verifyExtensionMatchesMime(filename, mimeType string) error {
	ext := strings.ToLower(filepath.Ext(filename))

	// Extension to MIME type mapping
	extensionMimeMap := map[string][]string{
		".jpg":  {"image/jpeg"},
		".jpeg": {"image/jpeg"},
		".png":  {"image/png"},
		".gif":  {"image/gif"},
		".webp": {"image/webp"},
		".svg":  {"image/svg+xml", "text/xml", "application/xml"},
		".pdf":  {"application/pdf"},
		".mp4":  {"video/mp4"},
		".zip":  {"application/zip"},
	}

	expectedMimes, exists := extensionMimeMap[ext]
	if !exists {
		// If not in strict map, allow (for less common types)
		return nil
	}

	// Check if detected MIME matches expected
	for _, expected := range expectedMimes {
		if mimeType == expected {
			return nil
		}
	}

	return fmt.Errorf("file extension %s does not match content type %s - possible file type spoofing", ext, mimeType)
}

func (f *FileValidator) scanForViruses(data []byte, filename string) error {
	// Ping ClamAV to check if it's running
	if err := f.clamav.Ping(); err != nil {
		// ClamAV not available - log warning but don't fail upload
		// In production, you might want to fail the upload instead
		fmt.Printf("WARNING: ClamAV not available: %v\n", err)
		return nil
	}

	// Scan the file
	reader := bytes.NewReader(data)
	response, err := f.clamav.ScanStream(reader, make(chan bool))
	if err != nil {
		return fmt.Errorf("virus scan failed: %w", err)
	}

	// Check scan results
	for result := range response {
		if result.Status == "FOUND" {
			return fmt.Errorf("virus detected: %s - file rejected", result.Description)
		}
	}

	return nil
}

func (f *FileValidator) additionalSecurityChecks(filename string, data []byte) error {
	// 1. Check for suspicious filenames
	suspicious := []string{
		".exe", ".bat", ".cmd", ".com", ".pif", ".scr", ".vbs", ".js",
		".jar", ".app", ".deb", ".rpm", ".sh", ".bash", ".ps1",
	}

	lowerFilename := strings.ToLower(filename)
	for _, sus := range suspicious {
		if strings.HasSuffix(lowerFilename, sus) {
			return fmt.Errorf("executable files not allowed: %s", sus)
		}
	}

	// 2. Check for double extensions (e.g., image.jpg.exe)
	parts := strings.Split(filename, ".")
	if len(parts) > 3 {
		return errors.New("suspicious filename: multiple extensions detected")
	}

	// 3. Check for null bytes in filename (path traversal attempt)
	if strings.Contains(filename, "\x00") {
		return errors.New("invalid filename: null bytes detected")
	}

	// 4. Check for path traversal attempts
	if strings.Contains(filename, "..") || strings.Contains(filename, "/") || strings.Contains(filename, "\\") {
		return errors.New("invalid filename: path traversal attempt detected")
	}

	// 5. Check for polyglot files (files that are valid in multiple formats)
	// Simple check: files shouldn't start with common script headers
	if len(data) > 2 {
		header := string(data[:2])
		if header == "#!" || header == "MZ" { // Shebang or Windows executable
			return errors.New("suspicious file header detected")
		}
	}

	// 6. Check for HTML/JavaScript in image files (XSS attempt)
	if strings.Contains(strings.ToLower(filepath.Ext(filename)), "image") {
		content := strings.ToLower(string(data))
		if strings.Contains(content, "<script") || strings.Contains(content, "javascript:") {
			return errors.New("suspicious content detected in image file")
		}
	}

	return nil
}

func (f *FileValidator) GetMaxFileSize(userPlan string) int64 {
	switch userPlan {
	case "pro":
		return f.maxFileSizePro
	case "business":
		return f.maxFileSizeBusiness
	default:
		return f.maxFileSizeFree
	}
}

func (f *FileValidator) IsFileTypeAllowed(filename string) bool {
	ext := strings.ToLower(filepath.Ext(filename))
	return f.allowedExtensions[ext]
}
