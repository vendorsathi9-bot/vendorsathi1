package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/vendorsaathi/vendorsaathi/backend/internal/earnings"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/orders/domain"
)

type PostgresRepository struct {
	DB *sql.DB
}

func NewPostgresRepository(db *sql.DB) *PostgresRepository {
	return &PostgresRepository{DB: db}
}

func (r *PostgresRepository) CreateOrder(ctx context.Context, order *domain.Order, items []domain.OrderItem, idempotencyKey string) error {
	tx, err := r.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// Insert order
	const orderQ = `
		INSERT INTO orders (id, order_number, customer_user_id, vendor_id, fulfilment_type, order_status, payment_method, payment_status,
			subtotal, delivery_fee, pickup_fee, commission_basis_snapshot, commission_rate_snapshot, commission_amount, total, currency,
			vendor_response_expires_at, payment_expires_at, delivery_distance_metres, delivery_address_snapshot, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, ($9::numeric/100), ($10::numeric/100), ($11::numeric/100), $12, $13, ($14::numeric/100), ($15::numeric/100), $16, $17, $18, $19, $20, NOW(), NOW())
	`
	_, err = tx.ExecContext(ctx, orderQ,
		order.ID, order.OrderNumber, order.CustomerUserID, order.VendorID,
		order.FulfilmentType, order.OrderStatus, order.PaymentMethod, order.PaymentStatus,
		order.Subtotal.Paise, order.DeliveryFee.Paise, order.PickupFee.Paise,
		order.CommissionBasisSnapshot, order.CommissionRateSnapshot, order.CommissionAmount.Paise, order.Total.Paise,
		order.Currency, order.VendorResponseExpiresAt, order.PaymentExpiresAt,
		func() any {
			if order.FulfilmentType == domain.FulfilmentDelivery {
				return order.DeliveryDistanceMetres
			}
			return nil
		}(),
		func() any {
			if len(order.DeliveryAddressSnapshot) > 0 {
				return string(order.DeliveryAddressSnapshot)
			}
			return nil
		}(),
	)
	if err != nil {
		return fmt.Errorf("insert order: %w", err)
	}

	// Reserve the idempotency key inside the same transaction as the order. A
	// duplicate key aborts before any order row is written.
	if idempotencyKey != "" {
		res, err := tx.ExecContext(ctx, `INSERT INTO order_idempotency (idempotency_key, order_id) VALUES ($1, $2) ON CONFLICT (idempotency_key) DO NOTHING`, idempotencyKey, order.ID)
		if err != nil {
			return err
		}
		n, err := res.RowsAffected()
		if err != nil {
			return err
		}
		if n == 0 {
			return ErrDuplicateIdempotency
		}
	}

	// Insert order items
	const itemQ = `
		INSERT INTO order_items (id, order_id, vendor_id, product_id, variant_id, product_name_snapshot, variant_label_snapshot, unit_price_snapshot, quantity, line_total, currency, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, ($8::numeric/100), $9, ($10::numeric/100), $11, NOW())
	`
	for _, item := range items {
		_, err = tx.ExecContext(ctx, itemQ,
			item.ID, item.OrderID, order.VendorID, item.ProductID, item.VariantID,
			item.ProductNameSnapshot, item.VariantLabelSnapshot,
			item.UnitPriceSnapshot.Paise, item.Quantity, item.LineTotal.Paise, order.Currency,
		)
		if err != nil {
			return fmt.Errorf("insert order item: %w", err)
		}
	}

	// Record initial status event
	const eventQ = `
		INSERT INTO order_status_events (id, order_id, from_status, to_status, actor_user_id, actor_type, reason, created_at)
		VALUES (gen_random_uuid(), $1, NULL, $2, $3, 'system', 'Order placed', NOW())
	`
	_, err = tx.ExecContext(ctx, eventQ, order.ID, order.OrderStatus, order.CustomerUserID)
	if err != nil {
		return fmt.Errorf("insert status event: %w", err)
	}

	return tx.Commit()
}

func (r *PostgresRepository) GetOrder(ctx context.Context, id string) (*domain.Order, []domain.OrderItem, error) {
	const q = `
		SELECT id, order_number, customer_user_id, vendor_id, fulfilment_type, order_status, payment_method, payment_status,
			(subtotal*100)::bigint, (delivery_fee*100)::bigint, (pickup_fee*100)::bigint, commission_basis_snapshot, commission_rate_snapshot, (commission_amount*100)::bigint, (total*100)::bigint, currency,
			vendor_response_expires_at, payment_expires_at, accepted_at, rejected_at, ready_at, completed_at, cancelled_at, failed_at,
			cancellation_reason, created_at, updated_at
		FROM orders WHERE id = $1
	`
	var o domain.Order
	var subtotal, deliveryFee, pickupFee, commissionAmount, total int64
	err := r.DB.QueryRowContext(ctx, q, id).Scan(
		&o.ID, &o.OrderNumber, &o.CustomerUserID, &o.VendorID,
		&o.FulfilmentType, &o.OrderStatus, &o.PaymentMethod, &o.PaymentStatus,
		&subtotal, &deliveryFee, &pickupFee,
		&o.CommissionBasisSnapshot, &o.CommissionRateSnapshot, &commissionAmount, &total,
		&o.Currency,
		&o.VendorResponseExpiresAt, &o.PaymentExpiresAt,
		&o.AcceptedAt, &o.RejectedAt, &o.ReadyAt, &o.CompletedAt, &o.CancelledAt, &o.FailedAt,
		&o.CancellationReason,
		&o.CreatedAt, &o.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil, ErrOrderNotFound
		}
		return nil, nil, err
	}
	o.Subtotal = domain.NewMoney(subtotal)
	o.DeliveryFee = domain.NewMoney(deliveryFee)
	o.PickupFee = domain.NewMoney(pickupFee)
	o.CommissionAmount = domain.NewMoney(commissionAmount)
	o.Total = domain.NewMoney(total)

	items, err := r.GetOrderItems(ctx, id)
	if err != nil {
		return nil, nil, err
	}
	return &o, items, nil
}

func (r *PostgresRepository) GetOrderByNumber(ctx context.Context, number string) (*domain.Order, []domain.OrderItem, error) {
	const q = `SELECT id FROM orders WHERE order_number = $1`
	var id string
	err := r.DB.QueryRowContext(ctx, q, number).Scan(&id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil, ErrOrderNotFound
		}
		return nil, nil, err
	}
	return r.GetOrder(ctx, id)
}

func (r *PostgresRepository) UpdateOrderStatus(ctx context.Context, id string, newStatus domain.OrderStatus, actorUserID string, actorType string, reason *string) error {
	tx, err := r.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// Get current status for event
	var currentStatus string
	err = tx.QueryRowContext(ctx, `SELECT order_status FROM orders WHERE id = $1 FOR UPDATE`, id).Scan(&currentStatus)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrOrderNotFound
		}
		return err
	}

	// Validate transition
	if !domain.ValidOrderTransition(domain.OrderStatus(currentStatus), newStatus) {
		return fmt.Errorf("invalid order status transition: %s -> %s", currentStatus, newStatus)
	}

	// Build update query with timestamp fields
	setClauses := []string{"order_status = $2", "updated_at = NOW()"}
	args := []any{id, newStatus}
	argIdx := 3

	switch newStatus {
	case domain.OrderStatusAccepted:
		setClauses = append(setClauses, fmt.Sprintf("accepted_at = $%d", argIdx))
		args = append(args, time.Now())
		argIdx++
	case domain.OrderStatusRejected:
		setClauses = append(setClauses, fmt.Sprintf("rejected_at = $%d", argIdx))
		args = append(args, time.Now())
		argIdx++
		if reason != nil {
			setClauses = append(setClauses, fmt.Sprintf("cancellation_reason = $%d", argIdx))
			args = append(args, *reason)
			argIdx++
		}
	case domain.OrderStatusTimedOut:
		setClauses = append(setClauses, fmt.Sprintf("cancelled_at = $%d", argIdx))
		args = append(args, time.Now())
		argIdx++
	case domain.OrderStatusReady:
		setClauses = append(setClauses, fmt.Sprintf("ready_at = $%d", argIdx))
		args = append(args, time.Now())
		argIdx++
	case domain.OrderStatusDelivered:
		setClauses = append(setClauses, fmt.Sprintf("completed_at = $%d", argIdx))
		args = append(args, time.Now())
		argIdx++
	case domain.OrderStatusFailed:
		setClauses = append(setClauses, fmt.Sprintf("failed_at = $%d", argIdx))
		args = append(args, time.Now())
		argIdx++
	case domain.OrderStatusCancelled:
		setClauses = append(setClauses, fmt.Sprintf("cancelled_at = $%d", argIdx))
		args = append(args, time.Now())
		argIdx++
		if reason != nil {
			setClauses = append(setClauses, fmt.Sprintf("cancellation_reason = $%d", argIdx))
			args = append(args, *reason)
			argIdx++
		}
	}

	query := fmt.Sprintf(`UPDATE orders SET %s WHERE id = $1`, strings.Join(setClauses, ", "))
	if _, err = tx.ExecContext(ctx, query, args...); err != nil {
		return err
	}

	// Record status event
	const eventQ = `
		INSERT INTO order_status_events (id, order_id, from_status, to_status, actor_user_id, actor_type, reason, created_at)
		VALUES (gen_random_uuid(), $1, $2, $3, $4, $5, $6, NOW())
	`
	// System transitions have no human actor; the column is a UUID FK, so a
	// literal "system" would be an invalid uuid.
	var actor any
	if actorUserID != "" && actorUserID != "system" {
		actor = actorUserID
	}
	_, err = tx.ExecContext(ctx, eventQ, id, currentStatus, newStatus, actor, actorType, reason)
	if err != nil {
		return err
	}

	return tx.Commit()
}

func (r *PostgresRepository) UpdateOrderPaymentStatus(ctx context.Context, id string, paymentStatus domain.PaymentStatus) error {
	const q = `UPDATE orders SET payment_status = $2, updated_at = NOW() WHERE id = $1`
	_, err := r.DB.ExecContext(ctx, q, id, paymentStatus)
	return err
}

func (r *PostgresRepository) SetOrderVendorResponseDeadline(ctx context.Context, id string, expiresAt time.Time) error {
	const q = `UPDATE orders SET vendor_response_expires_at = $2, updated_at = NOW() WHERE id = $1`
	_, err := r.DB.ExecContext(ctx, q, id, expiresAt)
	return err
}

func (r *PostgresRepository) SetOrderPaymentDeadline(ctx context.Context, id string, expiresAt time.Time) error {
	const q = `UPDATE orders SET payment_expires_at = $2, updated_at = NOW() WHERE id = $1`
	_, err := r.DB.ExecContext(ctx, q, id, expiresAt)
	return err
}

func (r *PostgresRepository) ListCustomerOrders(ctx context.Context, customerUserID string, limit int, cursor string) ([]domain.Order, string, error) {
	where := []string{"customer_user_id = $1"}
	args := []any{customerUserID}
	argIdx := 2

	if cursor != "" {
		where = append(where, fmt.Sprintf("created_at < $%d", argIdx))
		args = append(args, cursor)
		argIdx++
	}

	whereClause := strings.Join(where, " AND ")
	query := fmt.Sprintf(`
		SELECT id, order_number, customer_user_id, vendor_id, fulfilment_type, order_status, payment_method, payment_status,
			(subtotal*100)::bigint, (delivery_fee*100)::bigint, (pickup_fee*100)::bigint, commission_basis_snapshot, commission_rate_snapshot, (commission_amount*100)::bigint, (total*100)::bigint, currency,
			vendor_response_expires_at, payment_expires_at, accepted_at, rejected_at, ready_at, completed_at, cancelled_at, failed_at,
			cancellation_reason, created_at, updated_at
		FROM orders
		WHERE %s
		ORDER BY created_at DESC
		LIMIT $%d
	`, whereClause, argIdx)

	if limit <= 0 || limit > 50 {
		limit = 20
	}
	args = append(args, limit)

	rows, err := r.DB.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, "", err
	}
	defer rows.Close()

	orders, err := r.scanOrderRows(rows)
	if err != nil {
		return nil, "", err
	}

	nextCursor := ""
	if len(orders) == limit && len(orders) > 0 {
		nextCursor = orders[len(orders)-1].CreatedAt.Format(time.RFC3339)
	}

	return orders, nextCursor, nil
}

func (r *PostgresRepository) ListVendorOrders(ctx context.Context, vendorID string, status *domain.OrderStatus, limit int, cursor string) ([]domain.Order, string, error) {
	where := []string{"vendor_id = $1"}
	args := []any{vendorID}
	argIdx := 2

	if status != nil {
		where = append(where, fmt.Sprintf("order_status = $%d", argIdx))
		args = append(args, *status)
		argIdx++
	}

	if cursor != "" {
		where = append(where, fmt.Sprintf("created_at < $%d", argIdx))
		args = append(args, cursor)
		argIdx++
	}

	whereClause := strings.Join(where, " AND ")
	query := fmt.Sprintf(`
		SELECT id, order_number, customer_user_id, vendor_id, fulfilment_type, order_status, payment_method, payment_status,
			(subtotal*100)::bigint, (delivery_fee*100)::bigint, (pickup_fee*100)::bigint, commission_basis_snapshot, commission_rate_snapshot, (commission_amount*100)::bigint, (total*100)::bigint, currency,
			vendor_response_expires_at, payment_expires_at, accepted_at, rejected_at, ready_at, completed_at, cancelled_at, failed_at,
			cancellation_reason, created_at, updated_at
		FROM orders
		WHERE %s
		ORDER BY created_at DESC
		LIMIT $%d
	`, whereClause, argIdx)

	if limit <= 0 || limit > 50 {
		limit = 20
	}
	args = append(args, limit)

	rows, err := r.DB.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, "", err
	}
	defer rows.Close()

	orders, err := r.scanOrderRows(rows)
	if err != nil {
		return nil, "", err
	}

	nextCursor := ""
	if len(orders) == limit && len(orders) > 0 {
		nextCursor = orders[len(orders)-1].CreatedAt.Format(time.RFC3339)
	}

	return orders, nextCursor, nil
}

func (r *PostgresRepository) scanOrderRows(rows *sql.Rows) ([]domain.Order, error) {
	var orders []domain.Order
	for rows.Next() {
		var o domain.Order
		var subtotal, deliveryFee, pickupFee, commissionAmount, total int64
		err := rows.Scan(
			&o.ID, &o.OrderNumber, &o.CustomerUserID, &o.VendorID,
			&o.FulfilmentType, &o.OrderStatus, &o.PaymentMethod, &o.PaymentStatus,
			&subtotal, &deliveryFee, &pickupFee,
			&o.CommissionBasisSnapshot, &o.CommissionRateSnapshot, &commissionAmount, &total,
			&o.Currency,
			&o.VendorResponseExpiresAt, &o.PaymentExpiresAt,
			&o.AcceptedAt, &o.RejectedAt, &o.ReadyAt, &o.CompletedAt, &o.CancelledAt, &o.FailedAt,
			&o.CancellationReason,
			&o.CreatedAt, &o.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		o.Subtotal = domain.NewMoney(subtotal)
		o.DeliveryFee = domain.NewMoney(deliveryFee)
		o.PickupFee = domain.NewMoney(pickupFee)
		o.CommissionAmount = domain.NewMoney(commissionAmount)
		o.Total = domain.NewMoney(total)
		orders = append(orders, o)
	}
	return orders, rows.Err()
}

func (r *PostgresRepository) RecordStatusEvent(ctx context.Context, event *domain.OrderStatusEvent) error {
	const q = `
		INSERT INTO order_status_events (id, order_id, from_status, to_status, actor_user_id, actor_type, reason, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`
	_, err := r.DB.ExecContext(ctx, q,
		event.ID, event.OrderID, event.FromStatus, event.ToStatus,
		event.ActorUserID, event.ActorType, event.Reason, event.CreatedAt,
	)
	return err
}

func (r *PostgresRepository) GetStatusEvents(ctx context.Context, orderID string) ([]domain.OrderStatusEvent, error) {
	const q = `SELECT id, order_id, from_status, to_status, actor_user_id, actor_type, reason, created_at FROM order_status_events WHERE order_id = $1 ORDER BY created_at`
	rows, err := r.DB.QueryContext(ctx, q, orderID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var events []domain.OrderStatusEvent
	for rows.Next() {
		var e domain.OrderStatusEvent
		if err := rows.Scan(&e.ID, &e.OrderID, &e.FromStatus, &e.ToStatus, &e.ActorUserID, &e.ActorType, &e.Reason, &e.CreatedAt); err != nil {
			return nil, err
		}
		events = append(events, e)
	}
	return events, rows.Err()
}

func (r *PostgresRepository) GetOrderItems(ctx context.Context, orderID string) ([]domain.OrderItem, error) {
	const q = `SELECT id, order_id, product_id, variant_id, product_name_snapshot, variant_label_snapshot, (unit_price_snapshot*100)::bigint, quantity, (line_total*100)::bigint, created_at FROM order_items WHERE order_id = $1`
	rows, err := r.DB.QueryContext(ctx, q, orderID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []domain.OrderItem
	for rows.Next() {
		var item domain.OrderItem
		var unitPrice, lineTotal int64
		if err := rows.Scan(&item.ID, &item.OrderID, &item.ProductID, &item.VariantID, &item.ProductNameSnapshot, &item.VariantLabelSnapshot, &unitPrice, &item.Quantity, &lineTotal, &item.CreatedAt); err != nil {
			return nil, err
		}
		item.UnitPriceSnapshot = domain.NewMoney(unitPrice)
		item.LineTotal = domain.NewMoney(lineTotal)
		items = append(items, item)
	}
	return items, rows.Err()
}

func (r *PostgresRepository) CheckOrderIdempotency(ctx context.Context, key string) (bool, error) {
	var exists bool
	err := r.DB.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM order_idempotency WHERE idempotency_key = $1)`, key).Scan(&exists)
	return exists, err
}

func (r *PostgresRepository) RecordOrderIdempotency(ctx context.Context, key string, orderID string) error {
	_, err := r.DB.ExecContext(ctx, `INSERT INTO order_idempotency (idempotency_key, order_id) VALUES ($1, $2) ON CONFLICT (idempotency_key) DO NOTHING`, key, orderID)
	return err
}

func (r *PostgresRepository) GetOrderIDByIdempotencyKey(ctx context.Context, key string) (string, error) {
	var id string
	err := r.DB.QueryRowContext(ctx, `SELECT order_id FROM order_idempotency WHERE idempotency_key = $1`, key).Scan(&id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", ErrOrderNotFound
		}
		return "", err
	}
	return id, nil
}

func (r *PostgresRepository) ListExpiredPlacedOrderIDs(ctx context.Context, before time.Time, limit int) ([]string, error) {
	if limit <= 0 || limit > 500 {
		limit = 100
	}
	rows, err := r.DB.QueryContext(ctx, `
		SELECT id FROM orders
		WHERE order_status = 'placed' AND vendor_response_expires_at IS NOT NULL AND vendor_response_expires_at < $1
		ORDER BY vendor_response_expires_at
		LIMIT $2`, before, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

func (r *PostgresRepository) ListExpiredUnpaidOrderIDs(ctx context.Context, before time.Time, limit int) ([]string, error) {
	if limit <= 0 || limit > 500 {
		limit = 100
	}
	rows, err := r.DB.QueryContext(ctx, `
		SELECT id FROM orders
		WHERE order_status = 'accepted'
		  AND payment_method = 'upi'
		  AND payment_status = 'pending'
		  AND payment_expires_at IS NOT NULL
		  AND payment_expires_at < $1
		ORDER BY payment_expires_at
		LIMIT $2`, before, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

// MarkDeliveryReady advances the order and creates its dispatch request in
// the same transaction. A retry cannot create a second request.
func (r *PostgresRepository) MarkDeliveryReady(ctx context.Context, id, vendorUserID string) error {
	tx, err := r.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var status, fulfilment string
	var distance sql.NullInt64
	var address []byte
	err = tx.QueryRowContext(ctx, `SELECT order_status,fulfilment_type,delivery_distance_metres,delivery_address_snapshot FROM orders WHERE id=$1 FOR UPDATE`, id).Scan(&status, &fulfilment, &distance, &address)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrOrderNotFound
	}
	if err != nil {
		return err
	}
	if status != "preparing" || fulfilment != "delivery" {
		return fmt.Errorf("invalid delivery ready transition: %s/%s", status, fulfilment)
	}
	if !distance.Valid || distance.Int64 < 0 || len(address) == 0 {
		return ErrDeliverySnapshotUnavailable
	}
	var minimumPay, perKmRate int64
	err = tx.QueryRowContext(ctx, `SELECT minimum_pay_paise,per_km_rate_paise FROM agent_earning_rates WHERE id=TRUE FOR SHARE`).Scan(&minimumPay, &perKmRate)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrEarningRatesUnavailable
	}
	if err != nil {
		return err
	}
	estimate, err := earnings.Estimate(distance.Int64, minimumPay, perKmRate)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `UPDATE orders SET order_status='ready',ready_at=NOW(),updated_at=NOW() WHERE id=$1`, id)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO order_status_events(id,order_id,from_status,to_status,actor_user_id,actor_type,created_at) VALUES(gen_random_uuid(),$1,'preparing','ready',$2,'vendor',NOW())`, id, vendorUserID)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO delivery_requests(order_id,vendor_id,customer_user_id,distance_metres,destination_snapshot,accept_expires_at,minimum_pay_snapshot_paise,per_km_rate_snapshot_paise,estimated_earning_paise)
	 SELECT id,vendor_id,customer_user_id,$2,$3::jsonb,NOW()+INTERVAL '10 minutes',$4,$5,$6 FROM orders WHERE id=$1`, id, distance.Int64, string(address), minimumPay, perKmRate, estimate)
	if err != nil {
		return err
	}
	return tx.Commit()
}
