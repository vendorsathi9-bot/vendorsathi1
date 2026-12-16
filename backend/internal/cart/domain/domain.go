package domain

type CartItem struct {
	ProductID string `json:"product_id"`
	VariantID string `json:"variant_id,omitempty"`
	Quantity  int    `json:"quantity"`
}

type CartValidateRequest struct {
	Items []CartItem `json:"items"`
}

type CartItemSnapshot struct {
	ProductID    string `json:"product_id"`
	VariantID    string `json:"variant_id,omitempty"`
	ProductName  string `json:"product_name"`
	VariantLabel string `json:"variant_label,omitempty"`
	Quantity     int    `json:"quantity"`
	UnitPrice    string `json:"unit_price"`
	Subtotal     string `json:"subtotal"`
	Available    bool   `json:"available"`
}

type CartValidateResponse struct {
	Valid    bool               `json:"valid"`
	VendorID string             `json:"vendor_id,omitempty"`
	Items    []CartItemSnapshot `json:"items"`
	Error    string             `json:"error,omitempty"`
}

type CartQuoteRequest struct {
	Items           []CartItem `json:"items"`
	FulfilmentType  string     `json:"fulfilment_type"` // "delivery" or "pickup"
	CustomerPincode string     `json:"customer_pincode,omitempty"`
}

type CartQuoteResponse struct {
	Valid          bool               `json:"valid"`
	VendorID       string             `json:"vendor_id,omitempty"`
	Items          []CartItemSnapshot `json:"items"`
	Subtotal       string             `json:"subtotal"`
	DeliveryFee    string             `json:"delivery_fee,omitempty"`
	DistanceMetres int64              `json:"distance_metres,omitempty"`
	PickupFee      string             `json:"pickup_fee,omitempty"`
	Total          string             `json:"total"`
	Currency       string             `json:"currency"`
	QuoteExpiry    string             `json:"quote_expiry"`
	Error          string             `json:"error,omitempty"`
}
