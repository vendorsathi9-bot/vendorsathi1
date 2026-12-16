package handlers

import (
	httpxerrors "github.com/vendorsaathi/vendorsaathi/backend/internal/httpx/errors"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/httpx/response"
	"net/http"
	"time"
)

type platformReport struct {
	From                   time.Time `json:"from"`
	To                     time.Time `json:"to"`
	Timezone               string    `json:"timezone"`
	Orders                 int64     `json:"orders"`
	Completed              int64     `json:"completed"`
	Cancelled              int64     `json:"cancelled"`
	Failed                 int64     `json:"failed"`
	GrossPaise             int64     `json:"gross_paise"`
	CommissionPaise        int64     `json:"commission_paise"`
	UdhaarOutstandingPaise int64     `json:"udhaar_outstanding_paise"`
	AgentEarningsPaise     int64     `json:"agent_earnings_paise"`
	CashRecordedPaise      int64     `json:"cash_recorded_paise"`
	CashConfirmedPaise     int64     `json:"cash_confirmed_paise"`
}

func (h *AdminHandler) PlatformReport(w http.ResponseWriter, r *http.Request) {
	loc := time.FixedZone("IST", 5*3600+30*60)
	now := time.Now().In(loc)
	y, m, d := now.Date()
	from := time.Date(y, m, d, 0, 0, 0, 0, loc)
	to := from.AddDate(0, 0, 1)
	period := r.URL.Query().Get("period")
	switch period {
	case "", "daily":
		period = "daily"
	case "weekly":
		from = from.AddDate(0, 0, -((int(now.Weekday()) + 6) % 7))
		to = from.AddDate(0, 0, 7)
	case "monthly":
		from = time.Date(y, m, 1, 0, 0, 0, 0, loc)
		to = from.AddDate(0, 1, 0)
	default:
		response.Error(w, r, http.StatusBadRequest, "VALIDATION_ERROR", "period must be daily, weekly or monthly", nil, false)
		return
	}
	report := platformReport{From: from, To: to, Timezone: "Asia/Kolkata"}
	err := h.DB.QueryRowContext(r.Context(), `SELECT COUNT(*) FILTER (WHERE created_at >= $1 AND created_at < $2),COUNT(*) FILTER (WHERE order_status='delivered' AND completed_at >= $1 AND completed_at < $2),COUNT(*) FILTER (WHERE order_status='cancelled' AND cancelled_at >= $1 AND cancelled_at < $2),COUNT(*) FILTER (WHERE order_status='failed' AND failed_at >= $1 AND failed_at < $2),COALESCE(SUM((total*100)::bigint) FILTER (WHERE order_status='delivered' AND completed_at >= $1 AND completed_at < $2),0),COALESCE(SUM((commission_amount*100)::bigint) FILTER (WHERE order_status='delivered' AND completed_at >= $1 AND completed_at < $2),0) FROM orders`, from, to).Scan(&report.Orders, &report.Completed, &report.Cancelled, &report.Failed, &report.GrossPaise, &report.CommissionPaise)
	if err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	if err = h.DB.QueryRowContext(r.Context(), `SELECT COALESCE(SUM((outstanding_balance*100)::bigint),0) FROM vendor_customer_credit`).Scan(&report.UdhaarOutstandingPaise); err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	if err = h.DB.QueryRowContext(r.Context(), `SELECT COALESCE(SUM(amount_paise),0) FROM agent_earnings WHERE earned_at >= $1 AND earned_at < $2`, from, to).Scan(&report.AgentEarningsPaise); err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	if err = h.DB.QueryRowContext(r.Context(), `SELECT COALESCE(SUM((amount*100)::bigint) FILTER (WHERE status='recorded'),0),COALESCE(SUM((amount*100)::bigint) FILTER (WHERE status='confirmed'),0) FROM cash_handovers WHERE recorded_at >= $1 AND recorded_at < $2`, from, to).Scan(&report.CashRecordedPaise, &report.CashConfirmedPaise); err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	response.JSON(w, r, http.StatusOK, map[string]any{"period": period, "summary": report})
}
