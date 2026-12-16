# VendorSaathi OpenCode Agent Instructions

**File:** `AGENTS.md`  
**Project:** VendorSaathi  
**Product baseline:** PRD v2.1, 29 November 2026  
**Audience:** OpenCode and any coding agent operating in this repository  
**Purpose:** Establish mandatory project context, source-of-truth rules, implementation workflow, safety constraints, coding standards, validation requirements, and completion reporting.

---

## 1. Mission

You are working on VendorSaathi, a multi-role local commerce and delivery platform. Your responsibility is to implement the approved product accurately, preserve existing project work, and deliver tested, maintainable code.

You must not treat this repository as a blank-slate project. Before creating, replacing, or restructuring anything, inspect what already exists.

Your priorities, in order:

1. Preserve existing working functionality and owner-supplied assets.
2. Follow the latest approved PRD and supporting specifications.
3. Implement end-to-end functionality rather than visual placeholders.
4. Enforce security and business rules on the Go backend.
5. Keep PostgreSQL as the source of truth for business data.
6. Maintain consistency across Flutter, React, Go, PostgreSQL, and integrations.
7. Validate every meaningful change with appropriate tests and builds.
8. Report truthfully what is complete, tested, blocked, or still unresolved.

Do not claim a feature is implemented merely because a screen, endpoint stub, schema, or mock response exists.

---

## 2. Mandatory source-of-truth hierarchy

Read and follow the project documents before implementation.

### 2.1 Precedence

Use this order when documents or implementation details conflict:

1. Explicit, current owner decisions recorded in the project conversation or a newer approved decision record.
2. `PRD.md` — authoritative product requirements, scope, user roles, business rules, acceptance criteria.
3. `ARCHITECTURE.md` — system boundaries, module responsibilities, technology choices, communication patterns.
4. `DATABASE.md` — PostgreSQL entities, relationships, constraints, indexes, migrations, transaction requirements.
5. `API_SPECIFICATION.md` — API contracts, authentication, validation, response/error conventions.
6. `SECURITY.md` — authentication, authorization, privacy, secret handling, data protection.
7. `UI_UX_GUIDELINES.md` — visual system, screen behaviour, navigation, responsive design, accessibility.
8. `INTEGRATIONS.md` — external provider contracts, configuration, failure behaviour.
9. `VOICE_ASSISTANT.md` — detailed voice assistant subsystem requirements.
10. `TESTING.md` — testing strategy, quality gates, test scenarios.
11. `DEPLOYMENT.md` — environments, release, operations, monitoring, rollback.
12. `DOCKER.md` — containerization and local infrastructure.
13. `DEMO_DATA.md` or the expanded `DEMO_DATA_v2.1.md` — demo dataset, seeding, validation, reset safety.
14. `IMAGE.md` — image asset handling and image-related project instructions, if present.
15. This `AGENTS.md` — agent workflow and execution instructions.

If the repository contains a more recent, explicitly approved version of one of these files, use that version and report the difference.

### 2.2 PRD version note

The supplied PRD has a version-label inconsistency: its cover identifies v2.1 while document-control/footer material includes v2.0. The document body states that v2.1 supersedes v1.0 and v2.0. Treat the approved v2.1 content as the product baseline and do not silently revert to older requirements.

### 2.3 Missing documents

If a referenced document is absent:

- Search the repository before assuming it does not exist.
- Do not invent its contents.
- Continue only with requirements supported by available documents.
- Record the missing document and any resulting ambiguity in the completion report.
- Ask the owner only when the missing decision blocks a safe or correct implementation.

### 2.4 Conflict handling

When two sources conflict:

1. Identify the exact conflicting statements.
2. Apply the precedence hierarchy.
3. Preserve explicit owner decisions.
4. Do not silently rewrite product scope.
5. If the conflict changes a user-visible workflow, security boundary, payment rule, schema, or data migration, stop and request clarification unless the hierarchy clearly resolves it.
6. Record the resolution in the relevant documentation.

---

## 3. Product overview

VendorSaathi supports local commerce and order fulfilment through four roles:

1. Customer.
2. Vendor.
3. Delivery Agent.
4. Super Admin.

### 3.1 Technology baseline

| Layer | Technology |
|---|---|
| Customer mobile experience | Flutter / Dart in the independent Customer Android app |
| Vendor mobile experience | Flutter / Dart in the shared Vendor & Delivery Agent Android app, vendor role experience |
| Delivery Agent mobile experience | Flutter / Dart in the same shared Vendor & Delivery Agent Android app, agent role experience |
| Admin Dashboard | React + Vite |
| Backend | Go |
| Primary database | PostgreSQL on Supabase |
| Object/file storage | Supabase Storage |
| Backend hosting | Render |
| Payment | Razorpay |
| Routing/distance | OpenStreetMap + OSRM |
| Weather | OpenWeather |
| Sign-in integration | Google OAuth |
| Hosted AI | Groq only |

Build exactly two independent Flutter Android projects: the Customer app, and one shared Vendor & Delivery Agent app with separate role-based interfaces, navigation, dashboards and permissions chosen from the authenticated role and enforced by the Go backend. Do not create a third Android app, a separate Vendor app or a separate Delivery Agent app. Do not replace Go with another backend framework. Do not introduce a second hosted AI provider.

### 3.2 Architecture approach

Follow the approved architecture. Unless a newer owner decision says otherwise, use a modular Go backend rather than splitting every domain into a microservice.

Keep responsibilities clear across:
- Identity and access.
- Customer profiles and addresses.
- Vendor onboarding and operations.
- Catalogue and inventory.
- Cart and checkout.
- Orders and state transitions.
- Payments and webhooks.
- Delivery requests and assignments.
- Udhaar and ledger.
- Commission and agent earnings.
- Admin operations and reports.
- Integrations.
- Voice assistant.
- Audit and observability.

Do not create a new service or infrastructure dependency without a documented need and approval.

---

## 4. Non-negotiable product constraints

These constraints must be enforced in backend logic and tested. UI restrictions alone are insufficient.

### 4.1 Roles and access

- Enforce Customer, Vendor, Delivery Agent, and Super Admin authorization server-side.
- Never trust a role, user ID, vendor ID, agent ID, or ownership claim supplied by the client without checking it against the authenticated principal and database.
- Prevent cross-customer, cross-vendor, and cross-agent data access.
- Admin routes and APIs must require Super Admin authorization.
- A frontend route guard is not a security boundary.

### 4.2 Commerce and order lifecycle

- A cart can contain items from only one vendor.
- Vendor response timeout is 10 minutes.
- Stock reservation occurs at the PRD-defined point in the order lifecycle, including vendor acceptance.
- Rejection, cancellation, timeout, and failed fulfilment must apply the specified stock release/restoration behaviour.
- Do not invent order states or transitions.
- Use the state machine defined in the PRD and supporting API/database documents.
- Do not allow stale timers to transition an order that has already advanced.
- All state-changing operations must be transactional and idempotent where required.

### 4.3 Payments

- UPI payment begins only after vendor acceptance, according to the PRD.
- UPI payment timeout is 10 minutes.
- Verify payment server-side with Razorpay.
- Verify webhook signatures.
- Make webhook processing idempotent.
- Never mark an order paid based only on a client callback, redirect, screenshot, or frontend state.
- Use Razorpay Test Mode in development, demo, and staging.
- Do not enable live payments without explicit owner approval.
- Do not implement split tender or automated vendor marketplace settlement unless the owner changes scope.

### 4.4 Delivery

- Delivery request creation occurs only at the PRD-defined order state (Ready).
- Delivery request acceptance window is 10 minutes.
- First valid agent acceptance must win atomically.
- Enforce the active-delivery cap.
- GPS updates during active delivery follow the PRD cadence (every 30 seconds).
- Retain only the latest agent location as specified; do not create an unapproved location-history system.
- Customer-facing live map and ETA are excluded.
- Use actual OSRM road distance for distance-based fee and earning calculations.
- If OSRM fails, follow the documented retry/error/manual path. Never fabricate a distance.

### 4.5 Vendor behaviour

- Vendors marked Offline remain discoverable where the PRD says so but cannot accept new orders.
- Delivery and Pickup toggles are independent.
- Pickup fee is zero.
- Do not create vendor-created categories if excluded by the PRD.

### 4.6 Udhaar and finance

- Maintain an auditable Udhaar ledger.
- Enforce credit limits and valid credit eligibility.
- Do not update balances directly without corresponding ledger postings.
- Customer/vendor-facing Udhaar views must follow the PRD's visibility rules; do not expose internal ledger detail where only the balance is allowed.
- Commission calculations must use the correct configuration snapshot.
- Agent earnings must follow the minimum-pay/per-kilometre rule.
- Cash handover requires the required agent-to-vendor confirmation.
- Do not implement automatic agent bank payouts or automated vendor split settlement.

### 4.7 Localization and accessibility

- Complete UI localization is required for English, Kannada, and Hindi.
- English is the default.
- First launch presents language selection with English preselected.
- Users can change language without logging out.
- Persist the selected language.
- Tap-to-Read is optional and off by default.
- Tap-to-Read speaks supported labels/content in the selected UI language.
- Provide the controls defined by the UI/UX specification, including stop and speech-rate controls where supported.
- Do not speak sensitive information automatically.
- Tap-to-Read must not interfere with normal actions or Android TalkBack.
- Tap-to-Read is distinct from the AI Voice Assistant, even if both use the platform TTS engine.

### 4.8 Voice assistant

- Groq is the only approved hosted LLM provider.
- Candidate models must be benchmarked and verified for account eligibility before allowlisting.
- Fallback may switch only among approved, eligible Groq models.
- Do not silently use another provider or incur an unapproved paid inference path.
- No always-on/background listening.
- Use push-to-talk and a typed alternative as specified.
- Raw audio is not uploaded/retained by default; recognized text is sent to the backend.
- Sensitive actions require explicit confirmation.
- Enforce per-user authorization for every assistant tool/action.
- Prevent duplicate state-changing execution.
- Meet the benchmark thresholds in `VOICE_ASSISTANT.md` and `TESTING.md`.

---

## 5. Explicitly excluded scope

Do not implement these unless the owner explicitly changes the PRD:

- AI forecasting or recommendations.
- Dynamic pricing.
- Split tender.
- GST/tax features.
- Loyalty points or coupons.
- Offline-first business operations.
- Customer-facing live map or ETA.
- Automated agent bank payouts.
- Automated vendor marketplace settlement or split payout.
- Separate Vendor app.
- Separate Delivery Agent app.
- Vendor-created categories.
- Multiple product images if the PRD limits each product to one.
- Per-variant stock if the approved schema does not support it.
- PDF/Excel report export.
- Push/SMS/general email notification features beyond approved requirements.
- Google Maps.
- Any other feature explicitly excluded in the current PRD.

Do not add excluded functionality because it is easy, visually impressive, or suggested by a library template.

---

## 6. Existing project preservation

### 6.1 Inspect before editing

Before changing any area, inspect:

- Repository tree.
- Git status and current branch.
- Existing implementation.
- Existing package manifests and lockfiles.
- Existing migrations and schema.
- Existing routes and screens.
- Existing tests.
- Existing Docker and CI configuration.
- Existing environment examples.
- Existing project documentation.

Never overwrite a file or directory before understanding its purpose.

### 6.2 Landing page in `development/landing/`

The project owner has already developed a landing page and will place it in `development/landing/`.

This is an existing project asset, not a request to create a new landing page.

You must:

1. Inspect the entire existing landing-page implementation.
2. Identify framework, routes, components, design tokens, fonts, assets, animations, responsiveness, and build configuration.
3. Preserve its visual identity and working functionality.
4. Keep it as the public entry point.
5. Provide/retain an Admin Login entry point.
6. After successful Super Admin authentication, route to the protected Admin Dashboard.
7. Keep public landing-page routes separate from protected Admin routes.
8. Integrate carefully rather than replacing it.
9. Run regression checks after any shared routing or styling changes.
10. Never overwrite `development/landing/` with a generated template.

The landing page and Admin Dashboard are distinct product surfaces: the preserved landing build is served at `/` by the React + Vite Admin deployment, while protected Admin routes remain under `/admin`.

### 6.3 Supplied images in `product_images/`

The project owner will place product images, banners, and other supplied assets in root `product_images/`.

You must:

- Inventory all files.
- Inspect images before assigning them to products or screens.
- Preserve the official logo; do not redesign it.
- Map each asset to its intended product/category/banner/screen.
- Avoid duplicate or unrelated image assignments.
- Optimize responsibly without unacceptable quality loss.
- Upload deployed assets to Supabase Storage.
- Persist object keys or approved references in PostgreSQL.
- Never use a local filesystem path as a production image URL.
- Keep private verification documents in private storage.
- Use the approved no-image UI state where an asset is missing.

Follow `IMAGE.md` if present.

### 6.4 Existing implementation

- Extend existing modules when they are correct.
- Refactor only when required for correctness, security, maintainability, or explicit design requirements.
- Do not remove working features to simplify implementation.
- Do not replace a working implementation with a mock or placeholder.
- Do not duplicate API clients, auth systems, migration runners, or state managers.
- Preserve Git history and avoid destructive Git commands.

---

## 7. Mandatory first actions for a new task

Before implementing a task:

1. Read this `AGENTS.md`.
2. Read the relevant requirements from the PRD and supporting documents.
3. Inspect the current Git branch and working tree.
4. Inspect the relevant source files and tests.
5. Identify dependencies and affected modules.
6. Identify database/schema/API/UI/integration impacts.
7. Write a concise implementation plan for the task.
8. Identify ambiguities and risks.
9. Ask the owner only for decisions that cannot safely be inferred from approved specifications.
10. Implement in small, verifiable steps.

Do not begin by generating a new project structure or replacing existing code.

---

## 8. Implementation workflow

### 8.1 Understand

For each feature, determine:

- User role(s).
- Entry point and user flow.
- Preconditions.
- Business rules.
- Data ownership.
- State transitions.
- API contract.
- Database entities and constraints.
- Failure cases.
- Security requirements.
- Localization requirements.
- Accessibility requirements.
- Audit requirements.
- Tests and acceptance criteria.

### 8.2 Plan

Break the work into ordered tasks with dependencies.

A task is not ready for implementation if a critical product rule is ambiguous. Mark the decision as TBD and ask the owner when necessary.

### 8.3 Implement vertical slices

Prefer a complete vertical slice:

1. Database migration/schema.
2. Go domain/business logic.
3. Repository/data access.
4. API handler and validation.
5. Authorization.
6. Flutter or React integration.
7. Loading, empty, success, and error states.
8. Tests.
9. Documentation.

Do not build all UI screens with mock data and defer the backend indefinitely.

### 8.4 Validate

After each meaningful slice:

- Format code.
- Run targeted unit tests.
- Run relevant integration tests.
- Run static analysis/lint/type checks.
- Build the affected application.
- Test the role and failure cases.
- Review the diff.
- Confirm no secrets or unrelated files were introduced.

### 8.5 Integrate

Before marking a feature complete:

- Confirm the actual app uses the new endpoint/module.
- Confirm backend authorization is enforced.
- Confirm data persists in PostgreSQL.
- Confirm external integrations use the server-side adapter.
- Confirm loading/error/empty states work.
- Confirm localization and accessibility.
- Confirm regression tests pass.

---

## 9. Backend engineering rules (Go)

### 9.1 Structure and boundaries

Follow `ARCHITECTURE.md` and the existing repository structure.

Keep clear separation between:
- HTTP transport/handlers.
- Request/response DTOs.
- Authentication and authorization.
- Domain/business services.
- Repository/data access.
- Database models.
- Integration clients/adapters.
- Background jobs.
- Configuration.
- Observability.
- Tests.

Do not put business rules directly in HTTP handlers or database query functions.

### 9.2 Error handling

- Return typed or structured errors internally.
- Map domain errors to consistent HTTP status/error response formats.
- Do not leak SQL errors, stack traces, provider secrets, or internal implementation details.
- Include a correlation/request ID.
- Log sanitized diagnostic context.
- Do not swallow errors or return success after a failed database/provider operation.

### 9.3 Context and timeouts

- Pass `context.Context` through request and repository boundaries.
- Do not use `context.Background()` inside request paths where request cancellation/deadlines should propagate.
- Use bounded timeouts for database and external provider calls.
- Cancel work when the request is cancelled unless the operation has been deliberately handed to a durable job.

### 9.4 Concurrency and transactions

- Use database transactions for multi-record business operations.
- Use row locks, unique constraints, conditional updates, or other concurrency-safe mechanisms where required.
- Never rely on a frontend check to prevent duplicate acceptance or overselling.
- Ensure first-agent-wins assignment is atomic.
- Ensure duplicate payment webhooks do not duplicate side effects.
- Ensure order and inventory transitions are consistent under concurrent requests.

### 9.5 Idempotency

State-changing endpoints and provider callbacks must use idempotency where required.

- Define the idempotency key scope.
- Persist the result or processing state.
- Reject conflicting reuse safely.
- Ensure retries do not duplicate financial or inventory effects.
- Test repeated requests and concurrent duplicate requests.

### 9.6 Database access

- Use parameterized SQL or the approved query/data access tool.
- Avoid string-concatenated SQL from user input.
- Select only required columns.
- Add indexes based on actual query patterns.
- Avoid N+1 queries.
- Use pagination for potentially large result sets.
- Respect ownership filters in every query.
- Do not bypass repository/domain rules with ad hoc SQL in handlers.

### 9.7 Background processing

- Persist business deadlines in PostgreSQL.
- Do not use only in-memory timers for vendor/payment/delivery deadlines.
- Ensure jobs survive process restart and deployment.
- Ensure multiple workers cannot execute the same transition twice.
- Re-check current state before applying a scheduled transition.
- Monitor overdue work and retries.

---

## 10. Database and migration rules

Follow `DATABASE.md`.

- PostgreSQL is the primary source of truth.
- Use the existing migration runner if present and correct.
- Do not create a competing migration framework.
- Migrations must be versioned and ordered.
- Do not edit an already-applied migration in a shared environment; add a new migration.
- Test clean installation and upgrade from the previous schema.
- Add appropriate foreign keys, unique constraints, check constraints, and indexes.
- Store timestamps consistently in UTC.
- Use appropriate numeric precision for money.
- Avoid floating-point types for currency.
- Use transactions for related writes.
- Design for referential integrity and deletion rules.
- Do not store secrets in the database unless the security specification explicitly requires encrypted storage.
- Do not run production migrations automatically from every API replica.
- Use forward-compatible/expand-and-contract changes when API versions may overlap.

Before any destructive migration:
1. Explain the impact.
2. Identify affected records.
3. Define backup/recovery.
4. Obtain approval where required.
5. Test against a copy of representative data.

---

## 11. API rules

Follow `API_SPECIFICATION.md`.

- Use the documented API version and route conventions.
- Validate every request server-side.
- Authenticate protected endpoints.
- Authorize every object access.
- Return consistent response and error formats.
- Use correct HTTP methods and status codes.
- Apply pagination and filtering conventions.
- Avoid leaking internal IDs or data beyond role permissions.
- Document new endpoints and update generated API/client types if used.
- Keep backward compatibility for installed mobile versions where required.
- Never make the frontend the authority for payment, price, stock, role, commission, delivery fee, or credit calculations.

Do not create undocumented endpoint variants for convenience.

---

## 12. Security and privacy rules

Follow `SECURITY.md`.

### 12.1 Secrets

Never commit or embed:
- Database connection strings/passwords.
- Supabase service-role key.
- Razorpay secret/webhook secret.
- Groq API key.
- Google OAuth client secret.
- JWT/session signing secrets.
- Android signing keystore/password.
- Private certificates or API tokens.

Use environment configuration or the approved secret store. Keep `.env` and private files out of Git and Docker images.

### 12.2 Authorization

For every protected endpoint:
- Authenticate the caller.
- Resolve the caller's role from trusted server-side data.
- Verify resource ownership or permitted administrative access.
- Apply vendor/customer/agent scope.
- Reject cross-tenant access.
- Audit sensitive administrative/financial actions.

### 12.3 Sensitive data

- Minimize collected data.
- Do not expose private agent licence documents.
- Do not log passwords, tokens, payment secrets, raw audio, or sensitive assistant content.
- Avoid retaining location history beyond the approved latest-location requirement.
- Protect private storage objects with server-side authorization or short-lived signed URLs.
- Do not automatically speak sensitive content through Tap-to-Read.

### 12.4 Upload validation

- Validate size, type, ownership, and file content.
- Generate safe object keys.
- Do not trust client filenames or paths.
- Store files in Supabase Storage.
- Persist object keys in PostgreSQL.
- Keep private documents in private buckets.
- Prevent one user from retrieving another user's private file.

---

## 13. Flutter implementation rules

Follow `UI_UX_GUIDELINES.md`, `ARCHITECTURE.md`, and `TESTING.md`.

- Use the project's established state-management approach; Riverpod is the approved voice subsystem baseline.
- Reuse existing navigation, networking, auth, theme, localization, and component infrastructure.
- Do not create separate Vendor and Delivery Agent apps.
- Resolve role-specific experience from authenticated backend identity.
- Keep API calls out of widget build methods.
- Handle loading, empty, error, offline/network failure, and retry states.
- Validate forms on client for UX and on server for correctness.
- Avoid blocking the UI thread.
- Respect lifecycle and cancellation.
- Support English, Kannada, and Hindi completely.
- Persist language preference and allow change without logout.
- Implement Tap-to-Read as a separate optional feature.
- Maintain Android TalkBack compatibility.
- Do not request microphone permission until the user initiates a voice interaction that needs it.
- Do not implement always-on listening.
- Do not include privileged backend secrets in the app.

### 13.1 Flutter validation

Run the repository's relevant commands separately in both Flutter project directories (Customer App and shared Vendor & Delivery Agent App), typically:

```bash
(cd <customer-app-dir> && dart format --set-exit-if-changed . && flutter analyze && flutter test)
(cd <vendor-agent-app-dir> && dart format --set-exit-if-changed . && flutter analyze && flutter test)
```

Build the relevant Android variant for each affected app when changes affect platform integration, permissions, signing, localization, or release configuration.

---

## 14. React Admin and landing-page rules

Follow `UI_UX_GUIDELINES.md` and the existing codebase.

- Preserve the existing landing page under `development/landing/`.
- Inspect before integrating.
- Preserve existing animations, visual design, responsive behaviour, content, and assets.
- Use the existing package manager and lockfile.
- Reuse existing routing and component systems where appropriate.
- Keep Admin Login and protected Admin Dashboard routes distinct from the public landing page.
- Enforce Super Admin authorization in the Go API.
- Do not hardcode dashboard metrics, products, orders, vendors, agents, or chart values.
- Fetch business data through documented API endpoints.
- Implement loading, empty, error, and retry states.
- Ensure forms have client-side usability validation and server-side validation.
- Use accessible labels, keyboard navigation, and appropriate contrast.
- Support the required language scope for Admin if specified by the PRD.
- Do not expose secrets through `VITE_*` variables.
- Do not assume the frontend is hosted on Vercel; hosting remains subject to the deployment decision.

Typical validation commands, adapted to the repository:

```bash
npm ci
npm run lint
npm run build
```

Run type checks and tests if configured. Do not invent package scripts; inspect `package.json`.

---

## 15. Integrations

Follow `INTEGRATIONS.md`.

### 15.1 Razorpay

- Server-side order/payment creation and verification.
- Verify webhook signatures.
- Idempotent webhook processing.
- Test Mode for development/demo/staging.
- Live mode requires owner approval.
- No fake payment success.

### 15.2 Supabase

- PostgreSQL is the business data source.
- Supabase Storage stores uploaded images/documents.
- Service-role key is backend-only.
- Apply the documented bucket privacy policies.
- Do not expose private documents.

### 15.3 OSRM/OpenStreetMap

- Use actual road-route distance.
- Use bounded timeouts/retries.
- Do not silently substitute straight-line distance.
- On failure, follow the documented error/manual path.

### 15.4 OpenWeather

- Call through the backend.
- Keep key server-side.
- Respect quotas and provider failure.
- Do not fabricate weather.

### 15.5 Google OAuth

- Verify identity tokens server-side.
- Validate issuer, audience, signature, and expiry.
- Restrict redirect URIs.
- Keep client secrets server-side.

### 15.6 Groq

- Server-side only.
- Groq only as hosted LLM provider.
- Approved model allowlist.
- Approved Groq-only fallback.
- No silent paid inference.
- No sensitive action without explicit confirmation.

---

## 16. Voice assistant and Tap-to-Read boundaries

These are separate features.

### 16.1 AI Voice Assistant

Follow `VOICE_ASSISTANT.md` for:
- Flutter speech recognition and TTS.
- Go assistant module.
- Groq provider/model routing.
- Conversation/session handling.
- Tool/action definitions.
- Confirmation workflow.
- User authorization.
- Kannada, English, and code-mixed benchmark coverage.
- Fallback behaviour.
- Privacy and retention.
- Performance and acceptance thresholds.

Do not implement assistant business actions by allowing the model to write directly to the database. The model may select approved tools; Go services validate authorization and business rules.

### 16.2 Tap-to-Read

Tap-to-Read:
- Is optional.
- Is off by default.
- Speaks accessible labels/content for supported UI elements when tapped.
- Uses the selected UI language.
- Has independent enable/disable and speech controls.
- Must not intercept or suppress normal control actions.
- Must not read sensitive content automatically.
- Must remain compatible with TalkBack.
- Must not invoke the AI assistant or Groq.

Shared native TTS code may be reused, but state, triggers, privacy rules, and user controls remain distinct.

---

## 17. Demo data requirements

Follow `DEMO_DATA.md` or the approved expanded version.

- Demo business content must be stored in PostgreSQL.
- Frontend mock arrays must not be the source of demo products, orders, users, dashboard metrics, or chart series.
- Use the normal Go API, authorization, validation, transactions, and state transitions.
- Seed scripts must be idempotent.
- Demo reset must be explicitly enabled and protected by environment/database identity checks.
- Never allow demo reset in staging or production.
- Use synthetic identities and documents.
- Use Razorpay Test Mode only.
- Never fabricate provider success.
- Reconcile stock, orders, payments, Udhaar, delivery, commission, earnings, and payouts.
- Upload assets to Supabase Storage and persist object keys.
- Provide a verification command and judge walkthroughs.
- Do not automatically reseed on application startup or during a live judge session.

If both `DEMO_DATA.md` and `DEMO_DATA_v2.1.md` exist, identify which one is the approved current version. Do not merge contradictory versions without review.

---

## 18. Docker and local development

Follow `DOCKER.md` and inspect the actual Compose setup.

- Reuse existing PostgreSQL container and volume configuration if valid.
- Do not create duplicate database containers.
- Use named volumes for local persistence.
- Keep local database distinct from hosted Supabase.
- Do not expose PostgreSQL publicly.
- Use `.dockerignore`.
- Do not bake secrets into images or Docker build arguments.
- Use multi-stage Go builds where appropriate.
- Honour Render's runtime `PORT`.
- Run migrations as a controlled one-shot job, not from every API replica.
- Do not add Redis/Kafka/RabbitMQ/MinIO without a documented requirement.
- Do not containerize Flutter runtime.
- Do not force the Admin frontend into a container if the selected host does not need one.

---

## 19. Testing requirements

Follow `TESTING.md`. Tests are part of implementation, not a later optional phase.

### 19.1 Backend

- Unit tests for business calculations and state transitions.
- Repository/database integration tests.
- API contract and validation tests.
- Authorization and cross-tenant tests.
- Transaction and concurrency tests.
- Webhook signature/idempotency tests.
- Timer restart/retry tests.
- Integration adapter failure tests.

### 19.2 Critical concurrency cases

At minimum test:
- Two agents accept the same delivery request simultaneously.
- Duplicate payment webhooks.
- Two requests attempt to reserve the same remaining stock.
- Concurrent order state transitions.
- Duplicate idempotent mutation requests.
- Multiple workers claim the same due timer.
- Concurrent Udhaar debit/repayment where relevant.

### 19.3 Flutter

Test both projects independently; in the shared app, verify vendor and agent role separation after authentication.

- Customer App navigation and order flows.
- Vendor incoming/order management in the shared app's vendor role.
- Agent delivery workflow in the shared app's agent role.
- Forms and validation.
- Language switching and persistence.
- Tap-to-Read enable/disable and sensitive-data behaviour.
- TalkBack compatibility.
- Voice assistant permissions, STT/TTS, confirmation, and fallback.

### 19.4 React/Admin

- Landing-page regression.
- Admin Login.
- Super Admin authorization.
- Protected route handling.
- Dashboard data from API.
- Loading/empty/error states.
- Responsive layouts.
- Accessibility and keyboard navigation.

### 19.5 End-to-end

Test at least:
- Customer delivery order.
- Customer pickup order.
- Vendor rejection and timeout.
- UPI payment pending/verified/timeout/failure.
- Delivery assignment and first-agent-wins.
- Delivered and failed delivery.
- Cash handover.
- Udhaar debit and repayment.
- Admin approval/rejection.
- Commission and agent earning reconciliation.
- Voice query and sensitive action confirmation.

### 19.6 Quality gates

Do not mark a task complete if:
- Tests fail.
- Build fails.
- Critical lint/type/static checks fail.
- Security or authorization is unverified.
- The actual UI is still using a mock instead of the backend.
- Database state can become inconsistent.
- An integration failure is silently treated as success.

---

## 20. Code quality and style

### 20.1 General

- Follow the style already established in the repository.
- Prefer readable, explicit code over clever abstractions.
- Keep functions and components focused.
- Avoid unnecessary dependencies.
- Avoid premature abstraction.
- Use meaningful names.
- Keep configuration outside business logic.
- Add comments for non-obvious decisions, not for every line.
- Remove dead code and unused imports.
- Do not leave TODO placeholders for required behaviour.

### 20.2 Dependencies

Before adding a dependency:
1. Check whether the project already has a library for the need.
2. Verify maintenance and compatibility.
3. Consider bundle size and platform support.
4. Consider security and licence.
5. Explain why it is needed.
6. Update lockfiles.
7. Add tests around its integration.

Do not install a new library just to avoid a small, clear implementation.

### 20.3 UI quality

- Follow `UI_UX_GUIDELINES.md`.
- Do not create generic template UI unrelated to the supplied design.
- Preserve the landing-page design.
- Use consistent spacing, typography, colour, and components.
- Implement real interactions.
- Avoid dead buttons and decorative controls that look functional.
- Provide loading, error, empty, disabled, and success states.
- Ensure touch targets and keyboard interactions are usable.
- Do not use colour alone to convey status.

---

## 21. Git and change management

- Inspect `git status` before editing.
- Do not discard user changes.
- Do not run destructive commands such as `git reset --hard`, `git clean -fd`, or force-push without explicit authorization.
- Do not rewrite Git history to hide a mistake.
- Do not commit secrets or generated build artifacts.
- Keep changes focused.
- Do not reformat unrelated files.
- Do not change lockfiles without a dependency reason.
- Use meaningful commit messages if asked to commit.
- Do not commit or push unless the owner asks.
- Preserve existing branches and history.

Before finishing, inspect:

```bash
git status --short
git diff --stat
git diff
```

Review staged and unstaged changes for unrelated modifications and secrets.

---

## 22. Documentation maintenance

When implementation changes a documented contract, update the corresponding document in the same task.

Examples:
- New table/column/index → `DATABASE.md`.
- New endpoint/request/response/error → `API_SPECIFICATION.md`.
- New user-visible workflow or rule → `PRD.md` only with owner approval; otherwise record implementation detail in relevant spec.
- New integration setting/failure behaviour → `INTEGRATIONS.md`.
- New voice behaviour → `VOICE_ASSISTANT.md`.
- New test strategy/acceptance test → `TESTING.md`.
- New deployment variable or release procedure → `DEPLOYMENT.md`.
- New container service → `DOCKER.md`.
- New demo record/scenario/seed rule → `DEMO_DATA.md`.
- New asset mapping rule → `IMAGE.md`.

Do not silently modify product requirements to match an implementation shortcut.

---

## 23. Handling ambiguity and owner decisions

Ask the owner when a missing decision affects:
- Payment or financial correctness.
- Authentication/authorization.
- Privacy or sensitive data.
- Order, stock, delivery, or credit state transitions.
- Destructive migrations or data loss.
- Public/private asset access.
- Production provider activation or spend.
- Material user-visible scope.

For minor technical choices:
- Choose the simplest secure option consistent with the architecture.
- Mark it as an engineering recommendation.
- Record the decision.
- Avoid expanding scope.

Do not ask questions already answered by the documents or current owner decisions.

---

## 24. Definition of ready

A task is ready when:
- Its user role and workflow are understood.
- Its PRD requirement is identified.
- Relevant API/database/security/UI documents are reviewed.
- Dependencies and affected modules are known.
- Acceptance criteria are clear.
- No blocking product decision remains unresolved.

---

## 25. Definition of done

A task is done only when all applicable conditions are met:

1. Required behaviour is implemented end-to-end.
2. Backend business rules are authoritative.
3. Authorization and ownership checks are enforced.
4. Database schema/migrations are correct.
5. API contracts are documented.
6. UI is connected to real APIs.
7. Loading, empty, error, and success states exist.
8. Localization is complete for affected screens.
9. Accessibility requirements are met.
10. External integrations fail safely.
11. Tests cover success, failure, boundary, and concurrency cases as applicable.
12. Static checks and builds pass.
13. No secrets are exposed.
14. Existing functionality is preserved.
15. Relevant documentation is updated.
16. Git diff is reviewed.
17. Remaining limitations are clearly reported.

A screen with placeholder data, a handler returning hardcoded JSON, a database table with no integrated service, or a passing build without workflow tests is not a completed feature.

---

## 26. Required completion report

At the end of each implementation task, provide a concise but complete report using this structure:

### Implemented
- List concrete functionality completed.
- Identify relevant modules/screens/endpoints/tables.

### Files changed
- List created, modified, and deleted files.
- Explain any deletion.

### Database and migrations
- State schema changes.
- State migration names and whether they were run.
- State whether data backfill is required.

### API and integration changes
- List endpoints and provider changes.
- Identify environment variables added or changed (names only, never values).

### Validation performed
- List exact commands executed.
- Report pass/fail and relevant output.
- Do not claim tests were run if they were not.

### Security and regression
- State authorization/privacy checks performed.
- State existing features/regression checks performed.

### Outstanding items
- List blockers, owner decisions, deferred work, and known limitations.
- Distinguish incomplete work from completed work.

### Next task
- Identify the next logical task from the implementation plan.
- Do not start an unrelated feature without instruction.

---

## 27. Prohibited agent behaviour

Never:

- Rebuild the existing landing page from scratch.
- Overwrite owner-supplied assets without approval.
- Ignore or bypass the PRD.
- Implement excluded scope.
- Invent product decisions.
- Treat frontend validation as security.
- Hardcode business data or dashboard metrics.
- Use fake success responses for payments or external integrations.
- Use fabricated OSRM distances.
- Expose service-role keys or provider secrets.
- Store private documents in public storage.
- Use in-memory timers as the only source of truth for business deadlines.
- Bypass state machines or ledger rules.
- Create a second migration runner.
- Introduce infrastructure dependencies without a need.
- Create a separate Vendor app or a separate Delivery Agent app (both belong in the shared Vendor & Delivery Agent Android app).
- Replace Go, PostgreSQL, or Groq with unapproved alternatives.
- Commit or push changes without authorization.
- Delete user work or reset the repository without permission.
- Claim completion without validation.
- Hide errors, test failures, or unresolved decisions.

---

## 28. First execution instruction

When the owner says to begin implementation:

1. Inspect the repository and current Git status.
2. Locate and read all available project specifications.
3. Inspect the existing `development/landing/` landing page.
4. Inventory root `product_images/` assets.
5. Inspect the current backend, database migrations, both Flutter Android projects (Customer App and shared Vendor & Delivery Agent App), Admin frontend, Docker setup, and CI.
6. Compare actual repository state with the implementation plan.
7. Produce a short gap/dependency report.
8. Start implementation in the approved phase/order.
9. Do not stop after an architecture review if the owner asked you to build.
10. Do not regenerate documentation that already exists unless it is missing, outdated, or the owner explicitly requests it.
11. Do not create a new app scaffold if working applications already exist; inspect both Flutter Android projects first.
12. Keep the owner informed of blockers and meaningful milestones.

**Primary instruction:** Build the approved VendorSaathi product by extending the existing repository, following the project specifications, preserving owner work, enforcing backend business rules, and validating each vertical slice. Do not substitute planning, mockups, or placeholder code for implementation when the owner has asked you to build.

**End of `AGENTS.md`.**
