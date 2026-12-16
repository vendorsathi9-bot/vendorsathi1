package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/vendorsaathi/vendorsaathi/backend/internal/discovery/domain"
)

type PostgresRepository struct {
	DB       *sql.DB
	imageURL func(string) string
	routing  RoadRouter
}

type RoadRouter interface {
	DistanceMetres(context.Context, float64, float64, float64, float64) (int64, error)
}

func NewPostgresRepository(db *sql.DB) *PostgresRepository {
	return &PostgresRepository{DB: db}
}

func (r *PostgresRepository) WithImageURLResolver(resolve func(string) string) *PostgresRepository {
	r.imageURL = resolve
	return r
}

func (r *PostgresRepository) WithRouting(router RoadRouter) *PostgresRepository {
	r.routing = router
	return r
}

func (r *PostgresRepository) DiscoverVendors(ctx context.Context, params domain.DiscoveryVendorParams) ([]domain.DiscoveryVendor, string, error) {
	// Build query with filters
	where := []string{
		"v.approval_status = 'approved'",
		"v.latitude IS NOT NULL",
		"v.longitude IS NOT NULL",
	}
	args := []any{}
	argIdx := 1

	if params.Query != "" {
		where = append(where, fmt.Sprintf("(v.business_name ILIKE $%d OR v.owner_name ILIKE $%d)", argIdx, argIdx))
		args = append(args, "%"+params.Query+"%")
		argIdx++
	}

	if params.FulfilmentType == "delivery" {
		where = append(where, "v.delivery_enabled = true")
	} else if params.FulfilmentType == "pickup" {
		where = append(where, "v.pickup_enabled = true")
	}

	// Only show online vendors for new orders, but offline vendors are still discoverable
	where = append(where, "v.online_status IN ('online', 'offline')")

	if params.CategoryID != "" {
		where = append(where, fmt.Sprintf(`EXISTS (SELECT 1 FROM products p WHERE p.vendor_id = v.id AND p.category_id = $%d AND p.soft_deleted_at IS NULL AND p.manual_availability = true AND p.stock_quantity > p.reserved_quantity)`, argIdx))
		args = append(args, params.CategoryID)
		argIdx++
	}

	whereClause := strings.Join(where, " AND ")

	// Fetch candidates first to compute distance
	baseQuery := fmt.Sprintf(`
		SELECT v.id, v.business_name, v.owner_name, v.business_address, v.latitude, v.longitude,
		       v.delivery_enabled, v.pickup_enabled, v.online_status,
		       v.created_at, v.updated_at
		FROM vendors v
		WHERE %s
		ORDER BY v.business_name, v.id
	`, whereClause)

	rows, err := r.DB.QueryContext(ctx, baseQuery, args...)
	if err != nil {
		return nil, "", err
	}
	defer rows.Close()

	type vendorRow struct {
		domain.DiscoveryVendor
		distanceMetres *int64
	}

	var candidates []vendorRow
	for rows.Next() {
		var v vendorRow
		if err := rows.Scan(&v.ID, &v.BusinessName, &v.OwnerName, &v.BusinessAddress, &v.Latitude, &v.Longitude,
			&v.DeliveryEnabled, &v.PickupEnabled, &v.OnlineStatus, &v.CreatedAt, &v.UpdatedAt); err != nil {
			return nil, "", err
		}
		// Approval status is already filtered; can_accept_new_orders = approved + online + (delivery|pickup)
		v.CanAcceptOrders = v.OnlineStatus == "online" && (v.DeliveryEnabled || v.PickupEnabled)
		candidates = append(candidates, v)
	}
	if err := rows.Err(); err != nil {
		return nil, "", err
	}
	if r.routing != nil && params.CustomerPincode != "" {
		var customerLat, customerLon float64
		err := r.DB.QueryRowContext(ctx, `SELECT latitude, longitude FROM service_pincodes WHERE pincode = $1 AND active = true AND latitude IS NOT NULL AND longitude IS NOT NULL`, params.CustomerPincode).Scan(&customerLat, &customerLon)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return nil, "", err
		}
		if err == nil {
			for index := range candidates {
				metres, routeErr := r.routing.DistanceMetres(ctx, customerLat, customerLon, candidates[index].Latitude, candidates[index].Longitude)
				if routeErr == nil {
					candidates[index].distanceMetres = &metres
				}
			}
			sort.SliceStable(candidates, func(left, right int) bool {
				if candidates[left].distanceMetres == nil {
					return false
				}
				if candidates[right].distanceMetres == nil {
					return true
				}
				return *candidates[left].distanceMetres < *candidates[right].distanceMetres
			})
		}
	}

	// Apply limit
	limit := params.Limit
	if limit <= 0 || limit > 50 {
		limit = 20
	}
	offset := 0
	if params.Cursor != "" {
		parsed, err := strconv.Atoi(params.Cursor)
		if err == nil && parsed >= 0 && parsed <= len(candidates) {
			offset = parsed
		}
	}
	candidates = candidates[offset:]
	nextCursor := ""
	if len(candidates) > limit {
		candidates = candidates[:limit]
		nextCursor = strconv.Itoa(offset + limit)
	}

	// Convert to result
	result := make([]domain.DiscoveryVendor, len(candidates))
	for i, c := range candidates {
		d := c.DiscoveryVendor
		if c.distanceMetres != nil {
			kilometres := float64(*c.distanceMetres) / 1000
			d.DistanceKm = &kilometres
		}
		result[i] = d
	}

	return result, nextCursor, nil
}

func (r *PostgresRepository) DiscoverProducts(ctx context.Context, params domain.DiscoveryProductParams) ([]domain.DiscoveryProduct, string, error) {
	where := []string{
		"p.soft_deleted_at IS NULL",
		"v.approval_status = 'approved'",
		"v.online_status IN ('online', 'offline')",
		"c.active = true",
	}
	args := []any{}
	argIdx := 1

	if params.Query != "" {
		where = append(where, fmt.Sprintf("(p.name ILIKE $%d)", argIdx))
		args = append(args, "%"+params.Query+"%")
		argIdx++
	}

	if params.CategoryID != "" {
		where = append(where, fmt.Sprintf("p.category_id = $%d", argIdx))
		args = append(args, params.CategoryID)
		argIdx++
	}

	// Filter by serviceable pincode - vendors must serve this pincode for delivery
	// For now, we assume all approved vendors serve all active service pincodes
	// A more complete implementation would have vendor_service_areas table
	if params.CustomerPincode != "" {
		where = append(where, fmt.Sprintf(`EXISTS (SELECT 1 FROM service_pincodes sp WHERE sp.pincode = $%d AND sp.active = true)`, argIdx))
		args = append(args, params.CustomerPincode)
		argIdx++
	}
	if params.Cursor != "" {
		if _, err := time.Parse(time.RFC3339Nano, params.Cursor); err == nil {
			where = append(where, fmt.Sprintf("p.created_at < $%d", argIdx))
			args = append(args, params.Cursor)
			argIdx++
		}
	}

	whereClause := strings.Join(where, " AND ")

	query := fmt.Sprintf(`
		SELECT p.id, p.vendor_id, v.business_name, p.category_id, c.name,
		       p.name, p.description, p.base_price::text, p.stock_quantity, p.reserved_quantity,
		       p.manual_availability, p.image_key,
		       p.created_at, p.updated_at, v.online_status, v.delivery_enabled, v.pickup_enabled
		FROM products p
		JOIN vendors v ON p.vendor_id = v.id
		JOIN categories c ON p.category_id = c.id
		WHERE %s
		ORDER BY p.created_at DESC
		LIMIT $%d
	`, whereClause, argIdx)
	args = append(args, params.Limit)

	rows, err := r.DB.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, "", err
	}
	defer rows.Close()

	products := make([]domain.DiscoveryProduct, 0)
	for rows.Next() {
		var p domain.DiscoveryProduct
		var basePrice string
		var onlineStatus string
		var deliveryEnabled, pickupEnabled bool
		if err := rows.Scan(&p.ID, &p.VendorID, &p.VendorName, &p.CategoryID, &p.CategoryName,
			&p.Name, &p.Description, &basePrice, &p.StockQuantity, &p.AvailableQty,
			&p.ManualAvail, &p.ImageKey, &p.CreatedAt, &p.UpdatedAt, &onlineStatus, &deliveryEnabled, &pickupEnabled); err != nil {
			return nil, "", err
		}
		p.AvailableQty = p.StockQuantity - p.AvailableQty
		p.BasePrice = basePrice
		if r.imageURL != nil && p.ImageKey != nil {
			if imageURL := r.imageURL(*p.ImageKey); imageURL != "" {
				p.ImageURL = &imageURL
			}
		}
		p.Orderable = p.ManualAvail && p.AvailableQty > 0 && onlineStatus == "online" && (deliveryEnabled || pickupEnabled)
		products = append(products, p)
	}

	// Fetch variants for each product
	for i := range products {
		variants, err := r.fetchVariants(ctx, products[i].ID)
		if err != nil {
			return nil, "", err
		}
		products[i].Variants = variants
	}

	nextCursor := ""
	if len(products) == params.Limit && len(products) > 0 {
		nextCursor = products[len(products)-1].CreatedAt.Format(time.RFC3339Nano)
	}
	return products, nextCursor, nil
}

func (r *PostgresRepository) fetchVariants(ctx context.Context, productID string) ([]domain.VariantSnapshot, error) {
	const q = `SELECT id, label, price::text, active, sort_order FROM product_variants WHERE product_id = $1 AND active = true ORDER BY sort_order`
	rows, err := r.DB.QueryContext(ctx, q, productID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	variants := make([]domain.VariantSnapshot, 0)
	for rows.Next() {
		var v domain.VariantSnapshot
		var price string
		if err := rows.Scan(&v.ID, &v.Label, &price, &v.Active, &v.SortOrder); err != nil {
			return nil, err
		}
		v.Price = price
		variants = append(variants, v)
	}
	return variants, rows.Err()
}

func (r *PostgresRepository) GetVendorProducts(ctx context.Context, vendorID string, categoryID string, limit int, cursor string) ([]domain.DiscoveryProduct, string, error) {
	where := []string{
		"p.vendor_id = $1",
		"p.soft_deleted_at IS NULL",
		"v.approval_status = 'approved'",
		"c.active = true",
	}
	args := []any{vendorID}
	argIdx := 2

	if categoryID != "" {
		where = append(where, fmt.Sprintf("p.category_id = $%d", argIdx))
		args = append(args, categoryID)
		argIdx++
	}

	if cursor != "" {
		where = append(where, fmt.Sprintf("p.created_at < $%d", argIdx))
		args = append(args, cursor)
		argIdx++
	}

	whereClause := strings.Join(where, " AND ")

	query := fmt.Sprintf(`
		SELECT p.id, p.vendor_id, v.business_name, p.category_id, c.name,
		       p.name, p.description, p.base_price::text, p.stock_quantity, p.reserved_quantity,
		       p.manual_availability, p.image_key,
		       p.created_at, p.updated_at, v.online_status, v.delivery_enabled, v.pickup_enabled
		FROM products p
		JOIN vendors v ON p.vendor_id = v.id
		JOIN categories c ON p.category_id = c.id
		WHERE %s
		ORDER BY p.created_at DESC
		LIMIT $%d
	`, whereClause, argIdx)
	if limit <= 0 || limit > 50 {
		limit = 20
	}
	args = append(args, limit)

	rows, err := r.DB.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, "", err
	}
	defer rows.Close()

	products := make([]domain.DiscoveryProduct, 0)
	for rows.Next() {
		var p domain.DiscoveryProduct
		var basePrice string
		var onlineStatus string
		var deliveryEnabled, pickupEnabled bool
		if err := rows.Scan(&p.ID, &p.VendorID, &p.VendorName, &p.CategoryID, &p.CategoryName,
			&p.Name, &p.Description, &basePrice, &p.StockQuantity, &p.AvailableQty,
			&p.ManualAvail, &p.ImageKey, &p.CreatedAt, &p.UpdatedAt, &onlineStatus, &deliveryEnabled, &pickupEnabled); err != nil {
			return nil, "", err
		}
		p.AvailableQty = p.StockQuantity - p.AvailableQty
		p.BasePrice = basePrice
		if r.imageURL != nil && p.ImageKey != nil {
			if imageURL := r.imageURL(*p.ImageKey); imageURL != "" {
				p.ImageURL = &imageURL
			}
		}
		p.Orderable = p.ManualAvail && p.AvailableQty > 0 && onlineStatus == "online" && (deliveryEnabled || pickupEnabled)
		products = append(products, p)
	}

	// Fetch variants
	for i := range products {
		variants, err := r.fetchVariants(ctx, products[i].ID)
		if err != nil {
			return nil, "", err
		}
		products[i].Variants = variants
	}

	nextCursor := ""
	if len(products) == limit && len(products) > 0 {
		nextCursor = products[len(products)-1].CreatedAt.Format(time.RFC3339Nano)
	}

	return products, nextCursor, nil
}

var ErrVendorNotFound = errors.New("vendor not found")
