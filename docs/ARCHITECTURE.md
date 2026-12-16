# VendorSaathi — System Architecture

**Document:** `ARCHITECTURE.md`  
**Product source:** VendorSaathi Full PRD v2.1, dated 29 November 2026  
**Status:** Architecture specification for implementation  
**Audience:** OpenCode, backend engineers, Flutter engineers, React engineers, database engineers, QA and project owner

---

## 1. Purpose

This document defines the technical architecture of VendorSaathi: application surfaces, system boundaries, backend responsibilities, domain modules, data ownership, integration boundaries, runtime communication, security boundaries, background processing, deployment topology and architectural decision records.

It translates the product requirements into an implementation structure. It does not replace the detailed contracts in `DATABASE.md`, `API_SPECIFICATION.md`, `SECURITY.md`, `INTEGRATIONS.md`, `VOICE_ASSISTANT.md`, `DEPLOYMENT.md` or `TESTING.md`.

The Go backend and PostgreSQL database are authoritative for business state. Mobile and web clients are presentation and interaction layers; they must not independently decide order acceptance, stock reservation, payment success, delivery assignment, commission, Udhaar balances or Agent earnings.

## 2. Source authority and architecture labels

### 2.1 Source precedence

Apply the following order when making architecture decisions:

1. Latest explicit product-owner decisions.
2. VendorSaathi PRD v2.1.
3. Dedicated subsystem specifications, provided they do not contradict the PRD.
4. Existing repository structure and working implementation, which must be inspected and preserved.
5. Engineering recommendations in this document.

If implementation reveals a conflict, record it and request a decision. Do not silently change confirmed product behaviour.

### 2.2 Classification

- **CONFIRMED** — directly required by the PRD or owner clarification.
- **ENGINEERING RECOMMENDATION** — a proposed technical design that supports confirmed requirements.
- **DEFERRED / TBD** — a choice intentionally left open in the PRD.
- **OUT OF SCOPE** — functionality explicitly excluded from this release.

### 2.3 Important correction to the implementation plan's app wording

The PRD defines these mobile surfaces:

1. **Customer Android application:** an independent Flutter/Dart project.
2. **Vendor + Delivery Agent Android application:** a second independent Flutter/Dart project shared by the two roles, with separate role-based interfaces, navigation, dashboards and permissions.

Therefore, do not merge all three roles into one customer/vendor/agent app by assumption, and do not create a third app. There are exactly two independent Flutter Android projects: the Customer app and the shared Vendor/Agent app. Vendor and Agent must remain in that same shared app, with the experience selected from the authenticated role. If the repository already uses a monorepo or shared Flutter packages, preserve that structure where practical.

---

## 3. System context and product boundaries

### 3.1 System context

VendorSaathi connects customers to local vendors, supports vendor catalogue and order operations, and provides delivery fulfilment through approved Delivery Agents. A Super Admin operates the platform through a web dashboard.

The platform includes:

- Customer discovery, product browsing, cart, checkout, orders, payment and reviews.
- Vendor onboarding, manual approval, shop profile, catalogue, inventory, orders, customer contact/Udhaar summary and reports.
- Delivery Agent onboarding, private driving-licence document, approval, availability, dispatch, delivery lifecycle, latest GPS location and earnings.
- Super Admin approvals, user/vendor/agent operations, categories, orders, delivery operations, pricing, refunds, payouts, settings, reports and audit.
- Udhaar credit limits, outstanding balances, credit/repayment/reversal transactions.
- Razorpay Test Mode payment integration.
- OpenStreetMap map display and OSRM road-distance/routing calculations.
- OpenWeather data for the PRD-defined vendor use case.
- Groq-only hosted AI Voice Assistant, with Android-native speech input/output.
- English, Kannada and Hindi localization across all app surfaces.
- Optional Tap-to-Read accessibility mode, separate from the AI Voice Assistant and Android TalkBack.

### 3.2 Out-of-scope boundaries

Architecture must not introduce or enable:

- Microservices solely for architectural fashion.
- AI forecasting or recommendations.
- Dynamic pricing.
- Split tender.
- GST functionality.
- Loyalty or coupons.
- Offline-first business operations.
- Customer-facing live delivery map or ETA.
- Automated Agent bank payouts.
- Automated Vendor marketplace settlement or split payouts.
- A separate Vendor app or Agent app.
- Vendor-created categories.
- Multiple product images per product where excluded.
- Per-variant stock; variants share parent product stock.
- PDF/Excel report exports.
- Push notifications, SMS or general email notifications.
- Google Maps.
- A hosted LLM provider other than Groq.

Transactional email is required for email verification and password reset, but the delivery provider is **DEFERRED / TBD**. Do not treat this as permission to add general email notifications.

---

## 4. Confirmed technology and deployment baseline

| Concern | Confirmed technology / decision | Notes |
|---|---|---|
| Customer Android app | Flutter / Dart | Independent Customer mobile project |
| Vendor + Agent Android app | Flutter / Dart | Second independent shared project with separate role-based experiences |
| Admin web dashboard | React + Vite | Hosting provider not selected |
| Backend | Go API | Owns domain rules and authorization |
| Database | PostgreSQL on Supabase | Authoritative transactional data store |
| Object storage | Supabase Storage | Product images and private Agent licence documents |
| Payment | Razorpay Test Mode | Vendor payment routing model deferred |
| Maps/display | OpenStreetMap | Map data/display |
| Road distance/routing | OSRM | Road distance and route calculations |
| Weather | OpenWeather | Exact account plan and quotas to verify |
| Hosted LLM | Groq only | API key stays on Go backend |
| Speech recognition | Flutter `speech_to_text` | Android-native speech input |
| Text-to-speech | Flutter `flutter_tts` | Android-native TTS |
| Backend hosting | Render | Go API |
| Database hosting | Supabase | PostgreSQL |
| Storage hosting | Supabase Storage | Object storage |

### 4.1 Deployment facts versus choices

**CONFIRMED:**
- Go API deploys on Render.
- PostgreSQL is hosted on Supabase.
- Object storage uses Supabase Storage.
- Razorpay remains in Test Mode for this demonstration.
- The Admin web hosting provider is not selected.

**DEFERRED / TBD:**
- Admin frontend hosting.
- Exact transactional email provider.
- Razorpay vendor routing model.
- OpenWeather account plan/quotas.
- Eligible Groq model identifiers and rate limits.

Do not hard-code assumptions about an unselected provider into domain services.

---

## 5. High-level logical architecture

### 5.1 Architecture diagram

```mermaid
flowchart TB
    subgraph Clients["Client applications"]
        CUST["Customer Android App<br/>Flutter / Dart"]
        VA["Vendor + Agent Android App<br/>Flutter / Dart"]
        WEB["Public Landing Page + Admin Web<br/>React + Vite"]
    end

    subgraph Backend["Go API on Render"]
        EDGE["HTTP API / Middleware"]
        AUTH["Identity, Sessions and RBAC"]
        DOMAIN["Domain Modules"]
        JOBS["Durable Background Jobs"]
        ADAPTERS["External Integration Adapters"]
        VOICE["Voice Assistant Orchestrator"]
    end

    subgraph Data["Supabase"]
        PG[("PostgreSQL")]
        STORAGE[("Supabase Storage")]
    end

    subgraph Providers["External providers"]
        RZ["Razorpay Test Mode"]
        MAP["OpenStreetMap"]
        OSRM["OSRM"]
        WEATHER["OpenWeather"]
        GROQ["Groq"]
        EMAIL["Transactional Email Provider<br/>TBD"]
        GOOGLE["Google OAuth"]
    end

    CUST --> EDGE
    VA --> EDGE
    WEB --> EDGE
    EDGE --> AUTH
    EDGE --> DOMAIN
    DOMAIN --> PG
    JOBS --> PG
    DOMAIN --> ADAPTERS
    VOICE --> DOMAIN
    VOICE --> GROQ
    ADAPTERS --> RZ
    ADAPTERS --> OSRM
    ADAPTERS --> WEATHER
    ADAPTERS --> GOOGLE
    AUTH --> EMAIL
    DOMAIN --> STORAGE
    EDGE --> STORAGE
    CUST -. map display .-> MAP
    VA -. map display .-> MAP
```

The diagram is logical. It does not imply that every provider call is made directly by the client. Business-critical provider calls and all secret-bearing calls must be made by the backend.

### 5.2 Main request flow

1. A Customer, Vendor, Agent or Super Admin uses the appropriate client.
2. The client sends an HTTPS request to the Go API.
3. API middleware identifies the session/token and request context.
4. Authentication resolves the account identity and status.
5. Authorization checks role, resource ownership and action permission.
6. Request validation checks types, required fields, limits and allowed values.
7. The relevant domain module applies business rules.
8. PostgreSQL reads/writes occur through repositories and transactions.
9. External services are called through dedicated adapters where required.
10. The backend returns normalized domain data and machine-readable error codes.
11. The client renders the current state in the selected UI language.

A client must never be able to override the backend's calculation or state decision by submitting a different total, role, commission, credit balance, delivery assignment or payment result.

---

## 6. Application architecture

## 6.1 Customer Android application

**CONFIRMED:** A dedicated Customer Android app built with Flutter/Dart.

Responsibilities:

- Email/password and Google sign-in.
- Customer profile.
- One saved address in the initial version.
- PIN/serviceability validation.
- Vendor discovery and distance ordering based on OSRM road distance from the saved PIN-code location.
- Product catalogue and variants.
- Single-vendor cart.
- Delivery/Pickup selection.
- Checkout and payment selection.
- Order submission and order status display.
- Current Udhaar balance display.
- Eligible reviews.
- UI language selection and switching.
- Optional Tap-to-Read.
- AI Voice Assistant entry point and interaction, where enabled.

The Customer app must not:

- Directly connect to PostgreSQL.
- Hold Supabase service-role credentials.
- Hold Razorpay secret keys or Groq API keys.
- Mark a payment as verified.
- Determine final order totals.
- Reserve inventory.
- Assign an Agent.
- View detailed Udhaar ledger records.
- Display a live delivery map or ETA.
- Receive customer-facing order event notifications; the PRD explicitly excludes them.

### 6.1.1 Recommended internal structure

**ENGINEERING RECOMMENDATION:** Use a feature-oriented Flutter structure with a small shared core:

```text
customer_app/
  lib/
    app/
      app.dart
      router/
      theme/
      localization/
      bootstrap/
    core/
      config/
      network/
      auth/
      errors/
      accessibility/
      storage/
      formatting/
      widgets/
    features/
      authentication/
      onboarding/
      profile/
      address/
      discovery/
      vendors/
      catalogue/
      cart/
      checkout/
      orders/
      payments/
      udhaar/
      reviews/
      voice_assistant/
      settings/
    l10n/
  test/
  integration_test/
```

Do not force this exact tree if the repository already has a coherent feature structure. Preserve working conventions and document any mapping.

### 6.1.2 Client state boundaries

- Authentication/session state: session provider/repository.
- Language preference: local preference before authentication; account preference after authentication with local fallback.
- Catalogue and vendor data: API-backed repositories.
- Cart: client interaction state, revalidated by backend at checkout.
- Order state: backend-authoritative; refresh after state-changing actions.
- Payment state: backend-authoritative; client callback is only a signal to refresh/verify.
- Voice state: isolated assistant state machine.
- Tap-to-Read state: separate accessibility preference/service; must not share the assistant's action execution pipeline.

## 6.2 Shared Vendor + Delivery Agent Android application

**CONFIRMED:** Vendor and Delivery Agent roles must live in one shared, independent Flutter/Dart Android app — not in separate Vendor and Agent apps. Each role has its own interface, navigation, dashboard and permission set; navigation and available capabilities are determined by authenticated role and account/application status. Vendor and Agent permissions remain separate and are enforced by the Go backend.

Vendor responsibilities:

- Vendor registration/application.
- Application status.
- Shop profile.
- Map selection of exact shop location.
- Catalogue and category selection.
- Product creation/editing.
- Product image upload.
- Variants with shared parent product stock.
- Stock and manual availability.
- Online/Offline status.
- Independent Delivery and Pickup toggles.
- Incoming orders, accept/reject, preparation and Ready state.
- Customer list showing only permitted customer name, phone number and current Udhaar balance.
- Udhaar operations and repayment.
- Historical reports.
- Weather display for the specified use case.
- Language and accessibility settings.
- AI Voice Assistant entry point and interaction, where enabled, using only the role's allowlisted tools.

Delivery Agent responsibilities:

- Agent registration/application.
- Driving licence number and mandatory private licence document upload.
- Application status.
- Available/Unavailable state, only after approval.
- Delivery request inbox.
- Request acceptance.
- Pickup, delivery, return/failed-delivery operations.
- GPS updates every 30 seconds during active delivery.
- Cash handover state.
- Earnings and weekly payout records.
- Language and accessibility settings.
- AI Voice Assistant entry point and interaction, where enabled, using only the role's allowlisted tools.

### 6.2.1 Role-mode enforcement

- A Vendor account cannot call Agent-only operations unless the identity is also explicitly granted that role by the approved account model.
- An Agent cannot access Vendor catalogue/order management.
- An unapproved Vendor cannot publish an active catalogue or accept orders.
- An unapproved Agent cannot switch to Available or receive/accept delivery requests.
- A suspended account is blocked according to the account lifecycle rules.
- Client-side role navigation is not a security boundary. Go authorization must enforce all permissions.

### 6.2.2 Recommended internal structure

```text
vendor_agent_app/
  lib/
    app/
      app.dart
      router/
      role_mode/
      theme/
      localization/
    core/
      config/
      network/
      auth/
      errors/
      accessibility/
      storage/
      widgets/
    features/
      authentication/
      onboarding/
      vendor/
        application/
        profile/
        shop_location/
        catalogue/
        inventory/
        availability/
        orders/
        udhaar/
        reports/
        weather/
      agent/
        application/
        documents/
        availability/
        delivery_requests/
        active_delivery/
        gps/
        cash_handover/
        earnings/
      voice_assistant/
      settings/
    l10n/
  test/
  integration_test/
```

This is a recommended logical organisation, not a requirement to duplicate shared code.

## 6.3 Public landing page and Admin web dashboard

**CONFIRMED:** React + Vite Admin web dashboard. The owner has an already-built landing page to be preserved byte-for-byte inside `development/landing/`. The landing page and Admin dashboard are separate product surfaces; the Admin app serves the preserved landing build at `/` and keeps protected routes under `/admin`.

Responsibilities:

- Public landing page and its existing functionality.
- Public Admin Login entry.
- Super Admin authentication.
- Protected dashboard routes.
- Dashboard overview and metrics.
- Vendor application review.
- Agent application review.
- User/vendor/agent management.
- Category management.
- Order and delivery operations.
- Pricing and commission settings.
- Refund and payout records.
- Service PIN-code configuration.
- Review moderation.
- Reports and audit logs.
- Language switching in English, Kannada and Hindi.

### 6.3.1 Route architecture

Recommended route intent:

| Route | Access | Responsibility |
|---|---|---|
| `/` | Public | Existing landing page |
| `/admin/login` | Public | Super Admin login |
| `/admin` | Super Admin | Dashboard overview |
| `/admin/vendors` | Super Admin | Vendor applications and operations |
| `/admin/agents` | Super Admin | Agent applications and operations |
| `/admin/users` | Super Admin | User operations |
| `/admin/categories` | Super Admin | Admin-managed categories |
| `/admin/orders` | Super Admin | Order operations |
| `/admin/deliveries` | Super Admin | Delivery operations |
| `/admin/finance` | Super Admin | Payments, refunds, commission, cash and payout views |
| `/admin/settings` | Super Admin | Pricing, service areas and platform settings |
| `/admin/reviews` | Super Admin | Review moderation |
| `/admin/audit` | Super Admin | Audit records |

These are route recommendations. Preserve existing routes if they already exist and can support the required access separation.

### 6.3.2 Landing-page preservation boundary

OpenCode must inspect the existing `development/landing/` project before changing it. Preserve:

- Existing framework and dependencies where practical.
- Existing layout and page composition.
- Existing typography, design tokens, colour palette and brand identity.
- Existing copy and assets.
- Existing responsive behaviour.
- Existing animations and interactions.
- Existing build and deployment configuration.

Do not recreate the landing page from screenshots or replace it with a generic template. Add Admin Login integration as a minimal, reviewable change. The Admin dashboard must use the existing landing-page palette reference. Exact Admin tokens are to be inspected/provided during development.

### 6.3.3 Recommended React structure

```text
admin_web/
  src/
    app/
      router/
      providers/
      auth/
      localization/
      theme/
    core/
      api/
      errors/
      permissions/
      components/
      formatting/
    features/
      dashboard/
      vendors/
      agents/
      users/
      categories/
      orders/
      deliveries/
      finance/
      settings/
      reviews/
      reports/
      audit/
    # landing remains in development/landing/; do not copy or relocate its components here
    l10n/
```

The actual location must be adapted to the repository audit. Do not move or overwrite `development/landing/` without an explicit migration plan.

---

## 7. Backend architecture

## 7.1 Backend responsibilities

**CONFIRMED:** Go API is the authoritative backend. It owns:

- Account state and authentication integration.
- Role and resource authorization.
- Vendor and Agent approval state.
- Product and inventory rules.
- Cart/checkout validation.
- Order lifecycle.
- Vendor response timeout.
- Payment initiation and verification.
- Pricing and commission snapshots.
- Stock reservation and release.
- Udhaar credit limits and ledger.
- Delivery request creation and expiry.
- Atomic Agent assignment and capacity.
- Delivery lifecycle and latest GPS location.
- Cash handover confirmation.
- Agent earnings and payout records.
- Admin settings and audit.
- External service orchestration.
- Voice assistant orchestration and tool authorization.
- Language-neutral domain responses and stable error codes.

## 7.2 Recommended deployment shape

**ENGINEERING RECOMMENDATION:** Start with one modular Go API service deployed on Render, with internal packages organised by domain. Use a separate background worker process or worker mode from the same codebase if durable scheduled work requires it. Both API and worker share domain services and PostgreSQL repositories.

Do not introduce independently deployed microservices unless measured operational needs and an owner-approved architecture change justify them.

### 7.2.1 Logical backend package structure

```text
backend/
  cmd/
    api/
      main.go
    worker/
      main.go
    migrate/
      main.go
  internal/
    app/
      bootstrap/
      config/
      lifecycle/
    transport/
      http/
        router/
        middleware/
        handlers/
        request/
        response/
        errors/
    identity/
      auth/
      sessions/
      oauth/
      email_verification/
      password_reset/
    authorization/
      roles/
      policies/
      ownership/
    domain/
      customer/
      vendor/
      agent/
      catalogue/
      inventory/
      address/
      discovery/
      cart/
      order/
      payment/
      pricing/
      commission/
      udhaar/
      delivery/
      cash_handover/
      earnings/
      payout/
      review/
      reporting/
      admin/
      audit/
      localization/
      voice_assistant/
      weather/
    platform/
      postgres/
      storage/
      clock/
      idempotency/
      jobs/
      logging/
      observability/
    integrations/
      razorpay/
      supabase_storage/
      osm/
      osrm/
      openweather/
      google_oauth/
      groq/
      email/
    migrations/
  api/
    openapi/
  scripts/
  tests/
```

This is a recommended organisation. Keep the actual repository's existing structure if it already provides equivalent separation.

## 7.3 Backend layering

Recommended dependency direction:

```text
HTTP handlers
    |
    v
Application use cases
    |
    v
Domain rules / entities
    |
    +------> Repository interfaces
    |
    +------> Integration interfaces
                 |
                 v
          Infrastructure adapters
                 |
          PostgreSQL / Providers
```

Rules:

- HTTP handlers parse requests and return responses; they should not contain complex business logic.
- Application use cases orchestrate domain operations and transactions.
- Domain services enforce invariants and state transitions.
- Repository interfaces isolate persistence from business rules.
- Integration interfaces isolate third-party providers.
- Infrastructure adapters implement repository and provider interfaces.
- Shared infrastructure must not become a dumping ground for domain behaviour.
- Avoid circular imports and direct cross-domain table manipulation.

## 7.4 Domain module responsibilities and boundaries

### 7.4.1 Identity and account module

Owns:

- User identity.
- Email/password sign-in.
- Google OAuth identity association.
- Email verification and password reset integration.
- Account status.
- Role assignment and account-to-role relationships.
- Session/token lifecycle.

Confirmed identity rules:

- Email address plus password sign-in and Continue with Google.
- Verified matching email should resolve to one account identity; avoid duplicate accounts.
- New email/password registrations require email verification link.
- Password recovery uses email reset flow.
- Phone number is not an authentication identifier in the initial version.
- Customer registration requires name and email plus password or Google sign-in; phone/address collected later when needed.
- One initial Super Admin account; authorization model remains extensible for future admin roles.

Do not let the frontend determine role assignment or account approval.

### 7.4.2 Vendor module

Owns:

- Vendor business profile.
- Application and approval lifecycle.
- Shop address and selected map coordinates.
- Operating status.
- Delivery and Pickup toggles.
- Vendor-specific configuration and ownership.

Vendor application fields include business name, owner's name, phone number, email address and business address. No shop photograph, Aadhaar, PAN, business registration or trade licence is required for the initial Vendor application.

### 7.4.3 Agent module

Owns:

- Agent profile and application.
- Driving licence number.
- Mandatory private driving licence document.
- Approval/rejection/suspension state.
- Availability state.
- Configured active-delivery capacity.
- Agent-facing operational identity.

No automated licence verification provider is included.

### 7.4.4 Catalogue module

Owns:

- Admin-managed global categories.
- Vendor products.
- Product descriptions and price.
- One product image reference.
- Product variants.
- Manual availability and soft deletion.

Variants have variant-specific prices but share parent product stock. Do not create per-variant inventory.

### 7.4.5 Inventory module

Owns:

- Product stock quantity.
- Reserved quantity or equivalent reservation accounting.
- Availability derived from stock and manual availability.
- Reservation records keyed to order items.
- Reservation/release behaviour.

No vendor-facing stock-adjustment history screen is required. Inventory changes must still be consistent and auditable where the platform requires it.

### 7.4.6 Address and serviceability module

Owns:

- Customer's one saved address in the initial version.
- PIN-code validation.
- Service-area eligibility.
- Saved PIN-code location data used for discovery distance calculations.

One customer address record per customer is a required initial-version invariant.

### 7.4.7 Discovery module

Owns:

- Vendor discovery query.
- Serviceability filtering.
- Vendor ordering by OSRM road distance from the customer's saved PIN-code location.
- Availability presentation.

Vendors Offline remain discoverable but cannot accept new orders. Delivery and Pickup availability are separate.

Do not implement customer-facing live map tracking or ETA.

### 7.4.8 Cart and checkout module

Owns:

- Single-vendor cart enforcement.
- Checkout validation.
- Fulfilment type.
- Product/variant/quantity revalidation.
- Server-side totals and fee calculation.
- Checkout eligibility.

A customer order belongs to exactly one vendor.

### 7.4.9 Order module

Owns:

- Order creation.
- Order state machine.
- Vendor response deadline.
- Cancellation/rejection/timeout rules.
- Order history and status.
- Order item snapshots.
- Actor/time/reason for state changes.

Do not let Payment or Delivery modules independently invent order status transitions.

### 7.4.10 Pricing and commission modules

Own:

- Item subtotal.
- Delivery fee.
- Pickup fee (zero).
- Configured customer delivery per-kilometre rate.
- Commission basis and commission amount.
- Immutable snapshots for historical orders.
- Agent earning formula inputs where relevant.

Money must use fixed-precision representation, not binary floating-point.

### 7.4.11 Payment module

Owns:

- Payment records.
- Razorpay Test Mode order/payment initiation.
- Server-side signature and status verification.
- Webhook processing.
- Payment timeout.
- Refund records and Admin actor.
- Idempotency and reconciliation.

Exact Vendor payment routing is deferred. Do not build automated marketplace split settlement.

### 7.4.12 Udhaar module

Owns:

- Vendor/customer credit relationship.
- Credit limit.
- Approval flag.
- Outstanding balance.
- Credit, repayment and reversal transactions.
- Idempotency and reconciliation.

Privacy boundary:

- Customer sees current Udhaar balance only.
- Vendor customer list shows customer name, phone number and current Udhaar balance only.
- Vendor must not receive customer order history, email address or saved delivery address through customer-management screens.
- Detailed credit/repayment ledger is not exposed to Customer or Vendor UI.

### 7.4.13 Delivery module

Owns:

- Delivery request creation after Vendor marks order Ready.
- 10-minute request expiry.
- Eligible Agent pool.
- Atomic first-agent-wins assignment.
- Agent active-delivery cap.
- Agent cancellation and rebroadcast rules.
- Pickup/delivery/failed/return lifecycle.
- Latest Agent location only.

Delivery request and assignment are separate concepts. A request may exist before an Agent wins it. At most one winning Agent assignment is allowed.

### 7.4.14 GPS/location module

Owns:

- Permission and collection window rules.
- 30-second updates during active deliveries.
- Latest-location persistence.
- Access control for current location.

Do not retain route history. Do not collect background location outside the active-delivery period. Do not expose a customer tracking map or ETA.

### 7.4.15 Cash handover module

Owns:

- Cash expected/collected state.
- Agent custody state.
- Vendor confirmation of receipt.
- Duplicate confirmation prevention.
- Reconciliation and audit records.

Agent collects cash and hands it to Vendor immediately; Vendor confirms receipt. Disputes or mismatches must be handled through the approved Admin process, not hidden by automatic balance edits.

### 7.4.16 Earnings and payout module

Owns:

- Per-delivery earning entry.
- Configured minimum Agent pay.
- Configured Agent per-kilometre rate.
- OSRM road-distance input.
- Weekly payout batches/records.
- Reconciliation.

Formula:

`agent_earning = max(minimum_agent_pay, OSRM_road_distance × agent_per_km_rate)`

No automated Agent bank payout is in scope.

### 7.4.17 Review module

Owns:

- Customer reviews.
- Order eligibility.
- Vendor/product reference.
- Publication state.
- Admin moderation/removal.

Only completed delivered or picked-up orders can be reviewed. Reviews publish immediately; Admin can remove them.

### 7.4.18 Reporting module

Owns:

- Historical reports required by the PRD.
- Vendor-scoped reporting.
- Admin reporting.
- Reconciliation to source transactions.

Reports must not invent derived values or use hardcoded frontend datasets. No PDF/Excel exports or predictive reports.

### 7.4.19 Admin and settings module

Owns:

- Vendor/Agent/user approvals and status operations.
- Admin-managed categories.
- Order/delivery operations.
- Pricing and commission configuration.
- Refund and payout operations/records.
- Service PIN codes.
- Review moderation.
- Platform settings.
- Administrative audit actions.

### 7.4.20 Audit module

Owns:

- Actor.
- Action.
- Target entity.
- Timestamp.
- Before/after values where required.
- Request/correlation reference.
- Relevant reason or note.

Audit events are required for pricing/refund/payout/approval actions and other sensitive operations. Never log credentials or secrets in audit metadata.

### 7.4.21 Voice Assistant module

Owns:

- Voice session orchestration.
- Conversation context.
- Intent/tool allowlist.
- Pending confirmations.
- Tool execution through existing domain use cases.
- Model routing among eligible Groq models only.
- Assistant logs and summaries within approved privacy constraints.

The assistant is not a second business-rule engine. It must call the same domain/application services as the UI.

### 7.4.22 Weather module

Owns:

- OpenWeather adapter.
- Weather cache if required.
- Freshness metadata.
- Provider errors and quota handling.

Weather data is informational. No weather-driven recommendations or dynamic pricing.

---

## 8. Data architecture and PostgreSQL boundaries

## 8.1 PostgreSQL as source of truth

**CONFIRMED:** PostgreSQL hosted on Supabase is the authoritative persistence layer for application business data.

Clients must not directly write business tables. Use the Go API for domain operations.

The database should enforce invariants that must hold even if application code has a bug or concurrent requests race.

### 8.1.1 Logical data domains

The PRD identifies these domain groups and representative records:

| Domain | Representative records |
|---|---|
| Identity | users, role/account relationships, authentication identities/sessions as designed |
| Vendor | vendor profiles, applications, shop coordinates, service toggles |
| Agent | agent profiles, applications, licence document references, availability |
| Customer | customer profile, one saved address |
| Catalogue | categories, products, product variants |
| Inventory | product stock, reserved quantity/reservations keyed to order items |
| Orders | orders, order items with product/variant snapshots |
| Delivery | delivery requests, delivery assignments, latest Agent location |
| Payments | payments, provider references, refunds |
| Udhaar | vendor-customer credit, credit transactions |
| Finance | commission configuration/snapshots, Agent earning entries, weekly payout records, cash handover confirmations |
| Reviews | reviews and moderation fields |
| Assistant | assistant sessions, messages, summaries, tool logs, pending actions |
| Platform | audit logs, admin settings, weather cache if needed, integration/webhook events |

`DATABASE.md` defines exact table names, columns, keys, constraints, indexes and migrations. Do not invent a second schema in this document.

### 8.1.2 Required invariants

At minimum:

- One customer address record per customer in the initial version.
- One order belongs to exactly one vendor.
- One product has one shared stock quantity across variants.
- One delivery request can have at most one winning Agent assignment.
- Agent active-delivery count cannot exceed the Super Admin-configured limit.
- Customer Udhaar limit cannot be exceeded.
- Customer/Vendor UI sees Udhaar balance only.
- Payment, stock reservation, assignment and financial posting must be concurrency-safe.
- Historical order item and pricing snapshots must not change when the catalogue or settings change.
- Only latest Agent location is retained.

### 8.1.3 Transaction boundaries

Use PostgreSQL transactions for logically atomic business operations, including:

**Order acceptance and stock reservation**
- Re-read current order state.
- Verify the order is still awaiting Vendor response.
- Verify Vendor ownership and active status.
- Verify stock availability for all order items.
- Reserve stock.
- Update order state and response timestamps.
- Commit as one transaction.

**Payment posting**
- Verify provider event/signature outside or before the database transaction as appropriate.
- Begin transaction.
- Lock or conditionally update the relevant payment/order records.
- Check idempotency/provider reference uniqueness.
- Update payment and order payment state.
- Write required ledger/audit records.
- Commit once.

**Delivery assignment**
- Begin transaction.
- Confirm request is still open and not expired.
- Confirm Agent is approved, available and below active-delivery cap.
- Atomically claim the request.
- Create one assignment.
- Update relevant Agent/request state.
- Commit.

**Udhaar posting**
- Lock or conditionally update credit relationship.
- Validate credit limit/outstanding balance.
- Insert one credit transaction.
- Update or derive outstanding balance consistently.
- Commit.

**Cash handover**
- Confirm expected order/Agent/Vendor relationship.
- Validate current handover state.
- Insert one confirmation record.
- Update relevant state.
- Commit.

**Earnings generation**
- Ensure one earning entry per eligible completed delivery.
- Snapshot rate/distance/amount.
- Use a uniqueness/idempotency rule to prevent duplicate generation.

### 8.1.4 Money and timestamps

- Use fixed-precision decimal types for currency; do not use floating-point arithmetic for money.
- Store timestamps in UTC.
- Render timestamps in the configured local timezone.
- Define exact rounding rules in `DATABASE.md` and `API_SPECIFICATION.md`.
- Snapshot rates and calculated values at the relevant transaction point.

---

## 9. Storage architecture

### 9.1 Supabase Storage responsibilities

Use Supabase Storage for:

- Product images.
- Delivery Agent driving licence documents.

The PRD requires Agent licence documents to be stored privately. Product image handling must follow the approved product asset policy and bucket configuration.

### 9.2 Bucket/access design

**ENGINEERING RECOMMENDATION:** Separate public-readable product media from private identity/licence documents into different buckets or clearly isolated access policies.

Product media:
- Store stable object keys in PostgreSQL.
- Serve through public URLs or controlled signed URLs according to the selected bucket policy.
- Validate uploads.
- Limit to the one-image-per-product scope.
- Use supplied assets from `product_images/` where relevant.
- Do not use local filesystem paths in deployed app code.

Agent licence documents:
- Private bucket.
- No public listing or public object URL.
- Go backend authorizes document access.
- Issue short-lived signed URLs only after role/ownership checks.
- Do not expose Supabase service-role credentials to clients.
- Do not log signed URL tokens.

### 9.3 Upload flow

Recommended secure flow:

1. Authenticated client requests upload authorization from Go API.
2. Go verifies role, account status, target entity ownership and file constraints.
3. Go returns a narrowly scoped upload authorization or performs the upload through a server-side adapter.
4. Client uploads the object.
5. Backend validates upload completion and persists the object key/reference.
6. Authorized clients request display/download access through the backend/storage policy.

The exact upload protocol must be selected in `INTEGRATIONS.md`; preserve private access and least privilege.

### 9.4 Asset source and preservation

The project owner will provide:
- Existing landing page under `development/landing/`.
- Product and other project images in root `product_images/`.

OpenCode must inventory these assets, preserve the official logo, create `ASSET_MAPPING.md`, and use approved assets rather than silently replacing them.

---

## 10. External integration architecture

All external integrations must be behind backend adapters, except client-side map rendering that is explicitly needed for map display and native speech APIs.

### 10.1 Adapter contract

Each adapter should expose a small interface to domain/application code and hide provider-specific request/response details.

Adapter responsibilities:

- Load provider configuration from environment secrets.
- Validate configuration at startup or first use.
- Apply connection/read timeouts.
- Apply bounded retries only where safe.
- Normalize provider errors.
- Avoid leaking provider secrets.
- Emit structured, redacted telemetry.
- Support test doubles or sandbox configuration.
- Never fabricate a successful provider response.

### 10.2 Razorpay Test Mode

- Go backend creates/coordinates payment initiation.
- Payment begins only after Vendor acceptance as specified.
- Payment has a 10-minute timeout.
- Backend verifies payment signature/status.
- Webhooks are verified and processed idempotently.
- Amount, currency, order association and provider reference are validated.
- Client callback is not authoritative.
- Keep Test Mode credentials separate from any future live credentials.
- Exact vendor payment routing is deferred.
- Do not implement split payout or automated Vendor settlement.

### 10.3 OpenStreetMap and OSRM

OpenStreetMap:
- Map display and map data.
- Vendor selects exact shop location on map during onboarding.
- Store selected coordinates.

OSRM:
- Road distance and route calculations.
- Vendor discovery sorting by road distance from the customer's saved PIN-code location.
- Customer delivery fee calculation.
- Agent earning calculation.

Failure behaviour:
- Retry according to bounded policy.
- If no valid route distance is obtained, expose an unavailable/error/manual path as specified.
- Never substitute straight-line distance or a guessed value.
- Final Admin adjustment/retry workflow for distance-related financial resolution is deferred and must be explicitly designed without inventing distance.

Do not use Google Maps.

### 10.4 OpenWeather

- Go backend calls OpenWeather.
- Provider plan and quotas must be checked.
- Use caching if required by quota and freshness constraints.
- Return data with freshness/error state.
- Weather does not block order acceptance or checkout.
- No recommendation engine or automated business decision based on weather.

### 10.5 Google OAuth

- Use Google's OAuth flow.
- Never ask for a Google password inside VendorSaathi.
- Verify OAuth response on backend.
- Match verified email identities safely to avoid duplicate accounts.
- Validate state/nonce and token audience/issuer/expiry as appropriate.
- Keep OAuth client configuration in environment-specific settings.
- Do not expose confidential OAuth credentials in a public client bundle.

### 10.6 Transactional email

Email is required for:
- Email verification link.
- Password reset link.

The transactional email provider is not selected. Keep the email delivery implementation behind an interface and mark the provider as TBD. Do not add general marketing/order notification emails.

### 10.7 Groq

- Go backend owns the Groq API key and makes hosted model calls.
- Groq is the only hosted LLM provider.
- Candidate model eligibility must be benchmarked and verified against the actual account.
- Fallback can switch only among eligible, approved Groq models.
- No silent paid inference or provider switching.
- Voice tool execution is routed through authenticated Go domain use cases.
- See `VOICE_ASSISTANT.md` for model routing, tool schemas, confirmation, benchmarks and language requirements.

---

## 11. Identity, authentication and authorization architecture

### 11.1 Authentication methods

Confirmed:
- Email address + password.
- Continue with Google.
- New email/password accounts require email verification.
- Password recovery uses email reset.
- Phone number is not an authentication identifier in the initial version.

### 11.2 Account lifecycle

| Entity | Lifecycle |
|---|---|
| Customer | Active; may be suspended by Super Admin. Suspension blocks new activity while preserving transaction history. |
| Vendor application | Pending Review → Approved or Rejected. Approved Vendor may later be Suspended. |
| Agent application | Pending Review → Approved or Rejected. Approved Agent may later be Suspended. |
| Admin | One initial Super Admin; backend authorization should remain extensible for future Admin roles. |

### 11.3 Authorization layers

Authorization must be enforced at multiple layers:

1. **Authentication middleware:** identifies the caller.
2. **Role policy:** checks the caller's assigned role.
3. **Account-status policy:** checks active/approved/suspended status.
4. **Resource ownership:** confirms the target belongs to the caller's permitted scope.
5. **Action policy:** confirms the action is permitted in the current domain state.
6. **Database constraints:** protect critical invariants against race conditions or application mistakes.

A hidden button or client route guard is never sufficient.

### 11.4 Privacy boundary examples

- Vendor customer list: customer name, phone number and current Udhaar balance only.
- Vendor customer-management screens: no customer order history, email address or saved delivery address.
- Customer Udhaar: current balance only, not detailed credit/repayment ledger.
- Super Admin: access to records required for platform operations, dispute handling, audit and finance.
- Agent licence document: private storage and authorized access only.
- Agent location: latest location only during active delivery; no route history.
- Voice: no raw audio retention by default; sensitive information must not be automatically spoken by Tap-to-Read.

Full policy matrix belongs in `SECURITY.md`.

---

## 12. Localization and accessibility architecture

### 12.1 Localization

**CONFIRMED:** English, Kannada and Hindi across:
- Customer Android app.
- Shared Vendor/Agent Android app.
- Admin web dashboard.

Rules:
- English default.
- First launch language selection with English preselected.
- Persist selection locally before sign-in.
- Persist to account preference after authentication.
- Use saved language on later launches.
- Allow language change in Settings/Profile without logout or reinstall.
- Keep account preference consistent across supported devices after authentication.
- Externalize every user-facing string.
- Include validation, empty, error, dialog, accessibility, order, payment and settings strings.
- Do not expose raw localization keys or silently fall back to English for missing production translations.
- Go APIs should return stable machine-readable codes and language-neutral domain data. Localize messages in the client where possible.

Recommended implementation:
- Flutter: one consistent localization framework with ARB resources.
- React: equivalent resource catalogue and locale provider.
- Go: stable error codes and structured domain data; server-generated user-facing messages only where necessary.

### 12.2 Tap-to-Read

Tap-to-Read is an optional accessibility feature and is not the AI Voice Assistant.

- Off by default.
- User can enable/disable at any time.
- When enabled, tapping supported controls/content reads an appropriate accessible label/content in the selected UI language.
- Include stop speech and speech-rate controls.
- Do not block or replace the normal tap action.
- Do not conflict with Android TalkBack or screen-reader semantics.
- Do not automatically speak prohibited sensitive values such as passwords, OTPs, payment credentials or private document content.
- Handle unavailable TTS voices safely.
- Turning the feature off must stop future speech and cancel active speech as designed.

### 12.3 AI Voice Assistant distinction

The AI Voice Assistant is an intent-driven interface for supported tasks. It may listen, interpret, ask clarification, request confirmation and call backend tools.

Tap-to-Read only reads the label/content of a tapped item. It must not invoke LLMs, interpret commands or execute business actions.

---

## 13. Voice assistant architecture boundary

The voice subsystem is part of the Go backend and both Flutter Android apps (Customer App and shared Vendor & Delivery Agent App), not a separate backend service by default.

Client:
- `speech_to_text` for Android-native speech recognition.
- `flutter_tts` for Android-native speech output.
- Riverpod state management.
- Listening/processing/speaking/error/cancelled states.
- No raw audio retention by default.

Backend:
- Authenticated assistant session.
- Groq adapter.
- Eligible-model router and fallback.
- Intent/tool allowlist.
- Typed tool validation.
- Pending confirmation state.
- Tool execution through existing domain use cases.
- Assistant session/message/summary/tool-log records as approved.
- Safe response generation from actual tool results.

Critical rule: The assistant must not bypass the same role, ownership, state-transition, transaction, idempotency or confirmation checks used by ordinary UI operations.

See `VOICE_ASSISTANT.md` for the complete subsystem design.

---

## 14. Background processing and time-based architecture

### 14.1 Durable deadlines

The following business deadlines must survive client closure and backend restart:

- Vendor response timeout: 10 minutes.
- UPI payment timeout: 10 minutes.
- Delivery request acceptance timeout: 10 minutes.

Do not implement these as client-only timers.

### 14.2 Recommended worker architecture

**ENGINEERING RECOMMENDATION:** Start with a worker process from the same Go codebase using PostgreSQL-backed due-work records or a durable job table. The worker polls due work, claims it safely, executes the relevant domain use case and records the result.

A separate queue product is not a confirmed requirement. Do not introduce Redis or a hosted queue unless there is a demonstrated need and the owner approves it.

Worker requirements:
- Persist deadline and current state.
- Use a conditional claim/lease or row-locking strategy.
- Be safe when the same job is processed more than once.
- Use idempotency and conditional state transitions.
- Recover after process restart.
- Use bounded retry/backoff for transient failures.
- Record failure reason and next retry time.
- Never duplicate stock release, payment posting, ledger posting or state transitions.

### 14.3 Race handling

For each timeout:
- A user action and timeout may race.
- Only one valid state transition may win.
- The loser must receive or record the resulting current state.
- Do not run side effects before the winning transaction is committed.
- Tests must simulate simultaneous actions and worker execution.

---

## 15. API architecture and communication contracts

### 15.1 Communication model

- Flutter clients communicate with Go over HTTPS.
- React Admin communicates with Go over HTTPS.
- Go communicates with PostgreSQL through a controlled database layer.
- Go communicates with Supabase Storage through authorized storage operations.
- Go calls Razorpay, OSRM, OpenWeather, Google OAuth and Groq through adapters.
- Client-side map display may use OpenStreetMap-compatible map rendering, but provider secrets and authoritative road-distance calculations remain server-side where required.

### 15.2 API contract principles

- Version the API according to `API_SPECIFICATION.md`.
- Use stable resource identifiers.
- Use consistent request and response envelopes.
- Use machine-readable error codes.
- Validate all input server-side.
- Enforce authorization and ownership.
- Use pagination for potentially large lists.
- Use idempotency keys for retryable state-changing operations.
- Do not return private database columns by default.
- Avoid exposing raw provider response structures.
- Never trust client totals, payment status or role claims.

### 15.3 State refresh

The PRD does not define push/SMS/general email order notifications and explicitly excludes customer-facing order event notifications. Therefore:

- Use in-app API refresh/polling or another owner-approved in-app mechanism to display current state.
- Do not add push notifications or external order notifications.
- Choose polling intervals based on actual screen needs and backend load; document them.
- Stop unnecessary polling when the screen is inactive or the app is backgrounded.

---

## 16. Security and privacy architecture

### 16.1 Secrets

Never expose the following to Flutter or React clients:
- PostgreSQL credentials.
- Supabase service-role key.
- Razorpay secret.
- Groq API key.
- Private email-provider credentials.
- Any backend signing secret.

Use environment-specific secret storage. Do not commit `.env` files or credentials.

### 16.2 Data security

- HTTPS for all remote communication.
- Parameterized database queries.
- Password hashing with an appropriate modern password-hashing algorithm.
- Session/token expiry and revocation.
- Rate limiting for authentication and abuse-sensitive endpoints.
- CORS allowlist for Admin web.
- Secure upload validation.
- Private licence document storage.
- Least-privilege data access.
- Audit sensitive Admin and financial actions.
- Redact secrets and personal data from logs.
- Keep precise GPS coordinates out of general application logs.

### 16.3 Payment security

- Server-side Razorpay verification.
- Webhook signature verification.
- Unique provider reference constraints.
- Idempotent webhook handling.
- Amount/currency/order association validation.
- No client-only payment success.
- No storage of card/UPI credentials.

### 16.4 Assistant security

- Authenticated user identity comes from the API session, not the LLM.
- Tool allowlist and typed schemas.
- Role/ownership checks at domain layer.
- Explicit confirmation for sensitive actions.
- No cross-user access.
- No duplicate state-changing execution.
- No fabricated provider/domain results.
- No raw audio retention by default.

### 16.5 Privacy controls

- Vendor customer data exposure follows the narrow PRD fields.
- Customer Udhaar UI exposes balance only.
- Agent licence documents are private.
- GPS is collected only during active delivery and only latest location is retained.
- Tap-to-Read excludes sensitive content.
- Voice transcripts and tool logs must follow approved retention/minimization policy.

Detailed security controls and threat model belong in `SECURITY.md`.

---

## 17. Reliability, consistency and error-handling architecture

### 17.1 Database consistency

Use:
- Transactions.
- Foreign keys.
- Unique constraints.
- Check constraints.
- Appropriate indexes.
- Conditional updates/row locks.
- Idempotency records.
- Append-only or auditable financial records where specified.

### 17.2 External dependency failures

External providers must not be able to corrupt internal business state.

Examples:
- Razorpay unavailable: do not mark payment successful.
- OSRM unavailable: do not fabricate distance; retry then expose unresolved/manual path.
- OpenWeather unavailable: show error/freshness state; core commerce remains available.
- Groq unavailable: use only eligible Groq fallback or approved deterministic local fallback; never switch provider.
- Storage unavailable: report upload failure; do not persist a broken public asset reference.
- Email provider unavailable: report verification/reset delivery failure and allow safe retry; do not mark email verified.

### 17.3 Error normalization

Backend errors should distinguish:
- Invalid input.
- Unauthenticated.
- Forbidden.
- Resource not found.
- Conflict/current state prevents action.
- Rate limited.
- External provider unavailable.
- Timeout.
- Internal failure.

Do not expose stack traces, SQL errors, secrets, provider credentials or sensitive internal metadata to clients.

### 17.4 Observability

Recommended baseline:
- Structured logs.
- Request/correlation IDs.
- Health and readiness endpoints.
- Redaction.
- Metrics for API latency/errors, worker lag, timeout processing, webhook failures, delivery assignment conflicts and external provider failures.
- Audit trail for business actions.

The monitoring vendor is not selected. Keep instrumentation portable until a provider is chosen.

---

## 18. Runtime deployment topology

### 18.1 Confirmed topology

```text
Internet
  |
  +--> Customer Android App
  |       |
  |       +---- HTTPS ----> Go API (Render)
  |
  +--> Vendor + Agent Android App
  |       |
  |       +---- HTTPS ----> Go API (Render)
  |
  +--> Public Landing Page / Admin Web (React + Vite)
          |
          +---- HTTPS ----> Go API (Render)

Go API (Render)
  |
  +---- TLS/database connection ----> PostgreSQL (Supabase)
  |
  +---- authorized object operations ----> Supabase Storage
  |
  +---- HTTPS ----> Razorpay Test Mode
  +---- HTTPS ----> OSRM
  +---- HTTPS ----> OpenWeather
  +---- HTTPS/OAuth ----> Google
  +---- HTTPS ----> Groq
  +---- HTTPS ----> Transactional email provider (TBD)
```

### 18.2 Environments

Maintain separate configurations for:
- Development.
- Automated test.
- Demonstration.
- Production configuration if/when approved.

The PRD specifically requires development/test and demonstration deployment configuration to be separate. Razorpay Test Mode must not be confused with live credentials.

### 18.3 Deployment responsibility

- Render: Go API.
- Supabase: PostgreSQL and Storage.
- Admin frontend: hosting provider TBD.
- Android apps: build and distribution method defined in deployment document.

Do not assume Vercel or any other Admin hosting provider is confirmed.

### 18.4 Runtime processes

Recommended:
- `api` process: HTTP API.
- `worker` process: durable timeout and scheduled work.
- `migrate` command: schema migration.
- `seed` command: demo data only, protected from production.

These may be built from one Go module/codebase.

---

## 19. Testing architecture

Testing must verify system behaviour across module boundaries.

### 19.1 Unit tests

At minimum:
- Pricing and fee calculation.
- Commission snapshot.
- Stock reservation/release.
- Udhaar limit and balance.
- Order state transitions.
- Vendor/payment/delivery timeouts.
- Delivery assignment eligibility.
- Agent capacity.
- Agent earning calculation.
- Cash handover.
- Role and ownership policies.
- Localization key completeness.
- Voice intent/tool validation and confirmation state.

### 19.2 Integration tests

- PostgreSQL transactions and constraints.
- Migration from empty database.
- Supabase Storage private/public access.
- Razorpay verification and webhook idempotency.
- OSRM route success/failure.
- OpenWeather freshness/error.
- Google OAuth identity linking.
- Groq model selection/fallback.
- Transactional email verification/reset adapter.

### 19.3 Concurrency tests

- Two orders competing for final stock.
- Vendor accept versus timeout.
- Payment callback versus timeout.
- Duplicate payment webhooks.
- Two Agents accepting one delivery request.
- Agent acceptance versus availability/capacity change.
- Duplicate cash handover.
- Duplicate Udhaar repayment.
- Duplicate earnings generation.

### 19.4 Client tests

Flutter:
- Customer app navigation and order flows; shared Vendor & Delivery Agent app vendor/agent navigation and role separation.
- Forms and validation.
- Checkout and order states.
- Permission flows.
- Language switching.
- Tap-to-Read and TalkBack compatibility.
- Voice assistant states.

React:
- Public landing page regression.
- Admin login.
- Protected routes.
- Admin role enforcement.
- Approval and finance workflows.
- Localization and responsive behaviour.

### 19.5 End-to-end tests

Cover complete pickup, delivery, failed delivery, cash handover, refunds and weekly Agent payout record workflows.

The detailed test matrix belongs in `TESTING.md`.

---

## 20. Architecture decision records

Maintain `docs/architecture/DECISIONS.md` or an equivalent file. Each record must include:
- Decision ID.
- Date.
- Status.
- Context.
- Confirmed requirement(s).
- Options considered.
- Decision.
- Consequences.
- Alternatives rejected.
- Follow-up tasks.

Initial decision register:

| ID | Decision | Status |
|---|---|---|
| ADR-001 | Flutter Customer Android app | CONFIRMED |
| ADR-002 | One shared Flutter Vendor + Agent Android app | CONFIRMED |
| ADR-003 | React + Vite Admin web dashboard | CONFIRMED |
| ADR-004 | Go API owns business rules and authorization | CONFIRMED |
| ADR-005 | PostgreSQL on Supabase | CONFIRMED |
| ADR-006 | Supabase Storage for product images and private Agent licence documents | CONFIRMED |
| ADR-007 | Razorpay Test Mode | CONFIRMED |
| ADR-008 | OpenStreetMap for map display and OSRM for road distance/routing | CONFIRMED |
| ADR-009 | OpenWeather integration | CONFIRMED; plan/quotas TBD |
| ADR-010 | Groq only for hosted LLM | CONFIRMED |
| ADR-011 | Go API hosted on Render | CONFIRMED |
| ADR-012 | Admin frontend hosting provider | DEFERRED |
| ADR-013 | Exact Razorpay vendor routing | DEFERRED |
| ADR-014 | Transactional email provider | DEFERRED |
| ADR-015 | Modular monolith Go backend | ENGINEERING RECOMMENDATION |
| ADR-016 | PostgreSQL-backed durable worker/job pattern | ENGINEERING RECOMMENDATION |
| ADR-017 | Exact internal folder structure | ENGINEERING RECOMMENDATION |
| ADR-018 | Exact bucket names and upload protocol | ENGINEERING DECISION; must preserve private licence documents |

---

## 21. Repository and implementation instructions for OpenCode

Before implementing architecture:

1. Inspect the existing repository and report the current structure.
2. Inspect `development/landing/` and preserve the already-built landing page.
3. Inspect `product_images/` and inventory supplied images.
4. Identify whether Customer app and shared Vendor/Agent app already exist as separate Flutter projects or packages.
5. Map existing code to the logical modules in this document.
6. Do not recreate working modules merely to match the recommended folder tree.
7. Preserve existing build/deployment configuration unless a documented change is needed.
8. Create a gap report mapping each confirmed module to existing code, missing code, and planned work.
9. Confirm the architecture with the owner before large structural migrations.

During implementation:
- Keep business rules in Go.
- Keep persistence in PostgreSQL through repositories.
- Keep providers behind adapters.
- Keep the two mobile app surfaces distinct as defined by the PRD.
- Keep Vendor and Agent in one shared app.
- Keep Admin routes protected.
- Keep the landing page intact.
- Use the supplied official logo and supplied images.
- Do not expose privileged keys in clients.
- Do not implement excluded scope.
- Do not invent unresolved provider choices.
- Update architecture decisions when a confirmed implementation choice is made.

---

## 22. Architecture completion checklist

### Application boundaries
- [ ] Customer Flutter Android app is an independent project and distinct mobile surface.
- [ ] Vendor and Delivery Agent use one second independent shared Flutter Android app, with separate role-based interfaces, navigation, dashboards and permissions.
- [ ] Admin dashboard is React + Vite.
- [ ] Existing public landing page is preserved and connected to Admin Login.
- [ ] Admin dashboard routes are protected.

### Backend
- [ ] Go API is authoritative for business state.
- [ ] Domain modules have clear responsibilities.
- [ ] Authentication, role, account status and ownership checks are enforced.
- [ ] State transitions are centralized.
- [ ] Pricing and financial calculations are server-side.
- [ ] Idempotency and transactions protect critical operations.
- [ ] Durable timeouts survive process restarts.

### Data and storage
- [ ] PostgreSQL is authoritative.
- [ ] Constraints protect required invariants.
- [ ] Money uses fixed precision.
- [ ] Timestamps are stored in UTC.
- [ ] Product assets use Supabase Storage.
- [ ] Agent licence documents remain private.
- [ ] Only latest Agent location is retained.

### Integrations
- [ ] Razorpay Test Mode adapter exists.
- [ ] Server-side payment verification exists.
- [ ] OpenStreetMap/OSRM responsibilities are separated.
- [ ] OSRM failures never create fabricated distances.
- [ ] OpenWeather is isolated and non-blocking.
- [ ] Google OAuth is validated server-side.
- [ ] Groq is the only hosted LLM provider.
- [ ] Transactional email provider remains configurable/TBD.

### Localization and accessibility
- [ ] English, Kannada and Hindi supported on all surfaces.
- [ ] Language preference persists and changes without logout.
- [ ] Tap-to-Read is off by default and separate from AI Voice Assistant.
- [ ] Tap-to-Read does not interfere with TalkBack or normal actions.
- [ ] Sensitive content is not automatically spoken.

### Scope and operations
- [ ] No excluded features introduced.
- [ ] Environment secrets are isolated.
- [ ] Background jobs are durable and idempotent.
- [ ] Logs redact secrets and sensitive information.
- [ ] Tests cover transactions, concurrency, integrations and end-to-end flows.
- [ ] Deferred architecture choices are recorded rather than guessed.

---

## 23. Related documents

This architecture must be used with:

1. `PRD.md`
2. `IMPLEMENTATION_PLAN.md`
3. `DATABASE.md`
4. `API_SPECIFICATION.md`
5. `SECURITY.md`
6. `UI_UX_GUIDELINES.md`
7. `INTEGRATIONS.md`
8. `VOICE_ASSISTANT.md`
9. `TESTING.md`
10. `DEPLOYMENT.md`
11. `DEMO_DATA.md`
12. `DOCKER.md`
13. `IMAGE.md`
14. `AGENTS.md`

If a detailed document is not yet available, do not invent its final schema or contract. Keep implementation aligned with the PRD and update the relevant specification before finalizing dependent code.
