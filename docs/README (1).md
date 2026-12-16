# VendorSaathi

VendorSaathi is a local-commerce platform connecting customers with nearby vendors and delivery agents. It provides customer shopping, vendor order and inventory operations, delivery-agent workflows, Udhaar (credit) tracking, and a Super Admin dashboard. The platform also includes a Kannada/English/code-mixed voice assistant and product-wide localization.

This README is the project entry point. The approved product requirements are defined in `PRD.md`; the supporting specifications listed below provide the detailed implementation contracts. Where this README and a detailed specification differ, follow the source-of-truth order in `AGENTS.md`.

> **Implementation status:** This document describes the intended project structure and development workflow. Before running commands, inspect the repository and its actual scripts. Do not assume a command, package, environment variable, migration, or service exists merely because it is mentioned as a planned step.

---

## 1. Product surfaces

VendorSaathi is composed of the following product surfaces:

| Surface | Technology | Purpose |
|---|---|---|
| Customer experience | Flutter (independent Customer Android app) | Discover vendors, browse products, place and pay for orders, use pickup/delivery, manage profile and Udhaar balance, access voice assistance |
| Vendor experience | Flutter (shared Vendor & Delivery Agent Android app, vendor role) | Manage shop profile, catalogue, inventory, order acceptance and fulfilment, pickup/delivery settings, and Udhaar operations |
| Delivery-agent experience | Flutter (same shared Vendor & Delivery Agent Android app, agent role) | Manage availability, accept delivery requests, update delivery progress, and view earnings |
| Admin landing page | Existing React + Vite application | Public-facing landing page with the Admin Login entry point |
| Admin dashboard | React + Vite | Protected Super Admin operations, oversight, configuration, and reporting |
| Backend API | Go | Authentication, authorization, business rules, integrations, workflows, and data access |
| Primary database | PostgreSQL (Supabase) | Persistent transactional application data |
| Object storage | Supabase Storage | Product imagery and approved uploaded documents |

VendorSaathi has exactly two independent Flutter Android projects: the Customer App, and a shared Vendor & Delivery Agent App. The Customer App has its own interface and navigation. The shared app presents separate role-based interfaces, navigation, dashboards and permissions for Vendors and Delivery Agents, selected from the authenticated role and enforced by the Go backend. Do not create a third app, a separate Vendor app or a separate Delivery Agent app.

The landing page and protected Admin Dashboard are distinct product surfaces. Preserve the existing landing page in `development/landing/`; connect it to the Admin Login and dashboard flow rather than rebuilding or replacing it.

## 2. Repository layout

The following is the intended logical layout. Existing repository structure takes precedence where it already contains working code. Extend the repository deliberately; do not move, delete, or recreate existing work simply to match this example.

```text
VendorSaathi/
├── audit_reports/           # Documentation audits and review reports
├── development/landing/
│   └── landing/             # Existing landing-page source; inspect and preserve
├── docs/                    # All project Markdown specifications
├── product_images/          # Owner-supplied product images; inspect and preserve
└── prompt.md                # Current owner decisions

Planned application code roots (inspect the repository before creating them):
`backend/` (Go API), `mobile/customer_app/` (independent Flutter Customer app),
`mobile/vendor_agent_app/` (independent shared Flutter Vendor & Delivery Agent app),
`admin_web/` (React + Vite admin surface serving the preserved landing page),
`database/`, `infrastructure/` and `scripts/`.
```

The directory names above are guidance, not permission to create duplicate projects. First inspect the actual repository, identify the existing application roots, and record the final paths in this README. In particular:

- Do not overwrite the existing landing page.
- Do not regenerate or replace the owner's existing `IMAGE.md`.
- Do not delete or rename files in `product_images/`.
- Do not create a third Flutter app, a separate Vendor app or a separate Agent app, or a second Admin application if an equivalent app already exists.
- Keep migrations, seed logic, and runtime configuration in clearly identifiable locations.
- Keep secrets out of source control.

## 3. Documentation index

Read the specifications in this order before implementing a major subsystem:

| Document | What it governs |
|---|---|
| `AGENTS.md` | Repository-wide instructions, execution expectations, safety rules, and definition of done |
| `PRD.md` | Approved product scope, roles, requirements, constraints, and acceptance expectations |
| `ARCHITECTURE.md` | System boundaries, components, communication, deployment, and architectural decisions |
| `DATABASE.md` | PostgreSQL schema, relationships, constraints, indexes, migrations, and data ownership |
| `IMPLEMENTATION_PLAN.md` | Development phases, dependencies, task sequence, and implementation roadmap |
| `API_SPECIFICATION.md` | Shared API contracts used by both Android apps and the Admin web app |
| `SECURITY.md` | Authentication, server-side authorization, privacy and client boundaries |
| `DECISION_LOG.md` | Recorded resolutions, including the two-app architecture decision |
| `DEVELOPMENT.md`, `ENVIRONMENTS.md` | Local development commands and environment configuration |
| `DEPLOYMENT.md` | Release, hosting and operational procedures |
| `UI_UX_GUIDELINES.md` | Navigation, screen behavior, visual consistency, accessibility, and localization |
| `INTEGRATIONS.md` | External services, credentials, adapters, failure handling, and integration boundaries |
| `VOICE_ASSISTANT.md` | Voice interaction, STT/TTS, Groq model policy, intent handling, safeguards, and evaluation |
| `TESTING.md` | Test strategy, test cases, quality gates, and release verification |
| `DOCKER.md` | Local containers, service configuration, volumes, networking, and container operations |
| `DEMO_DATA_v2.1.md` | Idempotent demo seed data, personas, scenarios, storage assets, and judge walkthroughs |
| `IMAGE.md` | Existing owner-maintained image and asset requirements; inspect without replacing |

If a listed file is absent, do not invent its contents or silently skip a required specification. Check the repository and ask the project owner for the missing source when it is necessary to proceed. Update this index if the actual filenames differ.

## 4. Technology overview

The approved implementation direction is:

- **Mobile:** Flutter and Dart for Android in exactly two independent projects: the Customer App and the shared Vendor & Delivery Agent App.
- **Mobile state management:** Riverpod, following the architecture specification.
- **Admin:** React with Vite.
- **Backend:** Go.
- **Database:** PostgreSQL hosted through Supabase.
- **Object storage:** Supabase Storage.
- **API hosting:** Render, subject to deployment configuration.
- **Payments:** Razorpay in Test Mode for the defined project scope.
- **Maps and routing:** OpenStreetMap data with OSRM road routing.
- **Weather:** OpenWeather integration.
- **Authentication provider:** Google OAuth where specified, integrated with the platform's own authorization model.
- **Hosted LLM:** Groq only for the voice assistant. Candidate model selection and fallback eligibility must be verified against the voice specification.

Do not introduce another database, payment gateway, map provider, hosted LLM provider, or framework without an explicit owner-approved change. Do not put provider-specific logic throughout business modules; follow the adapter boundaries in `ARCHITECTURE.md` and `INTEGRATIONS.md`.

## 5. Prerequisites

Install and verify the toolchain required by the actual repository:

- Git.
- Go version compatible with the backend's `go.mod`.
- Flutter SDK version compatible with both mobile projects' configurations.
- Android SDK and an Android emulator or physical Android device.
- Node.js version compatible with the Admin application's package configuration.
- The package manager declared by the Admin project (npm, pnpm, or yarn); do not switch package managers casually.
- Docker Engine and Docker Compose plugin for the containerized local services.
- Access to a Supabase project or the explicitly documented local PostgreSQL environment.
- Provider credentials for integrations being tested.

Useful verification commands, where the corresponding tools are installed:

```bash
git --version
go version
flutter --version
node --version
npm --version
docker --version
docker compose version
```

Use the versions pinned or required by the repository. Do not upgrade major toolchain versions as an incidental setup step.

## 6. First-time repository setup

### 6.1 Inspect before changing anything

Start from the repository root:

```bash
pwd
git status --short --branch
git log -5 --oneline
find . -maxdepth 2 -type f | sort | less
```

Inspect at least:

- Existing Git changes and untracked files.
- `AGENTS.md` and all project specifications.
- Existing `development/landing/` landing page.
- Existing `product_images/` assets.
- Go module files and backend commands.
- Flutter `pubspec.yaml` and Android configuration in both app projects.
- Admin `package.json`, lockfile, and Vite configuration.
- Docker Compose files and environment examples.
- SQL migration and seed directories.

Do not reset, clean, force-checkout, or overwrite existing user changes. If the working tree contains changes, preserve them and understand their purpose before editing.

### 6.2 Clone and enter the repository

Use the repository URL supplied by the project owner:

```bash
git clone <repository-url>
cd <repository-directory>
```

If the repository is already present, do not clone a second copy. Confirm the current branch and remote instead:

```bash
git remote -v
git branch --show-current
git status --short
```

### 6.3 Configure environment variables

Create local environment files from the repository's committed examples, if present:

```bash
cp .env.example .env
```

The command is illustrative: use the actual example-file path and preserve existing local configuration. Never commit `.env`, private keys, access tokens, service-role keys, or production credentials.

Maintain separate configuration for local development, automated tests, demo/staging, and production. Never use production credentials for local demo seeding or destructive tests.

The exact variable names and required values must be taken from the configuration reference in `INTEGRATIONS.md`, `ARCHITECTURE.md`, and the actual application code. Do not invent environment variable names. Typical credential categories include:

- PostgreSQL connection details.
- Supabase project URL and the appropriate client/server keys.
- Supabase Storage bucket configuration.
- Google OAuth client configuration.
- Razorpay Test Mode credentials and webhook configuration.
- OpenWeather API key.
- Groq API key and approved model configuration.
- Backend signing/session secrets.
- Public API base URL and allowed origins.

Use least-privilege credentials. A Supabase service-role key is server-only and must never be embedded in Flutter or browser-delivered React code.

## 7. Local development workflow

Start only the services required for the task. The exact commands depend on the actual project scripts and `DOCKER.md`.

### 7.1 Start infrastructure

Review `DOCKER.md` and the repository's Compose configuration first.

A typical workflow may look like:

```bash
docker compose config
docker compose up -d postgres
docker compose ps
```

Do not assume the service is named `postgres`; inspect the Compose service names. Start Supabase or other services only using the approved project setup. Do not add a replacement storage or database service without approval.

To inspect logs:

```bash
docker compose logs --tail=200
docker compose logs -f <service-name>
```

To stop services without deleting persistent data:

```bash
docker compose down
```

Do not use `docker compose down -v` unless the owner explicitly approves deleting local volumes and the data-loss consequences are understood.

### 7.2 Apply database migrations

Use the migration runner and migration ordering defined in `DATABASE.md` and `DOCKER.md`.

Before applying migrations:

1. Confirm the target database and environment.
2. Confirm the connection string points to the intended local or test database.
3. Check the migration status.
4. Review any migration that drops, renames, truncates, or rewrites data.
5. Ensure migrations are versioned, ordered, and safe to rerun according to the migration runner's contract.

Do not manually edit an already-applied migration in a shared environment. Create a new forward migration for schema changes. Do not use ORM auto-sync or destructive schema push behavior as a substitute for the approved migration process.

### 7.3 Start the Go backend

Inspect the backend's `go.mod`, `cmd/` entry points, configuration loader, and Makefile or task scripts. Then use the actual documented command.

Common Go verification commands are:

```bash
go mod download
go test ./...
go vet ./...
go build ./...
```

A development server command may be defined by a Makefile, task runner, or `cmd/api` entry point. Use the repository's actual command and configured port. Do not assume a default port.

Check that:

- Configuration validation fails clearly when required settings are missing.
- Health/readiness endpoints reflect actual dependency status.
- Database connectivity works.
- Migrations have been applied.
- Authentication and role authorization are enforced server-side.
- Logs do not expose credentials, tokens, payment secrets, or sensitive personal data.

### 7.4 Start the Admin application

Inspect the Admin application's `package.json` and lockfile before installing dependencies. Use the package manager that matches the lockfile.

For an npm-managed application, the usual commands are:

```bash
npm ci
npm run
npm run dev
```

`npm run` lists available scripts. Use the actual script names for development, linting, type checking, and production builds.

The existing landing page must remain intact. The public landing page should expose the Admin Login entry point. After successful Super Admin authentication, route to the protected Admin Dashboard. Protect dashboard routes and API operations with server-validated authorization; hiding navigation links is not access control.

### 7.5 Start the Flutter applications

From each existing Flutter project root (Customer App and shared Vendor & Delivery Agent App):

```bash
flutter pub get
flutter doctor -v
flutter devices
```

Run the application using the actual Android flavor, entry point, and configuration:

```bash
flutter run
```

If a project defines flavors or environment-specific entry points, use the documented invocation rather than assuming the default. Verify each app independently:

- Customer App: customer registration/auth, discovery, cart, orders, payments and Udhaar.
- Shared Vendor & Delivery Agent App: vendor experience and delivery-agent experience, each with its own navigation, dashboard and permitted actions.

Role selection, navigation and permissions must be based on authenticated server-issued authorization. Do not rely on a client-side role flag as authorization.

## 8. Demo data and judge walkthrough

Use the procedures in `DEMO_DATA_v2.1.md`. Demo data must be stored in PostgreSQL and must exercise real backend/API paths; do not create hardcoded UI-only arrays that imitate a working system.

The demo seed process must be:

- Idempotent.
- Restricted to an explicitly identified demo/test environment.
- Safe against accidental production execution.
- Traceable through the seed registry/ownership strategy.
- Stable enough for repeatable walkthroughs.
- Capable of resetting only records owned by the demo seed process.

The planned dataset includes representative customers, approved and non-approved vendors, approved and non-approved delivery agents, categories, products, variants, orders across valid lifecycle states, delivery assignments, Udhaar relationships and ledger entries, reviews, earnings, payouts, audit events, and assistant sessions.

Important demo integrity rules:

- Do not fabricate successful Razorpay transactions. Use Test Mode and real test verification flows.
- Do not fabricate OSRM route responses or weather data. Show a truthful unavailable/error state when an integration cannot be reached.
- Show actual Groq provider/model status; do not claim a model is available without checking.
- Use the supplied `product_images/` assets and the documented Supabase Storage process.
- Keep private documents private and use synthetic demo documents.
- Never expose real customer or agent private information in demo screens.

Follow the judge walkthroughs in `DEMO_DATA_v2.1.md` for customer, vendor, delivery agent, admin, finance, voice, and integration scenarios.

## 9. Important business rules to preserve

These rules are product behavior, not optional UI preferences. The complete state models and edge cases are in `PRD.md`, `ARCHITECTURE.md`, and `DATABASE.md`.

### Commerce and orders

- A cart contains items from one vendor only.
- Vendor response timeout is 10 minutes.
- UPI payment begins only after vendor acceptance and has the specified 10-minute timeout.
- Verify payment results on the server; never trust a client success screen or client-supplied payment status.
- Reserve stock at vendor acceptance using concurrency-safe database operations.
- Preserve valid order-state transitions and record important transitions.

### Vendor operations

- Vendors marked Offline remain discoverable but cannot accept new orders.
- Delivery and Pickup availability toggles are independent.
- Pickup delivery fee is zero.
- Vendor order actions must respect the defined order lifecycle and inventory rules.

### Delivery operations

- Create a delivery request only after the order is Ready.
- Delivery-agent acceptance window is 10 minutes.
- Assignment must be atomic: the first eligible agent to accept wins.
- Enforce the active-delivery cap.
- Capture GPS updates every 30 seconds during an active delivery, retaining only the latest location as specified.
- Do not provide customers with a live tracking map or live ETA.
- Calculate customer delivery fees using OSRM road distance and the configured customer per-kilometre rate.
- Calculate agent earnings using the greater of the minimum pay and OSRM road distance multiplied by the configured agent per-kilometre rate.
- If routing fails, follow the documented retry and error/manual-delivery behavior; do not invent a distance.

### Payments, cash, and Udhaar

- Keep Razorpay in Test Mode for the approved scope.
- Apply server-side payment verification and idempotency.
- Record cash handover from delivery agent to vendor with the required confirmation.
- Maintain an auditable Udhaar ledger and configured credit limits.
- Customer/vendor-facing UI displays the Udhaar balance as specified; do not expose internal ledger implementation details unnecessarily.
- Do not implement split tender, automated bank payouts, or marketplace split settlement unless the owner approves a scope change.

### Voice, accessibility, and localization

- The AI Voice Assistant and Tap-to-Read/Read Aloud are separate features.
- Voice assistant uses Groq only, with fallback only among approved and eligible Groq models.
- Do not implement always-on or background microphone listening.
- Do not upload or retain raw audio by default.
- Sensitive actions require explicit confirmation.
- Tap-to-Read is optional and off by default. It reads supported tapped UI content in the selected app language, provides the specified speech controls, and must not interfere with ordinary actions or Android TalkBack.
- Support English, Kannada, and Hindi localization as specified. English is the default and is preselected on first launch; users can change the language without logging out.
- Protect sensitive content from being spoken automatically.

## 10. Testing and quality checks

Use `TESTING.md` as the authoritative test plan. At minimum, run the relevant checks for every changed subsystem.

### Backend

```bash
go test ./...
go vet ./...
go build ./...
```

Also verify migrations, authorization boundaries, transaction behavior, idempotency, integration failures, and API contract compatibility.

### Admin

Run the scripts actually defined by `package.json`, including applicable lint, type-check, test, and production-build commands. Verify protected routes and role permissions against the backend.

### Flutter

Run each Flutter project's formatter, analyzer, and tests using its configured Flutter version. Verify both apps on an Android emulator or device, including role-specific navigation, permission-denied, network-failure, loading, empty, and retry states.

### Integration and end-to-end

Test at least:

- Customer registration/login and role handling.
- Vendor application, review, approval, and rejection.
- Product and inventory operations.
- Single-vendor cart behavior.
- Vendor acceptance timeout and stock reservation.
- Razorpay Test Mode success, failure, timeout, and duplicate callback handling.
- Pickup and delivery order flows.
- Delivery request expiry and atomic agent acceptance.
- Cash handover confirmation.
- Udhaar limit and ledger behavior.
- Admin access control and audit events.
- Localization and language persistence.
- Tap-to-Read controls and sensitive-content safeguards.
- Voice assistant intent handling, model fallback, confirmation, and failure behavior.
- OSRM and OpenWeather unavailable states.
- Demo seed idempotency and production-environment protection.

Do not mark a feature complete because its screen renders. Verify its API, persistence, authorization, failure states, and acceptance criteria.

## 11. Security and privacy checklist

- Keep secrets in environment configuration or an approved secret manager.
- Never commit `.env` files or credentials.
- Never expose Supabase service-role credentials in mobile or browser code.
- Enforce authorization in the Go backend for every protected operation.
- Validate input at API boundaries.
- Use parameterized database operations.
- Apply transaction boundaries and concurrency controls for orders, inventory, delivery assignment, payments, and ledger mutations.
- Verify payment signatures and webhook authenticity server-side.
- Use idempotency for externally retried or duplicate-prone mutations.
- Keep private agent documents in private storage with controlled access.
- Avoid logging passwords, tokens, raw audio, payment secrets, or unnecessary personal data.
- Apply retention and location-handling rules from the PRD.
- Use HTTPS for deployed services and restrict CORS to approved origins.
- Separate development, test/demo, and production credentials and data.
- Audit privileged administrative actions.

## 12. Git workflow

Before editing:

```bash
git status --short --branch
```

Use focused branches and commits. Keep unrelated changes separate. Before committing:

```bash
git diff --check
git diff --stat
git status --short
```

Review the actual diff and ensure that no credentials, local databases, generated build output, private documents, or unrelated files are included.

Do not:

- Run destructive Git commands against unreviewed work.
- Force-push shared branches without explicit approval.
- Rewrite history to remove files unless the owner has approved the exact operation.
- Commit secrets or production data.
- Delete existing user work to make the repository match a template.

## 13. Troubleshooting

### Database connection fails

1. Confirm the database container or Supabase project is available.
2. Verify host, port, database name, username, and password.
3. Check whether the connection string requires URL-encoding for reserved characters.
4. Confirm network access and SSL requirements.
5. Confirm the backend is loading the intended environment file.
6. Inspect database and backend logs without sharing secrets.

### Migrations fail

1. Stop before retrying destructive operations.
2. Capture the exact migration name and error.
3. Check the migration history table and current schema.
4. Confirm the target database.
5. Determine whether the migration partially applied and whether the runner uses transactions.
6. Repair with a reviewed forward migration or documented recovery procedure; do not casually edit migration history.

### Admin cannot reach the API

1. Confirm the backend is running and its health endpoint is available.
2. Check the Admin API base URL.
3. Check CORS and browser network errors.
4. Confirm authentication cookies/tokens are handled securely.
5. Confirm the endpoint and request/response contract match.
6. Do not bypass authentication to make the dashboard load.

### Flutter build or device issues

1. Run `flutter doctor -v`.
2. Confirm Android SDK and device/emulator availability.
3. Check the project's pinned Flutter/Dart constraints.
4. Inspect Gradle and Android SDK errors.
5. Verify runtime permissions for microphone, speech, and location features.
6. Test permission denial and unavailable hardware states.

### Integration is unavailable

Display the documented unavailable or retry state. Do not substitute fake success, hardcoded route distance, fabricated weather, or a false provider-health status. Record enough diagnostic context for developers without exposing secrets.

## 14. Deployment overview

Deployment must follow `ARCHITECTURE.md`, `INTEGRATIONS.md`, and `DOCKER.md`.

The intended hosting direction is:

- Go API on Render.
- PostgreSQL through Supabase.
- Product images and approved documents in Supabase Storage.
- Admin web application deployed using the owner-approved hosting arrangement.
- Both Flutter Android apps built and distributed separately through the owner-approved channel.

Before deploying:

1. Confirm the target environment and release branch.
2. Confirm all required environment variables and secrets are configured in the hosting provider.
3. Confirm database backups and migration/recovery procedures.
4. Apply reviewed migrations in the correct order.
5. Verify health/readiness and dependency checks.
6. Verify CORS, OAuth redirect URLs, webhook URLs, and public API base URLs.
7. Confirm Razorpay remains in Test Mode unless a separately approved production-payment change exists.
8. Confirm storage bucket privacy and access policies.
9. Run smoke tests for each role and critical workflow.
10. Record the deployed commit, environment, migration version, and known limitations.

Do not infer or publish production URLs, credentials, or hosting settings that have not been supplied by the owner.

## 15. Definition of done

A task is complete only when all applicable conditions are met:

- The implementation matches the PRD and relevant subsystem specification.
- Existing working code and owner-supplied assets are preserved.
- API behavior, validation, authorization, and persistence are implemented.
- Database changes are represented by reviewed migrations.
- Loading, empty, success, failure, retry, and permission-denied states are handled where relevant.
- Relevant automated tests pass.
- Manual acceptance checks are completed on the target platform.
- No secrets or private data are committed or exposed.
- Documentation and environment examples are updated.
- Known limitations and deferred decisions are reported honestly.

## 16. Known decisions and items requiring confirmation

Do not silently decide unresolved items. Check the detailed specifications and current owner decisions before implementation.

- Admin dashboard hosting arrangement is not finalized in the available project context.
- Razorpay vendor-routing details require confirmation before production payment routing.
- Delivery-request expiry escalation behavior is deferred where the PRD leaves it open.
- OpenWeather quotas and Groq model availability/eligibility must be verified against current provider access.
- Transactional email provider is not finalized.
- The exact palette for the Vendor role in the shared Vendor & Delivery Agent app is deferred; Admin styling should preserve the existing landing-page palette.
- Use the specified OSRM retry/error/manual-delivery behavior when routing is unavailable.
- Do not implement excluded features merely because a library or provider makes them easy.

Maintain a decision log when the owner resolves any of these items. Record the decision, date, affected specifications, and implementation impact.

## 17. Working with an AI coding agent

Read `AGENTS.md` before making changes. The agent is expected to implement the product in the approved phases, not repeatedly produce architecture reviews when the owner has asked it to build.

For each task, the agent should:

1. Identify the relevant PRD requirement and supporting specification.
2. Inspect the existing implementation and repository conventions.
3. State any blocking ambiguity before making an irreversible choice.
4. Implement the smallest complete vertical slice.
5. Add or update migrations, tests, and documentation as needed.
6. Run the relevant checks and report exact results.
7. Summarize changed files, behavior delivered, commands run, test outcomes, and remaining work.

Do not claim a feature is implemented if only its UI, mock response, or placeholder exists. Do not replace a working integration with a mock without explicit approval. Continue through the implementation roadmap unless the owner changes priority.

---

## 18. Project status

Keep this section current as implementation progresses.

| Area | Status | Notes |
|---|---|---|
| Product requirements | Defined in PRD | Use approved v2.1 body as current product baseline |
| Architecture | Specified | Follow `ARCHITECTURE.md` |
| Database | Specified | Follow `DATABASE.md` and versioned migrations |
| UI/UX | Specified | Preserve existing landing page |
| Integrations | Specified | Verify credentials and provider eligibility |
| Voice assistant | Specified | Groq-only hosted LLM policy |
| Docker/local infrastructure | Specified | Follow `DOCKER.md` |
| Demo data | Specified | PostgreSQL-backed, idempotent, environment-guarded |
| Implementation | In progress / verify repository | Update with actual completed work |
| Testing | Required throughout | Record real test results; do not assume pass |

**Last specification baseline:** VendorSaathi PRD v2.1, 29 November 2026.

**Owner action:** Update this README when repository paths, actual scripts, deployment URLs, environment variable names, or unresolved decisions are confirmed. Keep the documentation consistent with the implementation; never use this README to override the PRD or detailed technical specifications.
