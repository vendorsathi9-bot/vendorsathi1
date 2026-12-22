-- Migration: Create branding_assets table
-- Purpose: Store references to official branding assets (logos) stored in Supabase Storage
-- Platform: Supabase PostgreSQL
-- Note: This migration is idempotent; running it multiple times is safe

-- Create the branding_assets table if it doesn't exist
CREATE TABLE IF NOT EXISTS public.branding_assets (
  id UUID DEFAULT gen_random_uuid() PRIMARY KEY,
  asset_key VARCHAR(100) NOT NULL UNIQUE,
  storage_path VARCHAR(255) NOT NULL,
  file_format VARCHAR(20) NOT NULL DEFAULT 'webp',
  file_size_bytes BIGINT,
  width INTEGER,
  height INTEGER,
  is_active BOOLEAN DEFAULT true,
  created_at TIMESTAMP WITH TIME ZONE DEFAULT timezone('utc'::text, now()),
  updated_at TIMESTAMP WITH TIME ZONE DEFAULT timezone('utc'::text, now())
);

-- Enable row-level security
ALTER TABLE public.branding_assets ENABLE ROW LEVEL SECURITY;

-- Create index for quick lookups by asset_key
CREATE INDEX IF NOT EXISTS idx_branding_assets_key ON public.branding_assets(asset_key);

-- Create index for active status queries
CREATE INDEX IF NOT EXISTS idx_branding_assets_active ON public.branding_assets(is_active) WHERE is_active = true;

-- Insert the three official logo records (idempotent: uses INSERT ... ON CONFLICT)
INSERT INTO public.branding_assets (asset_key, storage_path, file_format, is_active)
VALUES
  ('website_logo', 'branding/weblogo.webp', 'webp', true),
  ('customer_app_logo', 'branding/custlogo.webp', 'webp', true),
  ('vendor_app_logo', 'branding/vendlogo.webp', 'webp', true)
ON CONFLICT (asset_key) DO UPDATE SET
  storage_path = EXCLUDED.storage_path,
  file_format = EXCLUDED.file_format,
  is_active = EXCLUDED.is_active,
  updated_at = timezone('utc'::text, now());

-- Grant select permission to authenticated role (applications can read branding records)
GRANT SELECT ON public.branding_assets TO authenticated;

-- Grant usage on the sequence if needed (for gen_random_uuid)
-- Note: gen_random_uuid is available in PostgreSQL 13+

-- Comment: This table stores references to branding assets stored in Supabase Storage.
-- The actual image files reside in Supabase Storage under the 'product-images' bucket.
-- Applications should cache these references and not fetch on every render.
-- Safe local fallbacks should be provided if Supabase is unavailable.