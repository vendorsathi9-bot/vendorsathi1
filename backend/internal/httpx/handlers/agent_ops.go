package handlers

import (
	"github.com/vendorsaathi/vendorsaathi/backend/internal/agentops"
	httpxerrors "github.com/vendorsaathi/vendorsaathi/backend/internal/httpx/errors"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/httpx/response"
	"net/http"
)

type AgentOpsHandler struct{ Svc *agentops.Service }

func (h *AgentOpsHandler) GetAvailability(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	status, err := h.Svc.Get(r.Context(), user.ID)
	if err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	response.JSON(w, r, http.StatusOK, map[string]any{"agent": status})
}
func (h *AgentOpsHandler) SetAvailability(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	var input struct {
		Status string `json:"status"`
	}
	if err := decodeJSON(r, &input); err != nil {
		httpxerrors.Write(w, r, httpxerrors.New(http.StatusBadRequest, httpxerrors.CodeValidation, "Invalid request"))
		return
	}
	status, err := h.Svc.SetAvailability(r.Context(), user.ID, input.Status, response.RequestID(r))
	if err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	response.JSON(w, r, http.StatusOK, map[string]any{"agent": status})
}
func (h *AgentOpsHandler) GetCapacity(w http.ResponseWriter, r *http.Request) {
	cap, err := h.Svc.Capacity(r.Context())
	if err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	response.JSON(w, r, http.StatusOK, map[string]any{"max_active_deliveries": cap})
}
func (h *AgentOpsHandler) SetCapacity(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	var input struct {
		MaxActiveDeliveries int `json:"max_active_deliveries"`
	}
	if err := decodeJSON(r, &input); err != nil {
		httpxerrors.Write(w, r, httpxerrors.New(http.StatusBadRequest, httpxerrors.CodeValidation, "Invalid request"))
		return
	}
	cap, err := h.Svc.SetCapacity(r.Context(), user.ID, input.MaxActiveDeliveries, response.RequestID(r))
	if err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	response.JSON(w, r, http.StatusOK, map[string]any{"max_active_deliveries": cap})
}

func (h *AgentOpsHandler) GetEarningRates(w http.ResponseWriter, r *http.Request) {
	rates, err := h.Svc.GetEarningRates(r.Context())
	if err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	response.JSON(w, r, http.StatusOK, map[string]any{"rates": rates})
}

func (h *AgentOpsHandler) SetEarningRates(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	var input agentops.EarningRates
	if err := decodeJSON(r, &input); err != nil {
		httpxerrors.Write(w, r, httpxerrors.New(http.StatusBadRequest, httpxerrors.CodeValidation, "Invalid request"))
		return
	}
	rates, err := h.Svc.SetEarningRates(r.Context(), user.ID, input, response.RequestID(r))
	if err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	response.JSON(w, r, http.StatusOK, map[string]any{"rates": rates})
}
