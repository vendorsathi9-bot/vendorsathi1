package domain

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// OrderStatus represents the canonical order lifecycle state
type OrderStatus string

const (
	OrderStatusPlaced         OrderStatus = "placed"           // Awaiting vendor response
	OrderStatusAccepted       OrderStatus = "accepted"         // Vendor accepted
	OrderStatusRejected       OrderStatus = "rejected"         // Vendor rejected
	OrderStatusTimedOut       OrderStatus = "timed_out"        // Vendor response timeout
	OrderStatusPreparing      OrderStatus = "preparing"        // Vendor preparing
	OrderStatusReady          OrderStatus = "ready"            // Ready for pickup/dispatch
	OrderStatusOutForDelivery OrderStatus = "out_for_delivery" // Assigned to agent
	OrderStatusDelivered      OrderStatus = "delivered"        // Completed
	OrderStatusFailed         OrderStatus = "failed"           // Delivery failed
	OrderStatusCancelled      OrderStatus = "cancelled"        // Cancelled
)

// PaymentStatus represents the payment lifecycle state
type PaymentStatus string

const (
	PaymentStatusPending   PaymentStatus = "pending"
	PaymentStatusPaid      PaymentStatus = "paid"
	PaymentStatusFailed    PaymentStatus = "failed"
	PaymentStatusExpired   PaymentStatus = "expired"
	PaymentStatusRefunded  PaymentStatus = "refunded"
	PaymentStatusNotNeeded PaymentStatus = "not_needed" // For cash/udhaar
)

// FulfilmentType represents the order fulfilment method
type FulfilmentType string

const (
	FulfilmentDelivery FulfilmentType = "delivery"
	FulfilmentPickup   FulfilmentType = "pickup"
)

// PaymentMethod represents the payment method
type PaymentMethod string

const (
	PaymentMethodUPI    PaymentMethod = "upi"
	PaymentMethodCash   PaymentMethod = "cash"
	PaymentMethodUdhaar PaymentMethod = "udhaar"
)

// Money is an integer number of paise
type Money struct{ Paise int64 }

func NewMoney(paise int64) Money { return Money{Paise: paise} }

func (m Money) String() string {
	negative := m.Paise < 0
	v := m.Paise
	if negative {
		v = -v
	}
	s := fmt.Sprintf("%d.%02d", v/100, v%100)
	if negative {
		return "-" + s
	}
	return s
}

func (m Money) MarshalJSON() ([]byte, error) {
	return json.Marshal(m.String())
}

func (m *Money) UnmarshalJSON(b []byte) error {
	var s string
	if err := json.Unmarshal(b, &s); err != nil {
		return err
	}
	return m.FromString(s)
}

func (m *Money) FromString(s string) error {
	raw := strings.TrimSpace(s)
	if raw == "" || strings.HasPrefix(raw, "-") || strings.HasPrefix(raw, "+") ||
		strings.ContainsAny(raw, "eE \t\r\n") {
		return fmt.Errorf("price must be a non-negative decimal with at most two places")
	}
	parts := strings.Split(raw, ".")
	if len(parts) > 2 || parts[0] == "" {
		return fmt.Errorf("price must be a non-negative decimal with at most two places")
	}
	for _, c := range parts[0] {
		if c < '0' || c > '9' {
			return fmt.Errorf("price must be a non-negative decimal with at most two places")
		}
	}
	whole, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil || whole > (1<<63-1)/100 {
		return fmt.Errorf("price is too large")
	}
	frac := ""
	if len(parts) == 2 {
		if len(parts[1]) > 2 {
			for _, c := range parts[1][2:] {
				if c != '0' {
					return fmt.Errorf("price must have at most two decimal places")
				}
			}
		}
		frac = parts[1]
		if len(frac) > 2 {
			frac = frac[:2]
		}
		for _, c := range frac {
			if c < '0' || c > '9' {
				return fmt.Errorf("price must be a non-negative decimal with at most two places")
			}
		}
	}
	for len(frac) < 2 {
		frac += "0"
	}
	paise, err := strconv.ParseInt(frac, 10, 64)
	if err != nil {
		return err
	}
	m.Paise = whole*100 + paise
	return nil
}

// Order represents a customer order
type Order struct {
	ID                      string         `json:"id"`
	OrderNumber             string         `json:"order_number"`
	CustomerUserID          string         `json:"customer_user_id"`
	VendorID                string         `json:"vendor_id"`
	FulfilmentType          FulfilmentType `json:"fulfilment_type"`
	OrderStatus             OrderStatus    `json:"order_status"`
	PaymentMethod           PaymentMethod  `json:"payment_method"`
	PaymentStatus           PaymentStatus  `json:"payment_status"`
	Subtotal                Money          `json:"subtotal"`
	DeliveryFee             Money          `json:"delivery_fee"`
	PickupFee               Money          `json:"pickup_fee"`
	CommissionBasisSnapshot string         `json:"commission_basis_snapshot"`
	CommissionRateSnapshot  float64        `json:"commission_rate_snapshot"`
	CommissionAmount        Money          `json:"commission_amount"`
	Total                   Money          `json:"total"`
	Currency                string         `json:"currency"`
	DeliveryDistanceMetres  int64          `json:"-"`
	DeliveryAddressSnapshot []byte         `json:"-"`
	VendorResponseExpiresAt *time.Time     `json:"vendor_response_expires_at,omitempty"`
	PaymentExpiresAt        *time.Time     `json:"payment_expires_at,omitempty"`
	AcceptedAt              *time.Time     `json:"accepted_at,omitempty"`
	RejectedAt              *time.Time     `json:"rejected_at,omitempty"`
	ReadyAt                 *time.Time     `json:"ready_at,omitempty"`
	CompletedAt             *time.Time     `json:"completed_at,omitempty"`
	CancelledAt             *time.Time     `json:"cancelled_at,omitempty"`
	FailedAt                *time.Time     `json:"failed_at,omitempty"`
	CancellationReason      *string        `json:"cancellation_reason,omitempty"`
	CreatedAt               time.Time      `json:"created_at"`
	UpdatedAt               time.Time      `json:"updated_at"`
}

// OrderItem represents an immutable line-item snapshot
type OrderItem struct {
	ID                   string    `json:"id"`
	OrderID              string    `json:"order_id"`
	ProductID            string    `json:"product_id"`
	VariantID            *string   `json:"variant_id,omitempty"`
	ProductNameSnapshot  string    `json:"product_name_snapshot"`
	VariantLabelSnapshot *string   `json:"variant_label_snapshot,omitempty"`
	UnitPriceSnapshot    Money     `json:"unit_price_snapshot"`
	Quantity             int       `json:"quantity"`
	LineTotal            Money     `json:"line_total"`
	CreatedAt            time.Time `json:"created_at"`
}

// OrderCreateRequest for creating an order
type OrderCreateRequest struct {
	Items          []OrderCreateItem `json:"items"`
	FulfilmentType FulfilmentType    `json:"fulfilment_type"`
	PaymentMethod  PaymentMethod     `json:"payment_method"`
}

type OrderCreateItem struct {
	ProductID string `json:"product_id"`
	VariantID string `json:"variant_id,omitempty"`
	Quantity  int    `json:"quantity"`
}

// OrderStatusEvent for audit trail
type OrderStatusEvent struct {
	ID          string    `json:"id"`
	OrderID     string    `json:"order_id"`
	FromStatus  *string   `json:"from_status,omitempty"`
	ToStatus    string    `json:"to_status"`
	ActorUserID *string   `json:"actor_user_id,omitempty"`
	ActorType   string    `json:"actor_type"`
	Reason      *string   `json:"reason,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
}

// ValidOrderTransitions defines allowed order state transitions
// Returns true if transition from -> to is allowed
func ValidOrderTransition(from, to OrderStatus) bool {
	transitions := map[OrderStatus][]OrderStatus{
		OrderStatusPlaced:    {OrderStatusAccepted, OrderStatusRejected, OrderStatusTimedOut, OrderStatusCancelled},
		OrderStatusAccepted:  {OrderStatusPreparing, OrderStatusCancelled, OrderStatusRejected},
		OrderStatusPreparing: {OrderStatusReady, OrderStatusCancelled},
		// Pickup orders go straight from ready to delivered at handover; the
		// service only allows this transition for pickup fulfilment.
		OrderStatusReady:          {OrderStatusOutForDelivery, OrderStatusDelivered, OrderStatusCancelled},
		OrderStatusOutForDelivery: {OrderStatusDelivered, OrderStatusFailed},
		OrderStatusRejected:       {}, // Terminal
		OrderStatusTimedOut:       {}, // Terminal
		OrderStatusDelivered:      {}, // Terminal
		OrderStatusFailed:         {}, // Terminal
		OrderStatusCancelled:      {}, // Terminal
	}
	allowed, ok := transitions[from]
	if !ok {
		return false
	}
	for _, t := range allowed {
		if t == to {
			return true
		}
	}
	return false
}

// ValidPaymentTransitions defines allowed payment state transitions
func ValidPaymentTransition(from, to PaymentStatus) bool {
	transitions := map[PaymentStatus][]PaymentStatus{
		PaymentStatusPending:   {PaymentStatusPaid, PaymentStatusFailed, PaymentStatusExpired},
		PaymentStatusPaid:      {PaymentStatusRefunded},
		PaymentStatusFailed:    {},
		PaymentStatusExpired:   {},
		PaymentStatusRefunded:  {},
		PaymentStatusNotNeeded: {},
	}
	allowed, ok := transitions[from]
	if !ok {
		return false
	}
	for _, t := range allowed {
		if t == to {
			return true
		}
	}
	return false
}
