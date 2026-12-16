# VendorSaathi Admin Web

React + Vite Super Admin dashboard for VendorSaathi. This app owns `/admin/*`; the preserved landing page remains the public surface at `/`.

## Requirements

- Node.js 20+
- npm
- Running VendorSaathi Go API (for live data/auth)

## Environment

Set these as environment variables; do not commit values.

- `VITE_API_BASE_URL` - API base URL for browser requests. Default: `/api/v1`.
- `API_PROXY_TARGET` - Backend target used by Vite dev proxy and `server.mjs`. Default: `http://127.0.0.1:8080`.
- `PORT` / `WEB_PORT` - Port for `server.mjs`. `PORT` wins; default: `4173` (root `.env.example` sets `WEB_PORT=3000`).
- `LANDING_ADMIN_LINK_ENABLED` - When not `false`, `server.mjs` injects a small same-origin script into the preserved landing HTML so its Admin Login link targets `/admin/login` without changing `development/landing/` source.

## Install

```bash
npm install
```

## Development

```bash
npm run dev
```

The Vite dev server proxies `/api` to `API_PROXY_TARGET`.

## Build

```bash
npm run build
```

## Test

```bash
npm test
```

This runs Vitest unit/component tests and Node tests for `server.mjs`.

## Serve production build

```bash
npm run build
npm run serve
```

`server.mjs` behavior:

- `/api/v1/*` proxies to `API_PROXY_TARGET`, preserving method/body/headers and forwarding `Set-Cookie`.
- `/admin` and `/admin/*` serve `admin_web/dist/index.html` (SPA fallback) and static assets from `admin_web/dist`.
- All other routes serve `development/landing/dist`, preserving the landing page at `/`.
- The landing build on disk is untouched; at response time the server adds `/admin/landing-admin-link.js` so desktop and mobile navigation expose a working Admin Login entry point. Set `LANDING_ADMIN_LINK_ENABLED=false` to disable this runtime integration.

## Security/contract notes

- Access tokens are stored in `sessionStorage` only.
- Refresh token is handled by HttpOnly cookie `vs_refresh` at `/api/v1/auth`; JS never stores it.
- API requests use `credentials: 'include'`.
- On 401, the client attempts one refresh via `POST /auth/refresh` and retries the original request once.
- Non-super-admin authenticated users see an explicit forbidden page.
- Unimplemented admin modules show an honest "not implemented yet" state; no fake metrics/tables.
