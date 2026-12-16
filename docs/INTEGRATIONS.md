# VendorSaathi — Integrations Specification

**File:** `INTEGRATIONS.md`  
**Product source:** VendorSaathi Full Product Requirements Document, Version 2.1, dated 29 November 2026  
**Backend:** Go API on Render  
**Database:** PostgreSQL on Supabase  
**Object storage:** Supabase Storage  
**Payments:** Razorpay Test Mode  
**Maps and routing:** OpenStreetMap + OSRM  
**Weather:** OpenWeather  
**Authentication:** Email/password plus Google OAuth  
**Voice AI:** Groq only  
**Status:** Detailed integration implementation specification

---

## 1. Purpose and scope

This document defines how VendorSaathi integrates with external services and platform providers. It specifies:
- Integration boundaries and ownership.
- Provider configuration and environment separation.
- Authentication and token handling.
- Request/response responsibilities.
- Data flow and persistence.
- Retry, timeout and failure behaviour.
- Security and privacy requirements.
- Observability and test requirements.
- Demo-mode restrictions.

The Go backend is the authoritative integration boundary for business-critical providers. Flutter and React clients must not contain privileged provider credentials or independently decide financial, stock, commission, order or delivery outcomes.

## 2. Source precedence and status labels

Use the following precedence:
1. PRD v2.1 and owner-confirmed decisions.
2. Existing project code/configuration, provided it does not contradict the PRD.
3. This document's implementation recommendations.
4. Provider documentation for exact current SDK/API syntax.

Labels:
- **Confirmed:** Explicitly required by the PRD.
- **Implementation requirement:** Necessary to implement a confirmed feature safely.
- **Recommendation:** A technical approach proposed here; it is not a separate owner decision.
- **TBD:** Must be checked or selected during implementation.

Do not treat a recommended SDK, timeout, bucket name or endpoint path as an owner-confirmed choice.

## 3. Integration inventory

| Integration | Purpose | Client/server boundary | Environment |
|---|---|---|---|
| Razorpay | UPI payment and repayment, server verification, refund decisions | Go backend creates/verifies provider operations; client uses approved checkout flow | Test Mode only |
| Supabase PostgreSQL | Persistent application data | Go backend connects to PostgreSQL; clients use Go API | Separate project/config per environment where practical |
| Supabase Storage | Product images and private Agent licence files | Go backend authorizes uploads/access; clients use scoped upload/download flow | Separate buckets or project per environment |
| Google OAuth | Sign-in identity | Client initiates supported Google flow; Go validates identity/token | OAuth test/development and configured demo clients |
| OpenStreetMap | Map display and location selection | Client map renderer may consume approved map tiles; Go stores selected coordinates | Provider policy/attribution required |
| OSRM | Road distance and route calculations | Go backend adapter | Configured endpoint; never fabricate distance |
| OpenWeather | Current, hourly and 7-day weather where available | Go backend adapter | API key held by backend |
| Groq | Voice assistant LLM inference | Go backend only | Approved Groq models only |
| Android speech recognition | Speech-to-text | Flutter device-native capability | Device runtime permission |
| Android TTS | Assistant speech and Tap-to-Read | Flutter device-native capability | Device voice availability |
| Browser speech synthesis | Admin Tap-to-Read | Browser client | Feature detection and fallback |

## 4. Integration architecture

### 4.1 Boundary rules

- Both the Customer App and the shared Vendor & Delivery Agent App consume these integrations through the same Go backend and shared PostgreSQL; do not duplicate provider credentials, integration logic or user identities per app.
- Go owns all secrets for Razorpay, OpenWeather and Groq.
- Go owns all business decisions and all provider verification.
- PostgreSQL is the durable record for orders, payments, credit, delivery and payout records.
- Supabase Storage stores binary assets; PostgreSQL stores object keys and metadata.
- Google identity must be verified before mapping it to an application user.
- OSRM results are treated as external route estimates, not as user-submitted truth.
- OpenWeather results are informational and must include freshness/availability.
- Device speech recognition and TTS are local platform capabilities, not hosted LLM providers.
- Groq is the only hosted LLM provider in the current scope.

### 4.2 Recommended Go package boundaries

Adapt to the existing repository rather than creating duplicate abstractions:

```text
internal/
  integrations/
    razorpay/
      client.go
      orders.go
      payments.go
      refunds.go
      webhook.go
      types.go
    supabase/
      storage.go
      signed_urls.go
      types.go
    googleauth/
      verifier.go
      types.go
    maps/
      osrm/
        client.go
        route.go
        types.go
    weather/
      openweather/
        client.go
        forecast.go
        types.go
    groq/
      client.go
      chat.go
      model_registry.go
      types.go
  platform/
    config/
    httpclient/
    observability/
```

The exact folder structure is a recommendation. Keep domain logic independent of provider SDK types.

### 4.3 Adapter interface principles

Each provider adapter should:
- Accept context and enforce a configured timeout.
- Use an injected HTTP client or SDK client.
- Return typed domain-friendly results.
- Normalize provider errors.
- Avoid leaking secrets in errors/logs.
- Expose health/availability information where useful.
- Be testable with fake HTTP servers or mock transports.
- Avoid making business-state changes by itself; domain services coordinate transactions.

### 4.4 External request lifecycle

1. Client sends an authenticated request to Go.
2. Go validates identity, role, resource ownership, payload and current domain state.
3. Go executes the relevant domain operation.
4. If an external provider is needed, Go calls its adapter.
5. Go validates provider response and persists the result in PostgreSQL.
6. Go returns a normalized response to the client.
7. Client renders confirmed state.

For asynchronous webhooks:
1. Provider calls the Go webhook endpoint.
2. Go verifies authenticity.
3. Go records event identity and payload metadata safely.
4. Go processes idempotently.
5. Go updates payment/order/ledger state in a transaction.
6. Go returns the provider-required acknowledgement.

---

# 5. Razorpay integration

## 5.1 Scope and restrictions

**Confirmed:**
- Razorpay Test Mode only for the demonstration.
- UPI is an available Customer payment method.
- Online Udhaar repayment through UPI is supported.
- Server-side payment verification is required.
- After Vendor acceptance, Customer has 10 minutes to complete UPI payment.
- Failed/expired delivery refund decisions are handled by Super Admin.
- No split/hybrid tender.
- No automated Vendor marketplace settlement/split payout workflow.
- Exact Vendor payment routing model is deferred.
- Live payment activation is out of scope.

Do not enable live Razorpay keys or present the application as accepting real payments.

## 5.2 Responsibility split

**Customer App (Flutter)**
- Displays the UPI payment action after Vendor acceptance.
- Opens the approved Razorpay checkout/payment experience.
- Receives client-side callback information.
- Sends callback/order identifiers to Go for verification.
- Displays Pending until backend confirms.

**Go backend**
- Checks that Vendor accepted the order.
- Checks the payment deadline.
- Creates provider-side payment/order resources as required by the selected Razorpay flow.
- Associates provider identifiers with internal order/payment records.
- Verifies provider signature/callback.
- Processes webhooks.
- Reconciles duplicate/out-of-order events.
- Updates payment and order state.
- Posts any associated ledger/stock changes transactionally.

**PostgreSQL**
- Stores internal payment intent/attempt.
- Stores provider order/payment identifiers.
- Stores status, amount, currency, timestamps and verification metadata.
- Stores idempotency keys and processed webhook event identifiers.
- Does not store card/UPI credentials.

## 5.3 Payment lifecycle

Suggested domain flow:

```text
Vendor accepts order
        |
        v
Backend verifies UPI is selected and payment window is open
        |
        v
Create payment attempt / Razorpay order
        |
        v
Return checkout parameters to client
        |
        v
Customer completes Razorpay checkout
        |
        v
Client callback and/or provider webhook
        |
        v
Backend verifies signature and provider status
        |
        v
PostgreSQL transaction updates payment + order
        |
        v
Client fetches confirmed payment/order state
```

The exact Razorpay API resource/checkout integration must be selected against current Razorpay documentation and the account's enabled Test Mode methods. Do not assume an arbitrary payment flow is enabled.

## 5.4 Order payment timing

- Vendor response window: 10 minutes from order submission.
- UPI payment window: 10 minutes after Vendor acceptance.
- UPI payment must not begin before acceptance.
- Cash and Udhaar do not use the UPI timeout.
- The payment deadline must be stored server-side.
- Client countdown is informational only.
- Backend must reject a new payment attempt after expiry.
- A late webhook/callback must be reconciled according to a documented late-payment policy; do not silently reopen a cancelled order or create duplicate fulfilment.
- If a late payment is captured after order expiry, flag it for refund/administrative resolution according to the selected Razorpay capabilities and owner-approved policy.

## 5.5 Server-side verification

Never trust the mobile callback alone.

Verification should include:
- Internal payment attempt exists.
- Attempt belongs to authenticated Customer and expected order.
- Order is in a payment-eligible state.
- Amount and currency match the internal order/payment snapshot.
- Provider order/payment IDs match expected records.
- Signature verification uses the correct server secret and provider-prescribed algorithm.
- Provider payment status is verified where required.
- Duplicate verification requests are idempotent.
- Successful payment is posted exactly once.

Do not accept amount, order total, commission or payment status from client as authoritative.

## 5.6 Webhook handling

Webhook endpoint path is an API design choice; coordinate with `API_SPECIFICATION.md`.

Requirements:
- Use the provider's prescribed webhook signature verification.
- Read the raw request body when required for signature verification.
- Verify signature before processing.
- Persist unique provider event identity or a stable deduplication key.
- Reject/ignore duplicate event processing safely.
- Handle duplicate and out-of-order events.
- Keep webhook processing independent from browser/mobile session.
- Return provider-required response codes promptly.
- Do not log secrets, full payment credentials or unnecessary PII.
- Acknowledge only after safely recording/accepting the event according to the chosen durable processing design.

If using asynchronous processing, use a durable database-backed event/outbox pattern or another explicitly selected durable mechanism. Do not rely on an in-memory goroutine as the only record of an accepted webhook.

## 5.7 Refunds

- Super Admin makes refund decisions for relevant failed-delivery/exception cases.
- The UI must distinguish requested, initiated, provider-pending, succeeded and failed outcomes where provider supports them.
- Record internal refund request and provider refund identifier.
- Verify provider outcome.
- Prevent duplicate refund initiation.
- Refund amount cannot exceed eligible captured amount minus prior successful refunds.
- Do not automatically refund every failure unless the PRD explicitly says so.
- Cash settlement is handled by Vendor; do not create a Razorpay refund for a cash order.
- Udhaar reversal is a ledger operation, not a Razorpay refund.
- Exact refund eligibility matrix is a product/business rule to be confirmed where PRD does not specify the edge case.

## 5.8 UPI Udhaar repayment

- Customer selects amount and UPI.
- Backend verifies amount is positive and no greater than outstanding balance.
- Backend creates payment attempt.
- Customer completes Razorpay flow.
- Backend verifies payment.
- Only then post the repayment ledger credit.
- Repeated callbacks/webhooks must not post the same repayment twice.
- If a payment is captured after the credit balance has already changed, do not over-credit; reconcile the payment and flag any excess for explicit resolution.

## 5.9 Configuration

Use environment variables or secret manager entries. Names below are recommendations:

```dotenv
RAZORPAY_MODE=test
RAZORPAY_KEY_ID=
RAZORPAY_KEY_SECRET=
RAZORPAY_WEBHOOK_SECRET=
RAZORPAY_CURRENCY=INR
```

Rules:
- Never commit values.
- Never put secret in Flutter or React `.env` files exposed to client bundle.
- Separate development and demo credentials.
- Do not provide live configuration in current release.
- Fail startup or mark integration unavailable if required test credentials are absent; do not silently pretend payments work.

## 5.10 Failure handling

| Failure | Required behaviour |
|---|---|
| Provider unavailable before checkout | Do not create a false paid state; show retryable payment-unavailable error |
| Checkout cancelled | Keep payment unpaid/pending according to state; allow retry only within server deadline |
| Invalid signature | Reject verification; log safe security event |
| Amount mismatch | Do not post payment; flag for reconciliation |
| Duplicate callback/webhook | Return safe idempotent result; no duplicate posting |
| Webhook arrives before client callback | Verify/process webhook; client later fetches final state |
| Client callback arrives before webhook | Verify through backend; do not assume callback is sufficient |
| Payment timeout | Expire according to server state and invoke documented late-payment handling |
| Refund failure | Preserve refund pending/failed state and expose Admin resolution |

## 5.11 Razorpay test plan

- Successful Test Mode UPI payment.
- Customer cancels checkout.
- Provider failure.
- Invalid signature.
- Wrong amount.
- Wrong internal order ID.
- Duplicate callback.
- Duplicate webhook.
- Webhook before callback.
- Callback before webhook.
- Payment after 10-minute deadline.
- Payment attempt before Vendor acceptance.
- Udhaar partial repayment.
- Udhaar full repayment.
- Duplicate repayment callback.
- Refund success/failure/pending.
- Cash order never creates online payment.
- No live key is used in demo environment.

---

# 6. Supabase PostgreSQL integration

## 6.1 Role of PostgreSQL

PostgreSQL is the durable system of record for:
- User accounts and roles.
- Vendor and Agent applications.
- Customer addresses.
- Categories and products.
- Product variants and product-level stock.
- Orders and immutable order-line snapshots.
- Payments and refunds.
- Udhaar credit approvals and ledger.
- Delivery requests and assignments.
- Latest Agent location.
- Agent earnings and payout records.
- Reviews.
- Pricing and commission configuration.
- Audit logs.
- Assistant sessions/action audit where retained.
- Demo seed registry and seed metadata.

The Go backend owns domain access. Do not let mobile/web clients directly mutate business tables using unrestricted credentials.

## 6.2 Connection

Recommended approach:
- Use a server-side PostgreSQL driver and connection pool.
- Use Supabase-provided connection details appropriate for the hosting environment.
- Verify TLS settings and connection limits.
- Use a connection pool configuration suitable for Render and Supabase.
- Use separate credentials/configuration for development and demo.
- Use migration scripts and a controlled migration runner.
- Do not use the Supabase service-role key as a substitute for a database connection string.
- Never expose database connection strings in client bundles.

Environment variable name recommendation:

```dotenv
DATABASE_URL=
```

URL-encode reserved characters in credentials. Do not manually concatenate an unescaped password into a connection URI.

## 6.3 Connection pool and operational behaviour

- Set pool maximum below the effective Supabase/plan connection limit.
- Set idle connection limits and lifetime.
- Use context cancellation.
- Set query and transaction timeouts.
- Reuse connections; do not open a new connection per request.
- Expose readiness only after a database ping succeeds.
- Use graceful shutdown to close the pool.
- Monitor connection saturation and slow queries.

Exact pool sizes depend on Supabase plan, Render instance size and expected concurrency; determine through load testing rather than guessing.

## 6.4 Transactions and consistency

Use transactions for:
- Order creation and price snapshot.
- Vendor acceptance and stock reservation.
- Vendor rejection and stock release.
- Payment posting.
- Udhaar debit/repayment/reversal.
- Delivery assignment.
- Delivery completion and stock consumption.
- Failed delivery and stock restoration.
- Agent earning creation.
- Payout approval/recording.
- Commission snapshot and financial ledger posting.

Use database constraints, unique indexes and row-level locking where appropriate. See `DATABASE.md`.

## 6.5 Migration discipline

- Keep migrations versioned and ordered.
- Apply migrations through the Go migration runner or approved deployment process.
- Do not edit a migration that has already been applied in a shared environment; add a new migration.
- Test up/down behaviour where rollback is safe and supported.
- Back up or snapshot important demo data before destructive migration.
- Do not use automatic schema mutation from production application startup.
- Verify migration state before deploying code that depends on new columns/tables.

## 6.6 Supabase-specific features

Supabase may provide hosted PostgreSQL and Storage. Do not assume Supabase Auth is the application's identity provider unless the owner explicitly selects it. Current PRD specifies Go backend identity and Google OAuth/email-password flows, so keep identity ownership in the application backend unless an explicit architecture decision changes it.

---

# 7. Supabase Storage integration

## 7.1 Required file categories

1. Product images — one image per product.
2. Delivery Agent licence documents — mandatory for Agent application, private.
3. Other public landing-page assets — inspect existing implementation and decide whether they remain hosted with the landing page or move to Supabase; do not migrate without need.

No Vendor shop photograph or Vendor licence upload is required by the initial PRD.

## 7.2 Bucket design

Bucket names are implementation choices. Recommended logical separation:

```text
product-images/
agent-licences-private/
```

Use environment-specific buckets or environment-specific Supabase projects. Keep private documents separate from public product assets.

## 7.3 Product image behaviour

- Vendor uploads one image for a product.
- Validate allowed MIME type and file signature.
- Enforce configured size limits.
- Generate a safe storage object key; do not trust client filename as path.
- Upload to product image bucket.
- Persist object key and metadata in PostgreSQL.
- Expose a public URL only if bucket policy intentionally allows it; otherwise issue signed URL.
- Replace/delete old object only after database update succeeds or use a compensating cleanup process.
- Soft-deleted products may retain image for historical references according to retention policy.
- Optimize images without visible quality loss.
- Do not create multi-image gallery support.

## 7.4 Agent licence document behaviour

- Private bucket only.
- Accept only approved image/PDF formats.
- Validate MIME and file signature; do not trust extension alone.
- Apply upload size limits.
- Use generated object key and non-guessable names.
- Never make bucket public.
- Only authorized Admin can obtain short-lived read access.
- Vendor, Customer and unrelated Agent accounts cannot read another Agent's document.
- Do not return permanent public URL.
- Audit document access where practical.
- Avoid downloading or caching licence files unnecessarily.
- Do not expose document contents through logs, analytics or assistant context.

## 7.5 Upload flow

Recommended flow:

```text
Client requests upload authorization
        |
        v
Go validates identity, role, file category and target resource
        |
        v
Go returns short-lived scoped upload authorization
        |
        v
Client uploads directly to approved Supabase Storage path
        |
        v
Client confirms upload
        |
        v
Go verifies object metadata/path and persists DB reference
```

Alternative server-proxied upload is acceptable if repository architecture requires it, but do not expose service-role credentials.

The exact Supabase upload mechanism (signed upload URL, server proxy or SDK approach) is an implementation decision to verify against current Supabase capabilities.

## 7.6 Deletion and orphan cleanup

- Deleting a product or replacing an image must not break historical order snapshots.
- Do not immediately delete an image referenced by retained historical content.
- Clean up orphaned temporary uploads safely.
- Never delete private licence documents solely because an Agent account is suspended.
- Define retention/deletion policy before implementing permanent removal.

## 7.7 Storage configuration

Variable names are recommendations:

```dotenv
SUPABASE_URL=
SUPABASE_SERVICE_ROLE_KEY=
SUPABASE_STORAGE_PRODUCT_BUCKET=product-images
SUPABASE_STORAGE_AGENT_BUCKET=agent-licences-private
```

The service-role key must remain server-side only. If a scoped signed upload/download approach does not need the service-role key in a component, keep it out of that component.

## 7.8 Supplied asset classes and publication pipeline (PLAN-2.6)

Owner-supplied files in `product_images/` are public presentation assets. `assets-manifest.json` is the checked-in contract and `docs/ASSET_MAPPING.md` is its human-readable mapping; both are generated from the actual files.

| Asset class | Bucket | Key prefix | Access |
| --- | --- | --- | --- |
| `hero`, `category`, `product`, `vendor`, `illustration` | `SUPABASE_STORAGE_PRODUCT_BUCKET` (public) | `supplied/<class>/` | Public read |
| Agent licence documents | `SUPABASE_STORAGE_AGENT_BUCKET` (private) | `agent-licences/` | Authorised short-lived access only |

`go run ./cmd/assetsync -dry-run` validates every manifest entry locally: exact allowlisted filename, WebP signature and chunk type, decoded dimensions from `IMAGE.md`, byte size and SHA-256 checksum. It needs no credentials and performs no network or database writes. Without `-dry-run`, the command first requires a configured Supabase URL, service-role key and **separate** product bucket, then uploads each object with an idempotent overwrite and upserts `storage_assets` metadata in PostgreSQL. It never runs automatically at API boot.

Runtime product responses include `image_url`, derived server-side from the object key and public bucket. The resolver only accepts generated vendor keys under `products/<vendor-uuid>/` and supplied keys under `supplied/<class>/`; it refuses private prefixes, parent segments, absolute paths, percent escapes and client filenames. When storage is unconfigured, `image_url` is `null` and clients use the approved no-image state. Vendor uploads additionally validate JPEG/PNG/WebP headers and reject unreadable or oversized canvases before writing to storage.

Actual publication of the 40 supplied assets to a live Supabase project is blocked until real credentials are provided; the local pipeline is fail-closed and has only been exercised in dry-run mode.

---

# 8. Google OAuth integration

## 8.1 Requirements

- Support Continue with Google.
- Do not ask user for Google password inside VendorSaathi.
- Verified Google email matching an existing account should resolve to the same application identity.
- Avoid duplicate accounts for the same verified email.
- Email/password remains supported.
- New email/password registration requires email verification.
- Phone number is not an authentication identifier in the initial version.

## 8.2 Identity flow

Recommended high-level flow:

1. User taps Continue with Google.
2. Client launches Google-supported sign-in flow.
3. Google returns an identity credential/token according to the configured flow.
4. Client sends credential to Go API over TLS.
5. Go verifies signature, issuer, audience, expiry and verified-email claim using Google's supported verification method.
6. Go maps verified Google subject/email to an application account.
7. Go issues the VendorSaathi application session/token.
8. Client stores session using platform-appropriate secure storage.

Do not trust decoded-but-unverified JWT claims.

## 8.3 Account linking

- Use verified email as the matching rule specified in the PRD.
- Also persist provider subject identifier to prevent identity ambiguity.
- If a matching email account exists, link the verified Google identity under safe account-linking rules.
- If email is unverified, do not link automatically.
- Enforce unique normalized email and provider subject constraints.
- Avoid race-condition duplicate creation with database unique indexes and transactional handling.
- Do not reveal whether an email exists through unauthenticated error detail.

## 8.4 OAuth client configuration

TBD:
- Android OAuth client IDs for both the Customer App and the Vendor & Delivery Agent App.
- Web OAuth client ID for Admin if Google sign-in is used there.
- Authorized redirect URIs.
- SHA fingerprints/application package configuration.
- Consent screen settings.
- Authorized origins.

Store public client IDs in appropriate client configuration; keep any client secret private on backend. Do not commit private credentials.

## 8.5 Session management

- Google token is an identity proof, not the long-term VendorSaathi session.
- Issue application session according to `SECURITY.md`.
- Validate account status and role on each protected request.
- Support logout and token/session revocation.
- Handle expired identity tokens and app sessions clearly.
- Do not store long-lived secrets in plain preferences.

## 8.6 Google OAuth test plan

- New Customer Google sign-in.
- Existing email/password account with matching verified email.
- Unverified email claim.
- Invalid token.
- Expired token.
- Wrong audience.
- Wrong issuer.
- Duplicate concurrent sign-in.
- Suspended account.
- Vendor/Agent application pending approval.
- Logout and session expiry.
- Both Android apps and web client configuration.

---

# 9. OpenStreetMap integration

## 9.1 Scope

OpenStreetMap is used for map display and location selection:
- Vendor selects exact shop location during application.
- Admin may inspect Vendor map pin.
- Customer discovery uses saved PIN-code location reference and Vendor coordinates for OSRM road distance.
- Agent sees pickup/destination information as required for delivery.

Google Maps is explicitly excluded.

## 9.2 Map renderer

The specific Flutter and web map libraries are not owner-selected in the PRD. Choose compatible libraries after inspecting project dependencies and licensing/provider constraints.

Requirements:
- Use OSM-compatible map data.
- Preserve required attribution.
- Respect tile provider usage policy.
- Do not scrape or overload public tile servers.
- Configure tile endpoint/provider rather than hardcoding an unchangeable URL.
- Provide loading and map-unavailable states.
- Provide accessible text/address alternative to map-only selection.
- Store selected coordinates in PostgreSQL as numeric latitude/longitude with valid range checks.

## 9.3 Vendor location selection

- Vendor enters business address.
- Vendor selects exact shop location on map.
- Persist selected coordinates.
- Do not silently substitute current device GPS without user confirmation.
- Allow repositioning marker before submission.
- Show address/coordinate confirmation.
- Use stored coordinates for road-distance calculation.

## 9.4 PIN-code location reference

Customer discovery uses the location reference associated with the saved delivery PIN code, not mandatory device GPS.

The implementation needs a reliable mapping from supported PIN codes to a coordinate reference. The exact source/maintenance mechanism for PIN-code centroid/reference coordinates is not fully specified in the PRD and must be decided during implementation.

Do not:
- Invent coordinates.
- Use arbitrary city centre as a silent fallback.
- Treat the user's device GPS as the default.
- Display false distance when the PIN reference is missing.

If a supported PIN code has no valid coordinate reference, show a clear unavailable state or require operational correction.

## 9.5 Attribution and provider policy

- Display OSM attribution wherever map data is displayed as required by the data/tile provider's terms.
- Check the current tile provider's usage policy before deployment.
- If using a third-party hosted tile provider, configure its credentials and attribution separately.
- Do not assume public OSM tile infrastructure is a free unlimited production CDN.

---

# 10. OSRM integration

Phase 3 uses `OSRM_BASE_URL` and `OSRM_PROFILE` for server-side route requests. If the base URL is empty, discovery omits distance and delivery quotes remain unavailable. Route requests retry once on provider failure; no straight-line fallback is used. Service PIN coordinates are configured by Super Admin and act as the customer's location reference. The customer delivery rate is stored in `delivery_pricing_configs` and has no implicit default.

## 10.1 Purpose

OSRM provides road-distance/routing calculations for:
- Customer vendor discovery ordering/distance.
- Customer delivery fee.
- Agent request road distance.
- Agent earning calculation.
- Operational route information where required.

OSRM distance is authoritative input for the configured formula only when a valid route result is returned.

## 10.2 Business formulas

Customer delivery fee:

```text
Customer Delivery Fee = OSRM Road Distance × Configured Customer Per-km Rate
```

Agent earnings:

```text
Agent Earnings = max(Minimum Pay, OSRM Road Distance × Configured Agent Per-km Rate)
```

Use a consistent unit conversion and decimal-safe currency calculation. Do not use floating-point arithmetic for money.

The exact route selection (pickup to destination) and distance rounding policy must be documented in the domain service. Do not invent an alternative distance formula.

## 10.3 Request behaviour

Go adapter should:
- Validate coordinate ranges.
- Build provider request using configured OSRM base URL/profile.
- Apply timeout.
- Parse route distance in provider's documented unit.
- Convert to internal standard unit (recommendation: metres internally).
- Validate route code and positive/non-negative distance as appropriate.
- Return typed route result.
- Record provider latency/status metrics without unnecessary personal location details.

## 10.4 Failure behaviour — PRD-confirmed

- Retry automatically if OSRM cannot calculate a route.
- If retry still fails, show routing error.
- Delivery may continue manually.
- Do not silently substitute straight-line distance.
- Because delivery fee and Agent earnings depend on road distance, unresolved distance-based amounts must be flagged for explicit operational resolution rather than fabricated.

For Customer discovery, if route distance is unavailable, do not pretend a straight-line value is an OSRM distance. A safe fallback ordering policy must be explicit; until approved, omit distance-based ranking or show unavailable distance.

## 10.5 Caching

Recommendation:
- Cache repeated route results for identical coordinate pairs for a short configurable duration if provider terms and freshness permit.
- Cache key should include origin, destination, profile and relevant provider/config version.
- Never reuse a route result when either coordinate changes.
- Record calculation timestamp and provider source.
- Do not use stale cached route as if it were freshly calculated when a financial amount depends on it; define freshness threshold.

## 10.6 OSRM test plan

- Valid route.
- No route found.
- Invalid coordinates.
- Provider timeout.
- Provider 5xx.
- Malformed JSON.
- Retry succeeds.
- Retry fails.
- Distance unit conversion.
- Customer fee calculation.
- Agent earning minimum-pay floor.
- No straight-line fallback.
- Stale cache behaviour.
- Missing PIN-code coordinate reference.

---

# 11. OpenWeather integration

## 11.1 Scope

Customer and Vendor experiences may show:
- Current weather conditions.
- Hourly forecast.
- 7-day forecast where available.
- Temperature.
- Rainfall.
- Humidity.
- Wind.
- Last-updated state.

Weather is informational only.

Explicitly excluded:
- Weather-based recommendations.
- Weather-triggered dynamic pricing.
- Demand forecasting.
- Vendor inventory recommendations.
- Automated business actions.

## 11.2 Responsibility

Go backend:
- Holds OpenWeather API key.
- Requests provider data.
- Normalizes provider response.
- Caches within an appropriate configured period.
- Returns last-updated and unavailable state.
- Avoids logging unnecessary precise user location.

Client:
- Renders normalized weather data.
- Shows freshness.
- Provides manual location selection when context is missing.
- Shows unavailable state on failure.
- Does not invent or extrapolate provider data.

## 11.3 Location

The PRD allows manual location selection if location context is unavailable. Exact location-selection UX/source is not specified.

Use only a location source the user has explicitly selected or an approved stored location context. Do not silently collect background location for weather.

Do not conflate Customer PIN-code discovery reference with a precise GPS coordinate unless the implementation has a defined mapping and makes the context clear.

## 11.4 Data normalization

Normalize:
- Temperature with explicit unit.
- Rainfall with provider-defined unit/time period.
- Humidity percentage.
- Wind speed and unit.
- Condition description/icon code.
- Forecast timestamp.
- Last-updated timestamp.
- Provider availability/error.

Use the provider's actual response and units. Do not assume every plan provides all forecast horizons.

## 11.5 Caching and freshness

- Cache by normalized location and provider parameters.
- Configure TTL based on provider limits and acceptable freshness.
- Return `last_updated_at`.
- If cached data is stale, label it stale.
- If no data exists, show unavailable.
- Do not display a stale forecast as live current weather.
- Verify the OpenWeather plan, quotas and endpoint access before implementation; PRD explicitly leaves plan/quotas to verify.

## 11.6 Configuration

```dotenv
OPENWEATHER_API_KEY=
OPENWEATHER_BASE_URL=
OPENWEATHER_UNITS=metric
OPENWEATHER_CACHE_TTL_SECONDS=
```

These variable names/default units are implementation recommendations. Verify the selected endpoint and plan before finalizing.

## 11.7 Test plan

- Current weather success.
- Hourly forecast success.
- 7-day availability.
- Missing location.
- Invalid location.
- Provider timeout.
- Provider rate limit.
- Provider invalid key.
- Stale cached response.
- Missing forecast fields.
- Unit formatting.
- No fabricated weather on failure.

---

# 12. Groq integration

## 12.1 Scope and hard provider constraint

**Groq only** is the hosted LLM provider for VendorSaathi Voice Assistant.

- Do not add OpenAI, Gemini, Claude, OpenRouter or another hosted LLM provider as fallback.
- Keep Groq API key on Go backend.
- The assistant uses approved models available to the actual account.
- Candidate model comparison and final eligibility must be benchmarked before locking production configuration.
- If primary Groq model reaches a free limit or becomes unavailable, automatically switch only to another approved and eligible Groq model.
- If all approved Groq models are unavailable, use the narrow deterministic local fallback defined in `VOICE_ASSISTANT.md`; do not route to another hosted provider.

Voice interactions follow the two-app boundaries: customer voice search is in the Customer App, vendor-scoped assistant tools are on the Vendor side of the Vendor & Delivery Agent App, the Agent role has no additional conversational business actions, and Tap-to-Read is a separate optional accessibility feature.

## 12.2 Model selection

The model candidates mentioned in project planning include:
- `openai/gpt-oss-20b`
- `openai/gpt-oss-120b`
- `qwen/qwen3.8-27b`

These are candidates, not a guarantee of current account availability or model identifier correctness. Verify:
- Exact Groq model ID.
- Account eligibility.
- Free-tier/rate limits.
- Context limits.
- Tool/function calling support.
- Latency.
- Kannada and code-mixed language quality.
- Output reliability.

Maintain an approved model registry in backend configuration. Do not hardcode model selection across handlers.

## 12.3 Request flow

1. Flutter captures speech using device-native recognition.
2. Flutter obtains recognized text.
3. User may review/correct text if the UX supports it.
4. Flutter sends text and conversation/session context to Go.
5. Go authenticates user and determines role/permissions.
6. Go constructs a constrained Groq request using approved model and prompt policy.
7. Groq returns text and/or tool-call proposal.
8. Go validates tool name, arguments, user, role and resource scope.
9. For sensitive action, backend requires explicit confirmation.
10. Go executes approved domain service/tool.
11. Go returns structured response and action outcome.
12. Flutter displays response and speaks it through native TTS if enabled/requested.

Do not send privileged provider key to client.

## 12.4 Fallback behaviour

Fallback order:
1. Configured primary approved Groq model.
2. Approved secondary Groq model, if eligible and available.
3. Further approved Groq model(s), only if configured and benchmarked.
4. Deterministic local fallback for narrow supported commands.
5. Clear unavailable response if no safe fallback exists.

Do not retry indefinitely. Do not switch provider outside Groq.

Distinguish:
- Rate limit/quota.
- Authentication failure.
- Provider outage.
- Model not found/ineligible.
- Timeout.
- Invalid response.
- Tool-call validation failure.

An authentication/configuration error should not trigger endless model switching if all models share the same invalid key.

## 12.5 Tool execution boundary

Groq must never directly mutate application state. It proposes intent/tool arguments only.

Go must:
- Allowlist tool names.
- Validate JSON schema and arguments.
- Derive user identity from authenticated session, never from model text.
- Verify role and resource ownership.
- Validate current domain state.
- Require confirmation for sensitive action.
- Use idempotency for state-changing execution.
- Record action outcome safely.
- Reject unrecognized tool names/arguments.
- Never allow model to select arbitrary SQL, URL, shell command or filesystem path.

## 12.6 Privacy

- No raw audio retention by default.
- Send recognized text only where possible.
- Avoid including secrets, password, OTP, payment credentials, licence document content or unrelated personal data in model context.
- Minimize context to the current task.
- Apply role/resource privacy rules before constructing prompt context.
- Do not let Vendor assistant context include Customer order history or saved addresses where PRD prohibits it.
- Do not let assistant reveal private Agent licence documents.
- Do not log full prompts containing sensitive data.

## 12.7 Observability

Record safe metadata:
- Model ID.
- Request latency.
- Outcome category.
- Token usage where provider reports it.
- Fallback occurrence.
- Tool name.
- Validation/authorization result.
- Error category.

Avoid retaining full user text by default unless the owner-approved privacy/diagnostic policy explicitly allows it.

## 12.8 Configuration

```dotenv
GROQ_API_KEY=
GROQ_PRIMARY_MODEL=
GROQ_FALLBACK_MODELS=
GROQ_REQUEST_TIMEOUT_SECONDS=
GROQ_MAX_RETRIES=
```

Model IDs must be verified and approved. Keep fallback list explicit and ordered. Do not infer model availability from a model name in this document.

## 12.9 Groq test plan

- Primary model success.
- Primary model rate limit.
- Automatic fallback to eligible secondary Groq model.
- All Groq models unavailable.
- Invalid API key.
- Model not eligible.
- Provider timeout.
- Malformed response.
- Unsupported tool.
- Invalid tool arguments.
- Cross-user resource attempt.
- Unauthorized role action.
- Sensitive action without confirmation.
- Duplicate tool execution.
- Kannada command.
- English command.
- Kannada-English code-mixed command.
- Context privacy filtering.
- No raw audio persisted by default.

Detailed assistant behaviour and benchmark criteria belong in `VOICE_ASSISTANT.md`.

---

# 13. Android-native speech recognition and TTS

## 13.1 Speech-to-text

PRD specifies Android-native speech recognition through Flutter `speech_to_text`.

Requirements:
- Ask microphone permission only when user starts voice input.
- Do not listen in background.
- Provide clear listening state.
- Provide stop/cancel.
- Handle permission denial.
- Handle no speech/recognition failure.
- Display recognized text where useful.
- Do not persist raw audio by default.
- Keep voice recognition independent from Groq inference.

## 13.2 Text-to-speech

PRD specifies `flutter_tts` for Android-native TTS.

Use for:
- Assistant spoken response.
- Tap-to-Read spoken labels/content.

Keep two logical callers/services:
- Assistant response speech.
- Tap-to-Read accessibility speech.

They may share a low-level TTS engine where appropriate, but must not share conversational state or settings in a confusing way.

## 13.3 Language and voice

- Assistant's supported language capability is defined in `VOICE_ASSISTANT.md`.
- Tap-to-Read follows selected UI language: English, Kannada or Hindi.
- Check installed voice availability.
- If suitable voice is unavailable, explain and retain readable UI.
- Do not silently speak unrelated language.
- Provide stop speech and rate controls for Tap-to-Read.

---

# 14. Cross-provider resilience and failure policy

## 14.1 General rules

- Every provider call has a timeout.
- Retry only transient errors.
- Use bounded retries with backoff and jitter where appropriate.
- Do not retry non-idempotent financial operations blindly.
- Use idempotency keys for payment/ledger/refund/assignment operations.
- Normalize provider errors to internal codes.
- Avoid leaking provider response bodies to clients.
- Track provider health and latency.
- Do not fabricate data when provider is unavailable.

## 14.2 Failure matrix

| Provider | Failure | User-visible behaviour | Data/business rule |
|---|---|---|---|
| Razorpay | Unavailable | Payment unavailable/retry if eligible | Never mark paid |
| Razorpay | Verification mismatch | Payment verification failed/pending review | No ledger posting |
| Supabase DB | Unavailable | Service unavailable/retry | No local fake state |
| Supabase Storage | Upload failed | Preserve form and allow retry | Do not persist broken asset reference |
| Google OAuth | Invalid/expired credential | Ask user to sign in again | No session issued |
| OSM map tiles | Unavailable | Map unavailable; allow text/address path | Do not invent map data |
| OSRM | No route after retry | Routing unavailable/manual operational handling | No straight-line substitution |
| OpenWeather | Unavailable | Weather unavailable/stale label | No fabricated forecast |
| Groq | All approved models unavailable | Assistant temporarily unavailable or deterministic fallback | No alternate hosted LLM |
| Android STT | Permission/recognition failure | Clear error and typed alternative | No background recording |
| Android TTS | Voice unavailable | Readable UI and clear fallback | Do not speak wrong language |

## 14.3 Circuit breaker

Recommendation:
- Use circuit breaker only for providers where repeated failures would otherwise exhaust request resources.
- Keep state bounded and observable.
- Half-open probe should be safe.
- Circuit breaker must not convert provider outage into fabricated success.
- Do not create a new distributed infrastructure dependency solely for circuit breaking.

## 14.4 Timeouts and retry defaults

Exact values depend on provider and hosting environment. Establish explicit per-integration configuration and validate by tests. Do not use unbounded requests.

A reasonable initial engineering starting point (not PRD-confirmed):
- Short interactive API requests: single-digit seconds.
- Weather and route requests: bounded timeout with one retry for transient failures.
- Groq inference: longer bounded timeout appropriate to model latency.
- Payment verification/webhook processing: bounded network request plus durable retry/reconciliation.

Tune through observed latency and test environment behaviour.

---

# 15. Secrets and environment configuration

## 15.1 Secret storage

Keep server-side secrets in Render environment configuration or an approved secret manager:
- Database connection string.
- Razorpay key secret.
- Razorpay webhook secret.
- Supabase service role key if needed for server storage operations.
- OpenWeather API key.
- Groq API key.
- OAuth private client secret, if the chosen flow uses one.

Client-side configuration may include only public values such as approved OAuth client IDs and public map tile settings, never server secrets.

## 15.2 Environment separation

Maintain separate configuration for:
- Local development.
- Automated test.
- Demo deployment.
- Production-like validation if later needed.

Current delivery is a demonstration and Razorpay remains Test Mode. Do not add live payment credentials to demo configuration.

## 15.3 Example `.env.example`

```dotenv
APP_ENV=development
APP_PORT=8080
APP_BASE_URL=http://localhost:8080
APP_ALLOWED_ORIGINS=http://localhost:5173

DATABASE_URL=

GOOGLE_OAUTH_CUSTOMER_ANDROID_CLIENT_ID=
GOOGLE_OAUTH_VENDOR_AGENT_ANDROID_CLIENT_ID=
GOOGLE_OAUTH_WEB_CLIENT_ID=

RAZORPAY_MODE=test
RAZORPAY_KEY_ID=
RAZORPAY_KEY_SECRET=
RAZORPAY_WEBHOOK_SECRET=
RAZORPAY_CURRENCY=INR

SUPABASE_URL=
SUPABASE_SERVICE_ROLE_KEY=
SUPABASE_STORAGE_PRODUCT_BUCKET=product-images
SUPABASE_STORAGE_AGENT_BUCKET=agent-licences-private

OSRM_BASE_URL=
OSRM_PROFILE=driving

OPENWEATHER_API_KEY=
OPENWEATHER_BASE_URL=
OPENWEATHER_UNITS=metric
OPENWEATHER_CACHE_TTL_SECONDS=

GROQ_API_KEY=
GROQ_PRIMARY_MODEL=
GROQ_FALLBACK_MODELS=
GROQ_REQUEST_TIMEOUT_SECONDS=
GROQ_MAX_RETRIES=
```

This is a template only. Confirm exact names and required values against implementation. Never commit `.env`.

## 15.4 Secret hygiene

- Add `.env`, local credential files and private keys to `.gitignore`.
- Commit `.env.example` with blank values.
- Rotate exposed credentials immediately.
- Do not put secrets in screenshots, test fixtures, logs or issue descriptions.
- Do not print complete connection strings.
- Redact authorization headers and provider signatures.
- Scan repository and Git history for accidentally committed secrets.

---

# 16. Observability and integration health

## 16.1 Logging

Log:
- Provider name.
- Operation category.
- Latency.
- Success/failure category.
- Correlation ID.
- Safe internal resource reference where useful.

Do not log:
- API keys.
- Database passwords.
- Full authorization headers.
- Payment credentials.
- OTPs.
- Full licence document contents.
- Raw audio.
- Sensitive prompts or full assistant transcripts by default.

## 16.2 Metrics

Recommended metrics:
- Provider request count.
- Provider success/error count.
- Latency percentiles.
- Timeout count.
- Retry count.
- Rate-limit count.
- Razorpay verification failures.
- Duplicate webhook count.
- OSRM route failure count.
- Weather cache hit rate.
- Groq fallback count.
- Groq model error categories.
- Storage upload failures.

## 16.3 Health endpoints

Expose only safe integration health information:
- Application readiness.
- Database connectivity.
- Provider configuration presence/health category where appropriate.

Do not expose:
- Secret values.
- Provider account identifiers unnecessarily.
- Full raw provider errors.
- Internal infrastructure details to unauthenticated users.

A provider outage should not necessarily make the entire API unready if unrelated application features remain usable. Define readiness per critical dependency and endpoint capability.

---

# 17. Demo-mode requirements

VendorSaathi is a demonstration project.

- Razorpay Test Mode only.
- Use fictional demo users and business data.
- Demo payment records must not be fabricated as successful Razorpay captures.
- Demo payment success must be generated through a real Test Mode flow or clearly labelled seeded historical/demo record according to `DEMO_DATA.md`.
- Do not fake OSRM distance if the route service fails.
- Do not fake OpenWeather data.
- Do not fake Groq success or model eligibility.
- Use actual database-backed demo content.
- Keep all demo secrets outside source control.
- Do not reuse production credentials in local/demo.

---

# 18. Integration acceptance checklist

## Razorpay
- [ ] Test Mode only.
- [ ] UPI available only after Vendor acceptance.
- [ ] 10-minute server-side payment deadline.
- [ ] Server verifies signatures/status.
- [ ] Webhook processing is idempotent.
- [ ] Amount/currency/order binding validated.
- [ ] Duplicate payment posting prevented.
- [ ] Udhaar repayment posts only after verification.
- [ ] Refund decision and provider result recorded.
- [ ] No split tender or automated marketplace settlement.
- [ ] No live payment configuration in demo.

## Supabase PostgreSQL
- [ ] Go backend owns domain writes.
- [ ] TLS and connection pooling configured.
- [ ] Migrations versioned and tested.
- [ ] Transactions protect stock, payment, credit and assignment.
- [ ] No database credentials in clients.
- [ ] Environment separation maintained.

## Supabase Storage
- [ ] Product images use one-image-per-product rule.
- [ ] Agent licences stored privately.
- [ ] Upload MIME/signature/size validation.
- [ ] Object keys persisted in PostgreSQL.
- [ ] No service-role key in client.
- [ ] Authorized short-lived access for private documents.
- [ ] Orphan cleanup and retention considered.

## Google OAuth
- [ ] Token verified server-side.
- [ ] Issuer, audience, expiry and verified email checked.
- [ ] Matching verified email links safely.
- [ ] Duplicate identities prevented.
- [ ] Application session issued separately.
- [ ] No Google password collected by VendorSaathi.

## OpenStreetMap
- [ ] OSM map rendering and location selection.
- [ ] Attribution displayed.
- [ ] Tile provider policy respected.
- [ ] No Google Maps integration.
- [ ] Text/address fallback exists.

## OSRM
- [ ] Road distance used for relevant calculations.
- [ ] Units normalized.
- [ ] Retry bounded.
- [ ] No straight-line fallback.
- [ ] Route failure exposed honestly.
- [ ] Customer fee and Agent earning formulas tested.

## OpenWeather
- [ ] Current/hourly/7-day data where plan supports.
- [ ] API key server-side.
- [ ] Freshness shown.
- [ ] Informational only.
- [ ] Plan/quota verified.
- [ ] No fabricated weather.

## Groq
- [ ] Groq is only hosted LLM.
- [ ] Approved model registry.
- [ ] Account eligibility verified.
- [ ] Fallback only among approved Groq models.
- [ ] Deterministic local fallback is narrow.
- [ ] Tool calls validated and authorized by Go.
- [ ] Sensitive actions require confirmation.
- [ ] No raw audio retention by default.
- [ ] No sensitive context leakage.

## Native speech
- [ ] Microphone permission requested only on user action.
- [ ] No background listening.
- [ ] STT/TTS handled on device.
- [ ] Tap-to-Read separate from Assistant.
- [ ] Selected UI language used for Tap-to-Read.
- [ ] Voice unavailable fallback is clear.

---

# 19. OpenCode implementation instructions

OpenCode must:

1. Read `PRD.md`, `ARCHITECTURE.md`, `DATABASE.md`, `API_SPECIFICATION.md` and `SECURITY.md`.
2. Inspect existing integration code before adding a new provider client.
3. Keep all business-critical provider calls behind Go adapters.
4. Keep provider secrets server-side.
5. Use Razorpay Test Mode only.
6. Verify Razorpay current API and enabled account methods before implementation.
7. Verify Google OAuth client configuration and token-verification flow.
8. Verify Supabase connection and Storage API behaviour against the selected project.
9. Preserve Agent licence bucket privacy.
10. Verify OSM tile provider policy and attribution.
11. Use OSRM road distance only; never fabricate straight-line replacement.
12. Verify OpenWeather plan, endpoints and quotas.
13. Benchmark Groq model availability and Kannada/code-mixed performance before locking model IDs.
14. Never add a non-Groq hosted LLM fallback.
15. Add bounded timeouts, retry and idempotency as appropriate.
16. Normalize provider errors and redact secrets.
17. Add integration tests using fake HTTP servers/mocks plus real Test Mode smoke tests where appropriate.
18. Document environment variables in `.env.example`.
19. Keep demo and development configuration separate.
20. Do not claim an integration is complete until success and failure paths have been tested.

---

## 20. Deferred decisions and verification register

| Item | Status | Required action |
|---|---|---|
| Razorpay Vendor payment routing | Deferred | Confirm account/payment routing model; do not build automated marketplace settlement |
| Razorpay exact checkout API flow | Implementation-time | Verify current Razorpay documentation and enabled Test Mode method |
| Razorpay late-payment handling | Needs explicit policy | Define refund/reconciliation behaviour for capture after order expiry |
| OpenWeather plan and quotas | Deferred | Verify enabled endpoints and request limits |
| Groq candidate model eligibility | Deferred | Benchmark exact model IDs against account |
| Groq free-limit behaviour | Implementation-time | Verify provider response codes and fallback eligibility |
| OSM tile provider | TBD | Select compliant provider and attribution approach |
| Map SDK/library | TBD | Select Flutter and web map libraries |
| PIN-code coordinate source | TBD | Choose authoritative source and update process |
| OSRM hosting/base URL | TBD | Select public or self-hosted endpoint and usage policy |
| Storage upload mechanism | TBD | Choose signed upload or server-proxied approach |
| Storage retention policy | TBD | Define deletion/retention for licence files and product assets |
| OAuth client IDs/redirects | TBD | Configure one Android OAuth client for the Customer app, one for the shared Vendor & Delivery Agent app, and any web OAuth client used by Admin |
| Email verification/reset provider | TBD | Select transactional email service; no provider is confirmed in PRD |
| Provider retry/timeout numbers | Recommendation | Tune from provider documentation and tests |

---

## 21. Related documents

- `PRD.md` — authoritative product scope and rules.
- `IMPLEMENTATION_PLAN.md` — phased build plan.
- `ARCHITECTURE.md` — system and integration boundaries.
- `DATABASE.md` — persistence and transaction design.
- `API_SPECIFICATION.md` — API contracts and webhooks.
- `SECURITY.md` — authentication, authorization, secrets and privacy.
- `UI_UX_GUIDELINES.md` — client-side integration states and presentation.
- `VOICE_ASSISTANT.md` — detailed assistant implementation.
- `TESTING.md` — integration and failure-path test strategy.
- `DEPLOYMENT.md` — environment and deployment configuration.
- `DOCKER.md` — local infrastructure and container workflows.
- `DEMO_DATA.md` — database-backed demo content.
- `AGENTS.md` — OpenCode operating instructions.

**Final rule:** External providers supply capabilities, not authority over VendorSaathi business state. The Go backend validates every provider result, PostgreSQL records the authoritative outcome, and clients display only confirmed, permission-appropriate information.
