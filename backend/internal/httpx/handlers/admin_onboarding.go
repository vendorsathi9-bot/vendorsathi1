package handlers

import (
	"net/http"
	"strconv"

	httpxerrors "github.com/vendorsaathi/vendorsaathi/backend/internal/httpx/errors"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/httpx/response"
	onboardingdomain "github.com/vendorsaathi/vendorsaathi/backend/internal/onboarding/domain"
	onboardingservice "github.com/vendorsaathi/vendorsaathi/backend/internal/onboarding/service"
)

type AdminOnboardingHandler struct{ Svc *onboardingservice.Service }

func (h *AdminOnboardingHandler) ListVendors(w http.ResponseWriter, r *http.Request) {
	status, limit, cursor, ok := listParams(w, r)
	if !ok {
		return
	}
	items, page, err := h.Svc.ListVendors(r.Context(), status, limit, cursor, r.URL.Query().Get("q"))
	if err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	response.JSONPaginated(w, r, http.StatusOK, items, page)
}

func (h *AdminOnboardingHandler) VendorDetail(w http.ResponseWriter, r *http.Request) {
	v, err := h.Svc.GetVendorDetail(r.Context(), r.PathValue("id"))
	if err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	response.JSON(w, r, http.StatusOK, map[string]any{"application": v})
}

func (h *AdminOnboardingHandler) ListAgents(w http.ResponseWriter, r *http.Request) {
	status, limit, cursor, ok := listParams(w, r)
	if !ok {
		return
	}
	items, page, err := h.Svc.ListAgents(r.Context(), status, limit, cursor, r.URL.Query().Get("q"))
	if err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	response.JSONPaginated(w, r, http.StatusOK, items, page)
}

func (h *AdminOnboardingHandler) AgentDetail(w http.ResponseWriter, r *http.Request) {
	a, err := h.Svc.GetAgentDetail(r.Context(), r.PathValue("id"), true)
	if err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	response.JSON(w, r, http.StatusOK, map[string]any{"application": a})
}

func (h *AdminOnboardingHandler) VendorApprove(w http.ResponseWriter, r *http.Request) {
	h.decideVendor(w, r, onboardingdomain.DecisionApprove)
}

func (h *AdminOnboardingHandler) VendorReject(w http.ResponseWriter, r *http.Request) {
	h.decideVendor(w, r, onboardingdomain.DecisionReject)
}

func (h *AdminOnboardingHandler) VendorSuspend(w http.ResponseWriter, r *http.Request) {
	h.decideVendor(w, r, onboardingdomain.DecisionSuspend)
}

func (h *AdminOnboardingHandler) VendorReactivate(w http.ResponseWriter, r *http.Request) {
	h.decideVendor(w, r, onboardingdomain.DecisionReactivate)
}

func (h *AdminOnboardingHandler) AgentApprove(w http.ResponseWriter, r *http.Request) {
	h.decideAgent(w, r, onboardingdomain.DecisionApprove)
}

func (h *AdminOnboardingHandler) AgentReject(w http.ResponseWriter, r *http.Request) {
	h.decideAgent(w, r, onboardingdomain.DecisionReject)
}

func (h *AdminOnboardingHandler) AgentSuspend(w http.ResponseWriter, r *http.Request) {
	h.decideAgent(w, r, onboardingdomain.DecisionSuspend)
}

func (h *AdminOnboardingHandler) AgentReactivate(w http.ResponseWriter, r *http.Request) {
	h.decideAgent(w, r, onboardingdomain.DecisionReactivate)
}

func (h *AdminOnboardingHandler) decideVendor(w http.ResponseWriter, r *http.Request, decision string) {
	actor, ok := currentUser(w, r)
	if !ok {
		return
	}
	reason, ok := decisionReason(w, r, decision)
	if !ok {
		return
	}
	v, err := h.Svc.DecideVendor(r.Context(), r.PathValue("id"), actor.ID, decision, reason, response.RequestID(r))
	if err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	response.JSON(w, r, http.StatusOK, map[string]any{"application": v})
}

func (h *AdminOnboardingHandler) decideAgent(w http.ResponseWriter, r *http.Request, decision string) {
	actor, ok := currentUser(w, r)
	if !ok {
		return
	}
	reason, ok := decisionReason(w, r, decision)
	if !ok {
		return
	}
	a, err := h.Svc.DecideAgent(r.Context(), r.PathValue("id"), actor.ID, decision, reason, response.RequestID(r))
	if err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	response.JSON(w, r, http.StatusOK, map[string]any{"application": a})
}

func decisionReason(w http.ResponseWriter, r *http.Request, decision string) (string, bool) {
	if decision != onboardingdomain.DecisionReject && decision != onboardingdomain.DecisionSuspend {
		return "", true
	}
	var req struct {
		Reason string `json:"reason"`
	}
	if err := decodeJSON(r, &req); err != nil {
		httpxerrors.Write(w, r, httpxerrors.New(http.StatusBadRequest, httpxerrors.CodeValidation, "Invalid JSON body."))
		return "", false
	}
	return req.Reason, true
}

func listParams(w http.ResponseWriter, r *http.Request) (status string, limit int, cursor string, ok bool) {
	status = r.URL.Query().Get("status")
	cursor = r.URL.Query().Get("cursor")
	raw := r.URL.Query().Get("limit")
	if raw == "" {
		return status, 20, cursor, true
	}
	limit, err := strconv.Atoi(raw)
	if err != nil {
		httpxerrors.Write(w, r, httpxerrors.New(http.StatusBadRequest, httpxerrors.CodeValidation, "Invalid limit."))
		return "", 0, "", false
	}
	return status, limit, cursor, true
}
