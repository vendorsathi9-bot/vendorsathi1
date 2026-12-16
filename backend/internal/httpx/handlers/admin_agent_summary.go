package handlers

import (
	"database/sql"
	httpxerrors "github.com/vendorsaathi/vendorsaathi/backend/internal/httpx/errors"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/httpx/response"
	"net/http"
	"time"
)

type agentSummary struct {
	Availability        string     `json:"availability"`
	ActiveDeliveries    int64      `json:"active_deliveries"`
	CompletedDeliveries int64      `json:"completed_deliveries"`
	EarnedPaise         int64      `json:"earned_paise"`
	UnpaidPaise         int64      `json:"unpaid_paise"`
	LatestLatitude      *float64   `json:"latest_latitude"`
	LatestLongitude     *float64   `json:"latest_longitude"`
	LatestLocationAt    *time.Time `json:"latest_location_at"`
}

func (h *AdminHandler) AgentSummary(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if !adminUUID.MatchString(id) {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid Agent id", nil, false)
		return
	}
	x := agentSummary{}
	var lat, lon sql.NullFloat64
	var at sql.NullTime
	err := h.DB.QueryRowContext(r.Context(), `SELECT availability_status,latest_latitude::float8,latest_longitude::float8,latest_location_at FROM delivery_agents WHERE id=$1`, id).Scan(&x.Availability, &lat, &lon, &at)
	if err == sql.ErrNoRows {
		response.Error(w, r, http.StatusNotFound, "NOT_FOUND", "Agent not found", nil, false)
		return
	}
	if err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	if lat.Valid {
		x.LatestLatitude = &lat.Float64
	}
	if lon.Valid {
		x.LatestLongitude = &lon.Float64
	}
	if at.Valid {
		x.LatestLocationAt = &at.Time
	}
	if err = h.DB.QueryRowContext(r.Context(), `SELECT COUNT(*) FILTER (WHERE status IN ('assigned','picked_up')),COUNT(*) FILTER (WHERE status='delivered') FROM delivery_requests WHERE assigned_agent_id=$1`, id).Scan(&x.ActiveDeliveries, &x.CompletedDeliveries); err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	if err = h.DB.QueryRowContext(r.Context(), `SELECT COALESCE(SUM(amount_paise),0),COALESCE(SUM(amount_paise) FILTER (WHERE payout_batch_id IS NULL),0) FROM agent_earnings WHERE agent_id=$1`, id).Scan(&x.EarnedPaise, &x.UnpaidPaise); err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	response.JSON(w, r, http.StatusOK, map[string]any{"summary": x})
}
