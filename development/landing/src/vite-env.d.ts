/// <reference types="vite/client" />

interface ImportMetaEnv {
  readonly VITE_CUSTOMER_APK_URL?: string;
  readonly VITE_VENDOR_APK_URL?: string;
  readonly VITE_CUSTOMER_APP_VERSION?: string;
  readonly VITE_VENDOR_APP_VERSION?: string;
  readonly VITE_CUSTOMER_APK_SIZE?: string;
  readonly VITE_VENDOR_APK_SIZE?: string;
  readonly VITE_ADMIN_DASHBOARD_URL?: string;
  readonly VITE_CONTACT_EMAIL?: string;
  readonly VITE_SITE_URL?: string;
}

interface ImportMeta {
  readonly env: ImportMetaEnv;
}
