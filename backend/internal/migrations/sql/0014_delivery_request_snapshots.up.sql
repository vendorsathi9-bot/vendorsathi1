BEGIN;
ALTER TABLE orders ADD COLUMN delivery_distance_metres BIGINT CHECK (delivery_distance_metres >= 0);
ALTER TABLE orders ADD COLUMN delivery_address_snapshot JSONB;
CREATE TABLE delivery_requests (
 id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
 order_id UUID NOT NULL UNIQUE REFERENCES orders(id) ON DELETE RESTRICT,
 vendor_id UUID NOT NULL REFERENCES vendors(id) ON DELETE RESTRICT,
 customer_user_id UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
 distance_metres BIGINT NOT NULL CHECK (distance_metres >= 0),
 destination_snapshot JSONB NOT NULL,
 status TEXT NOT NULL DEFAULT 'open' CHECK (status IN ('open','assigned','expired','escalated')),
 accept_expires_at TIMESTAMPTZ NOT NULL,
 assigned_agent_id UUID REFERENCES delivery_agents(id) ON DELETE RESTRICT,
 assigned_at TIMESTAMPTZ,
 created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
 updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX ix_delivery_requests_open_deadline ON delivery_requests(status,accept_expires_at);
CREATE INDEX ix_delivery_requests_agent ON delivery_requests(assigned_agent_id,status);
CREATE TABLE agent_request_declines (
 request_id UUID NOT NULL REFERENCES delivery_requests(id) ON DELETE CASCADE,
 agent_id UUID NOT NULL REFERENCES delivery_agents(id) ON DELETE CASCADE,
 created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
 PRIMARY KEY(request_id,agent_id)
);
COMMIT;
