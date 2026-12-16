-- VendorSaathi Phase 3: Customer addresses and service pincodes
-- Adds customer_addresses table (one per customer) and service_pincodes table (admin-managed)

BEGIN;

CREATE TABLE IF NOT EXISTS customer_addresses (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    customer_user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    house_building VARCHAR(200) NOT NULL,
    street VARCHAR(200) NOT NULL,
    locality VARCHAR(160) NOT NULL,
    city VARCHAR(120) NOT NULL,
    state VARCHAR(120) NOT NULL,
    pincode VARCHAR(10) NOT NULL,
    latitude NUMERIC(10,7),
    longitude NUMERIC(10,7),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT uq_customer_addresses_customer_user_id UNIQUE (customer_user_id)
);

CREATE INDEX IF NOT EXISTS ix_customer_addresses_pincode ON customer_addresses(pincode);

CREATE TABLE IF NOT EXISTS service_pincodes (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    pincode VARCHAR(10) NOT NULL UNIQUE,
    active BOOLEAN NOT NULL DEFAULT true,
    created_by UUID NOT NULL REFERENCES users(id) ON DELETE SET NULL,
    updated_by UUID REFERENCES users(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS ix_service_pincodes_active_pincode ON service_pincodes(active, pincode);

COMMIT;