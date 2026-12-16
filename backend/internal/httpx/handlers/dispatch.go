package handlers

import (
	"encoding/json"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/dispatch"
	httpxerrors "github.com/vendorsaathi/vendorsaathi/backend/internal/httpx/errors"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/httpx/response"
	"net/http"
	"strings"
	"time"
)

func (h *DispatchHandler) Deliveries(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	items, err := h.Svc.Deliveries(r.Context(), user.ID)
	if err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	response.JSON(w, r, 200, map[string]any{"deliveries": items})
}
func (h *DispatchHandler) DeliveryDetail(w http.ResponseWriter, r *http.Request) {
	u, ok := currentUser(w, r)
	if !ok {
		return
	}
	v, err := h.Svc.DeliveryDetail(r.Context(), u.ID, r.PathValue("id"))
	if err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	response.JSON(w, r, 200, map[string]any{"delivery": v})
}
func (h *DispatchHandler) Transition(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	var body struct {
		Reason string `json:"reason"`
	}
	_ = json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&body)
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	action := parts[len(parts)-1]
	if err := h.Svc.Transition(r.Context(), user.ID, r.PathValue("id"), action, body.Reason); err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	response.JSON(w, r, 200, map[string]any{"status": "ok"})
}
func (h *DispatchHandler) Location(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	var body struct {
		DeliveryID string    `json:"delivery_id"`
		Latitude   float64   `json:"latitude"`
		Longitude  float64   `json:"longitude"`
		Accuracy   float64   `json:"accuracy_meters"`
		RecordedAt time.Time `json:"recorded_at"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&body); err != nil {
		httpxerrors.Write(w, r, httpxerrors.New(400, "INVALID_BODY", "Invalid location payload"))
		return
	}
	if err := h.Svc.UpdateLocation(r.Context(), user.ID, body.DeliveryID, body.Latitude, body.Longitude, body.Accuracy, body.RecordedAt); err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	response.JSON(w, r, 200, map[string]any{"status": "updated"})
}
func (h *DispatchHandler) Escalated(w http.ResponseWriter, r *http.Request) {
	_, ok := currentUser(w, r)
	if !ok {
		return
	}
	v, err := h.Svc.EscalatedRequests(r.Context())
	if err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	response.JSON(w, r, 200, map[string]any{"requests": v})
}
func (h *DispatchHandler) Reoffer(w http.ResponseWriter, r *http.Request) {
	u, ok := currentUser(w, r)
	if !ok {
		return
	}
	if err := h.Svc.Reoffer(r.Context(), u.ID, r.PathValue("id")); err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	response.JSON(w, r, 200, map[string]any{"status": "open"})
}

type DispatchHandler struct{ Svc *dispatch.Service }

func (h *DispatchHandler) List(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	requests, err := h.Svc.ListEligible(r.Context(), user.ID)
	if err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	response.JSON(w, r, http.StatusOK, map[string]any{"requests": requests})
}
func (h *DispatchHandler) Accept(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	item, err := h.Svc.Accept(r.Context(), user.ID, r.PathValue("id"))
	if err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	response.JSON(w, r, http.StatusOK, map[string]any{"request": item})
}
func (h *DispatchHandler) Decline(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	if err := h.Svc.Decline(r.Context(), user.ID, r.PathValue("id")); err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	response.JSON(w, r, http.StatusOK, map[string]any{"status": "declined"})
}
