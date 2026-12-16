# Phase 3 follow-up review — 1 December 2026

## Implemented

PLAN-3.1–3.5 now have working customer profile name editing, one saved address, service PIN management, vendor and product discovery, product details and variants, a local single-vendor cart, server-authoritative cart validation and pickup/delivery quotes, and customer Home/Explore/Cart screens. Admin Settings manages service PIN coordinates and the customer delivery rate.

The earlier `PLAN3_CUSTOMER_FLUTTER_REVIEW.md` completion claim was incorrect. Discovery SQL referenced nonexistent columns and the wrong variants table; the quote router expected GET while the client sent POST; product add only displayed a toast; customer discovery used hardcoded coordinates; delivery fee used a fixed distance and rate. These paths were corrected here.

## Files changed

- Go: customer, discovery, cart, routing, HTTP handlers/router, config, API wiring and integration tests.
- Flutter: Home, Explore, product detail, cart, address and profile flows, API error handling, localization and focused tests.
- Admin: Settings page, navigation and en/hi/kn labels.
- Documentation: API, database, integrations and decision log.

## Database and migrations

Migration `0007_phase3_routing` adds nullable paired coordinates to service PIN codes and an append-only customer delivery rate table. It was applied to the configured database. No backfill or invented rate/coordinates were applied. A disposable local PostgreSQL database was migrated, used for end-to-end repository tests and dropped afterward.

## API and integration changes

- `PUT /api/v1/customer/profile` updates only the authenticated customer's name.
- `POST /api/v1/cart/quote` now matches the client and obtains delivery PIN from the authenticated customer's saved address; client PIN and totals are not trusted.
- `GET/PUT /api/v1/admin/delivery-rate` are Admin-only and persist rate changes with an audit row in the same transaction.
- Admin service PIN create/update accepts latitude and longitude as a validated pair.
- OSRM adapter uses `OSRM_BASE_URL`, `OSRM_PROFILE`, `OSRM_REQUEST_TIMEOUT` and `OSRM_MAX_RETRIES`, retries route failure, and never substitutes straight-line distance. Discovery omits unavailable distances; delivery quote fails closed.

## Validation performed

- `go test ./...`, `go vet ./...`, `go build ./...` — passed.
- Disposable-database `go test ./internal/integration -run TestPhase3DiscoveryAndQuote -v` — passed with migrations, discovery, image URL/variants, delivery and pickup pricing, fee rounding, pricing audit, mixed vendors, combined stock, stale price, invalid variant, unsupported PIN, offline vendor and routing failure.
- `flutter gen-l10n`, `flutter analyze`, `flutter test --no-pub`, `flutter build apk --debug` — passed; 17 Flutter tests and no analyzer issues.
- Admin `npm test -- --run`, `npm run build` — passed; 24 tests and production build.
- Live API smoke: discovery vendors/products returned HTTP 200 with array payloads; unauthenticated cart quote and Admin delivery rate returned HTTP 401.
- A read-only sample request to a public OSRM endpoint returned a valid route; the project environment's `OSRM_BASE_URL` remains empty.

## Security and regression

Customer profile, address, validation and quote routes require Customer role. Address ownership is derived from the principal; quote delivery PIN is read from that address. Admin PIN and rate routes require Super Admin. The local cart refuses mixed vendors until explicit replacement, and backend validation rejects mixed-vendor requests. Existing Go, Flutter and Admin suites pass. The root has no usable Git repository, so Git diff review was unavailable.

## Outstanding items

- Live OSRM-backed discovery and delivery quotes need an approved `OSRM_BASE_URL`, Admin-configured service PIN coordinates and an Admin-configured customer rate. The implementation fails closed until configured.
- No live customer/vendor/Admin accounts or catalogue fixture were provided for on-device end-to-end acceptance; the disposable-database integration test verifies the transactional data path.
- Human TalkBack and visual review on a device remains open.
- Order placement, payment method selection and payment processing are Phase 4, so the Phase 3 cart displays a quote summary without a fake checkout action.

## Next task

Configure the three live routing/pricing inputs and exercise customer discovery and quote on device; then start Phase 4 order lifecycle.
