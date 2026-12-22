# VendorSaathi unified frontend integration

Date: 2026-12-22

## Architecture

Previously `apps/web/landing` and `apps/web/admin` contained separate React/Vite applications and configurations. The active frontend now lives entirely in `apps/web/src/landing` and `apps/web/src/admin`, with one `apps/web/package.json`, lockfile, `vite.config.ts`, `index.html`, React root, Vite development server, and production build. `development/landing` and `admin_web` remain untouched reference projects. The Go backend remains a separate service.

## Landing preservation and logo

The original landing components, sections, content, fonts, assets, animations, and visual CSS rules were moved into the unified source tree. The active logo component substitutes the official `product_images/weblogo.webp` inside the original 22px mark position; the original 40px badge, wordmark, and spacing remain. The favicon uses the WebP. The copy served at `apps/web/public/assets/branding/weblogo.webp` matched the source file by SHA-256 when checked. No Supabase Storage or database reference was changed.

Original and unified landing screenshots are available in `audit_reports/visual_comparison` at 1440×900 and 390×844. In the mobile comparison, differences were confined to the logo graphic. On desktop, the layout and text matched; differences outside the logo were confined to the animated phone illustration and attributed to capture timing. This is a visual comparison, not an exhaustive interaction test.

## Admin integration and routing

The existing admin pages, router, authentication provider, API client, and super-admin guard were preserved in `src/admin`. Routes are `/admin/login`, `/admin`, and `/admin/*`. Unauthenticated users are redirected to the login route; the existing guard blocks non-admin users. Navigation paths were updated for the shared router. The admin login page was rendered in a browser screenshot. Authorized sign-in and live admin workflows were not tested because no credentials were supplied.

The landing CSS is imported by the single entry point. Admin CSS is attached only while an admin route is mounted and removed on exit, to avoid changing the public landing page. The unified Tailwind config includes both source trees. The unused nested application entry points were removed.

## Shared infrastructure and files

The app shares React, Vite, TypeScript, font dependencies, public assets, the root build configuration, and routing. Landing and admin visual components remain separate. The old nested frontend manifests, Vite configs, entry points, public copies, and dependency installations under `apps/web` were removed after consolidation. No mobile application or backend files were changed as part of this integration.

## Vercel and environment

Set Vercel Root Directory to `apps/web`, build command to `npm run build`, and output directory to `dist`. `apps/web/vercel.json` provides SPA rewrites for admin deep links. No deployment was performed.

For production, set `VITE_API_BASE_URL` to the public HTTPS Go API base ending in `/api/v1`. Set `VITE_SITE_URL` to the public HTTPS website origin. Optional landing variables: `VITE_ADMIN_DASHBOARD_URL`, `VITE_ANDROID_APK_URL`, `VITE_APP_DOWNLOAD_URL`, `VITE_APP_VERSION`, `VITE_APK_SIZE`, and `VITE_CONTACT_EMAIL`. Keep service-role keys and database credentials out of Vite variables. Local development proxies `/api` to `http://127.0.0.1:8080` by default, configurable with `API_PROXY_TARGET`.

## Verification and remaining limits

`npm ci`, TypeScript checking, and the production Vite build passed during integration. No lint script is configured. The unified frontend served `/`, `/admin/login`, `/admin`, `/admin/orders`, and the logo asset from one Vite server. The backend `/health` returned 200, and unauthenticated `/api/v1/auth/me` through the proxy returned the expected 401. These checks do not verify authenticated admin workflows or production deployment. The frontend server was left running for local manual testing.
