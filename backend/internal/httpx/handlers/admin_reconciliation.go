package handlers

import (
	httpxerrors "github.com/vendorsaathi/vendorsaathi/backend/internal/httpx/errors"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/httpx/response"
	"net/http"
)

type reconciliation struct {
	CreditBalanceMismatches int64 `json:"credit_balance_mismatches"`
	PaidUPIMismatches       int64 `json:"paid_upi_mismatches"`
	CommissionMismatches    int64 `json:"commission_mismatches"`
	PayoutBatchMismatches   int64 `json:"payout_batch_mismatches"`
	CashHandoverMismatches  int64 `json:"cash_handover_mismatches"`
}

func (h *AdminHandler) Reconciliation(w http.ResponseWriter, r *http.Request) {
	x := reconciliation{}
	queries := []struct {
		query string
		dest  *int64
	}{
		{`SELECT COUNT(*) FROM (SELECT vc.id FROM vendor_customer_credit vc LEFT JOIN credit_transactions ct ON ct.credit_account_id=vc.id GROUP BY vc.id,vc.outstanding_balance HAVING (vc.outstanding_balance*100)::bigint <> COALESCE(SUM(CASE ct.transaction_type WHEN 'credit' THEN (ct.amount*100)::bigint WHEN 'repayment' THEN -(ct.amount*100)::bigint WHEN 'reversal' THEN -(ct.amount*100)::bigint ELSE 0 END),0)) mismatch`, &x.CreditBalanceMismatches},
		{`SELECT COUNT(*) FROM orders o WHERE (o.payment_method='upi' AND o.payment_status='paid' AND NOT EXISTS(SELECT 1 FROM payments p WHERE p.order_id=o.id AND p.status='paid' AND p.provider_signature_verified=TRUE AND p.amount=o.total)) OR (o.payment_method='upi' AND o.payment_status NOT IN ('paid','refunded') AND EXISTS(SELECT 1 FROM payments p WHERE p.order_id=o.id AND p.status='paid'))`, &x.PaidUPIMismatches},
		{`SELECT COUNT(*) FROM orders WHERE order_status='delivered' AND (commission_amount*100)::bigint <> ROUND((CASE commission_basis_snapshot WHEN 'total_order_amount' THEN total ELSE subtotal END)*100*commission_rate_snapshot)::bigint`, &x.CommissionMismatches},
		{`SELECT COUNT(*) FROM payout_batches b WHERE b.status<>'cancelled' AND b.total_paise <> COALESCE((SELECT SUM(e.amount_paise) FROM agent_earnings e WHERE e.payout_batch_id=b.id),0)`, &x.PayoutBatchMismatches},
		{`SELECT COUNT(*) FROM cash_handovers ch JOIN delivery_requests dr ON dr.id=ch.request_id JOIN orders o ON o.id=dr.order_id WHERE o.payment_method<>'cash' OR ch.amount<>o.total OR (ch.status='confirmed' AND o.payment_status<>'paid')`, &x.CashHandoverMismatches},
	}
	for _, q := range queries {
		if err := h.DB.QueryRowContext(r.Context(), q.query).Scan(q.dest); err != nil {
			httpxerrors.Write(w, r, err)
			return
		}
	}
	response.JSON(w, r, http.StatusOK, map[string]any{"reconciliation": x})
}
