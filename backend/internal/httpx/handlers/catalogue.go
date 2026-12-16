package handlers

import (
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/vendorsaathi/vendorsaathi/backend/internal/catalogue/domain"
	catalogueservice "github.com/vendorsaathi/vendorsaathi/backend/internal/catalogue/service"
	httpxerrors "github.com/vendorsaathi/vendorsaathi/backend/internal/httpx/errors"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/httpx/response"
)

const maxProductImageBytes = 5 << 20

// CatalogueHandler exposes admin category management, vendor-owned catalogue
// management and public catalogue reads. Ownership is always derived from the
// authenticated principal; no client-supplied vendor ID is accepted on vendor
// routes.
type CatalogueHandler struct{ Svc *catalogueservice.Service }

type catalogueCategoryRequest struct {
	Name        string  `json:"name"`
	Slug        string  `json:"slug"`
	Description *string `json:"description"`
	SortOrder   int     `json:"sort_order"`
}

type catalogueCategoryPatch struct {
	Name        *string         `json:"name"`
	Slug        *string         `json:"slug"`
	Description json.RawMessage `json:"description"`
	SortOrder   *int            `json:"sort_order"`
}

type catalogueProductRequest struct {
	CategoryID         string  `json:"category_id"`
	Name               string  `json:"name"`
	Description        *string `json:"description"`
	BasePrice          string  `json:"base_price"`
	StockQuantity      int     `json:"stock_quantity"`
	ManualAvailability bool    `json:"manual_availability"`
	ImageKey           *string `json:"image_key"`
}

type catalogueProductPatch struct {
	CategoryID         *string         `json:"category_id"`
	Name               *string         `json:"name"`
	Description        json.RawMessage `json:"description"`
	BasePrice          *string         `json:"base_price"`
	StockQuantity      *int            `json:"stock_quantity"`
	ManualAvailability *bool           `json:"manual_availability"`
	ImageKey           json.RawMessage `json:"image_key"`
}

type catalogueStockRequest struct {
	StockQuantity *int `json:"stock_quantity"`
}

type catalogueAvailabilityRequest struct {
	Available *bool `json:"available"`
}

type catalogueVariantRequest struct {
	Label  string `json:"label"`
	Price  string `json:"price"`
	Active *bool  `json:"active"`
}

type catalogueVariantPatch struct {
	Label  *string `json:"label"`
	Price  *string `json:"price"`
	Active *bool   `json:"active"`
}

func decodeCatalogueJSON(w http.ResponseWriter, r *http.Request, dst any) bool {
	if err := decodeJSON(r, dst); err != nil {
		httpxerrors.Write(w, r, httpxerrors.New(http.StatusBadRequest, httpxerrors.CodeValidation, "Invalid JSON body."))
		return false
	}
	return true
}

func catalogueMoney(raw string, field string) (domain.Money, []response.FieldError) {
	var m domain.Money
	if err := m.UnmarshalJSON([]byte(strconv.Quote(strings.TrimSpace(raw)))); err != nil {
		return domain.Money{}, []response.FieldError{{
			Field: field, Code: "INVALID_FORMAT",
			Message: "Price must be a non-negative fixed-point amount with at most two decimal places.",
		}}
	}
	return m, nil
}

// catalogueOptionalString distinguishes an omitted field (nil, false), an
// explicit JSON null (nil, true) and a supplied string (value, false).
func catalogueOptionalString(raw json.RawMessage, field string) (*string, bool, []response.FieldError) {
	if len(raw) == 0 {
		return nil, false, nil
	}
	if strings.TrimSpace(string(raw)) == "null" {
		return nil, true, nil
	}
	var value string
	if err := json.Unmarshal(raw, &value); err != nil {
		return nil, false, []response.FieldError{{
			Field: field, Code: "INVALID_FORMAT", Message: "Must be a string or null.",
		}}
	}
	return &value, false, nil
}

func badCatalogueJSON(w http.ResponseWriter, r *http.Request, fields []response.FieldError) bool {
	if len(fields) > 0 {
		httpxerrors.Write(w, r, httpxerrors.Validation(fields))
		return true
	}
	return false
}

// Public catalogue reads. Only approved vendors' non-deleted products are
// returned by the service repository.
func (h *CatalogueHandler) ListCategories(w http.ResponseWriter, r *http.Request) {
	categories, err := h.Svc.ListActiveCategories(r.Context())
	if err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	response.JSON(w, r, http.StatusOK, map[string]any{"categories": categories})
}

func (h *CatalogueHandler) BrowseVendorProducts(w http.ResponseWriter, r *http.Request) {
	products, err := h.Svc.ListPublicProducts(r.Context(), r.PathValue("vendor_id"))
	if err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	response.JSON(w, r, http.StatusOK, map[string]any{"products": products})
}

func (h *CatalogueHandler) ProductDetail(w http.ResponseWriter, r *http.Request) {
	p, err := h.Svc.FindPublicProduct(r.Context(), r.PathValue("id"))
	if err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	response.JSON(w, r, http.StatusOK, map[string]any{"product": p})
}

// Super Admin category management.
func (h *CatalogueHandler) AdminListCategories(w http.ResponseWriter, r *http.Request) {
	categories, err := h.Svc.ListAllCategories(r.Context())
	if err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	response.JSON(w, r, http.StatusOK, map[string]any{"categories": categories})
}

func (h *CatalogueHandler) AdminCreateCategory(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	var req catalogueCategoryRequest
	if !decodeCatalogueJSON(w, r, &req) {
		return
	}
	c, err := h.Svc.CreateCategory(r.Context(), domain.CategoryInput{
		Name: req.Name, Slug: req.Slug, Description: req.Description, SortOrder: req.SortOrder,
	}, user.ID, response.RequestID(r))
	if err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	response.JSON(w, r, http.StatusCreated, map[string]any{"category": c})
}

func (h *CatalogueHandler) AdminUpdateCategory(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	var req catalogueCategoryPatch
	if !decodeCatalogueJSON(w, r, &req) {
		return
	}
	description, clearDescription, fields := catalogueOptionalString(req.Description, "description")
	if badCatalogueJSON(w, r, fields) {
		return
	}
	c, err := h.Svc.UpdateCategory(r.Context(), r.PathValue("id"), domain.CategoryUpdate{
		Name: req.Name, Slug: req.Slug, Description: description,
		ClearDescription: clearDescription, SortOrder: req.SortOrder,
	}, user.ID, response.RequestID(r))
	if err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	response.JSON(w, r, http.StatusOK, map[string]any{"category": c})
}

func (h *CatalogueHandler) AdminDeactivateCategory(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	c, err := h.Svc.DeactivateCategory(r.Context(), r.PathValue("id"), user.ID, response.RequestID(r))
	if err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	response.JSON(w, r, http.StatusOK, map[string]any{"category": c})
}

// Vendor-owned catalogue.
func (h *CatalogueHandler) ListVendorProducts(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	products, err := h.Svc.ListVendorProducts(r.Context(), user.ID)
	if err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	response.JSON(w, r, http.StatusOK, map[string]any{"products": products})
}

func (h *CatalogueHandler) GetVendorProduct(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	p, err := h.Svc.FindVendorProduct(r.Context(), user.ID, r.PathValue("id"))
	if err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	response.JSON(w, r, http.StatusOK, map[string]any{"product": p})
}

func (h *CatalogueHandler) CreateVendorProduct(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	var req catalogueProductRequest
	if !decodeCatalogueJSON(w, r, &req) {
		return
	}
	price, fields := catalogueMoney(req.BasePrice, "base_price")
	if badCatalogueJSON(w, r, fields) {
		return
	}
	p, err := h.Svc.CreateProduct(r.Context(), user.ID, domain.ProductInput{
		CategoryID: req.CategoryID, Name: req.Name, Description: req.Description,
		BasePrice: price, StockQuantity: req.StockQuantity,
		ManualAvailability: req.ManualAvailability, ImageKey: req.ImageKey,
	}, response.RequestID(r))
	if err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	response.JSON(w, r, http.StatusCreated, map[string]any{"product": p})
}

func (h *CatalogueHandler) UpdateVendorProduct(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	var req catalogueProductPatch
	if !decodeCatalogueJSON(w, r, &req) {
		return
	}
	description, clearDescription, fields := catalogueOptionalString(req.Description, "description")
	imageKey, clearImageKey, imageFields := catalogueOptionalString(req.ImageKey, "image_key")
	fields = append(fields, imageFields...)
	var price *domain.Money
	if req.BasePrice != nil {
		parsed, priceFields := catalogueMoney(*req.BasePrice, "base_price")
		fields = append(fields, priceFields...)
		price = &parsed
	}
	if badCatalogueJSON(w, r, fields) {
		return
	}
	p, err := h.Svc.UpdateProduct(r.Context(), user.ID, r.PathValue("id"), domain.ProductUpdate{
		CategoryID: req.CategoryID, Name: req.Name, Description: description,
		ClearDescription: clearDescription, BasePrice: price, StockQuantity: req.StockQuantity,
		ManualAvailability: req.ManualAvailability, ImageKey: imageKey, ClearImageKey: clearImageKey,
	}, response.RequestID(r))
	if err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	response.JSON(w, r, http.StatusOK, map[string]any{"product": p})
}

func (h *CatalogueHandler) SoftDeleteVendorProduct(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	p, err := h.Svc.SoftDeleteProduct(r.Context(), user.ID, r.PathValue("id"), response.RequestID(r))
	if err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	response.JSON(w, r, http.StatusOK, map[string]any{"product": p})
}

func (h *CatalogueHandler) SetVendorProductAvailability(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	var req catalogueAvailabilityRequest
	if !decodeCatalogueJSON(w, r, &req) {
		return
	}
	if req.Available == nil {
		httpxerrors.Write(w, r, httpxerrors.Validation([]response.FieldError{{
			Field: "available", Code: "REQUIRED", Message: "available is required.",
		}}))
		return
	}
	p, err := h.Svc.SetProductAvailability(r.Context(), user.ID, r.PathValue("id"), *req.Available, response.RequestID(r))
	if err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	response.JSON(w, r, http.StatusOK, map[string]any{"product": p})
}

func (h *CatalogueHandler) SetVendorProductStock(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	var req catalogueStockRequest
	if !decodeCatalogueJSON(w, r, &req) {
		return
	}
	if req.StockQuantity == nil {
		httpxerrors.Write(w, r, httpxerrors.Validation([]response.FieldError{{
			Field: "stock_quantity", Code: "REQUIRED", Message: "stock_quantity is required.",
		}}))
		return
	}
	p, err := h.Svc.SetProductStock(r.Context(), user.ID, r.PathValue("id"), *req.StockQuantity, response.RequestID(r))
	if err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	response.JSON(w, r, http.StatusOK, map[string]any{"product": p})
}

func (h *CatalogueHandler) AddVendorVariant(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	var req catalogueVariantRequest
	if !decodeCatalogueJSON(w, r, &req) {
		return
	}
	price, fields := catalogueMoney(req.Price, "price")
	if badCatalogueJSON(w, r, fields) {
		return
	}
	active := true
	if req.Active != nil {
		active = *req.Active
	}
	v, p, err := h.Svc.AddVariant(r.Context(), user.ID, r.PathValue("id"),
		domain.VariantInput{Label: req.Label, Price: price, Active: active}, response.RequestID(r))
	if err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	response.JSON(w, r, http.StatusCreated, map[string]any{"variant": v, "product": p})
}

func (h *CatalogueHandler) UpdateVendorVariant(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	var req catalogueVariantPatch
	if !decodeCatalogueJSON(w, r, &req) {
		return
	}
	var price *domain.Money
	var fields []response.FieldError
	if req.Price != nil {
		parsed, priceFields := catalogueMoney(*req.Price, "price")
		fields = append(fields, priceFields...)
		price = &parsed
	}
	if badCatalogueJSON(w, r, fields) {
		return
	}
	v, p, err := h.Svc.UpdateVariant(r.Context(), user.ID, r.PathValue("id"), r.PathValue("variant_id"),
		domain.VariantUpdate{Label: req.Label, Price: price, Active: req.Active}, response.RequestID(r))
	if err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	response.JSON(w, r, http.StatusOK, map[string]any{"variant": v, "product": p})
}

func (h *CatalogueHandler) DisableVendorVariant(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	v, p, err := h.Svc.DisableVariant(r.Context(), user.ID, r.PathValue("id"), r.PathValue("variant_id"), response.RequestID(r))
	if err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	response.JSON(w, r, http.StatusOK, map[string]any{"variant": v, "product": p})
}

// UploadProductImage accepts one image only. The object key is generated by
// the backend and recorded in the controlled upload ledger; client filenames
// and arbitrary keys are never accepted.
func (h *CatalogueHandler) UploadProductImage(w http.ResponseWriter, r *http.Request) {
	user, ok := currentUser(w, r)
	if !ok {
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxProductImageBytes+(1<<20))
	if err := r.ParseMultipartForm(maxProductImageBytes + (1 << 20)); err != nil {
		httpxerrors.Write(w, r, httpxerrors.Validation([]response.FieldError{{
			Field: "image", Code: "INVALID_FORMAT", Message: "Invalid multipart image upload.",
		}}))
		return
	}
	file, _, err := r.FormFile("image")
	if err != nil {
		httpxerrors.Write(w, r, httpxerrors.Validation([]response.FieldError{{
			Field: "image", Code: "REQUIRED", Message: "An image file is required.",
		}}))
		return
	}
	defer file.Close()
	content, err := io.ReadAll(io.LimitReader(file, maxProductImageBytes+1))
	if err != nil {
		httpxerrors.Write(w, r, httpxerrors.New(http.StatusBadRequest, httpxerrors.CodeValidation, "Could not read the image."))
		return
	}
	if len(content) == 0 || len(content) > maxProductImageBytes {
		httpxerrors.Write(w, r, httpxerrors.Validation([]response.FieldError{{
			Field: "image", Code: "INVALID_SIZE", Message: "Image must be between 1 byte and 5 MiB.",
		}}))
		return
	}
	// The declared content type is not trusted; detect it from the bytes so a
	// renamed file cannot bypass the type check.
	contentType := http.DetectContentType(content)
	key, err := h.Svc.UploadProductImage(r.Context(), user.ID, contentType, content, response.RequestID(r))
	if err != nil {
		httpxerrors.Write(w, r, err)
		return
	}
	response.JSON(w, r, http.StatusCreated, map[string]any{"image": map[string]any{
		"object_key": key, "content_type": contentType, "byte_size": len(content),
	}})
}
