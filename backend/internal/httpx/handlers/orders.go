package handlers

import (
	"net/http"
	"strconv"
	"strings"

	httpxerrors "github.com/vendorsaathi/vendorsaathi/backend/internal/httpx/errors"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/httpx/response"
	ordersdomain "github.com/vendorsaathi/vendorsaathi/backend/internal/orders/domain"
	ordersservice "github.com/vendorsaathi/vendorsaathi/backend/internal/orders/service"
)

// OrderHandler exposes customer and vendor order endpoints. Every handler
// derives the acting principal from the authenticated context; ownership is
// re-checked in the service layer against database records.
type OrderHandler struct{ Svc *ordersservice.Service }

type orderResponse struct {
	Order *ordersdomain.Order      `json:"order"`
	Items []ordersdomain.OrderItem `json:"items"`
}

type orderListResponse struct {
	Orders []ordersdomain.Order `json:"orders"`
	Cursor string               `json:"cursor,omitempty"`
}

func orderLimit(r *http.Request) int {
	raw := r.URL.Query().Get("limit")
	if raw == "" {
		return 20
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n <= 0 {
		return 20
	}
	if n > 50 {
		return 50
	}
	return n
}

func (h *OrderHandler) CreateOrder(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	var req ordersdomain.OrderCreateRequest
	if err := decodeJSON(r, &req); err != nil {
		httpxerrors.Write(w, r, httpxerrors.New(http.StatusBadRequest, httpxerrors.CodeValidation, "Invalid JSON body."))
		return
	}
	idempotencyKey := strings.TrimSpace(r.Header.Get("Idempotency-Key"))
	if idempotencyKey == "" || len(idempotencyKey) > 160 {
		httpxerrors.Write(w, r, httpxerrors.Validation([]response.FieldError{
			{Field: "Idempotency-Key", Code: "REQUIRED", Message: "An Idempotency-Key header of at most 160 characters is required."},
		}))
		return
	}
	order, err := h.Svc.CreateOrder(r.Context(), user.ID, req, idempotencyKey, response.RequestID(r))
	if err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	response.JSON(w, r, http.StatusCreated, orderResponse{Order: order})
}

func (h *OrderHandler) ListCustomerOrders(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	orders, cursor, err := h.Svc.ListCustomerOrders(r.Context(), user.ID, orderLimit(r), r.URL.Query().Get("cursor"))
	if err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	response.JSON(w, r, http.StatusOK, orderListResponse{Orders: orders, Cursor: cursor})
}

func (h *OrderHandler) GetCustomerOrder(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	order, items, err := h.Svc.GetCustomerOrder(r.Context(), user.ID, r.PathValue("id"))
	if err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	response.JSON(w, r, http.StatusOK, orderResponse{Order: order, Items: items})
}

func (h *OrderHandler) CancelOrder(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	if err := h.Svc.CustomerCancelOrder(r.Context(), user.ID, r.PathValue("id"), response.RequestID(r)); err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	response.JSON(w, r, http.StatusOK, map[string]string{"status": "cancelled"})
}

func (h *OrderHandler) ListVendorOrders(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	var status *ordersdomain.OrderStatus
	if raw := strings.TrimSpace(r.URL.Query().Get("status")); raw != "" {
		s := ordersdomain.OrderStatus(raw)
		status = &s
	}
	orders, cursor, err := h.Svc.ListVendorOrders(r.Context(), user.ID, status, orderLimit(r), r.URL.Query().Get("cursor"))
	if err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	response.JSON(w, r, http.StatusOK, orderListResponse{Orders: orders, Cursor: cursor})
}

func (h *OrderHandler) GetVendorOrder(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	order, items, err := h.Svc.GetVendorOrder(r.Context(), user.ID, r.PathValue("id"))
	if err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	response.JSON(w, r, http.StatusOK, orderResponse{Order: order, Items: items})
}

func (h *OrderHandler) AcceptOrder(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	if err := h.Svc.AcceptOrder(r.Context(), user.ID, r.PathValue("id"), response.RequestID(r)); err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	response.JSON(w, r, http.StatusOK, map[string]string{"status": string(ordersdomain.OrderStatusAccepted)})
}

func (h *OrderHandler) RejectOrder(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	var req struct {
		Reason string `json:"reason"`
	}
	if err := decodeJSON(r, &req); err != nil {
		httpxerrors.Write(w, r, httpxerrors.New(http.StatusBadRequest, httpxerrors.CodeValidation, "Invalid JSON body."))
		return
	}
	if strings.TrimSpace(req.Reason) == "" {
		httpxerrors.Write(w, r, httpxerrors.Validation([]response.FieldError{
			{Field: "reason", Code: "REQUIRED", Message: "A rejection reason is required."},
		}))
		return
	}
	if err := h.Svc.RejectOrder(r.Context(), user.ID, r.PathValue("id"), req.Reason, response.RequestID(r)); err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	response.JSON(w, r, http.StatusOK, map[string]string{"status": string(ordersdomain.OrderStatusRejected)})
}

func (h *OrderHandler) StartPreparation(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	if err := h.Svc.StartPreparation(r.Context(), user.ID, r.PathValue("id"), response.RequestID(r)); err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	response.JSON(w, r, http.StatusOK, map[string]string{"status": string(ordersdomain.OrderStatusPreparing)})
}

func (h *OrderHandler) MarkReady(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	if err := h.Svc.MarkReady(r.Context(), user.ID, r.PathValue("id"), response.RequestID(r)); err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	response.JSON(w, r, http.StatusOK, map[string]string{"status": string(ordersdomain.OrderStatusReady)})
}

func (h *OrderHandler) MarkPickedUp(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	if err := h.Svc.MarkPickedUp(r.Context(), user.ID, r.PathValue("id"), response.RequestID(r)); err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	response.JSON(w, r, http.StatusOK, map[string]string{"status": string(ordersdomain.OrderStatusDelivered)})
}
