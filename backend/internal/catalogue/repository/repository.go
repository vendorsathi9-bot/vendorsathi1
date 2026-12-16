package repository

import (
	"context"
	"errors"

	"github.com/vendorsaathi/vendorsaathi/backend/internal/catalogue/domain"
)

var (
	ErrNotFound           = errors.New("not found")
	ErrConflict           = errors.New("conflict")
	ErrForbidden          = errors.New("forbidden")
	ErrDocumentNotFound   = errors.New("document not found")
	ErrCategoryInactive   = errors.New("category inactive")
	ErrStockBelowReserved = errors.New("stock below reserved quantity")
)

type Repository interface {
	// Categories (Super Admin).
	ListActiveCategories(ctx context.Context) ([]domain.Category, error)
	ListAllCategories(ctx context.Context) ([]domain.Category, error)
	FindCategory(ctx context.Context, id string) (domain.Category, error)
	CreateCategory(ctx context.Context, in domain.CategoryInput, actorID string) (domain.Category, error)
	UpdateCategory(ctx context.Context, id string, in domain.CategoryUpdate, actorID string) (domain.Category, error)
	DeactivateCategory(ctx context.Context, id, actorID string) (domain.Category, error)
	SeedCategories(ctx context.Context, actorID string, seeds []domain.CategoryInput) error

	// Vendor-owned catalogue. Ownership is always resolved from owner_user_id.
	VendorApproval(ctx context.Context, ownerUserID string) (string, error)
	VendorID(ctx context.Context, ownerUserID string) (string, error)
	CreateProduct(ctx context.Context, ownerUserID string, in domain.ProductInput) (domain.Product, error)
	FindVendorProduct(ctx context.Context, ownerUserID, id string) (domain.Product, error)
	ListVendorProducts(ctx context.Context, ownerUserID string) ([]domain.Product, error)
	UpdateProduct(ctx context.Context, ownerUserID, id string, in domain.ProductUpdate) (domain.Product, error)
	SoftDeleteProduct(ctx context.Context, ownerUserID, id string) (domain.Product, error)
	SetProductAvailability(ctx context.Context, ownerUserID, id string, available bool) (domain.Product, error)
	SetProductStock(ctx context.Context, ownerUserID, id string, stock int, requestID string) (domain.Product, error)
	AddVariant(ctx context.Context, ownerUserID, productID string, in domain.VariantInput) (domain.Variant, domain.Product, error)
	FindVariant(ctx context.Context, ownerUserID, productID, variantID string) (domain.Variant, error)
	UpdateVariant(ctx context.Context, ownerUserID, productID, variantID string, in domain.VariantUpdate) (domain.Variant, domain.Product, error)
	DisableVariant(ctx context.Context, ownerUserID, productID, variantID string) (domain.Variant, domain.Product, error)

	// Public reads. Only approved vendors' non-deleted products are visible.
	ListPublicProducts(ctx context.Context, vendorID string) ([]domain.Product, error)
	FindPublicProduct(ctx context.Context, id string) (domain.Product, error)

	// Controlled upload ledger.
	CreateDocumentUpload(ctx context.Context, ownerUserID, objectKey, contentType string, byteSize int) error

	// Forward-looking snapshot write used to prove soft-delete preserves
	// historical order lines. No order API exists in this slice.
	InsertOrderItemSnapshot(ctx context.Context, orderID, productID, variantID, vendorID, name string, unitPrice domain.Money, quantity int) error
	ReadOrderItemSnapshot(ctx context.Context, orderID string) (string, error)
}
