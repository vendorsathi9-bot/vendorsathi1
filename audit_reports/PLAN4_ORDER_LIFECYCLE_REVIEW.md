# PLAN-4 Order Lifecycle, Pricing, Payment, Cancellation, and Udhaar Review

Date: 2026-12-01
Scope: PLAN-4.1 → 4.7 (order domain/state machine, vendor response timeout, price snapshots, Razorpay Test Mode, cash payment/handover, Udhaar ledger, customer order history/detail) plus the vendor order and Udhaar UI needed to operate the lifecycle.
Status: **Phase 4 implemented and validated end-to-end at the code and test level, with the provider-dependent limitations listed below.**

## What is actually implemented

### Backend (Go)

#### Domain
- `internal/orders/domain` — `Order`, `OrderItem`, `OrderStatus`, `PaymentStatus`, `FulfilmentType`, `PaymentMethod`, `Money` (JSON decimal ↔ paise), central `ValidOrderTransition` / `ValidPaymentTransition`, request DTOs.
- `internal/payments/domain` — `Payment`, `WebhookEvent`, `RazorpayCreateResponse`, `RazorpayVerifyRequest`.
- `internal/udhaar/domain` — `CreditAccount`, `CreditTransaction`, `ApproveCreditRequest`, `RepaymentRequest`, `CreditSummary`.
- `internal/orders/domain/domain_test.go` — every allowed and prohibited transition asserted, plus `Money` JSON/parse round-trips and rejection of negative/exponent/more-than-two-decimal values.

#### Repository / persistence
- `internal/orders/repository` — transactional order + line-item creation with idempotency reservation, vendor/customer list pagination, status/payment updates, status-event audit rows, expired-order queries.
- `internal/payments/repository` — payments, webhook event rows, provider reference updates, refunds table access.
- `internal/udhaar/repository` — credit account upsert/approval, `FOR UPDATE` locked `ChargeCredit` / `ApplyRepayment`, idempotent ledger inserts, vendor summary aggregation.
- Money is stored as `numeric(12,2)` rupees and converted explicitly to/from paise at the repository boundary (`*100` / `/100`), so SQL `numeric` values are never scanned directly into `int64`.

#### Services
- `internal/orders/service`
  - Creation requires a non-empty cart, valid fulfilment/payment method, live cart validation and quote, delivery address pincode for delivery, an approved/accepting vendor, and the vendor's enabled fulfilment mode.
  - Commission is snapshotted at order time (5% of subtotal).
  - 10-minute vendor response deadline and 10-minute UPI payment deadline persisted on the order.
  - Accept reserves stock transactionally; ready → picked-up consumes reservations; reject/timeout/cancel release reservations.
  - Vendor ownership is resolved from the authenticated user to `vendors.id`, never trusted from the request.
  - `ExpireUnansweredOrders` and `ExpireUnpaidOrders` are idempotent sweepers wired to a one-minute goroutine in `cmd/api/main.go`.
- `internal/payments/service`
  - Performs a real `POST https://api.razorpay.com/v1/orders`; no provider reference is fabricated. Missing keys/mode/non-test mode → fail closed (503) before any payment row is written.
  - Verify endpoint checks the Razorpay HMAC signature; webhook requires a configured secret and a valid `X-Razorpay-Signature`, matches amount and currency, is idempotent by provider event id, and records failed events.
  - Cash recording is vendor-only, order-ownership checked, and only valid after handover; repeated calls are no-ops.
- `internal/udhaar/service`
  - Approval/limit update, atomic credit charge and repayment with row locks, idempotent ledger replay, balance-limit enforcement, and real vendor summary counts/totals.

#### HTTP layer
- `internal/httpx/handlers/orders.go` — create/list/detail/cancel for customers; list/detail/accept/reject/start-preparation/ready/picked-up for vendors.
- `internal/httpx/handlers/payments.go` — Razorpay create/verify, webhook, customer/vendor payment lookup, cash recording.
- `internal/httpx/handlers/udhaar.go` — customer accounts, vendor accounts/summary, approve, update limit, repayment.
- `internal/httpx/router/router.go` — routes under `/api/v1/orders`, `/api/v1/vendor/orders`, `/api/v1/orders/{id}/payments/razorpay`, `/api/v1/payments/razorpay/verify`, `/api/v1/webhooks/razorpay`, `/api/v1/customer/udhaar`, `/api/v1/vendor/udhaar/...`.

#### Migrations
- `0007_create_orders.up.sql` — orders, order items with snapshots, status events.
- `0007_phase3_routing.up.sql`
- `0008_create_payments_refunds.up.sql` — payments, webhook events, refunds.
- `0009_create_udhaar_ledger.up.sql` — credit accounts and ledger.
- `0010_order_idempotency.up.sql` — `order_idempotency` table (new in this phase).

#### Integration test
`internal/integration/phase4_test.go` runs against a fresh database built solely from migrations (`PHASE4_TEST_DATABASE_URL`) and asserts:
- `Idempotency-Key` is mandatory and a duplicate key returns the same order without a second row.
- Cross-vendor and customer role attempts are rejected (403).
- Accept reserves stock; prepare → ready → picked-up consumes it.
- Cash recording is idempotent and illegal after handover (409).
- UPI creation without Razorpay configuration returns 503 and writes no payment row.
- The timeout sweeper moves an overdue `placed` order to `timed_out` and a later accept is rejected (409).
- Udhaar approve → charge → repayment is idempotent; outstanding balance is correct.
- Webhook without a secret fails; invalid signature fails; unknown payment fails; duplicate valid delivery is processed once; amount mismatch fails.

### Customer Flutter app
- New `features/orders/`: models, repository, providers, list/detail/checkout controllers, status/fulfilment/payment label helpers.
- `orders_screen.dart` — paginated real order history with pull-to-refresh and status/payment display.
- `order_detail_screen.dart` — line-item snapshots, totals, fulfilment/payment status, cancellation with confirmation, UPI payment initiation (honest unavailable message when checkout cannot complete).
- `checkout_screen.dart` — payment method choice, order placement through the real API with an idempotency key, cart clearing on success, navigation to the new order.
- Cart screen now exposes the checkout action; the app's Orders tab renders the real list instead of a placeholder.
- `ApiClient` supports per-request headers so `Idempotency-Key` is sent.

### Vendor Flutter app
- New `features/orders/`: models, repository, providers, inbox/detail controllers, status helper.
- `vendor_orders_screen.dart` — status-filtered, paginated order inbox.
- `vendor_order_detail_screen.dart` — accept, reject-with-reason, start preparation, mark ready, pickup handover, and cash collection, all via the real endpoints; delivery orders show an honest “waiting for delivery agent” state (no vendor route exists to complete delivery).
- New `features/udhaar/`: models, repository, controller, `udhaar_screen.dart` — summary, account list, approval, limit update, and idempotent cash repayment.
- Vendor shell wires Orders and Customers/Udhaar tabs to these screens; unimplemented tabs remain honest placeholders.

## Verification (run on 2026-12-01)

### Backend
```
cd backend && gofmt -l .                          # empty
cd backend && go vet ./...                        # passed
cd backend && go test ./... -count=1              # all packages passed
PHASE4_TEST_DATABASE_URL=… go test ./internal/integration/ -run TestPhase4OrderLifecycleAndUdhaar -count=1 -v
                                                  # PASS
```

### Customer Flutter app
```
cd mobile/customer_app && dart format lib          # clean
cd mobile/customer_app && flutter analyze          # No issues found!
cd mobile/customer_app && flutter gen-l10n         # successful
cd mobile/customer_app && flutter test             # 19/19 passed
cd mobile/customer_app && flutter build apk --debug# ✓ app-debug.apk
```

### Vendor & Delivery Agent app
```
cd mobile/vendor_agent_app && dart format lib       # clean
cd mobile/vendor_agent_app && flutter analyze       # No issues found!
cd mobile/vendor_agent_app && flutter test          # 82/82 passed
cd mobile/vendor_agent_app && flutter build apk --debug # ✓ app-debug.apk
```

### Compose
```
docker compose config                              # valid
```

## Honest limitations / follow-ups

1. **No provider credentials are configured.** Razorpay, OSRM, Supabase Storage, OpenWeather, Groq and Google OAuth paths return explicit failures rather than simulated success. The integration test proves the fail-closed behaviour.
2. **UPI checkout cannot complete inside the Flutter app.** The app can create a real Razorpay payment order (or surface the 503), but no Razorpay SDK is bundled to open the checkout and return the signature for verification. The UI states this plainly and never marks a payment paid client-side.
3. **Delivery orders cannot be completed by the vendor.** Vendor endpoints only support pickup handover (`picked-up` → `delivered`); a delivery order stops at `ready` until the delivery-agent phase provides out-for-delivery/delivered transitions.
4. **Order creation is not atomic with the Udhaar ledger posting.** The order is inserted first, then credit is posted; on posting failure the order is cancelled. The debit and order insert are not in one database transaction.
5. **Payment-status columns have no database-level transition constraint.** Transitions are enforced in service/repository code, not by SQL constraints.
6. **Existing Phase 3 placeholders remain.** Customer checkout still uses the address pincode from the saved address; delivery distance uses the configured routing placeholder when OSRM is unavailable; the cart is in-memory and not persisted across app restarts.
7. **The Supabase database is now the active database (verified).** `.env` has been switched to the Supabase pooler connection string (`aws-1-ap-southeast-1.pooler.supabase.com`, database `postgres`). All migrations `0001`–`0010` are recorded in `schema_migrations`, every stored checksum matches the current migration files, `migrate up` reports `no migrations to apply`, and the running API's `/health` and `/ready` endpoints both return 200 against Supabase. Development and integration-test runs now write to this database unless a separate `PHASE3_TEST_DATABASE_URL` / `PHASE4_TEST_DATABASE_URL` is supplied. A backup of the previous env file remains at `/tmp/opencode/env.backup.1796140796`; a pre-switch local copy is at `/tmp/opencode/env.before-supabase-switch`. Both contain credentials and should be deleted or moved to a secret store.
8. **No Git repository.** The workspace is not a Git repo, so there are no diffs, commits, or pushes.
9. **Local migrations applied.** `0007`–`0010` were applied to local `vendorsaathi_phase1` and `vendorsaathi_phase1_cli`; the integration test builds a separate throwaway database.

## Next phase

Phase 4 is complete for this pass. Phase 5 should not start without an explicit instruction. The natural next items are delivery-agent lifecycle transitions and completion of the UPI checkout dependency.
