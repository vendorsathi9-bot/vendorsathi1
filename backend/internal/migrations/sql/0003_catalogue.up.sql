BEGIN;

-- Admin-managed global categories. Vendors can only select from these rows.
CREATE TABLE IF NOT EXISTS categories (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(120) NOT NULL CHECK (BTRIM(name) <> ''),
    slug VARCHAR(140) NOT NULL CHECK (BTRIM(slug) <> ''),
    description TEXT,
    active BOOLEAN NOT NULL DEFAULT TRUE,
    sort_order INTEGER NOT NULL DEFAULT 0,
    created_by UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    updated_by UUID REFERENCES users(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT uq_categories_slug UNIQUE (slug),
    CONSTRAINT ck_categories_sort_order CHECK (sort_order >= 0)
);

CREATE INDEX IF NOT EXISTS ix_categories_active_sort ON categories(active, sort_order, name);

-- Vendor-owned catalogue. One image reference and one shared stock quantity
-- per product, regardless of how many variants exist.
CREATE TABLE IF NOT EXISTS products (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    vendor_id UUID NOT NULL REFERENCES vendors(id) ON DELETE RESTRICT,
    category_id UUID NOT NULL REFERENCES categories(id) ON DELETE RESTRICT,
    name VARCHAR(180) NOT NULL CHECK (BTRIM(name) <> ''),
    description TEXT,
    base_price NUMERIC(12,2) NOT NULL CHECK (base_price >= 0),
    stock_quantity INTEGER NOT NULL DEFAULT 0 CHECK (stock_quantity >= 0),
    reserved_quantity INTEGER NOT NULL DEFAULT 0 CHECK (reserved_quantity >= 0),
    manual_availability BOOLEAN NOT NULL DEFAULT TRUE,
    image_key TEXT,
    soft_deleted_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT ck_products_reserved_le_stock CHECK (reserved_quantity <= stock_quantity),
    CONSTRAINT ck_products_image_key CHECK (image_key IS NULL OR BTRIM(image_key) <> '')
);

CREATE INDEX IF NOT EXISTS ix_products_vendor_active ON products(vendor_id, soft_deleted_at, created_at DESC, id DESC);
CREATE INDEX IF NOT EXISTS ix_products_category_vendor ON products(category_id, vendor_id);
CREATE INDEX IF NOT EXISTS ix_products_vendor_availability ON products(vendor_id, manual_availability);

-- Optional variants. Each has its own price but there is deliberately no
-- stock column: stock is reserved on the parent product.
CREATE TABLE IF NOT EXISTS product_variants (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    product_id UUID NOT NULL REFERENCES products(id) ON DELETE CASCADE,
    label VARCHAR(120) NOT NULL CHECK (BTRIM(label) <> ''),
    price NUMERIC(12,2) NOT NULL CHECK (price >= 0),
    active BOOLEAN NOT NULL DEFAULT TRUE,
    sort_order INTEGER NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT uq_product_variants_label UNIQUE (product_id, label),
    CONSTRAINT ck_variants_sort_order CHECK (sort_order >= 0)
);

CREATE INDEX IF NOT EXISTS ix_product_variants_product_active ON product_variants(product_id, active, sort_order);

-- Immutable purchase line snapshots. The orders table does not exist yet;
-- the order slice will add the authoritative order_id foreign key. Snapshot
-- columns are created now so renaming or soft-deleting a catalogue product
-- cannot destroy historical order lines.
CREATE TABLE IF NOT EXISTS order_items (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    order_id UUID NOT NULL,
    product_id UUID NOT NULL REFERENCES products(id) ON DELETE RESTRICT,
    variant_id UUID REFERENCES product_variants(id) ON DELETE RESTRICT,
    vendor_id UUID NOT NULL REFERENCES vendors(id) ON DELETE RESTRICT,
    product_name_snapshot VARCHAR(180) NOT NULL,
    variant_label_snapshot VARCHAR(120),
    unit_price_snapshot NUMERIC(12,2) NOT NULL CHECK (unit_price_snapshot >= 0),
    quantity INTEGER NOT NULL CHECK (quantity > 0),
    line_total NUMERIC(12,2) NOT NULL CHECK (line_total >= 0),
    currency CHAR(3) NOT NULL DEFAULT 'INR',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS ix_order_items_order ON order_items(order_id);
CREATE INDEX IF NOT EXISTS ix_order_items_product ON order_items(product_id);

-- Extend the existing controlled-upload ledger to product images. The backend
-- never accepts a client-invented object key as proof of upload. Drop any
-- existing check on `purpose` by inspecting the catalog, not by guessing the
-- auto-generated constraint name.
DO $$
DECLARE constraint_name TEXT;
BEGIN
    FOR constraint_name IN
        SELECT conname
        FROM pg_constraint
        WHERE conrelid = 'document_uploads'::regclass
          AND contype = 'c'
          AND pg_get_constraintdef(oid) LIKE '%purpose%'
    LOOP
        EXECUTE format('ALTER TABLE document_uploads DROP CONSTRAINT %I', constraint_name);
    END LOOP;
END $$;

ALTER TABLE document_uploads
    ADD CONSTRAINT document_uploads_purpose_check
    CHECK (purpose IN ('agent_licence', 'product_image'));
ALTER TABLE document_uploads
    ADD COLUMN IF NOT EXISTS product_id UUID REFERENCES products(id) ON DELETE SET NULL;

COMMIT;
