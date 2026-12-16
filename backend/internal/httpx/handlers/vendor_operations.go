package handlers

import (
	"net/http"

	httpxerrors "github.com/vendorsaathi/vendorsaathi/backend/internal/httpx/errors"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/httpx/response"
	onboardingdomain "github.com/vendorsaathi/vendorsaathi/backend/internal/onboarding/domain"
	onboardingservice "github.com/vendorsaathi/vendorsaathi/backend/internal/onboarding/service"
)

// VendorOperationsHandler exposes the authenticated vendor's own profile and
// operating controls. Every handler resolves the owner from the authenticated
// principal; no client-supplied vendor or user ID is accepted.
type VendorOperationsHandler struct{ Svc *onboardingservice.Service }

func (h *VendorOperationsHandler) GetProfile(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	p, err := h.Svc.GetVendorProfile(r.Context(), user.ID)
	if err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	response.JSON(w, r, http.StatusOK, map[string]any{"profile": p})
}

func (h *VendorOperationsHandler) UpdateProfile(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	var req struct {
		BusinessName    *string  `json:"business_name"`
		OwnerName       *string  `json:"owner_name"`
		Phone           *string  `json:"phone"`
		Email           *string  `json:"email"`
		BusinessAddress *string  `json:"business_address"`
		Latitude        *float64 `json:"latitude"`
		Longitude       *float64 `json:"longitude"`
	}
	if err := decodeJSON(r, &req); err != nil {
		httpxerrors.Write(w, r, httpxerrors.New(http.StatusBadRequest, httpxerrors.CodeValidation, "Invalid JSON body."))
		return
	}
	p, err := h.Svc.UpdateVendorProfile(r.Context(), user.ID, onboardingdomain.ProfileUpdate{
		BusinessName: req.BusinessName, OwnerName: req.OwnerName, Phone: req.Phone,
		Email: req.Email, BusinessAddress: req.BusinessAddress,
		Latitude: req.Latitude, Longitude: req.Longitude,
	}, response.RequestID(r))
	if err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	response.JSON(w, r, http.StatusOK, map[string]any{"profile": p})
}

func (h *VendorOperationsHandler) SetAvailability(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	var req struct {
		Status string `json:"status"`
	}
	if err := decodeJSON(r, &req); err != nil {
		httpxerrors.Write(w, r, httpxerrors.New(http.StatusBadRequest, httpxerrors.CodeValidation, "Invalid JSON body."))
		return
	}
	p, err := h.Svc.SetVendorAvailability(r.Context(), user.ID, req.Status, response.RequestID(r))
	if err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	response.JSON(w, r, http.StatusOK, map[string]any{"profile": p})
}

func (h *VendorOperationsHandler) SetFulfilment(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	// Both booleans are required; a missing value decodes to false and must be
	// distinguished from an explicit false. Use pointers to reject omissions.
	var req struct {
		DeliveryEnabled *bool `json:"delivery_enabled"`
		PickupEnabled   *bool `json:"pickup_enabled"`
	}
	if err := decodeJSON(r, &req); err != nil {
		httpxerrors.Write(w, r, httpxerrors.New(http.StatusBadRequest, httpxerrors.CodeValidation, "Invalid JSON body."))
		return
	}
	if req.DeliveryEnabled == nil || req.PickupEnabled == nil {
		httpxerrors.Write(w, r, httpxerrors.Validation([]response.FieldError{
			{Field: "delivery_enabled", Code: "REQUIRED", Message: "delivery_enabled and pickup_enabled are both required."},
		}))
		return
	}
	p, err := h.Svc.SetVendorFulfilment(r.Context(), user.ID, *req.DeliveryEnabled, *req.PickupEnabled, response.RequestID(r))
	if err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	response.JSON(w, r, http.StatusOK, map[string]any{"profile": p})
}
