package handlers

import (
	"context"
	"database/sql"
	"net/http"
	"time"

	"github.com/vendorsaathi/vendorsaathi/backend/internal/httpx/response"
)

type HealthHandler struct{ DB *sql.DB }

func (h *HealthHandler) Health(w http.ResponseWriter, r *http.Request) {
	response.JSON(w, r, http.StatusOK, map[string]any{"status": "ok"})
}

func (h *HealthHandler) Ready(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()
	if err := h.DB.PingContext(ctx); err != nil {
		response.Error(w, r, http.StatusServiceUnavailable, "SERVICE_UNAVAILABLE", "Service unavailable.", nil, true)
		return
	}
	response.JSON(w, r, http.StatusOK, map[string]any{"status": "ready"})
}
