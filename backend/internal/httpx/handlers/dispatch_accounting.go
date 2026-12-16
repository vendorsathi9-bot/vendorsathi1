package handlers

import (
	"encoding/json"
	"net/http"
	"strings"

	httpxerrors "github.com/vendorsaathi/vendorsaathi/backend/internal/httpx/errors"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/httpx/response"
)

func (h *DispatchHandler) RecordCashHandover(w http.ResponseWriter, r *http.Request) {
	u, ok := currentUser(w, r)
	if !ok {
		return
	}
	if err := h.Svc.RecordCashHandover(r.Context(), u.ID, r.PathValue("id")); err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	response.JSON(w, r, 200, map[string]any{"status": "recorded"})
}
func (h *DispatchHandler) VendorCashHandovers(w http.ResponseWriter, r *http.Request) {
	u, ok := currentUser(w, r)
	if !ok {
		return
	}
	v, err := h.Svc.VendorCashHandovers(r.Context(), u.ID)
	if err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	response.JSON(w, r, 200, map[string]any{"handovers": v})
}
func (h *DispatchHandler) AdminCashHandovers(w http.ResponseWriter, r *http.Request) {
	_, ok := currentUser(w, r)
	if !ok {
		return
	}
	v, err := h.Svc.AdminCashHandovers(r.Context())
	if err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	response.JSON(w, r, 200, map[string]any{"handovers": v})
}
func (h *DispatchHandler) ConfirmCashHandover(w http.ResponseWriter, r *http.Request) {
	u, ok := currentUser(w, r)
	if !ok {
		return
	}
	if err := h.Svc.ConfirmCashHandover(r.Context(), u.ID, r.PathValue("id")); err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	response.JSON(w, r, 200, map[string]any{"status": "confirmed"})
}
func (h *DispatchHandler) ListPayouts(w http.ResponseWriter, r *http.Request) {
	_, ok := currentUser(w, r)
	if !ok {
		return
	}
	v, err := h.Svc.ListPayouts(r.Context())
	if err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	response.JSON(w, r, 200, map[string]any{"batches": v})
}
func (h *DispatchHandler) CreatePayout(w http.ResponseWriter, r *http.Request) {
	u, ok := currentUser(w, r)
	if !ok {
		return
	}
	id, err := h.Svc.CreatePayout(r.Context(), u.ID)
	if err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	response.JSON(w, r, 201, map[string]any{"id": id["id"]})
}
func (h *DispatchHandler) PayoutDetail(w http.ResponseWriter, r *http.Request) {
	_, ok := currentUser(w, r)
	if !ok {
		return
	}
	batch, err := h.Svc.PayoutDetail(r.Context(), r.PathValue("id"))
	if err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	response.JSON(w, r, 200, map[string]any{"batch": batch})
}
func (h *DispatchHandler) AdvancePayout(w http.ResponseWriter, r *http.Request) {
	u, ok := currentUser(w, r)
	if !ok {
		return
	}
	var body struct {
		PaymentReference string `json:"payment_reference"`
	}
	_ = json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&body)
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	action := parts[len(parts)-1]
	if err := h.Svc.AdvancePayout(r.Context(), u.ID, r.PathValue("id"), action, body.PaymentReference); err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	response.JSON(w, r, 200, map[string]any{"status": "ok"})
}
func (h *DispatchHandler) AgentEarnings(w http.ResponseWriter, r *http.Request) {
	u, ok := currentUser(w, r)
	if !ok {
		return
	}
	v, err := h.Svc.AgentEarnings(r.Context(), u.ID)
	if err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	response.JSON(w, r, 200, map[string]any{"earnings": v})
}
