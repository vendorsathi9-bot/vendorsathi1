package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/vendorsaathi/vendorsaathi/backend/internal/cart/domain"
	catdomain "github.com/vendorsaathi/vendorsaathi/backend/internal/catalogue/domain"
)

type PostgresRepository struct {
	DB      *sql.DB
	Routing RoadRouter
}

var ErrInvalidCartItem = errors.New("invalid cart item")

type RoadRouter interface {
	DistanceMetres(context.Context, float64, float64, float64, float64) (int64, error)
}

func NewPostgresRepository(db *sql.DB) *PostgresRepository {
	return &PostgresRepository{DB: db}
}

func (r *PostgresRepository) WithRouting(router RoadRouter) *PostgresRepository {
	r.Routing = router
	return r
}

func (r *PostgresRepository) ValidateCart(ctx context.Context, items []domain.CartItem) (domain.CartValidateResponse, error) {
	if len(items) == 0 {
		return domain.CartValidateResponse{Valid: false, Error: "Cart cannot be empty."}, nil
	}

	// Check all items belong to same vendor
	var vendorID string
	for i, item := range items {
		var pid string
		err := r.DB.QueryRowContext(ctx, `SELECT vendor_id FROM products WHERE id = $1 AND soft_deleted_at IS NULL`, item.ProductID).Scan(&pid)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return domain.CartValidateResponse{Valid: false, Error: fmt.Sprintf("Product %s not found.", item.ProductID)}, nil
			}
			return domain.CartValidateResponse{}, err
		}
		if i == 0 {
			vendorID = pid
		} else if pid != vendorID {
			return domain.CartValidateResponse{Valid: false, Error: "Cart contains items from multiple vendors."}, nil
		}
	}

	// Validate each item
	quantitiesByProduct := make(map[string]int)
	for _, item := range items {
		if item.Quantity <= 0 || quantitiesByProduct[item.ProductID] > 10000-item.Quantity {
			return domain.CartValidateResponse{Valid: false, Error: "Invalid quantity."}, nil
		}
		quantitiesByProduct[item.ProductID] += item.Quantity
	}
	for productID, quantity := range quantitiesByProduct {
		var available int
		if err := r.DB.QueryRowContext(ctx, `SELECT stock_quantity - reserved_quantity FROM products WHERE id = $1`, productID).Scan(&available); err != nil {
			return domain.CartValidateResponse{}, err
		}
		if quantity > available {
			return domain.CartValidateResponse{Valid: false, Error: "Quantity exceeds available stock."}, nil
		}
	}
	var snapshots []domain.CartItemSnapshot
	allAvailable := true
	for _, item := range items {
		snapshot, err := r.validateCartItem(ctx, item, vendorID)
		if err != nil {
			if errors.Is(err, ErrInvalidCartItem) {
				return domain.CartValidateResponse{Valid: false, Error: err.Error()}, nil
			}
			return domain.CartValidateResponse{}, err
		}
		snapshots = append(snapshots, snapshot)
		if !snapshot.Available {
			allAvailable = false
		}
	}

	return domain.CartValidateResponse{
		Valid:    allAvailable,
		VendorID: vendorID,
		Items:    snapshots,
	}, nil
}

func (r *PostgresRepository) validateCartItem(ctx context.Context, item domain.CartItem, vendorID string) (domain.CartItemSnapshot, error) {
	// Fetch product
	var p catdomain.Product
	var basePrice string
	err := r.DB.QueryRowContext(ctx, `
		SELECT id, vendor_id, category_id, name, description, base_price::text, stock_quantity, reserved_quantity,
		       manual_availability, image_key, soft_deleted_at
		FROM products WHERE id = $1`, item.ProductID).Scan(
		&p.ID, &p.VendorID, &p.CategoryID, &p.Name, &p.Description, &basePrice, &p.StockQuantity, &p.ReservedQuantity,
		&p.ManualAvailability, &p.ImageKey, &p.SoftDeletedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return domain.CartItemSnapshot{}, fmt.Errorf("%w: product not found", ErrInvalidCartItem)
		}
		return domain.CartItemSnapshot{}, err
	}
	p.BasePrice = catdomain.Money{}
	if err := p.BasePrice.UnmarshalJSON([]byte(`"` + basePrice + `"`)); err != nil {
		return domain.CartItemSnapshot{}, err
	}
	p.AvailableQuantity = p.StockQuantity - p.ReservedQuantity

	// Validate product belongs to same vendor
	if p.VendorID != vendorID {
		return domain.CartItemSnapshot{}, fmt.Errorf("%w: product vendor mismatch", ErrInvalidCartItem)
	}

	// Validate variant if specified
	var variantPrice string
	var variantLabel string
	if item.VariantID != "" {
		var v catdomain.Variant
		var vprice string
		err := r.DB.QueryRowContext(ctx, `SELECT id, product_id, label, price::text, active, sort_order FROM product_variants WHERE id = $1 AND product_id = $2`, item.VariantID, item.ProductID).Scan(&v.ID, &v.ProductID, &v.Label, &vprice, &v.Active, &v.SortOrder)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return domain.CartItemSnapshot{}, fmt.Errorf("%w: variant not found for this product", ErrInvalidCartItem)
			}
			return domain.CartItemSnapshot{}, err
		}
		v.Price = catdomain.Money{}
		if err := v.Price.UnmarshalJSON([]byte(`"` + vprice + `"`)); err != nil {
			return domain.CartItemSnapshot{}, err
		}
		if !v.Active {
			return domain.CartItemSnapshot{}, fmt.Errorf("%w: variant is not active", ErrInvalidCartItem)
		}
		variantPrice = v.Price.String()
		variantLabel = v.Label
	} else {
		var activeVariants int
		if err := r.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM product_variants WHERE product_id = $1 AND active = true`, item.ProductID).Scan(&activeVariants); err != nil {
			return domain.CartItemSnapshot{}, err
		}
		if activeVariants > 0 {
			return domain.CartItemSnapshot{}, fmt.Errorf("%w: select a product variant", ErrInvalidCartItem)
		}
		variantPrice = p.BasePrice.String()
	}

	// Validate quantity
	if item.Quantity <= 0 {
		return domain.CartItemSnapshot{}, fmt.Errorf("%w: quantity must be positive", ErrInvalidCartItem)
	}
	if item.Quantity > p.AvailableQuantity {
		return domain.CartItemSnapshot{}, fmt.Errorf("%w: quantity exceeds available stock", ErrInvalidCartItem)
	}

	// Check product is orderable
	available := p.ManualAvailability && p.AvailableQuantity > 0 && p.SoftDeletedAt == nil

	subtotal := calculateSubtotal(variantPrice, item.Quantity)

	return domain.CartItemSnapshot{
		ProductID:    p.ID,
		VariantID:    item.VariantID,
		ProductName:  p.Name,
		VariantLabel: variantLabel,
		Quantity:     item.Quantity,
		UnitPrice:    variantPrice,
		Subtotal:     subtotal,
		Available:    available,
	}, nil
}

func calculateSubtotal(unitPrice string, qty int) string {
	// unitPrice is like "120.00"
	parts := strings.Split(unitPrice, ".")
	whole, _ := strconv.ParseInt(parts[0], 10, 64)
	frac := "00"
	if len(parts) > 1 {
		frac = parts[1]
		if len(frac) == 1 {
			frac += "0"
		} else if len(frac) > 2 {
			frac = frac[:2]
		}
	}
	paise, _ := strconv.ParseInt(frac, 10, 64)
	totalPaise := (whole*100 + paise) * int64(qty)
	return fmt.Sprintf("%d.%02d", totalPaise/100, totalPaise%100)
}

func (r *PostgresRepository) GetQuote(ctx context.Context, items []domain.CartItem, fulfilmentType, customerPincode string) (domain.CartQuoteResponse, error) {
	validation, err := r.ValidateCart(ctx, items)
	if err != nil {
		return domain.CartQuoteResponse{}, err
	}
	if !validation.Valid {
		return domain.CartQuoteResponse{Valid: false, Error: "Cart validation failed."}, nil
	}
	var onlineStatus, approvalStatus string
	var deliveryEnabled, pickupEnabled bool
	if err := r.DB.QueryRowContext(ctx, `SELECT online_status, approval_status, delivery_enabled, pickup_enabled FROM vendors WHERE id = $1`, validation.VendorID).Scan(&onlineStatus, &approvalStatus, &deliveryEnabled, &pickupEnabled); err != nil {
		return domain.CartQuoteResponse{}, err
	}
	if approvalStatus != "approved" || onlineStatus != "online" {
		return domain.CartQuoteResponse{Valid: false, Error: "Vendor is not accepting new orders."}, nil
	}
	if fulfilmentType == "pickup" && !pickupEnabled || fulfilmentType == "delivery" && !deliveryEnabled {
		return domain.CartQuoteResponse{Valid: false, Error: "Selected fulfilment type is unavailable."}, nil
	}

	// Calculate subtotal
	var subtotalPaise int64
	for _, item := range validation.Items {
		parts := strings.Split(item.Subtotal, ".")
		whole, _ := strconv.ParseInt(parts[0], 10, 64)
		frac := "00"
		if len(parts) > 1 {
			frac = parts[1]
			if len(frac) == 1 {
				frac += "0"
			} else if len(frac) > 2 {
				frac = frac[:2]
			}
		}
		paise, _ := strconv.ParseInt(frac, 10, 64)
		subtotalPaise += whole*100 + paise
	}

	var deliveryFeePaise int64
	var pickupFeePaise int64

	var distanceMetres int64
	if fulfilmentType == "delivery" {
		// Check pincode is serviceable
		var active bool
		err := r.DB.QueryRowContext(ctx, `SELECT active FROM service_pincodes WHERE pincode = $1`, customerPincode).Scan(&active)
		if err != nil || !active {
			return domain.CartQuoteResponse{Valid: false, Error: "Delivery not available to this pincode."}, nil
		}

		var customerLat, customerLon float64
		err = r.DB.QueryRowContext(ctx, `SELECT latitude, longitude FROM service_pincodes WHERE pincode = $1 AND active = true AND latitude IS NOT NULL AND longitude IS NOT NULL`, customerPincode).Scan(&customerLat, &customerLon)
		if errors.Is(err, sql.ErrNoRows) {
			return domain.CartQuoteResponse{Valid: false, Error: "Delivery location reference is unavailable for this pincode."}, nil
		}
		if err != nil {
			return domain.CartQuoteResponse{}, err
		}
		var vendorLat, vendorLon float64
		err = r.DB.QueryRowContext(ctx, `SELECT latitude, longitude FROM vendors WHERE id = $1 AND latitude IS NOT NULL AND longitude IS NOT NULL`, validation.VendorID).Scan(&vendorLat, &vendorLon)
		if errors.Is(err, sql.ErrNoRows) {
			return domain.CartQuoteResponse{Valid: false, Error: "Vendor location is unavailable."}, nil
		}
		if err != nil {
			return domain.CartQuoteResponse{}, err
		}
		var ratePaisePerKm int64
		err = r.DB.QueryRowContext(ctx, `SELECT customer_delivery_rate_paise_per_km FROM delivery_pricing_configs ORDER BY created_at DESC, id DESC LIMIT 1`).Scan(&ratePaisePerKm)
		if errors.Is(err, sql.ErrNoRows) {
			return domain.CartQuoteResponse{Valid: false, Error: "Delivery rate is not configured."}, nil
		}
		if err != nil {
			return domain.CartQuoteResponse{}, err
		}
		if r.Routing == nil {
			return domain.CartQuoteResponse{Valid: false, Error: "Road routing is unavailable. Please retry later."}, nil
		}
		metres, err := r.Routing.DistanceMetres(ctx, vendorLat, vendorLon, customerLat, customerLon)
		if err != nil {
			return domain.CartQuoteResponse{Valid: false, Error: "Road routing is unavailable. Please retry later."}, nil
		}
		distanceMetres = metres
		if ratePaisePerKm > 0 && metres > (1<<63-1-500)/ratePaisePerKm {
			return domain.CartQuoteResponse{}, errors.New("delivery fee overflow")
		}
		deliveryFeePaise = (metres*ratePaisePerKm + 500) / 1000
	} else if fulfilmentType == "pickup" {
		pickupFeePaise = 0
	} else {
		return domain.CartQuoteResponse{Valid: false, Error: "Invalid fulfilment type."}, nil
	}

	totalPaise := subtotalPaise + deliveryFeePaise + pickupFeePaise

	formatMoney := func(paise int64) string {
		return fmt.Sprintf("%d.%02d", paise/100, paise%100)
	}

	return domain.CartQuoteResponse{
		Valid:          true,
		VendorID:       validation.VendorID,
		Items:          validation.Items,
		Subtotal:       formatMoney(subtotalPaise),
		DeliveryFee:    formatMoney(deliveryFeePaise),
		DistanceMetres: distanceMetres,
		PickupFee:      formatMoney(pickupFeePaise),
		Total:          formatMoney(totalPaise),
		Currency:       "INR",
		QuoteExpiry:    time.Now().Add(10 * time.Minute).Format(time.RFC3339),
	}, nil
}
