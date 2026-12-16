package handlers

import (
	"database/sql"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	httpxerrors "github.com/vendorsaathi/vendorsaathi/backend/internal/httpx/errors"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/httpx/response"
)

type refundablePayment struct {
	ID            string    `json:"id"`
	OrderNumber   string    `json:"order_number"`
	AmountPaise   int64     `json:"amount_paise"`
	ReservedPaise int64     `json:"reserved_paise"`
	CreatedAt     time.Time `json:"created_at"`
}
type refundRecord struct {
	ID          string    `json:"id"`
	PaymentID   string    `json:"payment_id"`
	OrderNumber string    `json:"order_number"`
	AmountPaise int64     `json:"amount_paise"`
	Status      string    `json:"status"`
	Reason      string    `json:"reason"`
	CreatedAt   time.Time `json:"created_at"`
}

func (h *AdminHandler) RefundablePayments(w http.ResponseWriter, r *http.Request) {
	rows, err := h.DB.QueryContext(r.Context(), `SELECT p.id::text,o.order_number,(p.amount*100)::bigint,COALESCE((SELECT SUM((f.amount*100)::bigint) FROM refunds f WHERE f.payment_id=p.id AND f.status NOT IN ('failed','cancelled')),0),p.created_at FROM payments p JOIN orders o ON o.id=p.order_id WHERE p.method='upi' AND p.status='paid' AND p.provider_signature_verified=TRUE ORDER BY p.created_at DESC LIMIT 100`)
	if err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	defer rows.Close()
	items := []refundablePayment{}
	for rows.Next() {
		var x refundablePayment
		if err = rows.Scan(&x.ID, &x.OrderNumber, &x.AmountPaise, &x.ReservedPaise, &x.CreatedAt); err != nil {
			httpxerrors.Write(w, r, err)
			return
		}
		items = append(items, x)
	}
	if err = rows.Err(); err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	response.JSON(w, r, http.StatusOK, map[string]any{"payments": items})
}
func (h *AdminHandler) ListRefunds(w http.ResponseWriter, r *http.Request) {
	rows, err := h.DB.QueryContext(r.Context(), `SELECT f.id::text,f.payment_id::text,o.order_number,(f.amount*100)::bigint,f.status,COALESCE(f.reason,''),f.created_at FROM refunds f JOIN orders o ON o.id=f.order_id ORDER BY f.created_at DESC LIMIT 100`)
	if err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	defer rows.Close()
	items := []refundRecord{}
	for rows.Next() {
		var x refundRecord
		if err = rows.Scan(&x.ID, &x.PaymentID, &x.OrderNumber, &x.AmountPaise, &x.Status, &x.Reason, &x.CreatedAt); err != nil {
			httpxerrors.Write(w, r, err)
			return
		}
		items = append(items, x)
	}
	if err = rows.Err(); err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	response.JSON(w, r, http.StatusOK, map[string]any{"refunds": items})
}
func (h *AdminHandler) RequestRefund(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	var input struct {
		PaymentID   string `json:"payment_id"`
		AmountPaise int64  `json:"amount_paise"`
		Reason      string `json:"reason"`
	}
	if err := decodeJSON(r, &input); err != nil {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid request", nil, false)
		return
	}
	input.Reason = strings.TrimSpace(input.Reason)
	key := strings.TrimSpace(r.Header.Get("Idempotency-Key"))
	if key == "" || len(key) > 160 {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "Idempotency-Key header is required", nil, false)
		return
	}
	if !adminUUID.MatchString(input.PaymentID) || input.AmountPaise <= 0 || len(input.Reason) < 5 || len(input.Reason) > 1000 {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "Payment, positive amount and reason are required", nil, false)
		return
	}
	tx, err := h.DB.BeginTx(r.Context(), nil)
	if err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	defer tx.Rollback()
	var orderID, status, method string
	var verified bool
	var amount int64
	err = tx.QueryRowContext(r.Context(), `SELECT order_id::text,status,method,provider_signature_verified,(amount*100)::bigint FROM payments WHERE id=$1 FOR UPDATE`, input.PaymentID).Scan(&orderID, &status, &method, &verified, &amount)
	if err == sql.ErrNoRows {
		response.Error(w, r, http.StatusNotFound, "NOT_FOUND", "Payment not found", nil, false)
		return
	}
	if err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	var previousID, previousReason, previousStatus string
	var previousPayment string
	var previousAmount int64
	priorErr := tx.QueryRowContext(r.Context(), `SELECT id::text,payment_id::text,(amount*100)::bigint,COALESCE(reason,''),status FROM refunds WHERE admin_idempotency_key=$1`, key).Scan(&previousID, &previousPayment, &previousAmount, &previousReason, &previousStatus)
	if priorErr == nil {
		if previousPayment != input.PaymentID || previousAmount != input.AmountPaise || previousReason != input.Reason {
			response.Error(w, r, http.StatusConflict, "IDEMPOTENCY_CONFLICT", "Key was used for a different refund request", nil, false)
			return
		}
		response.JSON(w, r, http.StatusOK, map[string]any{"id": previousID, "status": previousStatus})
		return
	}
	if priorErr != sql.ErrNoRows {
		httpxerrors.Write(w, r, priorErr)
		return
	}
	if status != "paid" || method != "upi" || !verified {
		response.Error(w, r, http.StatusConflict, "REFUND_NOT_ELIGIBLE", "Only verified paid UPI payments can have refund decisions", nil, false)
		return
	}
	var reserved int64
	if err = tx.QueryRowContext(r.Context(), `SELECT COALESCE(SUM((amount*100)::bigint),0) FROM refunds WHERE payment_id=$1 AND status NOT IN ('failed','cancelled')`, input.PaymentID).Scan(&reserved); err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	if input.AmountPaise > amount-reserved {
		response.Error(w, r, http.StatusConflict, "REFUND_AMOUNT_EXCEEDED", "Refund amount exceeds remaining paid amount", nil, false)
		return
	}
	var id string
	if err = tx.QueryRowContext(r.Context(), `INSERT INTO refunds(payment_id,order_id,amount,status,reason,admin_actor_user_id,admin_idempotency_key) VALUES($1,$2,$3::numeric/100,'requested',$4,$5,$6) RETURNING id::text`, input.PaymentID, orderID, input.AmountPaise, input.Reason, user.ID, key).Scan(&id); err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" && pgErr.ConstraintName == "uq_refunds_admin_idempotency_key" {
			response.Error(w, r, http.StatusConflict, "IDEMPOTENCY_CONFLICT", "Key was used for another refund request", nil, false)
			return
		}
		httpxerrors.Write(w, r, err)
		return
	}
	if _, err = tx.ExecContext(r.Context(), `INSERT INTO audit_logs(actor_user_id,actor_type,action,entity_type,entity_id,after_data,reason,request_id) VALUES($1,'admin','refund.requested','refund',$2,jsonb_build_object('payment_id',$3::text,'amount_paise',$4::bigint,'status','requested'),$5,$6)`, user.ID, id, input.PaymentID, input.AmountPaise, input.Reason, response.RequestID(r)); err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	if err = tx.Commit(); err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	response.JSON(w, r, http.StatusCreated, map[string]any{"id": id, "status": "requested"})
}
