-- VendorSaathi Phase 5: Customer reviews for completed orders.
-- A review is one row per eligible order. A vendor-level review has a NULL
-- product_id; product-level reviews reference an order item's product.

BEGIN;

CREATE TABLE IF NOT EXISTS reviews (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    customer_user_id UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    vendor_id UUID NOT NULL REFERENCES vendors(id) ON DELETE RESTRICT,
    product_id UUID REFERENCES products(id) ON DELETE SET NULL,
    order_id UUID NOT NULL REFERENCES orders(id) ON DELETE RESTRICT,
    rating SMALLINT NOT NULL CHECK (rating BETWEEN 1 AND 5),
    review_text TEXT,
    status TEXT NOT NULL DEFAULT 'published' CHECK (status IN ('published', 'removed')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    moderated_by UUID REFERENCES users(id) ON DELETE SET NULL,
    moderated_at TIMESTAMPTZ,
    moderation_reason TEXT
);

-- Exactly one vendor-level review per order and one product review per
-- product in that order. Partial indexes are required because NULL values are
-- distinct in a regular unique index.
CREATE UNIQUE INDEX IF NOT EXISTS ux_reviews_order_vendor
    ON reviews(order_id)
    WHERE product_id IS NULL;
CREATE UNIQUE INDEX IF NOT EXISTS ux_reviews_order_product
    ON reviews(order_id, product_id)
    WHERE product_id IS NOT NULL;

CREATE INDEX IF NOT EXISTS ix_reviews_vendor_created
    ON reviews(vendor_id, created_at DESC);
CREATE INDEX IF NOT EXISTS ix_reviews_customer_created
    ON reviews(customer_user_id, created_at DESC);
CREATE INDEX IF NOT EXISTS ix_reviews_status_created
    ON reviews(status, created_at DESC);
CREATE INDEX IF NOT EXISTS ix_reviews_product
    ON reviews(product_id) WHERE product_id IS NOT NULL;

COMMIT;
