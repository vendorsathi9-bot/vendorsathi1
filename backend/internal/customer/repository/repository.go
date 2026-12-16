package repository

import (
	"context"

	"github.com/vendorsaathi/vendorsaathi/backend/internal/customer/domain"
)

type Repository interface {
	UpdateCustomerName(ctx context.Context, customerUserID, name string) error
	// Customer addresses
	UpsertCustomerAddress(ctx context.Context, customerUserID string, in domain.AddressInput) (domain.CustomerAddress, error)
	FindCustomerAddress(ctx context.Context, customerUserID string) (domain.CustomerAddress, error)
	DeleteCustomerAddress(ctx context.Context, customerUserID string) error

	// Service pincodes
	CreateServicePincode(ctx context.Context, in domain.ServicePincodeInput, createdBy string) (domain.ServicePincode, error)
	FindServicePincode(ctx context.Context, pincode string) (domain.ServicePincode, error)
	ListServicePincodes(ctx context.Context) ([]domain.ServicePincode, error)
	UpdateServicePincode(ctx context.Context, pincode string, in domain.ServicePincodeUpdate, updatedBy string) (domain.ServicePincode, error)
	DeleteServicePincode(ctx context.Context, pincode string) error
	SetDeliveryRate(ctx context.Context, ratePaisePerKm int64, actorID string) error
	GetDeliveryRate(ctx context.Context) (int64, error)
}
