package handlers

import (
	"database/sql"
	httpxerrors "github.com/vendorsaathi/vendorsaathi/backend/internal/httpx/errors"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/httpx/response"
	"net/http"
	"strings"
	"time"
)

type adminCustomer struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	Phone     string    `json:"phone"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
}

func (h *AdminHandler) ListCustomers(w http.ResponseWriter, r *http.Request) {
	limit, offset := adminPage(r)
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	status := strings.TrimSpace(r.URL.Query().Get("status"))
	if len(q) > 100 || (status != "" && status != "active" && status != "suspended") {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid filter", nil, false)
		return
	}
	rows, err := h.DB.QueryContext(r.Context(), `SELECT u.id::text,u.name,u.email::text,COALESCE(u.phone,''),u.status,u.created_at FROM users u WHERE EXISTS(SELECT 1 FROM user_roles ur JOIN roles role ON role.id=ur.role_id WHERE ur.user_id=u.id AND ur.revoked_at IS NULL AND role.code='customer') AND ($1='' OR u.status=$1) AND ($2='' OR u.name ILIKE '%' || $2 || '%' OR u.email::text ILIKE '%' || $2 || '%' OR u.phone ILIKE '%' || $2 || '%') ORDER BY u.created_at DESC,u.id DESC LIMIT $3 OFFSET $4`, status, q, limit+1, offset)
	if err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	defer rows.Close()
	items := []adminCustomer{}
	for rows.Next() {
		var x adminCustomer
		if err = rows.Scan(&x.ID, &x.Name, &x.Email, &x.Phone, &x.Status, &x.CreatedAt); err != nil {
			httpxerrors.Write(w, r, err)
			return
		}
		items = append(items, x)
	}
	if err = rows.Err(); err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	more := len(items) > limit
	if more {
		items = items[:limit]
	}
	response.JSON(w, r, http.StatusOK, map[string]any{"customers": items, "has_more": more})
}
func (h *AdminHandler) SetCustomerStatus(w http.ResponseWriter, r *http.Request) {
	actor, ok := currentUser(w, r)
	if !ok {
		return
	}
	var input struct {
		Status string `json:"status"`
		Reason string `json:"reason"`
	}
	if err := decodeJSON(r, &input); err != nil {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid request", nil, false)
		return
	}
	input.Reason = strings.TrimSpace(input.Reason)
	if !adminUUID.MatchString(r.PathValue("id")) {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid customer id", nil, false)
		return
	}
	if (input.Status != "active" && input.Status != "suspended") || len(input.Reason) < 5 || len(input.Reason) > 1000 {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "Valid status and reason are required", nil, false)
		return
	}
	tx, err := h.DB.BeginTx(r.Context(), nil)
	if err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	defer tx.Rollback()
	var before string
	err = tx.QueryRowContext(r.Context(), `SELECT u.status FROM users u WHERE u.id=$1 AND EXISTS(SELECT 1 FROM user_roles ur JOIN roles role ON role.id=ur.role_id WHERE ur.user_id=u.id AND ur.revoked_at IS NULL AND role.code='customer') AND NOT EXISTS(SELECT 1 FROM user_roles ur JOIN roles role ON role.id=ur.role_id WHERE ur.user_id=u.id AND ur.revoked_at IS NULL AND role.code='super_admin') FOR UPDATE`, r.PathValue("id")).Scan(&before)
	if err == sql.ErrNoRows {
		response.Error(w, r, http.StatusNotFound, "NOT_FOUND", "Customer not found", nil, false)
		return
	}
	if err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	if before == input.Status {
		response.JSON(w, r, http.StatusOK, map[string]string{"status": before})
		return
	}
	if _, err = tx.ExecContext(r.Context(), `UPDATE users SET status=$2,suspended_at=CASE WHEN $2='suspended' THEN NOW() ELSE NULL END,suspension_reason=CASE WHEN $2='suspended' THEN $3 ELSE NULL END,updated_at=NOW() WHERE id=$1`, r.PathValue("id"), input.Status, input.Reason); err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	if _, err = tx.ExecContext(r.Context(), `UPDATE user_sessions SET revoked_at=NOW() WHERE user_id=$1 AND revoked_at IS NULL`, r.PathValue("id")); err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	if _, err = tx.ExecContext(r.Context(), `INSERT INTO audit_logs(actor_user_id,actor_type,action,entity_type,entity_id,before_data,after_data,reason,request_id) VALUES($1,'admin','customer.status.updated','user',$2,jsonb_build_object('status',$3::text),jsonb_build_object('status',$4::text),$5,$6)`, actor.ID, r.PathValue("id"), before, input.Status, input.Reason, response.RequestID(r)); err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	if err = tx.Commit(); err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	response.JSON(w, r, http.StatusOK, map[string]string{"status": input.Status})
}
