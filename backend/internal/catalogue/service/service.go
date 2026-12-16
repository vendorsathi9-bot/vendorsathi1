package service

import (
	"context"
	"errors"
	"net/http"
	"regexp"
	"strings"

	"github.com/vendorsaathi/vendorsaathi/backend/internal/audit"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/catalogue/domain"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/catalogue/repository"
	httpxerrors "github.com/vendorsaathi/vendorsaathi/backend/internal/httpx/errors"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/httpx/response"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/images"
	onboardingstorage "github.com/vendorsaathi/vendorsaathi/backend/internal/onboarding/storage"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/storageurls"
)

const (
	maxImageBytes      = 5 << 20
	maxImageDimension  = 4096
	maxImagePixelCount = 16_000_000
	maxDescriptionLen  = 2000
)

// ObjectStore is intentionally narrow: catalogue code never learns provider
// details. The existing Supabase adapter satisfies it.
type ObjectStore interface {
	Enabled() bool
	Put(ctx context.Context, objectKey string, content []byte, contentType string) error
}

type Service struct {
	Repo  repository.Repository
	Store ObjectStore
	Audit audit.Logger
}

func New(repo repository.Repository, store ObjectStore, auditLogger audit.Logger) *Service {
	return &Service{Repo: repo, Store: store, Audit: auditLogger}
}

func (s *Service) StorageEnabled() bool {
	return s != nil && s.Store != nil && s.Store.Enabled()
}

var slugPattern = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)
var uuidPattern = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

// DefaultCategories follows the approved demo dataset (DEMO_DATA_v2.1 §6.1).
// Seeding is explicit and idempotent; it never runs automatically at API boot.
func DefaultCategories() []domain.CategoryInput {
	return []domain.CategoryInput{
		{Name: "Vegetables", Slug: "vegetables", SortOrder: 10},
		{Name: "Fruits", Slug: "fruits", SortOrder: 20},
		{Name: "Groceries", Slug: "groceries", SortOrder: 30},
		{Name: "Dairy", Slug: "dairy", SortOrder: 40},
		{Name: "Bakery", Slug: "bakery", SortOrder: 50},
		{Name: "Household Essentials", Slug: "household-essentials", SortOrder: 60},
	}
}

func (s *Service) SeedCategories(ctx context.Context, actorID string) error {
	return s.Repo.SeedCategories(ctx, actorID, DefaultCategories())
}

func (s *Service) ListActiveCategories(ctx context.Context) ([]domain.Category, error) {
	return s.Repo.ListActiveCategories(ctx)
}

func (s *Service) ListAllCategories(ctx context.Context) ([]domain.Category, error) {
	return s.Repo.ListAllCategories(ctx)
}

func validateCategory(in domain.CategoryInput) []response.FieldError {
	var fields []response.FieldError
	in.Name = strings.TrimSpace(in.Name)
	if in.Name == "" || len(in.Name) > 120 {
		fields = append(fields, response.FieldError{Field: "name", Code: "INVALID_FORMAT", Message: "Category name must be 1 to 120 characters."})
	}
	in.Slug = strings.ToLower(strings.TrimSpace(in.Slug))
	if !slugPattern.MatchString(in.Slug) || len(in.Slug) > 140 {
		fields = append(fields, response.FieldError{Field: "slug", Code: "INVALID_FORMAT", Message: "Slug must contain lowercase letters, digits and single hyphens."})
	}
	if in.SortOrder < 0 {
		fields = append(fields, response.FieldError{Field: "sort_order", Code: "INVALID_FORMAT", Message: "Sort order cannot be negative."})
	}
	return fields
}

func (s *Service) CreateCategory(ctx context.Context, in domain.CategoryInput, actorID, requestID string) (domain.Category, error) {
	if fields := validateCategory(in); len(fields) > 0 {
		return domain.Category{}, httpxerrors.Validation(fields)
	}
	in.Name, in.Slug = strings.TrimSpace(in.Name), strings.ToLower(strings.TrimSpace(in.Slug))
	c, err := s.Repo.CreateCategory(ctx, in, actorID)
	if err != nil {
		return domain.Category{}, mapRepoError(err, "category")
	}
	_ = s.Audit.Log(ctx, &actorID, "admin", "category.create", "category", &c.ID, nil,
		map[string]any{"name": c.Name, "slug": c.Slug, "active": c.Active}, "", requestID)
	return c, nil
}

func validateCategoryUpdate(in *domain.CategoryUpdate) []response.FieldError {
	var fields []response.FieldError
	if in.Name != nil {
		v := strings.TrimSpace(*in.Name)
		if v == "" || len(v) > 120 {
			fields = append(fields, response.FieldError{Field: "name", Code: "INVALID_FORMAT", Message: "Category name must be 1 to 120 characters."})
		} else {
			in.Name = &v
		}
	}
	if in.Slug != nil {
		v := strings.ToLower(strings.TrimSpace(*in.Slug))
		if !slugPattern.MatchString(v) || len(v) > 140 {
			fields = append(fields, response.FieldError{Field: "slug", Code: "INVALID_FORMAT", Message: "Slug must contain lowercase letters, digits and single hyphens."})
		} else {
			in.Slug = &v
		}
	}
	if in.Description != nil && len(*in.Description) > maxDescriptionLen {
		fields = append(fields, response.FieldError{Field: "description", Code: "INVALID_FORMAT", Message: "Description must be at most 2000 characters."})
	}
	if in.SortOrder != nil && *in.SortOrder < 0 {
		fields = append(fields, response.FieldError{Field: "sort_order", Code: "INVALID_FORMAT", Message: "Sort order cannot be negative."})
	}
	return fields
}

func (s *Service) UpdateCategory(ctx context.Context, id string, in domain.CategoryUpdate, actorID, requestID string) (domain.Category, error) {
	if !uuidPattern.MatchString(id) {
		return domain.Category{}, httpxerrors.New(http.StatusBadRequest, httpxerrors.CodeInvalidID, "Invalid category ID.")
	}
	if fields := validateCategoryUpdate(&in); len(fields) > 0 {
		return domain.Category{}, httpxerrors.Validation(fields)
	}
	before, err := s.Repo.FindCategory(ctx, id)
	if err != nil {
		return domain.Category{}, mapRepoError(err, "category")
	}
	after, err := s.Repo.UpdateCategory(ctx, id, in, actorID)
	if err != nil {
		return domain.Category{}, mapRepoError(err, "category")
	}
	_ = s.Audit.Log(ctx, &actorID, "admin", "category.update", "category", &id,
		map[string]any{"name": before.Name, "slug": before.Slug, "sort_order": before.SortOrder},
		map[string]any{"name": after.Name, "slug": after.Slug, "sort_order": after.SortOrder}, "", requestID)
	return after, nil
}

func (s *Service) DeactivateCategory(ctx context.Context, id, actorID, requestID string) (domain.Category, error) {
	if !uuidPattern.MatchString(id) {
		return domain.Category{}, httpxerrors.New(http.StatusBadRequest, httpxerrors.CodeInvalidID, "Invalid category ID.")
	}
	before, err := s.Repo.FindCategory(ctx, id)
	if err != nil {
		return domain.Category{}, mapRepoError(err, "category")
	}
	after, err := s.Repo.DeactivateCategory(ctx, id, actorID)
	if err != nil {
		return domain.Category{}, mapRepoError(err, "category")
	}
	_ = s.Audit.Log(ctx, &actorID, "admin", "category.deactivate", "category", &id,
		map[string]any{"active": before.Active}, map[string]any{"active": after.Active}, "", requestID)
	return after, nil
}

func (s *Service) requireApprovedVendor(ctx context.Context, ownerUserID string) error {
	status, err := s.Repo.VendorApproval(ctx, ownerUserID)
	if err != nil {
		return mapRepoError(err, "vendor profile")
	}
	if status != "approved" {
		return httpxerrors.New(http.StatusForbidden, httpxerrors.CodeForbidden,
			"Only an approved, non-suspended vendor can manage the catalogue.")
	}
	return nil
}

func validateProductInput(in domain.ProductInput) []response.FieldError {
	var fields []response.FieldError
	in.Name = strings.TrimSpace(in.Name)
	if in.Name == "" || len(in.Name) > 180 {
		fields = append(fields, response.FieldError{Field: "name", Code: "INVALID_FORMAT", Message: "Product name must be 1 to 180 characters."})
	}
	if in.Description != nil && len(*in.Description) > maxDescriptionLen {
		fields = append(fields, response.FieldError{Field: "description", Code: "INVALID_FORMAT", Message: "Description must be at most 2000 characters."})
	}
	if !uuidPattern.MatchString(in.CategoryID) {
		fields = append(fields, response.FieldError{Field: "category_id", Code: "INVALID_FORMAT", Message: "Choose an active global category."})
	}
	if in.BasePrice.Paise < 0 {
		fields = append(fields, response.FieldError{Field: "base_price", Code: "INVALID_FORMAT", Message: "Price cannot be negative."})
	}
	if in.StockQuantity < 0 {
		fields = append(fields, response.FieldError{Field: "stock_quantity", Code: "INVALID_FORMAT", Message: "Stock cannot be negative."})
	}
	fields = append(fields, validateImageKey(in.ImageKey)...)
	return fields
}

func validateImageKey(key *string) []response.FieldError {
	if key == nil || strings.TrimSpace(*key) == "" {
		return nil
	}
	// Only server-issued vendor upload keys may be attached to a product.
	// This rejects parent segments, absolute paths, client filenames and any
	// private document prefix before the repository checks ledger ownership.
	if !strings.HasPrefix(*key, "products/") || !storageurls.IsPublicProductKey(*key) {
		return []response.FieldError{{Field: "image_key", Code: "INVALID_FORMAT", Message: "Upload the image through the server-issued upload flow."}}
	}
	return nil
}

func (s *Service) CreateProduct(ctx context.Context, ownerUserID string, in domain.ProductInput, requestID string) (domain.Product, error) {
	if err := s.requireApprovedVendor(ctx, ownerUserID); err != nil {
		return domain.Product{}, err
	}
	if fields := validateProductInput(in); len(fields) > 0 {
		return domain.Product{}, httpxerrors.Validation(fields)
	}
	in.Name = strings.TrimSpace(in.Name)
	p, err := s.Repo.CreateProduct(ctx, ownerUserID, in)
	if err != nil {
		return domain.Product{}, mapRepoError(err, "product")
	}
	_ = s.Audit.Log(ctx, &ownerUserID, "vendor", "product.create", "product", &p.ID, nil,
		map[string]any{"name": p.Name, "base_price": p.BasePrice.String(), "stock_quantity": p.StockQuantity}, "", requestID)
	return p, nil
}

func (s *Service) FindVendorProduct(ctx context.Context, ownerUserID, id string) (domain.Product, error) {
	if !uuidPattern.MatchString(id) {
		return domain.Product{}, httpxerrors.New(http.StatusBadRequest, httpxerrors.CodeInvalidID, "Invalid product ID.")
	}
	p, err := s.Repo.FindVendorProduct(ctx, ownerUserID, id)
	if err != nil {
		return domain.Product{}, mapRepoError(err, "product")
	}
	return p, nil
}

func (s *Service) ListVendorProducts(ctx context.Context, ownerUserID string) ([]domain.Product, error) {
	return s.Repo.ListVendorProducts(ctx, ownerUserID)
}

func (s *Service) UpdateProduct(ctx context.Context, ownerUserID, id string, in domain.ProductUpdate, requestID string) (domain.Product, error) {
	if !uuidPattern.MatchString(id) {
		return domain.Product{}, httpxerrors.New(http.StatusBadRequest, httpxerrors.CodeInvalidID, "Invalid product ID.")
	}
	if err := s.requireApprovedVendor(ctx, ownerUserID); err != nil {
		return domain.Product{}, err
	}
	var fields []response.FieldError
	if in.Name != nil {
		v := strings.TrimSpace(*in.Name)
		if v == "" || len(v) > 180 {
			fields = append(fields, response.FieldError{Field: "name", Code: "INVALID_FORMAT", Message: "Product name must be 1 to 180 characters."})
		} else {
			in.Name = &v
		}
	}
	if in.Description != nil && len(*in.Description) > maxDescriptionLen {
		fields = append(fields, response.FieldError{Field: "description", Code: "INVALID_FORMAT", Message: "Description must be at most 2000 characters."})
	}
	if in.CategoryID != nil && !uuidPattern.MatchString(*in.CategoryID) {
		fields = append(fields, response.FieldError{Field: "category_id", Code: "INVALID_FORMAT", Message: "Choose an active global category."})
	}
	if in.BasePrice != nil && in.BasePrice.Paise < 0 {
		fields = append(fields, response.FieldError{Field: "base_price", Code: "INVALID_FORMAT", Message: "Price cannot be negative."})
	}
	if in.StockQuantity != nil && *in.StockQuantity < 0 {
		fields = append(fields, response.FieldError{Field: "stock_quantity", Code: "INVALID_FORMAT", Message: "Stock cannot be negative."})
	}
	fields = append(fields, validateImageKey(in.ImageKey)...)
	if len(fields) > 0 {
		return domain.Product{}, httpxerrors.Validation(fields)
	}
	before, err := s.Repo.FindVendorProduct(ctx, ownerUserID, id)
	if err != nil {
		return domain.Product{}, mapRepoError(err, "product")
	}
	after, err := s.Repo.UpdateProduct(ctx, ownerUserID, id, in)
	if err != nil {
		return domain.Product{}, mapRepoError(err, "product")
	}
	_ = s.Audit.Log(ctx, &ownerUserID, "vendor", "product.update", "product", &id,
		map[string]any{"name": before.Name, "base_price": before.BasePrice.String(), "stock_quantity": before.StockQuantity},
		map[string]any{"name": after.Name, "base_price": after.BasePrice.String(), "stock_quantity": after.StockQuantity}, "", requestID)
	return after, nil
}

func (s *Service) SoftDeleteProduct(ctx context.Context, ownerUserID, id, requestID string) (domain.Product, error) {
	if !uuidPattern.MatchString(id) {
		return domain.Product{}, httpxerrors.New(http.StatusBadRequest, httpxerrors.CodeInvalidID, "Invalid product ID.")
	}
	if err := s.requireApprovedVendor(ctx, ownerUserID); err != nil {
		return domain.Product{}, err
	}
	before, err := s.Repo.FindVendorProduct(ctx, ownerUserID, id)
	if err != nil {
		return domain.Product{}, mapRepoError(err, "product")
	}
	after, err := s.Repo.SoftDeleteProduct(ctx, ownerUserID, id)
	if err != nil {
		return domain.Product{}, mapRepoError(err, "product")
	}
	_ = s.Audit.Log(ctx, &ownerUserID, "vendor", "product.soft_delete", "product", &id,
		map[string]any{"soft_deleted_at": before.SoftDeletedAt}, map[string]any{"soft_deleted_at": after.SoftDeletedAt}, "", requestID)
	return after, nil
}

func (s *Service) SetProductAvailability(ctx context.Context, ownerUserID, id string, available bool, requestID string) (domain.Product, error) {
	if !uuidPattern.MatchString(id) {
		return domain.Product{}, httpxerrors.New(http.StatusBadRequest, httpxerrors.CodeInvalidID, "Invalid product ID.")
	}
	if err := s.requireApprovedVendor(ctx, ownerUserID); err != nil {
		return domain.Product{}, err
	}
	before, err := s.Repo.FindVendorProduct(ctx, ownerUserID, id)
	if err != nil {
		return domain.Product{}, mapRepoError(err, "product")
	}
	after, err := s.Repo.SetProductAvailability(ctx, ownerUserID, id, available)
	if err != nil {
		return domain.Product{}, mapRepoError(err, "product")
	}
	_ = s.Audit.Log(ctx, &ownerUserID, "vendor", "product.availability.update", "product", &id,
		map[string]any{"manual_availability": before.ManualAvailability},
		map[string]any{"manual_availability": after.ManualAvailability}, "", requestID)
	return after, nil
}

func (s *Service) SetProductStock(ctx context.Context, ownerUserID, id string, stock int, requestID string) (domain.Product, error) {
	if !uuidPattern.MatchString(id) {
		return domain.Product{}, httpxerrors.New(http.StatusBadRequest, httpxerrors.CodeInvalidID, "Invalid product ID.")
	}
	if err := s.requireApprovedVendor(ctx, ownerUserID); err != nil {
		return domain.Product{}, err
	}
	if stock < 0 {
		return domain.Product{}, httpxerrors.Validation([]response.FieldError{{Field: "stock_quantity", Code: "INVALID_FORMAT", Message: "Stock cannot be negative."}})
	}
	before, err := s.Repo.FindVendorProduct(ctx, ownerUserID, id)
	if err != nil {
		return domain.Product{}, mapRepoError(err, "product")
	}
	after, err := s.Repo.SetProductStock(ctx, ownerUserID, id, stock, requestID)
	if err != nil {
		return domain.Product{}, mapRepoError(err, "product")
	}
	_ = s.Audit.Log(ctx, &ownerUserID, "vendor", "product.stock.update", "product", &id,
		map[string]any{"stock_quantity": before.StockQuantity}, map[string]any{"stock_quantity": after.StockQuantity}, "", requestID)
	return after, nil
}

func validateVariantInput(in domain.VariantInput) []response.FieldError {
	var fields []response.FieldError
	in.Label = strings.TrimSpace(in.Label)
	if in.Label == "" || len(in.Label) > 120 {
		fields = append(fields, response.FieldError{Field: "label", Code: "INVALID_FORMAT", Message: "Variant label must be 1 to 120 characters."})
	}
	if in.Price.Paise < 0 {
		fields = append(fields, response.FieldError{Field: "price", Code: "INVALID_FORMAT", Message: "Price cannot be negative."})
	}
	return fields
}

func (s *Service) AddVariant(ctx context.Context, ownerUserID, productID string, in domain.VariantInput, requestID string) (domain.Variant, domain.Product, error) {
	if !uuidPattern.MatchString(productID) {
		return domain.Variant{}, domain.Product{}, httpxerrors.New(http.StatusBadRequest, httpxerrors.CodeInvalidID, "Invalid product ID.")
	}
	if err := s.requireApprovedVendor(ctx, ownerUserID); err != nil {
		return domain.Variant{}, domain.Product{}, err
	}
	if fields := validateVariantInput(in); len(fields) > 0 {
		return domain.Variant{}, domain.Product{}, httpxerrors.Validation(fields)
	}
	in.Label = strings.TrimSpace(in.Label)
	v, p, err := s.Repo.AddVariant(ctx, ownerUserID, productID, in)
	if err != nil {
		return domain.Variant{}, domain.Product{}, mapRepoError(err, "variant")
	}
	_ = s.Audit.Log(ctx, &ownerUserID, "vendor", "variant.create", "variant", &v.ID, nil,
		map[string]any{"product_id": productID, "label": v.Label, "price": v.Price.String()}, "", requestID)
	return v, p, nil
}

func (s *Service) UpdateVariant(ctx context.Context, ownerUserID, productID, variantID string, in domain.VariantUpdate, requestID string) (domain.Variant, domain.Product, error) {
	if !uuidPattern.MatchString(productID) || !uuidPattern.MatchString(variantID) {
		return domain.Variant{}, domain.Product{}, httpxerrors.New(http.StatusBadRequest, httpxerrors.CodeInvalidID, "Invalid product or variant ID.")
	}
	if err := s.requireApprovedVendor(ctx, ownerUserID); err != nil {
		return domain.Variant{}, domain.Product{}, err
	}
	var fields []response.FieldError
	if in.Label != nil {
		v := strings.TrimSpace(*in.Label)
		if v == "" || len(v) > 120 {
			fields = append(fields, response.FieldError{Field: "label", Code: "INVALID_FORMAT", Message: "Variant label must be 1 to 120 characters."})
		} else {
			in.Label = &v
		}
	}
	if in.Price != nil && in.Price.Paise < 0 {
		fields = append(fields, response.FieldError{Field: "price", Code: "INVALID_FORMAT", Message: "Price cannot be negative."})
	}
	if len(fields) > 0 {
		return domain.Variant{}, domain.Product{}, httpxerrors.Validation(fields)
	}
	before, err := s.Repo.FindVariant(ctx, ownerUserID, productID, variantID)
	if err != nil {
		return domain.Variant{}, domain.Product{}, mapRepoError(err, "variant")
	}
	v, p, err := s.Repo.UpdateVariant(ctx, ownerUserID, productID, variantID, in)
	if err != nil {
		return domain.Variant{}, domain.Product{}, mapRepoError(err, "variant")
	}
	_ = s.Audit.Log(ctx, &ownerUserID, "vendor", "variant.update", "variant", &variantID,
		map[string]any{"label": before.Label, "price": before.Price.String(), "active": before.Active},
		map[string]any{"label": v.Label, "price": v.Price.String(), "active": v.Active}, "", requestID)
	return v, p, nil
}

func (s *Service) DisableVariant(ctx context.Context, ownerUserID, productID, variantID, requestID string) (domain.Variant, domain.Product, error) {
	if !uuidPattern.MatchString(productID) || !uuidPattern.MatchString(variantID) {
		return domain.Variant{}, domain.Product{}, httpxerrors.New(http.StatusBadRequest, httpxerrors.CodeInvalidID, "Invalid product or variant ID.")
	}
	if err := s.requireApprovedVendor(ctx, ownerUserID); err != nil {
		return domain.Variant{}, domain.Product{}, err
	}
	before, err := s.Repo.FindVariant(ctx, ownerUserID, productID, variantID)
	if err != nil {
		return domain.Variant{}, domain.Product{}, mapRepoError(err, "variant")
	}
	v, p, err := s.Repo.DisableVariant(ctx, ownerUserID, productID, variantID)
	if err != nil {
		return domain.Variant{}, domain.Product{}, mapRepoError(err, "variant")
	}
	_ = s.Audit.Log(ctx, &ownerUserID, "vendor", "variant.disable", "variant", &variantID,
		map[string]any{"active": before.Active}, map[string]any{"active": v.Active}, "", requestID)
	return v, p, nil
}

func (s *Service) ListPublicProducts(ctx context.Context, vendorID string) ([]domain.Product, error) {
	if !uuidPattern.MatchString(vendorID) {
		return nil, httpxerrors.New(http.StatusBadRequest, httpxerrors.CodeInvalidID, "Invalid vendor ID.")
	}
	return s.Repo.ListPublicProducts(ctx, vendorID)
}

func (s *Service) FindPublicProduct(ctx context.Context, id string) (domain.Product, error) {
	if !uuidPattern.MatchString(id) {
		return domain.Product{}, httpxerrors.New(http.StatusBadRequest, httpxerrors.CodeInvalidID, "Invalid product ID.")
	}
	p, err := s.Repo.FindPublicProduct(ctx, id)
	if err != nil {
		return domain.Product{}, mapRepoError(err, "product")
	}
	return p, nil
}

func (s *Service) UploadProductImage(ctx context.Context, ownerUserID, declaredContentType string, content []byte, requestID string) (string, error) {
	if err := s.requireApprovedVendor(ctx, ownerUserID); err != nil {
		return "", err
	}
	if !s.StorageEnabled() {
		return "", httpxerrors.New(http.StatusServiceUnavailable, httpxerrors.CodeServiceUnavailable,
			"Product image storage is not configured. Upload is unavailable.")
	}
	if len(content) == 0 || len(content) > maxImageBytes {
		return "", httpxerrors.Validation([]response.FieldError{{Field: "image", Code: "INVALID_SIZE", Message: "Image must be between 1 byte and 5 MiB."}})
	}
	extension, ok := validatedImageExtension(declaredContentType, content)
	if !ok {
		return "", httpxerrors.Validation([]response.FieldError{{Field: "image", Code: "INVALID_TYPE", Message: "Only JPEG, PNG and WebP images are accepted."}})
	}
	if !validImageDimensions(content) {
		return "", httpxerrors.Validation([]response.FieldError{{Field: "image", Code: "INVALID_DIMENSIONS", Message: "Image must be readable and no larger than 4096x4096 pixels."}})
	}
	vendorID, err := s.Repo.VendorID(ctx, ownerUserID)
	if err != nil {
		return "", mapRepoError(err, "vendor profile")
	}
	key, err := onboardingstorage.GenerateProductImageKey(vendorID, extension)
	if err != nil {
		return "", err
	}
	if err := s.Store.Put(ctx, key, content, declaredContentType); err != nil {
		_ = s.Audit.Log(ctx, &ownerUserID, "system", "product.image.upload_failed", "document", nil, nil, nil, "storage_put_failed", requestID)
		return "", httpxerrors.New(http.StatusServiceUnavailable, httpxerrors.CodeServiceUnavailable,
			"Product image upload is temporarily unavailable. Please retry.")
	}
	if err := s.Repo.CreateDocumentUpload(ctx, ownerUserID, key, declaredContentType, len(content)); err != nil {
		return "", mapRepoError(err, "image")
	}
	_ = s.Audit.Log(ctx, &ownerUserID, "vendor", "product.image.upload", "document", nil, nil,
		map[string]any{"purpose": "product_image", "content_type": declaredContentType, "byte_size": len(content)}, "", requestID)
	return key, nil
}

func validatedImageExtension(contentType string, content []byte) (string, bool) {
	switch strings.ToLower(strings.TrimSpace(strings.Split(contentType, ";")[0])) {
	case "image/jpeg":
		if len(content) >= 3 && content[0] == 0xFF && content[1] == 0xD8 && content[2] == 0xFF {
			return "jpg", true
		}
	case "image/png":
		if len(content) >= 8 && string(content[:8]) == "\x89PNG\r\n\x1a\n" {
			return "png", true
		}
	case "image/webp":
		if len(content) >= 12 && string(content[:4]) == "RIFF" && string(content[8:12]) == "WEBP" {
			return "webp", true
		}
	}
	return "", false
}

// validImageDimensions rejects unreadable headers and decompression-bomb
// sized canvases before any object is written to storage.
func validImageDimensions(content []byte) bool {
	w, h, ok := images.DecodeDimensions(content)
	if !ok || w <= 0 || h <= 0 || w > maxImageDimension || h > maxImageDimension {
		return false
	}
	return int64(w)*int64(h) <= maxImagePixelCount
}

func mapRepoError(err error, entity string) error {
	switch {
	case errors.Is(err, repository.ErrNotFound):
		return httpxerrors.New(http.StatusNotFound, httpxerrors.CodeNotFound, entity+" not found.")
	case errors.Is(err, repository.ErrForbidden):
		return httpxerrors.New(http.StatusForbidden, httpxerrors.CodeForbidden, "Only an approved, non-suspended vendor can manage the catalogue.")
	case errors.Is(err, repository.ErrConflict):
		return httpxerrors.New(http.StatusConflict, httpxerrors.CodeConflict, "A category or variant with that value already exists.")
	case errors.Is(err, repository.ErrCategoryInactive):
		return httpxerrors.Validation([]response.FieldError{{Field: "category_id", Code: "NOT_ALLOWED", Message: "Choose an active global category."}})
	case errors.Is(err, repository.ErrDocumentNotFound):
		return httpxerrors.Validation([]response.FieldError{{Field: "image_key", Code: "NOT_FOUND", Message: "Upload the image through the server-issued upload flow."}})
	case errors.Is(err, repository.ErrStockBelowReserved):
		return httpxerrors.Validation([]response.FieldError{{Field: "stock_quantity", Code: "NOT_ALLOWED", Message: "Stock cannot be lower than the reserved quantity."}})
	default:
		return err
	}
}
