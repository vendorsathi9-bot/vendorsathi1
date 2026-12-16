# VendorSaathi — Bug Fix Report

**Date:** 2026-12-10
**Session:** Full-project audit / completion
**Convention:** Every entry lists symptom → root cause → fix → files → verification.

---

## BUG-01 — Release APKs could not reach the local API

**Severity:** Critical (blocked login on device)
**Surfaces:** Customer app, Vendor/Agent app

**Symptom**
Release builds installed on the emulator could not authenticate; requests to `http://10.0.2.2:8080` failed despite debug builds working.

**Root cause**
- The customer app's **main** manifest was missing the `android.permission.INTERNET` permission (Flutter only injects it into debug/profile manifests).
- Both apps target cleartext `http://` during local development, but Android 9+ blocks cleartext by default and no `networkSecurityConfig` was declared.

**Fix**
- Added `INTERNET` permission to the customer main manifest.
- Added a scoped `res/xml/network_security_config.xml` to both apps that permits cleartext **only** for `10.0.2.2`, `127.0.0.1`, and `localhost` (not a global cleartext opt-in).
- Referenced the config via `android:networkSecurityConfig` in both main manifests.

**Files**
- `mobile/customer_app/android/app/src/main/AndroidManifest.xml`
- `mobile/vendor_agent_app/android/app/src/main/AndroidManifest.xml`
- `mobile/customer_app/android/app/src/main/res/xml/network_security_config.xml` (new)
- `mobile/vendor_agent_app/android/app/src/main/res/xml/network_security_config.xml` (new)

**Verification**
Rebuilt release APKs, reinstalled on `emulator-5554`, and logged in:
- Customer: `cust@example.com` → 4-tab Home shell with live catalogue data.
- Vendor: `smoke-vendor-2@example.test` → 5-tab Dashboard shell.

---

## BUG-02 — Phase 1 integration test violated a foreign key

**Severity:** High (integration suite failed; was hidden because it skips without a fresh DB)
**Surface:** Backend tests

**Symptom**
`TestIntegration_FoundationAndOnboarding` failed with:
`insert inventory order item: ERROR: ... violates foreign key constraint "fk_order_items_order_id"`.

**Root cause**
The test inserted `order_items` referencing hard-coded order IDs that were never created. The FK is correct; the test omitted the parent `orders` rows.

**Fix**
Added a `createOrder(orderID)` helper inside the test that inserts a minimal valid parent order (idempotent `ON CONFLICT (id) DO NOTHING`) before any `order_items` insert. Applied it to all three insertion sites.

**Files**
- `backend/internal/integration/integration_test.go`

**Verification**
Fresh throwaway DB → `go test -run '^TestIntegration_FoundationAndOnboarding$' ./internal/integration/` → **PASS**.

---

## BUG-03 — Demo seed accounts were not loginable

**Severity:** Critical (demo personas could not sign in; violates `DEMO_DATA_v2.1.md` §4.2 / §25.5)
**Surface:** Backend seed

**Symptom**
Every seeded user had a `password_hash` equal to a placeholder string such as `demo-hash-1` or `demo-password-hash`. Login with the documented hashing flow always failed. Seed verification only counted users, so it still reported PASS.

**Root cause**
`backend/internal/seed/runner.go` wrote dummy strings into `password_hash` instead of hashing a demo password with the real identity hasher.

**Fix**
- Added `demoCredential()`: uses `SEED_DEMO_PASSWORD` when set; otherwise generates a random password and writes it to a protected file (`SEED_DEMO_CREDENTIALS_FILE`, default `demo_credentials.local`, mode `0600`) instead of committing plaintext.
- Hash the credential once with `identityservice.HashPassword` (argon2id, same as production) and use it for all personas (admin, customers, vendors, agents, pending accounts).
- Changed user upserts to `ON CONFLICT (id) DO UPDATE SET password_hash = ... , email_verified_at = ...` so re-seeding repairs previously-seeded databases.
- Added a verification check that fails if any `@vendorsaathi.demo` account lacks a valid `$argon2id$` hash.
- Added `demo_credentials.local` to `.gitignore`.

**Files**
- `backend/internal/seed/runner.go`
- `.gitignore`

**Verification**
Fresh DB → migrate → `SEED_DEMO_PASSWORD=... seed apply` → `seed verify` (11/11 PASS). Temporary API on `:8081` against the seeded DB:
- `admin@vendorsaathi.demo` → HTTP 200 + access token
- `priya@vendorsaathi.demo` (customer) → 200
- `krishna@vendorsaathi.demo` (vendor) → 200
- `arjun@vendorsaathi.demo` (agent) → 200
Agent token: `/agent/earnings` 200, `/agent/delivery-requests` 200, `/admin/overview` 403.

---

## BUG-04 — First-run language picker flashed on every cold start

**Severity:** Medium (UX; returning users saw a false onboarding gate)
**Surfaces:** Customer app, Vendor/Agent app

**Symptom**
On cold start the language-selection screen rendered while the persisted locale was still loading. `null` meant both "not loaded" and "never chosen", so the gate could not distinguish them.

**Root cause**
`LocaleController extends Notifier<Locale?>` used `null` as the loading sentinel; `_AuthGate` rendered `LanguageSelectionScreen` whenever the value was `null`.

**Fix**
Introduced `LocaleState { bool initialized; Locale? locale; }` in both apps:
- `build()` returns `initialized: false`.
- `initialize()` sets `initialized: true` with the stored locale.
- `_AuthGate` shows a loading view until initialized, then shows the picker only when `locale == null`.
- `appLocaleProvider` now reads `.locale ?? Locale('en')`.

**Files**
- `mobile/customer_app/lib/core/localization/locale_controller.dart`
- `mobile/customer_app/lib/app/app.dart`
- `mobile/vendor_agent_app/lib/core/localization/locale_controller.dart`
- `mobile/vendor_agent_app/lib/app/app.dart`
- `mobile/customer_app/test/features/language_test.dart` (new regression test)

**Verification**
- New test: "does not flash the language picker while the saved locale loads" → PASS.
- Emulator: select language → force-stop → relaunch → goes straight to sign-in (customer) / Dashboard (vendor).
- Full suites: customer 24/24, vendor 111/111.

---

## BUG-05 — Duplicate Riverpod provider instances (customer app)

**Severity:** Medium (latent state-desync risk; extra `http.Client`/`AuthController`)
**Surface:** Customer app

**Symptom**
`lib/core/providers.dart` imported `core/auth/providers.dart` but **redefined** `httpClientProvider`, `tokenStoreProvider`, `preferencesStoreProvider`, `apiClientProvider`, `authRepositoryProvider`, `authControllerProvider`, plus locale/tap providers. Files importing `core/providers.dart` received a *second* set of provider objects distinct from the canonical ones used by `app.dart`.

**Root cause**
Copy-paste provider duplication instead of a single source of truth.

**Fix**
Converted `lib/core/providers.dart` into an export barrel:
```dart
export '.../core/accessibility/tap_to_read_controller.dart';
export '.../core/auth/providers.dart';
export '.../core/localization/locale_controller.dart';
```
The canonical definitions live next to the service they wire.

**Files**
- `mobile/customer_app/lib/core/providers.dart`

**Verification**
`flutter analyze` clean; 24/24 tests pass; cart/discovery/customer-profile/orders providers still resolve `apiClientProvider`.

---

## BUG-06 — Root `.env` contained a stray `[]` line

**Severity:** Medium (broke `source .env`; produced `[]: command not found`)
**Surface:** Developer environment

**Symptom**
Sourcing `.env` for local commands failed at line 77 (`[]`), and downstream commands could not read configuration.

**Root cause**
An accidental `[]` line was inserted into `.env`.

**Fix**
Removed the stray line (line 77). Pre-fix copy saved at `/tmp/opencode/env.backup.pre_fix.20261210_001649` (mode 600).

**Files**
- `.env`

**Verification**
Line 77 now reads `EMAIL_PROVIDER=...`; non-comment shell parse check is clean.

---

## BUG-07 — App identity showed raw package names and default Flutter icon

**Severity:** Low (branding / demo polish)
**Surfaces:** Both Android apps

**Symptom**
Launcher labels were `customer_app` / `vendor_agent_app`, and launcher icons were the default Flutter logo.

**Fix**
- Set labels to `VendorSaathi` and `VendorSaathi Partner`.
- Generated launcher icons at all five densities from the official landing brand mark (`development/landing/public/favicon.svg`) via `rsvg-convert`.

**Files**
- `mobile/customer_app/android/app/src/main/AndroidManifest.xml`
- `mobile/vendor_agent_app/android/app/src/main/AndroidManifest.xml`
- `mobile/customer_app/android/app/src/main/res/mipmap-*/ic_launcher.png`
- `mobile/vendor_agent_app/android/app/src/main/res/mipmap-*/ic_launcher.png`

**Verification**
`aapt2 dump badging` reports `application-label:'VendorSaathi'` and `application-label:'VendorSaathi Partner'`.

---

## BUG-08 — Backend formatting violation

**Severity:** Low (gate failure)
**Surface:** Backend

**Symptom**
`gofmt -l .` flagged `backend/internal/weather/forecast.go`.

**Fix**
`gofmt -w backend/internal/weather/forecast.go`.

**Verification**
`gofmt -l .` → clean.

---

## Non-bugs re-checked (no change required)

- `/api/v1/admin/overview` **is** wrapped in `wrapAuthRole(..., RoleSuperAdmin, ...)` — no authorization gap.
- Admin router `placeholderRoutes` is empty; all 12 nav destinations are implemented — no stub pages.
- `go test ./...` integration packages skip by design when no fresh DB/env var is supplied; all four were executed explicitly against throwaway databases and pass.
