package handlers

import (
	"io"
	"net/http"

	httpxerrors "github.com/vendorsaathi/vendorsaathi/backend/internal/httpx/errors"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/httpx/response"
	ordersservice "github.com/vendorsaathi/vendorsaathi/backend/internal/orders/service"
	paymentsdomain "github.com/vendorsaathi/vendorsaathi/backend/internal/payments/domain"
	paymentservice "github.com/vendorsaathi/vendorsaathi/backend/internal/payments/service"
	udhaaronline "github.com/vendorsaathi/vendorsaathi/backend/internal/udhaar/online"
)

// PaymentHandler exposes UPI (Razorpay) and cash payment endpoints. The webhook
// endpoint is intentionally unauthenticated but requires a valid provider
// signature and is idempotent by provider event id.
type PaymentHandler struct {
	Svc          *paymentservice.Service
	OrderSvc     *ordersservice.Service
	UdhaarOnline *udhaaronline.Service
}

func (h *PaymentHandler) CreateRazorpayPayment(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	resp, err := h.Svc.CreateRazorpayPayment(r.Context(), user.ID, r.PathValue("id"))
	if err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	response.JSON(w, r, http.StatusCreated, map[string]any{"payment": resp})
}

func (h *PaymentHandler) VerifyRazorpayPayment(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	var req paymentsdomain.RazorpayVerifyRequest
	if err := decodeJSON(r, &req); err != nil {
		httpxerrors.Write(w, r, httpxerrors.New(http.StatusBadRequest, httpxerrors.CodeValidation, "Invalid JSON body."))
		return
	}
	payment, err := h.Svc.VerifyRazorpayPayment(r.Context(), user.ID, req)
	if err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	response.JSON(w, r, http.StatusOK, map[string]any{"payment": payment})
}

func (h *PaymentHandler) RazorpayWebhook(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		httpxerrors.Write(w, r, httpxerrors.New(http.StatusBadRequest, httpxerrors.CodeValidation, "Unable to read webhook body"))
		return
	}
	eventID := r.Header.Get("X-Razorpay-Event-Id")
	eventType := r.Header.Get("X-Razorpay-Event")
	signature := r.Header.Get("X-Razorpay-Signature")
	if h.UdhaarOnline != nil {
		status, err := h.UdhaarOnline.Webhook(r.Context(), body, signature)
		if err != nil {
			httpxerrors.Write(w, r, err)
			return
		}
		if status != "ignored" {
			response.JSON(w, r, http.StatusOK, map[string]string{"status": status})
			return
		}
	}
	if eventType == "" {
		httpxerrors.Write(w, r, httpxerrors.New(http.StatusBadRequest, httpxerrors.CodeValidation, "Missing webhook event type"))
		return
	}
	if err := h.Svc.ProcessRazorpayWebhook(r.Context(), eventID, eventType, body, signature); err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	response.JSON(w, r, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *PaymentHandler) GetCustomerOrderPayment(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	if _, _, err := h.OrderSvc.GetCustomerOrder(r.Context(), user.ID, r.PathValue("id")); err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	payment, err := h.Svc.GetOrderPayment(r.Context(), r.PathValue("id"))
	if err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	response.JSON(w, r, http.StatusOK, map[string]any{"payment": payment})
}

func (h *PaymentHandler) GetVendorOrderPayment(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	if _, _, err := h.OrderSvc.GetVendorOrder(r.Context(), user.ID, r.PathValue("id")); err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	payment, err := h.Svc.GetOrderPayment(r.Context(), r.PathValue("id"))
	if err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	response.JSON(w, r, http.StatusOK, map[string]any{"payment": payment})
}

func (h *PaymentHandler) RecordCashPayment(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	if err := h.Svc.RecordCashPayment(r.Context(), user.ID, r.PathValue("id"), response.RequestID(r)); err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	response.JSON(w, r, http.StatusOK, map[string]string{"payment_status": "paid"})
}
