-- VendorSaathi Phase 9: Seed registry for demo dataset tracking

BEGIN;

CREATE TABLE IF NOT EXISTS seed_registry (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    dataset_key TEXT NOT NULL,
    dataset_version INTEGER NOT NULL,
    seed_batch_id TEXT NOT NULL,
    applied_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    applied_by TEXT,
    git_commit TEXT,
    status TEXT NOT NULL DEFAULT 'applied' CHECK (status IN ('applied', 'failed', 'rolled_back')),
    notes TEXT
);

CREATE INDEX IF NOT EXISTS ix_seed_registry_dataset ON seed_registry(dataset_key, dataset_version, applied_at DESC);

COMMIT;
