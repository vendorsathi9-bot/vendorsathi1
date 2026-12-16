package domain

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"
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

func (m *Money) UnmarshalJSON(b []byte) error {
	raw := strings.TrimSpace(string(b))
	if len(raw) >= 2 && raw[0] == '"' && raw[len(raw)-1] == '"' {
		var s string
		if err := json.Unmarshal(b, &s); err != nil {
			return err
		}
		raw = strings.TrimSpace(s)
	}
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

func (m Money) MarshalJSON() ([]byte, error) {
	return json.Marshal(m.String())
}

func (m Money) PaiseValue() int64 {
	return m.Paise
}

type PaymentMethod string

const (
	PaymentMethodUPI    PaymentMethod = "upi"
	PaymentMethodCash   PaymentMethod = "cash"
	PaymentMethodUdhaar PaymentMethod = "udhaar"
)

type PaymentStatus string

const (
	PaymentStatusPending   PaymentStatus = "pending"
	PaymentStatusPaid      PaymentStatus = "paid"
	PaymentStatusFailed    PaymentStatus = "failed"
	PaymentStatusExpired   PaymentStatus = "expired"
	PaymentStatusRefunded  PaymentStatus = "refunded"
	PaymentStatusNotNeeded PaymentStatus = "not_needed" // For cash/udhaar
)

type Payment struct {
	ID                        string     `json:"id"`
	OrderID                   string     `json:"order_id"`
	Method                    string     `json:"method"`             // upi, cash, udhaar
	Provider                  *string    `json:"provider,omitempty"` // razorpay for UPI
	ProviderOrderReference    *string    `json:"provider_order_reference,omitempty"`
	ProviderPaymentReference  *string    `json:"provider_payment_reference,omitempty"`
	ProviderSignatureVerified bool       `json:"provider_signature_verified"`
	Amount                    Money      `json:"amount"`
	Currency                  string     `json:"currency"`
	Status                    string     `json:"status"` // created, pending, paid, failed, expired, refunded, partially_refunded
	VerifiedAt                *time.Time `json:"verified_at,omitempty"`
	ExpiresAt                 *time.Time `json:"expires_at,omitempty"`
	CreatedAt                 time.Time  `json:"created_at"`
	UpdatedAt                 time.Time  `json:"updated_at"`
}

type WebhookEvent struct {
	ID               string     `json:"id"`
	Provider         string     `json:"provider"` // razorpay
	ProviderEventID  string     `json:"provider_event_id"`
	EventType        string     `json:"event_type"`
	SignatureValid   bool       `json:"signature_valid"`
	ProcessingStatus string     `json:"processing_status"` // received, processed, ignored, failed
	PaymentID        *string    `json:"payment_id,omitempty"`
	ReceivedAt       time.Time  `json:"received_at"`
	ProcessedAt      *time.Time `json:"processed_at,omitempty"`
	FailureCode      *string    `json:"failure_code,omitempty"`
	PayloadRedacted  []byte     `json:"payload_redacted,omitempty"`
}

type RazorpayCreateResponse struct {
	PaymentID       string `json:"payment_id"`
	Provider        string `json:"provider"`
	ProviderOrderID string `json:"provider_order_id"`
	Amount          string `json:"amount"`
	Currency        string `json:"currency"`
	Status          string `json:"status"`
	ExpiresAt       string `json:"expires_at"`
	CheckoutKeyID   string `json:"checkout_key_id"`
}

type RazorpayVerifyRequest struct {
	ProviderOrderID   string `json:"provider_order_id"`
	ProviderPaymentID string `json:"provider_payment_id"`
	Signature         string `json:"signature"`
}
