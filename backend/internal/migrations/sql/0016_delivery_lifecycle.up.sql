BEGIN;
ALTER TABLE delivery_requests DROP CONSTRAINT IF EXISTS delivery_requests_status_check;
ALTER TABLE delivery_requests ADD CONSTRAINT delivery_requests_status_check CHECK (status IN ('open','assigned','picked_up','delivered','failed','expired','escalated'));
ALTER TABLE delivery_requests ADD COLUMN picked_up_at TIMESTAMPTZ;
ALTER TABLE delivery_requests ADD COLUMN delivered_at TIMESTAMPTZ;
ALTER TABLE delivery_requests ADD COLUMN failed_at TIMESTAMPTZ;
ALTER TABLE delivery_requests ADD COLUMN failure_reason TEXT;
ALTER TABLE delivery_agents ADD COLUMN latest_location_recorded_at TIMESTAMPTZ;
CREATE TABLE delivery_events (
 id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
 request_id UUID NOT NULL REFERENCES delivery_requests(id),
 actor_user_id UUID NOT NULL REFERENCES users(id),
 event_type TEXT NOT NULL CHECK (event_type IN ('cancelled','picked_up','delivered','failed')),
 reason TEXT,
 created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE TABLE delivery_assignments (
 id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
 request_id UUID NOT NULL REFERENCES delivery_requests(id),
 agent_id UUID NOT NULL REFERENCES delivery_agents(id),
 accepted_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
 cancelled_at TIMESTAMPTZ
);
CREATE INDEX ix_delivery_assignments_agent ON delivery_assignments(agent_id,accepted_at DESC);
CREATE TABLE agent_earnings (
 request_id UUID PRIMARY KEY REFERENCES delivery_requests(id),
 agent_id UUID NOT NULL REFERENCES delivery_agents(id),
 amount_paise BIGINT NOT NULL CHECK (amount_paise >= 0),
 earned_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
 payout_batch_id UUID
);
CREATE INDEX ix_agent_earnings_unpaid ON agent_earnings(agent_id,earned_at) WHERE payout_batch_id IS NULL;
CREATE TABLE cash_handovers (
 id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
 request_id UUID NOT NULL UNIQUE REFERENCES delivery_requests(id),
 agent_id UUID NOT NULL REFERENCES delivery_agents(id),
 vendor_id UUID NOT NULL REFERENCES vendors(id),
 amount NUMERIC(12,2) NOT NULL CHECK (amount > 0),
 status TEXT NOT NULL DEFAULT 'recorded' CHECK (status IN ('recorded','confirmed')),
 recorded_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
 confirmed_at TIMESTAMPTZ,
 confirmed_by UUID REFERENCES users(id)
);
CREATE TABLE payout_batches (
 id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
 week_start DATE NOT NULL UNIQUE,
 week_end DATE NOT NULL,
 status TEXT NOT NULL DEFAULT 'draft' CHECK (status IN ('draft','reviewed','approved','recorded','cancelled')),
 total_paise BIGINT NOT NULL DEFAULT 0 CHECK (total_paise >= 0),
 created_by UUID NOT NULL REFERENCES users(id),
 reviewed_by UUID REFERENCES users(id),
 approved_by UUID REFERENCES users(id),
 recorded_by UUID REFERENCES users(id),
 payment_reference TEXT,
 created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
 updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
 CHECK (week_end = week_start + 6)
);
ALTER TABLE agent_earnings ADD CONSTRAINT fk_agent_earnings_batch FOREIGN KEY (payout_batch_id) REFERENCES payout_batches(id);
COMMIT;
