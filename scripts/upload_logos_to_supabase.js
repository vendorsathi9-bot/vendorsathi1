#!/usr/bin/env node
/**
 * Upload official VendorSaathi logos to Supabase Storage
 * 
 * Run this script with: node scripts/upload_logos_to_supabase.js
 * Requires: SUPABASE_SERVICE_ROLE_KEY and SUPABASE_URL environment variables
 * 
 * Uses the product-images bucket for branding assets
 */

const { createClient } = require('@supabase/supabase-js');
const fs = require('fs');
const path = require('path');
const mime = require('mime-types');

// Load environment
require('dotenv').config({ path: '.env' });

const SUPABASE_URL = process.env.SUPABASE_URL;
const SUPABASE_SERVICE_ROLE_KEY = process.env.SUPABASE_SERVICE_ROLE_KEY;
const STORAGE_BUCKET = process.env.SUPABASE_STORAGE_PRODUCT_BUCKET || 'product-images';

if (!SUPABASE_URL || !SUPABASE_SERVICE_ROLE_KEY) {
  console.error('❌ Missing SUPABASE_URL or SUPABASE_SERVICE_ROLE_KEY in environment');
  process.exit(1);
}

const supabase = createClient(SUPABASE_URL, SUPABASE_SERVICE_ROLE_KEY, {
  auth: { persistSession: false }
});

const logos = [
  { key: 'website_logo', localPath: 'product_images/weblogo.webp', storagePath: 'branding/weblogo.webp' },
  { key: 'customer_app_logo', localPath: 'product_images/custlogo.webp', storagePath: 'branding/custlogo.webp' },
  { key: 'vendor_app_logo', localPath: 'product_images/vendlogo.webp', storagePath: 'branding/vendlogo.webp' }
];

async function uploadLogo(logo) {
  try {
    const fullPath = path.resolve(logo.localPath);
    if (!fs.existsSync(fullPath)) {
      console.error(`❌ File not found: ${fullPath}`);
      return false;
    }

    const fileBuffer = fs.readFileSync(fullPath);
    const contentType = mime.lookup(fullPath) || 'image/webp';

    console.log(`📤 Uploading ${logo.key} to ${STORAGE_BUCKET}/${logo.storagePath}...`);

    const { data, error } = await supabase.storage
      .from(STORAGE_BUCKET)
      .upload(logo.storagePath, fileBuffer, {
        contentType,
        upsert: true // Idempotent: replace if exists
      });

    if (error) {
      console.error(`❌ Upload failed for ${logo.key}:`, error.message);
      return false;
    }

    // Verify upload by getting public URL
    const { data: publicUrlData } = supabase.storage
      .from(STORAGE_BUCKET)
      .getPublicUrl(logo.storagePath);

    console.log(`✅ ${logo.key} uploaded successfully`);
    console.log(`   Public URL: ${publicUrlData.publicUrl}`);
    
    // Verify the file exists and is accessible
    const { data: fileData, error: downloadError } = await supabase.storage
      .from(STORAGE_BUCKET)
      .download(logo.storagePath);

    if (downloadError) {
      console.error(`❌ Verification download failed for ${logo.key}:`, downloadError.message);
      return false;
    }

    console.log(`   Verified: ${fileData.size} bytes downloaded`);
    return true;

  } catch (err) {
    console.error(`❌ Unexpected error for ${logo.key}:`, err.message);
    return false;
  }
}

async function main() {
  console.log('🚀 Starting VendorSaathi logo upload to Supabase Storage');
  console.log(`   Bucket: ${STORAGE_BUCKET}`);
  console.log(`   Project: ${SUPABASE_URL}`);
  console.log('');

  let allSuccess = true;
  for (const logo of logos) {
    const success = await uploadLogo(logo);
    if (!success) allSuccess = false;
    console.log('');
  }

  if (allSuccess) {
    console.log('🎉 All three logos uploaded and verified successfully!');
    console.log('');
    console.log('Storage paths:');
    logos.forEach(l => console.log(`  - ${l.storagePath}`));
  } else {
    console.error('💥 Some uploads failed');
    process.exit(1);
  }
}

main().catch(console.error);