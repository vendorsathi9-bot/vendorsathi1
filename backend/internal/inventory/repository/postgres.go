package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"sort"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/inventory/domain"
)

type Postgres struct{ DB *sql.DB }

func NewPostgres(db *sql.DB) *Postgres { return &Postgres{DB: db} }

type querier interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

type scanner interface {
	Scan(dest ...any) error
}

const reservationColumns = `
	id, order_item_id, product_id, quantity, status, reserved_at,
	released_at, consumed_at, release_reason, idempotency_key`

func scanReservation(s scanner) (domain.Reservation, error) {
	var r domain.Reservation
	var status string
	var releasedAt, consumedAt sql.NullTime
	var releaseReason sql.NullString
	if err := s.Scan(&r.ID, &r.OrderItemID, &r.ProductID, &r.Quantity, &status,
		&r.ReservedAt, &releasedAt, &consumedAt, &releaseReason, &r.IdempotencyKey); err != nil {
		return domain.Reservation{}, err
	}
	r.Status = domain.ReservationStatus(status)
	if releasedAt.Valid {
		r.ReleasedAt = &releasedAt.Time
	}
	if consumedAt.Valid {
		r.ConsumedAt = &consumedAt.Time
	}
	if releaseReason.Valid {
		r.ReleaseReason = &releaseReason.String
	}
	return r, nil
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}

// Advisory locks serialize retries that use the same idempotency key. The
// unique constraints remain the authoritative protection against duplicates.
func lockKey(ctx context.Context, q querier, key string) error {
	_, err := q.ExecContext(ctx, `SELECT pg_advisory_xact_lock(hashtext($1))`, key)
	return err
}

func findByKeys(ctx context.Context, q querier, keys []string) ([]domain.Reservation, error) {
	out := make([]domain.Reservation, 0, len(keys))
	for _, key := range keys {
		r, err := scanReservation(q.QueryRowContext(ctx,
			`SELECT `+reservationColumns+` FROM stock_reservations WHERE idempotency_key=$1`, key))
		if errors.Is(err, sql.ErrNoRows) {
			continue
		}
		if err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, nil
}

func findByOrderItem(ctx context.Context, q querier, orderItemID string, forUpdate bool) (domain.Reservation, error) {
	query := `SELECT ` + reservationColumns + ` FROM stock_reservations WHERE order_item_id=$1`
	if forUpdate {
		query += ` FOR UPDATE`
	}
	return scanReservation(q.QueryRowContext(ctx, query, orderItemID))
}

func metadata(pairs map[string]int) string {
	b, _ := json.Marshal(pairs)
	return string(b)
}

func (p *Postgres) FindReservation(ctx context.Context, orderItemID string) (domain.Reservation, error) {
	r, err := findByOrderItem(ctx, p.DB, orderItemID, false)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Reservation{}, domain.ErrNotFound
	}
	return r, err
}

func (p *Postgres) Reserve(ctx context.Context, in domain.ReserveInput) ([]domain.Reservation, error) {
	tx, err := p.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if err := lockKey(ctx, tx, in.IdempotencyKey+":reserve"); err != nil {
		return nil, err
	}

	keys := make([]string, len(in.Lines))
	expected := make(map[string]domain.ReservationLine, len(in.Lines))
	for i, line := range in.Lines {
		keys[i] = domain.ReservationKey(in.IdempotencyKey, line.OrderItemID)
		expected[line.OrderItemID] = line
	}
	existing, err := findByKeys(ctx, tx, keys)
	if err != nil {
		return nil, err
	}
	if len(existing) > 0 {
		if len(existing) != len(in.Lines) {
			return nil, domain.ErrConflict
		}
		byItem := make(map[string]domain.Reservation, len(existing))
		for _, r := range existing {
			line, ok := expected[r.OrderItemID]
			if !ok || r.ProductID != line.ProductID || r.Quantity != line.Quantity {
				return nil, domain.ErrConflict
			}
			r.AppliedNow = false
			byItem[r.OrderItemID] = r
		}
		ordered := make([]domain.Reservation, 0, len(in.Lines))
		for _, line := range in.Lines {
			ordered = append(ordered, byItem[line.OrderItemID])
		}
		if err := tx.Commit(); err != nil {
			return nil, err
		}
		return ordered, nil
	}

	// Deterministic lock order avoids deadlocks when two acceptances touch the
	// same products in a different line order.
	lines := append([]domain.ReservationLine(nil), in.Lines...)
	sort.Slice(lines, func(i, j int) bool { return lines[i].OrderItemID < lines[j].OrderItemID })

	productQuantities := make(map[string]int)
	for _, line := range lines {
		var productID string
		var quantity int
		err := tx.QueryRowContext(ctx,
			`SELECT product_id, quantity FROM order_items WHERE id=$1 FOR UPDATE`, line.OrderItemID).
			Scan(&productID, &quantity)
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		if err != nil {
			return nil, err
		}
		if productID != line.ProductID || quantity != line.Quantity {
			return nil, domain.ErrValidation
		}
		productQuantities[productID] += quantity
	}

	productIDs := make([]string, 0, len(productQuantities))
	for productID := range productQuantities {
		productIDs = append(productIDs, productID)
	}
	sort.Strings(productIDs)

	reservedBefore := make(map[string]int, len(productIDs))
	for _, productID := range productIDs {
		var stock, reserved int
		var softDeleted sql.NullTime
		var ownerID, approval string
		err := tx.QueryRowContext(ctx, `
			SELECT p.stock_quantity, p.reserved_quantity, p.soft_deleted_at,
			       v.owner_user_id, v.approval_status
			FROM products p
			JOIN vendors v ON v.id=p.vendor_id
			WHERE p.id=$1
			FOR UPDATE OF p`, productID).
			Scan(&stock, &reserved, &softDeleted, &ownerID, &approval)
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		if err != nil {
			return nil, err
		}
		if softDeleted.Valid {
			return nil, domain.ErrInvalidState
		}
		if ownerID != in.OwnerUserID || approval != "approved" {
			return nil, domain.ErrForbidden
		}
		qty := productQuantities[productID]
		if stock-reserved < qty {
			return nil, domain.ErrInsufficientStock
		}
		reservedBefore[productID] = reserved
		if _, err := tx.ExecContext(ctx, `
			UPDATE products SET reserved_quantity=reserved_quantity+$2, updated_at=NOW()
			WHERE id=$1`, productID, qty); err != nil {
			return nil, err
		}
	}

	results := make([]domain.Reservation, 0, len(lines))
	for _, line := range lines {
		reservationKey := domain.ReservationKey(in.IdempotencyKey, line.OrderItemID)
		r, err := scanReservation(tx.QueryRowContext(ctx, `
			INSERT INTO stock_reservations(order_item_id, product_id, quantity, status, idempotency_key)
			VALUES ($1,$2,$3,'reserved',$4)
			RETURNING `+reservationColumns, line.OrderItemID, line.ProductID, line.Quantity, reservationKey))
		if isUniqueViolation(err) {
			return nil, domain.ErrConflict
		}
		if err != nil {
			return nil, err
		}
		r.AppliedNow = true
		results = append(results, r)

		before := reservedBefore[line.ProductID]
		eventKey := domain.EventKey(in.IdempotencyKey, "reserve", line.OrderItemID)
		_, err = tx.ExecContext(ctx, `
			INSERT INTO inventory_events(
				product_id, order_id, order_item_id, event_type, quantity_delta,
				actor_user_id, idempotency_key, metadata)
			VALUES ($1,$2,$3,'reservation',-($4::integer),NULLIF($5,'')::uuid,$6,$7)`,
			line.ProductID, in.OrderID, line.OrderItemID, line.Quantity, in.OwnerUserID,
			eventKey, metadata(map[string]int{
				"reserved_before": before,
				"reserved_after":  before + line.Quantity,
			}))
		if isUniqueViolation(err) {
			return nil, domain.ErrConflict
		}
		if err != nil {
			return nil, err
		}
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return results, nil
}

func (p *Postgres) Release(ctx context.Context, in domain.ReleaseInput) (domain.Reservation, error) {
	tx, err := p.DB.BeginTx(ctx, nil)
	if err != nil {
		return domain.Reservation{}, err
	}
	defer tx.Rollback()

	eventKey := domain.EventKey(in.IdempotencyKey, "release", in.OrderItemID)
	if err := lockKey(ctx, tx, eventKey); err != nil {
		return domain.Reservation{}, err
	}
	var exists int
	err = tx.QueryRowContext(ctx, `
		SELECT 1 FROM inventory_events WHERE idempotency_key=$1 AND event_type='release'`, eventKey).Scan(&exists)
	if err == nil {
		r, err := findByOrderItem(ctx, tx, in.OrderItemID, false)
		if err != nil {
			return domain.Reservation{}, err
		}
		r.AppliedNow = false
		if err := tx.Commit(); err != nil {
			return domain.Reservation{}, err
		}
		return r, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return domain.Reservation{}, err
	}

	r, err := findByOrderItem(ctx, tx, in.OrderItemID, true)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Reservation{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.Reservation{}, err
	}
	if r.Status == domain.StatusConsumed {
		return domain.Reservation{}, domain.ErrInvalidState
	}
	if r.Status == domain.StatusReleased {
		r.AppliedNow = false
		if err := tx.Commit(); err != nil {
			return domain.Reservation{}, err
		}
		return r, nil
	}

	var stock, reserved int
	if err := tx.QueryRowContext(ctx,
		`SELECT stock_quantity, reserved_quantity FROM products WHERE id=$1 FOR UPDATE`, r.ProductID).
		Scan(&stock, &reserved); err != nil {
		return domain.Reservation{}, err
	}
	if reserved < r.Quantity {
		return domain.Reservation{}, domain.ErrInvalidState
	}
	if _, err := tx.ExecContext(ctx, `
		UPDATE products SET reserved_quantity=reserved_quantity-$2, updated_at=NOW()
		WHERE id=$1`, r.ProductID, r.Quantity); err != nil {
		return domain.Reservation{}, err
	}
	if _, err := tx.ExecContext(ctx, `
		UPDATE stock_reservations
		SET status='released', released_at=NOW(), release_reason=$2, updated_at=NOW()
		WHERE id=$1`, r.ID, in.Reason); err != nil {
		return domain.Reservation{}, err
	}
	_, err = tx.ExecContext(ctx, `
		INSERT INTO inventory_events(
			product_id, order_id, order_item_id, event_type, quantity_delta,
			actor_user_id, idempotency_key, metadata)
		VALUES ($1,(SELECT order_id FROM order_items WHERE id=$2),$2,'release',$3,
		        NULLIF($4,'')::uuid,$5,$6)`,
		r.ProductID, in.OrderItemID, r.Quantity, in.ActorUserID, eventKey,
		metadata(map[string]int{
			"reserved_before": reserved,
			"reserved_after":  reserved - r.Quantity,
			"physical_stock":  stock,
		}))
	if isUniqueViolation(err) {
		return domain.Reservation{}, domain.ErrConflict
	}
	if err != nil {
		return domain.Reservation{}, err
	}
	if err := tx.Commit(); err != nil {
		return domain.Reservation{}, err
	}
	fresh, err := p.FindReservation(ctx, in.OrderItemID)
	if err != nil {
		return domain.Reservation{}, err
	}
	fresh.AppliedNow = true
	return fresh, nil
}

func (p *Postgres) Consume(ctx context.Context, in domain.ConsumeInput) (domain.Reservation, error) {
	tx, err := p.DB.BeginTx(ctx, nil)
	if err != nil {
		return domain.Reservation{}, err
	}
	defer tx.Rollback()

	eventKey := domain.EventKey(in.IdempotencyKey, "consume", in.OrderItemID)
	if err := lockKey(ctx, tx, eventKey); err != nil {
		return domain.Reservation{}, err
	}
	var exists int
	err = tx.QueryRowContext(ctx, `
		SELECT 1 FROM inventory_events WHERE idempotency_key=$1 AND event_type='consumption'`, eventKey).Scan(&exists)
	if err == nil {
		r, err := findByOrderItem(ctx, tx, in.OrderItemID, false)
		if err != nil {
			return domain.Reservation{}, err
		}
		r.AppliedNow = false
		if err := tx.Commit(); err != nil {
			return domain.Reservation{}, err
		}
		return r, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return domain.Reservation{}, err
	}

	r, err := findByOrderItem(ctx, tx, in.OrderItemID, true)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Reservation{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.Reservation{}, err
	}
	if r.Status == domain.StatusReleased {
		return domain.Reservation{}, domain.ErrInvalidState
	}
	if r.Status == domain.StatusConsumed {
		r.AppliedNow = false
		if err := tx.Commit(); err != nil {
			return domain.Reservation{}, err
		}
		return r, nil
	}

	var stock, reserved int
	if err := tx.QueryRowContext(ctx,
		`SELECT stock_quantity, reserved_quantity FROM products WHERE id=$1 FOR UPDATE`, r.ProductID).
		Scan(&stock, &reserved); err != nil {
		return domain.Reservation{}, err
	}
	if stock < r.Quantity || reserved < r.Quantity {
		return domain.Reservation{}, domain.ErrInvalidState
	}
	if _, err := tx.ExecContext(ctx, `
		UPDATE products
		SET stock_quantity=stock_quantity-$2, reserved_quantity=reserved_quantity-$2,
		    updated_at=NOW()
		WHERE id=$1`, r.ProductID, r.Quantity); err != nil {
		return domain.Reservation{}, err
	}
	if _, err := tx.ExecContext(ctx, `
		UPDATE stock_reservations
		SET status='consumed', consumed_at=NOW(), updated_at=NOW()
		WHERE id=$1`, r.ID); err != nil {
		return domain.Reservation{}, err
	}
	_, err = tx.ExecContext(ctx, `
		INSERT INTO inventory_events(
			product_id, order_id, order_item_id, event_type, quantity_delta,
			actor_user_id, idempotency_key, metadata)
		VALUES ($1,(SELECT order_id FROM order_items WHERE id=$2),$2,'consumption',-($3::integer),
		        NULLIF($4,'')::uuid,$5,$6)`,
		r.ProductID, in.OrderItemID, r.Quantity, in.ActorUserID, eventKey,
		metadata(map[string]int{
			"reserved_before": reserved,
			"reserved_after":  reserved - r.Quantity,
			"physical_before": stock,
			"physical_after":  stock - r.Quantity,
		}))
	if isUniqueViolation(err) {
		return domain.Reservation{}, domain.ErrConflict
	}
	if err != nil {
		return domain.Reservation{}, err
	}
	if err := tx.Commit(); err != nil {
		return domain.Reservation{}, err
	}
	fresh, err := p.FindReservation(ctx, in.OrderItemID)
	if err != nil {
		return domain.Reservation{}, err
	}
	fresh.AppliedNow = true
	return fresh, nil
}
