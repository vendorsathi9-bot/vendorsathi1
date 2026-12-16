-- VendorSaathi Phase 4: Orders, order items, order status events
-- Adds orders table with state machine fields, order_items FK to orders, and order_status_events

BEGIN;

-- Orders table
CREATE TABLE IF NOT EXISTS orders (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    order_number VARCHAR(40) NOT NULL UNIQUE,
    customer_user_id UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    vendor_id UUID NOT NULL REFERENCES vendors(id) ON DELETE RESTRICT,
    fulfilment_type TEXT NOT NULL CHECK (fulfilment_type IN ('delivery', 'pickup')),
    order_status TEXT NOT NULL,
    payment_method TEXT NOT NULL CHECK (payment_method IN ('upi', 'cash', 'udhaar')),
    payment_status TEXT NOT NULL,
    subtotal NUMERIC(12,2) NOT NULL CHECK (subtotal >= 0),
    delivery_fee NUMERIC(12,2) NOT NULL CHECK (delivery_fee >= 0),
    pickup_fee NUMERIC(12,2) NOT NULL CHECK (pickup_fee = 0),
    commission_basis_snapshot TEXT NOT NULL,
    commission_rate_snapshot NUMERIC(7,4) NOT NULL CHECK (commission_rate_snapshot >= 0),
    commission_amount NUMERIC(12,2) NOT NULL CHECK (commission_amount >= 0),
    total NUMERIC(12,2) NOT NULL CHECK (total >= 0),
    currency CHAR(3) NOT NULL DEFAULT 'INR',
    vendor_response_expires_at TIMESTAMPTZ,
    payment_expires_at TIMESTAMPTZ,
    accepted_at TIMESTAMPTZ,
    rejected_at TIMESTAMPTZ,
    ready_at TIMESTAMPTZ,
    completed_at TIMESTAMPTZ,
    cancelled_at TIMESTAMPTZ,
    failed_at TIMESTAMPTZ,
    cancellation_reason TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS ix_orders_customer_user_id_created ON orders(customer_user_id, created_at DESC);
CREATE INDEX IF NOT EXISTS ix_orders_vendor_id_status_created ON orders(vendor_id, order_status, created_at DESC);
CREATE INDEX IF NOT EXISTS ix_orders_status_vendor_response_expires ON orders(order_status, vendor_response_expires_at);
CREATE INDEX IF NOT EXISTS ix_orders_payment_status_expires ON orders(payment_status, payment_expires_at);
CREATE INDEX IF NOT EXISTS ix_orders_order_number ON orders(order_number);

-- Add FK to order_items (created in 0003_catalogue)
ALTER TABLE order_items
    ADD CONSTRAINT fk_order_items_order_id
    FOREIGN KEY (order_id) REFERENCES orders(id) ON DELETE RESTRICT;

-- Order status events (audit trail)
CREATE TABLE IF NOT EXISTS order_status_events (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    order_id UUID NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
    from_status TEXT,
    to_status TEXT NOT NULL,
    actor_user_id UUID REFERENCES users(id) ON DELETE SET NULL,
    actor_type TEXT NOT NULL CHECK (actor_type IN ('customer', 'vendor', 'agent', 'admin', 'system')),
    reason TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS ix_order_status_events_order_created ON order_status_events(order_id, created_at);

COMMIT;