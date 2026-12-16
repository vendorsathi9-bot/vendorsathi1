package repository

import (
	"context"

	"github.com/vendorsaathi/vendorsaathi/backend/internal/inventory/domain"
)

type Repository interface {
	FindReservation(ctx context.Context, orderItemID string) (domain.Reservation, error)
	Reserve(ctx context.Context, in domain.ReserveInput) ([]domain.Reservation, error)
	Release(ctx context.Context, in domain.ReleaseInput) (domain.Reservation, error)
	Consume(ctx context.Context, in domain.ConsumeInput) (domain.Reservation, error)
}
