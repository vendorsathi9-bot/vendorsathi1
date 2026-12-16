package repository

import (
	"context"
	"errors"
	"time"

	"github.com/vendorsaathi/vendorsaathi/backend/internal/payments/domain"
)

type Repository interface {
	CreatePayment(ctx context.Context, payment *domain.Payment) error
	GetPayment(ctx context.Context, id string) (*domain.Payment, error)
	GetPaymentByOrderID(ctx context.Context, orderID string) (*domain.Payment, error)
	GetPaymentByProviderOrderID(ctx context.Context, providerOrderID string) (*domain.Payment, error)
	UpdatePaymentStatus(ctx context.Context, id, status string, verifiedAt *time.Time) error
	UpdatePaymentProviderRefs(ctx context.Context, id string, providerOrderRef, providerPaymentRef *string) error
	UpdatePaymentVerified(ctx context.Context, id string) error

	CreateWebhookEvent(ctx context.Context, event *domain.WebhookEvent) error
	GetWebhookEvent(ctx context.Context, providerEventID string) (*domain.WebhookEvent, error)
	UpdateWebhookEventStatus(ctx context.Context, id, status string) error
}

var (
	ErrPaymentNotFound = errors.New("payment not found")
)

func IsPaymentNotFound(err error) bool {
	return errors.Is(err, ErrPaymentNotFound)
}
