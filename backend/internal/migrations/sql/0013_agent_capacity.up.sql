BEGIN;
CREATE TABLE agent_capacity_settings (
 id BOOLEAN PRIMARY KEY DEFAULT TRUE CHECK (id),
 max_active_deliveries INTEGER NOT NULL CHECK (max_active_deliveries BETWEEN 1 AND 20),
 updated_by UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
 updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
COMMIT;
