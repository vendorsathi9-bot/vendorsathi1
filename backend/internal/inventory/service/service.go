package service

import (
	"context"
	"errors"
	"strings"

	"github.com/vendorsaathi/vendorsaathi/backend/internal/audit"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/inventory/domain"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/inventory/repository"
)

type Service struct {
	Repo  repository.Repository
	Audit audit.Logger
}

func New(repo repository.Repository, logger audit.Logger) *Service {
	return &Service{Repo: repo, Audit: logger}
}

func (s *Service) Reserve(ctx context.Context, in domain.ReserveInput) ([]domain.Reservation, error) {
	if err := domain.ValidateReserve(in); err != nil {
		return nil, domain.ErrValidation
	}
	in.IdempotencyKey = strings.TrimSpace(in.IdempotencyKey)
	in.ActorType = normalizeActor(in.ActorType, "vendor")

	reservations, err := s.Repo.Reserve(ctx, in)
	if err != nil {
		return nil, err
	}
	for _, r := range reservations {
		if !r.AppliedNow {
			continue
		}
		entityID := r.ID
		_ = s.Audit.Log(ctx, &in.OwnerUserID, in.ActorType, "inventory.reservation.created",
			"stock_reservation", &entityID, nil, map[string]any{
				"order_item_id": r.OrderItemID,
				"product_id":    r.ProductID,
				"quantity":      r.Quantity,
			}, "", in.RequestID)
	}
	return reservations, nil
}

func (s *Service) Release(ctx context.Context, in domain.ReleaseInput) (domain.Reservation, error) {
	if err := domain.ValidateRelease(in); err != nil {
		return domain.Reservation{}, domain.ErrValidation
	}
	in.IdempotencyKey = strings.TrimSpace(in.IdempotencyKey)
	in.Reason = strings.TrimSpace(in.Reason)
	in.ActorType = normalizeActor(in.ActorType, "system")

	r, err := s.Repo.Release(ctx, in)
	if err != nil {
		return domain.Reservation{}, err
	}
	if r.AppliedNow {
		entityID := r.ID
		_ = s.Audit.Log(ctx, nullableActor(in.ActorUserID), in.ActorType,
			"inventory.reservation.released", "stock_reservation", &entityID,
			map[string]any{"status": domain.StatusReserved},
			map[string]any{"status": domain.StatusReleased, "reason": in.Reason}, "", in.RequestID)
	}
	return r, nil
}

func (s *Service) Consume(ctx context.Context, in domain.ConsumeInput) (domain.Reservation, error) {
	if err := domain.ValidateConsume(in); err != nil {
		return domain.Reservation{}, domain.ErrValidation
	}
	in.IdempotencyKey = strings.TrimSpace(in.IdempotencyKey)
	in.ActorType = normalizeActor(in.ActorType, "system")

	r, err := s.Repo.Consume(ctx, in)
	if err != nil {
		return domain.Reservation{}, err
	}
	if r.AppliedNow {
		entityID := r.ID
		_ = s.Audit.Log(ctx, nullableActor(in.ActorUserID), in.ActorType,
			"inventory.reservation.consumed", "stock_reservation", &entityID,
			map[string]any{"status": domain.StatusReserved},
			map[string]any{"status": domain.StatusConsumed}, "", in.RequestID)
	}
	return r, nil
}

func normalizeActor(actor, fallback string) string {
	actor = strings.TrimSpace(strings.ToLower(actor))
	switch actor {
	case "customer", "vendor", "agent", "admin", "system":
		return actor
	default:
		return fallback
	}
}

func nullableActor(id string) *string {
	if id == "" {
		return nil
	}
	return &id
}

// IsNotFound is a convenience for callers that need to distinguish a missing
// reservation from a business-state conflict without importing the repository.
func IsNotFound(err error) bool {
	return errors.Is(err, domain.ErrNotFound)
}
