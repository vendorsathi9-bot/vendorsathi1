package repository

import (
	"context"
	"errors"
	"time"

	"github.com/vendorsaathi/vendorsaathi/backend/internal/orders/domain"
)

type Repository interface {
	// Order CRUD
	CreateOrder(ctx context.Context, order *domain.Order, items []domain.OrderItem, idempotencyKey string) error
	GetOrder(ctx context.Context, id string) (*domain.Order, []domain.OrderItem, error)
	GetOrderByNumber(ctx context.Context, number string) (*domain.Order, []domain.OrderItem, error)
	UpdateOrderStatus(ctx context.Context, id string, newStatus domain.OrderStatus, actorUserID string, actorType string, reason *string) error
	MarkDeliveryReady(ctx context.Context, id, vendorUserID string) error
	UpdateOrderPaymentStatus(ctx context.Context, id string, paymentStatus domain.PaymentStatus) error
	SetOrderVendorResponseDeadline(ctx context.Context, id string, expiresAt time.Time) error
	SetOrderPaymentDeadline(ctx context.Context, id string, expiresAt time.Time) error

	// Order listing
	ListCustomerOrders(ctx context.Context, customerUserID string, limit int, cursor string) ([]domain.Order, string, error)
	ListVendorOrders(ctx context.Context, vendorID string, status *domain.OrderStatus, limit int, cursor string) ([]domain.Order, string, error)

	// Order status events
	RecordStatusEvent(ctx context.Context, event *domain.OrderStatusEvent) error
	GetStatusEvents(ctx context.Context, orderID string) ([]domain.OrderStatusEvent, error)

	// Order items
	GetOrderItems(ctx context.Context, orderID string) ([]domain.OrderItem, error)

	// Idempotency
	CheckOrderIdempotency(ctx context.Context, key string) (bool, error)
	RecordOrderIdempotency(ctx context.Context, key string, orderID string) error
	GetOrderIDByIdempotencyKey(ctx context.Context, key string) (string, error)

	// Timeout sweeper
	ListExpiredPlacedOrderIDs(ctx context.Context, before time.Time, limit int) ([]string, error)
	ListExpiredUnpaidOrderIDs(ctx context.Context, before time.Time, limit int) ([]string, error)
}

var (
	ErrOrderNotFound               = errors.New("order not found")
	ErrDuplicateIdempotency        = errors.New("duplicate idempotency key")
	ErrDeliverySnapshotUnavailable = errors.New("delivery snapshot unavailable")
	ErrEarningRatesUnavailable     = errors.New("agent earning rates unavailable")
)

func IsOrderNotFound(err error) bool {
	return errors.Is(err, ErrOrderNotFound)
}
