package agentops

import (
	"context"
	"database/sql"
	"errors"
	"net/http"

	"github.com/vendorsaathi/vendorsaathi/backend/internal/audit"
	httpxerrors "github.com/vendorsaathi/vendorsaathi/backend/internal/httpx/errors"
)

type Service struct {
	DB    *sql.DB
	Audit audit.Logger
}
type Status struct {
	ID                  string `json:"id"`
	ApprovalStatus      string `json:"approval_status"`
	AvailabilityStatus  string `json:"availability_status"`
	ActiveDeliveryCount int    `json:"active_delivery_count"`
	MaxActiveDeliveries *int   `json:"max_active_deliveries"`
	EligibleForRequests bool   `json:"eligible_for_requests"`
}

func (s *Service) Get(ctx context.Context, userID string) (Status, error) {
	var status Status
	err := s.DB.QueryRowContext(ctx, `SELECT id,approval_status,availability_status,active_delivery_count FROM delivery_agents WHERE user_id=$1`, userID).Scan(&status.ID, &status.ApprovalStatus, &status.AvailabilityStatus, &status.ActiveDeliveryCount)
	if errors.Is(err, sql.ErrNoRows) {
		return status, httpxerrors.New(http.StatusNotFound, "NOT_FOUND", "Agent profile not found")
	}
	if err != nil {
		return status, err
	}
	var cap int
	err = s.DB.QueryRowContext(ctx, `SELECT max_active_deliveries FROM agent_capacity_settings WHERE id=TRUE`).Scan(&cap)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return status, err
	}
	if err == nil {
		status.MaxActiveDeliveries = &cap
	}
	status.EligibleForRequests = status.ApprovalStatus == "approved" && status.AvailabilityStatus == "available" && status.MaxActiveDeliveries != nil && status.ActiveDeliveryCount < cap
	return status, nil
}
func (s *Service) SetAvailability(ctx context.Context, userID, next, requestID string) (Status, error) {
	if next != "available" && next != "unavailable" {
		return Status{}, httpxerrors.New(http.StatusBadRequest, "VALIDATION_ERROR", "Status must be available or unavailable")
	}
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return Status{}, err
	}
	defer tx.Rollback()
	var id, approval, current string
	var active int
	err = tx.QueryRowContext(ctx, `SELECT id,approval_status,availability_status,active_delivery_count FROM delivery_agents WHERE user_id=$1 FOR UPDATE`, userID).Scan(&id, &approval, &current, &active)
	if errors.Is(err, sql.ErrNoRows) {
		return Status{}, httpxerrors.New(http.StatusNotFound, "NOT_FOUND", "Agent profile not found")
	}
	if err != nil {
		return Status{}, err
	}
	if approval != "approved" {
		return Status{}, httpxerrors.New(http.StatusForbidden, "AGENT_NOT_APPROVED", "Only approved agents can change availability")
	}
	var cap sql.NullInt64
	err = tx.QueryRowContext(ctx, `SELECT max_active_deliveries FROM agent_capacity_settings WHERE id=TRUE`).Scan(&cap)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return Status{}, err
	}
	if next == "available" {
		if !cap.Valid {
			return Status{}, httpxerrors.New(http.StatusServiceUnavailable, "CAPACITY_NOT_CONFIGURED", "Agent capacity is not configured")
		}
		if active >= int(cap.Int64) {
			return Status{}, httpxerrors.New(http.StatusConflict, "AGENT_AT_CAPACITY", "Agent is at active-delivery capacity")
		}
	}
	if _, err = tx.ExecContext(ctx, `UPDATE delivery_agents SET availability_status=$2,updated_at=NOW() WHERE id=$1`, id, next); err != nil {
		return Status{}, err
	}
	if err = tx.Commit(); err != nil {
		return Status{}, err
	}
	if current != next {
		_ = s.Audit.Log(ctx, &userID, "agent", "agent.availability.changed", "delivery_agent", &id, map[string]any{"status": current}, map[string]any{"status": next}, "", requestID)
	}
	return s.Get(ctx, userID)
}
func (s *Service) Capacity(ctx context.Context) (*int, error) {
	var cap int
	err := s.DB.QueryRowContext(ctx, `SELECT max_active_deliveries FROM agent_capacity_settings WHERE id=TRUE`).Scan(&cap)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &cap, nil
}
func (s *Service) SetCapacity(ctx context.Context, adminID string, cap int, requestID string) (int, error) {
	if cap < 1 || cap > 20 {
		return 0, httpxerrors.New(http.StatusBadRequest, "VALIDATION_ERROR", "Maximum active deliveries must be 1 to 20")
	}
	previous, err := s.Capacity(ctx)
	if err != nil {
		return 0, err
	}
	_, err = s.DB.ExecContext(ctx, `INSERT INTO agent_capacity_settings(id,max_active_deliveries,updated_by) VALUES(TRUE,$1,$2) ON CONFLICT(id) DO UPDATE SET max_active_deliveries=EXCLUDED.max_active_deliveries,updated_by=EXCLUDED.updated_by,updated_at=NOW()`, cap, adminID)
	if err != nil {
		return 0, err
	}
	_ = s.Audit.Log(ctx, &adminID, "admin", "agent.capacity.updated", "agent_capacity_settings", nil, map[string]any{"max_active_deliveries": previous}, map[string]any{"max_active_deliveries": cap}, "", requestID)
	return cap, nil
}

type EarningRates struct {
	MinimumPayPaise int64 `json:"minimum_pay_paise"`
	PerKmRatePaise  int64 `json:"per_km_rate_paise"`
}

func (s *Service) GetEarningRates(ctx context.Context) (*EarningRates, error) {
	var rates EarningRates
	err := s.DB.QueryRowContext(ctx, `SELECT minimum_pay_paise,per_km_rate_paise FROM agent_earning_rates WHERE id=TRUE`).Scan(&rates.MinimumPayPaise, &rates.PerKmRatePaise)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &rates, nil
}
func (s *Service) SetEarningRates(ctx context.Context, adminID string, rates EarningRates, requestID string) (EarningRates, error) {
	if rates.MinimumPayPaise < 0 || rates.MinimumPayPaise > 10000000 || rates.PerKmRatePaise < 0 || rates.PerKmRatePaise > 10000000 {
		return EarningRates{}, httpxerrors.New(http.StatusBadRequest, "VALIDATION_ERROR", "Agent pay rates must be between 0 and 10000000 paise")
	}
	previous, err := s.GetEarningRates(ctx)
	if err != nil {
		return EarningRates{}, err
	}
	_, err = s.DB.ExecContext(ctx, `INSERT INTO agent_earning_rates(id,minimum_pay_paise,per_km_rate_paise,updated_by) VALUES(TRUE,$1,$2,$3)
 ON CONFLICT(id) DO UPDATE SET minimum_pay_paise=EXCLUDED.minimum_pay_paise,per_km_rate_paise=EXCLUDED.per_km_rate_paise,updated_by=EXCLUDED.updated_by,updated_at=NOW()`, rates.MinimumPayPaise, rates.PerKmRatePaise, adminID)
	if err != nil {
		return EarningRates{}, err
	}
	_ = s.Audit.Log(ctx, &adminID, "admin", "agent.earning_rates.updated", "agent_earning_rates", nil, map[string]any{"previous": previous}, map[string]any{"rates": rates}, "", requestID)
	return rates, nil
}
