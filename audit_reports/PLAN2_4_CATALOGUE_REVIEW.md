# VendorSaathi — PLAN-2.4 Catalogue and Categories Implementation Report

**Review time:** 2026-11-30 (IST)
**Scope:** PLAN-2.4 only — global Super Admin categories, Vendor product catalogue, optional variants, one product image, server-derived orderability and fail-closed product upload.
**Authority:** `docs/AGENTS.md`, `docs/IMPLEMENTATION_PLAN.md` §7 PLAN-2.4, `docs/PRD.md`, `docs/DATABASE.md` §5.4/§8.3/§9.2/§10/§11.2, `docs/API_SPECIFICATION.md` §5.6/§10, `docs/DECISION_LOG.md` D-016–D-019.
**Status:** Implemented end-to-end and validated. All quality gates passed on the final tree.
**Explicitly still missing:** PLAN-2.5 inventory, PLAN-2.6 Storage asset pipeline, PLAN-2.7 remaining Vendor screens, and all later slices. Phase 2 as a whole is **not** complete.

---

## Implemented

### Backend — schema and domain

- `backend/internal/migrations/sql/0003_catalogue.up.sql` creates `categories`, `products`, `product_variants` and `order_items`.
  - Categories are global and Super Admin-managed only; deactivation is `active=FALSE`, never a destructive delete.
  - `products` has one nullable `image_key`, product-level `stock_quantity` and a database check `reserved_quantity <= stock_quantity`. There is no per-variant stock.
  - Variants are optional rows with their own price; `DELETE` disables them (`active=FALSE`) to preserve historical references.
  - `order_items` contains all immutable snapshot columns and product/variant/vendor FKs now. The authoritative `order_id → orders(id)` FK is deliberately deferred to the order migration because `orders` does not exist yet.
- `backend/internal/catalogue/domain/domain.go` — fixed-point `Money`, category/product/variant models, and `IsOrderable` derivation. `domain_test.go` covers money parsing and every orderability branch.
- `backend/internal/catalogue/repository/postgres.go` — ownership-scoped queries, soft-delete visibility, server-side `orderable` derivation from joins (approval, online, active category, manual availability, positive available stock), and snapshot helpers.

### Backend — endpoints and rules

| Method | Path | Purpose |
|---|---|---|
| `GET` | `/api/v1/categories` | Public active-category list |
| `GET` | `/api/v1/vendors/{vendor_id}/products` | Public approved-vendor browse |
| `GET` | `/api/v1/products/{id}` | Public product detail |
| `GET` | `/api/v1/admin/categories` | Super Admin category list |
| `POST`/`PATCH`/`DELETE` | `/api/v1/admin/categories[/{}]` | Create / update / deactivate category |
| `GET`/`POST` | `/api/v1/vendor/products` | Own list / create product |
| `GET`/`PATCH`/`DELETE` | `/api/v1/vendor/products/{id}` | Own detail / update / soft-delete |
| `PATCH` | `/api/v1/vendor/products/{id}/availability` | Manual availability |
| `PATCH` | `/api/v1/vendor/products/{id}/stock` | Physical stock (cannot go below reserved) |
| `POST` | `/api/v1/vendor/products/{id}/variants` | Add variant (201 with refreshed product) |
| `PATCH`/`DELETE` | `/api/v1/vendor/products/{id}/variants/{variant_id}` | Update / disable variant |
| `POST` | `/api/v1/vendor/products/image-upload` | One multipart image (`image` field), 5 MiB cap |

- `backend/internal/httpx/handlers/catalogue.go` — strict request DTOs (unknown fields rejected), explicit null handling for optional strings, byte-bounded multipart parsing, content-type detection, and standard envelope responses.
- `backend/internal/httpx/router/router.go` and `backend/cmd/api/main.go` — routes, `adminOnly` Super Admin wrapper, catalogue service and fail-closed product storage wiring.
- Every catalogue **mutation** re-reads approval status server-side and returns 403 `FORBIDDEN` for a pending/rejected/suspended Vendor. Ownership is resolved from the authenticated principal; cross-vendor access returns 404 `NOT_FOUND`. Vendor-owned reads remain available to a non-approved account so it can inspect its own catalogue (consistent with the PLAN-2.3 profile rule).
- Product image keys are server-issued `products/<vendor-id>/<hex>.<ext>` keys recorded in `document_uploads` with `purpose='product_image'`. Arbitrary URLs, client filenames and unconsumed keys owned by another user are rejected with 400 `VALIDATION_ERROR`. Without Supabase Storage credentials and a dedicated bucket the upload endpoint returns 503 `SERVICE_UNAVAILABLE`; no key or fake success is invented.
- Soft-deleted products remain in the vendor's own list with `soft_deleted_at`, disappear from public reads, and cannot be mutated again.

### Shared Vendor & Delivery Agent Flutter app

- `lib/features/catalogue/` — models, validators, repository and Riverpod controller. All I/O goes through the existing authenticated `ApiClient`; money stays as the server's fixed-point strings; retry stores the exact failed operation.
- `lib/features/catalogue/vendor_products_screen.dart` and `lib/features/vendor/vendor_shell.dart` — the real **Products** tab replaces the placeholder. It renders list/loading/error/empty/success/disabled states, approval gating, product create/edit/availability/stock/soft-delete, variant add/edit/disable, and local-file image upload with an honest 503 message.
- `lib/core/network/api_client.dart` — added `delete()` and multipart `uploadBytes()` reusing existing auth, envelope and error handling.
- ARB files for `en`, `hi`, `kn` received the same new strings; localization classes regenerated. TalkBack-friendly semantics and live regions are used for feedback.

### Admin web

- `admin_web/src/features/catalogue/CategoriesPage.tsx` — real Super Admin categories screen with load/retry/malformed-response/empty states, validated create and edit forms, confirm-gated deactivation, busy disabling, and localized `role="status"` / `role="alert"` regions.
- `admin_web/src/app/router.tsx` — protected `/admin/categories` route; `AdminLayout.tsx` — implemented Categories nav item.
- `admin_web/src/localization/translations.ts` — the missing Hindi `categories.*` strings were added so en/kn/hi key parity is complete. (English and Kannada keys already existed.)
- `admin_web/tests/CategoriesPage.test.tsx` — 8 tests. API authorization remains enforced by Go; the frontend route guard is not treated as a security boundary.

### Documentation and decisions

- `docs/API_SPECIFICATION.md` §5.6 — all catalogue routes, exact request/response envelopes, availability body `{ "available": bool }`, 201 variant create, 409 duplicate conflicts, strict JSON, read-vs-mutation approval rule, 503 upload failure and the `orderable` JSON field.
- `docs/DATABASE.md` — implementation notes for `document_uploads`, `categories`, `products`, `product_variants`, `order_items` and the migration grouping.
- `docs/DECISION_LOG.md` — D-016 (global categories / one image / shared stock / no per-variant stock), D-017 (separate fail-closed product bucket and key ledger), D-018 (deferred `order_id` FK), D-019 (soft-delete visibility).

---

## Files changed

**Created:** `0003_catalogue.up.sql`; `backend/internal/catalogue/**`; `admin_web/src/features/catalogue/CategoriesPage.tsx`; `admin_web/tests/CategoriesPage.test.tsx`; `mobile/vendor_agent_app/lib/features/catalogue/**`; `mobile/vendor_agent_app/test/core/api_client_delete_test.dart`; `mobile/vendor_agent_app/test/features/catalogue_controller_test.dart`; `mobile/vendor_agent_app/test/features/vendor_products_screen_test.dart`; this report.

**Modified:** `backend/internal/httpx/handlers/catalogue.go`, `backend/internal/httpx/router/router.go`, `backend/cmd/api/main.go`, `backend/internal/integration/integration_test.go`; `admin_web/src/app/router.tsx`, `admin_web/src/components/layout/AdminLayout.tsx`, `admin_web/src/localization/translations.ts`; `mobile/vendor_agent_app/lib/core/network/api_client.dart`, `mobile/vendor_agent_app/lib/features/vendor/vendor_shell.dart`, `mobile/vendor_agent_app/lib/l10n/app_{en,hi,kn}.arb` and generated `app_localizations*.dart`; `docs/API_SPECIFICATION.md`, `docs/DATABASE.md`, `docs/DECISION_LOG.md`.

**Deleted:** none. In particular, all 40 files in `product_images/` and the whole `development/landing/` tree were left untouched.

---

## Database and migrations

- Migration `0003_catalogue` applied with the existing Go runner. Computed checksum: `c494452223df12805378acd7c02b1217fe65cb1955d378cf74795518285a778d`.
- `make migrate-status` on `vendorsaathi_phase1`: 0001, 0002 and 0003 all applied with no drift.
- `vendorsaathi_phase1_cli`: 0002 and 0003 were pending and were applied; final status shows all three applied with no drift. Pre-existing `admin@example.test` user preserved.
- Fresh-database integration run used a disposable `vendorsaathi_catalogue_test` database on the existing `127.0.0.1:5434` container; no second PostgreSQL container was created.
- No backfill was required. No destructive migration was run.

---

## API and integration changes

- Routes listed above. No order, cart, payment, delivery or assistant endpoint was added.
- Provider configuration names used (no values recorded): `SUPABASE_URL`, `SUPABASE_SERVICE_KEY`, `SUPABASE_STORAGE_PRODUCT_BUCKET` (`product-images`). Product storage is fail-closed until all are present.
- Razorpay, Google OAuth, OSRM, OpenWeather, Groq and transactional email remain unconfigured/fail-closed and were not touched by this slice.

---

## Validation performed (all passed on the final tree)

### Backend

```
cd backend
gofmt -l .                         # empty
go vet ./...                       # passed
go test ./... -count=1             # all packages passed
```

Fresh-DB integration:

```
drop/create vendorsaathi_catalogue_test
DATABASE_URL=…/vendorsaathi_catalogue_test \
  go test ./internal/integration -run TestIntegration_FoundationAndOnboarding -v -count=1
--- PASS: TestIntegration_FoundationAndOnboarding (0.73s)
```

The integration test covers migration order/status, pending-vendor mutation denial, category CRUD and deactivation, product create/update/stock/availability/soft-delete, image-key validation with storage disabled, variant add/update/disable, cross-vendor denial, public visibility and audit events.

### Live API smoke (local `vendorsaathi_phase1`, fictional accounts)

Real API binary started with `.env`; 33/33 curl/HTTP checks passed: admin auth, category create/duplicate-conflict/invalid-slug/patch/deactivate, active-only public list, vendor registration/application/approval, online + delivery toggles, product create, derived `orderable`, stock, availability, variant 201/200/200, fail-closed 503 upload, unissued key rejection, public browse, cross-vendor read/write denial, soft delete and owner-only visibility of deleted rows. Server stopped afterwards; no listener left on port 8080.

### Frontend and regression gates

```
# shared Vendor & Agent app
flutter gen-l10n
dart format --output=none --set-exit-if-changed .   # 59 files, 0 changed
flutter analyze                                     # No issues found!
flutter test --timeout 60s                          # 72/72 passed
flutter build apk --debug                           # ✓ Built app-debug.apk

# Admin web
npm test                                            # 5 files / 24 tests + server route test passed
npm run build                                       # tsc --noEmit && vite build passed

# Customer app (regression; untouched in this slice)
dart format --output=none --set-exit-if-changed .   # 29 files, 0 changed
flutter analyze                                     # No issues found!
flutter test --timeout 60s                          # 14/14 passed
flutter build apk --debug                           # ✓ Built app-debug.apk

# Landing and Compose (regression)
make landing-build                                  # tsc --noEmit && vite build passed
docker compose --env-file .env config --quiet       # passed
```

A transient failure was observed in an earlier Flutter run that had compiled a stale test snapshot while a parallel worker was still editing that file. The final file was re-run from scratch three times (including after the last fixture correction) and passed all 72 tests each time; the stale run is not counted as a final result.

---

## Security and regression

- Admin category routes require `super_admin` in Go (`adminOnly` wrapper); the React route is not relied upon for authorization.
- Vendor ownership and approval are checked server-side on every mutation; cross-vendor reads and writes were verified as denied in both integration tests and live smoke.
- Upload keys are server-issued and single-use; arbitrary keys and the disabled-storage path were verified. No client filename is trusted.
- No secrets were written into tracked source; smoke credentials existed only in shell environment variables and were not added to `.env` or documentation.
- Landing page, customer app, Compose config and all 40 owner-supplied images were regression-checked/preserved.

---

## Outstanding items

1. **Phase 2 remains incomplete.** PLAN-2.5, 2.6 and 2.7 and all later slices are still missing. This report certifies PLAN-2.4 only.
2. **No checkout consumer yet.** `orderable` / `can_accept_new_orders` are server-derived and returned to clients, but no order-placement endpoint exists yet. The order slice must recheck them from current server state and must not trust cached client values.
3. **No real provider credentials.** Supabase Storage, Razorpay, Google OAuth, OSRM, OpenWeather, Groq and email remain fail-closed. Byte-content detection for real WebP/JPEG/PNG uploads was not exercised against a live bucket because no bucket is configured; the 503 failure path was exercised instead.
4. **Human verification still required** for the 40 preserved WebP assets and on-device TalkBack review of the new Products tab. Automated tests do not substitute for that.
5. **No Git repository.** The project root is not a Git repo, so `git status`, `git diff`, commit and push were unavailable; all changes remain uncommitted and no history was rewritten.
6. **Image upload UI** takes a local file path rather than using `image_picker`; `image_picker` is not currently a dependency and the pubspec was deliberately left unchanged.
7. **Local smoke data** (fictional categories, vendor and products) was created in the local phase1 database. No production or hosted database was touched.

---

## Next task

Only on explicit owner instruction: PLAN-2.5 — inventory/stock movement and low-level stock rules. Do not start order, payment, delivery, assistant, or demo-seeding work without instruction.
