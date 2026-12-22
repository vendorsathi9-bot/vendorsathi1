#!/usr/bin/env node
/**
 * Generate Android launcher icons from official VendorSaathi logos
 * 
 * Run this script with: node scripts/generate_android_launcher_icons.js
 * Requires: sharp package (npm install sharp)
 * 
 * Generates icons for both Flutter apps:
 * - Customer App: from product_images/custlogo.webp
 * - Vendor Agent App: from product_images/vendlogo.webp
 * 
 * Generates all required mipmap densities:
 * - mdpi: 48x48
 * - hdpi: 72x72
 * - xhdpi: 96x96
 * - xxhdpi: 144x144
 * - xxxhdpi: 192x192
 * 
 * Also generates adaptive icon components (foreground/background) for Android 8.0+
 */

const sharp = require('sharp');
const fs = require('fs');
const path = require('path');

const ICON_SIZES = {
  'mipmap-mdpi': 48,
  'mipmap-hdpi': 72,
  'mipmap-xhdpi': 96,
  'mipmap-xxhdpi': 144,
  'mipmap-xxxhdpi': 192
};

// Adaptive icon sizes (Android 8.0+)
const ADAPTIVE_FOREGROUND_SIZE = 432; // 108dp * 4 (for xxxhdpi)
const ADAPTIVE_BACKGROUND_SIZE = 432;
const ADAPTIVE_ICON_SIZE = 512; // Full icon size with safe zone

const apps = [
  {
    name: 'Customer App',
    sourceLogo: 'product_images/custlogo.webp',
    androidResPath: 'mobile/customer_app/android/app/src/main/res'
  },
  {
    name: 'Vendor + Delivery Agent App',
    sourceLogo: 'product_images/vendlogo.webp',
    androidResPath: 'mobile/vendor_agent_app/android/app/src/main/res'
  }
];

async function generateIconsForApp(app) {
  console.log(`\n🔧 Generating launcher icons for ${app.name}...`);
  console.log(`   Source: ${app.sourceLogo}`);
  console.log(`   Target: ${app.androidResPath}`);

  if (!fs.existsSync(app.sourceLogo)) {
    console.error(`❌ Source logo not found: ${app.sourceLogo}`);
    return false;
  }

  const targetResPath = path.resolve(app.androidResPath);
  if (!fs.existsSync(targetResPath)) {
    console.error(`❌ Target res directory not found: ${targetResPath}`);
    return false;
  }

  // Read and validate source image
  const sourceImage = sharp(app.sourceLogo);
  const metadata = await sourceImage.metadata();
  console.log(`   Source image: ${metadata.width}x${metadata.height}, format: ${metadata.format}`);

  if (metadata.width !== 512 || metadata.height !== 512) {
    console.warn(`⚠️  Source image is not 512x512, will be resized`);
  }

  // Generate standard mipmap icons
  for (const [dpiFolder, size] of Object.entries(ICON_SIZES)) {
    const dpiPath = path.join(targetResPath, dpiFolder);
    
    // Ensure directory exists
    if (!fs.existsSync(dpiPath)) {
      fs.mkdirSync(dpiPath, { recursive: true });
    }

    const outputPath = path.join(dpiPath, 'ic_launcher.png');
    
    await sourceImage
      .clone()
      .resize(size, size, {
        fit: 'contain',
        background: { r: 0, g: 0, b: 0, alpha: 0 } // Transparent background
      })
      .png()
      .toFile(outputPath);

    console.log(`   ✅ ${dpiFolder}/ic_launcher.png (${size}x${size})`);
  }

  // Generate adaptive icon components (for Android 8.0+)
  // These go in mipmap-anydpi-v26/
  const adaptivePath = path.join(targetResPath, 'mipmap-anydpi-v26');
  if (!fs.existsSync(adaptivePath)) {
    fs.mkdirSync(adaptivePath, { recursive: true });
  }

  // Foreground: logo centered with safe zone (66.5% of 432 = ~287px visible area)
  const foregroundPath = path.join(adaptivePath, 'ic_launcher_foreground.png');
  await sourceImage
    .clone()
    .resize(ADAPTIVE_FOREGROUND_SIZE * 0.66, ADAPTIVE_FOREGROUND_SIZE * 0.66, {
      fit: 'inside',
      background: { r: 0, g: 0, b: 0, alpha: 0 }
    })
    .extend({
      top: Math.floor((ADAPTIVE_FOREGROUND_SIZE - ADAPTIVE_FOREGROUND_SIZE * 0.66) / 2),
      bottom: Math.ceil((ADAPTIVE_FOREGROUND_SIZE - ADAPTIVE_FOREGROUND_SIZE * 0.66) / 2),
      left: Math.floor((ADAPTIVE_FOREGROUND_SIZE - ADAPTIVE_FOREGROUND_SIZE * 0.66) / 2),
      right: Math.ceil((ADAPTIVE_FOREGROUND_SIZE - ADAPTIVE_FOREGROUND_SIZE * 0.66) / 2),
      background: { r: 0, g: 0, b: 0, alpha: 0 }
    })
    .png()
    .toFile(foregroundPath);

  console.log(`   ✅ mipmap-anydpi-v26/ic_launcher_foreground.png (${ADAPTIVE_FOREGROUND_SIZE}x${ADAPTIVE_FOREGROUND_SIZE})`);

  // Background: solid brand color (we'll use a neutral white/transparent for now)
  // In production, this should be the brand's primary color
  const backgroundPath = path.join(adaptivePath, 'ic_launcher_background.png');
  await sharp({
    create: {
      width: ADAPTIVE_BACKGROUND_SIZE,
      height: ADAPTIVE_BACKGROUND_SIZE,
      channels: 4,
      background: { r: 255, g: 255, b: 255, alpha: 1 } // White background
    }
  })
  .png()
  .toFile(backgroundPath);

  console.log(`   ✅ mipmap-anydpi-v26/ic_launcher_background.png (${ADAPTIVE_BACKGROUND_SIZE}x${ADAPTIVE_BACKGROUND_SIZE})`);

  // Create adaptive icon XML
  const adaptiveXml = `<?xml version="1.0" encoding="utf-8"?>
<adaptive-icon xmlns:android="http://schemas.android.com/apk/res/android">
    <background android:drawable="@mipmap/ic_launcher_background" />
    <foreground android:drawable="@mipmap/ic_launcher_foreground" />
</adaptive-icon>`;

  const xmlPath = path.join(adaptivePath, 'ic_launcher.xml');
  fs.writeFileSync(xmlPath, adaptiveXml);
  console.log(`   ✅ mipmap-anydpi-v26/ic_launcher.xml (adaptive icon config)`);

  // Also create round icon variant (same as regular for now)
  for (const [dpiFolder, size] of Object.entries(ICON_SIZES)) {
    const dpiPath = path.join(targetResPath, dpiFolder);
    const outputPath = path.join(dpiPath, 'ic_launcher_round.png');
    
    await sourceImage
      .clone()
      .resize(size, size, {
        fit: 'contain',
        background: { r: 0, g: 0, b: 0, alpha: 0 }
      })
      .png()
      .toFile(outputPath);
  }

  console.log(`   ✅ Round icons generated for all densities`);

  // Verify generated files
  console.log(`\n📋 Verification for ${app.name}:`);
  for (const dpiFolder of Object.keys(ICON_SIZES)) {
    const regularPath = path.join(targetResPath, dpiFolder, 'ic_launcher.png');
    const roundPath = path.join(targetResPath, dpiFolder, 'ic_launcher_round.png');
    
    if (fs.existsSync(regularPath) && fs.existsSync(roundPath)) {
      const stats = fs.statSync(regularPath);
      console.log(`   ✓ ${dpiFolder}/ic_launcher.png (${stats.size} bytes)`);
    } else {
      console.log(`   ❌ Missing files in ${dpiFolder}`);
    }
  }

  return true;
}

async function main() {
  console.log('🚀 Generating Android launcher icons for VendorSaathi apps');
  console.log('============================================================');

  let allSuccess = true;
  for (const app of apps) {
    const success = await generateIconsForApp(app);
    if (!success) allSuccess = false;
  }

  if (allSuccess) {
    console.log('\n🎉 All launcher icons generated successfully!');
    console.log('\nNext steps:');
    console.log('  1. Run "flutter pub get" in both app directories');
    console.log('  2. Run "flutter build apk --debug" to verify');
    console.log('  3. Check generated APK resources with "aapt2 dump badging"');
  } else {
    console.error('\n💥 Some icon generation failed');
    process.exit(1);
  }
}

main().catch(err => {
  console.error('💥 Fatal error:', err);
  process.exit(1);
});