# VendorSaathi

Local commerce and delivery platform: Customer Android app, one shared Vendor & Delivery Agent Android app, React + Vite Super Admin dashboard, Go API, and PostgreSQL.

The authoritative requirements live in [`docs/`](docs/). Start with [`docs/AGENTS.md`](docs/AGENTS.md), [`docs/PRD.md`](docs/PRD.md), and [`docs/IMPLEMENTATION_PLAN.md`](docs/IMPLEMENTATION_PLAN.md). Audits and phase reports live in [`audit_reports/`](audit_reports/).

## Preserved owner work

- [`development/landing/`](development/landing/) is the existing public landing page. It is not regenerated; the Admin deployment serves its build at `/` and protected Admin routes at `/admin/*`.
- [`product_images/`](product_images/) contains 40 supplied WebP assets. Originals are never modified. See [`docs/design/ASSET_MAPPING.md`](docs/design/ASSET_MAPPING.md).

## Directory map

| Path | Purpose |
| --- | --- |
| `backend/` | Go API, worker, migration runner, domain modules |
| `admin_web/` | React + Vite Admin app and static server/proxy |
| `mobile/customer_app/` | Independent Customer Flutter Android app |
| `mobile/vendor_agent_app/` | Independent shared Vendor & Delivery Agent Flutter Android app |
| `development/landing/` | Preserved public landing page |
| `product_images/` | Supplied assets |
| `docs/` | Approved specifications and decisions |
| `audit_reports/` | Audits, reviews, and phase reports |
| `compose.yaml` | Reproduces the pre-existing local PostgreSQL project (`vendorsaathi-dev-postgres`, host port 5434) |

The pre-existing `vendorsaathi-dev-postgres` container and its `vendorsaathi_dev` database are reused and preserved. New implementation tests use a separate `vendorsaathi_phase1` database inside that same container; no duplicate database container is created.

## Quick start

```bash
make env
make db-up
make db-ready
make migrate
make bootstrap-admin   # requires SUPER_ADMIN_EMAIL and SUPER_ADMIN_PASSWORD in .env
make api
```

In separate terminals:

```bash
make landing-build
make admin-install
make admin-serve      # http://127.0.0.1:3000/ landing, /admin/login protected admin
make mobile-get
```

Run `make help` for all targets. Never commit `.env` or provider secrets.

## Quality gates

```bash
make backend-check
make admin-check
make mobile-analyze
make mobile-test
make landing-build
```

All business rules, authorization and financial state are enforced by the Go backend and PostgreSQL. Client route guards are usability controls only.
