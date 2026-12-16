# VendorSaathi — Phase 0 / Phase 1 Foundation Implementation Review

**Review time:** 2026-11-30 (IST)
**Scope:** Phase 0 foundations plus the Phase 1 identity/RBAC/localization vertical slice across Go backend, Admin web, preserved landing integration, and both Flutter Android apps.
**Authority:** `docs/AGENTS.md`, `docs/IMPLEMENTATION_PLAN.md`, `docs/DECISION_LOG.md`, `prompt.md`.
**Status:** Foundation slice complete and validated. Business modules from PLAN-2 onward are not implemented.

---

## Implemented

### Repository foundations (Phase 0)

- Root developer workflow: `.env.example`, `.gitignore`, `.dockerignore`, `compose.yaml`, `Makefile`, `.github/workflows/ci.yml`, root `README.md`.
- `compose.yaml` reproduces the pre-existing Compose project `vendorsaathi-dev`; `make db-up` uses `--no-recreate` so the owner's `vendorsaathi-dev-postgres` container and volume are preserved.
- Audits: `audit_reports/REPOSITORY_AUDIT.md`, `PHASE0_GAP_REPORT.md`, `BASELINE_REPORT.md`, and `docs/design/ASSET_MAPPING.md` (all 40 supplied WebP assets inventoried, SHA-256 verified, mapped to proposed Storage keys; originals untouched).
- Decision log updated with D-011 (database consolidation) and D-012 (`IMPLEMENTATION.md` filename mismatch).

### Go backend (PLAN-1.1–1.4)

- `backend/cmd/api`, `backend/cmd/migrate`, `backend/cmd/bootstrap-admin`.
- Config validation, structured logging, request IDs, CORS allowlist, request body limit, panic recovery, success/error envelopes, `/health`, `/ready`.
- Identity: email/password registration, login, refresh rotation with hash-only session storage, logout, `auth/me`, email verification/reset token logic, password reset with session revocation.
- Argon2id password hashing, JWT access tokens, HttpOnly `SameSite=Lax` refresh cookie `vs_refresh`, bounded auth rate limiting (in-memory, documented).
- RBAC from database roles; `GET /api/v1/admin/overview` requires `super_admin`; cross-role denial verified.
- Forward-only migration runner with checksum drift detection and `up`/`status` commands.
- Idempotent Super Admin bootstrap; no public admin registration or default password.

### Admin web and landing integration (PLAN-1.6, PLAN-7.x foundation)

- React 18 + TypeScript + Vite 5 app under `admin_web/` with `/admin/login`, protected `/admin/*`, `/admin` overview from real API, and honest "not implemented yet" module states.
- Access token in `sessionStorage` only; refresh token never read by JavaScript; one refresh-and-retry on 401.
- Complete en/kn/hi translation catalogue, persisted locale, locale-aware number formatting, accessible responsive layout with skip link, focus states, sidebar/drawer navigation.
- `admin_web/server.mjs`: plain Node static server/API proxy. Serves preserved `development/landing/dist` at `/`, Admin SPA at `/admin/*`, proxies `/api/v1/*`, forwards `Set-Cookie`, applies security headers and traversal protection.
- Runtime-only `admin_web/public/landing-admin-link.js` injection adds a working Admin Login entry point to the preserved landing HTML without modifying `development/landing/` source or build output on disk.

### Flutter shells (PLAN-1.5)

- Exactly two independent Android projects: `mobile/customer_app` (`com.vendorsaathi.customer`) and `mobile/vendor_agent_app` (`com.vendorsaathi.vendoragent`).
- Sign-in with validation, loading, generic error/retry, secure access-token storage, `/auth/me` restoration, and clear re-login on 401.
- First-launch language selection with English preselected; persisted en/kn/hi switching without logout; ARB localization.
- Customer bottom navigation with honest empty states and no fake products/orders/metrics; no AI assistant tab.
- Shared app resolves Vendor/Agent mode from authenticated roles; dual-role switcher; `super_admin`-only Forbidden page; cross-role isolation tests.
- Tap-to-Read foundation: off by default, persisted stop/rate controls, no sensitive speech, separate from any assistant.
- PRD Customer palette applied exactly; Vendor/Agent semantic palette marked provisional.

---

## Files changed

### Created

- Root: `.env.example`, `.gitignore`, `.dockerignore`, `compose.yaml`, `Makefile`, `README.md`, `.github/workflows/ci.yml`.
- Audits/docs: `audit_reports/REPOSITORY_AUDIT.md`, `audit_reports/PHASE0_GAP_REPORT.md`, `audit_reports/BASELINE_REPORT.md`, `docs/design/ASSET_MAPPING.md`, `audit_reports/PHASE1_FOUNDATION_REVIEW.md`.
- `backend/` entire tree (Go module, `cmd/*`, `internal/*`, embedded SQL migration, README, tests).
- `admin_web/` entire tree (source, tests, Vite/Tailwind config, `server.mjs`, public injection script, lockfile, README, built `dist/`).
- `mobile/` entire tree (two Flutter Android projects, tests, generated localizations, README, debug APK artifacts).
- Local ignored `.env` generated from the template with local-only values; never committed.

### Modified

- `docs/DECISION_LOG.md` — added D-011 and D-012.
- `audit_reports/PHASE0_GAP_REPORT.md` — appended post-audit database resolution note.
- Root `compose.yaml`, `.env.example`, `.env`, `Makefile`, `README.md` were adjusted to reuse the single existing PostgreSQL container.

### Deleted

- No repository source or asset file was deleted. A temporary duplicate PostgreSQL container and its newly created volume (both introduced during this session) were removed during database consolidation; the owner's original container, volume and data were untouched.

### Explicitly preserved

- `development/landing/` source, components, config, assets and package manifest were not edited; only its existing `dist/` was regenerated by the documented build command.
- `product_images/` — all 40 original WebP files unchanged.
- `vendorsaathi-dev-postgres`, its named volume, and `vendorsaathi_dev` (20 tables, 4 prior migrations) unchanged.

---

## Database and migrations

- Reused existing container `vendorsaathi-dev-postgres` on `127.0.0.1:5434`; created two new databases inside it: `vendorsaathi_phase1` and `vendorsaathi_phase1_cli`.
- New migration `0001_initial_foundation` creates migration tracking (`schema_migrations`), identity (`users`, `auth_identities`, `user_sessions`, `email_action_tokens`), roles (`roles`, `user_roles`), `customer_profiles`, and `audit_logs`, and seeds the four documented roles. It intentionally does **not** yet create vendors, delivery agents, categories, service PIN codes, admin settings, integration controls or idempotency records; those are deferred to their respective PLAN slices.
- Applied successfully to both fresh databases; `migrate status` reports `applied` with checksum `b2e90d79872795e678304e423d1d6a835c0ed42e1b55e6334030fa2489a0bf8e`.
- No backfill required. No destructive migration, seed or reset was run.
- The integration test refuses to run against a non-empty database.

---

## API and integration changes

Endpoints implemented:

- `POST /api/v1/auth/register`
- `POST /api/v1/auth/login`
- `POST /api/v1/auth/refresh`
- `POST /api/v1/auth/logout`
- `GET /api/v1/auth/me`
- `POST /api/v1/auth/email/verify`
- `POST /api/v1/auth/email/resend-verification`
- `POST /api/v1/auth/password/forgot`
- `POST /api/v1/auth/password/reset`
- `GET /api/v1/admin/overview`
- `GET /health`, `GET /ready` (outside `/api/v1`)

Environment variable names introduced/used (no values recorded here): `APP_ENV`, `APP_PORT`, `PORT`, `APP_BASE_URL`, `APP_ALLOWED_ORIGINS`, `CORS_ALLOWED_ORIGINS`, `LOG_LEVEL`, `POSTGRES_DB`, `POSTGRES_USER`, `POSTGRES_PASSWORD`, `POSTGRES_HOST_PORT`, `DATABASE_URL`, `DB_MAX_CONNS`, `DB_CONN_MAX_LIFETIME`, `DB_QUERY_TIMEOUT`, `JWT_SIGNING_SECRET`, `SESSION_TTL`, `REFRESH_TTL`, `SUPER_ADMIN_EMAIL`, `SUPER_ADMIN_PASSWORD`, `SUPER_ADMIN_NAME`, `API_PROXY_TARGET`, `VITE_API_BASE_URL`, `LANDING_ADMIN_LINK_ENABLED`, plus provider placeholders already documented in `.env.example`.

Provider integrations (Razorpay, Supabase Storage, Google OAuth, OSRM, OpenWeather, Groq) remain unimplemented/fail-closed until credentials, model eligibility and provider choices are supplied. No live payment path, fabricated distance, or alternate LLM provider was added.

---

## Validation performed

| Command | Result |
|---|---|
| `cd development/landing && npm run build` (via `make landing-build`) | PASS — `tsc --noEmit && vite build`; final output 371.15 kB JS / 35.72 kB CSS |
| `cd admin_web && npm test` | PASS — 8 Vitest tests plus 1 Node `server.mjs` routing/proxy test |
| `cd admin_web && npm run build` | PASS — `tsc --noEmit && vite build`; 43 modules, 191.05 kB JS / 14.41 kB CSS |
| `make admin-check` | PASS |
| `cd backend && test -z "$(gofmt -l .)"` | PASS |
| `cd backend && go vet ./...` | PASS |
| `cd backend && go test ./...` | PASS (integration test skips when `DATABASE_URL` unset; skips on non-empty DB when set) |
| `DATABASE_URL=<vendorsaathi_phase1> go test ./internal/integration -run TestIntegration_MigrationsAuthAdmin -v` | PASS in 0.35 s — clean migrations, customer register/login, cross-role admin denial, super-admin login, admin overview |
| `DATABASE_URL=<vendorsaathi_phase1_cli> go run ./cmd/migrate up`; `... status` | PASS — `applied 0001_initial_foundation`; status `applied` |
| `go run ./cmd/bootstrap-admin` with local test credentials | PASS — idempotent super admin created |
| API smoke via `curl` against `go run ./cmd/api` | PASS — `/health` 200, `/ready` 200, login 200, `/auth/me` 200, `/admin/overview` 200 for super admin, 401 unauthenticated; overview returned real DB counts |
| `make mobile-format` | PASS — customer 29 files / vendor-agent 34 files, 0 changed |
| `make mobile-analyze` | PASS — `No issues found!` in both apps |
| `make mobile-test` | PASS — customer 14 tests, vendor-agent 20 tests |
| `make mobile-build` | PASS — both `app-debug.apk` built |
| `docker compose --env-file .env config --quiet`; `make db-ready` | PASS — single existing container healthy on 127.0.0.1:5434 |
| Integrated server `curl` checks | PASS — `/` 200 with injected Admin Login script, `/admin/login` 200, `/admin/landing-admin-link.js` 200, landing asset 200 |
| Secret grep for test credentials/generated secrets outside ignored `.env` | PASS — no matches |
| `git status --short` / `git diff` | NOT AVAILABLE — repository root is not a Git repository (pre-existing condition recorded in Phase 0 audit) |

---

## Security and regression

- Authorization is rechecked from PostgreSQL roles and account status on every protected request; JWT role claims alone are not trusted.
- Refresh tokens are stored only as hashes; raw tokens are never logged; refresh cookie is HttpOnly and SameSite.
- Generic invalid-credential responses and generic forgot-password response; no email-existence disclosure.
- Request IDs are propagated to logs and envelopes; errors never leak SQL or stack traces.
- Admin UI requires `super_admin`; non-admin receives explicit Forbidden; unauthenticated users are redirected with a return path.
- Flutter role tests prove delivery-agent-only and vendor-only accounts cannot see the other role's shell.
- Landing source and supplied assets preserved; landing build regression passed after integration.
- Admin server sets nosniff, referrer policy, frame-ancestors, permissions policy, COOP/CORP and a restrictive CSP; traversal is blocked.
- No duplicate PostgreSQL container remains; preserved `vendorsaathi_dev` was queried read-only and left at 20 tables/4 migrations.

---

## Outstanding items

1. **Not implemented yet (PLAN-2 onward):** vendor/agent applications and approvals, categories/service PIN management, catalogue/variants/inventory, discovery/cart/quote, orders/state machine and durable 10-minute jobs, Razorpay/Udhaar/payments, delivery dispatch/GPS/cash/earnings, reports/reviews/admin finance, Groq assistant, weather, demo seed/reset.
2. **Admin web:** non-overview modules are explicit "coming soon" placeholders; no fabricated metrics/tables.
3. **Flutter:** only auth/language/shell foundations are real; business screens are honest empty states. Flutter cannot use the HttpOnly refresh cookie directly, so 401 currently requires re-login until a cookie-aware mobile flow is approved.
4. **Email:** no provider configured; verification/reset tokens are generated and hashed but raw tokens are not exposed by any endpoint. This is documented in `backend/README.md`.
5. **Integrations:** provider credentials, OSRM base URL, OpenWeather plan, Google OAuth client IDs, Groq model eligibility and transactional email provider remain DEFERRED/TBD; no fake success paths were added.
6. **Assets:** Storage upload, object-key persistence and human visual verification are still pending; no local path is used as a production URL.
7. **Operations:** rate limiting is in-process only; CI workflow exists but was not executed by a hosted runner; root is not a Git repository so diff/status review is unavailable.
8. **Architecture detail:** the foundation uses one forward-only SQL migration rather than the illustrative multi-file sequence in `DATABASE.md §25`; this is an implementation detail, not a schema reduction.

---

## Next task

Begin the next vertical slice in the approved order: **PLAN-2.1/PLAN-2.2 vendor and agent onboarding** — add migrations for application events and private document keys, implement Go application/approval services and admin review endpoints with audited transitions, then wire the Vendor role in the shared Flutter app and Admin review screens. Keep all business rules and approval authority in the Go backend/PostgreSQL.
