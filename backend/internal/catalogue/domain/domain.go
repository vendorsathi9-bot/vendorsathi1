package domain

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// Money is an integer number of paise. JSON carries a fixed-point string so
// clients never parse a floating-point currency value.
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

type Category struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Slug        string    `json:"slug"`
	Description *string   `json:"description"`
	Active      bool      `json:"active"`
	SortOrder   int       `json:"sort_order"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type CategoryInput struct {
	Name        string
	Slug        string
	Description *string
	SortOrder   int
}

// CategoryUpdate uses pointers so PATCH can change one field without erasing
// the others. A nil Description means "leave unchanged"; ClearDescription is
// the explicit null case.
type CategoryUpdate struct {
	Name             *string
	Slug             *string
	Description      *string
	ClearDescription bool
	SortOrder        *int
}

type Variant struct {
	ID        string    `json:"id"`
	ProductID string    `json:"product_id"`
	Label     string    `json:"label"`
	Price     Money     `json:"price"`
	Active    bool      `json:"active"`
	SortOrder int       `json:"sort_order"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Product struct {
	ID                 string     `json:"id"`
	VendorID           string     `json:"vendor_id"`
	CategoryID         string     `json:"category_id"`
	Name               string     `json:"name"`
	Description        *string    `json:"description"`
	BasePrice          Money      `json:"base_price"`
	StockQuantity      int        `json:"stock_quantity"`
	ReservedQuantity   int        `json:"reserved_quantity"`
	AvailableQuantity  int        `json:"available_quantity"`
	ManualAvailability bool       `json:"manual_availability"`
	ImageKey           *string    `json:"image_key"`
	ImageURL           *string    `json:"image_url"`
	SoftDeletedAt      *time.Time `json:"soft_deleted_at"`
	Orderable          bool       `json:"orderable"`
	CreatedAt          time.Time  `json:"created_at"`
	UpdatedAt          time.Time  `json:"updated_at"`
	Variants           []Variant  `json:"variants"`
}

// ProductInput is used for create; pointers in ProductUpdate distinguish an
// omitted field from an explicit zero/false value.
type ProductInput struct {
	CategoryID         string
	Name               string
	Description        *string
	BasePrice          Money
	StockQuantity      int
	ManualAvailability bool
	ImageKey           *string
}

type ProductUpdate struct {
	CategoryID         *string
	Name               *string
	Description        *string
	ClearDescription   bool
	BasePrice          *Money
	StockQuantity      *int
	ManualAvailability *bool
	ImageKey           *string
	ClearImageKey      bool
}

type VariantInput struct {
	Label  string
	Price  Money
	Active bool
}

type VariantUpdate struct {
	Label  *string
	Price  *Money
	Active *bool
}

// IsOrderable mirrors the documented availability derivation. The database
// query computes this from joins; this helper is used by repository scans and
// unit tests so both paths agree.
func IsOrderable(vendorApproval, vendorOnline string, categoryActive, manualAvailability bool, available int, softDeleted bool) bool {
	return vendorApproval == "approved" &&
		vendorOnline == "online" &&
		categoryActive &&
		manualAvailability &&
		!softDeleted &&
		available > 0
}
