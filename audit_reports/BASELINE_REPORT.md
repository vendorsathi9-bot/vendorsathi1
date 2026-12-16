# VendorSaathi — Baseline Report (Phase 0 / PLAN-0004)

**Audit time:** 2026-11-30T00:26:29+05:30 (IST)
**Rule applied:** A build or test is reported as passed only when the command was actually executed. No result is inferred from file presence.

---

## 1. Toolchain (measured, read-only)

| Tool | Exact command | Result |
|---|---|---|
| Go | `go version` | `go1.27.4-X:nodwarf5 linux/amd64` |
| Flutter | `flutter --version` | `Flutter 3.47.9 • channel stable`; Framework revision `c197ca5199` (2026-10-29); Engine hash `9e025265bef30b838c0c1b68cad19decf97048f2`; Tools • Dart `3.13.7`; DevTools `2.60.0` |
| Dart | `dart --version` | `Dart SDK version: 3.13.7 (stable) (Thu Oct 22 14:28:57 2026 -0700) on "linux_x64"` |
| Node | `node -v` | `v26.13.1` |
| npm | `npm -v` | `12.2.2` |
| Docker | `docker version --format '{{.Server.Version}}'` | `29.9.3` |
| psql | `psql --version` | `psql (PostgreSQL) 18.7` |

---

## 2. Landing page build (the one executed build baseline)

**Command (executed in the parent session before this audit):**

```bash
cd development/landing && npm run build
```

**Result: PASSED.** `package.json` defines `build` as `tsc --noEmit && vite build`; both the TypeScript check and Vite production build completed. Output was written to `development/landing/dist/`.

**Reported/observed output sizes:**

- JavaScript: **371.16 kB** — `dist/assets/index-BzpLNWMI.js`, 371,366 bytes.
- CSS: **35.72 kB** — `dist/assets/index-B2iqc8hc.css`, 35,717 bytes.

**Scope caveat:** This audit did not re-run the command to avoid rewriting generated `dist/` files. No landing source, config, lockfile or asset was changed by the parent baseline run or by this auditor. Landing `package.json` has no `lint` or `test` script, so no lint/test result is claimed. `npm ci` was not executed in this audit.

---

## 3. Baselines deliberately not claimed

| Surface | Exact commands that would apply | Baseline status |
|---|---|---|
| Customer Flutter Android app | `dart format --set-exit-if-changed .`, `flutter analyze`, `flutter test`, Android build | **Not applicable — codebase absent at time of audit.** No Flutter project directory existed; no command was run and no pass/fail is claimed. |
| Shared Vendor & Delivery Agent Flutter Android app | Same commands in the second project | **Not applicable — codebase absent at time of audit.** No command was run. |
| Go backend | `gofmt -l ./...`, `go vet ./...`, `go test ./...`, `go build ./...` | **Not applicable — codebase absent at time of audit.** A partial `backend/` scaffold appeared during inspection (after the baseline scope was defined); no Go check was executed and no pass/fail is claimed. |
| Admin web | `npm ci`, `npm run lint`, `npm test`, `npm run build` | **Not applicable — codebase absent at time of audit.** A partial `admin_web/` scaffold appeared during inspection with no lockfile/`node_modules` observed; no npm command was run and no pass/fail is claimed. Note that `admin_web/package.json` currently declares `test` but no `lint` script. |
| Docker Compose | `docker compose config` | **Not applicable — codebase absent at time of audit** (`compose.yaml` missing). No Compose validation was run. |
| Backend/database integration tests | Project migration + integration test commands | **Not run.** Fresh `vendorsaathi_phase1` did not exist at audit time; preserved `vendorsaathi_dev` was not migrated, seeded or reset. |
| Git diff / status | `git status --short`, `git diff --stat`, `git diff` | **Not applicable — codebase absent at time of audit** as a Git repository: root has no `.git`; all Git probes failed with `fatal: not a git repository`. |

---

## 4. Read-only checks executed in this audit

| Command | Result |
|---|---|
| `find . -maxdepth 2 ...`; `find development/landing ...`; `find product_images -type f` | Repository tree inspected; 40 WebP assets counted. |
| `file product_images/*.webp`; `stat -c %s`; `sha256sum` | 40 valid WebP/VP8 files; dimensions and byte sizes captured; 0 duplicate hashes; total 3,996,074 bytes. Full table in `docs/design/ASSET_MAPPING.md`. |
| `docker ps -a`; `docker inspect vendorsaathi-dev-postgres` | `vendorsaathi-dev-postgres` running/healthy on `127.0.0.1:5434`; named volume present; two older containers exited. No container was started, stopped or recreated. |
| `docker exec ... psql ... information_schema.tables` | Preserved `vendorsaathi_dev` has 20 `public` tables. |
| `docker exec ... psql ... schema_migrations` | 4 migrations applied on 2026-11-29 18:04 UTC from a previous unavailable codebase. No migration was applied or modified. |
| `docker exec ... psql ... pg_database` | Databases: `postgres`, `template0`, `template1`, `vendorsaathi_dev`; `vendorsaathi_phase1` absent. |
| `cat package.json` (landing/admin), `cat vite.config.ts` (both), `cat .gitignore` | Build scripts/configuration confirmed; no secrets recorded in this report. |

---

## 5. Pre-existing vs newly introduced failures

- **Pre-existing:** no Git repository; missing root `IMPLEMENTATION.md`; stale singular `product_image/` path in IMAGE.md; DEVELOPMENT.md default DB name `vendorsaathi_dev` conflicting with the preserved database; absent `compose.yaml`, `Makefile`, root `.env.example`, `mobile/`, CI.
- **Newly introduced during parallel work, not yet verified:** partial `backend/` and `admin_web/` scaffolds and root `.gitignore`. These are not recorded as passes or failures because no build/test was run.
- **Audit-only command error (resolved):** the first migration probe selected a nonexistent `description` column and returned `ERROR: column "description" does not exist`; the corrected read-only query succeeded. No project file or database state changed.
- **Landing regression:** the executed build passed; this is the only verified build baseline.

---

## 6. Preservation statement

No file outside the four permitted audit documents was created or modified by this auditor. In particular, `development/landing/`, `product_images/`, `docs/DECISION_LOG.md`, the preserved PostgreSQL container/database and all owner-supplied assets were left unchanged.

**End of BASELINE_REPORT.md.**
