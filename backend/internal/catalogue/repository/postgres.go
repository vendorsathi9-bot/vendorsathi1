package repository

import (
	"context"
	"database/sql"
	"errors"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/vendorsaathi/vendorsaathi/backend/internal/catalogue/domain"
)

type Postgres struct {
	DB       *sql.DB
	imageURL func(string) string
}

func NewPostgres(db *sql.DB) *Postgres { return &Postgres{DB: db} }

// WithImageURLResolver attaches the storage URL resolver used to derive a
// runtime public URL from a stored object key. Without one, image_url stays
// nil and clients use the approved no-image state.
func (p *Postgres) WithImageURLResolver(resolve func(string) string) *Postgres {
	p.imageURL = resolve
	return p
}

type scanner interface {
	Scan(dest ...any) error
}

const categoryColumns = `id, name, slug, description, active, sort_order, created_at, updated_at`

const productColumns = `
	p.id, p.vendor_id, p.category_id, p.name, p.description, p.base_price::text,
	p.stock_quantity, p.reserved_quantity, p.manual_availability, p.image_key,
	p.soft_deleted_at, p.created_at, p.updated_at,
	v.approval_status, v.online_status, c.active,
	pv.id, pv.product_id, pv.label, pv.price::text, pv.active, pv.sort_order, pv.created_at, pv.updated_at`

const variantColumns = `id, product_id, label, price::text, active, sort_order, created_at, updated_at`

func moneyFromString(s string) (domain.Money, error) {
	var m domain.Money
	if err := m.UnmarshalJSON([]byte(strconv.Quote(s))); err != nil {
		return domain.Money{}, err
	}
	return m, nil
}

func scanCategory(s scanner) (domain.Category, error) {
	var c domain.Category
	var description sql.NullString
	err := s.Scan(&c.ID, &c.Name, &c.Slug, &description, &c.Active, &c.SortOrder, &c.CreatedAt, &c.UpdatedAt)
	if description.Valid {
		c.Description = &description.String
	}
	return c, err
}

func scanVariant(s scanner) (domain.Variant, error) {
	var v domain.Variant
	var price string
	err := s.Scan(&v.ID, &v.ProductID, &v.Label, &price, &v.Active, &v.SortOrder, &v.CreatedAt, &v.UpdatedAt)
	if err != nil {
		return domain.Variant{}, err
	}
	v.Price, err = moneyFromString(price)
	return v, err
}

func scanProductRow(s scanner) (domain.Product, domain.Variant, bool, error) {
	var p domain.Product
	var description, imageKey sql.NullString
	var softDeleted sql.NullTime
	var basePrice string
	var approval, online string
	var categoryActive bool
	var variantID, variantProductID, variantLabel, variantPrice sql.NullString
	var variantActive sql.NullBool
	var variantSort sql.NullInt64
	var variantCreated, variantUpdated sql.NullTime

	err := s.Scan(&p.ID, &p.VendorID, &p.CategoryID, &p.Name, &description, &basePrice,
		&p.StockQuantity, &p.ReservedQuantity, &p.ManualAvailability, &imageKey,
		&softDeleted, &p.CreatedAt, &p.UpdatedAt, &approval, &online, &categoryActive,
		&variantID, &variantProductID, &variantLabel, &variantPrice, &variantActive,
		&variantSort, &variantCreated, &variantUpdated)
	if err != nil {
		return domain.Product{}, domain.Variant{}, false, err
	}
	if description.Valid {
		p.Description = &description.String
	}
	if imageKey.Valid {
		p.ImageKey = &imageKey.String
	}
	if softDeleted.Valid {
		t := softDeleted.Time
		p.SoftDeletedAt = &t
	}
	p.BasePrice, err = moneyFromString(basePrice)
	if err != nil {
		return domain.Product{}, domain.Variant{}, false, err
	}
	p.AvailableQuantity = p.StockQuantity - p.ReservedQuantity
	p.Orderable = domain.IsOrderable(approval, online, categoryActive, p.ManualAvailability,
		p.AvailableQuantity, softDeleted.Valid)

	var variant domain.Variant
	hasVariant := variantID.Valid
	if hasVariant {
		variant.ID = variantID.String
		variant.ProductID = variantProductID.String
		variant.Label = variantLabel.String
		variant.Active = variantActive.Bool
		variant.SortOrder = int(variantSort.Int64)
		variant.CreatedAt = variantCreated.Time
		variant.UpdatedAt = variantUpdated.Time
		variant.Price, err = moneyFromString(variantPrice.String)
		if err != nil {
			return domain.Product{}, domain.Variant{}, false, err
		}
	}
	return p, variant, hasVariant, nil
}

func (p *Postgres) groupProducts(rows *sql.Rows) ([]domain.Product, error) {
	defer rows.Close()
	products := make([]domain.Product, 0)
	index := map[string]int{}
	for rows.Next() {
		product, variant, hasVariant, err := scanProductRow(rows)
		if err != nil {
			return nil, err
		}
		i, ok := index[product.ID]
		if !ok {
			product.Variants = []domain.Variant{}
			if p.imageURL != nil && product.ImageKey != nil {
				if url := p.imageURL(*product.ImageKey); url != "" {
					product.ImageURL = &url
				}
			}
			products = append(products, product)
			i = len(products) - 1
			index[product.ID] = i
		}
		if hasVariant {
			products[i].Variants = append(products[i].Variants, variant)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return products, nil
}

func mapErr(err error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return ErrNotFound
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case "23505":
			return ErrConflict
		case "23503":
			return ErrNotFound
		}
	}
	return err
}

func isCheckViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23514"
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}

func (p *Postgres) ListActiveCategories(ctx context.Context) ([]domain.Category, error) {
	rows, err := p.DB.QueryContext(ctx, `SELECT `+categoryColumns+` FROM categories WHERE active=TRUE ORDER BY sort_order, name, id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]domain.Category, 0)
	for rows.Next() {
		c, err := scanCategory(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func (p *Postgres) ListAllCategories(ctx context.Context) ([]domain.Category, error) {
	rows, err := p.DB.QueryContext(ctx, `SELECT `+categoryColumns+` FROM categories ORDER BY sort_order, name, id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]domain.Category, 0)
	for rows.Next() {
		c, err := scanCategory(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func (p *Postgres) FindCategory(ctx context.Context, id string) (domain.Category, error) {
	c, err := scanCategory(p.DB.QueryRowContext(ctx, `SELECT `+categoryColumns+` FROM categories WHERE id=$1`, id))
	return c, mapErr(err)
}

func (p *Postgres) CreateCategory(ctx context.Context, in domain.CategoryInput, actorID string) (domain.Category, error) {
	c, err := scanCategory(p.DB.QueryRowContext(ctx, `
		INSERT INTO categories(name, slug, description, sort_order, created_by)
		VALUES ($1,$2,$3,$4,$5)
		RETURNING `+categoryColumns, in.Name, in.Slug, in.Description, in.SortOrder, actorID))
	return c, mapErr(err)
}

func (p *Postgres) UpdateCategory(ctx context.Context, id string, in domain.CategoryUpdate, actorID string) (domain.Category, error) {
	var name, slug, description any
	if in.Name != nil {
		name = *in.Name
	}
	if in.Slug != nil {
		slug = *in.Slug
	}
	if in.Description != nil && !in.ClearDescription {
		description = *in.Description
	}
	var sortOrder any
	if in.SortOrder != nil {
		sortOrder = *in.SortOrder
	}
	c, err := scanCategory(p.DB.QueryRowContext(ctx, `
		UPDATE categories
		SET name=COALESCE($2, name),
		    slug=COALESCE($3, slug),
		    description=CASE WHEN $5 THEN NULL ELSE COALESCE($4, description) END,
		    sort_order=COALESCE($6, sort_order),
		    updated_by=$7,
		    updated_at=NOW()
		WHERE id=$1
		RETURNING `+categoryColumns, id, name, slug, description, in.ClearDescription, sortOrder, actorID))
	return c, mapErr(err)
}

func (p *Postgres) DeactivateCategory(ctx context.Context, id, actorID string) (domain.Category, error) {
	c, err := scanCategory(p.DB.QueryRowContext(ctx, `
		UPDATE categories SET active=FALSE, updated_by=$2, updated_at=NOW()
		WHERE id=$1
		RETURNING `+categoryColumns, id, actorID))
	return c, mapErr(err)
}

func (p *Postgres) SeedCategories(ctx context.Context, actorID string, seeds []domain.CategoryInput) error {
	for _, in := range seeds {
		_, err := p.DB.ExecContext(ctx, `
			INSERT INTO categories(name, slug, description, sort_order, created_by)
			VALUES ($1,$2,$3,$4,$5)
			ON CONFLICT (slug) DO NOTHING`, in.Name, in.Slug, in.Description, in.SortOrder, actorID)
		if err != nil {
			return err
		}
	}
	return nil
}

func (p *Postgres) VendorApproval(ctx context.Context, ownerUserID string) (string, error) {
	var status string
	err := p.DB.QueryRowContext(ctx, `SELECT approval_status FROM vendors WHERE owner_user_id=$1`, ownerUserID).Scan(&status)
	return status, mapErr(err)
}

func (p *Postgres) VendorID(ctx context.Context, ownerUserID string) (string, error) {
	var id string
	err := p.DB.QueryRowContext(ctx, `SELECT id FROM vendors WHERE owner_user_id=$1`, ownerUserID).Scan(&id)
	return id, mapErr(err)
}

func (p *Postgres) CreateDocumentUpload(ctx context.Context, ownerUserID, objectKey, contentType string, byteSize int) error {
	var id string
	err := p.DB.QueryRowContext(ctx, `
		INSERT INTO document_uploads(owner_user_id, purpose, object_key, content_type, byte_size)
		VALUES ($1,'product_image',$2,$3,$4)
		RETURNING id`, ownerUserID, objectKey, contentType, byteSize).Scan(&id)
	return mapErr(err)
}

func (p *Postgres) CreateProduct(ctx context.Context, ownerUserID string, in domain.ProductInput) (domain.Product, error) {
	tx, err := p.DB.BeginTx(ctx, nil)
	if err != nil {
		return domain.Product{}, err
	}
	defer tx.Rollback()

	var vendorID string
	if err := tx.QueryRowContext(ctx, `
		SELECT id FROM vendors WHERE owner_user_id=$1 AND approval_status='approved'`,
		ownerUserID).Scan(&vendorID); err != nil {
		return domain.Product{}, mapErr(err)
	}
	var categoryActive bool
	if err := tx.QueryRowContext(ctx, `SELECT active FROM categories WHERE id=$1`, in.CategoryID).Scan(&categoryActive); err != nil {
		return domain.Product{}, mapErr(err)
	}
	if !categoryActive {
		return domain.Product{}, ErrCategoryInactive
	}

	var documentID string
	if in.ImageKey != nil {
		if err := tx.QueryRowContext(ctx, `
			SELECT id FROM document_uploads
			WHERE object_key=$1 AND owner_user_id=$2 AND purpose='product_image' AND consumed_at IS NULL
			FOR UPDATE`, *in.ImageKey, ownerUserID).Scan(&documentID); err != nil {
			return domain.Product{}, ErrDocumentNotFound
		}
	}

	var imageKey any
	if in.ImageKey != nil {
		imageKey = *in.ImageKey
	}
	var id string
	err = tx.QueryRowContext(ctx, `
		INSERT INTO products(vendor_id, category_id, name, description, base_price, stock_quantity, manual_availability, image_key)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8)
		RETURNING id`, vendorID, in.CategoryID, in.Name, in.Description, in.BasePrice.String(),
		in.StockQuantity, in.ManualAvailability, imageKey).Scan(&id)
	if err != nil {
		return domain.Product{}, mapErr(err)
	}
	if documentID != "" {
		res, err := tx.ExecContext(ctx, `
			UPDATE document_uploads SET consumed_at=NOW(), product_id=$2
			WHERE id=$1 AND consumed_at IS NULL`, documentID, id)
		if err != nil {
			return domain.Product{}, err
		}
		affected, _ := res.RowsAffected()
		if affected != 1 {
			return domain.Product{}, ErrDocumentNotFound
		}
	}
	if err := tx.Commit(); err != nil {
		return domain.Product{}, err
	}
	return p.FindVendorProduct(ctx, ownerUserID, id)
}

const vendorProductWhere = `p.id=$1 AND v.owner_user_id=$2`

func (p *Postgres) FindVendorProduct(ctx context.Context, ownerUserID, id string) (domain.Product, error) {
	rows, err := p.DB.QueryContext(ctx, `
		SELECT `+productColumns+`
		FROM products p
		JOIN vendors v ON v.id=p.vendor_id
		JOIN categories c ON c.id=p.category_id
		LEFT JOIN product_variants pv ON pv.product_id=p.id
		WHERE `+vendorProductWhere+`
		ORDER BY pv.sort_order, pv.created_at, pv.id`, id, ownerUserID)
	if err != nil {
		return domain.Product{}, err
	}
	products, err := p.groupProducts(rows)
	if err != nil {
		return domain.Product{}, err
	}
	if len(products) == 0 {
		return domain.Product{}, ErrNotFound
	}
	return products[0], nil
}

func (p *Postgres) ListVendorProducts(ctx context.Context, ownerUserID string) ([]domain.Product, error) {
	rows, err := p.DB.QueryContext(ctx, `
		SELECT `+productColumns+`
		FROM products p
		JOIN vendors v ON v.id=p.vendor_id
		JOIN categories c ON c.id=p.category_id
		LEFT JOIN product_variants pv ON pv.product_id=p.id
		WHERE v.owner_user_id=$1
		ORDER BY (p.soft_deleted_at IS NOT NULL), p.created_at DESC, p.id DESC, pv.sort_order, pv.id`, ownerUserID)
	if err != nil {
		return nil, err
	}
	return p.groupProducts(rows)
}

// findProductForUpdate locks the parent row inside a transaction and returns
// its current values. Only rows owned by the authenticated vendor are visible.
func (p *Postgres) findProductForUpdate(ctx context.Context, tx *sql.Tx, ownerUserID, id string) (domain.Product, error) {
	rows, err := tx.QueryContext(ctx, `
		SELECT `+productColumns+`
		FROM products p
		JOIN vendors v ON v.id=p.vendor_id
		JOIN categories c ON c.id=p.category_id
		LEFT JOIN product_variants pv ON pv.product_id=p.id
		WHERE `+vendorProductWhere+` AND p.soft_deleted_at IS NULL FOR UPDATE OF p`, id, ownerUserID)
	if err != nil {
		return domain.Product{}, err
	}
	products, err := p.groupProducts(rows)
	if err != nil {
		return domain.Product{}, err
	}
	if len(products) == 0 {
		return domain.Product{}, ErrNotFound
	}
	return products[0], nil
}

func requireApprovedOwner(ctx context.Context, tx *sql.Tx, ownerUserID string) error {
	var id string
	err := tx.QueryRowContext(ctx, `
		SELECT id FROM vendors WHERE owner_user_id=$1 AND approval_status='approved'`, ownerUserID).Scan(&id)
	return mapErr(err)
}

func requireActiveCategory(ctx context.Context, tx *sql.Tx, categoryID string) error {
	var active bool
	if err := tx.QueryRowContext(ctx, `SELECT active FROM categories WHERE id=$1`, categoryID).Scan(&active); err != nil {
		return mapErr(err)
	}
	if !active {
		return ErrCategoryInactive
	}
	return nil
}

func consumeImageKey(ctx context.Context, tx *sql.Tx, ownerUserID, imageKey, productID string) error {
	if imageKey == "" {
		return nil
	}
	var documentID string
	if err := tx.QueryRowContext(ctx, `
		SELECT id FROM document_uploads
		WHERE object_key=$1 AND owner_user_id=$2 AND purpose='product_image' AND consumed_at IS NULL
		FOR UPDATE`, imageKey, ownerUserID).Scan(&documentID); err != nil {
		return ErrDocumentNotFound
	}
	res, err := tx.ExecContext(ctx, `
		UPDATE document_uploads SET consumed_at=NOW(), product_id=$2
		WHERE id=$1 AND consumed_at IS NULL`, documentID, productID)
	if err != nil {
		return err
	}
	affected, _ := res.RowsAffected()
	if affected != 1 {
		return ErrDocumentNotFound
	}
	return nil
}

func (p *Postgres) UpdateProduct(ctx context.Context, ownerUserID, id string, in domain.ProductUpdate) (domain.Product, error) {
	tx, err := p.DB.BeginTx(ctx, nil)
	if err != nil {
		return domain.Product{}, err
	}
	defer tx.Rollback()
	if err := requireApprovedOwner(ctx, tx, ownerUserID); err != nil {
		return domain.Product{}, err
	}
	current, err := p.findProductForUpdate(ctx, tx, ownerUserID, id)
	if err != nil {
		return domain.Product{}, err
	}
	if current.SoftDeletedAt != nil {
		return domain.Product{}, ErrNotFound
	}

	next := current
	if in.CategoryID != nil {
		if err := requireActiveCategory(ctx, tx, *in.CategoryID); err != nil {
			return domain.Product{}, err
		}
		next.CategoryID = *in.CategoryID
	}
	if in.Name != nil {
		next.Name = *in.Name
	}
	if in.ClearDescription {
		next.Description = nil
	} else if in.Description != nil {
		next.Description = in.Description
	}
	if in.BasePrice != nil {
		next.BasePrice = *in.BasePrice
	}
	if in.StockQuantity != nil {
		next.StockQuantity = *in.StockQuantity
	}
	if in.ManualAvailability != nil {
		next.ManualAvailability = *in.ManualAvailability
	}
	imageKey := ""
	if in.ClearImageKey {
		next.ImageKey = nil
	} else if in.ImageKey != nil {
		next.ImageKey = in.ImageKey
		// Re-sending the already stored key is not a new upload and must not
		// fail the update because that ledger row is already consumed.
		if current.ImageKey == nil || *current.ImageKey != *in.ImageKey {
			imageKey = *in.ImageKey
		}
	}

	res, err := tx.ExecContext(ctx, `
		UPDATE products
		SET category_id=$2, name=$3, description=$4, base_price=$5, stock_quantity=$6,
		    manual_availability=$7, image_key=$8, updated_at=NOW()
		WHERE id=$1 AND soft_deleted_at IS NULL`, id, next.CategoryID, next.Name, next.Description,
		next.BasePrice.String(), next.StockQuantity, next.ManualAvailability, next.ImageKey)
	if err != nil {
		if isCheckViolation(err) {
			return domain.Product{}, ErrStockBelowReserved
		}
		return domain.Product{}, mapErr(err)
	}
	affected, _ := res.RowsAffected()
	if affected != 1 {
		return domain.Product{}, ErrNotFound
	}
	if err := consumeImageKey(ctx, tx, ownerUserID, imageKey, id); err != nil {
		return domain.Product{}, err
	}
	if err := tx.Commit(); err != nil {
		return domain.Product{}, err
	}
	return p.FindVendorProduct(ctx, ownerUserID, id)
}

func (p *Postgres) SoftDeleteProduct(ctx context.Context, ownerUserID, id string) (domain.Product, error) {
	tx, err := p.DB.BeginTx(ctx, nil)
	if err != nil {
		return domain.Product{}, err
	}
	defer tx.Rollback()
	if err := requireApprovedOwner(ctx, tx, ownerUserID); err != nil {
		return domain.Product{}, err
	}
	res, err := tx.ExecContext(ctx, `
		UPDATE products SET soft_deleted_at=NOW(), updated_at=NOW()
		WHERE id=$1 AND soft_deleted_at IS NULL AND vendor_id IN (
			SELECT id FROM vendors WHERE owner_user_id=$2 AND approval_status='approved')`, id, ownerUserID)
	if err != nil {
		return domain.Product{}, err
	}
	affected, _ := res.RowsAffected()
	if affected != 1 {
		return domain.Product{}, ErrNotFound
	}
	if err := tx.Commit(); err != nil {
		return domain.Product{}, err
	}
	return p.FindVendorProduct(ctx, ownerUserID, id)
}

func (p *Postgres) SetProductAvailability(ctx context.Context, ownerUserID, id string, available bool) (domain.Product, error) {
	tx, err := p.DB.BeginTx(ctx, nil)
	if err != nil {
		return domain.Product{}, err
	}
	defer tx.Rollback()
	if err := requireApprovedOwner(ctx, tx, ownerUserID); err != nil {
		return domain.Product{}, err
	}
	res, err := tx.ExecContext(ctx, `
		UPDATE products SET manual_availability=$2, updated_at=NOW()
		WHERE id=$1 AND soft_deleted_at IS NULL AND vendor_id IN (
			SELECT id FROM vendors WHERE owner_user_id=$3 AND approval_status='approved')`, id, available, ownerUserID)
	if err != nil {
		return domain.Product{}, err
	}
	affected, _ := res.RowsAffected()
	if affected != 1 {
		return domain.Product{}, ErrNotFound
	}
	if err := tx.Commit(); err != nil {
		return domain.Product{}, err
	}
	return p.FindVendorProduct(ctx, ownerUserID, id)
}

func (p *Postgres) SetProductStock(ctx context.Context, ownerUserID, id string, stock int, requestID string) (domain.Product, error) {
	tx, err := p.DB.BeginTx(ctx, nil)
	if err != nil {
		return domain.Product{}, err
	}
	defer tx.Rollback()
	if err := requireApprovedOwner(ctx, tx, ownerUserID); err != nil {
		return domain.Product{}, err
	}

	var before int
	err = tx.QueryRowContext(ctx, `
		SELECT stock_quantity FROM products
		WHERE id=$1 AND soft_deleted_at IS NULL AND vendor_id IN (
			SELECT id FROM vendors WHERE owner_user_id=$2 AND approval_status='approved')
		FOR UPDATE`, id, ownerUserID).Scan(&before)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Product{}, ErrNotFound
	}
	if err != nil {
		return domain.Product{}, err
	}

	res, err := tx.ExecContext(ctx, `
		UPDATE products SET stock_quantity=$2, updated_at=NOW()
		WHERE id=$1 AND soft_deleted_at IS NULL AND vendor_id IN (
			SELECT id FROM vendors WHERE owner_user_id=$3 AND approval_status='approved')`, id, stock, ownerUserID)
	if err != nil {
		if isCheckViolation(err) {
			return domain.Product{}, ErrStockBelowReserved
		}
		return domain.Product{}, err
	}
	affected, _ := res.RowsAffected()
	if affected != 1 {
		return domain.Product{}, ErrNotFound
	}

	// Internal reconciliation only; no Vendor-facing stock history screen.
	keySuffix := requestID
	if keySuffix == "" {
		keySuffix = strconv.FormatInt(time.Now().UnixNano(), 10)
	}
	idempotencyKey := "manual:" + id + ":" + keySuffix
	if len(idempotencyKey) > 160 {
		idempotencyKey = idempotencyKey[:160]
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO inventory_events(
			product_id, event_type, quantity_delta, actor_user_id, idempotency_key)
		VALUES ($1,'manual_adjustment',$2,$3,$4)
		ON CONFLICT (idempotency_key, event_type) DO NOTHING`,
		id, stock-before, ownerUserID, idempotencyKey); err != nil {
		return domain.Product{}, err
	}

	if err := tx.Commit(); err != nil {
		return domain.Product{}, err
	}
	return p.FindVendorProduct(ctx, ownerUserID, id)
}

func (p *Postgres) AddVariant(ctx context.Context, ownerUserID, productID string, in domain.VariantInput) (domain.Variant, domain.Product, error) {
	tx, err := p.DB.BeginTx(ctx, nil)
	if err != nil {
		return domain.Variant{}, domain.Product{}, err
	}
	defer tx.Rollback()
	if err := requireApprovedOwner(ctx, tx, ownerUserID); err != nil {
		return domain.Variant{}, domain.Product{}, err
	}
	if _, err := p.findProductForUpdate(ctx, tx, ownerUserID, productID); err != nil {
		return domain.Variant{}, domain.Product{}, err
	}
	var id, variantProductID, label, price string
	var active bool
	var sortOrder int
	var createdAt, updatedAt time.Time
	err = tx.QueryRowContext(ctx, `
		INSERT INTO product_variants(product_id, label, price, active, sort_order)
		VALUES ($1,$2,$3,$4,COALESCE((SELECT MAX(sort_order)+1 FROM product_variants WHERE product_id=$1),0))
		RETURNING `+variantColumns, productID, in.Label, in.Price.String(), in.Active).Scan(
		&id, &variantProductID, &label, &price, &active, &sortOrder, &createdAt, &updatedAt)
	if err != nil {
		return domain.Variant{}, domain.Product{}, mapErr(err)
	}
	if err := tx.Commit(); err != nil {
		return domain.Variant{}, domain.Product{}, err
	}
	product, err := p.FindVendorProduct(ctx, ownerUserID, productID)
	if err != nil {
		return domain.Variant{}, domain.Product{}, err
	}
	for _, v := range product.Variants {
		if v.ID == id {
			return v, product, nil
		}
	}
	return domain.Variant{}, domain.Product{}, ErrNotFound
}

func (p *Postgres) FindVariant(ctx context.Context, ownerUserID, productID, variantID string) (domain.Variant, error) {
	product, err := p.FindVendorProduct(ctx, ownerUserID, productID)
	if err != nil {
		return domain.Variant{}, err
	}
	for _, v := range product.Variants {
		if v.ID == variantID {
			return v, nil
		}
	}
	return domain.Variant{}, ErrNotFound
}

func (p *Postgres) UpdateVariant(ctx context.Context, ownerUserID, productID, variantID string, in domain.VariantUpdate) (domain.Variant, domain.Product, error) {
	tx, err := p.DB.BeginTx(ctx, nil)
	if err != nil {
		return domain.Variant{}, domain.Product{}, err
	}
	defer tx.Rollback()
	if err := requireApprovedOwner(ctx, tx, ownerUserID); err != nil {
		return domain.Variant{}, domain.Product{}, err
	}
	if _, err := p.findProductForUpdate(ctx, tx, ownerUserID, productID); err != nil {
		return domain.Variant{}, domain.Product{}, err
	}
	var label string
	var price string
	var active bool
	if err := tx.QueryRowContext(ctx, `
		SELECT label, price::text, active FROM product_variants
		WHERE id=$1 AND product_id=$2 FOR UPDATE`, variantID, productID).Scan(&label, &price, &active); err != nil {
		return domain.Variant{}, domain.Product{}, mapErr(err)
	}
	if in.Label != nil {
		label = *in.Label
	}
	if in.Price != nil {
		price = in.Price.String()
	}
	if in.Active != nil {
		active = *in.Active
	}
	if _, err := tx.ExecContext(ctx, `
		UPDATE product_variants SET label=$2, price=$3, active=$4, updated_at=NOW()
		WHERE id=$1 AND product_id=$5`, variantID, label, price, active, productID); err != nil {
		return domain.Variant{}, domain.Product{}, mapErr(err)
	}
	if err := tx.Commit(); err != nil {
		return domain.Variant{}, domain.Product{}, err
	}
	product, err := p.FindVendorProduct(ctx, ownerUserID, productID)
	if err != nil {
		return domain.Variant{}, domain.Product{}, err
	}
	for _, v := range product.Variants {
		if v.ID == variantID {
			return v, product, nil
		}
	}
	return domain.Variant{}, domain.Product{}, ErrNotFound
}

func (p *Postgres) DisableVariant(ctx context.Context, ownerUserID, productID, variantID string) (domain.Variant, domain.Product, error) {
	tx, err := p.DB.BeginTx(ctx, nil)
	if err != nil {
		return domain.Variant{}, domain.Product{}, err
	}
	defer tx.Rollback()
	if err := requireApprovedOwner(ctx, tx, ownerUserID); err != nil {
		return domain.Variant{}, domain.Product{}, err
	}
	if _, err := p.findProductForUpdate(ctx, tx, ownerUserID, productID); err != nil {
		return domain.Variant{}, domain.Product{}, err
	}
	res, err := tx.ExecContext(ctx, `
		UPDATE product_variants SET active=FALSE, updated_at=NOW()
		WHERE id=$1 AND product_id=$2`, variantID, productID)
	if err != nil {
		return domain.Variant{}, domain.Product{}, err
	}
	affected, _ := res.RowsAffected()
	if affected != 1 {
		return domain.Variant{}, domain.Product{}, ErrNotFound
	}
	if err := tx.Commit(); err != nil {
		return domain.Variant{}, domain.Product{}, err
	}
	product, err := p.FindVendorProduct(ctx, ownerUserID, productID)
	if err != nil {
		return domain.Variant{}, domain.Product{}, err
	}
	for _, v := range product.Variants {
		if v.ID == variantID {
			return v, product, nil
		}
	}
	return domain.Variant{}, domain.Product{}, ErrNotFound
}

func (p *Postgres) ListPublicProducts(ctx context.Context, vendorID string) ([]domain.Product, error) {
	rows, err := p.DB.QueryContext(ctx, `
		SELECT `+productColumns+`
		FROM products p
		JOIN vendors v ON v.id=p.vendor_id
		JOIN categories c ON c.id=p.category_id
		LEFT JOIN product_variants pv ON pv.product_id=p.id
		WHERE p.vendor_id=$1 AND p.soft_deleted_at IS NULL AND v.approval_status='approved'
		ORDER BY p.created_at DESC, p.id DESC, pv.sort_order, pv.id`, vendorID)
	if err != nil {
		return nil, err
	}
	return p.groupProducts(rows)
}

func (p *Postgres) FindPublicProduct(ctx context.Context, id string) (domain.Product, error) {
	rows, err := p.DB.QueryContext(ctx, `
		SELECT `+productColumns+`
		FROM products p
		JOIN vendors v ON v.id=p.vendor_id
		JOIN categories c ON c.id=p.category_id
		LEFT JOIN product_variants pv ON pv.product_id=p.id
		WHERE p.id=$1 AND p.soft_deleted_at IS NULL AND v.approval_status='approved'
		ORDER BY pv.sort_order, pv.id`, id)
	if err != nil {
		return domain.Product{}, err
	}
	products, err := p.groupProducts(rows)
	if err != nil {
		return domain.Product{}, err
	}
	if len(products) == 0 {
		return domain.Product{}, ErrNotFound
	}
	return products[0], nil
}

func (p *Postgres) InsertOrderItemSnapshot(ctx context.Context, orderID, productID, variantID, vendorID, name string, unitPrice domain.Money, quantity int) error {
	var variant any
	if variantID != "" {
		variant = variantID
	}
	lineTotal := domain.NewMoney(unitPrice.Paise * int64(quantity)).String()
	_, err := p.DB.ExecContext(ctx, `
		INSERT INTO order_items(order_id, product_id, variant_id, vendor_id, product_name_snapshot, unit_price_snapshot, quantity, line_total)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8)`, orderID, productID, variant, vendorID, name, unitPrice.String(), quantity, lineTotal)
	return err
}

func (p *Postgres) ReadOrderItemSnapshot(ctx context.Context, orderID string) (string, error) {
	var name string
	err := p.DB.QueryRowContext(ctx, `SELECT product_name_snapshot FROM order_items WHERE order_id=$1`, orderID).Scan(&name)
	return name, mapErr(err)
}
