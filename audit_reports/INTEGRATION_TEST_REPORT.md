# VendorSaathi — Integration Test Report

**Date:** 2026-12-10
**Environment:** Linux, Go toolchain, Flutter 3.47.9 / Dart 3.13.7, Node/Vite, Android emulator `emulator-5554`.
**Database:** Docker `vendorsaathi-dev-postgres` (`127.0.0.1:5434`), user `vendorsaathi_dev`.
**Live API:** `http://127.0.0.1:8080` (healthy). **Admin web:** `http://127.0.0.1:3000` (HTTP 200).

All integration databases below are **throwaway** databases created and dropped per run; the live data was never modified.

---

## 1. Backend gates

```
gofmt -l .                                  → (no output) clean
GOFLAGS=-buildvcs=false go vet ./...        → clean
GOFLAGS=-buildvcs=false go build ./...      → clean
GOFLAGS=-buildvcs=false go test ./...       → 32 packages ok, 0 failures
```

`-buildvcs=false` is required because the root is not a valid git repository.

---

## 2. Backend integration suites (fresh DB per suite)

Each suite was run against its own newly created database, then the database was dropped.

| Suite | Env var | Database | Result |
|---|---|---|---|
| `TestIntegration_FoundationAndOnboarding` | `DATABASE_URL` | `vendorsaathi_audit_p1` | **PASS** (~1.0s) |
| `TestPhase3DiscoveryAndQuote` | `PHASE3_TEST_DATABASE_URL` | `vendorsaathi_audit_p3` | **PASS** (~0.41s) |
| `TestPhase4OrderLifecycleAndUdhaar` | `PHASE4_TEST_DATABASE_URL` | `vendorsaathi_audit_p4` | **PASS** (~0.47s) |
| `TestAssistantConfirmationIsolationExpiryAndIdempotency` | `PHASE8_TEST_DATABASE_URL` | `vendorsaathi_audit_pa` | **PASS** (~0.44s) |

Command pattern:
```bash
DATABASE_URL="postgresql://vendorsaathi_dev:***@127.0.0.1:5434/<db>?sslmode=disable" \
  go test -buildvcs=false -count=1 -run '^<SuiteName>$' ./internal/integration/
```

The foundation suite initially failed with an `order_items` foreign-key violation; the test now creates valid parent orders before inserting items (see `BUG_FIX_REPORT.md` BUG-02). All four suites then pass.

---

## 3. Demo dataset (PLAN-9.5)

Fresh DB → apply migrations (22 forward migrations) → seed.

```
[seed] users... OK
[seed] config... OK
[seed] service_areas... OK
[seed] categories... OK
[seed] vendors... OK
[seed] agents... OK
[seed] products... OK
[seed] orders... OK
[seed] inventory... OK
[seed] payments... OK
[seed] delivery... OK
[seed] udhaar... OK
[seed] finance... OK
[seed] reviews... OK
[seed] audit... OK
[seed] assistant... OK
[seed] registered vendorsaathi_judge_demo v2

[verify]
PASS environment   PASS identity    PASS catalogue   PASS orders
PASS inventory     PASS payments    PASS delivery    PASS udhaar
PASS finance       PASS reviews     PASS privacy
[verify] All checks passed
```

Demo credentials: seeded from `SEED_DEMO_PASSWORD` (or a generated password written to `demo_credentials.local`, mode 600). Seeded persona logins were validated against a temporary API instance (see §5).

---

## 4. Frontend test/build results

### Customer app (`mobile/customer_app`)
```
flutter analyze  → No issues found
flutter test     → +24: All tests passed!
flutter build apk --release → app-release.apk (59.4 MB)
```

### Vendor/Agent app (`mobile/vendor_agent_app`)
```
flutter analyze  → No issues found
flutter test     → +111: All tests passed!
flutter build apk --release → app-release.apk (62.6 MB)
```

### Admin web (`admin_web`)
```
npm test      → Test Files 8 passed (8); Tests 32 passed (32)
npm run build → ✓ built in 1.05s (dist/assets/index-*.js 288.86 kB)
```

### Landing page (`development/landing`)
```
npm run build → ✓ built in 2.20s
```

`dart format` was applied to both Flutter apps; `dart format -o none --set-exit-if-changed` is clean afterwards.

---

## 5. End-to-end device verification (emulator)

API base URL baked at build time: `http://10.0.2.2:8080/api/v1`.

| Step | Observation | Result |
|---|---|---|
| Customer launch (first install) | Language picker shown | expected |
| Customer: choose language → sign in `cust@example.com` | 4-tab Home (Home / Explore / Orders / Profile) with live "Catalogue Smoke Shop" data | PASS |
| Customer: force-stop → relaunch | Straight to sign-in; picker **not** shown | PASS |
| Vendor: choose language → sign in `smoke-vendor-2@example.test` | 5-tab Dashboard (Dashboard / Orders / Products / Udhaar / More) | PASS |
| Vendor: force-stop → relaunch | Straight to Dashboard (session + locale persisted) | PASS |
| Launcher labels | `VendorSaathi`, `VendorSaathi Partner` | PASS |

### RBAC probes (temporary API on `:8081`, seeded demo DB)

| Request | Token | Status |
|---|---|---|
| `GET /api/v1/agent/earnings` | agent | 200 |
| `GET /api/v1/agent/delivery-requests` | agent | 200 |
| `GET /api/v1/admin/overview` | agent | 403 |
| `GET /api/v1/vendor/reports/overview` | vendor | 200 |
| `GET /api/v1/admin/overview` | vendor | 403 |

### Seeded persona login (temporary API on `:8081`)

| Persona | Email | Result |
|---|---|---|
| Super admin | `admin@vendorsaathi.demo` | HTTP 200, access token |
| Customer | `priya@vendorsaathi.demo` | HTTP 200, access token |
| Vendor | `krishna@vendorsaathi.demo` | HTTP 200, access token |
| Agent | `arjun@vendorsaathi.demo` | HTTP 200, access token |

The temporary API and seeded DB were stopped/dropped after verification.

---

## 6. Migration status

- **22** forward migration files under `backend/internal/migrations/sql/`.
- A fresh database applies all of them successfully (`migrate up`).
- Live dev database (`vendorsaathi_phase1`) reports its applied migrations in `schema_migrations` with matching checksums.

---

## 7. Known test limitations

- Integration suites require a **fresh** database; they intentionally skip against populated databases to avoid touching real data.
- Load/performance testing (PLAN-9.4) was not performed this session.
- Accessibility checks were exercised on a single emulator; a full device/OS matrix was not re-run.
- Voice-assistant benchmark was not re-run; see `PHASE8_VOICE_BENCHMARK_DIAGNOSIS.md` for measured results and root causes.
