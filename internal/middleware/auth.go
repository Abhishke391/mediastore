package middleware

import (
	"context"
	"net/http"
	"strings"

	"github.com/Abhishke391/mediastore/internal/models"
	"github.com/Abhishke391/mediastore/internal/services"
)

type contextKey string

const UserContextKey contextKey = "user"

func AuthMiddleware(authService *services.AuthService) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			apiKey := r.Header.Get("X-API-Key")

			if apiKey == "" {
				auth := r.Header.Get("Authorization")
				if strings.HasPrefix(auth, "Bearer ") {
					apiKey = strings.TrimPrefix(auth, "Bearer ")
				}
			}
			
			if apiKey == "" {
				respondUnauthorized(w, "Invalid API key")
				return 
			}

			user, err := authService.ValidateAPIKey(apiKey)

			if err != nil {
				respondUnauthorized(w, "Invalid API key")
				return
			}

			ctx := context.WithValue(r.Context(), UserContextKey, user)

			next.ServeHTTP(w, r.WithContext(ctx))

		})
	}
}

func GetUserFromContext(r *http.Request) *models.User {
	user, ok := r.Context().Value(UserContextKey).(*models.User)
	if !ok {
		return nil
	}
	return user
}


func respondUnauthorized(w http.ResponseWriter, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusUnauthorized)
	w.Write([]byte(`{"success": false, "error": "` + message + `"}`))
}