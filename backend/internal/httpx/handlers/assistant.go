package handlers

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/vendorsaathi/vendorsaathi/backend/internal/assistant"
	httpxerrors "github.com/vendorsaathi/vendorsaathi/backend/internal/httpx/errors"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/httpx/response"
	onboardingservice "github.com/vendorsaathi/vendorsaathi/backend/internal/onboarding/service"
)

type AssistantHandler struct {
	Svc        *assistant.AssistantService
	Onboarding *onboardingservice.Service
}

// vendorIDFor resolves the vendor owning the authenticated user. The model and
// request body never supply this value, so a tool cannot be pointed at another
// vendor by a prompt-injection attempt.
func (h *AssistantHandler) vendorIDFor(ctx context.Context, userID string) (string, error) {
	if h.Onboarding == nil {
		return "", errors.New("assistant vendor context is unavailable")
	}
	profile, err := h.Onboarding.GetVendorProfile(ctx, userID)
	if err != nil {
		return "", err
	}
	return profile.ID, nil
}

func (h *AssistantHandler) CreateSession(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	var req struct {
		LanguageHint string `json:"language_hint"`
		Client       struct {
			Platform   string `json:"platform"`
			AppVersion string `json:"app_version"`
		} `json:"client"`
	}
	if err := decodeJSON(r, &req); err != nil {
		httpxerrors.Write(w, r, httpxerrors.New(http.StatusBadRequest, httpxerrors.CodeValidation, "Invalid JSON body."))
		return
	}
	session, err := h.Svc.CreateSession(r.Context(), user.ID, "vendor", req.LanguageHint, response.RequestID(r))
	if err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	response.JSON(w, r, http.StatusCreated, map[string]any{
		"session_id":    session.ID,
		"status":        session.Status,
		"language_hint": session.LanguageHint,
		"created_at":    session.CreatedAt,
	})
}

func (h *AssistantHandler) SendMessage(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	var req struct {
		MessageID    string `json:"message_id"`
		InputType    string `json:"input_type"`
		Text         string `json:"text"`
		LanguageHint string `json:"language_hint"`
		Context      struct {
			ActiveScreen string `json:"active_screen"`
		} `json:"context"`
	}
	if err := decodeJSON(r, &req); err != nil {
		httpxerrors.Write(w, r, httpxerrors.New(http.StatusBadRequest, httpxerrors.CodeValidation, "Invalid JSON body."))
		return
	}
	sessionID := r.PathValue("id")
	if sessionID == "" {
		httpxerrors.Write(w, r, httpxerrors.New(http.StatusBadRequest, httpxerrors.CodeValidation, "Session ID required."))
		return
	}
	req.Text = strings.TrimSpace(req.Text)
	if req.Text == "" {
		httpxerrors.Write(w, r, httpxerrors.Validation([]response.FieldError{
			{Field: "text", Code: "REQUIRED", Message: "Message text is required."},
		}))
		return
	}
	inputType := req.InputType
	if inputType == "" {
		inputType = "text"
	}
	vendorID, err := h.vendorIDFor(r.Context(), user.ID)
	if err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	resp, err := h.Svc.ProcessMessage(r.Context(), user.ID, "vendor", vendorID, sessionID, req.Text, inputType, req.LanguageHint, response.RequestID(r))
	if err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	response.JSON(w, r, http.StatusOK, resp)
}

func (h *AssistantHandler) ConfirmAction(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	var req struct {
		Decision string `json:"decision"`
	}
	if err := decodeJSON(r, &req); err != nil {
		httpxerrors.Write(w, r, httpxerrors.New(http.StatusBadRequest, httpxerrors.CodeValidation, "Invalid JSON body."))
		return
	}
	actionID := r.PathValue("id")
	if actionID == "" {
		httpxerrors.Write(w, r, httpxerrors.New(http.StatusBadRequest, httpxerrors.CodeValidation, "Action ID required."))
		return
	}
	if req.Decision != "confirm" && req.Decision != "reject" {
		httpxerrors.Write(w, r, httpxerrors.Validation([]response.FieldError{
			{Field: "decision", Code: "INVALID", Message: "Decision must be 'confirm' or 'reject'."},
		}))
		return
	}
	vendorID, err := h.vendorIDFor(r.Context(), user.ID)
	if err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	resp, err := h.Svc.ConfirmAction(r.Context(), user.ID, vendorID, actionID, req.Decision, response.RequestID(r))
	if err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	response.JSON(w, r, http.StatusOK, resp)
}

func (h *AssistantHandler) Status(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	_ = user
	status := h.Svc.GetStatus(r.Context())
	response.JSON(w, r, http.StatusOK, status)
}
