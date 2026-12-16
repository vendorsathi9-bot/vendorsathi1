package handlers

import (
	"io"
	"net/http"

	httpxerrors "github.com/vendorsaathi/vendorsaathi/backend/internal/httpx/errors"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/httpx/middleware"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/httpx/response"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/identity/domain"
	onboardingdomain "github.com/vendorsaathi/vendorsaathi/backend/internal/onboarding/domain"
	onboardingservice "github.com/vendorsaathi/vendorsaathi/backend/internal/onboarding/service"
)

type OnboardingHandler struct{ Svc *onboardingservice.Service }

func (h *OnboardingHandler) SubmitVendorApplication(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	var req struct {
		BusinessName    string   `json:"business_name"`
		OwnerName       string   `json:"owner_name"`
		Phone           string   `json:"phone"`
		Email           string   `json:"email"`
		BusinessAddress string   `json:"business_address"`
		Latitude        *float64 `json:"latitude"`
		Longitude       *float64 `json:"longitude"`
	}
	if err := decodeJSON(r, &req); err != nil {
		httpxerrors.Write(w, r, httpxerrors.New(http.StatusBadRequest, httpxerrors.CodeValidation, "Invalid JSON body."))
		return
	}
	v, err := h.Svc.SubmitVendorApplication(r.Context(), user.ID, onboardingdomain.VendorApplicationInput{
		BusinessName: req.BusinessName, OwnerName: req.OwnerName, Phone: req.Phone, Email: req.Email,
		BusinessAddress: req.BusinessAddress, Latitude: req.Latitude, Longitude: req.Longitude,
	}, response.RequestID(r))
	if err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	response.JSON(w, r, http.StatusCreated, map[string]any{"application": v})
}

func (h *OnboardingHandler) GetVendorApplication(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	v, err := h.Svc.GetVendorApplication(r.Context(), user.ID)
	if err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	response.JSON(w, r, http.StatusOK, map[string]any{"application": v})
}

func (h *OnboardingHandler) UploadAgentLicence(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	// Fail closed before parsing a body when no private store is configured.
	if !h.Svc.StorageEnabled() {
		httpxerrors.Write(w, r, httpxerrors.New(http.StatusServiceUnavailable, httpxerrors.CodeServiceUnavailable,
			"Private document storage is not configured. Licence upload is unavailable."))
		return
	}
	if err := r.ParseMultipartForm((5 << 20) + (1 << 20)); err != nil {
		httpxerrors.Write(w, r, httpxerrors.New(http.StatusBadRequest, httpxerrors.CodeValidation, "Invalid multipart body."))
		return
	}
	file, header, err := r.FormFile("licence")
	if err != nil {
		httpxerrors.Write(w, r, httpxerrors.Validation([]response.FieldError{{Field: "licence", Code: "REQUIRED", Message: "Licence file is required."}}))
		return
	}
	defer file.Close()
	content, err := io.ReadAll(io.LimitReader(file, (5<<20)+1))
	if err != nil {
		httpxerrors.Write(w, r, httpxerrors.New(http.StatusBadRequest, httpxerrors.CodeValidation, "Unable to read licence file."))
		return
	}
	d, err := h.Svc.UploadAgentLicence(r.Context(), user.ID, header.Header.Get("Content-Type"), content, response.RequestID(r))
	if err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	response.JSON(w, r, http.StatusCreated, map[string]any{"document": map[string]any{
		"object_key":   d.ObjectKey,
		"content_type": d.ContentType,
		"byte_size":    d.ByteSize,
	}})
}

func (h *OnboardingHandler) SubmitAgentApplication(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	var req struct {
		Name               string `json:"name"`
		Phone              string `json:"phone"`
		Address            string `json:"address"`
		LicenceNumber      string `json:"licence_number"`
		LicenceDocumentKey string `json:"licence_document_key"`
	}
	if err := decodeJSON(r, &req); err != nil {
		httpxerrors.Write(w, r, httpxerrors.New(http.StatusBadRequest, httpxerrors.CodeValidation, "Invalid JSON body."))
		return
	}
	a, err := h.Svc.SubmitAgentApplication(r.Context(), user.ID, onboardingdomain.AgentApplicationInput{
		Name: req.Name, Phone: req.Phone, Address: req.Address, LicenceNumber: req.LicenceNumber,
		LicenceDocumentKey: req.LicenceDocumentKey,
	}, response.RequestID(r))
	if err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	response.JSON(w, r, http.StatusCreated, map[string]any{"application": a})
}

func (h *OnboardingHandler) GetAgentApplication(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	a, err := h.Svc.GetAgentApplication(r.Context(), user.ID)
	if err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	response.JSON(w, r, http.StatusOK, map[string]any{"application": a})
}

func currentUser(w http.ResponseWriter, r *http.Request) (domain.User, bool) {
	user, ok := middleware.UserFromContext(r.Context())
	if !ok {
		httpxerrors.Write(w, r, httpxerrors.New(http.StatusUnauthorized, httpxerrors.CodeUnauthenticated, "Authentication required."))
		return domain.User{}, false
	}
	return user, true
}
