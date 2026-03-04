package middleware

import (
	"fmt"
	"log"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/ulule/limiter/v3"
	"github.com/ulule/limiter/v3/drivers/store/memory"
)


var (
	generalLimiter *limiter.Limiter
	apiLimiter     *limiter.Limiter
)

func init() {
	
	generalRate := limiter.Rate{
		Period: 1 * time.Minute,
		Limit:  100,
	}
	generalStore := memory.NewStore()
	generalLimiter = limiter.New(generalStore, generalRate)
	
	log.Println("✓ General rate limiter initialized: 100 req/min")

	// Initialize API rate limiter: 20 requests per minute
	apiRate := limiter.Rate{
		Period: 1 * time.Minute,
		Limit:  20,
	}
	apiStore := memory.NewStore()
	apiLimiter = limiter.New(apiStore, apiRate)
	
	log.Println("✓ API rate limiter initialized: 20 req/min")
}


func getIP(r *http.Request) string {
	// Check X-Forwarded-For header first (for proxies)
	forwarded := r.Header.Get("X-Forwarded-For")
	if forwarded != "" {
		// Take the first IP if multiple
		ips := strings.Split(forwarded, ",")
		return strings.TrimSpace(ips[0])
	}
	
	// Check X-Real-IP header
	realIP := r.Header.Get("X-Real-IP")
	if realIP != "" {
		return realIP
	}
	
	// Extract IP from RemoteAddr (format: "IP:port" or "[IPv6]:port")
	ip, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		// If SplitHostPort fails, use RemoteAddr as-is
		return r.RemoteAddr
	}
	
	return ip
}

// RateLimitMiddleware creates a rate limiting middleware
// Default: 100 requests per minute per IP
func RateLimitMiddleware() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Get IP address (without port!)
			ip := getIP(r)
			
			// Peek first (don't increment)
			context, err := generalLimiter.Peek(r.Context(), ip)
			if err != nil {
				log.Printf("Rate limit peek error: %v", err)
				http.Error(w, "Rate limit error", http.StatusInternalServerError)
				return
			}
			
			// Check if limit would be exceeded
			if context.Reached {
				w.Header().Set("Content-Type", "application/json")
				w.Header().Set("X-RateLimit-Limit", fmt.Sprintf("%d", context.Limit))
				w.Header().Set("X-RateLimit-Remaining", "0")
				w.Header().Set("X-RateLimit-Reset", fmt.Sprintf("%d", context.Reset))
				w.WriteHeader(http.StatusTooManyRequests)
				w.Write([]byte(fmt.Sprintf(`{"error":"Rate limit exceeded","retry_after":"%d"}`, context.Reset)))
				return
			}

			// Now increment the counter
			context, err = generalLimiter.Get(r.Context(), ip)
			if err != nil {
				log.Printf("Rate limit get error: %v", err)
				http.Error(w, "Rate limit error", http.StatusInternalServerError)
				return
			}

			// Set rate limit headers
			w.Header().Set("X-RateLimit-Limit", fmt.Sprintf("%d", context.Limit))
			w.Header().Set("X-RateLimit-Remaining", fmt.Sprintf("%d", context.Remaining))
			w.Header().Set("X-RateLimit-Reset", fmt.Sprintf("%d", context.Reset))

			// Continue to next handler
			next.ServeHTTP(w, r)
		})
	}
}

// APIRateLimitMiddleware creates stricter rate limiting for API calls
// 20 requests per minute for uploads and heavy operations
func APIRateLimitMiddleware() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ip := getIP(r)
			
			// Peek first
			context, err := apiLimiter.Peek(r.Context(), ip)
			if err != nil {
				http.Error(w, "Rate limit error", http.StatusInternalServerError)
				return
			}
			

			if context.Reached {
				w.Header().Set("Content-Type", "application/json")
				w.Header().Set("X-RateLimit-Limit", fmt.Sprintf("%d", context.Limit))
				w.Header().Set("X-RateLimit-Remaining", "0")
				w.Header().Set("X-RateLimit-Reset", fmt.Sprintf("%d", context.Reset))
				w.WriteHeader(http.StatusTooManyRequests)
				w.Write([]byte(`{"error":"Rate limit exceeded. Please wait before uploading again."}`))
				return
			}

			// Increment counter
			context, err = apiLimiter.Get(r.Context(), ip)
			if err != nil {
				http.Error(w, "Rate limit error", http.StatusInternalServerError)
				return
			}

			w.Header().Set("X-RateLimit-Limit", fmt.Sprintf("%d", context.Limit))
			w.Header().Set("X-RateLimit-Remaining", fmt.Sprintf("%d", context.Remaining))
			w.Header().Set("X-RateLimit-Reset", fmt.Sprintf("%d", context.Reset))

			next.ServeHTTP(w, r)
		})
	}
}