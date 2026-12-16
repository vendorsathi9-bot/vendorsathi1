BEGIN;
CREATE TABLE agent_earning_rates (
 id BOOLEAN PRIMARY KEY DEFAULT TRUE CHECK(id),
 minimum_pay_paise BIGINT NOT NULL CHECK(minimum_pay_paise >= 0),
 per_km_rate_paise BIGINT NOT NULL CHECK(per_km_rate_paise >= 0),
 updated_by UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
 updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
ALTER TABLE delivery_requests ADD COLUMN minimum_pay_snapshot_paise BIGINT CHECK(minimum_pay_snapshot_paise >= 0);
ALTER TABLE delivery_requests ADD COLUMN per_km_rate_snapshot_paise BIGINT CHECK(per_km_rate_snapshot_paise >= 0);
ALTER TABLE delivery_requests ADD COLUMN estimated_earning_paise BIGINT CHECK(estimated_earning_paise >= 0);
COMMIT;
