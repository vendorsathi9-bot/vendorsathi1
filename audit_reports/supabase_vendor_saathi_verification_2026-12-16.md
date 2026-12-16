# VendorSaathi Supabase-Only Verification (2026-12-16)

## Scope / constraints respected
- No destructive Git/DB actions (no reset/truncate/drop/delete of unrelated records). Did **not** run `backend/internal/seed` reset or integration tests that require fresh/empty DB.
- Kept existing `DATABASE_URL` unchanged and used configured Supabase project (`qvvbtcilchxatrppssoo`) as app DB. No secrets/keys/passwords printed.
- No real payments/notifications/delivery dispatches. No Phase 8 benchmark tuning. No auth bypass.
- Frontend inspection confirms no DB/Supabase service-role credentials in `admin_web/src`, `mobile/customer_app/lib`, `mobile/vendor_agent_app/lib`.

## Environment / readiness
- Supabase-backed API started locally for smoke checks with Razorpay env vars blanked in-process only (repo `.env` has partial Razorpay config; app config requires all-or-none). No real payment flow executed.
- `GET /health` => 200. `GET /ready` => 200 (`{"status":"ready"}`).

## Auth / RBAC / isolation (live API smoke, seeded demo accounts)
- Logins (200, access token issued): `admin.demo@vendorsaathi.test`, `customer.completed@vendorsaathi.test`, `vendor.online@vendorsaathi.test`, `agent.active@vendorsaathi.test`. Invalid login => 401 `INVALID_CREDENTIALS` (prior smoke).
- Role/cross-user checks (after fix):
  - customer -> `/admin/vendors` 403, customer -> `/vendor/products` 403
  - vendor -> `/admin/products` 403, vendor -> `/agent/deliveries` 403
  - agent -> `/admin/orders` 403, agent -> `/vendor/products` 403
  - vendor -> `/vendor/profile` 200 (own role), agent -> `/agent/deliveries` 200
  - customer -> `/discovery/vendors?lat=12.9716&lon=77.5946` 200
- Fix applied: vendor catalogue/profile/ops routes in `backend/internal/httpx/router/router.go` now use `vendorOnly(...)` (were `wrapAuth` only). This closes the gap where authenticated non-vendor roles could hit vendor product/profile endpoints and receive 200/empty data.

## Data/storage/image verification
- Seeded Supabase data present (from prior idempotent run): 27 demo users, 8 vendors, 6 agents, 6 categories, 18 products, 12 orders, 15 order items, 8 payments, 4 delivery requests, 2 earnings, 1 cash handover, 2 udhaar accounts/1 tx, 2 reviews, 3 service pincodes. `SUPABASE_DEMO_SEED_OK`.
- Product/category images uploaded to Supabase Storage bucket `product-images` (public). Product records store object keys (e.g. `supplied/product/...`).
- Admin products API includes resolved `image_url` (Supabase public URL). Sample image URL returned HTTP 200 `image/webp`.
- Customer discovery product response includes Supabase `image_url` (e.g. `.../product-images/supplied/product/dal.webp`); vendor products API returns `image_url` for owned products.

## UI/API flow checks (code + build/tests)
- Admin web: `ProductsPage` now renders product image (`image_url`) with safe fallback; search/list/remove flow remains on existing `/admin/products` API. `admin_web` build passed (`npm run -s build`); tests passed (`npm run -s test`: 8 files/32 tests passed + server route test passed).
- Customer Flutter: discovery models/widgets use `image_url` -> `imageUrl` and render via network image/cache; checkout/orders repos call existing backend endpoints (`/orders/*`, `/payments/*`, `/discovery/*`). Flutter tests passed (`flutter test`, all passed).
- Vendor/Agent Flutter: vendor catalogue model/screen uses `image_url` and renders `Image.network`; vendor profile/catalogue repos call `/vendor/profile` and `/vendor/products*`; agent flows use deliveries/earnings/availability endpoints present in router. Flutter tests passed (`flutter test`, all passed).
- Mobile UI not visually validated on a physical device/emulator in this run (no device-attached screenshot evidence); API/field wiring and widget code paths were verified.

## Business-rule / endpoint notes
- Verified present/working in smoke: auth, discovery, vendor profile/products read, agent deliveries/earnings/availability reads, admin products listing with image URLs, RBAC 403s.
- Agent profile endpoint (`/agent/profile` or `/agent/me`) is not implemented in router (returns 404) — not used by current mobile agent screens; agent operational endpoints used by app are available.
- Not executed end-to-end against live flows: real Razorpay payment/verification, real notifications/dispatch side effects, full checkout->payment->stock reservation->delivery assignment->cash handover/commission/Udhaar settlement transitions beyond seeded data/schema presence. These require sandbox/payment-specific setup or would risk side effects.

## Safe backend checks run
- `cd backend && gofmt` applied to touched Go files.
- `cd backend && go vet ./...` passed.
- `cd backend && go test ./... -count=1` passed (packages executed; integration/phase tests skip when their required fresh/empty DB env vars are not configured). No reset/truncate-capable seed/reset paths executed.

## Files changed in this verification pass
- `backend/internal/httpx/router/router.go` (RBAC hardening: vendor-only guards for vendor profile/products/ops routes)
- `backend/internal/storageurls/urls_test.go` (updated expectation to normalized Supabase storage host)
- `admin_web/src/features/products/ProductsPage.tsx` (render product image_url)

## Remaining external/manual gaps
- Physical device/emulator visual verification for Customer/Vendor/Agent image rendering and full tap flows.
- Sandbox Razorpay end-to-end payment verification (config currently partial in `.env`; no real payments attempted).
- Live notification/dispatch/provider checks and OpenWeather One Call 3.0 entitlement (known external issue).
