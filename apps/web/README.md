# VendorSaathi — Unified Frontend Deployment

This project consolidates the Landing Page and Admin Dashboard into a single Vercel deployment.

## Directory Structure

```
apps/web/
├── landing/          # Marketing landing page
├── admin/            # Admin Dashboard
├── shared/           # Shared components
├── package.json      # Root configuration
├── package-lock.json # Dependencies lock file
└── vercel.json       # Vercel deployment configuration
```

## Available Scripts

In the `apps/web/` directory:

```bash
# Development
pnpm dev

# Build
pnpm build

# Preview
pnpm preview

# Testing
pnpm test
```

## Landing Page

- **URL**: `/` (root)
- **Framework**: React + Vite
- **Purpose**: Marketing website for VendorSaathi
- **Features**: Hero, Features, About, Contact, Download App sections

## Admin Dashboard

- **URL**: `/admin` (prefix all routes)
- **Framework**: React + React Router + Vite
- **Purpose**: Admin dashboard for VendorSaathi
- **Features**: Vendor/agent management, orders, products, settings, finance, etc.
- **Authentication**: Requires login with Super Admin role
- **API**: Proxied to Go backend at `http://127.0.0.1:8080`

## Development

```bash
# Install dependencies
pnpm install

# Start development servers
pnpm dev

# Build for production
pnpm build

# Preview production build
pnpm preview
```

## Vercel Deployment

1. Connect this repository to Vercel
2. Set the root directory to `apps/web`
3. The `vercel.json` configuration handles:
   - SPA routing for both landing and admin
   - API proxy to Go backend
   - Correct route handling for `/admin/*` paths

## Environment Variables

The following `VITE_` environment variables should be set in Vercel:

**Landing page:**
- `VITE_SITE_URL` — Canonical site origin for Open Graph
- `VITE_ADMIN_DASHBOARD_URL` — URL of the deployed admin dashboard
- `VITE_ANDROID_APK_URL` — URL for Android APK download
- `VITE_APP_DOWNLOAD_URL` — Backwards-compatible alias
- `VITE_APP_VERSION` — App version
- `VITE_APK_SIZE` — APK size metadata
- `VITE_CONTACT_EMAIL` — Contact email address

**Admin Dashboard:**
- `VITE_API_BASE_URL` — Base URL for API requests (e.g., `http://127.0.0.1:8080` or production URL)

## Deployment Notes

- The `vercel.json` configuration uses rewrites to handle client-side routing for both apps
- Admin routes are under `/admin/*` and are protected by the backend authentication
- Landing page is accessible at `/`
- API requests to `/api/*` are proxied to the Go backend
- Ensure the Go backend is running and accessible when developing locally