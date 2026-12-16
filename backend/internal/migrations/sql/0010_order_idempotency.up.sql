-- Idempotency keys for order creation. A client retry with the same key must
-- return the original order, never create a duplicate.
CREATE TABLE IF NOT EXISTS order_idempotency (
    idempotency_key VARCHAR(160) PRIMARY KEY,
    order_id UUID NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS ix_order_idempotency_order_id ON order_idempotency(order_id);
