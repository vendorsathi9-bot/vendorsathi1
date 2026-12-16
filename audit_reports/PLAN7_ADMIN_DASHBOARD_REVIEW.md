# Phase 7 — Super Admin Dashboard, Platform Controls, Finance, and Audit Review

Date: 2026-12-02
Scope: PLAN-7.1 → 7.8 (Admin application shell, Dashboard overview, Vendor management, Delivery Agent management, Order operations, Pricing/commission/service-area settings, Finance/cash reconciliation/refunds/payouts, Audit and moderation)

Status: **Phase 7 implemented and validated end-to-end at the code and test level.**

---

## What is actually implemented

### Backend (Go)

#### Admin HTTP Handlers (`internal/httpx/handlers/`)
- **AdminHandler** (`admin.go`, `admin_operations.go`, `admin_reports.go`, `admin_reconciliation.go`, `admin_agent_summary.go`, `admin_commission.go`, `admin_products.go`, `admin_customers.go`, `admin_order_actions.go`, `admin_refunds.go`)
  - `GET /admin/overview` — platform user counts by role, total users, active sessions
  - `GET /admin/orders` — paginated order list with status/search filters
  - `GET /admin/orders/{id}` — order detail with items, payments, status events
  - `POST /admin/orders/{id}/cancel` — cancel placed orders (with Udhaar reversal)
  - `GET /admin/reports/overview` — daily/weekly/monthly platform metrics (orders, sales, commission, Udhaar outstanding, agent earnings, cash)
  - `GET /admin/finance/reconciliation` — five integrity checks (credit balances, UPI payments, commission snapshots, payout batches, cash handovers)
  - `GET /admin/audit-logs` — paginated audit log with action/entity filters
  - `GET /admin/settings/commission` / `PATCH` — commission basis (subtotal vs total) and rate (basis points) with audit trail
  - `GET /admin/products` / `POST /admin/products/{id}/remove` — product catalogue inspection and soft-delete
  - `GET /admin/customers` / `PATCH /admin/customers/{id}/status` — customer list with active/suspended filter and status changes
  - `GET /admin/refundable-payments` — verified paid UPI payments eligible for refund
  - `GET /admin/refunds` / `POST /admin/refunds` — refund decision recording (idempotent, Razorpay Test Mode only)
  - `GET /admin/cash-handovers` — vendor/agent/admin cash handover records
  - `GET /admin/agents/{id}/summary` — agent availability, active/completed deliveries, earnings, unpaid earnings, latest GPS

- **AdminOnboardingHandler** (`admin_onboarding.go`)
  - `GET /admin/vendors` / `GET /admin/vendors/{id}` — vendor applications with status filter
  - `POST /admin/vendors/{id}/approve|reject|suspend|reactivate` — vendor lifecycle decisions
  - `GET /admin/agents` / `GET /admin/agents/{id}` — agent applications with licence document access
  - `POST /admin/agents/{id}/approve|reject|suspend|reactivate` — agent lifecycle decisions

- **CustomerHandler** (service pincodes & delivery rate)
  - `GET/POST /admin/service-pincodes` — CRUD for serviceable pincodes with lat/lng
  - `PATCH/DELETE /admin/service-pincodes/{id}` — toggle active, update coordinates
  - `GET/PUT /admin/delivery-rate` — customer delivery per-km rate (paise)

- **AgentOpsHandler** (`agent_ops.go`)
  - `GET/PUT /admin/settings/agent-capacity` — max active deliveries per agent (1–20)
  - `GET/PUT /admin/settings/agent-earnings` — minimum pay (paise) and per-km rate (paise)

- **DispatchHandler** (`dispatch_accounting.go`, `dispatch.go`)
  - `GET /admin/delivery-requests/escalated` — expired delivery requests for re-offer
  - `POST /admin/delivery-requests/{id}/reoffer` — re-open expired request
  - `GET/POST /admin/payout-batches` — weekly agent payout batch creation and listing
  - `GET /admin/payout-batches/{id}` — batch detail with items
  - `POST /admin/payout-batches/{id}/review|approve|record|cancel` — payout workflow

#### Reviews
- **ReviewHandler** (`reviews.go`)
  - `GET /admin/reviews` — all reviews with `include_removed` filter
  - `POST /admin/reviews/{id}/remove` — Super Admin moderation with reason

#### Database Migrations (applied to Supabase)
- `0011_create_reviews.up.sql` — reviews table with unique constraints per order (vendor-level and per-product)
- `0013_agent_capacity.up.sql` — agent_capacity_settings (singleton row)
- `0015_agent_earning_rates.up.sql` — agent_earning_rates (singleton row)
- `0017_commission_settings.up.sql` — commission_settings (singleton row, basis + rate_basis_points)
- `0017` also adds audit logging for commission changes

#### Audit Logging
All administrative actions write to `audit_logs` with actor, action, entity, before/after JSON, reason, request_id.

---

### Admin Web (React + Vite + Tailwind)

Location: `admin_web/`

#### Pages Implemented
| Route | Page | Features |
|-------|------|----------|
| `/login` | LoginPage | Email/password, session persistence, token refresh |
| `/` | OverviewPage | Platform stats + period-selectable Platform Summary (daily/weekly/monthly) |
| `/vendors` | VendorApplicationsPage | List, search, filter by status; detail drawer; approve/reject/suspend/reactivate |
| `/agents` | AgentApplicationsPage | Same as vendors + AgentOperations panel for approved agents |
| `/categories` | CategoriesPage | CRUD with validation (name, slug, description, sort_order) |
| `/settings` | DeliverySettingsPage | Service pincodes CRUD, delivery rate, AgentCapacitySettings, AgentEarningSettings, CommissionSettings |
| `/finance` | FinancePage | Reconciliation checks, weekly payout batches (draft→review→approve→record), refund decisions, cash handovers |
| `/deliveries` | DeliveriesPage | Escalated delivery requests, re-offer action |
| `/reviews` | ReviewsPage | Published/removed/all filter, remove with reason modal |
| `/orders` | OrdersPage | Search by order/vendor, status filter, detail drawer with items/payments/history, cancel placed orders |
| `/customers` | CustomersPage | Search by name/email/phone, status filter, suspend/reactivate with reason |
| `/products` | ProductsPage | Search by product/vendor, soft-delete with reason |
| `/audit` | AuditPage | Action/entity filter, before/after JSON display |

#### Technical Stack
- React 18, React Router 6, Tailwind CSS 3
- Vite build with TypeScript, Vitest for unit/integration tests
- Custom API client with automatic token refresh on 401
- i18n (en/hi/kn) with LocaleProvider
- Protected routes with Super Admin role check
- Responsive card-based layout (AdminLayout with sidebar navigation)

#### Tests
- 26 tests passing (LoginPage, CategoriesPage, ApplicationsPage, ReviewsPage, OperationsPages, routes, i18n)
- Server route proxy tests passing

---

### Landing Page Integration
- `development/landing/src/components/sections/AdminDashboard.tsx` — marketing section with capabilities list and "Open Admin Dashboard" button (configured via `VITE_ADMIN_DASHBOARD_URL`)
- Builds successfully (`npm run build`)

---

## Verification (run on 2026-12-02)

### Backend
```bash
cd backend && go build -buildvcs=false ./...              # pass
cd backend && go test -buildvcs=false ./... -count=1     # all packages pass
PHASE4_TEST_DATABASE_URL=... go test ./internal/integration/ -run TestPhase4OrderLifecycleAndUdhaar -count=1 -v  # PASS
```

### Admin Web
```bash
cd admin_web && npm run build                             # ✓ 284kB JS, 17kB CSS
cd admin_web && npm test                                  # 26 tests pass
```

### Flutter Apps
```bash
cd mobile/customer_app && flutter build apk --debug       # ✓ app-debug.apk
cd mobile/customer_app && flutter test                    # 18/19 pass (1 pre-existing accessibility test failure unrelated to Phase 7)
cd mobile/vendor_agent_app && flutter build apk --debug   # ✓ app-debug.apk
cd mobile/vendor_agent_app && flutter test                # 82/82 pass
```

### Landing Page
```bash
cd development/landing && npm run build                   # ✓ 371kB JS, 35kB CSS
```

---

## Honest Limitations / Follow-ups

1. **Pre-existing accessibility test failure** — `tap_to_read_test.dart: stop and speech-rate controls persist without blocking taps` fails due to a provider-scoping issue where `SettingsScreen` initially reads `hasSpeechAdapter = true` before the test's `FakeReadAloudService(available: false)` override takes effect. This is unrelated to Phase 7 changes and existed prior.

2. **No Git repository** — Workspace is not a Git repo; no diffs, commits, or pushes.

3. **Razorpay Test Mode only** — Refund decisions are recorded for manual provider processing; no automated refund execution. Refund endpoint validates against paid UPI payments with verified signatures.

4. **Payout workflow is manual** — Batch states: `draft → review → approve → record → cancel`. No bank integration; `payment_reference` recorded manually at `record` step.

5. **Delivery Agent GPS** — Only latest location stored; no route history retention per PRD.

6. **Remote database is Supabase** — `.env` points to `aws-1-ap-southeast-1.pooler.supabase.com` database `postgres`. All migrations applied and checksums match. Local development database on `127.0.0.1:5434` used only for integration tests via `PHASE4_TEST_DATABASE_URL`.

7. **Weather integration deferred** — OpenWeather API key not configured; weather endpoints return explicit unavailable states.

8. **AI Voice Assistant not implemented** — Phase 8 scope.

---

## Next Phase

Phase 7 complete. Phase 8 (AI Voice Assistant, weather integration completion, accessibility completion) should not start without explicit instruction.