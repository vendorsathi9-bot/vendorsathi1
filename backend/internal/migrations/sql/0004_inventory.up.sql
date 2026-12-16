BEGIN;

-- One immutable reservation lifecycle per order item. Reserved stock is a
-- subset of products.stock_quantity; available stock is physical stock minus
-- reserved stock. The order service will call the inventory service inside its
-- own acceptance transaction in a later slice.
CREATE TABLE IF NOT EXISTS stock_reservations (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    order_item_id UUID NOT NULL UNIQUE REFERENCES order_items(id) ON DELETE RESTRICT,
    product_id UUID NOT NULL REFERENCES products(id) ON DELETE RESTRICT,
    quantity INTEGER NOT NULL CHECK (quantity > 0),
    status TEXT NOT NULL CHECK (status IN ('reserved', 'released', 'consumed')),
    reserved_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    released_at TIMESTAMPTZ,
    consumed_at TIMESTAMPTZ,
    release_reason TEXT,
    idempotency_key VARCHAR(160) NOT NULL UNIQUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT ck_stock_reservations_closed_state CHECK (
        (status = 'reserved' AND released_at IS NULL AND consumed_at IS NULL) OR
        (status = 'released' AND released_at IS NOT NULL AND consumed_at IS NULL) OR
        (status = 'consumed' AND consumed_at IS NOT NULL AND released_at IS NULL)
    ),
    CONSTRAINT ck_stock_reservations_release_reason CHECK (
        status <> 'released' OR (release_reason IS NOT NULL AND BTRIM(release_reason) <> '')
    )
);

CREATE INDEX IF NOT EXISTS ix_stock_reservations_product_status ON stock_reservations(product_id, status);
CREATE INDEX IF NOT EXISTS ix_stock_reservations_order_item ON stock_reservations(order_item_id, status);

-- Internal reconciliation only. The PRD excludes a Vendor-facing stock history
-- screen; these rows are not exposed through any Vendor API.
CREATE TABLE IF NOT EXISTS inventory_events (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    product_id UUID NOT NULL REFERENCES products(id) ON DELETE RESTRICT,
    order_id UUID,
    order_item_id UUID REFERENCES order_items(id) ON DELETE RESTRICT,
    event_type TEXT NOT NULL CHECK (event_type IN ('reservation', 'release', 'consumption', 'manual_adjustment', 'correction')),
    quantity_delta INTEGER NOT NULL,
    actor_user_id UUID REFERENCES users(id) ON DELETE SET NULL,
    idempotency_key VARCHAR(160) NOT NULL,
    metadata JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE UNIQUE INDEX IF NOT EXISTS uq_inventory_events_idempotency
    ON inventory_events(idempotency_key, event_type);
CREATE INDEX IF NOT EXISTS ix_inventory_events_product_created
    ON inventory_events(product_id, created_at DESC);

COMMIT;
