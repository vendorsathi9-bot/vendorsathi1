# VendorSaathi — PLAN-2.3 Vendor Profile and Operating Status Implementation Report

**Review time:** 2026-11-30 (IST)
**Scope:** PLAN-2.3 only — vendor profile, manual Online/Offline status, independent Delivery/Pickup toggles, and backend enforcement of new-order eligibility.
**Authority:** `docs/AGENTS.md`, `docs/IMPLEMENTATION_PLAN.md` §7 PLAN-2.3 (lines 527–535), `docs/PRD.md` §3.5/§3.7/§7.1–7.2, `docs/DATABASE.md` §7.1, `docs/API_SPECIFICATION.md` §5.4, `docs/DECISION_LOG.md`.
**Status:** Implemented and validated. No schema migration was required: `vendors.online_status`, `delivery_enabled` and `pickup_enabled` already exist in `0002_onboarding`.
**Explicitly out of scope (still missing):** PLAN-2.4 catalogue, PLAN-2.5 inventory, PLAN-2.6 Storage asset pipeline, PLAN-2.7 remaining vendor screens. Phase 2 as a whole is **not** complete.

---

## Implemented

### Backend — endpoints

All four routes are authenticated and resolve ownership exclusively from the authenticated principal. No client-supplied vendor or user ID is accepted.

| Method | Path | Purpose |
|---|---|---|
| `GET` | `/api/v1/vendor/profile` | Read own profile (including derived eligibility) |
| `PATCH` | `/api/v1/vendor/profile` | Update the five allowed business/contact/address fields plus optional coordinate pair |
| `PATCH` | `/api/v1/vendor/availability` | Set `status` to `online` or `offline` |
| `PATCH` | `/api/v1/vendor/fulfilment` | Set `delivery_enabled` and `pickup_enabled` independently |

- `backend/internal/httpx/handlers/vendor_operations.go` — request DTOs, required-field checks (both fulfilment booleans must be present), and `{data:{profile}}` responses.
- `backend/internal/httpx/router/router.go` — routes added; `GET`/`PATCH` on `/vendor/profile` share one ServeMux pattern via a new `methods()` dispatcher (Go 1.22+ rejects duplicate patterns). `Allow` header and `405` behaviour preserved for all existing routes.
- `backend/cmd/api/main.go` and `backend/internal/integration/integration_test.go` — wired the new handler into production and test routers.
- `backend/internal/onboarding/repository/repository.go` / `postgres.go` — `FindVendorProfileByOwner`, `UpdateVendorProfile`, `SetVendorAvailability`, `SetVendorFulfilment`. All mutating statements include `approval_status='approved'` in the `WHERE` clause, so a pending/rejected/suspended vendor cannot change operating settings even if a service check is bypassed.

### Backend — derived rule and validation

- `backend/internal/onboarding/domain/domain.go` adds `VendorProfile`, `ProfileUpdate`, `CanAcceptNewOrders`, and `Online`/`Offline` constants.
- **D-015:** `can_accept_new_orders` is computed **only on the server** as `approval_status == approved && online_status == online && (delivery_enabled || pickup_enabled)`. It is returned by `GET /vendor/profile` and all three `PATCH` responses; clients display it verbatim and never recompute it. This governs **new** orders only — existing accepted orders are unaffected when a vendor goes Offline (PRD §7.2).
- `backend/internal/onboarding/service/service.go` — `requireApprovedVendor()` re-reads approval status from the database on every write and returns `403 FORBIDDEN` for pending/rejected/suspended vendors. Validation covers field lengths, phone/email format, coordinate bounds, paired coordinates, and the two allowed availability values. Invalid input returns HTTP 400 `VALIDATION_ERROR` with field errors. Every successful profile/availability/fulfilment change is written to `audit_logs` with truthful before/after values.
- A rejected vendor **can** read their own profile (in-app status visibility per PRD) but receives `403` on every write.

### Shared Vendor & Delivery Agent Flutter app

- `lib/core/network/api_client.dart` — added `patch()` using `http.Client.patch`, reusing existing auth headers, envelope decoding and error mapping.
- `lib/features/vendor_operations/` — new `vendor_profile_model.dart`, `vendor_profile_repository.dart`, `vendor_profile_controller.dart`, `vendor_operating_status_screen.dart`.
  - Real `GET /vendor/profile` load with loading, error + retry, and an explicit non-approved state where all controls are disabled.
  - Manual Online/Offline switch calls `PATCH /vendor/availability`; Delivery and Pickup are independent switches calling `PATCH /vendor/fulfilment` with the complete boolean pair; both may be off.
  - Server-derived `can_accept_new_orders` is displayed with a localized, TalkBack-friendly live region. The Offline explanation states that the shop stays discoverable but cannot accept new orders, while already-accepted orders continue.
  - Shop profile editor restricted to the five allowed fields with onboarding-mirrored validation; controls disabled when not approved or while a write is in flight.
  - Failed writes keep the last known server profile; retry re-issues the exact failed request instead of inventing a local state.
- `lib/features/onboarding/application_models.dart` — `ApprovalStatus.suspended` is now a real enum value; application, vendor and agent screens show an honest suspended notice.
- `lib/features/vendor/vendor_shell.dart` — new **Operating status** tab inserted directly after **Application**. Placeholder tabs remain placeholders and are not claimed as implemented.
- ARB files for `en`, `hi`, `kn` received the same 28 new strings; `flutter gen-l10n` regenerated all localization classes.

### Documentation

- `docs/API_SPECIFICATION.md` §5.4 — documents `can_accept_new_orders`, its exact derivation, the 403 rule, and that the flag applies to new orders only.
- `docs/DECISION_LOG.md` — D-015 recorded as a minor technical decision applying PRD §7.2 and API_SPEC §5.4.

---

## Validation performed (all passed)

### Backend

```
cd backend
test -z "$(gofmt -l .)"
go vet ./...
go test ./...
```

All packages passed. Fresh-database integration test:

```
set -a; . ./.env; set +a
# DROP/CREATE vendorsaathi_onboarding_test on 127.0.0.1:5434
DATABASE_URL="postgres://…/vendorsaathi_onboarding_test?sslmode=disable" \
  go test ./internal/integration -run TestIntegration_FoundationAndOnboarding -count=1 -v
--- PASS: TestIntegration_FoundationAndOnboarding (0.79s)
```

The integration test proves: pending vendor gets 403 on availability; approved vendor starts offline with `can_accept_new_orders=false`; online alone is insufficient; delivery-only and pickup-only each yield `true`; neither mode yields `false`; offline yields `false`; invalid status and half coordinate pairs return 400; profile update persists; suspended vendor gets 403; at least six `vendor.%` audit events recorded.

```
make db-ready            # /run/postgresql:5432 - accepting connections
make migrate-status      # 0001 applied (b2e90d79…), 0002 applied (3c80fe74…)
```

### Live API smoke (local DB, fictional accounts)

Started `go run ./cmd/api` with `.env`; confirmed with curl:

- initial profile: `online=offline delivery=False pickup=False can_accept=False`
- after `PATCH /vendor/availability {"status":"online"}`: `can_accept=False`
- after `PATCH /vendor/fulfilment {"delivery_enabled":true,"pickup_enabled":false}`: `can_accept=True`
- after switching Offline: `can_accept=False`
- invalid status → HTTP 400
- profile `business_name` update → persisted and returned
- server process stopped; no listener remains on port 8080

### Frontend and regression gates

```
# shared Vendor & Agent app
flutter gen-l10n
dart format --output=none --set-exit-if-changed .   # 51 files, 0 changed
flutter analyze                                     # No issues found!
flutter test                                        # All tests passed (+47)
flutter build apk --debug                           # ✓ Built app-debug.apk

# customer app (regression; untouched in this slice)
dart format --output=none --set-exit-if-changed .   # 29 files, 0 changed
flutter analyze                                     # No issues found!
flutter test                                        # All tests passed (+14)
flutter build apk --debug                           # ✓ Built app-debug.apk

# Admin web (regression)
npm test          # 4 files / 16 tests + 1 server route test passed
npm run build     # tsc --noEmit && vite build passed

# Landing and Compose (regression)
make landing-build                                  # tsc --noEmit && vite build passed
docker compose --env-file .env config --quiet       # passed
```

New Flutter tests cover profile load success, load failure + retry, availability PATCH updating eligibility, independent fulfilment toggles, profile editor validation, and 403 handling with retry.

---

## Caveats and known limitations

1. **Phase 2 is still incomplete.** PLAN-2.4 (categories/catalogue), 2.5 (inventory), 2.6 (Storage asset pipeline) and 2.7 (remaining vendor screens) are still missing. This report certifies PLAN-2.3 only.
2. **No checkout enforcement yet.** `can_accept_new_orders` is available to clients but no order-placement endpoint exists in this phase, so no server-side order acceptance flow consumes it yet. PLAN-3/order slices must use this flag rather than reimplementing eligibility.
3. **No provider credentials.** Supabase Storage, Razorpay, Google OAuth, OSRM, OpenWeather, Groq and transactional email remain unconfigured/fail-closed. Nothing in this slice depends on them.
4. **No Git repository.** Root is not a Git repo, so no commit, diff or push was possible; all changes remain uncommitted.
5. **Human visual verification still required** for the 40 preserved `product_images/` WebP assets and on-device TalkBack review of the new Flutter tab. Automated tests do not substitute for that.
6. Flutter tests use `MockClient`; the live API smoke was performed separately with curl. The two were not combined into an end-to-end device test.

## Next step

Only on explicit owner instruction: PLAN-2.4 — platform-defined categories and vendor product catalogue. Do not start inventory, payments, delivery, or assistant slices without instruction.
