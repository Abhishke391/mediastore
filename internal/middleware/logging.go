package middleware

import (
	"log"
	"net/http"
	"time"

	"github.com/Abhishke391/mediastore/internal/models"
	"github.com/Abhishke391/mediastore/internal/services"
)

// responseWriter wraps http.ResponseWriter to capture status code
type responseWriter struct {
	http.ResponseWriter
	status int
	size   int
}

func (rw *responseWriter) WriteHeader(status int) {
	rw.status = status
	rw.ResponseWriter.WriteHeader(status)
}

func (rw *responseWriter) Write(b []byte) (int, error) {
	size, err := rw.ResponseWriter.Write(b)
	rw.size += size
	return size, err
}

// LoggingMiddleware logs all HTTP requests
func LoggingMiddleware(loggerService *services.LoggerService) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()

			// Wrap response writer
			wrapped := &responseWriter{
				ResponseWriter: w,
				status:         200,
			}

			// Get user from context (if authenticated)
			user := GetUserFromContext(r)

			// Process request
			next.ServeHTTP(wrapped, r)

			// Calculate duration
			duration := time.Since(start)

			// Console log (for development)
			log.Printf(
				"%s %s %d %s %s",
				r.Method,
				r.RequestURI,
				wrapped.status,
				duration,
				r.RemoteAddr,
			)

			// Create log entry
			logEntry := &models.LogEntry{
				Method:     r.Method,
				RequestURI: r.RequestURI,
				Status:     wrapped.status,
				Duration:   duration.Microseconds(), // Store as microseconds
				RemoteAddr: r.RemoteAddr,
				UserAgent:  r.UserAgent(),
				Timestamp:  time.Now(),
			}

			// Add user ID if authenticated
			if user != nil {
				logEntry.UserID = &user.ID
			}

			// Send to async logger (non-blocking)
			loggerService.Log(logEntry)
		})
	}
}