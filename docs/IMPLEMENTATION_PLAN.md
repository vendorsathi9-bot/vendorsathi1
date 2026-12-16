# VendorSaathi — Implementation Plan

**Document:** `IMPLEMENTATION_PLAN.md`  
**Product source of truth:** VendorSaathi Full PRD v2.1 (29 November 2026)  
**Status:** Engineering execution plan  
**Audience:** OpenCode, backend engineers, Flutter engineers, frontend engineers, QA, project owner  
**Purpose:** Convert the approved product requirements into an executable, dependency-aware engineering plan with phase gates, task IDs, deliverables, verification procedures, and release criteria.

---

## 1. Document purpose and authority

This document defines the order in which VendorSaathi is to be built. It is an execution plan, not a replacement for the PRD, architecture, database, API, security, integration, UI/UX, voice-assistant, testing, deployment, or demo-data specifications.

### 1.1 Source-of-truth hierarchy

OpenCode and every contributor must apply the following precedence:

1. The latest owner-approved product decisions and clarifications.
2. The VendorSaathi Full PRD v2.1.
3. The dedicated subsystem specifications in this documentation set, where they do not conflict with the PRD.
4. Existing repository implementation and design assets, which must be inspected and preserved unless a change is explicitly required.
5. Engineering recommendations in this plan, which are recommendations and must not be represented as owner-approved product requirements.

If two sources conflict, do not silently choose one. Record the conflict, identify the affected work, and ask the owner for a decision. Do not continue implementation of the affected behaviour using an invented assumption.

### 1.2 Requirement labels

Use these labels in implementation notes, pull requests, and decision records:

- **CONFIRMED** — explicitly required by the PRD or a later owner decision.
- **ENGINEERING RECOMMENDATION** — a proposed implementation approach that preserves the confirmed behaviour.
- **DEFERRED / TBD** — the PRD leaves the decision open or requires owner/provider confirmation.
- **OUT OF SCOPE** — explicitly excluded from this release.

### 1.3 What this plan must achieve

At completion, the repository must contain a working, integrated VendorSaathi product comprising:

- Two independent Android Flutter applications: a Customer app and a shared Vendor & Delivery Agent app with separate role-specific experiences.
- A React + Vite Super Admin web dashboard.
- The existing public landing page, preserved and connected to the Admin Login flow.
- A Go backend exposing authenticated, validated APIs.
- PostgreSQL on Supabase as the authoritative application database.
- Supabase Storage for approved product, banner, and document assets.
- Razorpay Test Mode payment integration with server-side verification.
- OpenStreetMap/OSRM location and road-distance integration.
- OpenWeather integration where specified.
- Google OAuth integration where specified.
- Groq-only hosted LLM integration for the voice assistant.
- English, Kannada, and Hindi UI localization.
- Optional Tap-to-Read accessibility mode, distinct from the AI Voice Assistant and Android TalkBack.
- A PostgreSQL-backed demo dataset and repeatable judge walkthroughs.
- Automated tests, deployment configuration, security controls, operational documentation, and acceptance evidence.

---

## 2. Product scope and non-negotiable constraints

### 2.1 Application surfaces

| Surface | Technology | Users | Required outcome |
|---|---|---|---|
| Public landing page | Existing implementation; inspect before changing | Public | Preserve current design and behaviour; provide Admin Login entry |
| Customer experience | Customer Flutter Android app | Customer | Discover local vendors, browse products, order, pay, use eligible Udhaar, review |
| Vendor experience | Shared Vendor & Delivery Agent Flutter Android app | Vendor | Manage profile, catalogue, inventory, orders, pickup/delivery settings, Udhaar and reports |
| Delivery Agent experience | Same shared Vendor & Delivery Agent Flutter Android app | Delivery Agent | Manage availability, accept delivery jobs, update delivery status, record handover and earnings |
| Admin dashboard | React + Vite | Super Admin | Manage and monitor the platform through protected admin routes |
| Backend | Go | All authenticated application surfaces | Enforce business rules, authorization, persistence, integrations and auditability |

**CONFIRMED:** Customer has its own independent Flutter Android application. Vendor and Delivery Agent experiences belong in a second independent Flutter Android application with separate role-based interfaces, navigation, dashboards and permissions; do not create a separate Vendor or Delivery Agent app.

**CONFIRMED:** The landing page and Admin Dashboard are separate product surfaces. They may share a React application and deployment, but their routes, access controls, and responsibilities must remain distinct.

### 2.2 Technology baseline

- Flutter and Dart for both Android applications.
- Riverpod for Flutter state management, consistent with the voice subsystem architecture.
- React + Vite for the Admin web application.
- Go for backend services and business logic.
- PostgreSQL hosted on Supabase.
- Supabase Storage for uploaded assets.
- Go API deployment on Render.
- Razorpay Test Mode for payment integration.
- OpenStreetMap and OSRM for map/geocoding/distance-related functionality as specified.
- OpenWeather for weather data as specified.
- Google OAuth for the specified sign-in/linking flow.
- Groq as the only hosted LLM provider.

Do not introduce a new framework, database, hosted LLM provider, payment provider, or mapping provider without owner approval.

### 2.3 Critical product rules that must shape sequencing

1. A cart may contain products from **one vendor only**.
2. Vendor response timeout is **10 minutes**.
3. UPI payment begins only after vendor acceptance and has a **10-minute timeout**.
4. Razorpay payment status must be verified on the server; never trust a client success screen.
5. Stock reservation occurs at vendor acceptance, subject to the exact PRD transaction rules.
6. Cash handover from Delivery Agent to Vendor requires the specified confirmation process.
7. Udhaar is a credit ledger with eligibility and limit enforcement. Customer and Vendor interfaces expose the Udhaar balance, not internal ledger details.
8. Vendors marked Offline remain discoverable but cannot accept new orders.
9. Delivery and Pickup availability are independent toggles. Pickup fee is zero.
10. A delivery request is created only after an order reaches Ready.
11. Delivery Agent acceptance has a **10-minute acceptance window** and must use atomic first-agent-wins assignment.
12. Enforce the configured active-delivery cap for each agent.
13. During an active delivery, GPS updates are sent every **30 seconds**; retain only the latest location as specified.
14. Agent earnings use `max(minimum pay, OSRM distance × per-km agent rate)`.
15. Customer delivery fee uses `OSRM road distance × configured customer per-km rate`.
16. Commission must be snapshotted at the appropriate order/transaction point so later setting changes do not rewrite historical amounts.
17. Do not build customer-facing live map tracking or ETA.
18. Do not fabricate OSRM distance, weather, payment success, or LLM execution results.
19. All user-facing application surfaces must support English, Kannada, and Hindi. English is the default language.
20. Tap-to-Read is optional, off by default, and separate from the AI Voice Assistant and TalkBack.
21. Use Groq only for hosted LLM inference. Automatic fallback is allowed only between approved, eligible Groq models.
22. No offline-first business operation is in scope.

---

## 3. Repository discovery and preservation gate

This gate is mandatory. OpenCode must not start by generating a replacement application or deleting existing work.

### 3.1 Required initial inspection

**Task PLAN-0001 — Repository inventory**

Inspect the complete repository and report:

- Current branch, working tree state, uncommitted changes, recent commits, and repository remotes.
- Existing root folders and project structure.
- Existing Flutter application structures, package names, build flavours if any, navigation, state management, dependency versions, and current build status for both projects.
- Existing Go backend structure, module path, commands, configuration, database access, migrations, tests, and current build status.
- Existing React/Vite application structure, routing, styling system, dependencies, build scripts, and current build status.
- Existing landing page implementation and deployment configuration.
- Existing documentation, diagrams, API contracts, database migrations, and generated code.
- Existing CI workflows, Docker files, environment examples, scripts, and deployment manifests.
- Existing test coverage and known failing tests.

**Deliverable:** `docs/engineering/REPOSITORY_AUDIT.md` (or an equivalent audit file in the repository).

**Verification:** The audit must list commands run, outcomes, blockers, and files that must be preserved. Do not claim a build passed unless the command was actually executed.

### 3.2 Landing page preservation

**Task PLAN-0002 — Inspect and preserve `development/landing/`**

The owner will place the already-developed landing page inside `development/landing/`.

OpenCode must:

1. Inspect `development/landing/` recursively before creating or moving frontend files.
2. Identify the framework, build system, entry points, routes, reusable components, fonts, design tokens, images, animations, and deployment configuration.
3. Run the existing landing page using its own documented setup.
4. Capture its baseline build result and, where practical, screenshots of major breakpoints.
5. Preserve its current layout, visual identity, copy, interactions, animation behaviour, responsive behaviour, and assets.
6. Integrate the Admin Login entry without replacing the landing page.
7. Keep landing-page routes public and Admin routes protected.
8. Avoid destructive refactors. Any necessary change must have a clear reason and regression verification.

**Required route intent:**

- `/` — public landing page.
- `/admin/login` — Super Admin login.
- `/admin` — protected Admin Dashboard home.
- `/admin/vendors` — vendor management.
- `/admin/agents` — Delivery Agent management.
- `/admin/orders` — order management.
- `/admin/settings` — platform settings.

The route list is a recommended baseline; preserve existing route conventions if the repository already has an established compatible structure.

**Acceptance gate:** The original landing page remains recognisably and functionally intact, its build passes, and the Admin Login route is reachable without exposing protected dashboard content.

### 3.3 Product image and asset preservation

**Task PLAN-0003 — Inventory `product_images/`**

The owner will place supplied product images, banners, and other project images in the root folder `product_images/`.

OpenCode must:

- Inventory all files and record path, format, dimensions, file size, and likely intended use.
- Identify duplicate files and malformed or unsupported assets.
- Preview assets where possible; do not infer image content from filenames alone.
- Preserve the supplied official logo exactly. Do not redraw, replace, recolour, or distort it.
- Map each asset to its intended screen, entity, or component.
- Create an asset manifest such as `docs/design/ASSET_MAPPING.md`.
- Optimise copies for web/mobile delivery without destructive edits to the originals.
- Upload approved production assets to Supabase Storage.
- Persist Storage object keys or stable references in PostgreSQL where the data model requires them.
- Load production images from Storage URLs or signed URLs as appropriate; never rely on local repository paths at runtime.
- Avoid unrelated stock imagery, invented product imagery, duplicate placeholders, and broken image fallbacks.

**Acceptance gate:** Every required supplied asset is accounted for in the manifest, the logo is preserved, and application screens reference uploaded assets through the intended storage mechanism.

### 3.4 Baseline before implementation

**Task PLAN-0004 — Establish a clean baseline**

Run the existing applicable commands before changing code:

- Flutter dependency resolution, analysis, tests, and Android builds for both projects.
- Go formatting check, unit tests, vet, and build.
- Frontend dependency resolution, lint/type checks, tests, and production build.
- Existing migration/status checks against a safe development database.
- Existing Docker Compose configuration validation if present.

Record failures as pre-existing or newly introduced. Do not hide baseline failures by deleting tests or weakening checks.

---

## 4. Execution model and dependency management

### 4.1 Recommended delivery strategy

**ENGINEERING RECOMMENDATION:** Build a modular Go backend and deliver end-to-end vertical slices. A modular monolith is simpler to develop, test, deploy, and operate for this project than splitting the system into microservices. Preserve module boundaries so later extraction remains possible.

A vertical slice is complete only when its database migration, backend domain logic, API, authorization, client UI, error states, and automated tests work together.

### 4.2 Workstream ownership

| Workstream | Primary responsibility | Required collaboration |
|---|---|---|
| Product and decisions | Owner | All workstreams |
| Backend/platform | Go | Database, Flutter, React, QA |
| Database | PostgreSQL/Supabase | Backend, admin, QA |
| Android apps (Customer; shared Vendor & Delivery Agent) | Flutter | Backend, design, QA |
| Admin web | React/Vite | Backend, design, QA |
| Integrations | Go/backend plus client where required | Razorpay, maps, weather, OAuth, Groq |
| Design and assets | Existing landing page and supplied assets | Flutter, React |
| QA and release | Automated and manual validation | Every workstream |

### 4.3 Dependency principles

- Database schema and business invariants must be designed before dependent UI workflows are considered complete.
- Authentication and role authorization precede role-specific protected features.
- Vendor approval precedes the ability to publish an operational vendor catalogue.
- Product and inventory support precede customer cart and checkout.
- Order state transitions precede payment, vendor operations, and delivery assignment.
- Delivery assignment must not begin before order readiness and delivery pricing/distance rules are implemented.
- Admin configuration must exist before relying on configurable rates, limits, and service areas.
- Voice assistant tools must call existing authenticated domain services; do not duplicate business logic inside the LLM layer.
- Demo data must be seeded only after the schema and core workflows stabilise enough to represent valid state.

### 4.4 Phase exit rule

A phase is not complete because its screens exist. It is complete only when:

1. All phase tasks are implemented or explicitly deferred with owner approval.
2. Database migrations apply cleanly from an empty development database.
3. Tests for the phase pass.
4. Authorization and validation are verified.
5. Error, empty, loading, timeout, and retry states are covered where relevant.
6. No unresolved critical/high severity defect remains in the phase.
7. Documentation and API/schema contracts match the implementation.
8. The owner can run or review the phase deliverable.

---

## 5. Phase 0 — Engineering foundation and repository audit

**Goal:** Understand and preserve the existing codebase, establish a reproducible local environment, and create the engineering foundations for safe parallel development.

### PLAN-0.1 — Complete repository and source audit

- Execute PLAN-0001 through PLAN-0004.
- Read the PRD and all approved subsystem specifications.
- Extract requirements into traceable IDs.
- Identify current implementation that already satisfies requirements.
- Identify gaps, contradictions, and owner decisions still required.
- Do not rewrite working features solely to match a preferred coding style.

**Deliverables:**
- Repository audit.
- Requirements traceability matrix.
- Existing-build baseline report.
- Open decisions and risks register.

**Verification:** Every PRD acceptance criterion is mapped to one or more implementation tasks and tests.

### PLAN-0.2 — Establish project conventions

- Define folder boundaries for Flutter, Go, React, migrations, scripts, documentation, and tests.
- Define naming conventions, formatting rules, error conventions, logging conventions, and environment configuration.
- Define API response envelope and error format before broad endpoint implementation.
- Define database migration naming and forward-only migration policy.
- Define branch and pull-request conventions if the repository does not already have them.
- Add format/lint/test/build commands to project scripts or CI.
- Keep generated files distinguishable from hand-written source.

**ENGINEERING RECOMMENDATION:** Prefer small, domain-oriented packages and explicit interfaces over a large generic service layer.

**Deliverables:** Contribution instructions, scripts, lint/format configuration, CI baseline.

### PLAN-0.3 — Environment and secrets foundation

Create separate configurations for:

- Local development.
- Automated test.
- Demo/judging.
- Production.

Define configuration for:

- PostgreSQL/Supabase connection.
- Supabase Storage.
- JWT/session signing and OAuth configuration.
- Razorpay test credentials.
- OSRM/OSM endpoints and limits.
- OpenWeather credentials and limits.
- Groq API key and approved model configuration.
- Frontend/backend public URLs and CORS origins.
- Logging level and environment mode.

Requirements:

- Never commit `.env` files or real credentials.
- Provide `.env.example` containing names and safe placeholders only.
- Validate required variables at application startup.
- Fail closed when a required secret is missing.
- Do not log access tokens, passwords, payment secrets, private documents, or full sensitive payloads.
- Ensure demo secrets cannot be used in production.
- Do not put server-only secrets in Flutter or React bundles.

**Deliverables:** Environment templates, startup validation, secret-handling documentation.

### PLAN-0.4 — Local developer workflow

- Provide reproducible instructions for starting PostgreSQL and other required local dependencies.
- Provide commands for migrations, seed data, backend, both Flutter projects, and admin frontend.
- Ensure a new developer can start the project from a clean checkout.
- Verify the documented commands on the target development environment.
- Add health/readiness endpoints to the backend when the API foundation is created.

**Phase 0 completion criteria:**

- Repository audit accepted.
- Existing landing page and assets preserved.
- All application codebases (both Flutter projects, Go backend, and admin web) have known build/test baselines.
- Environment templates and secret rules exist.
- CI runs baseline formatting, linting, tests, and builds.
- Requirements traceability is started and covers the entire PRD.

---

## 6. Phase 1 — Platform foundation, identity, roles, and localization base

**Goal:** Build the secure application foundation and role-aware entry flows before implementing commerce.

### PLAN-1.1 — Database foundation

- Create the initial PostgreSQL migration structure.
- Implement core identity, account, role, session/token, profile, and audit foundations as specified by `DATABASE.md`.
- Define primary keys, foreign keys, uniqueness, check constraints, and indexes.
- Add created/updated timestamps and soft-delete fields only where the data model calls for them.
- Use database transactions for multi-record identity and role changes.
- Add migration status tracking and safe rollback/forward-repair procedures.
- Ensure schema changes are repeatable in local and test environments.

**Verification:**
- Empty database can be migrated to the current schema.
- Constraints reject invalid role/profile relationships.
- Migration runner reports applied migrations accurately.
- Tests verify transaction rollback on partial failure.

### PLAN-1.2 — Go application foundation

- Establish application startup and configuration loading.
- Add structured logging with sensitive-field redaction.
- Add request IDs/correlation IDs.
- Add health and readiness endpoints.
- Add routing, middleware, request validation, and consistent error responses.
- Add database connection management and graceful shutdown.
- Add dependency injection for repositories and external clients.
- Add central authorization checks and avoid relying only on frontend route guards.
- Add API versioning according to `API_SPECIFICATION.md`.

**Verification:** Backend starts with valid configuration, fails safely with invalid configuration, connects to the database, and exposes health/readiness endpoints without leaking secrets.

### PLAN-1.3 — Authentication and account lifecycle

Implement the PRD-defined registration, login, account linking, and authentication flows.

- Customer registration and login.
- Google OAuth flow and account-linking safeguards.
- Vendor application/account creation.
- Delivery Agent application/account creation.
- Super Admin authentication.
- Session/token creation, refresh, expiry, revocation, and logout.
- Password hashing using a modern password-hashing algorithm if passwords are supported.
- Account status checks on every protected request.
- Duplicate identity handling and safe account linking.
- Rate limits for authentication endpoints.
- Generic authentication failure responses that do not reveal whether an account exists.
- Server-side validation of OAuth callback/state/nonce as applicable.

Do not create an unapproved self-service Super Admin registration flow.

**Verification:**
- Valid user can authenticate.
- Invalid credentials fail.
- Expired/revoked token fails.
- Disabled or unapproved role cannot access protected capabilities.
- Customer cannot call vendor, agent, or admin endpoints.
- OAuth account linking cannot attach an identity to the wrong user.

### PLAN-1.4 — RBAC and role-specific navigation

Implement server-enforced permissions for:

- Customer.
- Vendor.
- Delivery Agent.
- Super Admin.

Create role-specific navigation and route guards in Flutter and React, but treat them only as usability controls. The Go backend remains authoritative.

**Verification:** Automated authorization tests cover allowed and denied role/action combinations for every protected module.

### PLAN-1.5 — Flutter application shells

- Create or adapt two independent Flutter Android projects: the Customer app and the shared Vendor & Delivery Agent app.
- Implement authenticated session restoration in both apps.
- Implement Customer post-login routing in the Customer app and role-aware Vendor/Agent post-login routing in the shared app.
- Provide Customer navigation in the Customer app and separate Vendor and Delivery Agent navigation shells in the shared app.
- Ensure users cannot switch into a role they do not possess.
- Add common loading, offline/network error, empty, and retry patterns.
- Add app-level error handling and safe logging.
- Preserve any existing working app modules.

**Verification:** Each role lands in its correct experience; unauthorised deep links are rejected by both client and server.

### PLAN-1.6 — Admin landing-page integration

- Preserve the public landing page in `development/landing/`.
- Add or connect the Admin Login route.
- Implement Super Admin login against the Go API.
- Add protected Admin route handling.
- Restore sessions safely and redirect unauthenticated users to login.
- Ensure public routes do not accidentally render admin data.
- Keep the existing landing page design intact.

**Verification:** Public landing page remains public; login works; dashboard routes reject unauthenticated and non-admin sessions.

### PLAN-1.7 — Localization infrastructure

**CONFIRMED:** English, Kannada, and Hindi are required across Customer, Vendor, Delivery Agent, and Admin surfaces. English is the default. First launch must offer language selection with English preselected. The user can change language without logging out.

Implement:

- A central translation catalogue for all three languages.
- Stable translation keys rather than hard-coded display strings.
- First-launch language selection.
- Persisted language preference.
- In-app language switching without session loss.
- Locale-aware date, time, number, and currency formatting.
- Translation coverage checks for missing keys.
- Appropriate Kannada and Hindi fonts/fallbacks.
- RTL readiness is not required unless later specified; do not add unrequested language scope.
- Localise validation messages, empty states, permission explanations, errors, accessibility labels, and status labels—not just navigation headings.

**Verification:** All currently implemented screens can switch among the three languages without logout; no untranslated key or accidental hard-coded user-facing string remains in the completed screens.

### PLAN-1.8 — Tap-to-Read foundation

**CONFIRMED:** Tap-to-Read is optional and off by default, distinct from the AI Voice Assistant and Android TalkBack.

Implement the shared preference and accessibility service foundation:

- Persist enabled/disabled state.
- Expose a clear setting and status.
- Support speaking the accessible label/content of supported tappable controls and content items.
- Speak in the selected UI language where a compatible voice is available.
- Provide stop speech and speech-rate controls.
- Do not intercept or block the normal tap action.
- Do not duplicate or conflict with TalkBack semantics.
- Do not automatically speak passwords, OTPs, payment credentials, full phone numbers, private documents, or other sensitive values.
- Do not speak sensitive content unless a later explicit and safe product decision allows it.
- Ensure disabling the feature stops new speech and cancels active speech.
- Handle unavailable TTS voices gracefully.

**Verification:** Default state is off; toggling persists; normal action still occurs; stop works; sensitive content is excluded; TalkBack remains usable.

**Phase 1 completion criteria:**

- Authentication and RBAC are enforced end-to-end.
- The Customer app supports Customer flows; the shared Flutter app supports Vendor and Delivery Agent roles with separate experiences.
- Admin login is connected to the preserved landing page.
- Initial localization and Tap-to-Read foundations are in place.
- Database migrations and backend foundations pass tests.

---

## 7. Phase 2 — Vendor onboarding, approval, catalogue, inventory, and assets

**Goal:** Enable vendors to apply, be approved by Admin, configure their shop, and maintain a valid catalogue and stock.

### PLAN-2.1 — Vendor onboarding workflow

- Implement vendor application form and server-side validation.
- Capture all required business, contact, address, service-area, and operating details from the PRD.
- Validate required fields, formats, uniqueness, and consent where applicable.
- Support the PRD-defined document upload flow.
- Store uploaded documents in the approved storage location with private access controls.
- Keep application status explicit: pending, approved, rejected, or other PRD-defined states.
- Prevent unapproved vendors from publishing products or accepting orders.
- Record approval/rejection actor, timestamp, and reason where required.
- Ensure resubmission follows the approved status rules.

**Verification:** Pending and rejected vendors cannot operate; approved vendors can access vendor functions; status changes are audited.

### PLAN-2.2 — Admin vendor approval

- Build vendor application list, filters, details, and review actions.
- Show required business details and private documents only to authorised Admin users.
- Implement approve/reject actions with validation and audit events.
- Prevent duplicate or conflicting approval actions.
- Notify the vendor through the PRD-supported notification mechanism; do not add push/SMS/email channels that are out of scope.
- Provide clear status feedback in the Vendor role experience of the shared Vendor & Delivery Agent app.

**Verification:** Admin can review and decide; non-admin cannot; vendor state changes are reflected consistently.

### PLAN-2.3 — Vendor profile and operating status

- Implement shop profile editing.
- Implement business hours and availability fields as specified.
- Implement Offline/Online state.
- Offline vendors remain discoverable but cannot accept new orders.
- Implement independent Delivery and Pickup toggles.
- Ensure Pickup fee remains zero.
- Enforce the rule on the backend, not only in UI.
- Define behaviour for existing accepted orders when vendor goes Offline according to the PRD; do not silently cancel them.

**Verification:** Backend tests prove Offline blocks new acceptance while existing valid orders follow the documented lifecycle.

### PLAN-2.4 — Categories and product catalogue

- Seed or administer platform-defined categories according to the PRD.
- Do not implement vendor-created categories; this is out of scope.
- Implement product create, read, update, availability, and soft-delete behaviour.
- Implement product name, description, category, price, image reference, availability, and all other PRD-defined attributes.
- Implement product variants and variant-level price/stock fields only as specified.
- Do not add multiple product images or per-variant stock if excluded by the PRD.
- Validate prices and quantities on the server.
- Prevent invalid negative price/stock values.
- Define how unavailable and deleted products appear in historical orders.

**Verification:** CRUD and validation tests; historical order line items remain readable after product edits or deletion.

### PLAN-2.5 — Inventory and stock invariants

- Implement stock adjustment and availability rules.
- Implement stock reservation at vendor acceptance.
- Ensure reservation and order acceptance occur atomically.
- Prevent overselling under concurrent order acceptance.
- Release or restore stock on the exact cancellation/timeout paths defined in the PRD.
- Keep inventory changes auditable.
- Do not reserve stock merely because a customer added an item to a cart unless the PRD says otherwise.

**Verification:** Concurrency tests prove two simultaneous orders cannot reserve more stock than is available; rollback restores consistent stock.

### PLAN-2.6 — Storage asset pipeline

- Complete `product_images/` asset inventory.
- Upload approved assets to Supabase Storage.
- Define public/private bucket rules per asset class.
- Persist object keys and metadata.
- Generate appropriate URLs at runtime.
- Validate file type, size, and image dimensions.
- Prevent path traversal and untrusted content upload.
- Avoid exposing private vendor/agent documents through public buckets.

**Verification:** Product images render from Storage; private documents require authorised access; invalid files are rejected.

### PLAN-2.7 — Vendor Flutter screens

Implement and integrate:

- Vendor onboarding and application status.
- Vendor profile and shop settings.
- Operating status and service toggles.
- Category browsing/selection.
- Product list and product editor.
- Product variant management.
- Inventory/availability controls.
- Image upload and preview.
- Loading, empty, validation, permission, network, and server-error states.

**Phase 2 completion criteria:**

- Vendor application and Admin approval work end-to-end.
- Approved vendors can manage catalogue and inventory.
- Offline and service-toggle rules are enforced.
- Supplied product assets are used through Storage.
- Stock reservation is safe under concurrent operations.

---

## 8. Phase 3 — Customer discovery, addresses, catalogue, and single-vendor cart

**Goal:** Enable customers to discover eligible local vendors, browse products, and build a valid single-vendor cart.

### PLAN-3.1 — Customer profile and address management

- Implement customer profile completion and editing.
- Implement saved address creation, editing, selection, and deletion according to PRD rules.
- Validate required address fields and service PIN code.
- Handle location permission denied, approximate location, and manual address entry.
- Do not require precise location permission when the user can provide a valid manual address.
- Ensure address ownership is checked on every API call.
- Prevent one customer from reading or modifying another customer's addresses.

**Verification:** Ownership tests and address validation tests pass.

### PLAN-3.2 — Vendor discovery

- Implement vendor listing using the PRD-defined discovery and serviceability rules.
- Use configured service PIN codes and supported location logic.
- Show Offline vendors as discoverable while clearly preventing new order acceptance.
- Display Delivery and Pickup availability independently.
- Use OSM/OSRM only for the capabilities specified by the PRD.
- Handle geocoding/routing provider errors with a clear retry or manual path.
- Do not fabricate distance or availability if the provider fails.
- Do not implement customer-facing live delivery tracking or ETA.

**Verification:** Serviceable and non-serviceable vendors are handled correctly; provider failures do not produce false distance claims.

### PLAN-3.3 — Product browsing

- Implement vendor catalogue and product detail views.
- Show product variants and current availability.
- Handle unavailable, out-of-stock, and removed products.
- Use Storage-backed images.
- Support search/filtering only to the extent specified in the PRD.
- Localise all visible text and status labels.

**Verification:** Catalogue data is API/database-backed; no production product arrays are hardcoded in Flutter.

### PLAN-3.4 — Single-vendor cart

- Implement cart add/update/remove.
- Enforce one vendor per cart.
- When the customer attempts to add from a different vendor, follow the PRD-defined confirmation/replace behaviour.
- Revalidate product existence, price, availability, variant, and quantity at checkout.
- Never trust client-calculated totals.
- Display item subtotal and applicable delivery/pickup fees according to the PRD.
- Pickup fee must be zero.
- Persist or restore cart only as specified; do not create an unapproved cross-device cart requirement.

**Verification:** Automated tests prove mixed-vendor cart state is impossible, including concurrent and stale-client scenarios.

### PLAN-3.5 — Customer Flutter screens

Implement:

- Home/discovery.
- Vendor list and details.
- Product list/details.
- Variant selection.
- Cart.
- Address selection.
- Delivery/Pickup choice.
- Checkout summary.
- Empty, loading, validation, and network states.
- Language selection and language switching on all implemented screens.
- Tap-to-Read support on supported controls and content.

**Phase 3 completion criteria:**

- Customer can discover a vendor, browse products, select variants, and build a single-vendor cart.
- Address and serviceability validation is enforced.
- Client totals are never authoritative.
- All customer screens completed so far are localised and accessibility-aware.

---

## 9. Phase 4 — Order lifecycle, pricing, payment, cancellation, and Udhaar foundation

**Goal:** Build the transactional core. This is a critical-path phase and must be implemented with strict database consistency and concurrency testing.

### PLAN-4.1 — Order domain and state machine

Implement the exact PRD order states and permitted transitions.

- Define transition rules centrally in Go.
- Reject invalid transitions.
- Record actor, timestamp, and reason for state changes.
- Use transactions for state changes that also update stock, payment, delivery, or ledger records.
- Make state changes idempotent where requests can be retried.
- Preserve historical order line-item snapshots so catalogue edits do not alter prior orders.
- Define cancellation and rejection behaviour exactly from the PRD.
- Ensure all user-visible status labels map to the same canonical backend states.

**Verification:** State-machine tests cover every allowed transition, every prohibited transition, and repeated requests.

### PLAN-4.2 — Vendor response timeout

**CONFIRMED:** Vendor response timeout is 10 minutes.

- Start the timeout at the PRD-defined order submission point.
- Persist the deadline; do not rely on an in-memory timer in a mobile client.
- Implement a backend worker/scheduler to expire unanswered requests.
- Make timeout processing safe to run more than once.
- Resolve races between vendor acceptance, rejection, and timeout using a transaction/conditional update.
- Apply the PRD-defined cancellation and stock behaviour.
- Surface timeout state to customer and vendor.

**ENGINEERING RECOMMENDATION:** Use a database-backed scheduled-job/worker pattern initially. Do not add Redis or a separate queue unless load or reliability requirements justify it and the owner approves the operational cost.

**Verification:** Simulated clock tests and concurrent acceptance/timeout tests prove only one terminal outcome is committed.

### PLAN-4.3 — Price calculation and snapshots

Implement server-side calculations for:

- Item subtotal.
- Delivery fee using OSRM road distance and configured customer per-kilometre rate.
- Pickup fee of zero.
- Applicable platform charges/taxes only if explicitly required by the PRD.
- Commission snapshot.
- Final payable amount.

Rules:

- The client may display an estimate but cannot set the final payable amount.
- Snapshot the rates and calculated values used for the order.
- If OSRM cannot provide a valid route distance, follow the PRD fallback: retry, then show an error/manual delivery path; do not invent a distance.
- Use integer minor currency units or another explicitly documented exact-money representation; avoid floating-point money arithmetic.

**Verification:** Unit tests cover rounding, boundaries, minimums, missing route results, and historical snapshot stability.

### PLAN-4.4 — Razorpay Test Mode

- Create payment intent/order only after the vendor acceptance point required by the PRD.
- Do not initiate UPI payment before vendor acceptance.
- Implement the 10-minute payment timeout.
- Verify payment signature/status on the server.
- Validate amount, currency, order association, and payment state.
- Process webhooks idempotently.
- Handle duplicate, delayed, out-of-order, invalid-signature, failed, cancelled, and timed-out payment events.
- Never mark an order paid based only on a client callback.
- Do not store card/UPI credentials.
- Keep the integration in Razorpay Test Mode for this project stage.
- Do not implement automated vendor marketplace settlement or split payout; these are excluded/deferred.

**Verification:** Test cases include success, failure, timeout, invalid signature, duplicate webhook, mismatched amount, and replay attempts.

### PLAN-4.5 — Cash payment and cash handover foundation

- Implement cash payment selection only where allowed by the PRD.
- Track the expected cash amount and the actor responsible at each lifecycle stage.
- Implement Delivery Agent-to-Vendor handover confirmation.
- Ensure the vendor confirmation is authenticated and tied to the correct order/agent.
- Prevent duplicate handover confirmation.
- Record reconciliation/audit events.
- Handle disputes or mismatch through the PRD-defined admin process; do not invent automatic resolution.

**Verification:** Cash state cannot be marked handed over without the required confirmation; duplicate requests do not duplicate ledger entries.

### PLAN-4.6 — Udhaar credit ledger

- Implement eligibility checks and credit limit enforcement.
- Create a ledger-based credit/debit history.
- Ensure order credit, repayment, reversal, and adjustment entries are atomic with their related business event.
- Prevent spending beyond available credit.
- Prevent duplicate credit or repayment posting.
- Display only the Udhaar balance in Customer and Vendor interfaces.
- Keep detailed ledger access restricted to authorised backend/Admin functions as specified.
- Ensure customer/vendor UI does not expose internal ledger records.
- Define the PRD-approved repayment workflow and reconciliation states.

**Verification:** Ledger sum reconciles to the displayed balance; concurrent credit usage cannot exceed the limit; duplicate events do not double-post.

### PLAN-4.7 — Customer order history and detail

- Implement order list and order detail.
- Show canonical order status and payment state.
- Show item/price snapshots.
- Show delivery/pickup information without a live map or ETA.
- Show Udhaar balance where applicable, not internal ledger rows.
- Localise order statuses and messages.

**Phase 4 completion criteria:**

- Order lifecycle works end-to-end.
- Vendor timeout and payment timeout are durable and race-safe.
- Razorpay Test Mode verification is server-side.
- Cash handover and Udhaar accounting are consistent.
- Pricing and commission snapshots are immutable for historical orders.

---

## 10. Phase 5 — Vendor order operations, fulfilment, Udhaar operations, and reports

**Goal:** Give vendors a complete operational workflow for accepted orders through fulfilment and permitted financial operations.

### PLAN-5.1 — Vendor order inbox

- Implement incoming order list and detail.
- Show time remaining for the 10-minute response window using server deadlines.
- Provide accept/reject actions.
- Disable actions after the order is no longer actionable.
- Handle stale screens and concurrent state changes.
- Display payment and fulfilment state accurately.
- Do not expose customer information beyond what is needed for fulfilment.

### PLAN-5.2 — Vendor preparation workflow

- Implement preparation status changes according to the PRD.
- Implement Ready transition.
- Ensure Ready is the precondition for delivery-request creation.
- For pickup orders, expose the correct ready/collection workflow.
- Prevent an order from being prepared or completed through invalid state transitions.
- Preserve actor and timestamp history.

### PLAN-5.3 — Vendor stock and catalogue operations

- Complete inventory adjustments and availability toggles.
- Reflect stock changes in customer catalogue.
- Prevent changes from corrupting active order snapshots.
- Apply reservation release rules for cancellation, rejection, timeout, and other PRD-defined terminal states.
- Provide low-stock indicators only if the PRD requires them; do not add forecasting/recommendation features.

### PLAN-5.4 — Vendor Udhaar operations

- Show customer Udhaar balance where permitted.
- Implement repayment confirmation and the exact approved flow.
- Ensure every repayment produces one ledger entry.
- Prevent vendor users from altering ledger balances directly.
- Provide clear status for pending/confirmed/failed repayment where applicable.
- Audit sensitive financial actions.

### PLAN-5.5 — Vendor reviews and historical reports

- Implement review visibility and response/moderation behaviour only where specified.
- Implement historical order reports required by the PRD.
- Use database-backed aggregation, not hardcoded chart data.
- Apply vendor ownership filters in every report query.
- Use the correct timezone/date boundaries.
- Do not add PDF/Excel exports; these are out of scope.
- Do not add AI forecasting or recommendations.

### PLAN-5.6 — Weather information

- Integrate OpenWeather only for the PRD-defined vendor use case.
- Define caching and request limits based on provider plan.
- Display source freshness and handle stale/unavailable data honestly.
- Do not use weather data to change prices or automatically make business decisions.
- Confirm provider plan and quota before production reliance (**DEFERRED / TBD**).

**Phase 5 completion criteria:**

- Vendor can process an order from incoming request to Ready/fulfilment.
- Stock remains consistent.
- Udhaar repayments reconcile.
- Vendor reports are scoped to the authenticated vendor.
- Weather failure does not break core order operations.

---

## 11. Phase 6 — Delivery Agent onboarding, dispatch, fulfilment, GPS, and earnings

**Goal:** Build the delivery workflow in the shared Vendor & Delivery Agent Flutter app, from Agent approval through job completion and cash handover.

### PLAN-6.1 — Agent onboarding and Admin approval

- Implement Agent application and required profile fields.
- Upload required licence/identity documents using private storage.
- Validate file types and size.
- Restrict document access to authorised Admin users and the relevant Agent.
- Implement pending, approved, rejected, and any PRD-defined status.
- Prevent unapproved Agents from becoming available or accepting deliveries.
- Audit approval and rejection.

### PLAN-6.2 — Agent availability and capacity

- Implement online/offline availability.
- Implement active-delivery count and configured cap.
- Prevent agents at capacity from receiving or accepting additional jobs.
- Revalidate capacity on the backend at acceptance time.
- Handle an Agent becoming unavailable while a request is pending.
- Avoid relying on stale client-side availability.

### PLAN-6.3 — Delivery request creation

- Create a delivery request only after the order reaches Ready and only for Delivery orders.
- Ensure Pickup orders do not create delivery jobs.
- Snapshot required delivery data and relevant pricing inputs.
- Define the 10-minute acceptance deadline.
- Broadcast to eligible Agents according to PRD eligibility rules.
- Prevent ineligible or unapproved Agents from seeing/accepting requests.

### PLAN-6.4 — Atomic first-agent-wins assignment

- Implement an atomic assignment operation.
- Recheck request state, Agent approval, Agent availability, and active-delivery cap inside the transaction.
- Ensure exactly one Agent can win a request.
- Return a clear already-assigned/expired response to losing Agents.
- Make retries idempotent.
- Record assignment actor, time, and request state.

**Verification:** High-concurrency tests submit multiple Agent acceptances simultaneously and prove exactly one assignment succeeds.

### PLAN-6.5 — Delivery lifecycle

Implement the PRD-defined delivery states and transitions, including:

- Assigned/accepted.
- Pickup arrival/collection confirmation where specified.
- In transit.
- Delivered.
- Failed delivery and the permitted reason/evidence flow.
- Return/escalation handling only as specified by the PRD.

Rules:

- Delivery Agent cannot alter unrelated order/payment data.
- A delivery cannot be marked delivered by an unauthorised Agent.
- Status updates are idempotent and audited.
- Customer sees order status only; no customer-facing live map or ETA.

### PLAN-6.6 — GPS updates and retention

**CONFIRMED:** GPS updates every 30 seconds during active delivery; only the latest location is retained.

- Request location permission with a clear explanation.
- Start updates only for an active delivery and the permitted lifecycle window.
- Send updates every 30 seconds while active.
- Stop updates immediately after delivery completion, cancellation, or other terminal state.
- Store/overwrite the latest location record rather than retaining a route history.
- Apply access control so only permitted operational users can access the latest location.
- Avoid logging precise coordinates.
- Handle permission denial, poor signal, app backgrounding, and network interruption.
- Do not make GPS a prerequisite for unrelated features in the Delivery Agent role experience of the shared app.

**Verification:** Tests confirm location is not collected outside active delivery and old location points are not retained as a tracking history.

### PLAN-6.7 — Cash handover

- Connect Agent cash collection state to Vendor handover.
- Require the specified Vendor confirmation.
- Prevent duplicate handover.
- Display pending/confirmed states to the relevant parties.
- Provide Admin reconciliation visibility as specified.
- Audit all cash custody transitions.

### PLAN-6.8 — Agent earnings and payout records

Implement the specified earning formula:

`agent_earning = max(minimum_agent_pay, OSRM_road_distance × configured_agent_per_km_rate)`

- Use the valid OSRM road distance, not straight-line distance.
- Snapshot the rate and result for each completed delivery.
- Do not fabricate distance when OSRM fails.
- Define retry/manual exception behaviour consistent with the PRD.
- Record earnings entries once per eligible completed delivery.
- Implement weekly payout records/visibility as specified.
- Do not implement automated Agent bank payouts; this is excluded.
- Reconcile payout records to earning entries and adjustments.

**Phase 6 completion criteria:**

- Agent onboarding and approval work.
- Eligible Agents can receive and accept requests.
- Atomic assignment passes concurrency tests.
- Agent can complete a delivery and required cash handover.
- GPS retention follows the latest-location-only rule.
- Earnings and payout records reconcile.

---

## 12. Phase 7 — Super Admin dashboard, platform controls, finance, and audit

**Goal:** Deliver a protected operational control plane for the Super Admin.

### PLAN-7.1 — Admin application shell

- Integrate with the existing landing page project without replacing it.
- Implement protected Admin layout, navigation, breadcrumbs, loading states, and error boundaries.
- Apply the landing page's existing palette as the Admin visual reference, while respecting any owner-provided design tokens.
- Do not invent a new brand identity or redesign the official logo.
- Ensure responsive behaviour for the supported Admin usage contexts.
- Implement role/session expiry and logout behaviour.

### PLAN-7.2 — Dashboard overview

- Build database-backed metrics and summaries.
- Display only metrics defined by the PRD.
- Use consistent date/time boundaries and currency formatting.
- Provide empty and loading states.
- Do not hardcode chart series, totals, or counts.
- Do not add AI-driven forecasting.

### PLAN-7.3 — Vendor management

- List, search, filter, and inspect vendor applications and approved vendors.
- Approve/reject applications.
- View operational status and service toggles.
- Restrict private documents and sensitive information.
- Apply audit logging to administrative actions.

### PLAN-7.4 — Delivery Agent management

- List, search, filter, and inspect Agent applications and approved Agents.
- Approve/reject applications.
- View availability, active deliveries, and permitted operational status.
- View relevant earnings/payout records.
- Do not expose unnecessary precise location history; the system retains only latest location.

### PLAN-7.5 — Order operations

- List and filter orders.
- Inspect order, payment, fulfilment, and delivery state.
- Provide only the administrative actions permitted by the PRD.
- Do not add arbitrary state editing that bypasses domain transitions.
- Ensure any administrative correction has a reason and audit record.

### PLAN-7.6 — Pricing, commission, and service-area settings

Implement PRD-defined configuration for:

- Customer delivery per-kilometre rate.
- Agent per-kilometre earning rate.
- Minimum Agent pay.
- Commission rate.
- Service PIN codes/areas.
- Any other expressly specified operational limits.

Rules:

- Validate ranges and permissions.
- Snapshot applicable rates for new transactions.
- Do not retroactively alter historical orders or earnings.
- Record who changed a setting, old/new values, and time.
- Require confirmation for high-impact changes where appropriate.

### PLAN-7.7 — Finance, cash reconciliation, refunds, and payouts

- Implement the PRD-defined financial views and operations.
- Reconcile payment records against orders.
- Reconcile cash handover against expected cash.
- Reconcile Udhaar ledger balances.
- Reconcile commission and Agent earnings.
- Maintain payout records.
- Implement refunds only within the PRD-supported scope and Razorpay Test Mode capabilities.
- Do not implement automated vendor marketplace settlement/split payout.
- Do not implement automated Agent bank payout.

### PLAN-7.8 — Audit and moderation

- Provide searchable audit history for sensitive administrative and financial actions.
- Record actor, action, target, timestamp, and relevant before/after metadata without secrets.
- Restrict audit visibility to Super Admin.
- Implement review moderation only as specified.
- Prevent ordinary users from editing or deleting audit records.

**Phase 7 completion criteria:**

- Admin login is protected and connected to the landing page.
- Admin can perform all PRD-required management tasks.
- Dashboard figures are database-backed.
- Pricing changes are audited and do not rewrite snapshots.
- Finance and reconciliation views agree with source records.

---

## 13. Phase 8 — AI Voice Assistant, weather integration completion, and accessibility completion

**Goal:** Deliver the multilingual voice assistant and complete the accessibility features without compromising core commerce workflows.

### PLAN-8.1 — Voice assistant client foundation

Use the approved voice architecture:

- Flutter/Dart client.
- Riverpod state management.
- Android-native speech-to-text through `speech_to_text`.
- Native text-to-speech through `flutter_tts`.
- Go assistant module.
- Groq as the only hosted LLM provider.

Implement:

- Microphone permission flow.
- Clear listening, processing, speaking, success, and error states.
- Start/stop/cancel controls.
- Interruption handling.
- Selected-language handling for Kannada, English, and code-mixed speech as supported.
- Text fallback for users who cannot or do not want to speak.
- No raw audio retention by default.
- Clear indication when the assistant cannot understand or safely complete a request.

### PLAN-8.2 — Groq model eligibility and routing

Candidate models identified for benchmarking include:

- `openai/gpt-oss-20b`
- `openai/gpt-oss-120b`
- `qwen/qwen3.8-27b`

**DEFERRED / TBD:** Availability, account eligibility, rate limits, and model identifiers must be verified against the actual Groq account before selecting the production primary and fallback.

- Benchmark only models available to the project account.
- Configure a primary and approved fallback model.
- Automatically switch only when the primary reaches the defined free-tier limit or another explicitly approved fallback condition.
- Do not route to another hosted provider.
- Record model selection and fallback reason without storing sensitive user content unnecessarily.
- Use timeouts, bounded retries, and rate-limit handling.
- Never retry a state-changing tool call in a way that can duplicate the action.

### PLAN-8.3 — Intent, tool, and confirmation layer

- Define a finite allowlist of supported intents.
- Define typed tool schemas and strict parameter validation.
- Use authenticated user identity from the backend session, not from LLM-generated arguments.
- Enforce role, ownership, and permissions in the Go domain layer.
- Separate read-only tools from state-changing tools.
- Require explicit confirmation for sensitive/state-changing actions as specified.
- Never allow the LLM to bypass normal API/domain validation.
- Never allow cross-user data access.
- Do not let the model invent product availability, order status, balance, price, weather, or payment state.
- If a request is ambiguous, ask a clarifying question instead of guessing.
- If an action fails, report the actual backend result.

### PLAN-8.4 — Kannada and code-mixed support

- Build a benchmark corpus of at least 150 representative utterances.
- Include Kannada, English, Kannada-English code-mixing, varied accents/phrasing, common commerce vocabulary, and negative/ambiguous examples.
- Measure intent classification, tool selection, parameter extraction, and safe refusal/clarification.
- Include speech recognition errors and transliteration variants.
- Ensure spoken responses use the selected language where supported.
- Avoid claiming full language coverage for intents that have not passed tests.

### PLAN-8.5 — Voice safety and benchmark gate

Required benchmark targets from the voice specification:

- At least 90% supported-intent accuracy.
- At least 95% correct tool selection.
- Zero unauthorised or cross-user actions.
- Zero sensitive actions without required confirmation.
- Zero duplicate state-changing execution.

Test:

- Rate limit and provider outage.
- Primary model free-limit exhaustion and fallback.
- All eligible models unavailable.
- Speech permission denied.
- STT/TTS unavailable.
- Network interruption.
- Ambiguous command.
- User cancellation during processing.
- Repeated utterance and duplicate request.
- Tool timeout and partial failure.
- User role does not permit requested action.

Do not release the assistant as an action-capable feature until the safety gates pass.

### PLAN-8.6 — Complete Tap-to-Read

- Add supported labels/content across Customer, Vendor, Agent, and Admin surfaces.
- Verify speech language follows UI language.
- Verify stop and speech-rate controls.
- Verify sensitive-value exclusion.
- Verify the feature does not block normal taps.
- Verify TalkBack compatibility.
- Verify feature remains off by default and can be toggled at any time.

### PLAN-8.7 — Complete weather integration

- Confirm OpenWeather account plan, quotas, and permitted use.
- Complete backend adapter, caching, timeout, and error handling.
- Ensure weather does not block ordering, vendor order acceptance, or delivery.
- Display stale/unavailable status honestly.
- Keep weather advisory-only unless the PRD explicitly says otherwise.

**Phase 8 completion criteria:**

- Voice assistant works through Groq only.
- Model fallback is limited to eligible approved Groq models.
- Benchmark targets and safety requirements pass.
- Tap-to-Read is complete and independent from AI Voice Assistant.
- Weather integration is stable and does not block core workflows.

---

## 14. Phase 9 — Integration hardening, security, demo dataset, and release validation

**Goal:** Prove that the entire system works together, is safe to demonstrate, and satisfies the PRD acceptance criteria.

### PLAN-9.1 — End-to-end workflow verification

Test complete journeys, not only isolated screens. Run the Customer journey in the Customer app and the Vendor and Delivery Agent journeys in the shared app under their respective authorized roles.

**Customer journey**
1. Register/login.
2. Select language.
3. Complete profile and address.
4. Discover a vendor.
5. Browse products and variants.
6. Add products from one vendor.
7. Attempt a cross-vendor addition and verify the required behaviour.
8. Checkout with Delivery or Pickup.
9. Submit order.
10. Observe vendor response lifecycle.
11. Complete payment or eligible Udhaar/cash flow.
12. Observe status updates.
13. Complete pickup/delivery.
14. Review order and use supported review flow.

**Vendor journey**
1. Apply.
2. Wait for Admin approval.
3. Configure shop profile and operating state.
4. Configure Delivery/Pickup toggles.
5. Add products and variants.
6. Adjust stock.
7. Receive order.
8. Accept/reject within the response window.
9. Prepare and mark Ready.
10. Complete pickup/delivery-related vendor actions.
11. Process permitted Udhaar/cash handover actions.
12. Review reports.

**Delivery Agent journey**
1. Apply.
2. Submit required documents.
3. Receive Admin approval.
4. Set availability.
5. Receive eligible delivery request.
6. Accept request.
7. Collect order.
8. Update delivery state.
9. Send 30-second GPS updates while active.
10. Complete delivery or permitted failure flow.
11. Complete cash handover when applicable.
12. Review earnings/payout records.

**Admin journey**
1. Visit public landing page.
2. Open Admin Login.
3. Authenticate as Super Admin.
4. Review vendor applications.
5. Review Agent applications.
6. Inspect orders.
7. Configure rates/service areas.
8. Review finance and reconciliation.
9. Review audit history.
10. Log out and verify protected-route behaviour.

### PLAN-9.2 — Security validation

- Verify authentication, session expiry, refresh, revocation, and logout.
- Verify every role/action authorization combination.
- Verify ownership checks for addresses, orders, products, documents, and records.
- Verify SQL injection protections through parameterized queries.
- Verify XSS and unsafe rendering protections in React.
- Verify CSRF protections where cookie-based authentication is used.
- Verify CORS allowlists.
- Verify upload MIME/size/content validation and private storage policies.
- Verify rate limits and abuse controls.
- Verify secret redaction in logs and error responses.
- Verify payment signature validation and webhook replay protection.
- Verify no production secrets are embedded in mobile/web bundles.
- Verify GPS collection and retention boundaries.
- Verify sensitive assistant data is not exposed or spoken.
- Run dependency and static analysis checks.
- Record unresolved findings and owner-approved risk acceptance.

### PLAN-9.3 — Concurrency and consistency validation

At minimum test:

- Two customers competing for final available stock.
- Two vendor actions racing against the 10-minute order timeout.
- Payment callback racing against payment timeout.
- Duplicate Razorpay webhook delivery.
- Two Agents accepting one delivery request.
- Agent acceptance racing with availability/capacity changes.
- Duplicate cash handover confirmation.
- Duplicate Udhaar repayment event.
- Duplicate earning generation.
- Concurrent Admin rate changes and new order creation.
- Retry after client/network timeout for state-changing endpoints.

For each scenario, prove database invariants and exactly-once business effects, even if the transport request is delivered more than once.

### PLAN-9.4 — Performance and resilience

- Test API latency under representative demo and expected project load.
- Test database connection exhaustion and recovery.
- Test slow/unavailable OSRM, OpenWeather, Groq, and Razorpay dependencies.
- Ensure external provider failures do not corrupt internal transactions.
- Add bounded timeouts and retries.
- Ensure background jobs can restart and safely resume.
- Check startup, screen responsiveness, image loading, and memory usage in both Flutter apps.
- Check Admin dashboard query efficiency and pagination.
- Add indexes only based on actual query patterns and schema design.

Do not claim production-scale capacity without measured load-test evidence.

### PLAN-9.5 — Demo dataset

Implement the full database-backed demo plan in `DEMO_DATA.md`.

- Seed data into PostgreSQL, not frontend mock arrays.
- Keep demo data isolated from production.
- Make seed scripts idempotent.
- Use fictional identities and addresses.
- Create the specified role personas and representative workflow records.
- Include valid order, payment, stock, delivery, Udhaar, commission, earning, payout, review, audit, and assistant-session examples.
- Maintain referential and financial consistency.
- Use supplied assets through Supabase Storage.
- Do not fabricate Razorpay success, OSRM distance, weather, or Groq results.
- Provide safe demo reset and validation commands.
- Guard reset/seed operations so they cannot run against production.

### PLAN-9.6 — Accessibility, localization, and device validation

- Verify English, Kannada, and Hindi on every role surface.
- Verify text expansion, truncation, font rendering, and layout wrapping.
- Verify language change without logout.
- Verify Tap-to-Read default-off, persistence, stop, rate, and sensitive-data safeguards.
- Verify TalkBack compatibility.
- Verify permission denial and recovery.
- Test supported Android versions/devices based on the project's declared support matrix.
- Test network loss/recovery and app background/foreground transitions.

### PLAN-9.7 — Acceptance-criteria traceability

Create a final traceability matrix mapping **AC-01 through AC-37** to:

- Requirement description.
- Implemented module.
- API/domain function.
- Database entities/migrations.
- UI screen or interaction.
- Automated test ID.
- Manual verification evidence.
- Status: pass, fail, blocked, or owner-approved deferred.

Do not mark a criterion passed because a screen exists. Require behaviour-level evidence.

### PLAN-9.8 — Release candidate and owner review

- Freeze feature scope.
- Apply all migrations to a clean release-candidate database.
- Run seed/verification in demo environment.
- Build Flutter Android release artifacts for the Customer app and the shared Vendor & Delivery Agent app.
- Build Admin production bundle.
- Build Go backend.
- Verify environment variables and secrets.
- Verify health/readiness and logs.
- Run smoke tests against the release candidate.
- Provide known limitations and deferred decisions.
- Obtain owner review before any production release.

**Phase 9 completion criteria:**

- All non-deferred PRD acceptance criteria pass.
- No unresolved critical/high severity security or data-integrity defect.
- Concurrency and financial invariants pass.
- Demo dataset is reproducible and safe.
- Landing page, both Flutter apps, Admin dashboard, and Go backend build successfully.
- Deployment and rollback/recovery instructions are verified.
- Owner approves the release candidate.

---

## 15. Cross-cutting implementation requirements

These tasks run across multiple phases and must not be postponed until the end.

### 15.1 Requirements traceability

Maintain a living matrix containing:

- PRD requirement/AC ID.
- User role.
- Domain module.
- Database tables/constraints.
- API endpoints.
- Flutter/React screens.
- Tests.
- Phase/task ID.
- Current status.
- Open questions or owner decisions.

Every new requirement must be assigned an ID and mapped before implementation.

### 15.2 API and domain consistency

- All clients call the Go API for authoritative business operations.
- Do not implement business rules only in Flutter or React.
- Validate all client input on the backend.
- Enforce ownership and role permissions on every protected operation.
- Use stable error codes and actionable but non-sensitive messages.
- Use idempotency for payment, order, delivery assignment, cash, Udhaar, and other retriable state-changing operations.
- Keep domain state transitions centralised.
- Do not expose internal database implementation details in public API responses.

### 15.3 Database and financial consistency

- Use migrations for every schema change.
- Use transactions for related state changes.
- Use constraints to protect invariants where possible.
- Use exact numeric representation for money.
- Snapshot rates, fees, commissions, and calculated values when required.
- Keep append-only financial ledger/audit semantics where specified.
- Never silently overwrite historical financial facts.
- Provide reconciliation queries/tests for payments, cash, Udhaar, commission, earnings, and payouts.

### 15.4 Background work and timeouts

Persist all business deadlines and states in the database.

The following must survive backend restart:

- 10-minute vendor response deadline.
- 10-minute UPI payment deadline.
- 10-minute delivery acceptance deadline.
- Other PRD-defined time-based state changes.

Workers must:

- Claim/process due records safely.
- Use transactions or conditional updates.
- Be safe to run more than once.
- Record execution outcome.
- Retry transient failures with bounded backoff.
- Avoid duplicate financial or state-transition effects.
- Expose operational health/last-run status.

### 15.5 Localization and accessibility

- No user-facing text should be embedded as an untracked literal in completed screens.
- Translation keys must remain stable.
- Missing translations must be detected in CI or a validation script.
- UI language must be independent of authentication state.
- Tap-to-Read must not be confused with the AI Voice Assistant.
- TalkBack remains an Android platform accessibility feature and must not be disabled or replaced.

### 15.6 Observability and diagnostics

- Use structured logs with request IDs.
- Redact credentials, personal data, payment data, and precise GPS coordinates.
- Track API errors, timeout jobs, payment webhook processing, delivery assignment outcomes, and external integration failures.
- Do not log full voice transcripts by default.
- Provide health/readiness checks.
- Define alerts/operational thresholds in deployment documentation; do not invent a monitoring vendor without approval.

---

## 16. Critical path and dependency graph

The following sequence represents the minimum dependency path. Some UI design, documentation, and test preparation can proceed in parallel, but dependent business functionality cannot be considered complete out of order.

```text
Repository audit + preservation
          |
          v
Environment / CI / project foundation
          |
          v
Database + Go API foundation
          |
          v
Authentication + RBAC + app shells
          |
          +------------------------------+
          |                              |
          v                              v
Vendor onboarding/catalogue        Admin login/shell
          |
          v
Inventory + customer discovery
          |
          v
Single-vendor cart + checkout
          |
          v
Order state machine + pricing
          |
          v
Vendor timeout + payment verification
          |
          v
Vendor fulfilment + Ready state
          |
          v
Delivery request + atomic assignment
          |
          v
Delivery lifecycle + GPS + cash
          |
          v
Earnings + finance + reconciliation
          |
          +------------------------------+
          |                              |
          v                              v
Voice assistant tools               Admin operations
          |                              |
          +---------------+--------------+
                          |
                          v
                 Demo data + E2E
                          |
                          v
              Security / load / release
```

Localization and Tap-to-Read begin in Phase 1 and are applied to every subsequent screen. They must not be deferred to a final cosmetic pass.

---

## 17. Risk register and mitigation

| Risk | Impact | Mitigation / gate |
|---|---|---|
| Existing landing page overwritten | High | Mandatory repository audit; preserve `development/landing/`; baseline screenshots/build; review changes |
| Supplied assets ignored or replaced | High | Inventory `product_images/`; asset mapping; preserve official logo; use Storage |
| Scope creep | High | Enforce exclusions; require owner approval for new features |
| Role leakage | Critical | Backend RBAC and ownership checks; negative authorization tests |
| Overselling stock | Critical | Atomic reservation; database constraints; concurrency tests |
| Duplicate payment processing | Critical | Server verification, idempotent webhooks, unique provider references |
| Vendor timeout race | High | Persist deadline; atomic conditional transition; race tests |
| Delivery double assignment | Critical | Atomic first-agent-wins transaction; high-concurrency test |
| Incorrect financial balances | Critical | Ledger-based accounting, snapshots, reconciliation tests |
| False route distance | High | OSRM validation; retry then error/manual path; never fabricate |
| GPS privacy violation | High | Active-delivery-only collection; 30-second interval; latest location only |
| Voice assistant unsafe action | Critical | Tool allowlist, authenticated identity, backend authorization, confirmations, benchmark gate |
| Groq free-tier exhaustion | Medium/High | Eligible-model benchmark and Groq-only fallback |
| Language gaps | Medium/High | Translation catalogue and missing-key checks |
| TTS speaks sensitive content | High | Explicit safe-label policy and sensitive-value exclusions |
| Demo records inconsistent | High | Idempotent database seeds and reconciliation verification |
| External provider outage | Medium/High | Timeouts, bounded retries, graceful degradation, no fabricated results |
| Environment/secret leakage | Critical | Separate environments, secret validation, CI secret scan, no client-side secrets |

---

## 18. Owner decisions and deferred items

The following must remain explicit; do not silently resolve them:

1. **Vendor role palette in the shared Vendor & Delivery Agent app:** exact palette is to be provided by the owner. Do not invent a final palette.
2. **Admin palette:** use the existing landing page palette as the reference; inspect the actual source before implementation.
3. **Admin hosting:** not selected. Keep deployment configuration portable until decided.
4. **Razorpay vendor routing/settlement:** deferred. Do not implement marketplace split payouts or automated vendor settlement.
5. **OSRM failure:** retry, then error/manual delivery path; never fabricate distance.
6. **Delivery request expiry escalation UI:** exact details are deferred. Implement the confirmed 10-minute acceptance window and ask before inventing escalation behaviour.
7. **OpenWeather plan and quotas:** verify the actual account plan and limits before production use.
8. **Groq model eligibility:** verify actual account access and rate limits before locking primary/fallback models.
9. **Transactional email service:** provider selection is deferred. Do not introduce general email notifications as an assumed feature.
10. **Any additional details absent from the PRD:** mark TBD and raise an owner question.

Maintain a `DECISIONS.md` file with decision ID, question, options, impact, owner decision, date, and affected tasks.

---

## 19. Explicit exclusions and scope guard

Do not implement these unless the owner formally changes the PRD:

- AI forecasting or AI recommendations.
- Dynamic pricing.
- Split tender.
- GST functionality.
- Loyalty programmes or coupons.
- Offline-first business operations.
- Customer-facing live map tracking or ETA.
- Automated Agent bank payouts.
- Automated Vendor marketplace settlement or split payouts.
- A separate Vendor app, a separate Delivery Agent app, or a third Android app.
- Vendor-created product categories.
- Multiple product images per product where excluded.
- Per-variant stock where excluded.
- PDF/Excel report exports.
- Push notifications, SMS, or general email notifications.
- Google Maps.
- Any additional hosted LLM provider besides Groq.

If a library or scaffold introduces one of these capabilities by default, disable it or remove it from the product workflow.

---

## 20. Definition of Done

A task is complete only when all applicable conditions below are satisfied.

### 20.1 Backend task

- Domain rule implemented in Go.
- Input validated on the server.
- Authentication, role, and ownership enforced.
- Database migration included if schema changes.
- Transaction and idempotency behaviour defined where relevant.
- Error responses documented.
- Unit and integration tests pass.
- Logs redact sensitive values.
- API specification updated.
- No unapproved scope added.

### 20.2 Flutter task

- Integrated into the correct Android app and role experience (Customer app, or shared Vendor & Delivery Agent app).
- Uses the Go API for authoritative data and actions.
- Handles loading, empty, success, validation, offline/network, and server-error states.
- Localised in English, Kannada, and Hindi.
- Tap-to-Read supported where applicable and safe.
- Normal touch interaction remains intact.
- Permissions are requested only when needed.
- No secret or authoritative business rule is embedded in the client.
- Widget/integration tests pass.

### 20.3 React/Admin task

- Integrated with the preserved landing page project.
- Protected routes and backend authorization are both enforced.
- Data comes from the Go API/database.
- No hardcoded operational data or chart values.
- Loading, empty, error, and permission states are implemented.
- Localised in English, Kannada, and Hindi.
- Responsive and keyboard-accessible.
- Build, lint, type checks, and tests pass.

### 20.4 Database task

- Migration is versioned and repeatable.
- Constraints and indexes are justified.
- Foreign keys and deletion behaviour are explicit.
- Transactional invariants are covered by tests.
- Sensitive data access is restricted.
- Seed/demo behaviour is safe and idempotent.
- Reconciliation checks exist for financial records where applicable.

### 20.5 Integration task

- Provider configuration is environment-specific.
- Timeouts and bounded retries are implemented.
- Provider errors are handled without corrupting internal state.
- Secrets remain server-side.
- Provider responses are validated.
- No success is fabricated.
- Tests include success, failure, timeout, duplicate, and malformed responses.

### 20.6 Release task

- Clean build succeeds.
- Migrations apply to a clean database.
- Automated tests pass.
- Acceptance matrix is updated.
- Security and concurrency gates pass.
- Demo walkthrough succeeds.
- Known limitations are documented.
- Owner approves release.

---

## 21. OpenCode execution instructions

OpenCode must follow this section as an execution contract.

### 21.1 Before writing code

1. Read the PRD and all relevant specifications.
2. Inspect the repository; do not assume a blank project.
3. Inspect `development/landing/` and preserve the existing landing page.
4. Inspect `product_images/` and create the asset manifest.
5. Run and record the current builds/tests.
6. Produce a task plan for the current phase.
7. Identify unresolved decisions and blockers.
8. Confirm the current phase's dependencies are satisfied.

### 21.2 During implementation

- Work on one phase or a clearly bounded vertical slice at a time.
- Follow task IDs in this plan.
- Do not skip database, API, authorization, localization, or test work to make a screen appear complete.
- Do not replace real API calls with frontend mock arrays.
- Do not invent provider results.
- Do not change the PRD's business rules.
- Do not introduce excluded features.
- Do not delete or rewrite existing working code without evidence and a migration plan.
- Keep changes small enough to review.
- Run focused tests after each meaningful change.
- Update documentation when the implementation contract changes.
- If a task is blocked by an owner decision, stop that part and continue only with independent work.

### 21.3 Before declaring a phase complete

OpenCode must provide:

- Task IDs completed.
- Files/modules changed.
- Migrations added.
- APIs added/changed.
- Screens completed.
- Tests executed with exact command and result.
- Build results.
- Acceptance criteria covered.
- Known bugs and limitations.
- Decisions required from the owner.
- Confirmation that existing landing page functionality and supplied assets were preserved.

Never report a test as passing if it was not run.

### 21.4 Change-control rule

If implementation reveals that a requirement is technically impossible, unsafe, or inconsistent:

1. Stop the affected implementation.
2. Explain the conflict with evidence.
3. State the impact on schema, API, UI, schedule, and tests.
4. Offer the smallest viable alternatives.
5. Wait for owner decision where product behaviour changes.
6. Update the decision log and affected specifications after approval.

---

## 22. Phase reporting template

Use this exact structure at the end of each phase:

```markdown
# VendorSaathi — Phase <N> Report

## Status
- Phase:
- Status: Not started / In progress / Blocked / Complete
- Date:

## Completed task IDs
- [ ] PLAN-...

## Changed areas
- Backend:
- Database/migrations:
- Flutter (Customer app; shared Vendor & Delivery Agent app):
- Admin:
- Integrations:
- Documentation:

## Verification
| Command or test | Result | Evidence / notes |
|---|---|---|

## Acceptance criteria
| AC ID | Status | Evidence |
|---|---|---|

## Defects and risks
- Critical:
- High:
- Medium:
- Low:

## Decisions required
- Question:
- Impact:
- Recommended options:

## Preservation check
- Existing landing page preserved:
- Supplied logo preserved:
- `product_images/` assets mapped:
- Existing tests/builds not regressed:

## Phase exit decision
- Complete / Continue / Blocked
- Reason:
```

---

## 23. Final project completion checklist

### Product and workflows
- [ ] Customer registration, account linking, and login.
- [ ] Vendor application and Admin approval.
- [ ] Delivery Agent application and Admin approval.
- [ ] Role-specific access in the Customer app and in the shared Vendor & Delivery Agent app.
- [ ] Vendor catalogue, variants, and inventory.
- [ ] Customer discovery and serviceability.
- [ ] Single-vendor cart.
- [ ] Delivery/Pickup selection and correct fees.
- [ ] Vendor response timeout.
- [ ] UPI payment after vendor acceptance.
- [ ] Server-side Razorpay verification and payment timeout.
- [ ] Cash workflow and Agent-to-Vendor handover.
- [ ] Udhaar eligibility, limit, ledger, repayment, and balance display.
- [ ] Vendor fulfilment and Ready state.
- [ ] Delivery request creation after Ready.
- [ ] 10-minute Agent acceptance window.
- [ ] Atomic first-agent-wins assignment.
- [ ] Agent active-delivery cap.
- [ ] Delivery completion/failure workflow.
- [ ] GPS every 30 seconds during active delivery; latest location only.
- [ ] Agent earnings and payout records.
- [ ] Admin platform controls and financial reconciliation.
- [ ] Historical reports and reviews as specified.
- [ ] Weather integration as specified.
- [ ] Groq-only voice assistant with safe fallback and benchmark.
- [ ] English, Kannada, and Hindi across all app surfaces.
- [ ] Optional Tap-to-Read, off by default.
- [ ] No out-of-scope features introduced.

### Engineering and quality
- [ ] Existing landing page preserved and connected to Admin Login.
- [ ] Supplied assets inventoried and used through Supabase Storage.
- [ ] Migrations reproducible.
- [ ] API contracts documented.
- [ ] RBAC and ownership tests pass.
- [ ] Financial and stock invariants pass.
- [ ] Concurrency tests pass.
- [ ] Security checks pass.
- [ ] Accessibility/localization checks pass for both Flutter apps and the Admin web app.
- [ ] Demo seed is idempotent and production-guarded.
- [ ] End-to-end judge walkthroughs pass.
- [ ] AC-01 through AC-37 traceability completed.
- [ ] Deployment and recovery instructions verified.
- [ ] Owner approves release candidate.

---

## 24. Recommended document set

This plan is intended to be used together with the following project documents:

1. `PRD.md` — product requirements and acceptance criteria.
2. `ARCHITECTURE.md` — system boundaries, modules, and runtime architecture.
3. `DATABASE.md` — schema, relationships, constraints, indexes, and migrations.
4. `API_SPECIFICATION.md` — endpoints, payloads, validation, errors, and authorization.
5. `SECURITY.md` — identity, RBAC, privacy, secrets, uploads, and payment security.
6. `UI_UX_GUIDELINES.md` — design system, interaction, responsive behaviour, localization, and accessibility.
7. `INTEGRATIONS.md` — provider contracts and failure handling.
8. `VOICE_ASSISTANT.md` — voice subsystem implementation and benchmark requirements.
9. `TESTING.md` — test strategy and coverage requirements.
10. `DEPLOYMENT.md` — environments, CI/CD, hosting, and release.
11. `DEMO_DATA.md` — database-backed demo personas, records, seeds, and walkthroughs.
12. `DOCKER.md` — local container and dependency workflow.
13. `IMAGE.md` — image inventory, mapping, optimization, and Supabase Storage workflow.
14. `AGENTS.md` — repository-specific OpenCode instructions.

Each document must remain consistent with the PRD and this plan. If a document has not yet been generated, do not assume its details are already implemented.
