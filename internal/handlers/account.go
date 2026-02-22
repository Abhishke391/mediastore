package handlers

import (
	"net/http"

	"github.com/Abhishke391/mediastore/internal/middleware"
)

type AccountHandler struct {}

func NewAccountHandler() *AccountHandler {
	return &AccountHandler{}
}

func (h *AccountHandler) GetAccount(w http.ResponseWriter, r *http.Request) {

	user := middleware.GetUserFromContext(r)
	if user == nil {
		respondError(w, "Authentication error", http.StatusUnauthorized)
		return
	}

	respondJSON(w, map[string]interface{}{
		"success": true,
		"account": map[string]interface{}{
			"id":  user.ID,
			"email": user.Email,
			"storage_used_mb": user.StorageUsedMB(),
			"storage_limit_mb": user.StorageLimitMB(),
			"storage_percentage": user.StorageUsagePercent(),
			"created_at": user.CreatedAt,
		},
	})

}