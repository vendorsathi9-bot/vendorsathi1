package handlers

import (
	"net/http"
	"strings"

	httpxerrors "github.com/vendorsaathi/vendorsaathi/backend/internal/httpx/errors"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/httpx/response"
	onboardingservice "github.com/vendorsaathi/vendorsaathi/backend/internal/onboarding/service"
	udhaardomain "github.com/vendorsaathi/vendorsaathi/backend/internal/udhaar/domain"
	udhaarservice "github.com/vendorsaathi/vendorsaathi/backend/internal/udhaar/service"
)

// UdhaarHandler exposes the vendor credit ledger and the customer's own credit
// accounts. Vendor ids are always resolved from the authenticated owner.
type UdhaarHandler struct {
	Svc        *udhaarservice.Service
	Onboarding *onboardingservice.Service
}

type creditAccountListResponse struct {
	Accounts []udhaardomain.CreditAccount `json:"accounts"`
	Cursor   string                       `json:"cursor,omitempty"`
}

func (h *UdhaarHandler) vendorID(r *http.Request, userID string) (string, error) {
	profile, err := h.Onboarding.GetVendorProfile(r.Context(), userID)
	if err != nil {
		return "", err
	}
	return profile.ID, nil
}

func (h *UdhaarHandler) ListCustomerAccounts(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	accounts, cursor, err := h.Svc.ListCustomerCreditAccounts(r.Context(), user.ID, orderLimit(r), r.URL.Query().Get("cursor"))
	if err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	response.JSON(w, r, http.StatusOK, creditAccountListResponse{Accounts: accounts, Cursor: cursor})
}

func (h *UdhaarHandler) ListVendorAccounts(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	vendorID, err := h.vendorID(r, user.ID)
	if err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	accounts, cursor, err := h.Svc.ListVendorCreditAccounts(r.Context(), vendorID, orderLimit(r), r.URL.Query().Get("cursor"))
	if err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	response.JSON(w, r, http.StatusOK, creditAccountListResponse{Accounts: accounts, Cursor: cursor})
}

func (h *UdhaarHandler) ApproveAccount(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	var req udhaardomain.ApproveCreditRequest
	if err := decodeJSON(r, &req); err != nil {
		httpxerrors.Write(w, r, httpxerrors.New(http.StatusBadRequest, httpxerrors.CodeValidation, "Invalid JSON body."))
		return
	}
	vendorID, err := h.vendorID(r, user.ID)
	if err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	acc, err := h.Svc.ApproveCreditAccount(r.Context(), vendorID, r.PathValue("customer_id"), req.CreditLimit, user.ID, response.RequestID(r))
	if err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	response.JSON(w, r, http.StatusOK, map[string]any{"account": acc})
}

func (h *UdhaarHandler) UpdateLimit(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	var req udhaardomain.ApproveCreditRequest
	if err := decodeJSON(r, &req); err != nil {
		httpxerrors.Write(w, r, httpxerrors.New(http.StatusBadRequest, httpxerrors.CodeValidation, "Invalid JSON body."))
		return
	}
	vendorID, err := h.vendorID(r, user.ID)
	if err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	acc, err := h.Svc.UpdateCreditLimit(r.Context(), vendorID, r.PathValue("customer_id"), user.ID, req.CreditLimit, response.RequestID(r))
	if err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	response.JSON(w, r, http.StatusOK, map[string]any{"account": acc})
}

func (h *UdhaarHandler) RecordRepayment(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	var req udhaardomain.RepaymentRequest
	if err := decodeJSON(r, &req); err != nil {
		httpxerrors.Write(w, r, httpxerrors.New(http.StatusBadRequest, httpxerrors.CodeValidation, "Invalid JSON body."))
		return
	}
	idempotencyKey := strings.TrimSpace(r.Header.Get("Idempotency-Key"))
	if idempotencyKey == "" {
		httpxerrors.Write(w, r, httpxerrors.Validation([]response.FieldError{
			{Field: "Idempotency-Key", Code: "REQUIRED", Message: "An Idempotency-Key header is required for repayments."},
		}))
		return
	}
	vendorID, err := h.vendorID(r, user.ID)
	if err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	tx, err := h.Svc.RecordRepayment(r.Context(), vendorID, r.PathValue("customer_id"), user.ID, req, idempotencyKey, response.RequestID(r))
	if err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	response.JSON(w, r, http.StatusCreated, map[string]any{"transaction": tx})
}

func (h *UdhaarHandler) GetVendorSummary(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	vendorID, err := h.vendorID(r, user.ID)
	if err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	summary, err := h.Svc.GetVendorSummary(r.Context(), vendorID)
	if err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	response.JSON(w, r, http.StatusOK, map[string]any{"summary": summary})
}
