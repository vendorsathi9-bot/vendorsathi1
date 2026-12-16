package handlers

import (
	"io"
	"net/http"

	httpxerrors "github.com/vendorsaathi/vendorsaathi/backend/internal/httpx/errors"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/httpx/response"
	udhaardomain "github.com/vendorsaathi/vendorsaathi/backend/internal/udhaar/domain"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/udhaar/online"
)

type UdhaarOnlineHandler struct{ Svc *online.Service }

func (h *UdhaarOnlineHandler) Create(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	var input struct {
		Amount udhaardomain.Money `json:"amount"`
	}
	if err := decodeJSON(r, &input); err != nil {
		httpxerrors.Write(w, r, httpxerrors.New(http.StatusBadRequest, httpxerrors.CodeValidation, "Invalid request"))
		return
	}
	intent, err := h.Svc.Create(r.Context(), user.ID, r.PathValue("account_id"), input.Amount.Paise)
	if err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	response.JSON(w, r, http.StatusCreated, map[string]any{"repayment": intent})
}
func (h *UdhaarOnlineHandler) Verify(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	var input struct {
		ProviderOrderID   string `json:"provider_order_id"`
		ProviderPaymentID string `json:"provider_payment_id"`
		Signature         string `json:"signature"`
	}
	if err := decodeJSON(r, &input); err != nil {
		httpxerrors.Write(w, r, httpxerrors.New(http.StatusBadRequest, httpxerrors.CodeValidation, "Invalid request"))
		return
	}
	status, err := h.Svc.Verify(r.Context(), user.ID, input.ProviderOrderID, input.ProviderPaymentID, input.Signature)
	if err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	response.JSON(w, r, http.StatusOK, map[string]any{"status": status})
}
func (h *UdhaarOnlineHandler) Webhook(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	status, err := h.Svc.Webhook(r.Context(), body, r.Header.Get("X-Razorpay-Signature"))
	if err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	response.JSON(w, r, http.StatusOK, map[string]any{"status": status})
}
