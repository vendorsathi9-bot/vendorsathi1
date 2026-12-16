package reports

import (
	"context"
	"database/sql"
	"time"
)

// All report queries bind the vendor resolved from the authenticated owner.
// Monetary values are returned in paise to avoid floating point rounding.
type Service struct{ DB *sql.DB }
type Summary struct {
	Period           string    `json:"period"`
	Timezone         string    `json:"timezone"`
	From             time.Time `json:"from"`
	To               time.Time `json:"to"`
	Orders           int64     `json:"orders"`
	CompletedOrders  int64     `json:"completed_orders"`
	GrossSalesPaise  int64     `json:"gross_sales_paise"`
	CommissionPaise  int64     `json:"commission_paise"`
	NetSalesPaise    int64     `json:"net_sales_paise"`
	OutstandingPaise int64     `json:"outstanding_paise"`
	CashPaid         int64     `json:"cash_paid"`
	UPIPaid          int64     `json:"upi_paid"`
	UdhaarPaid       int64     `json:"udhaar_paid"`
}
type Product struct {
	ProductID  string `json:"product_id"`
	Name       string `json:"name"`
	Quantity   int64  `json:"quantity"`
	SalesPaise int64  `json:"sales_paise"`
}

func Window(now time.Time, period string) (time.Time, time.Time, bool) {
	loc := time.FixedZone("IST", 5*3600+30*60)
	n := now.In(loc)
	y, m, d := n.Date()
	start := time.Date(y, m, d, 0, 0, 0, 0, loc)
	switch period {
	case "daily":
		return start, start.AddDate(0, 0, 1), true
	case "weekly":
		start = start.AddDate(0, 0, -((int(n.Weekday()) + 6) % 7))
		return start, start.AddDate(0, 0, 7), true
	case "monthly":
		start = time.Date(y, m, 1, 0, 0, 0, 0, loc)
		return start, start.AddDate(0, 1, 0), true
	default:
		return time.Time{}, time.Time{}, false
	}
}
func (s *Service) Summary(ctx context.Context, vendorID, period string, now time.Time) (Summary, error) {
	from, to, _ := Window(now, period)
	result := Summary{Period: period, Timezone: "Asia/Kolkata", From: from, To: to}
	err := s.DB.QueryRowContext(ctx, `SELECT
 COUNT(*) FILTER (WHERE created_at >= $2 AND created_at < $3),
 COUNT(*) FILTER (WHERE order_status='delivered' AND completed_at >= $2 AND completed_at < $3),
 COALESCE(SUM((total*100)::bigint) FILTER (WHERE order_status='delivered' AND completed_at >= $2 AND completed_at < $3),0),
 COALESCE(SUM((commission_amount*100)::bigint) FILTER (WHERE order_status='delivered' AND completed_at >= $2 AND completed_at < $3),0),
 COUNT(*) FILTER (WHERE payment_method='cash' AND payment_status='paid' AND created_at >= $2 AND created_at < $3),
 COUNT(*) FILTER (WHERE payment_method='upi' AND payment_status='paid' AND created_at >= $2 AND created_at < $3),
 COUNT(*) FILTER (WHERE payment_method='udhaar' AND payment_status='paid' AND created_at >= $2 AND created_at < $3)
 FROM orders WHERE vendor_id=$1 AND ((created_at >= $2 AND created_at < $3) OR (completed_at >= $2 AND completed_at < $3))`, vendorID, from, to).Scan(
		&result.Orders, &result.CompletedOrders, &result.GrossSalesPaise, &result.CommissionPaise, &result.CashPaid, &result.UPIPaid, &result.UdhaarPaid)
	if err != nil {
		return result, err
	}
	result.NetSalesPaise = result.GrossSalesPaise - result.CommissionPaise
	err = s.DB.QueryRowContext(ctx, `SELECT COALESCE(SUM((outstanding_balance*100)::bigint),0) FROM vendor_customer_credit WHERE vendor_id=$1`, vendorID).Scan(&result.OutstandingPaise)
	return result, err
}
func (s *Service) Products(ctx context.Context, vendorID string, from, to time.Time) ([]Product, error) {
	rows, err := s.DB.QueryContext(ctx, `SELECT oi.product_id::text,oi.product_name_snapshot,
 SUM(oi.quantity)::bigint,SUM((oi.line_total*100)::bigint)::bigint
 FROM order_items oi JOIN orders o ON o.id=oi.order_id
 WHERE o.vendor_id=$1 AND o.completed_at >= $2 AND o.completed_at < $3
 AND o.order_status ='delivered'
 GROUP BY oi.product_id,oi.product_name_snapshot ORDER BY SUM(oi.quantity) DESC,oi.product_id LIMIT 50`, vendorID, from, to)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := []Product{}
	for rows.Next() {
		var p Product
		if err := rows.Scan(&p.ProductID, &p.Name, &p.Quantity, &p.SalesPaise); err != nil {
			return nil, err
		}
		result = append(result, p)
	}
	return result, rows.Err()
}
