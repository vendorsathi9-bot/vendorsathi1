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

type CreditAccount struct {
	ID                 string     `json:"id"`
	VendorID           string     `json:"vendor_id"`
	CustomerUserID     string     `json:"customer_user_id"`
	CreditLimit        Money      `json:"credit_limit"`
	OutstandingBalance Money      `json:"outstanding_balance"`
	Approved           bool       `json:"approved"`
	ApprovedBy         *string    `json:"approved_by,omitempty"`
	ApprovedAt         *time.Time `json:"approved_at,omitempty"`
	CreatedAt          time.Time  `json:"created_at"`
	UpdatedAt          time.Time  `json:"updated_at"`
}

type CreditTransaction struct {
	ID              string    `json:"id"`
	CreditAccountID string    `json:"credit_account_id"`
	OrderID         *string   `json:"order_id,omitempty"`
	TransactionType string    `json:"transaction_type"` // credit, repayment, reversal
	Amount          Money     `json:"amount"`
	BalanceAfter    Money     `json:"balance_after"`
	ActorUserID     string    `json:"actor_user_id"`
	ReferenceType   *string   `json:"reference_type,omitempty"`
	ReferenceID     *string   `json:"reference_id,omitempty"`
	IdempotencyKey  string    `json:"idempotency_key"`
	Note            *string   `json:"note,omitempty"`
	CreatedAt       time.Time `json:"created_at"`
}

type ApproveCreditRequest struct {
	CreditLimit Money `json:"credit_limit"`
}

type RepaymentRequest struct {
	Amount    Money   `json:"amount"`
	Method    string  `json:"method"` // cash, upi
	Reference *string `json:"reference,omitempty"`
}

type CreditSummary struct {
	TotalCreditLimit  Money `json:"total_credit_limit"`
	TotalOutstanding  Money `json:"total_outstanding"`
	ApprovedCustomers int   `json:"approved_customers"`
	PendingApprovals  int   `json:"pending_approvals"`
}
