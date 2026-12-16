package domain

import (
	"time"
)

type DiscoveryVendor struct {
	ID              string    `json:"id"`
	BusinessName    string    `json:"business_name"`
	OwnerName       string    `json:"owner_name"`
	BusinessAddress string    `json:"business_address"`
	Latitude        float64   `json:"latitude"`
	Longitude       float64   `json:"longitude"`
	DeliveryEnabled bool      `json:"delivery_enabled"`
	PickupEnabled   bool      `json:"pickup_enabled"`
	OnlineStatus    string    `json:"online_status"`
	CanAcceptOrders bool      `json:"can_accept_new_orders"`
	DistanceKm      *float64  `json:"distance_km,omitempty"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

type DiscoveryProduct struct {
	ID            string            `json:"id"`
	VendorID      string            `json:"vendor_id"`
	VendorName    string            `json:"vendor_name"`
	CategoryID    string            `json:"category_id"`
	CategoryName  string            `json:"category_name"`
	Name          string            `json:"name"`
	Description   *string           `json:"description"`
	BasePrice     string            `json:"base_price"`
	StockQuantity int               `json:"stock_quantity"`
	AvailableQty  int               `json:"available_quantity"`
	ManualAvail   bool              `json:"manual_availability"`
	ImageKey      *string           `json:"image_key"`
	ImageURL      *string           `json:"image_url"`
	Orderable     bool              `json:"orderable"`
	Variants      []VariantSnapshot `json:"variants"`
	CreatedAt     time.Time         `json:"created_at"`
	UpdatedAt     time.Time         `json:"updated_at"`
}

type VariantSnapshot struct {
	ID        string `json:"id"`
	Label     string `json:"label"`
	Price     string `json:"price"`
	Active    bool   `json:"active"`
	SortOrder int    `json:"sort_order"`
}

type DiscoveryVendorParams struct {
	Query           string
	CustomerPincode string
	CategoryID      string
	FulfilmentType  string // "delivery" or "pickup"
	Limit           int
	Cursor          string
}

type DiscoveryProductParams struct {
	Query           string
	CategoryID      string
	CustomerPincode string
	Limit           int
	Cursor          string
}
