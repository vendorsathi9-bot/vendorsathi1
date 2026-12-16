# PLAN-2.7 Vendor Flutter Review

Date: 2026-11-30
Scope: PLAN-2.7 only (vendor onboarding/status, shop profile, operating controls, categories, catalogue editor, variants, inventory, image upload/preview, and UI states).
Status: **Complete for the approved slice.** No PLAN-2.8 or later work was started.

## What changed

### Cross-layer contract fixes
- `application_repository.dart` now serializes `latitude` and `longitude` as JSON numbers, matching the Go decoder. Invalid/non-finite values fail closed with a field-scoped validation error before any request is sent.
- `api_client.dart` parses the documented Go `field_errors` list (`{field, code, message}`) while retaining compatibility with the older map shape. It also captures `meta.request_id`.
- `api_exception.dart` exposes `requestId` and `localizedMessageWithRequestId(...)`; vendor-facing error views show the correlation ID when the server supplied one.
- Vendor application and catalogue forms render server field errors inline alongside local validation.

### Vendor profile and settings
- Added a shared `VendorShopProfileForm` used by Operating status and the new dedicated `VendorProfileSettingsScreen`.
- The Profile settings tab now opens the dedicated shop-profile screen, with a route to the existing language/accessibility settings.
- Shop fields remain server-backed through `/vendor/profile`; `can_accept_new_orders` is still read from the server and never recomputed in the client.

### Categories
- Added `CategoryPickerSheet`: browse-only, searchable, active-only, sorted by `sort_order`, with descriptions and an explicit empty state.
- The product editor dropdown now also uses only active categories and exposes a “Browse categories” action. There is no vendor category creation path.

### Catalogue, inventory and images
- `CatalogueProduct` now consumes server-derived `image_url`.
- Product cards and the product editor preview that URL with an honest no-image fallback; raw image keys are no longer presented as the image.
- Added gallery/camera pickers via `image_picker`, with platform-permission-denied and picker-unavailable messaging.
- Added `ProductImageValidator` enforcing the documented 5 MiB cap, JPEG/PNG/WebP byte signatures, readable decoding, 4096×4096 and 16-megapixel limits before upload.
- Manual local-path upload now applies the same validation. Upload still uses the server-issued key only; no client key is invented.
- Added `android.permission.INTERNET` to the release manifest (debug/profile already had it).

### Localization and tests
- Added en/hi/kn keys for category browsing, image picking/validation, permission denial, no-image fallback, and request IDs; regenerated l10n output.
- Added/updated tests for numeric coordinates, field-error list parsing, request IDs, inline server validation, category browsing/selection, image validation, model `image_url` parsing, and the settings route.

## Verification

Vendor app gates passed:

- `dart format --output=none --set-exit-if-changed lib test` — clean.
- `flutter gen-l10n` — completed; en/hi/kn parity test passes.
- `flutter analyze` — no issues.
- `flutter test --no-pub` — **81/81 passed**.
- `flutter build apk --debug` — successful.

No backend, admin, customer, landing, or Compose files were changed in this slice, so those gates were not rerun here.

## Honest limitations

- No real Supabase Storage credentials are available, so live upload/render of the 40 supplied assets remains unexercised; the fail-closed 503 path is covered by tests.
- Camera/gallery permission denial is handled in code, but on-device TalkBack and permission-dialog behavior still needs human verification.
- Dashboard, Orders, Customers, Reports and Weather remain explicit placeholders; they were not in the approved PLAN-2.7 scope.
- No commit, push, merge, or destructive Git operation was performed; the workspace is not a Git repository.
