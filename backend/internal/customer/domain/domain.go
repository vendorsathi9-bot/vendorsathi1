package domain

import (
	"time"
)

type CustomerAddress struct {
	ID             string    `json:"id"`
	CustomerUserID string    `json:"customer_user_id"`
	HouseBuilding  string    `json:"house_building"`
	Street         string    `json:"street"`
	Locality       string    `json:"locality"`
	City           string    `json:"city"`
	State          string    `json:"state"`
	Pincode        string    `json:"pincode"`
	Latitude       *float64  `json:"latitude,omitempty"`
	Longitude      *float64  `json:"longitude,omitempty"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

type AddressInput struct {
	HouseBuilding string
	Street        string
	Locality      string
	City          string
	State         string
	Pincode       string
}

type AddressUpdate struct {
	HouseBuilding *string
	Street        *string
	Locality      *string
	City          *string
	State         *string
	Pincode       *string
}

type ServicePincode struct {
	ID        string    `json:"id"`
	Pincode   string    `json:"pincode"`
	Active    bool      `json:"active"`
	Latitude  *float64  `json:"latitude,omitempty"`
	Longitude *float64  `json:"longitude,omitempty"`
	CreatedBy string    `json:"created_by"`
	UpdatedBy *string   `json:"updated_by,omitempty"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type ServicePincodeInput struct {
	Pincode   string
	Latitude  *float64
	Longitude *float64
}

type ServicePincodeUpdate struct {
	Active    *bool
	Latitude  *float64
	Longitude *float64
}

type ServiceabilityResponse struct {
	Pincode      string `json:"pincode"`
	Serviceable  bool   `json:"serviceable"`
	DeliveryRate int    `json:"delivery_rate_paise_per_km,omitempty"`
}
