BEGIN;
ALTER TABLE refunds ADD COLUMN admin_idempotency_key VARCHAR(160);
CREATE UNIQUE INDEX uq_refunds_admin_idempotency_key ON refunds(admin_idempotency_key) WHERE admin_idempotency_key IS NOT NULL;
COMMIT;
