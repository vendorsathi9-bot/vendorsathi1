package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"

	httpxerrors "github.com/vendorsaathi/vendorsaathi/backend/internal/httpx/errors"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/httpx/response"
)

type adminOrder struct {
	ID            string    `json:"id"`
	Number        string    `json:"order_number"`
	Vendor        string    `json:"vendor"`
	Customer      string    `json:"customer"`
	Status        string    `json:"order_status"`
	PaymentMethod string    `json:"payment_method"`
	PaymentStatus string    `json:"payment_status"`
	Fulfilment    string    `json:"fulfilment_type"`
	TotalPaise    int64     `json:"total_paise"`
	CreatedAt     time.Time `json:"created_at"`
}

type adminAudit struct {
	ID         string          `json:"id"`
	Actor      string          `json:"actor"`
	Action     string          `json:"action"`
	EntityType string          `json:"entity_type"`
	EntityID   string          `json:"entity_id"`
	Reason     string          `json:"reason"`
	Before     json.RawMessage `json:"before,omitempty"`
	After      json.RawMessage `json:"after,omitempty"`
	CreatedAt  time.Time       `json:"created_at"`
}

func adminPage(r *http.Request) (int, int) {
	limit, err := strconv.Atoi(r.URL.Query().Get("limit"))
	if err != nil || limit < 1 {
		limit = 25
	}
	if limit > 100 {
		limit = 100
	}
	offset, err := strconv.Atoi(r.URL.Query().Get("offset"))
	if err != nil || offset < 0 {
		offset = 0
	}
	if offset > 100000 {
		offset = 100000
	}
	return limit, offset
}

func (h *AdminHandler) ListOrders(w http.ResponseWriter, r *http.Request) {
	if h.DB == nil {
		httpxerrors.Write(w, r, sql.ErrConnDone)
		return
	}
	limit, offset := adminPage(r)
	status := strings.TrimSpace(r.URL.Query().Get("status"))
	search := strings.TrimSpace(r.URL.Query().Get("q"))
	if len(search) > 100 {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "Search is too long", nil, false)
		return
	}
	rows, err := h.DB.QueryContext(r.Context(), `SELECT o.id::text,o.order_number,v.business_name,u.name,o.order_status,o.payment_method,o.payment_status,o.fulfilment_type,(o.total*100)::bigint,o.created_at
 FROM orders o JOIN vendors v ON v.id=o.vendor_id JOIN users u ON u.id=o.customer_user_id
 WHERE ($1='' OR o.order_status=$1) AND ($2='' OR o.order_number ILIKE '%' || $2 || '%' OR v.business_name ILIKE '%' || $2 || '%')
 ORDER BY o.created_at DESC,o.id DESC LIMIT $3 OFFSET $4`, status, search, limit+1, offset)
	if err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	defer rows.Close()
	orders := []adminOrder{}
	for rows.Next() {
		var o adminOrder
		if err = rows.Scan(&o.ID, &o.Number, &o.Vendor, &o.Customer, &o.Status, &o.PaymentMethod, &o.PaymentStatus, &o.Fulfilment, &o.TotalPaise, &o.CreatedAt); err != nil {
			httpxerrors.Write(w, r, err)
			return
		}
		orders = append(orders, o)
	}
	if err = rows.Err(); err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	more := len(orders) > limit
	if more {
		orders = orders[:limit]
	}
	response.JSON(w, r, http.StatusOK, map[string]any{"orders": orders, "has_more": more})
}

func (h *AdminHandler) ListAudit(w http.ResponseWriter, r *http.Request) {
	if h.DB == nil {
		httpxerrors.Write(w, r, sql.ErrConnDone)
		return
	}
	limit, offset := adminPage(r)
	action := strings.TrimSpace(r.URL.Query().Get("action"))
	entity := strings.TrimSpace(r.URL.Query().Get("entity_type"))
	if len(action) > 120 || len(entity) > 100 {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "Filter is too long", nil, false)
		return
	}
	rows, err := h.DB.QueryContext(r.Context(), `SELECT id::text,COALESCE(actor_user_id::text,actor_type),action,entity_type,COALESCE(entity_id::text,''),COALESCE(reason,''),before_data,after_data,created_at FROM audit_logs
 WHERE actor_type='admin' AND ($1='' OR action ILIKE '%' || $1 || '%') AND ($2='' OR entity_type=$2)
 ORDER BY created_at DESC,id DESC LIMIT $3 OFFSET $4`, action, entity, limit+1, offset)
	if err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	defer rows.Close()
	events := []adminAudit{}
	for rows.Next() {
		var e adminAudit
		var before, after []byte
		if err = rows.Scan(&e.ID, &e.Actor, &e.Action, &e.EntityType, &e.EntityID, &e.Reason, &before, &after, &e.CreatedAt); err != nil {
			httpxerrors.Write(w, r, err)
			return
		}
		e.Before = json.RawMessage(before)
		e.After = json.RawMessage(after)
		events = append(events, e)
	}
	if err = rows.Err(); err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	more := len(events) > limit
	if more {
		events = events[:limit]
	}
	response.JSON(w, r, http.StatusOK, map[string]any{"events": events, "has_more": more})
}

type adminOrderItem struct {
	Name           string `json:"name"`
	Variant        string `json:"variant"`
	Quantity       int    `json:"quantity"`
	LineTotalPaise int64  `json:"line_total_paise"`
}
type adminPayment struct {
	Method      string    `json:"method"`
	Status      string    `json:"status"`
	AmountPaise int64     `json:"amount_paise"`
	CreatedAt   time.Time `json:"created_at"`
}
type adminOrderEvent struct {
	From      string    `json:"from"`
	To        string    `json:"to"`
	Actor     string    `json:"actor"`
	Reason    string    `json:"reason"`
	CreatedAt time.Time `json:"created_at"`
}

func (h *AdminHandler) OrderDetail(w http.ResponseWriter, r *http.Request) {
	if h.DB == nil {
		httpxerrors.Write(w, r, sql.ErrConnDone)
		return
	}
	id := r.PathValue("id")
	if !adminUUID.MatchString(id) {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid order id", nil, false)
		return
	}
	var o adminOrder
	err := h.DB.QueryRowContext(r.Context(), `SELECT o.id::text,o.order_number,v.business_name,u.name,o.order_status,o.payment_method,o.payment_status,o.fulfilment_type,(o.total*100)::bigint,o.created_at FROM orders o JOIN vendors v ON v.id=o.vendor_id JOIN users u ON u.id=o.customer_user_id WHERE o.id=$1`, id).Scan(&o.ID, &o.Number, &o.Vendor, &o.Customer, &o.Status, &o.PaymentMethod, &o.PaymentStatus, &o.Fulfilment, &o.TotalPaise, &o.CreatedAt)
	if err == sql.ErrNoRows {
		response.Error(w, r, http.StatusNotFound, "NOT_FOUND", "Order not found", nil, false)
		return
	}
	if err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	items := []adminOrderItem{}
	payments := []adminPayment{}
	events := []adminOrderEvent{}
	rows, err := h.DB.QueryContext(r.Context(), `SELECT product_name_snapshot,COALESCE(variant_label_snapshot,''),quantity,(line_total*100)::bigint FROM order_items WHERE order_id=$1 ORDER BY created_at,id`, id)
	if err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	for rows.Next() {
		var x adminOrderItem
		if err = rows.Scan(&x.Name, &x.Variant, &x.Quantity, &x.LineTotalPaise); err != nil {
			break
		}
		items = append(items, x)
	}
	if err == nil {
		err = rows.Err()
	}
	rows.Close()
	if err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	rows, err = h.DB.QueryContext(r.Context(), `SELECT method,status,(amount*100)::bigint,created_at FROM payments WHERE order_id=$1 ORDER BY created_at,id`, id)
	if err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	for rows.Next() {
		var x adminPayment
		if err = rows.Scan(&x.Method, &x.Status, &x.AmountPaise, &x.CreatedAt); err != nil {
			break
		}
		payments = append(payments, x)
	}
	if err == nil {
		err = rows.Err()
	}
	rows.Close()
	if err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	rows, err = h.DB.QueryContext(r.Context(), `SELECT COALESCE(from_status,''),to_status,actor_type,COALESCE(reason,''),created_at FROM order_status_events WHERE order_id=$1 ORDER BY created_at,id`, id)
	if err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	for rows.Next() {
		var x adminOrderEvent
		if err = rows.Scan(&x.From, &x.To, &x.Actor, &x.Reason, &x.CreatedAt); err != nil {
			break
		}
		events = append(events, x)
	}
	if err == nil {
		err = rows.Err()
	}
	rows.Close()
	if err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	response.JSON(w, r, http.StatusOK, map[string]any{"order": o, "items": items, "payments": payments, "events": events})
}
