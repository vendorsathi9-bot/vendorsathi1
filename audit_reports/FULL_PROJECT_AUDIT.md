# VendorSaathi — Full Project Audit

**Date:** 2026-12-10
**Auditor:** OpenCode (Big Pickle)
**Scope:** Go backend, Customer Flutter app, Vendor/Agent Flutter app, React admin web, preserved landing page, PostgreSQL data layer.
**Reference plan:** `docs/IMPLEMENTATION_PLAN.md` (phases 0–9).

---

## 1. Executive summary

The project builds and runs end to end against the live local stack:

- Backend: `gofmt`, `go vet`, `go build`, and all unit tests pass; all four backend integration suites pass against fresh databases.
- Customer app: `flutter analyze` clean, 24/24 tests pass, release APK builds and logs in on the Android emulator.
- Vendor/Agent app: `flutter analyze` clean, 111/111 tests pass, release APK builds and logs in on the Android emulator.
- Admin web: 32/32 tests pass and the production build succeeds.
- Landing page: production build succeeds (preserved).
- Demo seed: 16 stages apply cleanly on a fresh database and all 11 verification checks pass.

This session fixed several **real** defects that were previously masked (see `BUG_FIX_REPORT.md`), most importantly:

1. Release APKs could not reach the local HTTP API (missing `INTERNET` permission on the customer app and no cleartext policy on either app).
2. The Phase 1 integration test inserted `order_items` for non-existent orders (FK violation) and only ran/skipped silently.
3. Demo seed personas had placeholder password strings instead of real hashes, so **no demo account could log in**.
4. Both Flutter apps flashed the first-run language picker on every cold start while the saved locale was still loading.
5. The customer app defined **two independent Riverpod provider sets**, creating a second `ApiClient`/`AuthController` instance.
6. The root `.env` contained a stray `[]` line that broke shell sourcing.

Remaining non-code blockers are tracked in `REMAINING_BLOCKERS.md`.

---

## 2. Architecture inventory

| Surface | Location | Technology | Status |
|---|---|---|---|
| Backend API | `backend/` | Go, `net/http`, pgx | Healthy |
| Customer app | `mobile/customer_app/` | Flutter / Riverpod | Healthy |
| Vendor + Delivery Agent app | `mobile/vendor_agent_app/` | Flutter / Riverpod (two role shells) | Healthy |
| Admin web | `admin_web/` | React + TypeScript + Vite | Healthy |
| Landing page | `development/landing/` | React + Vite (preserved) | Builds |
| Database | PostgreSQL (`vendorsaathi-dev-postgres`, `127.0.0.1:5434`) | 22 forward migrations | Healthy |
| Demo dataset | `backend/internal/seed`, `cmd/seed` | Go seed runner | Healthy |

Backend surface: **74 Go packages** (`go list ./...`), **32 with tests**, **135 HTTP route registrations** in `backend/internal/httpx/router/router.go`.

Database: **22 forward migration files** (`0001`–`0019`, with parallel numbering for phase-scoped migrations). A fresh database applies all of them cleanly.

---

## 3. Verification matrix (commands actually run)

| Gate | Command | Result |
|---|---|---|
| Go format | `gofmt -l .` | clean |
| Go vet | `GOFLAGS=-buildvcs=false go vet ./...` | clean |
| Go build | `GOFLAGS=-buildvcs=false go build ./...` | clean |
| Go unit tests | `GOFLAGS=-buildvcs=false go test ./...` | 32 packages `ok`, 0 failures |
| Integration: foundation | `-run '^TestIntegration_FoundationAndOnboarding$'` on fresh DB | PASS |
| Integration: Phase 3 | `-run '^TestPhase3DiscoveryAndQuote$'` on fresh DB | PASS |
| Integration: Phase 4 | `-run '^TestPhase4OrderLifecycleAndUdhaar$'` on fresh DB | PASS |
| Integration: assistant | `-run '^TestAssistantConfirmationIsolationExpiryAndIdempotency$'` on fresh DB | PASS |
| Seed apply | `APP_ENV=demo go run ./cmd/seed -command=apply` | 16 stages OK |
| Seed verify | `APP_ENV=demo go run ./cmd/seed -command=verify` | 11/11 PASS |
| Customer analyze | `flutter analyze` | No issues |
| Customer tests | `flutter test` | 24/24 pass |
| Customer build | `flutter build apk --release --dart-define=...` | 59.4 MB APK |
| Vendor analyze | `flutter analyze` | No issues |
| Vendor tests | `flutter test` | 111/111 pass |
| Vendor build | `flutter build apk --release --dart-define=...` | 62.6 MB APK |
| Admin tests | `npm test` | 32/32 pass (8 files) |
| Admin build | `npm run build` | success |
| Landing build | `npm run build` | success |

> `-buildvcs=false` is required because the repository root is **not a valid git repository** (`.git/` contains only an empty `info/`). This is an environment constraint, not a code defect.

---

## 4. Device / end-to-end verification (Android emulator)

Environment: `emulator-5554`, API at `http://10.0.2.2:8080/api/v1`, release APKs.

| Scenario | Evidence | Result |
|---|---|---|
| Customer login (`cust@example.com`) | UI dump shows Home/Search/Orders/Account tabs + live vendor/product data | PASS |
| Vendor login (`smoke-vendor-2@example.test`) | UI dump shows Dashboard/Orders/Products/Udhaar/More tabs | PASS |
| Customer cold restart | Language picker is skipped after a persisted selection; goes straight to sign-in | PASS |
| Vendor cold restart | Goes straight to Dashboard (session + locale persisted) | PASS |
| Launcher identity | `aapt2 dump badging` shows `VendorSaathi` and `VendorSaathi Partner`; brand icons generated | PASS |
| Agent RBAC | Temporary API: agent token → `/agent/earnings` 200, `/agent/delivery-requests` 200, `/admin/overview` 403 | PASS |
| Vendor RBAC | Vendor token → `/vendor/reports/overview` 200, `/admin/overview` 403 | PASS |
| Seeded persona login | Temporary seeded API: admin/customer/vendor/agent demo accounts all returned HTTP 200 with access token | PASS |

The agent role itself is covered by `mobile/vendor_agent_app/test/features/role_routing_test.dart` ("delivery_agent only account never sees the vendor shell", "both roles show a switcher").

---

## 5. Findings summary

### Fixed this session
- Release networking (INTERNET + scoped cleartext).
- Integration test referential-integrity bug.
- Non-loginable demo seed accounts.
- Locale picker flash / incorrect first-run gating.
- Duplicate provider instances in the customer app.
- Stray `.env` line.
- App launcher labels and icons.

### Open (non-code / configuration / known limitations)
- Root `.env` `DATABASE_URL` points at an unreachable/malformed Supabase pooler; the live API is started with a local-DB override.
- `RAZORPAY_WEBHOOK_SECRET` and Google OAuth credentials are empty (features fail closed).
- Voice-assistant benchmark is below target for benchmark-contract reasons (see `PHASE8_VOICE_BENCHMARK_DIAGNOSIS.md`); safety gates are clean.
- No git repository; pre-audit backup did not include `mobile/` or `admin_web/` (supplementary snapshot created).

See `REMAINING_BLOCKERS.md` for owners and recommended actions.

---

## 6. Repository / backup state

- No usable git history (not a repo).
- Pre-audit backup: `local_backups/pre_audit_20261210_000948` (backend, docs, root artifacts).
- Supplementary session snapshot: `local_backups/audit_session_20261210_003316` (customer/vendor `lib`, `test`, `android`; admin `src`; `.env` copy with mode 600).
- `.env` pre-fix copy: `/tmp/opencode/env.backup.pre_fix.20261210_001649` (mode 600).

---

## 7. Conclusion

The application surfaces are functional, buildable, and test-covered, and both mobile apps authenticate against the live backend on the emulator. The session removed the highest-impact defects (release networking, demo login, integration coverage, startup gating, provider duplication). The remaining items are configuration/environment and a documented assistant-benchmark contract issue — not application regressions.
