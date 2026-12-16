package repository

import (
	"context"

	"github.com/vendorsaathi/vendorsaathi/backend/internal/discovery/domain"
)

type Repository interface {
	DiscoverVendors(ctx context.Context, params domain.DiscoveryVendorParams) ([]domain.DiscoveryVendor, string, error)
	DiscoverProducts(ctx context.Context, params domain.DiscoveryProductParams) ([]domain.DiscoveryProduct, string, error)
	GetVendorProducts(ctx context.Context, vendorID string, categoryID string, limit int, cursor string) ([]domain.DiscoveryProduct, string, error)
}
