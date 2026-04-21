package handlers

import (
	"net/http"
	"strconv"

	"github.com/Abhishke391/mediastore/internal/models"
	"gorm.io/gorm"
)

type LogsHandler struct {
	DB *gorm.DB
}

func NewLogsHandler(db *gorm.DB) *LogsHandler {
	return &LogsHandler{DB: db}
}

// GetLogs returns recent logs with pagination
func (h *LogsHandler) GetLogs(w http.ResponseWriter, r *http.Request) {
	// Get pagination params
	page := 1
	limit := 50

	if p := r.URL.Query().Get("page"); p != "" {
		if val, err := strconv.Atoi(p); err == nil && val > 0 {
			page = val
		}
	}

	if l := r.URL.Query().Get("limit"); l != "" {
		if val, err := strconv.Atoi(l); err == nil && val > 0 && val <= 100 {
			limit = val
		}
	}

	offset := (page - 1) * limit

	// Query logs
	var logs []models.LogEntry
	var total int64

	query := h.DB.Model(&models.LogEntry{})

	// Count total
	query.Count(&total)

	// Get paginated results
	if err := query.
		Order("timestamp DESC").
		Limit(limit).
		Offset(offset).
		Find(&logs).Error; err != nil {
		respondError(w, "Failed to fetch logs", http.StatusInternalServerError)
		return
	}

	respondJSON(w, map[string]interface{}{
		"success": true,
		"logs":    logs,
		"pagination": map[string]interface{}{
			"page":        page,
			"limit":       limit,
			"total":       total,
			"total_pages": (total + int64(limit) - 1) / int64(limit),
		},
	})
}
