# VendorSaathi — Repository Audit (Phase 0 / PLAN-0001)

**Audit time:** 2026-11-30T00:26:29+05:30 (IST)
**Scope:** Read-only repository, toolchain, landing build, asset, Git and database inspection.
**Sources read:** `docs/AGENTS.md`, `docs/IMPLEMENTATION_PLAN.md` §3 and §5, `docs/DEVELOPMENT.md`, `docs/IMAGE.md`, `prompt.md`. `docs/DECISION_LOG.md` was read only (not modified; maintained by the parent session/owner).
**Deliverable classification:** Phase 0 audit only. No application source, asset, migration, container or database was modified by this auditor.

---

## 1. Commands run and outcomes

| Command (run from `/home/diganth/Desktop/vendor` unless noted) | Outcome |
|---|---|
| `find . -maxdepth 2 -not -path '*/node_modules*' -not -path '*/.git/*' \| sort` | Root entries: `admin_web/`, `audit_reports/`, `backend/`, `development/`, `docs/`, `product_images/`, `prompt.md`, plus root `.gitignore` (hidden; confirmed with `ls -la`). |
| `find development/landing -not -path '*/node_modules/*' -not -path '*/dist/*' \| sort` | Full React + Vite landing tree: `src/` (App, layout, sections, UI, content, lib), `public/` (icons, APK downloads, screenshots), config files (`vite.config.ts`, `tailwind.config.ts`, `tsconfig.json`, `postcss.config.js`, `vercel.json`, `.vercelignore`, `.env.example`), `package.json`, `package-lock.json`, `README.md`, `dist/`, `node_modules/`, `.playwright-cli/`. |
| `find product_images -type f \| sort` and `... \| wc -l` | Exactly **40** `.webp` files, matching IMAGE.md §6 filename manifest. Folder is plural `product_images/`. |
| `file product_images/*.webp`, `stat -c %s`, `sha256sum` | All 40 are RIFF WebP, VP8 encoding (opaque; no VP8X/alpha). Dimensions: 4 × 1920×1080 (hero), 32 × 1024×1024 (6 categories + 20 products + 6 illustrations), 4 × 1500×1000 (vendor storefronts). Zero duplicate SHA-256 values. Total 3,996,074 bytes. Per-file data is in `docs/design/ASSET_MAPPING.md`. |
| `sha256sum product_images/*.webp \| awk '{print $1}' \| sort \| uniq -d \| wc -l` | `0` — no byte-identical duplicate assets. |
| `git status --short --branch`; `git rev-parse --show-toplevel`; `git remote -v`; `git log -5 --oneline` | All four failed with `fatal: not a git repository (or any of the parent directories): .git`. **Root is not a Git repository**; no branch, remotes, commits, staged/unstaged diff or history are available. |
| `go version` | `go1.27.4-X:nodwarf5 linux/amd64`. |
| `flutter --version` | Flutter `3.47.9` stable, revision `c197ca5199`; Tools • Dart `3.13.7`; DevTools 2.60.0. |
| `dart --version` | Dart SDK `3.13.7` (stable). |
| `node -v`; `npm -v` | Node `v26.13.1`; npm `12.2.2`. |
| `docker version --format '{{.Server.Version}}'` | Docker server `29.9.3`. |
| `psql --version` | `psql (PostgreSQL) 18.7`. |
| `docker ps -a --format ...` | Running: `vendorsaathi-dev-postgres` (`postgres:16-alpine`, healthy, `127.0.0.1:5434->5432/tcp`). Exited: `vendorsaathi-api` (`freelance-api`, 2 days ago), `vendorsaathi-postgres` (`postgres:16-alpine`, 31 hours ago, `0.0.0.0:5433->5432/tcp`). |
| `docker inspect vendorsaathi-dev-postgres --format ...` | Env declares `POSTGRES_DB=vendorsaathi_dev`; host port bound only to `127.0.0.1:5434`; named volume `vendorsaathi-dev_vendorsaathi-dev-postgres-data` mounted at `/var/lib/postgresql/data`. Credential values were observed but are deliberately omitted from this report. |
| `docker exec ... psql -U vendorsaathi_dev -d vendorsaathi_dev -Atc "select table_schema\|\|'.'\|\|table_name ..."` | **20** non-system tables, all in `public`: `admin_settings`, `agent_application_events`, `audit_logs`, `auth_identities`, `background_jobs`, `categories`, `customer_addresses`, `customer_profiles`, `delivery_agents`, `email_action_tokens`, `idempotency_records`, `integration_events`, `roles`, `schema_migrations`, `service_pincodes`, `user_roles`, `user_sessions`, `users`, `vendor_application_events`, `vendors`. |
| `docker exec ... psql ... select * from schema_migrations order by 1` | **4 applied migrations**: versions `1`–`4`, names `create_identity_foundation`, `profiles_and_applications`, `service_areas_categories`, `platform_controls`, applied 2026-11-29 18:04:11 UTC. These belong to a previous, unavailable codebase. No migration was applied, reverted or edited by this audit. |
| `docker exec ... psql ... select datname from pg_database order by 1` | `postgres`, `template0`, `template1`, `vendorsaathi_dev`. **`vendorsaathi_phase1` does not yet exist.** |
| `select version, description, applied_at from schema_migrations` (first probe) | Failed: `ERROR: column "description" does not exist`. This was an audit query error, immediately corrected by selecting `*`; it is not a project failure and caused no change. |
| `ls -la`, `find . -maxdepth 1 -type f`, presence checks | Root `.gitignore` present (354 bytes); `prompt.md` present. Absent at root: `mobile/`, `compose.yaml`, `docker-compose.yml`, `Makefile`, `.env`, `.env.example`, `.dockerignore`, `.github/` (CI), `IMPLEMENTATION.md`, `DEMO_DATA.md`, `docs/design/` (created only by this audit's asset mapping file). |
| `cd development/landing && npm run build` | **PASSED** in the parent session before this audit: `tsc --noEmit && vite build`, output `dist/`, reported **371.16 kB JS / 35.72 kB CSS**. Corroborated by `dist/assets/index-BzpLNWMI.js` (371,366 bytes) and `dist/assets/index-B2iqc8hc.css` (35,717 bytes). Not re-run here to avoid rewriting generated `dist/`; no landing source changes were made. |
| `cat package.json` (landing and admin), `cat vite.config.ts` (both), `head -20 backend/internal/migrations/sql/0001_initial_foundation.up.sql` | Landing has only `dev`, `build`, `preview` scripts (no lint/test). Admin scaffold has `dev`, `build`, `preview`, `test`, `test:watch`, `serve`. Both use React + Vite. |

---

## 2. Repository topology and preservation state

### 2.1 Pre-existing at Phase 0 start (per `prompt.md` tree)

- `docs/` — approved specifications, decision log, PRD v2.1 `.docx` and duplicate `README (1).md`.
- `development/landing/` — owner's existing public landing page (preserve; do not regenerate).
- `product_images/` — 40 owner-supplied WebP assets (preserve; never overwrite).
- `audit_reports/` — empty at inspection; reports are added here.
- `prompt.md` — owner instruction file.

### 2.2 Newly introduced / in progress at inspection (not pre-existing owner assets)

Directory timestamps show `backend/` and `admin_web/` created 2026-11-30 00:23–00:25 and root `.gitignore` at 00:25, i.e. during parallel Phase 0/1 work after the audit scope was defined.

- `backend/`: `go.mod` (module `github.com/vendorsaathi/vendorsaathi/backend`, `go 1.27`, pgx/v5, jwt/v5, x/crypto) and files under `internal/config`, `internal/httpx/{errors,response}`, `internal/identity/{domain,repository}`, `internal/logging`, `internal/migrations` (including `sql/0001_initial_foundation.up.sql`), `internal/platform/postgres`. Directories `cmd/api`, `cmd/bootstrap-admin`, `cmd/migrate` and several other `internal/` packages existed without source files at inspection. No Go build/test/vet was executed; this is unverified in-progress work.
- `admin_web/`: `package.json`, `postcss.config.js`, `tailwind.config.ts`, `tsconfig.json`, `vite.config.ts`, `src/styles.css`, `tests/`; many empty feature directories. No `package-lock.json`, `node_modules/`, `server.mjs`, app entry or build was observed at inspection. Unverified in-progress work.
- Root `.gitignore` (new): ignores `.env*`, keys/keystores, `node_modules/`, `dist/`, Dart/Go build outputs, IDE/OS files and DB dumps. Preserve; it is not part of the original owner tree.

### 2.3 Confirmed absent

Both Flutter Android projects (`mobile/`), `compose.yaml`, root `Makefile`, root `.env.example`, `.github/` CI, `.dockerignore`, root `IMPLEMENTATION.md`, non-expanded `DEMO_DATA.md`, and singular `product_image/`.

---

## 3. Landing page baseline (preservation target)

- React 18 + TypeScript + Vite 5, Tailwind CSS 3, Framer Motion (`Navbar`, `Hero`, `Reveal`, `LegalDialog`), Lucide icons, `qrcode.react`, self-hosted Poppins and Noto Sans Kannada via `@fontsource`.
- `src/App.tsx` is a single-page composition of sections (`Hero`, `HowItWorks`, `Features`, `CustomerExperience`, `Vendors`, `DeliveryPartners`, `DownloadApp`, `AdminDashboard`, `About`, `Contact`); no client-side router is present. Admin entry is an external `siteConfig.adminDashboardUrl` link (`Navbar.tsx` lines 130 and 198), not a local `/admin/login` route.
- Design tokens in `tailwind.config.ts`: `brand.yellow #F4B400`, `soft #FEF4CD`, `cream #FFFCEF`, `white #FFFFFF`, `espresso #38200F`, `brown #806B55`, `border #EAE1D1`, `success #2F7D4F`. These are the landing page's own approved tokens and differ from the customer palette in `IMAGE.md` §1; do not recolour the landing page or logo to match IMAGE.md.
- Vite dev/preview port `4173`; custom build plugin copies `public/` to `dist/` except `downloads/`; `copyPublicDir: false`. `vercel.json`, `.vercelignore`, `.playwright-cli/` and `public/downloads/*.apk` are existing assets to preserve.
- Build baseline passed (§1). No lint/test scripts exist, so no lint/test baseline is claimed.

---

## 4. Asset baseline

- `product_images/` is authoritative; `IMAGE.md`'s `product_image/` path is stale (DECISION_LOG D-005 records the same resolution).
- 40/40 manifest files present: 4 hero/marketing, 6 categories, 20 products, 4 vendor storefronts, 6 UX illustrations. All WebP/VP8, sizes and SHA-256 recorded in `docs/design/ASSET_MAPPING.md`.
- All 40 hashes are unique; no malformed/unsupported file was detected by `file`.
- **This model cannot visually inspect images.** Mapping was derived strictly from official filenames plus IMAGE.md §6; human visual verification of subject, text/logo absence, cultural accuracy and quality remains required.
- No asset was renamed, rewritten, deleted, optimized or uploaded by this audit.

---

## 5. Database and Docker preservation constraint

- The running container `vendorsaathi-dev-postgres` and database `vendorsaathi_dev` (20 tables, 4 applied migrations from a previous unavailable codebase) are **preserved state**. **Do not change, migrate, seed, reset or drop them.**
- A fresh database **`vendorsaathi_phase1`** must be used for new Phase 1+ integration tests. It does not currently exist; creating it is deferred to the implementation work, not this audit.
- **Conflict:** `docs/DEVELOPMENT.md` §Initial setup and the `make db-up`/`make db-ready`/`make migrate` flow default to database `vendorsaathi_dev`, which is exactly the preserved database. That default must be overridden for new work; DEVELOPMENT.md must be corrected by the owner/parent session. DECISION_LOG D-003 separately forbids touching older `vendorsaathi*`/`vendorsaathi_audit` containers and databases.
- Exited containers `vendorsaathi-api` and `vendorsaathi-postgres` (the latter bound to `0.0.0.0:5433`) were observed and left untouched.
- No Docker Compose file exists, so `docker compose config` was not applicable. `docker compose down -v` must never be run against the preserved volume.

---

## 6. Current build baselines

| Surface | Baseline |
|---|---|
| Landing (`development/landing/`) | **PASS** — `cd development/landing && npm run build` (`tsc --noEmit && vite build`); `dist/`, 371.16 kB JS / 35.72 kB CSS. Executed by parent session before this audit; no source changes. |
| Customer Flutter app | **Not applicable — codebase absent at time of audit.** No `flutter analyze`, `flutter test` or Android build was run. |
| Shared Vendor & Delivery Agent Flutter app | **Not applicable — codebase absent at time of audit.** No Flutter command was run. |
| Go backend | **Not applicable — codebase absent at time of audit.** Partial `backend/` scaffold appeared during inspection; no `gofmt`, `go vet`, `go test` or `go build` was run. |
| Admin web | **Not applicable — codebase absent at time of audit.** Partial `admin_web/` scaffold appeared during inspection; no `npm ci`, lint, test or build was run. |
| Docker Compose | **Not applicable — codebase absent at time of audit** (`compose.yaml` missing); no `docker compose config`. |
| Database migrations/tests | **Not run in this audit.** Preserved `vendorsaathi_dev` untouched; `vendorsaathi_phase1` not created here. |

---

## 7. Failure classification (explicit)

| Finding | Classification |
|---|---|
| Root is not a Git repository; no status/branch/diff/remotes/commits | **Pre-existing environment condition** (not introduced by this audit). Blocks Git-based change review until the owner decides whether to initialise Git. |
| `prompt.md` references missing root `IMPLEMENTATION.md` | **Pre-existing documentation gap.** `docs/IMPLEMENTATION_PLAN.md` is treated as the intended plan; missing filename recorded, no invented replacement. |
| `IMAGE.md` references singular `product_image/` while actual folder is plural `product_images/` | **Pre-existing stale documentation**, already resolved in DECISION_LOG D-005; filesystem authoritative. |
| `DEVELOPMENT.md` default DB `vendorsaathi_dev` conflicts with preserved DB and planned `vendorsaathi_phase1` | **Pre-existing documentation/state conflict** requiring parent/owner correction; no DB was changed. |
| First `schema_migrations` probe used nonexistent column `description` | **Newly introduced audit-command error only**, corrected in the next read-only probe; no repository or DB impact. |
| Partial `backend/` and `admin_web/` files present with no verified build | **Newly introduced parallel work** (after audit scope started), not pre-existing; no pass/fail claim made. |
| Landing build | **Pass** (pre-audit baseline), not a failure. |
| Test suites | No failing test is claimed: no test command was executed for any codebase in this audit. |

---

## 8. Files/directories that must be preserved

1. `development/landing/` — byte-for-byte owner landing page, including `dist/`, `public/downloads/*.apk`, `vercel.json`, fonts and screenshots; add Admin Login/protected admin without replacing it.
2. `product_images/` — all 40 WebP assets, original filenames and bytes; official logo untouched; no overwrite/delete/rename.
3. `docs/` — all approved specifications, PRD `.docx`, `DECISION_LOG.md` (parent-owned) and duplicate README; this audit added only `docs/design/ASSET_MAPPING.md`.
4. `prompt.md` — owner instructions.
5. Container `vendorsaathi-dev-postgres`, its named volume, database `vendorsaathi_dev` and its 4 applied migrations; likewise do not touch older `vendorsaathi*` containers/databases/images.
6. Root `.gitignore`, `backend/` and `admin_web/` content created by parallel work — treat as in-progress work, not disposable scaffolding.

---

## 9. Blockers and outstanding items

- No Git repository: required branch/status/diff verification cannot be performed.
- Root `IMPLEMENTATION.md` missing; plan file lives at `docs/IMPLEMENTATION_PLAN.md`.
- No documented local workflow files (`compose.yaml`, `Makefile`, root `.env.example`); documented `make` commands are unavailable.
- No Flutter projects; both required apps are absent.
- Backend/admin scaffolding is partial and unverified; no build/test baseline exists.
- Preserved DB versus DEVELOPMENT.md default name must be resolved before migrations; new tests must target `vendorsaathi_phase1`.
- Asset-to-entity mapping requires human visual confirmation and owner confirmation of the final seed catalogue/categories before Storage upload.
- Requirements traceability matrix and full open-decision/risk register from PLAN-0.1 were not produced by this narrowly scoped audit; deferred to the parent session.

**End of REPOSITORY_AUDIT.md.**
