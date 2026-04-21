package middleware

import (
	"context"
	"net/http"
	"strings"

	"github.com/Abhishke391/mediastore/internal/models"
	"github.com/Abhishke391/mediastore/internal/services"
)

type contextKey string

const (
	UserContextKey contextKey = "user"
	AuthTypeKey    contextKey = "auth_type" // "jwt" or "api_key"
)

// AuthMiddleware handles both JWT and API Key authentication
func AuthMiddleware(authService *services.AuthService, jwtService *services.JWTService) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Try JWT first (from Authorization: Bearer header)
			authHeader := r.Header.Get("Authorization")
			if strings.HasPrefix(authHeader, "Bearer ") {
				token := strings.TrimPrefix(authHeader, "Bearer ")

				// Try to validate as JWT
				if claims, err := jwtService.ValidateAccessToken(token); err == nil {
					// JWT is valid - fetch user from database
					var user models.User
					if err := authService.GetDB().First(&user, claims.UserID).Error; err == nil {
						// Add user and auth type to context
						ctx := context.WithValue(r.Context(), UserContextKey, &user)
						ctx = context.WithValue(ctx, AuthTypeKey, "jwt")
						next.ServeHTTP(w, r.WithContext(ctx))
						return
					}
				}

				// JWT validation failed, try as API key
				user, err := authService.ValidateAPIKey(token)
				if err == nil {
					ctx := context.WithValue(r.Context(), UserContextKey, user)
					ctx = context.WithValue(ctx, AuthTypeKey, "api_key")
					next.ServeHTTP(w, r.WithContext(ctx))
					return
				}

				respondUnauthorized(w, "Invalid or expired token")
				return
			}

			// Try API Key from X-API-Key header
			apiKey := r.Header.Get("X-API-Key")
			if apiKey != "" {
				user, err := authService.ValidateAPIKey(apiKey)
				if err != nil {
					respondUnauthorized(w, "Invalid API key")
					return
				}

				ctx := context.WithValue(r.Context(), UserContextKey, user)
				ctx = context.WithValue(ctx, AuthTypeKey, "api_key")
				next.ServeHTTP(w, r.WithContext(ctx))
				return
			}

			// No valid authentication found
			respondUnauthorized(w, "Missing authentication credentials")
		})
	}
}

// GetUserFromContext retrieves user from request context
func GetUserFromContext(r *http.Request) *models.User {
	user, ok := r.Context().Value(UserContextKey).(*models.User)
	if !ok {
		return nil
	}
	return user
}

// GetAuthType returns the authentication type used (jwt or api_key)
func GetAuthType(r *http.Request) string {
	authType, ok := r.Context().Value(AuthTypeKey).(string)
	if !ok {
		return ""
	}
	return authType
}

func respondUnauthorized(w http.ResponseWriter, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusUnauthorized)
	w.Write([]byte(`{"success": false, "error": "` + message + `"}`))
}
