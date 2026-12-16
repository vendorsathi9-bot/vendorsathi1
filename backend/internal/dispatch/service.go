package dispatch

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/vendorsaathi/vendorsaathi/backend/internal/audit"

	httpxerrors "github.com/vendorsaathi/vendorsaathi/backend/internal/httpx/errors"
)

type Service struct {
	DB    *sql.DB
	Audit audit.Logger
}

var uuidPattern = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

type Request struct {
	ID                    string          `json:"id"`
	OrderID               string          `json:"order_id"`
	OrderNumber           string          `json:"order_number"`
	VendorName            string          `json:"vendor_name"`
	PickupAddress         string          `json:"pickup_address"`
	Destination           json.RawMessage `json:"destination"`
	DistanceMetres        int64           `json:"distance_metres"`
	EstimatedEarningPaise *int64          `json:"estimated_earning_paise,omitempty"`
	Status                string          `json:"status"`
	AcceptExpiresAt       time.Time       `json:"accept_expires_at"`
	AssignedAgentID       *string         `json:"assigned_agent_id,omitempty"`
}

type Delivery struct {
	ID                    string          `json:"id"`
	OrderID               string          `json:"order_id"`
	OrderNumber           string          `json:"order_number"`
	VendorName            string          `json:"vendor_name"`
	PickupAddress         string          `json:"pickup_address"`
	Destination           json.RawMessage `json:"destination"`
	DistanceMetres        int64           `json:"distance_metres"`
	EstimatedEarningPaise int64           `json:"estimated_earning_paise"`
	Status                string          `json:"status"`
	AssignedAgentID       *string         `json:"assigned_agent_id,omitempty"`
	AssignedAt            *time.Time      `json:"assigned_at,omitempty"`
	PickedUpAt            *time.Time      `json:"picked_up_at,omitempty"`
	DeliveredAt           *time.Time      `json:"delivered_at,omitempty"`
	FailedAt              *time.Time      `json:"failed_at,omitempty"`
	FailureReason         *string         `json:"failure_reason,omitempty"`
}

func (s *Service) ListEligible(ctx context.Context, userID string) ([]Request, error) {
	var agentID, approval, availability string
	var active, cap int
	err := s.DB.QueryRowContext(ctx, `SELECT id,approval_status,availability_status,active_delivery_count FROM delivery_agents WHERE user_id=$1`, userID).Scan(&agentID, &approval, &availability, &active)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, httpxerrors.New(http.StatusNotFound, "NOT_FOUND", "Agent profile not found")
	}
	if err != nil {
		return nil, err
	}
	if approval != "approved" || availability != "available" {
		return []Request{}, nil
	}
	err = s.DB.QueryRowContext(ctx, `SELECT max_active_deliveries FROM agent_capacity_settings WHERE id=TRUE`).Scan(&cap)
	if errors.Is(err, sql.ErrNoRows) {
		return []Request{}, nil
	}
	if err != nil {
		return nil, err
	}
	if active >= cap {
		return []Request{}, nil
	}
	rows, err := s.DB.QueryContext(ctx, `SELECT dr.id,dr.order_id,o.order_number,v.business_name,v.business_address,dr.destination_snapshot,dr.distance_metres,dr.estimated_earning_paise,dr.status,dr.accept_expires_at
 FROM delivery_requests dr JOIN orders o ON o.id=dr.order_id JOIN vendors v ON v.id=dr.vendor_id
 WHERE dr.status='open' AND dr.accept_expires_at>NOW() AND o.order_status='ready' AND NOT EXISTS(SELECT 1 FROM agent_request_declines d WHERE d.request_id=dr.id AND d.agent_id=$1)
 ORDER BY dr.created_at,dr.id LIMIT 50`, agentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Request{}
	for rows.Next() {
		var item Request
		var estimate sql.NullInt64
		if err := rows.Scan(&item.ID, &item.OrderID, &item.OrderNumber, &item.VendorName, &item.PickupAddress, &item.Destination, &item.DistanceMetres, &estimate, &item.Status, &item.AcceptExpiresAt); err != nil {
			return nil, err
		}
		if estimate.Valid {
			item.EstimatedEarningPaise = &estimate.Int64
		}
		out = append(out, item)
	}
	return out, rows.Err()
}

func (s *Service) Accept(ctx context.Context, userID, requestID string) (Request, error) {
	if !uuidPattern.MatchString(requestID) {
		return Request{}, httpxerrors.New(http.StatusBadRequest, "INVALID_ID", "Invalid delivery request ID")
	}
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return Request{}, err
	}
	defer tx.Rollback()
	var item Request
	var assigned sql.NullString
	var estimate sql.NullInt64
	err = tx.QueryRowContext(ctx, `SELECT dr.id,dr.order_id,o.order_number,v.business_name,v.business_address,dr.destination_snapshot,dr.distance_metres,dr.estimated_earning_paise,dr.status,dr.accept_expires_at,dr.assigned_agent_id
 FROM delivery_requests dr JOIN orders o ON o.id=dr.order_id JOIN vendors v ON v.id=dr.vendor_id WHERE dr.id=$1 FOR UPDATE OF dr`, requestID).Scan(&item.ID, &item.OrderID, &item.OrderNumber, &item.VendorName, &item.PickupAddress, &item.Destination, &item.DistanceMetres, &estimate, &item.Status, &item.AcceptExpiresAt, &assigned)
	if errors.Is(err, sql.ErrNoRows) {
		return Request{}, httpxerrors.New(http.StatusNotFound, "NOT_FOUND", "Delivery request not found")
	}
	if err != nil {
		return Request{}, err
	}
	if estimate.Valid {
		item.EstimatedEarningPaise = &estimate.Int64
	}
	var agentID, approval, availability string
	var active int
	err = tx.QueryRowContext(ctx, `SELECT id,approval_status,availability_status,active_delivery_count FROM delivery_agents WHERE user_id=$1 FOR UPDATE`, userID).Scan(&agentID, &approval, &availability, &active)
	if errors.Is(err, sql.ErrNoRows) {
		return Request{}, httpxerrors.New(http.StatusForbidden, "AGENT_NOT_APPROVED", "Approved agent required")
	}
	if err != nil {
		return Request{}, err
	}
	if item.Status == "assigned" && assigned.String == agentID {
		item.AssignedAgentID = &agentID
		return item, tx.Commit()
	}
	if item.Status != "open" || !time.Now().Before(item.AcceptExpiresAt) {
		return Request{}, httpxerrors.New(http.StatusConflict, "DELIVERY_REQUEST_ALREADY_ASSIGNED", "Request is assigned or expired")
	}
	if approval != "approved" || availability != "available" {
		return Request{}, httpxerrors.New(http.StatusForbidden, "AGENT_NOT_AVAILABLE", "Approved available agent required")
	}
	var cap int
	err = tx.QueryRowContext(ctx, `SELECT max_active_deliveries FROM agent_capacity_settings WHERE id=TRUE`).Scan(&cap)
	if errors.Is(err, sql.ErrNoRows) {
		return Request{}, httpxerrors.New(http.StatusServiceUnavailable, "CAPACITY_NOT_CONFIGURED", "Agent capacity is not configured")
	}
	if err != nil {
		return Request{}, err
	}
	if active >= cap {
		return Request{}, httpxerrors.New(http.StatusConflict, "AGENT_AT_CAPACITY", "Agent is at delivery capacity")
	}
	var orderStatus string
	err = tx.QueryRowContext(ctx, `SELECT order_status FROM orders WHERE id=$1 FOR UPDATE`, item.OrderID).Scan(&orderStatus)
	if err != nil {
		return Request{}, err
	}
	if orderStatus != "ready" {
		return Request{}, httpxerrors.New(http.StatusConflict, "INVALID_ORDER_STATE", "Order is no longer ready")
	}
	if _, err = tx.ExecContext(ctx, `UPDATE delivery_requests SET status='assigned',assigned_agent_id=$2,assigned_at=NOW(),updated_at=NOW() WHERE id=$1`, item.ID, agentID); err != nil {
		return Request{}, err
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO delivery_assignments(request_id,agent_id) VALUES($1,$2)`, item.ID, agentID); err != nil {
		return Request{}, err
	}
	if _, err = tx.ExecContext(ctx, `UPDATE delivery_agents SET active_delivery_count=active_delivery_count+1,updated_at=NOW() WHERE id=$1`, agentID); err != nil {
		return Request{}, err
	}
	if _, err = tx.ExecContext(ctx, `UPDATE orders SET order_status='out_for_delivery',updated_at=NOW() WHERE id=$1`, item.OrderID); err != nil {
		return Request{}, err
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO order_status_events(id,order_id,from_status,to_status,actor_user_id,actor_type,created_at) VALUES(gen_random_uuid(),$1,'ready','out_for_delivery',$2,'agent',NOW())`, item.OrderID, userID); err != nil {
		return Request{}, err
	}
	if err = tx.Commit(); err != nil {
		return Request{}, err
	}
	item.Status = "assigned"
	item.AssignedAgentID = &agentID
	_ = s.Audit.Log(ctx, &userID, "agent", "delivery.accept", "delivery_request", &item.ID, nil, map[string]any{"order_id": item.OrderID}, "", "")
	return item, nil
}

func (s *Service) Decline(ctx context.Context, userID, requestID string) error {
	if !uuidPattern.MatchString(requestID) {
		return httpxerrors.New(http.StatusBadRequest, "INVALID_ID", "Invalid delivery request ID")
	}
	_, err := s.DB.ExecContext(ctx, `INSERT INTO agent_request_declines(request_id,agent_id)
	 SELECT dr.id,a.id FROM delivery_agents a JOIN delivery_requests dr ON dr.id=$2
	 WHERE a.user_id=$1 AND a.approval_status='approved' AND dr.status='open' AND dr.accept_expires_at>NOW()
 ON CONFLICT DO NOTHING`, userID, requestID)
	return err
}

func (s *Service) Expire(ctx context.Context) (int64, error) {
	res, err := s.DB.ExecContext(ctx, `UPDATE delivery_requests SET status='expired',updated_at=NOW() WHERE status='open' AND accept_expires_at<=NOW()`)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

// Deliveries returns all active and recent deliveries for the authenticated agent
func (s *Service) Deliveries(ctx context.Context, userID string) ([]Delivery, error) {
	var agentID string
	err := s.DB.QueryRowContext(ctx, `SELECT id FROM delivery_agents WHERE user_id=$1`, userID).Scan(&agentID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, httpxerrors.New(http.StatusNotFound, "NOT_FOUND", "Agent profile not found")
	}
	if err != nil {
		return nil, err
	}
	rows, err := s.DB.QueryContext(ctx, `
		SELECT dr.id, dr.order_id, o.order_number, v.business_name, v.business_address,
		       dr.destination_snapshot, dr.distance_metres, dr.estimated_earning_paise,
		       dr.status, dr.assigned_agent_id, dr.assigned_at, dr.picked_up_at,
		       dr.delivered_at, dr.failed_at, dr.failure_reason
		FROM delivery_requests dr
		JOIN orders o ON o.id = dr.order_id
		JOIN vendors v ON v.id = dr.vendor_id
		WHERE dr.assigned_agent_id = $1
		ORDER BY dr.created_at DESC, dr.id DESC
		LIMIT 100`, agentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Delivery{}
	for rows.Next() {
		var item Delivery
		var assignedAt, pickedUpAt, deliveredAt, failedAt sql.NullTime
		var failureReason sql.NullString
		if err := rows.Scan(&item.ID, &item.OrderID, &item.OrderNumber, &item.VendorName, &item.PickupAddress,
			&item.Destination, &item.DistanceMetres, &item.EstimatedEarningPaise,
			&item.Status, &item.AssignedAgentID, &assignedAt, &pickedUpAt,
			&deliveredAt, &failedAt, &failureReason); err != nil {
			return nil, err
		}
		if assignedAt.Valid {
			item.AssignedAt = &assignedAt.Time
		}
		if pickedUpAt.Valid {
			item.PickedUpAt = &pickedUpAt.Time
		}
		if deliveredAt.Valid {
			item.DeliveredAt = &deliveredAt.Time
		}
		if failedAt.Valid {
			item.FailedAt = &failedAt.Time
		}
		if failureReason.Valid {
			item.FailureReason = &failureReason.String
		}
		out = append(out, item)
	}
	return out, rows.Err()
}

// DeliveryDetail returns detailed information about a specific delivery for the authenticated agent
func (s *Service) DeliveryDetail(ctx context.Context, userID, requestID string) (Delivery, error) {
	if !uuidPattern.MatchString(requestID) {
		return Delivery{}, httpxerrors.New(http.StatusBadRequest, "INVALID_ID", "Invalid delivery request ID")
	}
	var agentID string
	err := s.DB.QueryRowContext(ctx, `SELECT id FROM delivery_agents WHERE user_id=$1`, userID).Scan(&agentID)
	if errors.Is(err, sql.ErrNoRows) {
		return Delivery{}, httpxerrors.New(http.StatusNotFound, "NOT_FOUND", "Agent profile not found")
	}
	if err != nil {
		return Delivery{}, err
	}
	var item Delivery
	var assignedAt, pickedUpAt, deliveredAt, failedAt sql.NullTime
	var failureReason sql.NullString
	err = s.DB.QueryRowContext(ctx, `
		SELECT dr.id, dr.order_id, o.order_number, v.business_name, v.business_address,
		       dr.destination_snapshot, dr.distance_metres, dr.estimated_earning_paise,
		       dr.status, dr.assigned_agent_id, dr.assigned_at, dr.picked_up_at,
		       dr.delivered_at, dr.failed_at, dr.failure_reason
		FROM delivery_requests dr
		JOIN orders o ON o.id = dr.order_id
		JOIN vendors v ON v.id = dr.vendor_id
		WHERE dr.id = $1 AND dr.assigned_agent_id = $2`, requestID, agentID).Scan(
		&item.ID, &item.OrderID, &item.OrderNumber, &item.VendorName, &item.PickupAddress,
		&item.Destination, &item.DistanceMetres, &item.EstimatedEarningPaise,
		&item.Status, &item.AssignedAgentID, &assignedAt, &pickedUpAt,
		&deliveredAt, &failedAt, &failureReason)
	if errors.Is(err, sql.ErrNoRows) {
		return Delivery{}, httpxerrors.New(http.StatusNotFound, "NOT_FOUND", "Delivery not found")
	}
	if err != nil {
		return Delivery{}, err
	}
	if assignedAt.Valid {
		item.AssignedAt = &assignedAt.Time
	}
	if pickedUpAt.Valid {
		item.PickedUpAt = &pickedUpAt.Time
	}
	if deliveredAt.Valid {
		item.DeliveredAt = &deliveredAt.Time
	}
	if failedAt.Valid {
		item.FailedAt = &failedAt.Time
	}
	if failureReason.Valid {
		item.FailureReason = &failureReason.String
	}
	return item, nil
}

// Transition handles delivery state transitions: cancel, picked-up, delivered, failed
func (s *Service) Transition(ctx context.Context, userID, requestID, action, reason string) error {
	if !uuidPattern.MatchString(requestID) {
		return httpxerrors.New(http.StatusBadRequest, "INVALID_ID", "Invalid delivery request ID")
	}
	var agentID string
	err := s.DB.QueryRowContext(ctx, `SELECT id FROM delivery_agents WHERE user_id=$1`, userID).Scan(&agentID)
	if errors.Is(err, sql.ErrNoRows) {
		return httpxerrors.New(http.StatusNotFound, "NOT_FOUND", "Agent profile not found")
	}
	if err != nil {
		return err
	}

	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var currentStatus, orderID string
	err = tx.QueryRowContext(ctx, `SELECT status, order_id FROM delivery_requests WHERE id=$1 AND assigned_agent_id=$2 FOR UPDATE`, requestID, agentID).Scan(&currentStatus, &orderID)
	if errors.Is(err, sql.ErrNoRows) {
		return httpxerrors.New(http.StatusNotFound, "NOT_FOUND", "Delivery not found")
	}
	if err != nil {
		return err
	}

	var newStatus string
	var eventType string
	switch action {
	case "cancel":
		if currentStatus != "assigned" && currentStatus != "picked_up" {
			return httpxerrors.New(http.StatusConflict, "INVALID_STATE_TRANSITION", "Can only cancel assigned or picked-up deliveries")
		}
		newStatus = "failed"
		eventType = "cancelled"
	case "picked-up":
		if currentStatus != "assigned" {
			return httpxerrors.New(http.StatusConflict, "INVALID_STATE_TRANSITION", "Can only pick up assigned deliveries")
		}
		newStatus = "picked_up"
		eventType = "picked_up"
	case "delivered":
		if currentStatus != "picked_up" {
			return httpxerrors.New(http.StatusConflict, "INVALID_STATE_TRANSITION", "Can only deliver picked-up deliveries")
		}
		newStatus = "delivered"
		eventType = "delivered"
	case "failed":
		if currentStatus != "assigned" && currentStatus != "picked_up" {
			return httpxerrors.New(http.StatusConflict, "INVALID_STATE_TRANSITION", "Can only fail assigned or picked-up deliveries")
		}
		newStatus = "failed"
		eventType = "failed"
	default:
		return httpxerrors.New(http.StatusBadRequest, "VALIDATION_ERROR", "Invalid action")
	}

	now := time.Now()
	setClauses := []string{"status = $3", "updated_at = NOW()"}
	args := []any{requestID, agentID, newStatus}
	argIdx := 4

	if action == "picked-up" {
		setClauses = append(setClauses, "picked_up_at = $"+string(rune('0'+argIdx)))
		args = append(args, now)
		argIdx++
	}
	if action == "delivered" {
		setClauses = append(setClauses, "delivered_at = $"+string(rune('0'+argIdx)))
		args = append(args, now)
		argIdx++
	}
	if action == "failed" {
		setClauses = append(setClauses, "failed_at = $"+string(rune('0'+argIdx)))
		args = append(args, now)
		argIdx++
		if reason != "" {
			setClauses = append(setClauses, "failure_reason = $"+string(rune('0'+argIdx)))
			args = append(args, reason)
			argIdx++
		}
	}

	query := "UPDATE delivery_requests SET " + strings.Join(setClauses, ", ") + " WHERE id = $1 AND assigned_agent_id = $2"
	if _, err = tx.ExecContext(ctx, query, args...); err != nil {
		return err
	}

	_, err = tx.ExecContext(ctx, `INSERT INTO delivery_events(request_id, actor_user_id, event_type, reason, created_at) VALUES($1, $2, $3, $4, NOW())`, requestID, userID, eventType, reason)
	if err != nil {
		return err
	}

	if action == "delivered" {
		// Create agent earnings record
		var estimate int64
		err = tx.QueryRowContext(ctx, `SELECT estimated_earning_paise FROM delivery_requests WHERE id=$1`, requestID).Scan(&estimate)
		if err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, `INSERT INTO agent_earnings(request_id, agent_id, amount_paise, earned_at) VALUES($1, $2, $3, NOW()) ON CONFLICT (request_id) DO NOTHING`, requestID, agentID, estimate)
		if err != nil {
			return err
		}
		// Update order status to delivered
		_, err = tx.ExecContext(ctx, `UPDATE orders SET order_status='delivered', completed_at=NOW(), updated_at=NOW() WHERE id=$1`, orderID)
		if err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, `INSERT INTO order_status_events(id,order_id,from_status,to_status,actor_user_id,actor_type,created_at) VALUES(gen_random_uuid(),$1,'out_for_delivery','delivered',$2,'agent',NOW())`, orderID, userID)
		if err != nil {
			return err
		}
	} else if action == "failed" {
		// Release agent capacity
		_, err = tx.ExecContext(ctx, `UPDATE delivery_agents SET active_delivery_count=active_delivery_count-1, updated_at=NOW() WHERE id=$1`, agentID)
		if err != nil {
			return err
		}
		// Update order back to ready for re-offer
		_, err = tx.ExecContext(ctx, `UPDATE orders SET order_status='ready', updated_at=NOW() WHERE id=$1`, orderID)
		if err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, `INSERT INTO order_status_events(id,order_id,from_status,to_status,actor_user_id,actor_type,reason,created_at) VALUES(gen_random_uuid(),$1,'out_for_delivery','ready',$2,'agent',$3,NOW())`, orderID, userID, reason)
		if err != nil {
			return err
		}
	} else if action == "cancel" {
		// Release agent capacity
		_, err = tx.ExecContext(ctx, `UPDATE delivery_agents SET active_delivery_count=active_delivery_count-1, updated_at=NOW() WHERE id=$1`, agentID)
		if err != nil {
			return err
		}
		// Update order back to ready
		_, err = tx.ExecContext(ctx, `UPDATE orders SET order_status='ready', updated_at=NOW() WHERE id=$1`, orderID)
		if err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, `INSERT INTO order_status_events(id,order_id,from_status,to_status,actor_user_id,actor_type,reason,created_at) VALUES(gen_random_uuid(),$1,'out_for_delivery','ready',$2,'agent',$3,NOW())`, orderID, userID, reason)
		if err != nil {
			return err
		}
	}

	if err = tx.Commit(); err != nil {
		return err
	}

	_ = s.Audit.Log(ctx, &userID, "agent", "delivery."+action, "delivery_request", &requestID, nil, map[string]any{"order_id": orderID, "from_status": currentStatus, "to_status": newStatus}, reason, "")
	return nil
}

// UpdateLocation updates the agent's latest GPS location
func (s *Service) UpdateLocation(ctx context.Context, userID, requestID string, lat, lon, accuracy float64, recordedAt time.Time) error {
	if !uuidPattern.MatchString(requestID) {
		return httpxerrors.New(http.StatusBadRequest, "INVALID_ID", "Invalid delivery request ID")
	}
	if lat < -90 || lat > 90 || lon < -180 || lon > 180 {
		return httpxerrors.New(http.StatusBadRequest, "VALIDATION_ERROR", "Invalid coordinates")
	}
	if accuracy < 0 {
		return httpxerrors.New(http.StatusBadRequest, "VALIDATION_ERROR", "Invalid accuracy")
	}

	var agentID string
	err := s.DB.QueryRowContext(ctx, `SELECT id FROM delivery_agents WHERE user_id=$1`, userID).Scan(&agentID)
	if errors.Is(err, sql.ErrNoRows) {
		return httpxerrors.New(http.StatusNotFound, "NOT_FOUND", "Agent profile not found")
	}
	if err != nil {
		return err
	}

	// Verify this agent is assigned to this delivery and it's active
	var status string
	err = s.DB.QueryRowContext(ctx, `SELECT status FROM delivery_requests WHERE id=$1 AND assigned_agent_id=$2`, requestID, agentID).Scan(&status)
	if errors.Is(err, sql.ErrNoRows) {
		return httpxerrors.New(http.StatusNotFound, "NOT_FOUND", "Delivery not found or not assigned to you")
	}
	if err != nil {
		return err
	}
	if status != "assigned" && status != "picked_up" {
		return httpxerrors.New(http.StatusConflict, "INVALID_STATE", "Can only update location for active deliveries")
	}

	_, err = s.DB.ExecContext(ctx, `
		UPDATE delivery_agents SET
			latest_latitude = $1,
			latest_longitude = $2,
			latest_location_at = $3,
			updated_at = NOW()
		WHERE id = $4`, lat, lon, recordedAt, agentID)
	if err != nil {
		return err
	}

	return nil
}

// EscalatedRequests returns expired/failed requests that need admin attention
func (s *Service) EscalatedRequests(ctx context.Context) ([]Request, error) {
	rows, err := s.DB.QueryContext(ctx, `
		SELECT dr.id, dr.order_id, o.order_number, v.business_name, v.business_address,
		       dr.destination_snapshot, dr.distance_metres, dr.estimated_earning_paise,
		       dr.status, dr.assigned_agent_id, dr.accept_expires_at
		FROM delivery_requests dr
		JOIN orders o ON o.id = dr.order_id
		JOIN vendors v ON v.id = dr.vendor_id
		WHERE dr.status IN ('expired', 'failed', 'escalated')
		ORDER BY dr.created_at DESC, dr.id DESC
		LIMIT 100`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Request{}
	for rows.Next() {
		var item Request
		var estimate sql.NullInt64
		var assigned sql.NullString
		if err := rows.Scan(&item.ID, &item.OrderID, &item.OrderNumber, &item.VendorName, &item.PickupAddress,
			&item.Destination, &item.DistanceMetres, &estimate, &item.Status, &assigned, &item.AcceptExpiresAt); err != nil {
			return nil, err
		}
		if estimate.Valid {
			item.EstimatedEarningPaise = &estimate.Int64
		}
		if assigned.Valid {
			item.AssignedAgentID = &assigned.String
		}
		out = append(out, item)
	}
	return out, rows.Err()
}

// Reoffer re-opens a failed/expired delivery request for new agents
func (s *Service) Reoffer(ctx context.Context, adminID, requestID string) error {
	if !uuidPattern.MatchString(requestID) {
		return httpxerrors.New(http.StatusBadRequest, "INVALID_ID", "Invalid delivery request ID")
	}
	result, err := s.DB.ExecContext(ctx, `
		UPDATE delivery_requests SET
			status = 'open',
			assigned_agent_id = NULL,
			assigned_at = NULL,
			accept_expires_at = NOW() + INTERVAL '10 minutes',
			updated_at = NOW()
		WHERE id = $1 AND status IN ('expired', 'failed')`, requestID)
	if err != nil {
		return err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return httpxerrors.New(http.StatusConflict, "INVALID_STATE", "Request cannot be re-offered")
	}

	// Clear any previous declines for this request so agents can see it again
	_, err = s.DB.ExecContext(ctx, `DELETE FROM agent_request_declines WHERE request_id=$1`, requestID)
	if err != nil {
		return err
	}

	// Get order_id for audit log
	var orderID string
	err = s.DB.QueryRowContext(ctx, `SELECT order_id FROM delivery_requests WHERE id=$1`, requestID).Scan(&orderID)
	if err != nil {
		return err
	}

	_ = s.Audit.Log(ctx, &adminID, "admin", "delivery.reoffer", "delivery_request", &requestID, nil, map[string]any{"order_id": orderID}, "", "")
	return nil
}

// AgentEarnings returns earnings records for the authenticated agent
func (s *Service) AgentEarnings(ctx context.Context, userID string) ([]map[string]any, error) {
	var agentID string
	err := s.DB.QueryRowContext(ctx, `SELECT id FROM delivery_agents WHERE user_id=$1`, userID).Scan(&agentID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, httpxerrors.New(http.StatusNotFound, "NOT_FOUND", "Agent profile not found")
	}
	if err != nil {
		return nil, err
	}
	rows, err := s.DB.QueryContext(ctx, `
		SELECT e.request_id, o.order_number, e.amount_paise, e.earned_at, COALESCE(b.status, 'unpaid')
		FROM agent_earnings e
		JOIN delivery_requests dr ON dr.id = e.request_id
		JOIN orders o ON o.id = dr.order_id
		LEFT JOIN payout_batches b ON b.id = e.payout_batch_id
		WHERE e.agent_id = $1
		ORDER BY e.earned_at DESC
		LIMIT 200`, agentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []map[string]any{}
	for rows.Next() {
		var requestID, orderNumber string
		var amountPaise int64
		var earnedAt time.Time
		var payoutStatus string
		if err := rows.Scan(&requestID, &orderNumber, &amountPaise, &earnedAt, &payoutStatus); err != nil {
			return nil, err
		}
		out = append(out, map[string]any{
			"delivery_id":   requestID,
			"order_number":  orderNumber,
			"amount_paise":  amountPaise,
			"earned_at":     earnedAt,
			"payout_status": payoutStatus,
		})
	}
	return out, rows.Err()
}

// RecordCashHandover records cash collected by agent for a cash-on-delivery order
func (s *Service) RecordCashHandover(ctx context.Context, userID, requestID string) error {
	if !uuidPattern.MatchString(requestID) {
		return httpxerrors.New(http.StatusBadRequest, "INVALID_ID", "Invalid delivery request ID")
	}
	var agentID string
	err := s.DB.QueryRowContext(ctx, `SELECT id FROM delivery_agents WHERE user_id=$1`, userID).Scan(&agentID)
	if errors.Is(err, sql.ErrNoRows) {
		return httpxerrors.New(http.StatusNotFound, "NOT_FOUND", "Agent profile not found")
	}
	if err != nil {
		return err
	}

	// Verify delivery is delivered and was a cash order
	var orderID, paymentMethod string
	var orderTotal int64
	err = s.DB.QueryRowContext(ctx, `
		SELECT dr.order_id, o.payment_method, o.total::numeric(12,2)*100
		FROM delivery_requests dr
		JOIN orders o ON o.id = dr.order_id
		WHERE dr.id = $1 AND dr.assigned_agent_id = $2 AND dr.status = 'delivered'`, requestID, agentID).Scan(&orderID, &paymentMethod, &orderTotal)
	if errors.Is(err, sql.ErrNoRows) {
		return httpxerrors.New(http.StatusNotFound, "NOT_FOUND", "Delivered cash order not found")
	}
	if err != nil {
		return err
	}
	if paymentMethod != "cash" {
		return httpxerrors.New(http.StatusConflict, "INVALID_PAYMENT_METHOD", "Order is not a cash order")
	}

	// Get vendor_id for the handover record
	var vendorID string
	err = s.DB.QueryRowContext(ctx, `SELECT vendor_id FROM orders WHERE id=$1`, orderID).Scan(&vendorID)
	if err != nil {
		return err
	}

	_, err = s.DB.ExecContext(ctx, `
		INSERT INTO cash_handovers(request_id, agent_id, vendor_id, amount, status, recorded_at)
		VALUES($1, $2, $3, $4::numeric/100, 'recorded', NOW())
		ON CONFLICT (request_id) DO UPDATE SET
			agent_id = EXCLUDED.agent_id,
			vendor_id = EXCLUDED.vendor_id,
			amount = EXCLUDED.amount,
			status = 'recorded',
			recorded_at = NOW()`,
		requestID, agentID, vendorID, orderTotal)
	if err != nil {
		return err
	}

	_ = s.Audit.Log(ctx, &userID, "agent", "cash.handover.recorded", "cash_handover", nil, nil, map[string]any{"request_id": requestID, "amount_paise": orderTotal}, "", "")
	return nil
}

// VendorCashHandovers returns pending/confirmed cash handovers for the authenticated vendor
func (s *Service) VendorCashHandovers(ctx context.Context, userID string) ([]map[string]any, error) {
	vendorID, err := resolveVendorID(ctx, s.DB, userID)
	if err != nil {
		return nil, err
	}
	rows, err := s.DB.QueryContext(ctx, `
		SELECT ch.id, ch.request_id, o.order_number, a.phone as agent_phone, ch.amount, ch.status,
		       ch.recorded_at, ch.confirmed_at, ch.confirmed_by
		FROM cash_handovers ch
		JOIN delivery_requests dr ON dr.id = ch.request_id
		JOIN orders o ON o.id = dr.order_id
		JOIN delivery_agents a ON a.id = ch.agent_id
		WHERE ch.vendor_id = $1
		ORDER BY ch.recorded_at DESC
		LIMIT 100`, vendorID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []map[string]any{}
	for rows.Next() {
		var id, requestID, orderNumber, agentPhone string
		var amount float64
		var status string
		var recordedAt, confirmedAt sql.NullTime
		var confirmedBy sql.NullString
		if err := rows.Scan(&id, &requestID, &orderNumber, &agentPhone, &amount, &status, &recordedAt, &confirmedAt, &confirmedBy); err != nil {
			return nil, err
		}
		item := map[string]any{
			"id":           id,
			"request_id":   requestID,
			"order_number": orderNumber,
			"agent_phone":  agentPhone,
			"amount":       amount,
			"status":       status,
			"recorded_at":  recordedAt.Time,
		}
		if confirmedAt.Valid {
			item["confirmed_at"] = confirmedAt.Time
		}
		if confirmedBy.Valid {
			item["confirmed_by"] = confirmedBy.String
		}
		out = append(out, item)
	}
	return out, rows.Err()
}

// ConfirmCashHandover confirms a cash handover by the vendor
func (s *Service) ConfirmCashHandover(ctx context.Context, userID, handoverID string) error {
	vendorID, err := resolveVendorID(ctx, s.DB, userID)
	if err != nil {
		return err
	}

	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// Verify the handover belongs to this vendor and is in recorded status
	var agentID, requestID string
	err = tx.QueryRowContext(ctx, `
		SELECT ch.agent_id, ch.request_id
		FROM cash_handovers ch
		WHERE ch.id = $1 AND ch.vendor_id = $2 AND ch.status = 'recorded' FOR UPDATE`, handoverID, vendorID).Scan(&agentID, &requestID)
	if errors.Is(err, sql.ErrNoRows) {
		return httpxerrors.New(http.StatusNotFound, "NOT_FOUND", "Cash handover not found or already confirmed")
	}
	if err != nil {
		return err
	}

	// Confirm the handover
	_, err = tx.ExecContext(ctx, `
		UPDATE cash_handovers SET
			status = 'confirmed',
			confirmed_at = NOW(),
			confirmed_by = $1
		WHERE id = $2`, userID, handoverID)
	if err != nil {
		return err
	}

	// Update order payment status to paid
	_, err = tx.ExecContext(ctx, `
		UPDATE orders SET payment_status='paid', updated_at=NOW()
		WHERE id = (SELECT order_id FROM delivery_requests WHERE id=$1)`, requestID)
	if err != nil {
		return err
	}

	if err = tx.Commit(); err != nil {
		return err
	}

	_ = s.Audit.Log(ctx, &userID, "vendor", "cash.handover.confirmed", "cash_handover", &handoverID, nil, map[string]any{"request_id": requestID}, "", "")
	return nil
}

// AdminCashHandovers returns all cash handovers for admin review
func (s *Service) AdminCashHandovers(ctx context.Context) ([]map[string]any, error) {
	rows, err := s.DB.QueryContext(ctx, `
		SELECT ch.id, ch.request_id, o.order_number, v.business_name as vendor_name,
		       a.phone as agent_phone, ch.amount, ch.status, ch.recorded_at,
		       ch.confirmed_at, ch.confirmed_by
		FROM cash_handovers ch
		JOIN delivery_requests dr ON dr.id = ch.request_id
		JOIN orders o ON o.id = dr.order_id
		JOIN vendors v ON v.id = ch.vendor_id
		JOIN delivery_agents a ON a.id = ch.agent_id
		ORDER BY ch.recorded_at DESC
		LIMIT 200`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []map[string]any{}
	for rows.Next() {
		var id, requestID, orderNumber, vendorName, agentPhone string
		var amount float64
		var status string
		var recordedAt, confirmedAt sql.NullTime
		var confirmedBy sql.NullString
		if err := rows.Scan(&id, &requestID, &orderNumber, &vendorName, &agentPhone, &amount, &status, &recordedAt, &confirmedAt, &confirmedBy); err != nil {
			return nil, err
		}
		item := map[string]any{
			"id":           id,
			"request_id":   requestID,
			"order_number": orderNumber,
			"vendor_name":  vendorName,
			"agent_phone":  agentPhone,
			"amount":       amount,
			"status":       status,
			"recorded_at":  recordedAt.Time,
		}
		if confirmedAt.Valid {
			item["confirmed_at"] = confirmedAt.Time
		}
		if confirmedBy.Valid {
			item["confirmed_by"] = confirmedBy.String
		}
		out = append(out, item)
	}
	return out, rows.Err()
}

// ListPayouts returns payout batches for admin
func (s *Service) ListPayouts(ctx context.Context) ([]map[string]any, error) {
	rows, err := s.DB.QueryContext(ctx, `
		SELECT b.id, b.week_start, b.week_end, b.status, b.total_paise,
		       (SELECT COUNT(*) FROM agent_earnings e WHERE e.payout_batch_id = b.id) as item_count,
		       b.payment_reference, b.created_at, b.updated_at
		FROM payout_batches b
		ORDER BY b.week_start DESC
		LIMIT 100`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []map[string]any{}
	for rows.Next() {
		var id, paymentRef string
		var weekStart, weekEnd time.Time
		var status string
		var totalPaise, itemCount int64
		var createdAt, updatedAt time.Time
		if err := rows.Scan(&id, &weekStart, &weekEnd, &status, &totalPaise, &itemCount, &paymentRef, &createdAt, &updatedAt); err != nil {
			return nil, err
		}
		out = append(out, map[string]any{
			"id":                id,
			"week_start":        weekStart,
			"week_end":          weekEnd,
			"status":            status,
			"total_paise":       totalPaise,
			"item_count":        itemCount,
			"payment_reference": paymentRef,
			"created_at":        createdAt,
			"updated_at":        updatedAt,
		})
	}
	return out, rows.Err()
}

// CreatePayout creates a new weekly payout batch
func (s *Service) CreatePayout(ctx context.Context, adminID string) (map[string]any, error) {
	now := time.Now()
	weekStart := now.Truncate(24 * time.Hour)
	for weekStart.Weekday() != time.Monday {
		weekStart = weekStart.AddDate(0, 0, -1)
	}
	weekEnd := weekStart.AddDate(0, 0, 6)

	var batchID string
	err := s.DB.QueryRowContext(ctx, `
		INSERT INTO payout_batches(week_start, week_end, created_by)
		VALUES($1, $2, $3)
		RETURNING id`, weekStart.Format("2006-01-02"), weekEnd.Format("2006-01-02"), adminID).Scan(&batchID)
	if err != nil {
		return nil, err
	}

	_, err = s.DB.ExecContext(ctx, `
		UPDATE agent_earnings SET payout_batch_id = $1
		WHERE payout_batch_id IS NULL
		  AND earned_at >= $2::date AND earned_at < ($2::date + 7)`, batchID, weekStart.Format("2006-01-02"))
	if err != nil {
		return nil, err
	}

	_, err = s.DB.ExecContext(ctx, `
		UPDATE payout_batches SET total_paise = (
			SELECT COALESCE(SUM(amount_paise), 0) FROM agent_earnings WHERE payout_batch_id = $1
		) WHERE id = $1`, batchID)
	if err != nil {
		return nil, err
	}

	var paymentRef string
	var status string
	var totalPaise, itemCount int64
	var createdAt, updatedAt time.Time
	err = s.DB.QueryRowContext(ctx, `
		SELECT b.id, b.week_start, b.week_end, b.status, b.total_paise,
		       (SELECT COUNT(*) FROM agent_earnings e WHERE e.payout_batch_id = b.id),
		       b.payment_reference, b.created_at, b.updated_at
		FROM payout_batches b WHERE b.id = $1`, batchID).Scan(
		&batchID, &weekStart, &weekEnd, &status, &totalPaise, &itemCount, &paymentRef, &createdAt, &updatedAt)
	if err != nil {
		return nil, err
	}
	batch := map[string]any{
		"id":                batchID,
		"week_start":        weekStart,
		"week_end":          weekEnd,
		"status":            status,
		"total_paise":       totalPaise,
		"item_count":        itemCount,
		"payment_reference": paymentRef,
		"created_at":        createdAt,
		"updated_at":        updatedAt,
	}

	_ = s.Audit.Log(ctx, &adminID, "admin", "payout.created", "payout_batch", &batchID, nil, map[string]any{"week_start": weekStart.Format("2006-01-02")}, "", "")
	return batch, nil
}

// PayoutDetail returns detailed information about a payout batch
func (s *Service) PayoutDetail(ctx context.Context, batchID string) (map[string]any, error) {
	if !uuidPattern.MatchString(batchID) {
		return nil, httpxerrors.New(http.StatusBadRequest, "INVALID_ID", "Invalid payout batch ID")
	}
	var paymentRef, createdBy, reviewedBy, approvedBy, recordedBy string
	var weekStart, weekEnd time.Time
	var status string
	var totalPaise, itemCount int64
	var createdAt, updatedAt time.Time
	err := s.DB.QueryRowContext(ctx, `
		SELECT b.id, b.week_start, b.week_end, b.status, b.total_paise,
		       (SELECT COUNT(*) FROM agent_earnings e WHERE e.payout_batch_id = b.id),
		       b.payment_reference, b.created_at, b.updated_at,
		       b.created_by, b.reviewed_by, b.approved_by, b.recorded_by
		FROM payout_batches b WHERE b.id = $1`, batchID).Scan(
		&batchID, &weekStart, &weekEnd, &status, &totalPaise, &itemCount, &paymentRef,
		&createdAt, &updatedAt, &createdBy, &reviewedBy, &approvedBy, &recordedBy)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, httpxerrors.New(http.StatusNotFound, "NOT_FOUND", "Payout batch not found")
	}
	if err != nil {
		return nil, err
	}
	batch := map[string]any{
		"id":                batchID,
		"week_start":        weekStart,
		"week_end":          weekEnd,
		"status":            status,
		"total_paise":       totalPaise,
		"item_count":        itemCount,
		"payment_reference": paymentRef,
		"created_at":        createdAt,
		"updated_at":        updatedAt,
		"created_by":        createdBy,
		"reviewed_by":       reviewedBy,
		"approved_by":       approvedBy,
		"recorded_by":       recordedBy,
	}

	// Get items
	rows, err := s.DB.QueryContext(ctx, `
		SELECT e.request_id, o.order_number, e.amount_paise, e.earned_at, a.phone as agent_phone
		FROM agent_earnings e
		JOIN delivery_requests dr ON dr.id = e.request_id
		JOIN orders o ON o.id = dr.order_id
		JOIN delivery_agents a ON a.id = e.agent_id
		WHERE e.payout_batch_id = $1
		ORDER BY a.phone, e.earned_at`, batchID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []map[string]any{}
	for rows.Next() {
		var requestID, orderNumber, agentPhone string
		var amountPaise int64
		var earnedAt time.Time
		if err := rows.Scan(&requestID, &orderNumber, &amountPaise, &earnedAt, &agentPhone); err != nil {
			return nil, err
		}
		items = append(items, map[string]any{
			"delivery_id":  requestID,
			"order_number": orderNumber,
			"amount_paise": amountPaise,
			"earned_at":    earnedAt,
			"agent_phone":  agentPhone,
		})
	}
	batch["items"] = items
	return batch, rows.Err()
}

// AdvancePayout advances a payout batch through its lifecycle
func (s *Service) AdvancePayout(ctx context.Context, adminID, batchID, action, reference string) error {
	if !uuidPattern.MatchString(batchID) {
		return httpxerrors.New(http.StatusBadRequest, "INVALID_ID", "Invalid payout batch ID")
	}

	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var currentStatus string
	err = tx.QueryRowContext(ctx, `SELECT status FROM payout_batches WHERE id=$1 FOR UPDATE`, batchID).Scan(&currentStatus)
	if errors.Is(err, sql.ErrNoRows) {
		return httpxerrors.New(http.StatusNotFound, "NOT_FOUND", "Payout batch not found")
	}
	if err != nil {
		return err
	}

	var nextStatus string
	switch action {
	case "review":
		if currentStatus != "draft" {
			return httpxerrors.New(http.StatusConflict, "INVALID_ACTION", "Can only review draft payouts")
		}
		nextStatus = "reviewed"
	case "approve":
		if currentStatus != "reviewed" {
			return httpxerrors.New(http.StatusConflict, "INVALID_ACTION", "Can only approve reviewed payouts")
		}
		nextStatus = "approved"
	case "record":
		if currentStatus != "approved" {
			return httpxerrors.New(http.StatusConflict, "INVALID_ACTION", "Can only record approved payouts")
		}
		nextStatus = "recorded"
		if reference == "" {
			return httpxerrors.New(http.StatusBadRequest, "VALIDATION_ERROR", "Payment reference required for recording")
		}
	case "cancel":
		if currentStatus == "recorded" {
			return httpxerrors.New(http.StatusConflict, "INVALID_ACTION", "Cannot cancel recorded payout")
		}
		nextStatus = "cancelled"
	default:
		return httpxerrors.New(http.StatusBadRequest, "VALIDATION_ERROR", "Invalid action")
	}

	updateQuery := `UPDATE payout_batches SET status=$2, updated_at=NOW()`
	args := []any{batchID, nextStatus}
	if action == "review" {
		updateQuery += ", reviewed_by=$3"
		args = append(args, adminID)
	} else if action == "approve" {
		updateQuery += ", approved_by=$3"
		args = append(args, adminID)
	} else if action == "record" {
		updateQuery += ", recorded_by=$3, payment_reference=$4"
		args = append(args, adminID, reference)
	} else if action == "cancel" {
		// On cancel, release the earnings back to unpaid
		_, err = tx.ExecContext(ctx, `UPDATE agent_earnings SET payout_batch_id=NULL WHERE payout_batch_id=$1`, batchID)
		if err != nil {
			return err
		}
	}
	updateQuery += " WHERE id=$1"
	if _, err = tx.ExecContext(ctx, updateQuery, args...); err != nil {
		return err
	}

	if err = tx.Commit(); err != nil {
		return err
	}

	_ = s.Audit.Log(ctx, &adminID, "admin", "payout."+action, "payout_batch", &batchID, map[string]any{"status": currentStatus}, map[string]any{"status": nextStatus}, "", "")
	return nil
}

// Helper function to resolve vendor ID from user ID
func resolveVendorID(ctx context.Context, db *sql.DB, userID string) (string, error) {
	var vendorID string
	err := db.QueryRowContext(ctx, `SELECT id FROM vendors WHERE owner_user_id=$1`, userID).Scan(&vendorID)
	if errors.Is(err, sql.ErrNoRows) {
		return "", httpxerrors.New(http.StatusNotFound, "NOT_FOUND", "Vendor profile not found")
	}
	if err != nil {
		return "", err
	}
	return vendorID, nil
}
