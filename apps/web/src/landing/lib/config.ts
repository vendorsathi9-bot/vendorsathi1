function readHttpUrl(value: string | undefined): string {
  const raw = (value ?? '').trim();
  if (!raw) return '';

  try {
    const url = new URL(raw);
    return (url.protocol === 'https:' || (import.meta.env.DEV && url.protocol === 'http:')) &&
      !url.username && !url.password
      ? url.toString()
      : '';
  } catch {
    return '';
  }
}

function readEmail(value: string | undefined): string {
  const raw = (value ?? '').trim();
  return /^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(raw) ? raw : '';
}

function readText(value: string | undefined, fallback: string): string {
  const raw = (value ?? '').trim();
  return raw || fallback;
}

const siteOrigin = readHttpUrl(import.meta.env.VITE_SITE_URL).replace(/\/$/, '');

// Customer App (mobile) — verified from mobile/build/app/outputs/flutter-apk/app-release.apk
// (package com.example.vendorsaathi_mobile, versionName 1.0.1, versionCode 2).
const customerAppVersion = '1.0.1';
const customerApkSize = '163.7 MB';

// Vendor App (vendor_mobile) — verified from vendor_mobile/build/app/outputs/flutter-apk/app-release.apk
// (package com.vendorsaathi.vendor, versionName 1.0.0, versionCode 1).
const vendorAppVersion = '1.0.0';
const vendorApkSize = '162.3 MB';

export const siteConfig = {
  /**
   * Customer App Android APK download URL. Served from landing/public/downloads/.
   */
  customerAppDownloadUrl: readHttpUrl(import.meta.env.VITE_CUSTOMER_APK_URL),
  /** Vendor App Android APK download URL. Served from landing/public/downloads/. */
  vendorAppDownloadUrl: readHttpUrl(import.meta.env.VITE_VENDOR_APK_URL),
  /** Public admin dashboard URL. Defaults to the deployed Vercel dashboard. */
  adminDashboardUrl: readHttpUrl(import.meta.env.VITE_ADMIN_DASHBOARD_URL),
  /** Customer application version shown next to the Android download. */
  customerAppVersion: readText(import.meta.env.VITE_CUSTOMER_APP_VERSION, customerAppVersion),
  /** Customer APK size shown next to the Android download. */
  customerApkSize: readText(import.meta.env.VITE_CUSTOMER_APK_SIZE, customerApkSize),
  /** Vendor application version shown next to the Android download. */
  vendorAppVersion: readText(import.meta.env.VITE_VENDOR_APP_VERSION, vendorAppVersion),
  /** Vendor APK size shown next to the Android download. */
  vendorApkSize: readText(import.meta.env.VITE_VENDOR_APK_SIZE, vendorApkSize),
  /** Optional public contact address. */
  contactEmail: readEmail(import.meta.env.VITE_CONTACT_EMAIL),
  /** Optional canonical origin, used only to build absolute social URLs. */
  siteOrigin,
};

export const hasCustomerAppDownload = siteConfig.customerAppDownloadUrl.length > 0;
export const hasVendorAppDownload = siteConfig.vendorAppDownloadUrl.length > 0;
export const hasAdminDashboard = siteConfig.adminDashboardUrl.length > 0;
export const hasContactEmail = siteConfig.contactEmail.length > 0;

export function contactHref(subject: string): string {
  return `mailto:${siteConfig.contactEmail}?subject=${encodeURIComponent(subject)}`;
}
