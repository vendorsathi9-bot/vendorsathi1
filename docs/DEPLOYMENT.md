# VendorSaathi Deployment Specification

**Document:** `DEPLOYMENT.md`  
**Product:** VendorSaathi  
**Specification baseline:** Product PRD v2.1 (29 November 2026)  
**Purpose:** Define how VendorSaathi is configured, built, migrated, deployed, verified, monitored, backed up, and recovered across local, CI, demo, staging, and production environments.

---

## 1. Document status and authority

### 1.1 Source of truth

The VendorSaathi PRD is the product source of truth. This document translates its confirmed platform and integration decisions into deployment procedures and adds clearly labelled engineering recommendations where the PRD does not prescribe an operational detail.

The supplied PRD has a version-label inconsistency: its cover identifies v2.1, while its document-control/footer material includes v2.0. Its body states that v2.1 supersedes v1.0 and v2.0. This deployment document follows the v2.1 requirements and records unresolved operational decisions rather than silently choosing product policy.

### 1.2 Decision labels

Throughout this document:

- **Confirmed** means explicitly stated in the PRD or subsequently confirmed by the project owner.
- **Engineering recommendation** means a suggested implementation practice, not an owner-approved product requirement.
- **TBD / owner decision** means the project owner must select or supply the value before the relevant release.
- **Verify** means the team must check the current provider plan, account capability, or deployed configuration before relying on it.

Do not convert a recommendation or TBD item into an assumed product commitment.

### 1.3 Deployment principles

1. Keep development, test, demo, staging, and production data and credentials isolated.
2. Never commit secrets, signing keys, service-role keys, payment secrets, or real customer data.
3. Deploy backward-compatible application changes before destructive database changes.
4. Run database migrations as a controlled release step, not independently in every API instance.
5. Persist time-sensitive business deadlines so they survive process restarts and deployments.
6. Never fabricate a successful payment, route distance, weather response, or external-provider result.
7. Treat the database as the source of truth for business data; do not ship demo business content as frontend arrays.
8. Preserve the existing landing page and its behaviour.
9. Deploy only the assets and features that belong to the approved PRD scope.
10. Verify the release using real API and UI flows, not only a successful build.

---

## 2. Confirmed deployment topology

### 2.1 Product components

| Component | Technology | Deployment target / status |
|---|---|---|
| Customer experience | Customer Flutter Android app | Independent Android build and distribution |
| Vendor experience | Shared Vendor & Delivery Agent Flutter Android app, Vendor role | One second independent Android project; not a separate vendor app |
| Delivery Agent experience | Shared Vendor & Delivery Agent Flutter Android app, Delivery Agent role | Same second independent Android project; not a separate agent app |
| Admin Dashboard | React + Vite | Hosting provider TBD |
| Public landing page | Existing project in `development/landing/` | Preserve and deploy; hosting arrangement to be confirmed with Admin frontend |
| Backend API | Go | Render |
| Primary database | PostgreSQL | Supabase |
| Object/file storage | Supabase Storage | Supabase |
| Payment gateway | Razorpay | Test Mode during development/demo |
| Routing/distance | OpenStreetMap + OSRM | External services |
| Weather | OpenWeather | External service |
| Google sign-in | Google OAuth | Google Cloud configuration |
| AI voice assistant | Groq hosted models | Server-side calls only |

### 2.2 Logical topology

```text
Android applications
  Customer app | Vendor & Delivery Agent app (separate role experiences)
              |
              | HTTPS REST API
              v
       Go API on Render
          |    |    \
          |    |     \---- External providers
          |    |            Razorpay
          |    |            OSRM / OpenStreetMap
          |    |            OpenWeather
          |    |            Groq
          |    |
          |    +---------- Supabase Storage
          |
          +--------------- Supabase PostgreSQL

Browser
  Public landing page
  Admin Login
  Protected Admin Dashboard
              |
              | HTTPS REST API
              v
       Go API on Render
```

This is a logical deployment view. It does not require every component to run in a separate cloud service.

### 2.3 Hosting decisions and unresolved items

**Confirmed:**
- Go API hosting: Render.
- PostgreSQL: Supabase.
- Object storage: Supabase Storage.
- Android clients: Flutter.
- Admin frontend: React + Vite.

**TBD / owner decision:**
- Admin/landing-page hosting provider.
- Production custom domains and DNS ownership.
- Transactional email provider and credentials.
- Whether the background scheduler runs inside the API process, as a separate Render worker, or as a controlled scheduled job.
- Production Razorpay activation and account configuration.
- Final production Groq model allowlist and model eligibility.
- OpenWeather plan and quota.
- Supabase plan, backup/PITR capability, and connection limits.

Do not describe the Admin Dashboard as deployed to Vercel unless that hosting decision is explicitly made.

---

## 3. Environments and isolation

### 3.1 Required environment separation

Maintain separate configuration and data boundaries for:

1. **Local development** — individual developer machines.
2. **Automated test / CI** — disposable databases and test credentials.
3. **Demo** — stable, synthetic, judge-ready dataset.
4. **Staging / pre-release** — production-like configuration using non-production accounts and data.
5. **Production** — real customers, vendors, agents, payments, and business records.

At minimum, demo and production must use different database projects or independently isolated databases, separate storage buckets/projects, and separate provider credentials. Prefer a separate Supabase project for each persistent environment.

### 3.2 Environment matrix

| Setting | Local | CI/Test | Demo | Staging | Production |
|---|---|---|---|---|---|
| `APP_ENV` | `local` | `test` | `demo` | `staging` | `production` |
| Database | Local disposable PostgreSQL or isolated Supabase dev DB | Ephemeral test DB | Dedicated demo DB | Dedicated staging DB | Production Supabase DB |
| Storage | Local/mock or dev bucket | Test bucket/mock | Demo bucket | Staging bucket | Production bucket |
| Razorpay | Test credentials or mocked adapter | Mock/test credentials | Test Mode only | Test Mode | Live only after explicit approval |
| Groq | Approved development key | Mock or restricted test key | Approved Groq key | Approved Groq key | Approved production key |
| OAuth | Development OAuth client | Test configuration | Demo OAuth config if used | Staging OAuth client | Production OAuth client |
| Data | Synthetic | Synthetic | Seeded synthetic | Synthetic/anonymized | Real operational data |
| Reset | Allowed | Allowed | Controlled demo reset only | Controlled | Prohibited by ordinary app/seed tooling |

### 3.3 Environment configuration rules

- Configuration must be injected at runtime or build time through environment-specific configuration.
- Do not infer production mode from a hostname or frontend route.
- The backend must validate `APP_ENV` at startup and fail closed if a required production setting is missing.
- The backend must reject demo reset, destructive seed, fixture loading, or sample-data deletion in staging and production.
- CI must never connect to production databases or production storage.
- Demo credentials must not be the same as production credentials.
- Avoid sharing one provider secret across unrelated environments.
- Never use production customer or vendor data in demo screenshots or test fixtures.

### 3.4 Environment naming and resource naming

**Engineering recommendation:** use explicit names such as:

- `vendorsaathi-dev`
- `vendorsaathi-test`
- `vendorsaathi-demo`
- `vendorsaathi-staging`
- `vendorsaathi-prod`

Apply the environment suffix consistently to Supabase projects, storage buckets, OAuth clients, Render services, log labels, and secret groups.

---

## 4. Repository and deployment preparation

### 4.1 Inspect the repository before changing deployment files

Before adding or modifying deployment configuration, OpenCode must inspect the existing repository:

- `go.mod` and Go command entry points.
- Existing `Dockerfile` and `.dockerignore`.
- Existing `docker-compose.yml` or `compose.yaml`.
- Migration runner and migration directory.
- Existing health/readiness endpoints.
- Flutter app directories for both apps, package configuration, Android Gradle files, and signing setup.
- React/Vite Admin frontend directory and build scripts.
- Existing landing page under `development/landing/`.
- Existing CI workflows.
- Existing environment examples and configuration loaders.
- Existing logging, metrics, and shutdown implementation.

Reuse working infrastructure where possible. Do not replace or regenerate files merely because this specification shows an example.

### 4.2 Existing landing page preservation

The project owner has already developed a landing page and will place it under `development/landing/`.

Deployment work must:

1. Inspect the existing source and determine its framework, build command, output directory, routes, assets, design tokens, animations, and dependencies.
2. Preserve its visual identity, responsive behaviour, content, and existing interactions.
3. Keep the landing page as the public entry point.
4. Add or retain an Admin Login entry point.
5. Route successful Super Admin authentication to the protected Admin Dashboard.
6. Keep unauthenticated users out of protected Admin routes.
7. Avoid rebuilding the landing page from scratch.
8. Avoid destructive refactors or replacing the current design with a generic dashboard template.
9. Add regression checks for the landing page after deployment.

The landing page and Admin Dashboard are distinct product surfaces: keep the preserved landing build in `development/landing/` as the public entry point served at `/` by the React + Vite Admin deployment, with protected routes under `/admin`.

Suggested route structure, subject to the existing application:

```text
/                 Public landing page
/admin/login      Super Admin login
/admin            Protected Admin dashboard
/admin/vendors    Vendor management
/admin/agents     Delivery Agent management
/admin/orders     Order management
/admin/settings   Platform settings
```

Do not assume this exact route structure if the existing app already has a coherent routing system. Preserve existing routes and adapt carefully.

### 4.3 Asset preparation

The project owner will place product images, banners, and other supplied project assets in the root `product_images/` directory.

Deployment preparation must:

- Inventory every supplied file.
- Identify its intended screen, product, banner, or content use.
- Preserve the official logo without redesigning it.
- Validate image formats and dimensions.
- Detect duplicates and broken files.
- Compress/resize only where appropriate and without unacceptable visual quality loss.
- Upload approved production assets to the correct Supabase Storage bucket.
- Persist stable object keys or asset references in PostgreSQL.
- Use storage URLs or a controlled backend delivery mechanism at runtime.
- Never use a developer's local filesystem path as a production image URL.
- Never leave a local `product_images/...` path embedded in deployed product records.
- Avoid substituting random stock images or generic placeholders for supplied assets.

Maintain an asset mapping file as a release artifact, recording source filename, target object key, associated entity/component, visibility, and upload result.

---

## 5. Local development deployment

### 5.1 Prerequisites

Recommended local tools:

- Git.
- Go version compatible with the repository's `go.mod`.
- Flutter SDK version compatible with the project.
- Android SDK and Android build tools.
- Node.js version compatible with the Admin frontend lockfile and package metadata.
- PostgreSQL, either local installation or Docker.
- Docker Engine and Docker Compose plugin if using containers.
- Access to isolated development credentials for integrations.
- Android device or emulator for Flutter validation.

Do not upgrade major toolchain versions as part of deployment work without checking project compatibility.

### 5.2 Local PostgreSQL

The team may run PostgreSQL locally through Docker Compose or connect to an isolated Supabase development project.

If Docker Compose is used:

- Keep database data in a named volume.
- Use a non-default host port if the developer already has PostgreSQL on `5432`.
- Keep local passwords in an ignored `.env` file.
- Do not expose the local database to public network interfaces.
- Provide a health check and wait for PostgreSQL readiness before migrations.
- Do not assume a particular host port; read it from local configuration.

Example local-only Compose service:

```yaml
services:
  postgres:
    image: postgres:16-alpine
    restart: unless-stopped
    environment:
      POSTGRES_DB: vendorsaathi
      POSTGRES_USER: vendorsaathi
      POSTGRES_PASSWORD: ${POSTGRES_PASSWORD}
    ports:
      - "${POSTGRES_HOST_PORT:-5433}:5432"
    volumes:
      - vendorsaathi_postgres_data:/var/lib/postgresql/data
    healthcheck:
      test: ["CMD-SHELL", "pg_isready -U vendorsaathi -d vendorsaathi"]
      interval: 5s
      timeout: 3s
      retries: 20

volumes:
  vendorsaathi_postgres_data:
```

This is an example, not a requirement to replace an existing Compose file. Check the actual image and volume conventions for the selected PostgreSQL version.

### 5.3 Local startup order

Recommended sequence:

1. Check out the intended branch and inspect the working tree.
2. Copy the environment template to an ignored local environment file.
3. Populate local-only secrets.
4. Start PostgreSQL.
5. Wait for database health.
6. Run database migrations once.
7. Start the Go API.
8. Start the Admin frontend.
9. Run each Flutter app on an emulator or device.
10. Verify health, authentication, and one safe end-to-end workflow.

Example commands must be adapted to the actual repository structure:

```bash
docker compose up -d postgres
docker compose ps

# Run the repository's migration command.
go run ./cmd/migrate

# Run the API using the repository's documented entry point.
go run ./cmd/api
```

For a Vite frontend:

```bash
npm ci
npm run dev
```

For each Flutter app:

```bash
flutter pub get
flutter run
```

Do not run a destructive reset command against a shared database.

### 5.4 Local mobile networking

- Android emulator `localhost` is not the developer host's `localhost`; configure the emulator host bridge or a reachable LAN address.
- A physical device must use a reachable development machine address or a secure development tunnel.
- Do not embed a temporary tunnel URL into a production build.
- Keep API base URLs environment-specific.
- Use HTTPS for remote test environments.
- Avoid disabling TLS validation in release builds.

### 5.5 Local environment files

- Commit `.env.example` with placeholder values only.
- Add real `.env`, local secret files, service account files, and signing materials to `.gitignore`.
- Check `git status` and staged changes before every commit.
- Use secret scanning in CI.
- Never paste production secrets into issue trackers, source files, screenshots, or logs.

---

## 6. Supabase PostgreSQL deployment

### 6.1 Project setup

Create or identify the correct Supabase project for each persistent environment.

For each project, record securely:

- Project URL.
- Project reference.
- Database host and port.
- Database name.
- Database username.
- Direct connection string, if available.
- Pooler connection string, if used.
- TLS/SSL requirements.
- Storage bucket names.
- Public/ private bucket policies.
- Backup and point-in-time recovery capabilities.
- Connection and compute limits.

Do not put secret connection details in this committed document.

### 6.2 Connection selection

Use the connection type appropriate to the runtime and provider limits.

- A direct database connection may be appropriate for migrations or long-lived server connections when network compatibility permits.
- A transaction pooler may be appropriate for application workloads that create many short-lived connections.
- Verify the selected pooler mode and driver compatibility before production.
- Do not assume session-level features work through transaction pooling.
- Set a bounded Go connection pool and sensible connection lifetime.
- Ensure the total possible connections across all Render instances and workers remain below the database limit, leaving capacity for migrations and administrative access.

**Engineering recommendation:** configure a conservative pool, then tune it using observed workload and Supabase plan limits rather than setting a large arbitrary maximum.

### 6.3 Database credentials and privileges

- Use a dedicated application database role where practical.
- Do not run the application as a database owner or superuser.
- Keep migration privileges separate from normal runtime privileges where feasible.
- Store the database password only in the backend service's secret configuration.
- Require TLS/SSL for remote connections according to Supabase's supported configuration.
- Rotate credentials if they are exposed or staff access changes.
- Do not log full connection strings.

### 6.4 Schema migrations

The project has a Go migration runner in its prior implementation context. Inspect the current repository and reuse the actual runner if it exists and is valid.

Migration rules:

1. Migrations are versioned and committed.
2. Each migration has a unique, ordered identifier.
3. The migration runner records applied versions.
4. Only one migration process should run against an environment at a time.
5. Migrations must be applied before application code requires the new schema.
6. Production migrations must be reviewed and backed up according to risk.
7. Do not run migrations automatically from every API replica on startup.
8. Do not edit a migration that has already been applied in a shared environment; add a new forward migration.
9. Test migrations against a clean database and a copy of the previous schema.
10. Prefer expand-and-contract migrations for changes that span application releases.

**Recommended release order:**

```text
Build and test new application version
            |
            v
Backup / verify recovery point
            |
            v
Run one migration job
            |
            v
Verify migration version and schema
            |
            v
Deploy compatible API version
            |
            v
Deploy frontend/mobile release as applicable
            |
            v
Run smoke tests
```

### 6.5 Migration rollback

- Prefer forward-fix migrations for production.
- A down migration may be useful for local/test environments, but it is not automatically safe for production.
- Never drop or rewrite data merely to make a rollback convenient.
- If a schema migration is destructive or irreversible, document the recovery plan and require explicit approval before applying it.
- Keep the previous application release available for rollback only when it remains compatible with the migrated schema.
- If the old application cannot work with the new schema, roll forward with a fix rather than deploying incompatible code.

### 6.6 Backups and recovery

**Verify** the actual Supabase plan's backup retention and point-in-time recovery features before promising a recovery point or recovery time.

Operational requirements:

- Establish a documented backup schedule and retention period.
- Take an additional backup or export before high-risk schema/data changes where supported.
- Restrict backup access.
- Do not store database dumps in public repositories or public object buckets.
- Encrypt backup artifacts at rest and in transit.
- Test restoration to a separate environment.
- Record restoration steps and the last successful restore test.
- Define owner-approved Recovery Point Objective (RPO) and Recovery Time Objective (RTO); these values are TBD until approved.
- Verify that restored database records remain consistent with required Storage assets and external payment records.

A backup is not proven usable until a restore test succeeds.

---

## 7. Supabase Storage deployment

### 7.1 Bucket design

Create environment-specific buckets. Exact bucket names and access rules must match the implementation's storage policy.

Classify assets before choosing public/private access:

- Public product/catalogue images and approved banners may use a public-read bucket if the owner accepts public distribution.
- Vendor verification documents, agent licence documents, identity documents, and other sensitive uploads must be private.
- Payment evidence or other sensitive business records must not be placed in a public bucket.
- Temporary uploads should have lifecycle/cleanup rules where supported.

Do not make a bucket public merely to simplify frontend rendering.

### 7.2 Upload workflow

1. Validate file type, size, and ownership in the Go backend.
2. Generate a safe object key; do not trust a user-supplied path.
3. Upload using server-side credentials or a narrowly scoped signed upload flow.
4. Persist the object key and metadata in PostgreSQL.
5. Return a public URL only for assets intended to be public, or a short-lived signed URL for private assets.
6. Enforce authorization whenever a private asset is requested.
7. Clean up orphaned uploads and deleted records according to a controlled process.

### 7.3 Service-role key

The Supabase service-role key is privileged.

- Store it only on trusted server infrastructure.
- Never put it in Flutter, React/Vite, browser bundles, source maps, public configuration, or mobile build arguments.
- Never expose it through an API response.
- Restrict access to the Render backend and approved operational tooling.
- Rotate it if exposed.
- Use the public anon key only where the chosen client-side Supabase feature and policy explicitly require it; the application API should remain the normal business-data boundary.

### 7.4 Asset migration/release

Before a release:

- Confirm the correct environment bucket.
- Run the asset inventory and mapping check.
- Confirm every referenced object exists.
- Confirm public/private access is correct.
- Confirm no database record references a local developer path.
- Confirm private documents cannot be fetched by another customer, vendor, or agent.
- Confirm deleted/replaced assets do not leave unintended public copies.

---

## 8. Go API deployment on Render

### 8.1 Service configuration

Create a Render service for the Go API and connect it to the intended repository and deployment branch.

Configure:

- Build command based on the actual Go module and repository.
- Start command for the compiled API binary or supported Go entry point.
- `APP_ENV`.
- `PORT`.
- Database connection.
- Storage credentials.
- Provider credentials.
- CORS origins.
- Session/JWT secrets as required by the actual authentication design.
- Logging level and release identifier.

Do not copy commands from this document without checking the repository's actual command paths.

### 8.2 Build strategy

**Engineering recommendation:** build a reproducible Linux binary during the Render build process or use a multi-stage Docker build if the repository already uses Docker.

Build requirements:

- Pin or constrain the Go toolchain version.
- Use the committed `go.mod` and `go.sum`.
- Build with module verification.
- Run tests and static checks before deployment.
- Avoid including local development files or credentials in the image.
- Use a non-root runtime user if deploying a container and if compatible with the service.
- Keep runtime images small and patch base images regularly.

Example commands, subject to repository paths:

```bash
go mod download
go test ./...
go vet ./...
go build -o bin/vendorsaathi ./cmd/api
```

A Docker deployment must use a `.dockerignore` that excludes `.git`, local `.env` files, build output not needed at runtime, private keys, and local data directories.

### 8.3 Port binding

Render supplies a runtime port through its environment configuration.

- The Go server must read `PORT`.
- Bind to the expected interface (normally `0.0.0.0`) rather than only `127.0.0.1`.
- Fail clearly if the port is invalid.
- Do not hardcode a production port.
- Keep local defaults separate from hosted configuration.

### 8.4 Health and readiness

Provide separate checks where appropriate:

- **Liveness:** process is running and can respond.
- **Readiness:** the API can safely serve traffic; required dependencies are available or the service can degrade safely.

Suggested endpoints (use existing API conventions if already established):

```text
GET /health
GET /ready
```

Health responses must not expose credentials, database URLs, internal stack traces, or sensitive provider metadata.

Readiness should check essential dependencies without making a slow or expensive third-party call on every probe. Provider-specific health should be exposed through protected diagnostics or metrics, not by leaking internal details publicly.

### 8.5 Graceful shutdown

The API must:

- Handle termination signals.
- Stop accepting new requests.
- Allow in-flight requests a bounded period to complete.
- Stop background loops cleanly.
- Close database connections.
- Avoid acknowledging work that was not committed.
- Ensure a deployment restart does not erase business deadlines or queued work.

### 8.6 Render secrets and configuration

Set secrets in Render's environment configuration or an approved secret-management mechanism.

Do not:

- Commit secrets to Git.
- Put secrets in Docker build arguments or image layers.
- print secrets in build logs.
- return secrets from diagnostic endpoints.
- put backend secrets in frontend build variables.

Use separate Render services or environment groups for demo, staging, and production where appropriate. Verify the exact isolation model before connecting any service to a database.

### 8.7 Scaling and connection budgets

Before adding API instances:

- Calculate the combined PostgreSQL connection pool maximum.
- Confirm Supabase connection limits.
- Check whether in-process scheduled tasks would execute more than once.
- Ensure idempotency for payment webhooks and business commands.
- Confirm the application does not depend on local disk persistence.
- Verify that file uploads use Supabase Storage, not an ephemeral Render filesystem.

Do not scale horizontally until shared state, timers, and background jobs are safe across multiple instances.

---

## 9. Durable timers and background processing

VendorSaathi has time-sensitive business rules, including:

- Vendor response timeout: 10 minutes.
- UPI payment timeout: 10 minutes after the relevant accepted-order payment flow begins.
- Delivery request acceptance window: 10 minutes.
- Other order, payment, and delivery state transitions defined by the PRD.

### 9.1 Do not use in-memory timers as the source of truth

An in-memory `time.After`, ticker, or goroutine timer is not sufficient for a business deadline. It can be lost when:

- Render restarts the process.
- A deployment replaces an instance.
- The service crashes.
- The application scales to multiple instances.
- A request is retried or processed twice.

Persist the deadline and relevant state in PostgreSQL.

### 9.2 Recommended timer model

For each timed workflow, persist:

- Entity identifier.
- Current state.
- Deadline timestamp in UTC.
- Timer/work item type.
- Attempt count or processing status if needed.
- Last processing timestamp.
- Completion/cancellation marker.
- Idempotency key or unique constraint to prevent duplicate effects.

A worker should periodically claim due work using a concurrency-safe database operation, verify the entity is still in the expected state, and apply the transition transactionally.

**Engineering recommendation:** use a database-backed worker or a separate Render background worker. The final process arrangement is TBD. If the worker runs in the API process, use a single-leader/locking mechanism so multiple API replicas do not execute the same scheduled task independently.

### 9.3 Timer processing rules

- Store UTC timestamps; render local times in the relevant UI.
- Re-check the current business state at execution time.
- A late worker must process overdue deadlines safely.
- Use transactions and row-level locking where required.
- Make each transition idempotent.
- Record audit events for important automatic transitions.
- Do not let a stale timer cancel an order that has already advanced.
- Do not rely on the device clock for server-owned deadlines.
- Monitor worker lag and overdue task count.
- Alert on repeated failures.

### 9.4 Deployment acceptance

Before production, prove that each critical timer survives:

1. API process restart.
2. Worker restart.
3. Deployment while a timer is pending.
4. Two workers attempting to claim the same due task.
5. A state change that makes the timer obsolete.
6. A delayed worker processing an overdue task.

---

## 10. Admin and landing-page frontend deployment

### 10.1 Hosting provider

**TBD / owner decision:** select the Admin/landing-page hosting provider. Do not assume Vercel or Netlify is selected.

The chosen host must support:

- HTTPS and custom domains.
- React/Vite static build output.
- SPA route fallback/rewrites.
- Environment-specific frontend configuration.
- Build logs and deployment rollback.
- Secure integration with the Go API.
- Appropriate caching and security headers.

### 10.2 Build configuration

Inspect the existing frontend's package manager and lockfile. Use the matching package manager and a deterministic install command.

Typical Vite build:

```bash
npm ci
npm run build
```

Use the actual scripts and output directory from the project. Do not assume `dist/` if the project configuration changes it.

### 10.3 SPA route fallback

If the Admin Dashboard uses client-side routing, configure the host to serve the application entry point for valid application routes such as `/admin/orders`.

Do not rewrite API paths to the frontend application. The API should remain on its own origin or clearly separated path.

### 10.4 Frontend environment variables

Only public configuration belongs in the browser bundle, for example:

- API base URL.
- Public OAuth client identifier where required.
- Public asset base URL.
- Non-secret feature configuration.

Never expose:

- Supabase service-role key.
- Database URL/password.
- Razorpay secret key.
- Groq API key.
- Google OAuth client secret.
- JWT signing secret.
- Private storage credentials.

Vite variables prefixed for browser exposure are public. Treat every value compiled into JavaScript as readable by users.

### 10.5 Admin access

- Public landing page remains accessible.
- Admin Login is reachable from the public entry point.
- Admin routes require authenticated Super Admin authorization.
- The frontend must not be the authorization boundary; the Go API enforces role permissions on every protected request.
- Refreshing a protected route must preserve the correct auth flow without bypassing checks.
- Logout must invalidate or revoke the relevant session according to the selected auth design.
- Do not store long-lived sensitive tokens in insecure browser storage without a documented security decision.
- Use the final `SECURITY.md` token/session policy.

### 10.6 Frontend release verification

- Landing page loads at `/`.
- Existing layout, animations, interactions, and responsive behaviour remain intact.
- Admin Login is reachable.
- Invalid credentials are rejected.
- Successful Super Admin login reaches the dashboard.
- Unauthenticated access to protected routes redirects to login.
- A non-admin account cannot use Admin APIs.
- Deep links and page refreshes work.
- API CORS allows only the intended origins.
- Browser console contains no leaked secrets or critical runtime errors.

---

## 11. Flutter Android build and release

### 11.1 Application model

The product uses two independent Flutter Android applications: the Customer App and a shared Vendor & Delivery Agent App with separate role-based experiences. Do not create a separate Vendor app, a separate Delivery Agent app, or a third Android application.

Each app must resolve the authenticated user's role from trusted backend identity/authorization data. After authentication, the shared app shows the Vendor or Delivery Agent experience for the authorized role; Vendor and Agent permissions remain separate and backend-enforced. A local role selector is not an authorization mechanism.

### 11.2 Build variants

Maintain environment-specific configurations for:

- Local development.
- Demo.
- Staging.
- Production.

Each build must point to the correct API base URL and use only the credentials intended for that environment.

Do not ship development endpoints or debug settings in production.

### 11.3 Android release preparation

Before release:

- Confirm the application ID/package name for each app separately.
- Confirm each app's name, icon, splash screen, and version.
- Review Android permissions and justify each permission.
- Verify minimum and target SDK compatibility.
- Confirm network security configuration.
- Verify speech recognition and TTS behaviour on supported devices.
- Test Kannada, English, Hindi UI localization.
- Test customer voice search in the Customer App and vendor-scoped assistant tools on the Vendor side of the shared app; the Agent role has no additional conversational business-action scope.
- Test voice assistant Kannada/English/code-mixed behaviour on supported devices.
- Test Tap-to-Read separately from the AI Voice Assistant in supported apps.
- Test permission denial and unavailable speech services.
- Verify the app does not require always-on microphone access.
- Check that no API secrets are embedded in the APK/AAB.

### 11.4 Signing keys

- Create and protect a separate Android release signing key for each app.
- Keep the keystore and passwords outside the repository.
- Store them in an approved secret store or restricted release environment.
- Restrict access to release maintainers.
- Back up signing material securely.
- Do not regenerate or replace the production signing key casually.
- Document key recovery and ownership.
- Use debug signing only for local development.

### 11.5 Build artifacts

Typical commands, adapted to the repository and run separately in each Flutter project:

```bash
flutter pub get
flutter analyze
flutter test
flutter build apk --release
flutter build appbundle --release
```

The Android App Bundle is generally appropriate for Play distribution; APK may be useful for controlled direct demo installation. Verify the intended distribution channel before choosing the final artifact.

### 11.6 Release distribution

**TBD / owner decision:** select the distribution channel (for example, internal testing, closed testing, or direct controlled APK distribution).

For every app release, record:

- Git commit.
- Version name and version code.
- Build environment.
- Build timestamp.
- Signing identity/key version (never the secret).
- API environment.
- Test report.
- Artifact checksum.
- Release notes.

### 11.7 Mobile configuration and secret safety

Each mobile app may contain public API endpoints and public identifiers. It must not contain:

- Groq API key.
- Razorpay secret key.
- Supabase service-role key.
- Database credentials.
- Google OAuth client secret.
- Server signing keys.

All privileged external-provider calls must go through the Go backend.

---

## 12. External provider deployment configuration

### 12.1 Razorpay

**Confirmed:** development and demo use Razorpay Test Mode.

Deployment requirements:

- Use test keys for local, CI, demo, and staging.
- Store key ID and key secret on the backend where required.
- Never place the key secret in Flutter or React.
- Configure the correct webhook URL and secret for each environment.
- Verify webhook signatures server-side.
- Verify payment status with the provider/server-side verification flow before marking an order paid.
- Make webhook handling idempotent.
- Store provider payment/order identifiers and reconciliation metadata.
- Do not treat a browser redirect or client callback as proof of payment.
- Do not use live credentials in demo.
- Do not claim a test payment is a real settlement.
- Before enabling production live payments, require explicit owner approval and complete account/KYC/settlement/webhook verification.

### 12.2 Google OAuth

- Create separate OAuth client configuration for development, demo, staging, and production as appropriate.
- Register exact authorized origins and redirect URIs.
- Keep OAuth client secrets on the backend if the chosen flow requires them.
- Never embed a client secret in the mobile or browser application.
- Verify identity tokens and issuer, audience, expiry, and signature server-side.
- Restrict redirect URIs to the expected domains.
- Test account cancellation, invalid token, expired token, and unverified account cases.

### 12.3 OpenStreetMap and OSRM

- Configure OSRM base URL through backend environment configuration.
- Use only actual returned road-route distance for fee/earnings calculations.
- Do not substitute straight-line distance when OSRM fails.
- Follow the PRD failure policy: retry, then return a clear error or manual-delivery path as applicable; do not fabricate a distance.
- Apply request timeouts and bounded retries.
- Cache only where permitted and where route freshness/business correctness remain valid.
- Review service usage policies and capacity before production traffic.
- Do not assume a public OSRM endpoint provides a production SLA. Select or operate an appropriate service if reliability/volume requires it; this is an operational decision to validate.

### 12.4 OpenWeather

- Keep the API key on the backend.
- Configure location and units according to the feature's approved requirements.
- Apply timeouts, bounded retries, and quota-aware handling.
- Treat weather as unavailable when the provider fails; do not fabricate weather data.
- Verify the selected plan, quotas, attribution, and production usage rights before launch.

### 12.5 Groq

- Groq is the only approved hosted LLM provider in the current architecture.
- Keep the Groq key exclusively on the Go backend.
- Use an explicit allowlist of benchmarked and account-eligible models.
- Candidate models include `openai/gpt-oss-20b`, `openai/gpt-oss-120b`, and `qwen/qwen3.8-27b`; actual model identifiers, availability, rate limits, and account eligibility must be verified before deployment.
- Configure primary and fallback models only from the approved allowlist.
- Automatically fall back only to another approved, eligible Groq model when the configured failure/limit conditions are met.
- Do not silently switch to another hosted AI provider.
- Do not silently incur paid inference or exceed an approved budget.
- Monitor rate limits and provider errors without logging API keys or sensitive conversation content.

### 12.6 Transactional email

The PRD leaves the transactional email provider to be selected.

Before implementing email delivery:

- Select the provider.
- Confirm sender domain and verification.
- Configure SPF, DKIM, and DMARC as appropriate.
- Store credentials only on the backend.
- Define retry and bounce handling.
- Avoid logging message contents or sensitive user data.
- Do not block core order state transitions indefinitely because email delivery is unavailable.

Do not invent a provider or add general push/SMS/email features beyond the approved product scope.

---

## 13. Environment variable inventory

This section defines names/categories to standardize configuration. Exact names must be aligned with the repository's config loader. Values below are placeholders, not working credentials.

### 13.1 Backend core

| Variable | Purpose | Secret? |
|---|---|---|
| `APP_ENV` | `local`, `test`, `demo`, `staging`, or `production` | No |
| `PORT` | HTTP listener port supplied by host | No |
| `LOG_LEVEL` | Logging verbosity | No |
| `DATABASE_URL` | PostgreSQL connection string | **Yes** |
| `DB_MAX_OPEN_CONNS` | Upper bound for Go DB pool | No |
| `DB_MAX_IDLE_CONNS` | Idle pool size | No |
| `DB_CONN_MAX_LIFETIME` | Connection lifetime | No |
| `CORS_ALLOWED_ORIGINS` | Exact allowed browser origins | No |
| `SESSION_SECRET` or equivalent | Session/token signing secret, if used | **Yes** |
| `ENCRYPTION_KEY` | Application encryption key, only if required by design | **Yes** |
| `PUBLIC_APP_URL` | Public web origin | No |
| `API_BASE_URL` | Canonical API origin | No |
| `RELEASE_VERSION` | Build/commit identifier | No |

### 13.2 Supabase

| Variable | Purpose | Secret? |
|---|---|---|
| `SUPABASE_URL` | Supabase project URL | No |
| `SUPABASE_ANON_KEY` | Public anon key, only where required | Public identifier/key; still configure carefully |
| `SUPABASE_SERVICE_ROLE_KEY` | Privileged server-side key | **Yes** |
| `SUPABASE_STORAGE_BUCKET_PUBLIC` | Public asset bucket name | No |
| `SUPABASE_STORAGE_BUCKET_PRIVATE` | Private document bucket name | No |

### 13.3 Razorpay

| Variable | Purpose | Secret? |
|---|---|---|
| `RAZORPAY_MODE` | `test` or approved `live` | No |
| `RAZORPAY_KEY_ID` | Provider key identifier | Treat as restricted configuration |
| `RAZORPAY_KEY_SECRET` | Provider secret | **Yes** |
| `RAZORPAY_WEBHOOK_SECRET` | Webhook signature secret | **Yes** |

### 13.4 OAuth

| Variable | Purpose | Secret? |
|---|---|---|
| `GOOGLE_OAUTH_CLIENT_ID` | OAuth client identifier | Usually public identifier |
| `GOOGLE_OAUTH_CLIENT_SECRET` | OAuth client secret, if required by flow | **Yes** |
| `GOOGLE_OAUTH_REDIRECT_URI` | Registered redirect URI | No |

### 13.5 External services

| Variable | Purpose | Secret? |
|---|---|---|
| `OSRM_BASE_URL` | Routing service base URL | No |
| `OPENWEATHER_API_KEY` | Weather provider key | **Yes** |
| `GROQ_API_KEY` | Groq API key | **Yes** |
| `GROQ_PRIMARY_MODEL` | Approved primary model ID | No |
| `GROQ_FALLBACK_MODELS` | Approved fallback model IDs | No |
| `GROQ_REQUEST_TIMEOUT` | Provider request timeout | No |

### 13.6 Worker and operational configuration

| Variable | Purpose | Secret? |
|---|---|---|
| `WORKER_ENABLED` | Whether this service runs worker duties | No |
| `WORKER_POLL_INTERVAL` | Due-work polling interval | No |
| `WORKER_BATCH_SIZE` | Maximum due tasks claimed per batch | No |
| `WORKER_LOCK_TTL` | Worker lock/lease duration, if used | No |
| `DEMO_SEED_ENABLED` | Explicit demo seed permission | No |
| `DEMO_RESET_ENABLED` | Explicit demo reset permission | No |
| `MAIL_PROVIDER_API_KEY` | Selected email provider credential, if applicable | **Yes** |
| `MAIL_FROM_ADDRESS` | Verified sender address | No |

### 13.7 Frontend variables

Only public values may be compiled into the React/Vite bundle. Example:

```dotenv
VITE_API_BASE_URL=https://api.example.invalid
VITE_PUBLIC_ASSET_BASE_URL=https://assets.example.invalid
```

The `.invalid` domain is a placeholder. Never add backend secrets to `VITE_*` variables.

### 13.8 Flutter configuration

Maintain configuration separately for the Customer app and the shared Vendor & Delivery Agent app. Use build-time environment configuration or a controlled configuration file in each project for public values such as:

- API base URL.
- Environment name.
- Public OAuth client ID, if required.
- Public feature configuration.

Do not put provider secrets in Dart constants, assets, remote config, or build arguments.

### 13.9 Example environment template

A committed `.env.example` may look like this:

```dotenv
APP_ENV=local
PORT=8080
LOG_LEVEL=debug

DATABASE_URL=postgresql://USER:PASSWORD@HOST:5432/DATABASE?sslmode=require
DB_MAX_OPEN_CONNS=10
DB_MAX_IDLE_CONNS=5
DB_CONN_MAX_LIFETIME=30m

CORS_ALLOWED_ORIGINS=http://localhost:5173
PUBLIC_APP_URL=http://localhost:5173
API_BASE_URL=http://localhost:8080

SUPABASE_URL=https://PROJECT_REF.supabase.co
SUPABASE_ANON_KEY=PUBLIC_ANON_KEY
SUPABASE_SERVICE_ROLE_KEY=REPLACE_LOCALLY
SUPABASE_STORAGE_BUCKET_PUBLIC=public-assets
SUPABASE_STORAGE_BUCKET_PRIVATE=private-documents

RAZORPAY_MODE=test
RAZORPAY_KEY_ID=TEST_KEY_ID
RAZORPAY_KEY_SECRET=REPLACE_LOCALLY
RAZORPAY_WEBHOOK_SECRET=REPLACE_LOCALLY

GOOGLE_OAUTH_CLIENT_ID=CLIENT_ID
GOOGLE_OAUTH_CLIENT_SECRET=REPLACE_LOCALLY
GOOGLE_OAUTH_REDIRECT_URI=http://localhost:8080/auth/google/callback

OSRM_BASE_URL=https://router.project-osrm.org
OPENWEATHER_API_KEY=REPLACE_LOCALLY

GROQ_API_KEY=REPLACE_LOCALLY
GROQ_PRIMARY_MODEL=APPROVED_MODEL_ID
GROQ_FALLBACK_MODELS=APPROVED_FALLBACK_MODEL_ID
GROQ_REQUEST_TIMEOUT=20s

WORKER_ENABLED=false
WORKER_POLL_INTERVAL=5s
WORKER_BATCH_SIZE=50

DEMO_SEED_ENABLED=false
DEMO_RESET_ENABLED=false
```

This template is illustrative. Remove variables not used by the implementation, add required variables discovered in the actual config loader, and never commit real values.

---

## 14. CORS, TLS, domains, and HTTP security

### 14.1 TLS

- All public production web and API traffic must use HTTPS.
- Redirect HTTP to HTTPS at the hosting edge where supported.
- Use valid certificates and automatic renewal.
- Do not disable certificate validation in clients.
- Use secure cookies when cookie-based authentication is selected.
- Ensure webhook endpoints use HTTPS.

### 14.2 CORS

- Allow only the known Admin and landing-page origins.
- Use environment-specific origin lists.
- Do not use wildcard origins with credentialed requests.
- Allow only required methods and headers.
- Avoid reflecting arbitrary `Origin` values.
- Keep mobile API access independent of browser CORS rules; CORS is not API authorization.

### 14.3 Domain configuration

**TBD:** final domains are not yet selected.

Once selected:

- Configure DNS records at the domain owner.
- Configure the frontend host's domain verification.
- Configure the API domain on Render.
- Register exact OAuth redirect URIs.
- Configure Razorpay webhook URL.
- Configure allowed CORS origins.
- Verify TLS certificates.
- Confirm no environment points to another environment's API or database.

### 14.4 Security headers

Configure appropriate headers at the frontend host and/or Go API, including where compatible:

- Content Security Policy.
- Strict-Transport-Security.
- X-Content-Type-Options.
- Referrer-Policy.
- Frame restrictions through CSP `frame-ancestors`.
- Appropriate cache-control for private/admin responses.

Test CSP against the actual landing page's scripts, styles, fonts, image hosts, animation libraries, and OAuth flows before enforcing it. Do not use an overly permissive policy as a permanent shortcut.

### 14.5 Rate limits and abuse controls

- Apply backend rate limits to authentication, OTP or verification endpoints if implemented, assistant requests, upload endpoints, and sensitive mutation endpoints.
- Apply provider-specific request limits.
- Make limits environment-configurable.
- Do not rely on frontend throttling.
- Monitor repeated authentication failures and suspicious request bursts.
- Avoid blocking legitimate multi-step order flows with overly broad limits.

---

## 15. CI/CD pipeline

### 15.1 Pipeline goals

CI/CD must make releases reproducible and prevent untested code or incorrect environment configuration from reaching production.

### 15.2 Pull request checks

Recommended checks:

**Go backend**
- Formatting check.
- `go test ./...`.
- `go vet ./...`.
- Build.
- Static analysis/linting selected by the project.
- Migration validation.
- Secret scanning.
- Dependency vulnerability scanning.

**Flutter — run for each app**
- `dart format --set-exit-if-changed`.
- `flutter analyze`.
- `flutter test`.
- Release build validation where practical.

**React/Vite**
- Lockfile-based dependency installation.
- Lint.
- Type check if configured.
- Unit/component tests if configured.
- Production build.
- Secret scan of generated bundle.

**Database**
- Apply migrations to a clean test database.
- Upgrade a database at the previous schema version.
- Run schema/integrity checks.
- Verify migration ordering and uniqueness.

**Integration**
- API contract checks.
- Critical role authorization tests.
- Payment webhook signature/idempotency tests.
- Timer/concurrency tests.
- Demo seed validation in a disposable demo-like database.

### 15.3 Deployment stages

Recommended release pipeline:

```text
Pull request
   |
   v
Format / lint / type checks
   |
   v
Unit tests
   |
   v
Integration and migration tests
   |
   v
Security and secret scans
   |
   v
Build artifacts
   |
   v
Deploy to staging
   |
   v
Staging smoke and E2E tests
   |
   v
Approval for production
   |
   v
Backup / migration gate
   |
   v
Production migration job
   |
   v
Production API deployment
   |
   v
Frontend deployment
   |
   v
Smoke tests and monitoring
```

The exact CI provider is not mandated by the PRD. Reuse existing GitHub Actions or other repository automation if present; do not introduce a second overlapping pipeline without reason.

### 15.4 Deployment ordering

For a release that changes backend and frontend:

1. Confirm backward compatibility.
2. Run pre-deployment tests.
3. Confirm backup/recovery readiness.
4. Apply compatible additive database migration.
5. Deploy the API.
6. Verify API health and critical endpoints.
7. Deploy Admin frontend.
8. Publish each Flutter app release separately through the selected distribution channel.
9. Run smoke tests.
10. Monitor errors, payment events, worker lag, and database health.

A mobile release may remain installed for a long period. API changes must tolerate supported older app versions or explicitly enforce a documented minimum version.

### 15.5 Approval gates

Require explicit human approval for:

- Production database migrations that drop, rewrite, or backfill important data.
- Switching Razorpay from test to live.
- Changing production authentication/session secrets.
- Changing public/private storage policy.
- Enabling a new AI model or paid inference path.
- Running any production data repair.
- Resetting or reseeding demo data if it would disrupt an active judging session.

---

## 16. Demo environment deployment and seed safety

### 16.1 Purpose

The demo environment must provide a stable, judge-ready experience across all approved product features. Demo content is stored in PostgreSQL and accessed through the same Go API and business logic as normal application data.

### 16.2 Demo deployment requirements

- Use a dedicated demo database and storage environment.
- Set `APP_ENV=demo`.
- Use Razorpay Test Mode only.
- Use synthetic identities, addresses, documents, and transactions.
- Use stable seed identifiers where appropriate.
- Seed data through backend/database seed tooling, not frontend hardcoded arrays.
- Run ordinary API authorization, validation, and state-transition rules.
- Ensure all demo images resolve to Supabase Storage objects.
- Use actual provider results for integrations where configured; otherwise show a clear unavailable/error state.
- Do not fabricate payment success, OSRM distance, weather, or Groq responses.

### 16.3 Seed and reset controls

The seed/reset process must:

- Be idempotent.
- Be limited to the demo environment.
- Require an explicit enable flag.
- Check `APP_ENV` and the target database identity before any destructive operation.
- Refuse to run when the environment is staging or production.
- Use a registry/ownership marker to identify demo-created records.
- Avoid deleting non-demo records.
- Print a clear summary of inserted, updated, retained, and skipped records.
- Support a verification-only mode.
- Avoid exposing demo passwords in logs.

A flag alone is not enough. The reset command must independently validate the target environment and database identity.

### 16.4 Demo release verification

- Confirm all expected demo personas can sign in using the documented local/demo credential handoff.
- Confirm role separation, including Vendor and Agent experiences in the shared app and Customer flows in the Customer app.
- Confirm all expected sample products and orders appear from API/database data.
- Confirm order, payment, stock, Udhaar, delivery, commission, and agent earning records reconcile.
- Confirm no test data leaked into production.
- Confirm a reset cannot be invoked against production.

The complete record counts, personas, scenarios, and judge walkthroughs are defined in `DEMO_DATA.md`.

---

## 17. Observability and operational monitoring

### 17.1 Structured logs

Use structured logs with:

- Timestamp.
- Severity.
- Service name.
- Environment.
- Release/commit identifier.
- Request/correlation ID.
- Route or operation name.
- Outcome and duration.
- Sanitized error category.

Do not log:

- Passwords.
- Access tokens or refresh tokens.
- Database connection strings.
- Razorpay secrets.
- Groq keys.
- Supabase service-role keys.
- Full payment credentials.
- Private verification documents.
- Raw audio.
- Sensitive assistant conversation content unless an explicitly approved, privacy-safe diagnostic policy permits it.

### 17.2 Metrics

Monitor at least:

**API**
- Request count.
- Error rate.
- Latency percentiles.
- Process restarts.
- Memory/CPU.
- Active connections.

**Database**
- Connection pool usage.
- Query latency.
- Failed connections.
- Slow queries.
- Lock waits.
- Migration version.

**Business workflow**
- Order creation and transition failures.
- Vendor response timeout count.
- Payment pending/timeout/failure count.
- Delivery request expiry.
- Agent assignment conflict count.
- Stock reservation conflicts.
- Udhaar ledger reconciliation errors.
- Cash handover confirmation failures.
- Payout calculation discrepancies.

**Background processing**
- Due task count.
- Oldest overdue task age.
- Worker heartbeat.
- Retry count.
- Failed task count.

**Integrations**
- Razorpay verification/webhook errors.
- OSRM availability and latency.
- OpenWeather errors and quota exhaustion.
- Groq latency, rate-limit errors, fallback frequency, and model used.

### 17.3 Alerts

Set actionable alerts for:

- API unavailable.
- Elevated 5xx rate.
- Database connection exhaustion.
- Migration failure.
- Worker stopped or delayed.
- Large backlog of overdue timers.
- Payment verification failure spike.
- Duplicate webhook processing anomalies.
- Storage upload failures.
- Provider quota exhaustion.
- Unexpected production demo-reset attempt.
- Repeated unauthorized access attempts.

Thresholds and notification destinations are TBD and must be calibrated from observed usage.

### 17.4 Audit events

Business-critical actions must create audit records according to the security and database specifications. Deployment logs do not replace application audit records.

---

## 18. Release smoke-test procedure

Run this checklist after every staging and production release, using accounts and data appropriate to that environment.

### 18.1 Infrastructure

- [ ] API liveness endpoint responds.
- [ ] API readiness endpoint responds.
- [ ] API is connected to the intended environment database.
- [ ] Current migration version is correct.
- [ ] Storage access works for approved public and private assets.
- [ ] TLS certificate is valid.
- [ ] CORS allows only intended origins.
- [ ] No secret appears in logs or browser assets.

### 18.2 Landing page and Admin

- [ ] Public landing page loads.
- [ ] Existing landing page design and functionality are preserved.
- [ ] Responsive layout works at supported screen sizes.
- [ ] Admin Login is visible/reachable.
- [ ] Super Admin can authenticate.
- [ ] Unauthenticated users cannot access protected Admin screens.
- [ ] Non-admin roles are denied Admin API access.
- [ ] Admin dashboard data is loaded from the backend/database.
- [ ] Deep links and browser refresh work.

### 18.3 Android

- [ ] Both apps install and launch.
- [ ] Environment points to the correct API for each app.
- [ ] Customer experience is correct in the Customer app; Vendor and Delivery Agent experiences are correct and separate in the shared app.
- [ ] Role authorization, including Vendor/Agent permission separation, is enforced by the backend.
- [ ] English, Kannada, and Hindi UI switching works.
- [ ] Language persists across restart and can be changed without logout.
- [ ] Tap-to-Read is off by default and can be enabled/disabled.
- [ ] Tap-to-Read does not trigger an unintended action.
- [ ] TalkBack remains compatible.
- [ ] Voice assistant is distinct from Tap-to-Read.
- [ ] Microphone permission denial is handled clearly.
- [ ] No privileged API key is present in the app package.

### 18.4 Core commerce

- [ ] Customer can discover approved vendors and products.
- [ ] Single-vendor cart restriction is enforced.
- [ ] Vendor can receive and respond to a new order.
- [ ] Vendor timeout behaves correctly.
- [ ] Stock reservation and release rules are correct.
- [ ] Payment state is based on server-side verification.
- [ ] UPI timeout behaves correctly.
- [ ] Pickup fee is zero.
- [ ] Delivery fee uses actual OSRM road distance.
- [ ] No customer-facing live map/ETA is introduced.
- [ ] Udhaar balance and ledger remain consistent.
- [ ] Vendor Offline behaviour matches the PRD.

### 18.5 Delivery and finance

- [ ] Delivery request is created only at the correct order state.
- [ ] Two agents cannot accept the same request.
- [ ] Delivery acceptance window works across process restart.
- [ ] Agent active-delivery cap is enforced.
- [ ] GPS update policy is respected.
- [ ] Cash handover requires the correct confirmation.
- [ ] Commission and agent earning calculations reconcile.
- [ ] Historical reports use persisted records.

### 18.6 Integrations and voice

- [ ] Razorpay environment is correct (test for demo/staging).
- [ ] Webhook signature verification works.
- [ ] Duplicate webhook does not duplicate payment effects.
- [ ] OSRM failure produces the approved error/manual path, not a fake distance.
- [ ] OpenWeather failure is handled without fabricated data.
- [ ] Groq model is on the approved allowlist.
- [ ] Groq fallback remains within Groq and approved models.
- [ ] Voice assistant requires confirmation for sensitive actions.
- [ ] No raw audio is retained by default.
- [ ] Voice assistant benchmark suite passes release thresholds.

---

## 19. Rollback and incident recovery

### 19.1 Application rollback

If a release causes a serious application failure:

1. Stop further rollout.
2. Identify the failing release and affected services.
3. Check whether the database schema changed.
4. If the previous application version is schema-compatible, redeploy the previous known-good release.
5. If it is not compatible, do not blindly roll back; deploy a forward fix or execute the approved database recovery plan.
6. Verify health and critical workflows.
7. Record incident timeline, cause, impact, and remediation.

### 19.2 Frontend rollback

- Restore the previous known-good frontend deployment.
- Verify API compatibility.
- Confirm SPA routing and Admin Login.
- Check that cached assets do not point to missing files.
- Confirm no environment variables were changed unintentionally.

### 19.3 Database recovery

Database recovery is a controlled operation:

- Identify the affected database and time window.
- Stop or restrict writes if necessary.
- Confirm the available recovery point.
- Restore to a separate project/environment first where feasible.
- Validate schema and critical business records.
- Reconcile payment provider records and Storage references.
- Obtain owner approval before replacing production data.
- Record data loss window and recovery outcome.

Do not treat application rollback as database rollback.

### 19.4 Secret exposure

If a secret is exposed:

1. Identify the secret and affected environment.
2. Revoke/rotate it with the provider.
3. Update the service secret configuration.
4. Redeploy or restart affected services.
5. Inspect logs and repository history for exposure.
6. Review access and suspicious activity.
7. Remove the secret from future commits; history rewriting does not replace rotation.
8. Document the incident.

### 19.5 Payment incident

- Do not manually mark a payment successful based only on a client screenshot or redirect.
- Verify status with Razorpay using the server-side verification process.
- Check webhook signature and idempotency records.
- Reconcile provider order/payment IDs with VendorSaathi records.
- Record any manual correction as an auditable operation.
- Never issue duplicate business effects for repeated webhooks.

---

## 20. Production readiness gates

Production must not be declared ready until all applicable gates pass.

### 20.1 Product and environment

- [ ] Owner has approved the production domain and hosting arrangement.
- [ ] Admin/landing-page host is selected.
- [ ] Demo, staging, and production are isolated.
- [ ] Existing landing page is preserved and regression-tested.
- [ ] Product image inventory and Storage upload are complete.
- [ ] Production app/API/database configuration is documented.

### 20.2 Security

- [ ] Secrets are stored outside source control and client bundles.
- [ ] Admin API authorization is enforced server-side.
- [ ] Private documents are protected.
- [ ] CORS and security headers are configured.
- [ ] Rate limits and abuse controls are tested.
- [ ] Authentication/session policy is implemented and reviewed.
- [ ] Audit events are persisted.
- [ ] Secret rotation procedure is documented.

### 20.3 Database and reliability

- [ ] Migrations pass clean-install and upgrade tests.
- [ ] Migration runner is single-execution controlled.
- [ ] Backup schedule and retention are confirmed.
- [ ] Restore test has succeeded.
- [ ] RPO/RTO are owner-approved.
- [ ] Connection pool limits are compatible with the Supabase plan.
- [ ] Durable timers survive restart and concurrency tests.
- [ ] Monitoring and actionable alerts are configured.

### 20.4 Integrations

- [ ] Razorpay live mode is enabled only with explicit owner approval.
- [ ] Webhook signature and idempotency tests pass.
- [ ] OSRM service capacity/reliability is suitable for expected use.
- [ ] OpenWeather plan and quotas are verified.
- [ ] Groq models are verified and allowlisted.
- [ ] OAuth production redirect configuration is verified.
- [ ] Transactional email provider is selected if required.

### 20.5 Client releases

- [ ] Android release signing is secure and recoverable for both apps.
- [ ] App permissions are reviewed for both apps.
- [ ] Flutter localization and accessibility tests pass for both apps.
- [ ] Voice assistant and Tap-to-Read are independently validated.
- [ ] Admin frontend build and deep links work.
- [ ] Release versions and artifacts are recorded.

---

## 21. Operational runbooks

### 21.1 API is unavailable

1. Check Render service status and deployment history.
2. Inspect sanitized startup/runtime logs.
3. Check database readiness and connection exhaustion.
4. Check whether a migration is blocking startup.
5. Check recent environment-variable changes.
6. Roll back only if schema compatibility is confirmed.
7. Verify `/health` and `/ready` after remediation.

### 21.2 Database connections are exhausted

1. Inspect current connection count and pool usage.
2. Identify all API and worker instances.
3. Check for leaked rows/transactions or long-running queries.
4. Reduce excessive pools or instance count if necessary.
5. Ensure migrations and admin tools are not consuming the entire connection budget.
6. Restart only after understanding the cause; repeated restarts can worsen load.
7. Add an alert and tune pool settings based on measured demand.

### 21.3 Background timers are delayed

1. Check worker heartbeat.
2. Check due-task backlog and oldest overdue deadline.
3. Check database locks and failed claims.
4. Confirm worker configuration is enabled in exactly the intended service(s).
5. Restart the worker only after ensuring its claims are safe and idempotent.
6. Verify overdue tasks are processed once and obsolete tasks are skipped.
7. Check order/payment/delivery states for consistency.

### 21.4 Payment webhook failures

1. Check endpoint availability and provider delivery attempts.
2. Verify webhook secret/configuration for the correct environment.
3. Inspect signature validation failure category without logging the secret.
4. Check idempotency and transaction errors.
5. Reconcile payment status with Razorpay.
6. Replay only through a safe, idempotent process.
7. Confirm order and payment records agree.

### 21.5 Storage asset missing

1. Identify the affected database object and object key.
2. Confirm the correct environment bucket.
3. Check object existence and access policy.
4. Check whether the upload succeeded but database persistence failed, or vice versa.
5. Restore/re-upload from the approved source asset.
6. Update the object reference transactionally where appropriate.
7. Confirm public/private access is correct.

---

## 22. Deployment documentation and release records

Maintain these records in the repository or approved operations workspace:

- Environment inventory (without secrets).
- Provider/project identifiers (non-secret).
- Domain and DNS ownership.
- Build and deployment commands.
- Migration runbook.
- Backup and restore runbook.
- Secret rotation runbook.
- Android signing-key ownership and recovery instructions (not the key itself).
- Release history and artifact checksums.
- Smoke-test evidence.
- Incident reports.
- Demo seed/reset procedure.
- Asset mapping manifest.
- Approved provider model/configuration allowlists.

Never store secret values in these records.

---

## 23. Decisions still required

The following are not settled by the PRD and must remain visible until resolved:

| Decision | Current status | Required before |
|---|---|---|
| Admin/landing-page hosting provider | TBD | Staging deployment |
| Production domains and DNS | TBD | Production |
| Transactional email provider | TBD | Any email-dependent release |
| Supabase plan and backup/PITR capability | Verify | Production |
| RPO and RTO | Owner decision | Production |
| Background worker deployment topology | Engineering decision | Timer-dependent staging |
| Production OSRM service strategy | Verify | Production traffic |
| OpenWeather plan and quotas | Verify | Weather feature release |
| Groq model eligibility and final allowlist | Verify/benchmark | Voice release |
| Razorpay live-mode approval and account readiness | Owner decision | Real payments |
| Android distribution channel | Owner decision | External release |
| Admin frontend host | Owner decision | Staging |
| Production email sender domain | TBD | Email release |

---

## 24. OpenCode implementation instructions

When implementing deployment support:

1. Inspect the actual repository before editing.
2. Preserve working scripts, Docker configuration, migrations, and CI workflows.
3. Do not overwrite the existing landing page in `development/landing/`.
4. Do not assume Admin hosting provider or domain.
5. Reuse the current Go migration runner after verifying its behaviour.
6. Do not add a second migration mechanism.
7. Add only the environment variables the implementation actually consumes.
8. Ensure all required secrets are absent from source, frontend bundles, logs, and Docker layers.
9. Keep demo seed/reset commands impossible to run against production.
10. Persist all business deadlines; do not rely on in-memory timers.
11. Make background jobs safe under multiple instances and restarts.
12. Ensure Render's `PORT` is honoured.
13. Ensure Supabase connection pool limits are respected.
14. Ensure private Storage objects are not publicly accessible.
15. Ensure all image references resolve to Storage object keys/URLs, not local paths.
16. Run migration tests, backend tests, frontend build, Flutter checks, and deployment smoke tests.
17. Update this document when an owner decision is made; do not silently change the deployment topology.
18. Provide a deployment change summary listing files changed, environment variables added, commands run, test results, unresolved decisions, and any manual dashboard configuration required.

### 24.1 Required implementation deliverables

- Environment configuration loader and validation.
- `.env.example` with placeholders only.
- `.gitignore` protection for local secrets and build artifacts.
- Reproducible Go API build/deploy configuration.
- Render service configuration or documented dashboard setup.
- Supabase project/storage setup instructions.
- Controlled migration command/job.
- Durable timer/worker deployment configuration.
- Frontend build and host configuration once host is selected.
- Flutter environment-specific build configuration for both apps.
- CI workflow or updated existing workflow.
- Health/readiness checks.
- Logging/monitoring setup.
- Backup/restore runbook.
- Demo seed/reset safety checks.
- Deployment smoke-test checklist.
- Release/rollback runbook.

---

## 25. Final acceptance criteria

Deployment implementation is complete when:

1. Local development can be started using documented, reproducible steps.
2. CI runs required tests and builds without production credentials.
3. Demo, staging, and production are isolated.
4. The Go API deploys successfully to Render and honours the runtime port.
5. The API connects securely to the correct Supabase PostgreSQL database.
6. Migrations run once in a controlled release step.
7. Supabase Storage serves approved public assets and protects private documents.
8. The existing landing page is preserved and deployed.
9. Admin Login routes authorized Super Admins to the protected dashboard.
10. Both Flutter apps build for the selected Android distribution path.
11. No backend secret is present in mobile or browser artifacts.
12. Razorpay Test Mode works in demo/staging and server-side verification is enforced.
13. OSRM, OpenWeather, OAuth, and Groq are configured per environment with bounded failure handling.
14. Critical timers survive restarts and cannot create duplicate transitions.
15. Demo seed/reset is safe and impossible to execute against production.
16. Monitoring, alerts, backups, and restore procedures are documented and tested.
17. Release smoke tests pass.
18. Rollback and incident procedures are available to the maintainers.
19. All unresolved owner decisions are explicitly listed rather than silently assumed.

**End of `DEPLOYMENT.md`.**
