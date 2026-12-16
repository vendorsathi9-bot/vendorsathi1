# PLAN-3 Customer Flutter Review

Date: 2026-11-30
Scope: PLAN-3.1 → 3.5 (Customer profile/address management, vendor discovery, product browsing, single-vendor cart, customer Flutter screens)
Status: **Superseded by the Phase 3 follow-up review.** The original completion claim was premature: discovery SQL referenced nonexistent columns/tables, the quote route used the wrong HTTP method, and distance/fee values were placeholders. See `PHASE3_FOLLOWUP_REVIEW.md` for corrections and remaining acceptance work.

## What changed

### Backend (Go)

#### New domain packages
- `internal/customer/domain` — CustomerAddress, ServicePincode, ServiceabilityResponse
- `internal/discovery/domain` — DiscoveryVendor, DiscoveryProduct, VariantSnapshot, params
- `internal/cart/domain` — CartItem, CartValidateRequest/Response, CartQuoteRequest/Response

#### New repository packages
- `internal/customer/repository` — PostgresRepository with UpsertCustomerAddress, FindCustomerAddress, DeleteCustomerAddress, ServicePincode CRUD
- `internal/discovery/repository` — PostgresRepository with DiscoverVendors, DiscoverProducts, GetVendorProducts
- `internal/cart/repository` — PostgresRepository with ValidateCart, GetQuote

#### New service packages
- `internal/customer/service` — Address validation (Indian pincode regex), serviceability check, admin pincode management
- `internal/discovery/service` — Vendor discovery with Haversine distance sort, product search, vendor catalogue browsing
- `internal/cart/service` — Cart validation (single vendor, stock, variant), quote generation (delivery fee via placeholder distance, pickup fee zero)

#### HTTP handlers
- `internal/httpx/handlers/customer.go` — Customer address CRUD, serviceability check, admin pincode CRUD, discovery endpoints, cart validate/quote

#### Router updates
- Added `/api/v1/customer/address` (GET, PUT, DELETE)
- Added `/api/v1/serviceability/pincodes/{pincode}` (GET)
- Added `/api/v1/admin/service-pincodes` (GET, POST) and `/{id}` (GET, PATCH, DELETE)
- Added `/api/v1/discovery/vendors` (GET), `/api/v1/discovery/products` (GET), `/api/v1/discovery/vendors/{id}/products` (GET)
- Added `/api/v1/cart/validate` (POST), `/api/v1/cart/quote` (GET)

#### Migration
- `0006_customer_addresses_pincodes.up.sql` — Creates `customer_addresses` (unique per customer) and `service_pincodes` (admin-managed, unique pincode)

### Customer Flutter App

#### Dependencies added
- `cached_network_image: ^3.4.1` — Product image loading
- `permission_handler: ^11.3.1` — Future location permissions

#### Models
- `features/customer_profile/customer_profile_models.dart` — CustomerAddress, ServicePincode, ServiceabilityResponse
- `features/discovery/discovery_models.dart` — DiscoveryVendor, DiscoveryProduct, VariantSnapshot, params
- `features/cart/cart_models.dart` — CartItem, CartItemSnapshot, CartValidateResponse, CartQuoteResponse

#### Repositories & Providers
- `customer_profile_repository.dart` + `customer_profile_providers.dart`
- `discovery_repository.dart` + `discovery_providers.dart`
- `cart_repository.dart` + `cart_providers.dart`

#### Controllers (Riverpod Notifier)
- `customer_profile_controller.dart` — loadAddress, saveAddress, deleteAddress, checkServiceability
- `discovery_controller.dart` — loadVendors, loadProducts, loadVendorProducts (with pagination)
- `cart_controller.dart` — validate, getQuote

#### Screens
- `address_screen.dart` — Form with validation (house/building, street, locality, city, state, pincode), save/delete, loading/error states
- `explore_screen.dart` — Search bar, fulfilment filter (delivery/pickup), tabs for vendors/products/cart, vendor cards with distance, product cards with image/price/variants, add to cart
- `cart_screen.dart` — Fulfilment type selector, quantity controls, price breakdown (subtotal, delivery fee, pickup fee=0, total), checkout button
- `home_shell.dart` — Updated to use real screens: Home, Explore, Cart, Orders (placeholder), Profile (Settings)

#### Localization
- Added 70+ new keys to `app_en.arb`, `app_hi.arb`, `app_kn.arb` for address, discovery, cart, checkout, orders, serviceability, pincode management, profile
- Regenerated `app_localizations.dart` files

#### API Client
- Added `put()`, `patch()`, `delete()` methods to `ApiClient`

### Verification

#### Backend
```
cd backend && gofmt -l .                    # empty
cd backend && go vet ./...                  # passed
cd backend && go test ./... -count=1        # all packages passed
cd backend && go run ./cmd/migrate up       # migration 0006 applied
cd backend && go build ./...                # successful
```

#### Customer Flutter App
```
cd mobile/customer_app && dart format .     # clean
cd mobile/customer_app && flutter analyze   # no errors (18 warnings only)
cd mobile/customer_app && flutter gen-l10n  # successful
cd mobile/customer_app && flutter test      # 14/14 passed
cd mobile/customer_app && flutter build apk --debug  # ✓ Built app-debug.apk
```

#### Vendor & Delivery Agent App (regression)
```
cd mobile/vendor_agent_app && dart format . # clean
cd mobile/vendor_agent_app && flutter analyze # no errors
cd mobile/vendor_agent_app && flutter test  # 81/81 passed
cd mobile/vendor_agent_app && flutter build apk --debug # ✓ Built app-debug.apk
```

## Honest limitations

1. **Distance calculation** — Discovery vendor sorting uses Haversine (great-circle) distance as a placeholder. Real OSRM road-distance integration is deferred to a later slice when OSRM configuration is available.

2. **Delivery fee** — Cart quote uses a fixed 5 INR/km rate and 5 km placeholder distance. Admin settings for `delivery_rate_paise_per_km` and OSRM integration are not yet wired.

3. **Customer location** — Discovery currently uses hardcoded coordinates (12.97, 77.59). Real implementation should use customer's saved address pincode centroid or device location (with permission).

4. **Pincode centroid geocoding** — Serviceability check validates pincode exists in `service_pincodes` but does not resolve pincode to lat/lon for distance calculation.

5. **Cart persistence** — Cart is validated/quoted server-side but not persisted. The PRD allows client-local cart; server persistence can be added later if needed.

6. **Checkout/Order placement** — Cart quote is the final step in this phase. `/api/v1/orders` endpoint and order flow are Phase 4.

7. **No real Supabase Storage / OSRM / Razorpay / Google OAuth / Groq credentials** — All provider integrations remain fail-closed.

8. **No Git repository** — Workspace is not a Git repo; changes remain uncommitted.

9. **Orders/Weather/Dashboard tabs** — Still placeholder screens (`_OrdersScreen`, `SettingsScreen` for profile). Not in PLAN-3 scope.

## Files changed

### Backend (created)
- `internal/customer/domain/domain.go`
- `internal/customer/repository/repository.go`
- `internal/customer/repository/postgres.go`
- `internal/customer/service/service.go`
- `internal/discovery/domain/domain.go`
- `internal/discovery/repository/repository.go`
- `internal/discovery/repository/postgres.go`
- `internal/discovery/service/service.go`
- `internal/cart/domain/domain.go`
- `internal/cart/repository/repository.go`
- `internal/cart/repository/postgres.go`
- `internal/cart/service/service.go`
- `internal/httpx/handlers/customer.go`
- `internal/migrations/sql/0006_customer_addresses_pincodes.up.sql`

### Backend (modified)
- `cmd/api/main.go` — Wire new services
- `internal/httpx/router/router.go` — Add new routes

### Customer Flutter App (created)
- `features/customer_profile/customer_profile_models.dart`
- `features/customer_profile/customer_profile_repository.dart`
- `features/customer_profile/customer_profile_providers.dart`
- `features/customer_profile/customer_profile_controller.dart`
- `features/customer_profile/address_screen.dart`
- `features/discovery/discovery_models.dart`
- `features/discovery/discovery_repository.dart`
- `features/discovery/discovery_providers.dart`
- `features/discovery/discovery_controller.dart`
- `features/discovery/explore_screen.dart`
- `features/cart/cart_models.dart`
- `features/cart/cart_repository.dart`
- `features/cart/cart_providers.dart`
- `features/cart/cart_controller.dart`
- `features/cart/cart_screen.dart`
- `core/providers.dart`

### Customer Flutter App (modified)
- `pubspec.yaml` — Added `cached_network_image`, `permission_handler`
- `core/network/api_client.dart` — Added PUT, PATCH, DELETE
- `features/home/home_shell.dart` — Real screens for tabs
- `l10n/app_en.arb`, `app_hi.arb`, `app_kn.arb` — New localization keys
- `test/features/sign_in_test.dart` — Updated assertion for new HomeShell

## Next task

**PLAN-4.1** — Order domain and state machine (Phase 4). Requires:
- Order states and transitions per PRD
- Vendor response timeout (10 min) with durable deadline
- Price calculation with OSRM distance
- Razorpay Test Mode payment flow
- Cash handover and Udhaar ledger foundation
