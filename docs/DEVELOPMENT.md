# VendorSaathi Development Guide

This is a new developer guide. It does not replace or override the approved specifications in this directory; `AGENTS.md` remains the workflow source of truth.

## Directory map

| Path | Purpose | Preservation status |
| --- | --- | --- |
| `development/landing/` | Existing public landing page, React + Vite | Preserve byte-for-byte; never rebuild from a template |
| `product_images/` | 40 supplied WebP assets | Preserve; upload through Supabase Storage in later phases |
| `docs/` | Approved specifications and decision records | Do not overwrite existing files |
| `audit_reports/` | Audits, phase reports, traceability and reviews | Add new reports here |
| `backend/` | Go API, worker, migration runner and domain modules | New application code |
| `admin_web/` | React + Vite Super Admin application | New application code; public landing served at `/` by `admin_web/server.mjs` |
| `mobile/` | Two independent Flutter Android projects: Customer App and shared Vendor & Delivery Agent App | New application code; separate build/test/config/release workflows per app |
| `compose.yaml` | Isolated local PostgreSQL (container `vendorsaathi-dev-postgres`, host port 5434) | Never reuse existing `vendorsaathi*` containers/databases |

## Initial setup

```bash
cp .env.example .env          # or: make env
make db-up
make db-ready
make migrate
make backend-check
```

The local database is deliberately isolated:

- Database: `vendorsaathi_dev`
- Container: `vendorsaathi-dev-postgres`
- Host port: `127.0.0.1:5434`
- Named volume: `vendorsaathi-dev-postgres-data`

Existing `vendorsaathi`, `vendorsaathi_audit`, the stopped `vendorsaathi-postgres` container and their images are not touched.

## Common commands

| Command | Purpose |
| --- | --- |
| `make api` | Run Go API with health (`/health`) and readiness (`/ready`) endpoints |
| `make migrate` | Apply versioned migrations as a controlled one-shot command |
| `make migrate-status` | Show migration versions recorded in PostgreSQL |
| `make landing-build` | Regression-build the preserved landing page |
| `make admin-install` | Install admin dependencies with npm |
| `make admin-dev` | Admin Vite dev server; backend proxy on `/api` |
| `make admin-build` | Build admin SPA |
| `make admin-serve` | Serve landing at `/`, admin at `/admin/*`, proxy `/api/v1/*` to Go |
| `make mobile-get` / `make mobile-test` / `make mobile-build` | Flutter baseline commands; run separately for each Android app |
| `make check` | All local static checks, tests and builds |
| `make ci` | CI-equivalent checks including debug APK build |

Do not run `docker compose down -v`; it would delete the local development volume.

## Environment rules

- `.env` and `.env.*` are ignored except `.env.example` files.
- Browser-visible variables must be `VITE_*`; never place provider secrets there.
- Supabase service-role key, Razorpay secret/webhook secret, Groq key, Google OAuth client secret, JWT signing secret and email API key are backend-only.
- Razorpay remains in Test Mode. Live payments require explicit owner approval.
- Assistant env names use `ASSISTANT_*`; `GROQ_*` names are accepted only as compatibility aliases.

## Quality gates

A task is not complete until the relevant checks pass:

```bash
make backend-check
make admin-check
make mobile-analyze
make mobile-test
make landing-build
```

CI runs the same categories of checks on push and pull requests.
