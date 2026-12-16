BEGIN;

-- Metadata for owner-supplied, approved assets published by the asset sync
-- pipeline. Only the server writes these rows using manifest-validated
-- object keys; no HTTP route accepts an arbitrary key here.
CREATE TABLE IF NOT EXISTS storage_assets (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    asset_class TEXT NOT NULL CHECK (asset_class IN ('hero', 'category', 'product', 'vendor', 'illustration')),
    source_filename TEXT NOT NULL CHECK (BTRIM(source_filename) <> ''),
    object_key TEXT NOT NULL UNIQUE,
    bucket TEXT NOT NULL CHECK (BTRIM(bucket) <> ''),
    storage_class TEXT NOT NULL CHECK (storage_class = 'public'),
    content_type TEXT NOT NULL CHECK (content_type = 'image/webp'),
    byte_size INTEGER NOT NULL CHECK (byte_size > 0),
    width INTEGER NOT NULL CHECK (width > 0),
    height INTEGER NOT NULL CHECK (height > 0),
    sha256 TEXT NOT NULL CHECK (sha256 ~ '^[0-9a-f]{64}$'),
    purpose TEXT NOT NULL CHECK (BTRIM(purpose) <> ''),
    mapping TEXT,
    uploaded_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS ix_storage_assets_class ON storage_assets(asset_class);

COMMIT;
