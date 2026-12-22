# VendorSaathi unified frontend

One React/Vite application serves the approved landing page at `/` and the protected admin dashboard at `/admin/*`.

Run `npm ci`, then `npm run dev` to start localhost:5173. Run `npm run build` for the production build. The local `/api` proxy targets `http://127.0.0.1:8080` unless `API_PROXY_TARGET` is set.

For Vercel, use Root Directory `apps/web`, build command `npm run build`, and output directory `dist`. Configure `VITE_API_BASE_URL` as the public HTTPS backend origin plus `/api/v1`; configure `VITE_SITE_URL` as the site HTTPS origin. Optional public variables: `VITE_ADMIN_DASHBOARD_URL`, `VITE_ANDROID_APK_URL`, `VITE_APP_DOWNLOAD_URL`, `VITE_APP_VERSION`, `VITE_APK_SIZE`, `VITE_CONTACT_EMAIL`. Never put service-role or database secrets in Vite variables.

Active source: `src/landing` and `src/admin`. The originals at `development/landing` and `admin_web` remain for reference. See `audit_reports/unified_frontend_integration_report.md` for verification status.
