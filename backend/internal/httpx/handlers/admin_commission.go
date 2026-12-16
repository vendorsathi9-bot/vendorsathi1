package handlers

import (
	"net/http"
	"strings"

	httpxerrors "github.com/vendorsaathi/vendorsaathi/backend/internal/httpx/errors"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/httpx/response"
)

type commissionSettings struct {
	Basis           string `json:"basis"`
	RateBasisPoints int    `json:"rate_basis_points"`
}

func (h *AdminHandler) GetCommission(w http.ResponseWriter, r *http.Request) {
	var value commissionSettings
	if err := h.DB.QueryRowContext(r.Context(), `SELECT basis,rate_basis_points FROM commission_settings WHERE id=TRUE`).Scan(&value.Basis, &value.RateBasisPoints); err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	response.JSON(w, r, http.StatusOK, map[string]any{"settings": value})
}
func (h *AdminHandler) SetCommission(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	var value commissionSettings
	if err := decodeJSON(r, &value); err != nil {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid request", nil, false)
		return
	}
	value.Basis = strings.TrimSpace(value.Basis)
	if (value.Basis != "order_subtotal" && value.Basis != "total_order_amount") || value.RateBasisPoints < 0 || value.RateBasisPoints > 10000 {
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid commission basis or rate", nil, false)
		return
	}
	tx, err := h.DB.BeginTx(r.Context(), nil)
	if err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	defer tx.Rollback()
	var before commissionSettings
	if err = tx.QueryRowContext(r.Context(), `SELECT basis,rate_basis_points FROM commission_settings WHERE id=TRUE FOR UPDATE`).Scan(&before.Basis, &before.RateBasisPoints); err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	if _, err = tx.ExecContext(r.Context(), `UPDATE commission_settings SET basis=$1,rate_basis_points=$2,updated_by=$3,updated_at=NOW() WHERE id=TRUE`, value.Basis, value.RateBasisPoints, user.ID); err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	if _, err = tx.ExecContext(r.Context(), `INSERT INTO audit_logs(actor_user_id,actor_type,action,entity_type,before_data,after_data,request_id) VALUES($1,'admin','commission.settings.updated','commission_settings',jsonb_build_object('basis',$2::text,'rate_basis_points',$3::integer),jsonb_build_object('basis',$4::text,'rate_basis_points',$5::integer),$6)`, user.ID, before.Basis, before.RateBasisPoints, value.Basis, value.RateBasisPoints, response.RequestID(r)); err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	if err = tx.Commit(); err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	response.JSON(w, r, http.StatusOK, map[string]any{"settings": value})
}
