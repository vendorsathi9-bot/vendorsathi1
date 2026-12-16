package domain

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"
)

var (
	ErrNotFound          = errors.New("not found")
	ErrConflict          = errors.New("conflict")
	ErrForbidden         = errors.New("forbidden")
	ErrInvalidState      = errors.New("invalid inventory state")
	ErrInsufficientStock = errors.New("insufficient stock")
	ErrValidation        = errors.New("validation error")
)

const MaxIdempotencyKeyLen = 100

var (
	idempotencyKeyPattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._:-]*$`)
	uuidPattern           = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)
)

// ReservationStatus is authoritative in PostgreSQL; these constants keep the
// Go layer and the database check constraint in agreement.
type ReservationStatus string

const (
	StatusReserved ReservationStatus = "reserved"
	StatusReleased ReservationStatus = "released"
	StatusConsumed ReservationStatus = "consumed"
)

// EventType values match the inventory_events check constraint. quantity_delta
// always describes the change in AVAILABLE quantity, not only physical stock.
type EventType string

const (
	EventReservation      EventType = "reservation"
	EventRelease          EventType = "release"
	EventConsumption      EventType = "consumption"
	EventManualAdjustment EventType = "manual_adjustment"
	EventCorrection       EventType = "correction"
)

type Reservation struct {
	ID             string            `json:"id"`
	OrderItemID    string            `json:"order_item_id"`
	ProductID      string            `json:"product_id"`
	Quantity       int               `json:"quantity"`
	Status         ReservationStatus `json:"status"`
	ReservedAt     time.Time         `json:"reserved_at"`
	ReleasedAt     *time.Time        `json:"released_at,omitempty"`
	ConsumedAt     *time.Time        `json:"consumed_at,omitempty"`
	ReleaseReason  *string           `json:"release_reason,omitempty"`
	IdempotencyKey string            `json:"idempotency_key"`

	// AppliedNow is true only when this call changed state. It is not stored.
	AppliedNow bool `json:"-"`
}

type ReservationLine struct {
	OrderItemID string
	ProductID   string
	Quantity    int
}

type ReserveInput struct {
	IdempotencyKey string
	OwnerUserID    string
	OrderID        string
	ActorType      string
	Lines          []ReservationLine
	RequestID      string
}

type ReleaseInput struct {
	OrderItemID    string
	IdempotencyKey string
	Reason         string
	ActorUserID    string
	ActorType      string
	RequestID      string
}

type ConsumeInput struct {
	OrderItemID    string
	IdempotencyKey string
	ActorUserID    string
	ActorType      string
	RequestID      string
}

func ValidateIdempotencyKey(key string) error {
	if key == "" || len(key) > MaxIdempotencyKeyLen || !idempotencyKeyPattern.MatchString(key) {
		return fmt.Errorf("idempotency key must be 1 to %d characters using letters, digits, dot, underscore, colon or hyphen", MaxIdempotencyKeyLen)
	}
	return nil
}

func ValidateUUID(value, field string) error {
	if !uuidPattern.MatchString(value) {
		return fmt.Errorf("%s must be a UUID", field)
	}
	return nil
}

// ReservationKey is stored in stock_reservations. Including the order item
// allows one order-acceptance idempotency key to cover multiple lines without
// colliding on the table's unique key.
func ReservationKey(base, orderItemID string) string {
	return base + "|reserve|" + orderItemID
}

func EventKey(base, operation, orderItemID string) string {
	return base + "|" + operation + "|" + orderItemID
}

func ValidateReserve(in ReserveInput) error {
	if err := ValidateIdempotencyKey(in.IdempotencyKey); err != nil {
		return err
	}
	if err := ValidateUUID(in.OwnerUserID, "owner_user_id"); err != nil {
		return err
	}
	if err := ValidateUUID(in.OrderID, "order_id"); err != nil {
		return err
	}
	if len(in.Lines) == 0 {
		return errors.New("at least one order item is required")
	}
	seen := make(map[string]struct{}, len(in.Lines))
	for _, line := range in.Lines {
		if err := ValidateUUID(line.OrderItemID, "order_item_id"); err != nil {
			return err
		}
		if err := ValidateUUID(line.ProductID, "product_id"); err != nil {
			return err
		}
		if line.Quantity <= 0 {
			return errors.New("quantity must be positive")
		}
		if _, duplicate := seen[line.OrderItemID]; duplicate {
			return fmt.Errorf("duplicate order item %s", line.OrderItemID)
		}
		seen[line.OrderItemID] = struct{}{}
		if len(ReservationKey(in.IdempotencyKey, line.OrderItemID)) > 160 {
			return errors.New("idempotency key is too long for a reservation line")
		}
	}
	return nil
}

func ValidateRelease(in ReleaseInput) error {
	if err := ValidateUUID(in.OrderItemID, "order_item_id"); err != nil {
		return err
	}
	if err := ValidateIdempotencyKey(in.IdempotencyKey); err != nil {
		return err
	}
	reason := strings.TrimSpace(in.Reason)
	if reason == "" || len(reason) > 500 {
		return errors.New("release reason must be 1 to 500 characters")
	}
	if in.ActorUserID != "" {
		if err := ValidateUUID(in.ActorUserID, "actor_user_id"); err != nil {
			return err
		}
	}
	return nil
}

func ValidateConsume(in ConsumeInput) error {
	if err := ValidateUUID(in.OrderItemID, "order_item_id"); err != nil {
		return err
	}
	if err := ValidateIdempotencyKey(in.IdempotencyKey); err != nil {
		return err
	}
	if in.ActorUserID != "" {
		if err := ValidateUUID(in.ActorUserID, "actor_user_id"); err != nil {
			return err
		}
	}
	return nil
}
