# VendorSaathi — PLAN-2 Vendor & Agent Onboarding / Admin Review Implementation Report

**Review time:** 2026-11-30 (IST)
**Scope:** PLAN-2.1 (Vendor/Agent onboarding) and PLAN-2.2 (Admin review) across Go backend, Admin web, and the shared Vendor & Delivery Agent Flutter app.
**Authority:** `docs/AGENTS.md`, `docs/IMPLEMENTATION_PLAN.md`, `docs/PRD.md` §3.5–3.8/§9.3–9.5/AC-03–AC-05, `docs/DATABASE.md`, `docs/API_SPECIFICATION.md`, `docs/INTEGRATIONS.md`, `docs/DECISION_LOG.md`.
**Status:** Implemented and validated. Provider-backed licence upload remains fail-closed until Supabase Storage credentials are supplied.

---

## Implemented

### Backend — migration `0002_onboarding`

- New forward-only migration `backend/internal/migrations/sql/0002_onboarding.up.sql` creates:
  - `vendors` (one business profile per owner, status `pending_review|approved|rejected|suspended`, coordinates validated in DB, operational flags).
  - `vendor_application_events` (append-only decision history).
  - `delivery_agents` (one profile per user, mandatory private licence document key, status, availability, delivery count, last known coordinates).
  - `agent_application_events` (append-only decision history).
  - `document_uploads` (server-issued document keys, owner-scoped, consumed atomically at application submission).
- Applied to `vendorsaathi_phase1`; `migrate status` reports both `0001_initial_foundation` and `0002_onboarding` as applied with matching checksums.

### Backend — onboarding domain

- `backend/internal/onboarding/domain/domain.go` — request/response types and status/decision constants.
- `backend/internal/onboarding/repository/postgres.go` — all DB access with:
  - Ownership resolved from authenticated principal, never from client-supplied IDs.
  - Duplicate application → `409 RESOURCE_CONFLICT`.
  - Rejection reason required; duplicate/invalid decisions → `409 RESOURCE_CONFLICT`.
  - Transactional role grant on approval (`vendor` / `delivery_agent`).
  - Cursor pagination (base64-encoded `{created_at,id}`), status filtering, max limit 100.
  - Server-issued licence key consumed atomically; client-invented keys cannot be used.
- `backend/internal/onboarding/service/service.go` — server-side validation including field length/bounds, phone/email format, coordinate bounds, MIME magic-byte checks, 5 MiB cap, fail-closed storage checks, and audit logging for every submission/decision.
- `backend/internal/onboarding/storage/storage.go` — `ObjectStore` interface; `Disabled` never writes/returns keys; `Supabase` uses admin REST with service-role key only when configured. Provider error bodies are never returned to clients.
- `backend/internal/httpx/handlers/onboarding.go`, `admin_onboarding.go` — DTO decoding, ownership checks, multipart handling with per-route body limit, and paginated responses.
- `backend/internal/httpx/router/router.go` — new applicant routes under `/api/v1/vendor/...` and `/api/v1/agent/...`, and admin-only routes under `/api/v1/admin/vendors/...` and `/api/v1/admin/agents/...`. All admin routes require `super_admin`.
- `backend/internal/httpx/response/response.go` — `meta.pagination` added for paginated collections.
- `backend/internal/httpx/middleware/bodylimit.go` — `BodyLimitFunc` allows a bounded larger limit for licence upload only.
- `backend/internal/config/config.go` — reads Supabase URL/service key/agent bucket; `AgentStorageEnabled()` requires all three.

**Applicant endpoints:**
- `POST /api/v1/vendor/applications`, `GET /api/v1/vendor/application`
- `POST /api/v1/agent/applications`, `GET /api/v1/agent/application`
- `POST /api/v1/agent/application/licence-upload` (503 when storage unconfigured)

**Admin endpoints (super_admin only):**
- `GET /api/v1/admin/vendors?status=&limit=&cursor=`
- `GET /api/v1/admin/vendors/{id}`
- `POST /api/v1/admin/vendors/{id}/approve|reject|suspend|reactivate`
- Identical agent paths under `/api/v1/admin/agents/...`

### Admin web (PLAN-2.2)

- `admin_web/src/features/onboarding/ApplicationsPage.tsx` — reusable review list+detail component for vendors and agents. Real API-backed list with status filter, cursor pagination ("Load more"), skeleton/empty/error+retry states, accessible keyboard-operable rows, `aria-live` status, localized detail fields, and approve/reject/suspend/reactivate actions with client-side reject-reason validation. Action failures show a non-misleading message (“status has not changed”); success refreshes both list and detail.
- `admin_web/src/app/router.tsx` — real `/vendors` and `/agents` routes; removed from placeholder list.
- `admin_web/src/components/layout/AdminLayout.tsx` — nav items `vendors` and `agents` marked implemented (no “Coming soon” badge).
- `admin_web/src/localization/translations.ts` — full `onboarding.*` key set added to en/kn/hi with native-language translations.
- `admin_web/tests/ApplicationsPage.test.tsx` — 8 Vitest/RTL tests covering list render, filter query string, empty state, error+retry, reject gating and POST body, 409 failure message, refresh after success, and agent endpoints.

### Shared Vendor & Delivery Agent Flutter app (PLAN-2.1)

- `lib/features/onboarding/` — application models, real `ApiClient`-backed repository, Riverpod controllers with explicit loading/empty/present/load-failed/submit-success/conflict/failed phases, validators, shared status card, and vendor/agent application screens.
- Vendor first tab is now the application form/status screen; pending/rejected state is clearly non-operational. GET 404 shows an empty form; 409 offers a route to view existing status.
- Agent first tab is the application form/status screen. No file-picker dependency was added: licence upload is visibly disabled with a localized explanation that upload requires server storage configuration; submit stays disabled until a server-issued key exists. No document key is invented.
- `ApiException` now carries optional `code`/`statusCode` so 404/409 can be distinguished without message matching; existing failure-kind behavior unchanged.
- ARB files (en/kn/hi) updated with all new strings; generated localizations regenerated via `flutter gen-l10n`.
- Tests added for validation/coordinate bounds, GET 404 → empty form, successful submit → status, 409 conflict, GET failure retry, agent upload-unavailable/submit-disabled, invented-key rejection, JSON field names, and ARB/generated getter parity. Existing sign-in test updated for the new first tab.

---

## Validation results

All commands run 2026-11-30. Exact results:

| Command | Result |
|---|---|
| `gofmt -l .` (backend) | PASS — no output |
| `go vet ./...` (backend) | PASS |
| `go test ./...` (backend) | PASS — all packages, including config, errors, handlers, identity service, onboarding repository/service, integration |
| Fresh-DB `DATABASE_URL=<onboarding_test> go test ./internal/integration -run TestIntegration_FoundationAndOnboarding -v` | PASS in 0.53 s — migrations, vendor submit/duplicate/invalid coords, cross-role 403, admin list/detail/reject/approve/suspend/reactivate, role grants, fail-closed upload 503, client-invented key rejection, consumed-key reuse rejection, licence-download-unavailable, audit events |
| `go run ./cmd/migrate up` / `status` (phase1 DB) | PASS — `0002_onboarding` applied; both migrations `applied` with matching checksums |
| `npm test` (admin_web) | PASS — 4 files, 16 tests; Node server test 1 passed |
| `npm run build` (admin_web) | PASS — `tsc --noEmit && vite build`, 44 modules, no errors |
| `dart format --output=none --set-exit-if-changed .` (shared app) | PASS — 44 files, 0 changed |
| `flutter analyze` (shared app) | PASS — no issues |
| `flutter test` (shared app) | PASS — 31 tests |
| `flutter build apk --debug` (shared app) | PASS |
| `dart format --output=none --set-exit-if-changed .` (customer app) | PASS — 29 files, 0 changed |
| `flutter analyze` (customer app) | PASS — no issues |
| `flutter test` (customer app) | PASS — 14 tests |
| `flutter build apk --debug` (customer app) | PASS |
| `make landing-build` | PASS — preserved landing source rebuilt unchanged |
| `docker compose --env-file .env config --quiet` | PASS |
| `make db-ready` | PASS — PostgreSQL accepting connections |

**Live API smoke (phase1 DB, development server):**
- `GET /health` → 200, `GET /ready` → 200.
- Unauthenticated `/vendor/application` and `/admin/vendors` → 401.
- Vendor register → 201; login → 200; submit → 201 `pending_review`; GET status → 200 `pending_review`.
- Admin login → 200; `GET /admin/vendors?status=pending_review` → 200 with pagination; detail → 200; approve → 200 `approved`; suspend → 200 `suspended`.
- Non-admin vendor `GET /admin/vendors` → 403.
- `POST /agent/application/licence-upload` with storage unconfigured → 503 (fail-closed).
- `GET /auth/me` after approval → roles include `vendor`.

---

## Deviations, limitations, and unresolved items

1. **No resubmission path for rejected applications.** PRD §3.7 documents only Pending Review → Approved/Rejected and Approved → Suspended; no rejected→pending transition was invented. Reactivation is allowed only from Suspended, as implemented in the plan.
2. **Licence upload is fail-closed.** With no `SUPABASE_URL` + `SUPABASE_SERVICE_ROLE_KEY` + `SUPABASE_STORAGE_AGENT_BUCKET`, the endpoint returns 503 and the Flutter app disables upload/submit. No fake key or fake success is produced.
3. **Admin detail shows `licence_download_available` but no download endpoint** was specified for PLAN-2; no signed URL was fabricated.
4. **ApiError field_errors shape** — Admin API client type declares `Record<string,string>` while backend uses an array; the review UI handles errors generically without relying on field_errors, so no misleading message is produced. Aligning the client type is deferred.
5. **Vendor location map picker** is not yet available in the Flutter app; the form validates coordinates but the owner must supply them through a later map-based step (PLAN-3+). This is documented rather than faked.
6. **No real provider credentials** exist for Supabase Storage, Razorpay, OSRM, OpenWeather, Google OAuth, Groq or email; all remain disabled/fail-closed.
7. **Root is not a Git repository** — no commit, diff or push was possible; all changes are uncommitted in the working tree.
8. **Human visual verification of the 40 WebP assets** remains outstanding; model cannot visually inspect images.

---

## Corrected earlier report

- `audit_reports/PHASE1_FOUNDATION_REVIEW.md` line 81 was corrected: `0001_initial_foundation` creates only migration tracking, identity, roles/user roles, auth identities, sessions, email action tokens, customer profiles, audit logs and seeded roles — not vendors, delivery agents, categories, service PINs or other later tables.
