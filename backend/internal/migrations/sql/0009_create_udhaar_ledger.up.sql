-- VendorSaathi Phase 4: Udhaar credit ledger
-- vendor_customer_credit and credit_transactions

BEGIN;

-- Credit relationship between Vendor and Customer
CREATE TABLE IF NOT EXISTS vendor_customer_credit (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    vendor_id UUID NOT NULL REFERENCES vendors(id) ON DELETE RESTRICT,
    customer_user_id UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    credit_limit NUMERIC(12,2) NOT NULL CHECK (credit_limit >= 0),
    outstanding_balance NUMERIC(12,2) NOT NULL DEFAULT 0 CHECK (outstanding_balance >= 0),
    approved BOOLEAN NOT NULL DEFAULT false,
    approved_by UUID REFERENCES users(id) ON DELETE SET NULL,
    approved_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT uq_vendor_customer_credit UNIQUE (vendor_id, customer_user_id)
);

CREATE INDEX IF NOT EXISTS ix_vendor_customer_credit_vendor ON vendor_customer_credit(vendor_id);
CREATE INDEX IF NOT EXISTS ix_vendor_customer_credit_customer ON vendor_customer_credit(customer_user_id);

-- Append-only credit ledger
CREATE TABLE IF NOT EXISTS credit_transactions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    credit_account_id UUID NOT NULL REFERENCES vendor_customer_credit(id) ON DELETE RESTRICT,
    order_id UUID REFERENCES orders(id) ON DELETE SET NULL,
    transaction_type TEXT NOT NULL CHECK (transaction_type IN ('credit', 'repayment', 'reversal')),
    amount NUMERIC(12,2) NOT NULL CHECK (amount > 0),
    balance_after NUMERIC(12,2) NOT NULL CHECK (balance_after >= 0),
    actor_user_id UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    reference_type VARCHAR(60), -- 'order', 'repayment', 'manual'
    reference_id UUID,
    idempotency_key VARCHAR(160) NOT NULL,
    note TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT uq_credit_transactions_idempotency UNIQUE (credit_account_id, idempotency_key)
);

CREATE INDEX IF NOT EXISTS ix_credit_transactions_account_created ON credit_transactions(credit_account_id, created_at);
CREATE INDEX IF NOT EXISTS ix_credit_transactions_order ON credit_transactions(order_id);

COMMIT;