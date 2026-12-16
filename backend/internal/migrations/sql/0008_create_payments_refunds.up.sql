-- VendorSaathi Phase 4: Payments, payment webhook events, refunds

BEGIN;

-- Payments table
CREATE TABLE IF NOT EXISTS payments (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    order_id UUID NOT NULL REFERENCES orders(id) ON DELETE RESTRICT,
    method TEXT NOT NULL CHECK (method IN ('upi', 'cash', 'udhaar')),
    provider TEXT, -- 'razorpay' for UPI; null for cash/udhaar
    provider_order_reference VARCHAR(160),
    provider_payment_reference VARCHAR(160),
    provider_signature_verified BOOLEAN NOT NULL DEFAULT false,
    amount NUMERIC(12,2) NOT NULL CHECK (amount >= 0),
    currency CHAR(3) NOT NULL DEFAULT 'INR',
    status TEXT NOT NULL CHECK (status IN ('created', 'pending', 'paid', 'failed', 'expired', 'refunded', 'partially_refunded')),
    verified_at TIMESTAMPTZ,
    expires_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS ix_payments_order_created ON payments(order_id, created_at DESC);
CREATE UNIQUE INDEX IF NOT EXISTS uq_payments_provider_refs ON payments(provider_order_reference, provider_payment_reference) WHERE provider_order_reference IS NOT NULL AND provider_payment_reference IS NOT NULL;

-- Payment webhook events (idempotent processing)
CREATE TABLE IF NOT EXISTS payment_webhook_events (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    provider TEXT NOT NULL DEFAULT 'razorpay',
    provider_event_id VARCHAR(180) NOT NULL UNIQUE,
    event_type VARCHAR(120) NOT NULL,
    signature_valid BOOLEAN NOT NULL,
    processing_status TEXT NOT NULL CHECK (processing_status IN ('received', 'processed', 'ignored', 'failed')),
    payment_id UUID REFERENCES payments(id) ON DELETE SET NULL,
    received_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    processed_at TIMESTAMPTZ,
    failure_code VARCHAR(100),
    payload_redacted JSONB
);

CREATE INDEX IF NOT EXISTS ix_payment_webhook_events_payment ON payment_webhook_events(payment_id);

-- Refunds table
CREATE TABLE IF NOT EXISTS refunds (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    payment_id UUID NOT NULL REFERENCES payments(id) ON DELETE RESTRICT,
    order_id UUID NOT NULL REFERENCES orders(id) ON DELETE RESTRICT,
    amount NUMERIC(12,2) NOT NULL CHECK (amount > 0),
    status TEXT NOT NULL CHECK (status IN ('requested', 'processing', 'completed', 'failed', 'cancelled')),
    reason TEXT,
    provider_refund_reference VARCHAR(160),
    admin_actor_user_id UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    completed_at TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS ix_refunds_payment ON refunds(payment_id);
CREATE INDEX IF NOT EXISTS ix_refunds_order ON refunds(order_id);

COMMIT;