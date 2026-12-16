# Phase 5 progress review — 2026-12-01

## Implemented

- Vendor order inbox, response deadline, preparation/Ready, pickup handover, stock reservation and consumption, and vendor cash Udhaar repayment remain connected from Phase 4.
- Customer vendor/product reviews, vendor review visibility, and Admin moderation are routed through the existing review service. The customer app has a completed-order review form, the vendor app has a Reviews tab, and Admin has a moderation page requiring a removal reason.
- Vendor reports query PostgreSQL for daily, weekly, and monthly order/sales/commission/product summaries. All queries bind the vendor ID resolved from the authenticated owner. Sales and product performance use completion timestamps; date windows use Asia/Kolkata. The vendor app has period selection and reports from these APIs.
- Vendor and Customer weather screens read current conditions through the OpenWeather adapter. Vendor weather uses saved shop coordinates; Customer weather uses the saved address's configured service-pincode coordinates when exact coordinates are unavailable. The adapter caches by location, has a bounded timeout, marks stale cached data, and returns an unavailable state without fabricating conditions. Hourly and seven-day forecast adapters and both UIs are now implemented through One Call 3.0; they return an unavailable state until the account has One Call access and a configured key.
- The manual vendor Udhaar repayment endpoint accepts cash only. A new online Udhaar backend creates Razorpay Test Mode orders for an authenticated customer's own approved credit account, verifies checkout signatures and provider-captured payment data, and posts the repayment and balance update in one database transaction. Signed captured-payment webhooks route through the existing Razorpay webhook endpoint and the new Udhaar-specific endpoint. Excess paid amounts enter `needs_reconciliation` without over-crediting.
- Customer Settings now opens a current Udhaar balance screen.

## Files and migrations

- New migration: `backend/internal/migrations/sql/0012_udhaar_online_repayments.up.sql`. Existing `0011_create_reviews.up.sql` remains required. Neither was applied to a shared database in this pass. No data backfill is needed.
- New modules: `backend/internal/reports`, `backend/internal/weather`, `backend/internal/udhaar/online`, Admin `ReviewsPage`, vendor Reports/Reviews/Weather screens, customer order review and Udhaar balance screens. Router, handlers, configuration, app navigation and API documentation were updated.
- Environment variable names used: `RAZORPAY_KEY_ID`, `RAZORPAY_KEY_SECRET`, `RAZORPAY_WEBHOOK_SECRET`, `RAZORPAY_MODE`, `OPENWEATHER_API_KEY`, `OPENWEATHER_BASE_URL`, `OPENWEATHER_CACHE_TTL_SECONDS`. The local and example OpenWeather base URL now points to the documented current-weather API version.

## Validation

- Targeted Go tests for changed modules and handlers: passed. `go vet ./...`: passed.
- Admin `npm run build`: passed. Vitest: 25/25 tests passed, including moderation reason submission.
- Both Flutter apps: `flutter analyze --no-pub` passed using a writable copy of the Flutter SDK. Dart formatting passed.
- Full Go and Flutter test suites could not start socket-bound tests in this sandbox. Admin `tests/server.test.mjs` likewise failed in this socket-restricted environment. No APK build was run.
- No live Razorpay/OpenWeather call was made: the OpenWeather API key and Razorpay webhook secret are absent from `.env`. Razorpay Test Mode key ID and key secret are present, but their values were not printed.

## Outstanding for phase completion

- The customer app cannot launch Razorpay Checkout. The official `razorpay_flutter` package could not be fetched from pub.dev in this network-restricted workspace. The online Udhaar backend is deliberately not exposed as a tappable UPI checkout flow until the SDK can be installed and tested.
- The OpenWeather account plan, quota, and One Call forecast entitlement remain unconfirmed. Current and forecast calls cannot be exercised against the provider without the account key. The vendor's saved shop coordinates must be present.
- Migrations `0011` and `0012` must be applied to an authorized target database, followed by isolated database integration tests for reviews, reports, and online repayment posting.
- Razorpay Test Mode captured-payment and webhook scenarios need provider verification with an active webhook secret. No live payments are enabled.
- Profit analysis cannot be calculated because no approved product cost data exists. No forecasting or export was added.

Phase 5 is still incomplete until the checkout SDK, provider/account verification, migrations, and end-to-end tests above are complete. The backend fails closed where configuration is missing.

## Owner direction

The owner deferred Razorpay Test Mode verification and asked to proceed to the next work item. Do not interpret this as a completed provider test or approval to enable live payments.
