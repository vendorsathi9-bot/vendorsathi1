# VendorSaathi — PLAN-2.6 Storage Asset Pipeline Implementation Report

**Review time:** 2026-11-30 (IST)
**Scope:** PLAN-2.6 only — supplied-asset inventory, bucket rules, validation, publication pipeline, metadata persistence and runtime URLs.
**Authority:** `docs/AGENTS.md`, `docs/IMPLEMENTATION_PLAN.md` §7 PLAN-2.6, `docs/IMAGE.md` §4/§7/§8.4, `docs/INTEGRATIONS.md` §7, `docs/DEMO_DATA_v2.1.md` §17, `docs/DECISION_LOG.md` D-021.
**Status:** Pipeline implemented and locally validated. **Live upload of the 40 supplied assets was not performed** because no Supabase Storage credentials are configured; the pipeline is fail-closed and was exercised only in dry-run mode.

---

## Implemented

### Asset inventory and mapping

- Generated `assets-manifest.json` from the actual 40 files in `product_images/` (the owner-supplied plural directory; `IMAGE.md`'s singular `product_image/` naming contract was preserved and not renamed).
- Every entry records exact filename, asset class, label, purpose, mapping, MIME type, decoded dimensions, byte size, SHA-256 checksum and deterministic public object key.
- Verified dimensions against the `IMAGE.md` §4 contract: 4 hero assets at 1920×1080, 4 vendor assets at 1500×1000, and 32 category/product/illustration assets at 1024×1024.
- Generated `docs/ASSET_MAPPING.md` with the class-to-bucket rules and a per-file mapping table. Full checksums remain in the machine-readable manifest.

### Bucket rules and storage classes

- Public product assets: `hero`, `category`, `product`, `vendor`, `illustration` → `SUPABASE_STORAGE_PRODUCT_BUCKET` (default `product-images`) under `supplied/<class>/`.
- Vendor-uploaded product images remain under server-issued `products/<vendor-uuid>/` keys in the same public bucket.
- Agent licence documents remain in the separate `agent-licences-private` bucket under `agent-licences/` and are never published, listed in the manifest or resolvable as public URLs.
- The CLI refuses to run if the configured product bucket equals the private agent bucket.

### Validation

- New `internal/images` decodes JPEG, PNG and WebP (VP8, VP8L and VP8X) dimensions from headers without a new dependency and without decoding pixel data.
- `internal/assets` validates the manifest schema, allowed classes, exact filename/prefix, safe object key, content type, contract dimensions, size bounds and checksum. `LoadAssetFile` re-verifies the real file's WebP signature, chunk type, dimensions, byte size and SHA-256 before publication.
- Vendor image upload now rejects unreadable headers and canvases over 4096×4096 or 16 megapixels with `400 VALIDATION_ERROR / INVALID_DIMENSIONS`.
- `image_key` input is now checked structurally: only server-shaped public `products/<uuid>/<file>.<ext>` keys pass; parent segments, absolute paths, percent escapes, private prefixes and client filenames are rejected before the ledger ownership check.
- Fixed the Supabase adapter's object path construction so directory separators in generated keys are preserved as path segments (previously `%2F` escaped), while each segment remains encoded. Vendor uploads still use `x-upsert: false`; only the controlled asset pipeline uses `x-upsert: true`.

### Publication pipeline

- Added `backend/cmd/assetsync`:
  - `-dry-run` validates all manifest files with no credentials, no network and no database writes.
  - Normal mode requires Supabase URL, service-role key and product bucket from `config.Load()`; otherwise it exits before touching storage or the database.
  - Uploads each validated asset with an idempotent overwrite and upserts `storage_assets` metadata in PostgreSQL.
- Added `internal/assets` `ObjectStore` and `MetadataRepository` interfaces; the existing Supabase adapter and a new Postgres repository satisfy them. No HTTP endpoint was added for asset publication.

### Runtime URL delivery

- Added `internal/storageurls.Resolver`, which derives `image_url` from a stored object key only when Supabase URL and public product bucket are configured and the key matches a recognised public shape.
- `Product` responses now include `image_url` (null when unavailable). The resolver is injected through `repository.NewPostgres(db).WithImageURLResolver(...)` and applied centrally in product grouping, so all vendor and public reads are consistent.
- The resolver explicitly refuses private licence keys, traversal, absolute paths, percent escapes and arbitrary filenames. Wired into `cmd/api` and the fresh-DB integration harness.

### Database

- Added `0005_storage_assets.up.sql` with the `storage_assets` metadata table: class, source filename, unique object key, bucket, public-only storage class, content type, byte size, width, height, sha256, purpose, mapping and timestamps.

### Tests

- `internal/images/images_test.go`: VP8/VP8L/VP8X and JPEG/PNG dimension decoding, invalid content rejection.
- `internal/assets/assets_test.go`: manifest validation cases, fail-closed sync without store/bucket, idempotent rerun, provider/metadata failure propagation, tampered-file rejection.
- `internal/onboarding/storage/storage_test.go`: object path preservation, `x-upsert` distinction, disabled adapter fail-closed.
- `internal/storageurls/urls_test.go`: valid public keys, private/unsafe key refusal, unconfigured resolver.
- `internal/integration/integration_test.go`: runtime `image_url` assertion, traversal `image_key` rejection, idempotent `storage_assets` metadata persistence, no private-bucket metadata.

---

## Files changed

**Created:** `assets-manifest.json`; `docs/ASSET_MAPPING.md`; `backend/cmd/assetsync/main.go`; `backend/internal/assets/manifest.go`, `sync.go`, `postgres.go`, `assets_test.go`; `backend/internal/images/images.go`, `images_test.go`; `backend/internal/storageurls/urls.go`, `urls_test.go`; `backend/internal/onboarding/storage/storage_test.go`; `backend/internal/migrations/sql/0005_storage_assets.up.sql`; this report.

**Modified:** `backend/internal/onboarding/storage/storage.go` (object path + overwrite); `backend/internal/catalogue/domain/domain.go` (`ImageURL`); `backend/internal/catalogue/repository/postgres.go` (resolver injection); `backend/internal/catalogue/service/service.go` (dimension and key validation); `backend/cmd/api/main.go` (resolver wiring); `backend/internal/integration/integration_test.go`; `docs/API_SPECIFICATION.md`, `docs/DATABASE.md`, `docs/IMAGE.md`, `docs/INTEGRATIONS.md`, `docs/DECISION_LOG.md` (D-021), `docs/TESTING.md`.

**Deleted:** none. No files in `product_images/`, `development/landing/` or either Flutter app were modified or removed.

---

## Database and migrations

- Migration `0005_storage_assets` applied via the existing Go runner. Checksum: `9a0bb0f054297ca2ffe081e7630e0825155c01c00b2cb2f6d06a15d8a678f0c5`.
- `vendorsaathi_phase1` and `vendorsaathi_phase1_cli`: migrations 0001–0005 all applied, no drift.
- Fresh-database integration used disposable `vendorsaathi_storage_test` on the existing `127.0.0.1:5434` container. No second PostgreSQL container was created.
- No backfill is required: `storage_assets` is written only by the explicit offline pipeline. No already-applied migration was edited.

---

## API and integration changes

- **No new HTTP endpoint.** Asset publication is an offline CLI; `image_url` is an additive field on product responses.
- No environment variable name was added. Existing variables used: `SUPABASE_URL`, `SUPABASE_SERVICE_ROLE_KEY`, `SUPABASE_STORAGE_PRODUCT_BUCKET`, `SUPABASE_STORAGE_AGENT_BUCKET`, `DATABASE_URL`. No values were written into repo files.
- Supabase Storage, Razorpay, OSRM, OpenWeather, Google OAuth, Groq and email remain unconfigured and fail-closed. No fake provider success was introduced.

---

## Validation performed (all passed on the final tree)

```
cd backend
gofmt -l .                                      # empty
go vet ./...                                    # passed
go test ./... -count=1                          # all packages passed
go run ./cmd/assetsync -dry-run                 # validated 40 assets (3,996,074 bytes)
```

Fail-closed check with `.env` sourced (no Supabase credentials present):

```
validated 40 assets (3996074 bytes)
product image storage is not configured; refusing to upload   # exit 1
```

Fresh-DB integration:

```
DROP/CREATE vendorsaathi_storage_test
DATABASE_URL=…/vendorsaathi_storage_test go test ./internal/integration \
  -run TestIntegration_FoundationAndOnboarding -v -count=1 -timeout 5m
--- PASS (0.83s)
```

Regression gates:

```
admin_web:        npm test (5 files / 24 tests + server route test), npm run build   # passed
landing + Compose: make landing-build, docker compose --env-file .env config --quiet  # passed
vendor/agent app: dart format check, flutter analyze, flutter test (72/72), debug APK # passed
customer app:     dart format check, flutter analyze, flutter test (14/14), debug APK # passed
```

---

## Security and regression

- Public URLs are generated only from server-owned key shapes; private licence documents can never be exposed through `image_url` or `storage_assets`.
- Object keys are generated from validated MIME/magic bytes and random identifiers; client filenames never become paths.
- Manifest validation pins dimensions, size and checksum, preventing tampered or unrelated assets from being published as approved ones.
- Supabase service-role key is used only server-side in the CLI and API adapters; no secrets, tokens or provider bodies are logged or persisted in manifest files.
- Existing upload, catalogue, onboarding, admin, landing and Flutter behaviour was regression-checked with no failures.

---

## Outstanding items

1. **Live publication is blocked.** The 40 supplied assets have been inventoried and locally validated but were not uploaded to a real Supabase project or rendered from Storage because no credentials are configured. With credentials, run `cd backend && go run ./cmd/assetsync`; this is intentionally not done automatically.
2. **No UI consumption yet.** `image_url` is available in product API responses, but Flutter/Customer screens that render product imagery are later slices. The vendor app currently displays the stored `image_key` as before.
3. **Demo seeding is deferred.** Mapping demo products to `supplied/product/...` keys and consuming them through the controlled ledger belongs to the demo-data slice; no automatic reseed was added.
4. **Private licence download path remains fail-closed.** Authorised short-lived signed URLs for agent licences are not implemented until the relevant slice; no permanent public URL is exposed.
5. **Human verification still required** for the preserved WebP assets on real devices and TalkBack reviews.
6. **No Git repository.** Root is not a Git repo, so `git status`/`git diff`/commit were unavailable; all changes remain uncommitted and no history was rewritten.
7. **Local test data only** in the disposable database; no hosted or production database was touched.

---

## Next task

Only on explicit owner instruction: PLAN-2.7 — Vendor Flutter screens. Do not start PLAN-2.8, order, payment, delivery, assistant, demo seeding or later slices without instruction.
