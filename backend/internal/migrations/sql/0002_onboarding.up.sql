BEGIN;

-- Vendor business profile and application state.
-- Only one initial Vendor profile per owner; PRD does not approve multi-shop.
CREATE TABLE IF NOT EXISTS vendors (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    owner_user_id UUID NOT NULL UNIQUE REFERENCES users(id) ON DELETE CASCADE,
    business_name VARCHAR(180) NOT NULL CHECK (BTRIM(business_name) <> ''),
    owner_name VARCHAR(160) NOT NULL CHECK (BTRIM(owner_name) <> ''),
    phone VARCHAR(20) NOT NULL CHECK (BTRIM(phone) <> ''),
    email VARCHAR(320) NOT NULL CHECK (BTRIM(email) <> ''),
    business_address TEXT NOT NULL CHECK (BTRIM(business_address) <> ''),
    latitude NUMERIC(10,7),
    longitude NUMERIC(10,7),
    approval_status TEXT NOT NULL CHECK (approval_status IN ('pending_review', 'approved', 'rejected', 'suspended')),
    online_status TEXT NOT NULL DEFAULT 'offline' CHECK (online_status IN ('online', 'offline')),
    delivery_enabled BOOLEAN NOT NULL DEFAULT FALSE,
    pickup_enabled BOOLEAN NOT NULL DEFAULT FALSE,
    approved_by UUID REFERENCES users(id) ON DELETE SET NULL,
    approved_at TIMESTAMPTZ,
    rejected_at TIMESTAMPTZ,
    rejection_reason TEXT,
    suspended_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT ck_vendors_coordinates CHECK ((latitude IS NULL AND longitude IS NULL) OR (latitude IS NOT NULL AND longitude IS NOT NULL)),
    CONSTRAINT ck_vendors_latitude CHECK (latitude IS NULL OR (latitude >= -90 AND latitude <= 90)),
    CONSTRAINT ck_vendors_longitude CHECK (longitude IS NULL OR (longitude >= -180 AND longitude <= 180))
);

CREATE INDEX IF NOT EXISTS ix_vendors_approval_status ON vendors(approval_status, created_at DESC, id DESC);

-- Append-only decision history; supplements audit_logs, never replaces it.
CREATE TABLE IF NOT EXISTS vendor_application_events (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    vendor_id UUID NOT NULL REFERENCES vendors(id) ON DELETE CASCADE,
    from_status TEXT,
    to_status TEXT NOT NULL,
    actor_user_id UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    reason TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS ix_vendor_application_events_vendor ON vendor_application_events(vendor_id, created_at DESC);

-- Delivery Agent profile and application state.
CREATE TABLE IF NOT EXISTS delivery_agents (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL UNIQUE REFERENCES users(id) ON DELETE CASCADE,
    phone VARCHAR(20) NOT NULL CHECK (BTRIM(phone) <> ''),
    address TEXT NOT NULL CHECK (BTRIM(address) <> ''),
    licence_number VARCHAR(100) NOT NULL CHECK (BTRIM(licence_number) <> ''),
    licence_document_key TEXT NOT NULL CHECK (BTRIM(licence_document_key) <> ''),
    approval_status TEXT NOT NULL CHECK (approval_status IN ('pending_review', 'approved', 'rejected', 'suspended')),
    availability_status TEXT NOT NULL DEFAULT 'unavailable' CHECK (availability_status IN ('unavailable', 'available')),
    active_delivery_count INTEGER NOT NULL DEFAULT 0 CHECK (active_delivery_count >= 0),
    latest_latitude NUMERIC(10,7),
    latest_longitude NUMERIC(10,7),
    latest_location_at TIMESTAMPTZ,
    approved_by UUID REFERENCES users(id) ON DELETE SET NULL,
    approved_at TIMESTAMPTZ,
    rejected_at TIMESTAMPTZ,
    rejection_reason TEXT,
    suspended_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT ck_agents_coordinates CHECK ((latest_latitude IS NULL AND latest_longitude IS NULL) OR (latest_latitude IS NOT NULL AND latest_longitude IS NOT NULL))
);

CREATE INDEX IF NOT EXISTS ix_delivery_agents_approval_status ON delivery_agents(approval_status, created_at DESC, id DESC);

CREATE TABLE IF NOT EXISTS agent_application_events (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    agent_id UUID NOT NULL REFERENCES delivery_agents(id) ON DELETE CASCADE,
    from_status TEXT,
    to_status TEXT NOT NULL,
    actor_user_id UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    reason TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS ix_agent_application_events_agent ON agent_application_events(agent_id, created_at DESC);

-- Server-issued document keys. The backend never accepts an arbitrary client
-- URL as proof of upload; a key is only valid while it is unconsumed and owned
-- by the caller. The object itself lives in a private Supabase bucket.
CREATE TABLE IF NOT EXISTS document_uploads (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    owner_user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    purpose TEXT NOT NULL CHECK (purpose IN ('agent_licence')),
    object_key TEXT NOT NULL UNIQUE,
    content_type TEXT NOT NULL,
    byte_size INTEGER NOT NULL CHECK (byte_size > 0),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    consumed_at TIMESTAMPTZ,
    delivery_agent_id UUID REFERENCES delivery_agents(id) ON DELETE SET NULL
);

CREATE INDEX IF NOT EXISTS ix_document_uploads_owner_purpose ON document_uploads(owner_user_id, purpose, consumed_at);

COMMIT;
