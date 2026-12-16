# VendorSaathi — PLAN-2.5 Inventory and Stock Invariants Implementation Report

**Review time:** 2026-11-30 (IST)
**Scope:** PLAN-2.5 only — stock adjustment rules, atomic/idempotent reservation primitives, concurrency safety, release/consume transitions, and internal auditability.
**Authority:** `docs/AGENTS.md`, `docs/IMPLEMENTATION_PLAN.md` §7 PLAN-2.5, `docs/PRD.md` §11.4/§14, `docs/DATABASE.md` §10.3/§10.4/§11.2, `docs/API_SPECIFICATION.md` §5.9/§6.3, `docs/DECISION_LOG.md` D-020.
**Status:** Inventory invariant layer implemented and validated. This slice does **not** add order/cart/checkout endpoints or wire a live order-acceptance flow; those remain later slices.

---

## Implemented

### Database

- Added `backend/internal/migrations/sql/0004_inventory.up.sql`.
- Created `stock_reservations`:
  - exactly one row per `order_item_id`;
  - `quantity > 0`;
  - states limited to `reserved`, `released`, `consumed`;
  - closed-state check constraint so a row cannot carry both release and consume timestamps;
  - release reason is mandatory once released;
  - unique `idempotency_key`;
  - product/status and order-item indexes.
- Created `inventory_events` (internal reconciliation only):
  - event types `reservation`, `release`, `consumption`, `manual_adjustment`, `correction`;
  - signed available-stock delta, optional order/item references, actor, metadata and timestamp;
  - unique `(idempotency_key, event_type)` index and product/created-at index.
- `stock_quantity` remains physical on-hand stock. `reserved_quantity` is a subset, and `available_quantity = stock_quantity - reserved_quantity`, as recommended by `DATABASE.md` §10.3.

### Go domain and service

- Added `backend/internal/inventory/domain`:
  - reservation and event types;
  - validation for UUIDs, positive quantities, idempotency keys and release reasons;
  - deterministic per-line reservation and event key helpers.
- Added `backend/internal/inventory/repository`:
  - `Reserve`, `Release`, `Consume` and `FindReservation`.
  - All three transitions run in a single SQL transaction and lock the affected product row with `FOR UPDATE`.
  - A transaction-scoped PostgreSQL advisory lock serialises retries using the same idempotency key; database unique constraints remain authoritative.
  - Multi-line reserve locks order items and products in deterministic ID order, preventing deadlocks when two acceptances list the same products in different orders.
  - A failed multi-line reserve rolls the whole transaction back; no partial reservation or stock change survives.
  - Repeat reserve/release/consume with the same operation key returns the existing row with `AppliedNow=false`, so no second stock effect or audit event is produced.
  - A released reservation cannot be consumed; a consumed reservation cannot be released.
- Added `backend/internal/inventory/service`:
  - validation before repository access;
  - audit-log entries only for state-changing calls;
  - safe actor-type defaults (`vendor` for reserve, `system` for release/consume unless explicitly supplied).

### Stock adjustment rules

- `PATCH /api/v1/vendor/products/{id}/stock` already enforced physical stock >= reserved stock. PLAN-2.5 now also writes a `manual_adjustment` row to `inventory_events` in the same transaction as the product update.
- Repeating the same request ID does not duplicate the internal event (`ON CONFLICT DO NOTHING`).
- Manual availability remains independent of stock; zero availability is derived server-side and no low-stock alert or vendor-facing history screen was added.

### Tests

- Added `backend/internal/inventory/domain/domain_test.go` for key generation and input validation.
- Extended `backend/internal/integration/integration_test.go` with a fresh-DB inventory section that proves:
  - two simultaneous reserve attempts for one available unit produce exactly one winner;
  - physical stock stays at 1 and reserved stock at 1 after the race;
  - an idempotent reserve retry changes nothing;
  - a two-line acceptance that cannot reserve all lines leaves zero reservations and unchanged stock;
  - release restores availability and is idempotent;
  - physical stock cannot be set below the active reservation;
  - the restored unit can be reserved by the other order;
  - consumption reduces physical and reserved stock exactly once and is idempotent;
  - a consumed reservation cannot be released;
  - manual stock changes and inventory transitions are auditable.

---

## Files changed

**Created:** `backend/internal/migrations/sql/0004_inventory.up.sql`; `backend/internal/inventory/domain/domain.go`; `backend/internal/inventory/domain/domain_test.go`; `backend/internal/inventory/repository/repository.go`; `backend/internal/inventory/repository/postgres.go`; `backend/internal/inventory/service/service.go`; this report.

**Modified:** `backend/internal/catalogue/repository/repository.go`, `backend/internal/catalogue/repository/postgres.go`, `backend/internal/catalogue/service/service.go` (manual-stock event and request ID propagation); `backend/internal/integration/integration_test.go`; `docs/API_SPECIFICATION.md`, `docs/DATABASE.md`, `docs/DECISION_LOG.md` (D-020), `docs/TESTING.md`.

**Deleted:** none. No owner asset, landing-page file, Flutter screen or React component was removed.

---

## Database and migrations

- Migration `0004_inventory` applied with the existing Go runner. Computed checksum: `3fdf72836781751648828d1863023745798d2c809db7d4d00229bbbeaad87301`.
- `vendorsaathi_phase1`: migrations 0001–0004 all applied with no drift.
- `vendorsaathi_phase1_cli`: 0004 was pending and was applied; final status shows all four applied with no drift.
- Fresh-database integration used a disposable `vendorsaathi_inventory_test` database on the existing `127.0.0.1:5434` container. No second PostgreSQL container was created.
- No destructive migration, data backfill or update to an already-applied migration was performed.

---

## API and integration changes

- **No new HTTP route was added.** Reservation, release and consumption are internal Go service operations for the order slice to call from within its own transaction. This deliberately avoids inventing order states or undocumented endpoint variants.
- Future order work must call:
  - `Reserve` from `/vendor/orders/{id}/accept` after ownership, approval, online status and response-deadline checks;
  - `Release` on eligible vendor rejection/cancellation/timeout/failed delivery paths;
  - `Consume` on successful pickup/delivery.
- Existing `PATCH /vendor/products/{id}/stock` contract is unchanged except for the internal audit row; callers still send `{"stock_quantity": <non-negative integer>}`.
- No environment variable was added or changed. No provider integration was enabled. Razorpay, Supabase Storage, OSRM, OpenWeather, Google OAuth, Groq and email remain fail-closed/unconfigured.

---

## Validation performed (all passed on the final tree)

### Backend

```
cd backend
gofmt -l .                         # empty
go vet ./...                       # passed
go test ./... -count=1             # all packages passed
```

Fresh-DB integration:

```
DROP DATABASE vendorsaathi_inventory_test; CREATE DATABASE vendorsaathi_inventory_test
DATABASE_URL=…/vendorsaathi_inventory_test \
  go test ./internal/integration -run TestIntegration_FoundationAndOnboarding -v -count=1 -timeout 5m
--- PASS (0.83s)
```

The same drop/create/test sequence was repeated **10 consecutive times** to catch concurrency/ordering flakiness; all 10 runs passed.

Migration status after application confirmed no drift for 0001–0004 in both phase databases, with 0004 checksum `3fdf72836781751648828d1863023745798d2c809db7d4d00229bbbeaad87301`.

### Regression gates

```
# Admin web
npm test                                            # 5 files / 24 tests + server route test passed
npm run build                                       # tsc --noEmit && vite build passed

# Shared Vendor & Delivery Agent app
dart format --output=none --set-exit-if-changed .   # 59 files, 0 changed
flutter analyze                                     # No issues found!
flutter test --timeout 60s                          # 72/72 passed
flutter build apk --debug                           # ✓ Built app-debug.apk

# Customer app
dart format --output=none --set-exit-if-changed .   # 29 files, 0 changed
flutter analyze                                     # No issues found!
flutter test --timeout 60s                          # 14/14 passed
flutter build apk --debug                           # ✓ Built app-debug.apk

# Landing and Compose
make landing-build                                  # tsc --noEmit && vite build passed
docker compose --env-file .env config --quiet       # passed
```

---

## Security and regression

- Reservation validates that the product belongs to a vendor owned by the authenticated principal and that the vendor is approved. Cross-vendor reserve attempts return `FORBIDDEN` at the service boundary.
- Order-item snapshot product IDs and quantities are rechecked against the database inside the transaction; client-supplied line data cannot reserve a different product or quantity.
- Unique constraints, row locks and advisory locks prevent duplicate reservation, overselling and accidental double release/consumption under concurrency.
- Internal `inventory_events` are not exposed through any API or UI; the PRD's exclusion of a vendor-facing stock history screen is preserved.
- Audit logs contain only business identifiers and state changes; no secrets, tokens or provider data were added.
- Landing page, admin web, both Flutter apps and Compose configuration were regression-checked. All 40 owner-supplied `product_images/` files were left untouched.

---

## Outstanding items

1. **Order acceptance wiring is deferred.** The inventory primitive is atomic, but no `/vendor/orders/{id}/accept`, rejection, cancellation or fulfilment endpoint exists yet. The order slice must call it and must re-read current server state; cached client availability must never be trusted.
2. **Timeout/failure event wiring is deferred.** Release-on-timeout and restore-on-failed-delivery are implemented as service operations but are not yet triggered by workers or delivery endpoints.
3. **Phase 2 remains incomplete.** PLAN-2.6 storage asset pipeline and PLAN-2.7 vendor screens remain, along with all later slices.
4. **No provider credentials.** Real Supabase Storage, Razorpay, OSRM, OpenWeather, Google OAuth, Groq and email paths remain untested and fail-closed.
5. **Human verification still required** for on-device TalkBack and the preserved WebP assets; automated tests do not replace that review.
6. **No Git repository.** The project root is not a Git repo, so `git status`, `git diff`, commit and push were unavailable. All changes remain uncommitted; no history was rewritten.
7. **Local test data** was created only in disposable `vendorsaathi_inventory_test`; no production or hosted database was touched.

---

## Next task

Only on explicit owner instruction: PLAN-2.6 — storage asset pipeline. Do not start order, payment, delivery, assistant, demo-seeding or later Phase 2 work without instruction. When the order slice is authorised, it must consume the inventory service documented here.
