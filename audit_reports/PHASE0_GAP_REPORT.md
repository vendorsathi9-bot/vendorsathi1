# VendorSaathi — Phase 0 Gap Report

**Audit time:** 2026-11-30T00:26:29+05:30 (IST)
**Basis:** `docs/IMPLEMENTATION_PLAN.md` §3 (PLAN-0001–0004) and §5 (PLAN-0.1–0.4), `docs/DEVELOPMENT.md`, `docs/IMAGE.md`, `prompt.md`, plus read-only filesystem/Docker/DB inspection.
**Companion reports:** `audit_reports/REPOSITORY_AUDIT.md`, `audit_reports/BASELINE_REPORT.md`, `docs/design/ASSET_MAPPING.md`.
**Scope note:** This report maps confirmed plan modules to observed repository state. It does not invent test results or modify documentation owned by the parent session (`docs/DECISION_LOG.md`, `docs/DEVELOPMENT.md`).

---

## 1. Confirmed plan module → actual repository state

Labels follow IMPLEMENTATION_PLAN.md §1.2: **CONFIRMED**, **ENGINEERING RECOMMENDATION**, **DEFERRED / TBD**.

| Plan item / confirmed module | Actual state at audit | Gap / status |
|---|---|---|
| PLAN-0001 repository inventory (`docs/engineering/REPOSITORY_AUDIT.md` or equivalent) | Equivalent report created at `audit_reports/REPOSITORY_AUDIT.md`. | **Closed for this audit.** Git branch/status/diff unavailable because root is not a Git repository. |
| PLAN-0002 landing page preservation | `development/landing/` present and intact: React 18 + Vite 5, sections, Framer Motion, tokens, fonts, `public/`, `dist/`, `.env.example`, Vercel files. Build passed before this audit. | **Partially closed.** No local `/admin/login` or `/admin/*` route in the landing app; only an external admin URL link exists. Protected admin integration remains Phase 1 work. No landing source change made. |
| PLAN-0003 asset inventory / `docs/design/ASSET_MAPPING.md` | 40/40 WebP files present in plural `product_images/`; manifest created at `docs/design/ASSET_MAPPING.md` with dimensions, bytes, SHA-256, intended use, proposed Storage keys and `Awaiting upload` status. | **Documented, not deployed.** No Storage upload, no DB key persistence, no human visual verification by this model, no seed entity linkage. |
| PLAN-0004 clean baseline | Landing build baseline recorded; tool versions recorded. | **Partial.** Flutter, Go, admin and Compose baselines are **not applicable — codebase absent at time of audit**; no tests were run for the partial backend/admin scaffolds. |
| PLAN-0.1 requirements traceability matrix and risk register | Not produced by this narrowly scoped audit. | **Open / deferred to parent session.** |
| PLAN-0.2 conventions, scripts, CI baseline | Root `.gitignore` exists (newly introduced parallel work). No `Makefile`, no `.github/`, no root scripts. | **Missing.** CI, format/lint/test/build entry points and branch/PR conventions are absent. |
| PLAN-0.3 environment/secrets foundation | `development/landing/.env.example` exists. Root `.env.example` absent. No startup validation code verified. | **Missing at root.** Root templates for PostgreSQL/Supabase, Razorpay Test Mode, OSRM, OpenWeather, Google OAuth, Groq/`ASSISTANT_*` and CORS are still required; secret names only, never values. |
| PLAN-0.4 local developer workflow | `docs/DEVELOPMENT.md` documents `make db-up`, `make migrate`, `make api`, `make landing-build`, `make admin-*`, `make mobile-*` and `make check`. | **Missing implementation.** No `compose.yaml`, no `Makefile`, no `mobile/`. Documented commands cannot be executed as written. |
| Go backend (CONFIRMED; PLAN-1.2 onward) | At audit start: absent. At inspection: partial `backend/` scaffold (`go.mod`, config, logging, response/error helpers, identity domain/repository, migrations SQL, postgres platform; `cmd/*` directories empty). | **Missing/incomplete and unverified.** No server, migrations runner execution, health/readiness, full domain modules, tests or build baseline. Do not claim any backend feature implemented. |
| Admin web (CONFIRMED; PLAN-1.6, PLAN-7.x) | At audit start: absent. At inspection: partial `admin_web/` scaffold (`package.json`, configs, `src/styles.css`, empty feature dirs, `tests/`). No lockfile/`node_modules`, `server.mjs` or app entry observed. | **Missing/incomplete and unverified.** No Admin Login, protected routes, dashboard data wiring or build baseline. Landing must remain served at `/`. |
| Customer Flutter Android app (CONFIRMED; PLAN-1.5) | Absent; no `mobile/` directory. | **Missing.** Both Flutter projects must be created as independent Android projects; no third app and no separate Vendor or Delivery Agent apps. |
| Shared Vendor & Delivery Agent Flutter app (CONFIRMED; PLAN-1.5) | Absent. | **Missing.** Role-based interfaces/navigation/permissions from authenticated role; backend must remain authoritative. |
| `compose.yaml` for isolated PostgreSQL (CONFIRMED in `docs/DEVELOPMENT.md`) | Absent. Running PostgreSQL comes from a previously created container/project, not from repository Compose config. | **Missing.** Must define the isolated container `vendorsaathi-dev-postgres`, `127.0.0.1:5434` and named volume without touching older `vendorsaathi*` containers. |
| Root `Makefile` (CONFIRMED in `docs/DEVELOPMENT.md`) | Absent. | **Missing.** All documented `make` targets are unavailable. |
| Root `.env.example` (CONFIRMED in `docs/DEVELOPMENT.md` §Environment rules) | Absent (landing-local example only). | **Missing.** Needed before any credential-dependent integration work. |
| CI workflows | No `.github/` directory. | **Missing.** Phase 0 exit criterion "CI runs baseline formatting, linting, tests and builds" is not met. |
| PostgreSQL migrations for new codebase | Preserved DB `vendorsaathi_dev` has 20 tables and 4 migrations from a previous unavailable codebase. A new migration SQL file exists in the partial `backend/` scaffold but was **not** applied here. | **Conflict / blocked.** Use fresh `vendorsaathi_phase1` for new integration tests; never migrate/reset the preserved DB. See §2. |
| Supabase Storage asset pipeline (PLAN-2.6) | No uploads, no bucket policy, no persisted object keys. | **Missing.** Proposed keys are documented only; local paths must never be production URLs. |
| Integration providers (Razorpay Test Mode, OSRM/OSM, OpenWeather, Google OAuth, Groq-only assistant) | No verified implementation in inspected code. | **Missing.** Provider/quota decisions remain DEFERRED / TBD where specifications leave them open. Live payments stay disabled. |

---

## 2. Preservation constraints and active conflict

1. **Root is not a Git repository.** No branch, history, remote or diff exists; Git-based review is unavailable until the owner decides otherwise.
2. **Preserve owner work:** `development/landing/`, all 40 assets in `product_images/`, `docs/`, `prompt.md`, the preserved container/database, and newly introduced parallel work in `backend/`, `admin_web/` and root `.gitignore`.
3. **Database preservation:** `vendorsaathi-dev-postgres` is running and healthy on `127.0.0.1:5434`; `vendorsaathi_dev` contains 20 tables and 4 applied migrations from a previous unavailable codebase. Do not change, migrate, seed or reset it.
4. **Conflict with `docs/DEVELOPMENT.md`:** its default database name is `vendorsaathi_dev` and its setup applies `make migrate` there. That default targets the preserved database. New work must use fresh `vendorsaathi_phase1` instead; DEVELOPMENT.md needs owner/parent correction. `vendorsaathi_phase1` did not exist at audit time.
5. **Stale references:** `prompt.md` names missing root `IMPLEMENTATION.md` (use `docs/IMPLEMENTATION_PLAN.md`); `IMAGE.md` names singular `product_image/` (actual plural `product_images/`). Both are recorded, not silently rewritten.
6. **Drawing rights:** this model cannot visually inspect images; mapping came from official filenames plus IMAGE.md §6 and requires human visual verification.

---

## 3. Owner decisions already recorded (read from `docs/DECISION_LOG.md`, not modified)

| ID | Decision relevant to Phase 0/1 |
|---|---|
| D-001 | Exactly two independent Flutter Android projects: Customer App and shared Vendor & Delivery Agent App; no third/separate Vendor or Delivery Agent app. |
| D-002 | Preserve landing page; add Admin Login and protected admin app separately, serving the preserved landing build at `/`. |
| D-003 | New isolated Compose project/container `vendorsaathi-dev-postgres` on port 5434; never touch older `vendorsaathi*` containers/databases. |
| D-004 | English (default), Kannada and Hindi across all surfaces; §16.4's two-language wording is stale. |
| D-005 | Use actual plural `product_images/`; never rename/move it. |
| D-006 | All REST routes, including assistant routes, under `/api/v1`. |
| D-007 | Canonical `ASSISTANT_*` env names; `GROQ_*` accepted as deprecated aliases; no paid fallback. |
| D-008 | `DEMO_DATA_v2.1.md` is the approved expanded dataset; older `DEMO_DATA.md` absent. |
| D-009 | `docs/README.md` canonical; duplicate kept synchronized. |
| D-010 | Vendor-scoped assistant tools in shared app Vendor role; Customer scope limited to voice search; no Agent/Admin conversational business actions. |

---

## 4. Deferred / TBD items and owner inputs still needed

| Item | Source | Owner action |
|---|---|---|
| Fresh DB name `vendorsaathi_phase1` and conflict with DEVELOPMENT.md default | Parent instruction vs `docs/DEVELOPMENT.md` §Initial setup | Confirm/adopt name and update DEVELOPMENT.md (parent-owned); do not migrate preserved DB. |
| Final seed catalogue and category names | IMAGE.md §13; PRD/DEMO_DATA_v2.1 | Confirm before mapping product images to seeded entities and uploading Storage objects. |
| Whether existing landing hero photography is sufficient | IMAGE.md §13 | Decide reuse versus optional generated hero assets; no landing asset replacement without approval. |
| Vendor palette and exact Admin design tokens | IMAGE.md §1, §13; landing `tailwind.config.ts` | Confirm; until then reuse landing tokens for Admin and do not recolour the logo. |
| OpenWeather plan/quota and production reliance | IMPLEMENTATION_PLAN.md PLAN-5.6 | Confirm provider plan before production use; degrade safely on failure. |
| Groq model allowlist, benchmark eligibility and fallback | AGENTS.md §4.8; VOICE_ASSISTANT.md | Benchmark/verify account eligibility before allowlisting; Groq only. |
| Supabase Storage bucket/prefix policy and object-key convention | IMAGE.md §8.4 | Approve proposed public/private prefixes; private agent/vendor documents must never be public. |
| Human visual check of all 40 images | AGENTS.md §6.3; IMAGE.md §10/§12 | Review subject accuracy, no embedded text/logos/watermarks, cultural realism and quality before upload. |
| Android APK / admin dashboard public URLs | landing `src/lib/config.ts`, `.env.example` | Supply real URLs; do not invent download or admin endpoints. |
| Git initialisation / history policy | Repository state | Owner decision; current root has no `.git`. |
| Requirements traceability matrix and risk register | PLAN-0.1 | Assign to parent session/next Phase 0 task. |

---

## 5. Recommended next step (not started here)

After the parent resolves the DB-name conflict and environment templates, create the missing foundation in dependency order: `compose.yaml` + root `.env.example` + `Makefile`/CI → fresh `vendorsaathi_phase1` migration verification → Go backend foundation → Admin web integrated with the preserved landing build → both Flutter app shells. No feature may be marked complete on scaffold presence alone.

## 6. Post-audit resolution recorded by the parent session

The parent session subsequently created `vendorsaathi_phase1` and `vendorsaathi_phase1_cli` as separate databases **inside the existing** `vendorsaathi-dev-postgres` container on `127.0.0.1:5434`. Root `compose.yaml` was reconstructed for the existing Compose project `vendorsaathi-dev`, and `make db-up` now uses `--no-recreate` so the owner's container and its 20-table `vendorsaathi_dev` database remain untouched. No second PostgreSQL container is retained. See `docs/DECISION_LOG.md` D-011.

**End of PHASE0_GAP_REPORT.md.**
