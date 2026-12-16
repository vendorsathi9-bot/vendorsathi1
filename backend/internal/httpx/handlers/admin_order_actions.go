package handlers

import (
	"database/sql"
	httpxerrors "github.com/vendorsaathi/vendorsaathi/backend/internal/httpx/errors"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/httpx/response"
	"net/http"
	"strings"
)

// CancelPlacedOrder is deliberately limited to placed orders. Later states may
// hold stock, provider payments or an active delivery and need their own
// coordinated exception workflow.
func (h *AdminHandler) CancelPlacedOrder(w http.ResponseWriter, r *http.Request) {
	actor, ok := currentUser(w, r)
	if !ok {
		return
	}
	var input struct {
		Reason string `json:"reason"`
	}
	if err := decodeJSON(r, &input); err != nil {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid request", nil, false)
		return
	}
	input.Reason = strings.TrimSpace(input.Reason)
	if !adminUUID.MatchString(r.PathValue("id")) {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid order id", nil, false)
		return
	}
	if len(input.Reason) < 5 || len(input.Reason) > 1000 {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "A reason is required", nil, false)
		return
	}
	tx, err := h.DB.BeginTx(r.Context(), nil)
	if err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	defer tx.Rollback()
	var status, method string
	var previousReason sql.NullString
	err = tx.QueryRowContext(r.Context(), `SELECT order_status,payment_method,cancellation_reason FROM orders WHERE id=$1 FOR UPDATE`, r.PathValue("id")).Scan(&status, &method, &previousReason)
	if err == sql.ErrNoRows {
		response.Error(w, r, http.StatusNotFound, "NOT_FOUND", "Order not found", nil, false)
		return
	}
	if err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	if status == "cancelled" && previousReason.Valid && previousReason.String == input.Reason {
		response.JSON(w, r, http.StatusOK, map[string]string{"status": "cancelled"})
		return
	}
	if status != "placed" {
		response.Error(w, r, http.StatusConflict, "INVALID_STATE_TRANSITION", "Only placed orders can be cancelled here", nil, false)
		return
	}
	paymentStatus := "not_needed"
	if method == "upi" {
		paymentStatus = "expired"
	}
	if method == "udhaar" {
		paymentStatus = "refunded"
		if err = reversePlacedCredit(r, tx, r.PathValue("id"), actor.ID); err != nil {
			httpxerrors.Write(w, r, err)
			return
		}
	}
	if _, err = tx.ExecContext(r.Context(), `UPDATE orders SET order_status='cancelled',payment_status=$2,cancelled_at=NOW(),cancellation_reason=$3,updated_at=NOW() WHERE id=$1`, r.PathValue("id"), paymentStatus, input.Reason); err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	if _, err = tx.ExecContext(r.Context(), `INSERT INTO order_status_events(order_id,from_status,to_status,actor_user_id,actor_type,reason) VALUES($1,'placed','cancelled',$2,'admin',$3)`, r.PathValue("id"), actor.ID, input.Reason); err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	if _, err = tx.ExecContext(r.Context(), `INSERT INTO audit_logs(actor_user_id,actor_type,action,entity_type,entity_id,before_data,after_data,reason,request_id) VALUES($1,'admin','order.cancelled','order',$2,jsonb_build_object('status','placed'),jsonb_build_object('status','cancelled'),$3,$4)`, actor.ID, r.PathValue("id"), input.Reason, response.RequestID(r)); err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	if err = tx.Commit(); err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	response.JSON(w, r, http.StatusOK, map[string]string{"status": "cancelled"})
}
func reversePlacedCredit(r *http.Request, tx *sql.Tx, orderID, actorID string) error {
	var account string
	var balance, amount int64
	err := tx.QueryRowContext(r.Context(), `SELECT vc.id::text,(vc.outstanding_balance*100)::bigint,(ct.amount*100)::bigint FROM credit_transactions ct JOIN vendor_customer_credit vc ON vc.id=ct.credit_account_id WHERE ct.order_id=$1 AND ct.transaction_type='credit' ORDER BY ct.created_at DESC LIMIT 1 FOR UPDATE OF vc`, orderID).Scan(&account, &balance, &amount)
	if err == sql.ErrNoRows {
		return httpxerrors.New(http.StatusConflict, "CREDIT_NOT_POSTED", "Credit posting is missing; manual reconciliation required")
	}
	if err != nil {
		return err
	}
	if balance < amount {
		return httpxerrors.New(http.StatusConflict, "CREDIT_BALANCE_CONFLICT", "Credit balance cannot be reversed automatically")
	}
	var existing bool
	if err = tx.QueryRowContext(r.Context(), `SELECT EXISTS(SELECT 1 FROM credit_transactions WHERE credit_account_id=$1 AND idempotency_key=$2)`, account, "admin-cancel:"+orderID).Scan(&existing); err != nil {
		return err
	}
	if existing {
		return httpxerrors.New(http.StatusConflict, "CREDIT_ALREADY_REVERSED", "Credit was already reversed")
	}
	if _, err = tx.ExecContext(r.Context(), `INSERT INTO credit_transactions(credit_account_id,order_id,transaction_type,amount,balance_after,actor_user_id,reference_type,reference_id,idempotency_key,note) VALUES($1,$2,'reversal',$3::numeric/100,$4::numeric/100,$5,'order',$2,$6,'admin cancellation')`, account, orderID, amount, balance-amount, actorID, "admin-cancel:"+orderID); err != nil {
		return err
	}
	_, err = tx.ExecContext(r.Context(), `UPDATE vendor_customer_credit SET outstanding_balance=$2::numeric/100,updated_at=NOW() WHERE id=$1`, account, balance-amount)
	return err
}
