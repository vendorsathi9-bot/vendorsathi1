BEGIN;
CREATE TABLE udhaar_online_repayments (
 id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
 credit_account_id UUID NOT NULL REFERENCES vendor_customer_credit(id) ON DELETE RESTRICT,
 customer_user_id UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
 amount NUMERIC(12,2) NOT NULL CHECK(amount > 0),
 provider_order_id VARCHAR(160) NOT NULL UNIQUE,
 provider_payment_id VARCHAR(160) UNIQUE,
 status TEXT NOT NULL DEFAULT 'created' CHECK(status IN ('created','paid','needs_reconciliation')),
 created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
 verified_at TIMESTAMPTZ,
 credit_transaction_id UUID UNIQUE REFERENCES credit_transactions(id) ON DELETE RESTRICT
);
CREATE INDEX ix_udhaar_online_repayments_customer ON udhaar_online_repayments(customer_user_id,created_at DESC);
COMMIT;
