# VendorSaathi — Security Specification

**File:** `SECURITY.md`  
**Product source:** VendorSaathi Full PRD v2.1, dated 29 November 2026  
**Backend:** Go API  
**Database:** PostgreSQL on Supabase  
**Storage:** Supabase Storage  
**Clients:** Two Flutter Android applications (Customer App and shared Vendor & Delivery Agent App) and React + Vite Admin web dashboard  
**Status:** Detailed implementation and verification contract

---

## 1. Purpose and security objectives

This document defines the minimum security architecture, controls, implementation requirements and verification criteria for VendorSaathi.

VendorSaathi handles account identities, Customer addresses, Vendor business data, Agent licence documents, orders, payments, credit balances, delivery location updates, financial records and administrative actions. Security must therefore be enforced across the entire system, not only at the login screen.

The primary objectives are:

1. Prevent unauthorized access to accounts and resources.
2. Enforce role and resource ownership on every protected operation.
3. Protect personal, financial, location and identity-document data.
4. Prevent price, stock, payment, credit, delivery and commission manipulation.
5. Ensure critical state changes are atomic, idempotent and auditable.
6. Protect external integration credentials and provider callbacks.
7. Prevent the AI Voice Assistant from bypassing normal authorization.
8. Preserve security across Customer, Vendor, Agent and Super Admin clients.
9. Make security failures observable without leaking secrets or personal data.
10. Ensure demo data and demo credentials cannot accidentally enter production.

This specification is implementation-focused. It does not authorize new product features or relax the PRD.

---

## 2. Authority and decision labels

- **PRD-confirmed:** Explicitly required by the product requirements.
- **Security requirement:** A necessary control for safely implementing a PRD feature.
- **Implementation recommendation:** A suggested technical implementation. It can be adapted if equivalent protection is maintained.
- **TBD:** An owner/provider decision remains open.

The PRD and its acceptance criteria are authoritative for product behaviour. If an implementation recommendation conflicts with the PRD, preserve the PRD behaviour and choose another secure implementation.

---

## 3. System security boundaries

### 3.1 Trust boundaries

Treat these as separate trust zones:

1. **Customer Flutter app:** Untrusted device and client code.
2. **Shared Vendor/Agent Flutter app:** Untrusted device; role mode is determined by server-authenticated identity and approved profile.
3. **Public landing page:** Public, unauthenticated surface.
4. **Admin web dashboard:** Privileged browser client; every API request must be authorized server-side.
5. **Go API:** Primary trust enforcement and business-rule boundary.
6. **PostgreSQL:** Authoritative persistent business state.
7. **Supabase Storage:** Object storage with public/private access boundaries.
8. **External providers:** Razorpay, Google OAuth, OSRM, OpenWeather and Groq; all provider responses are untrusted until validated.
9. **Background workers/jobs:** Privileged server-side execution; must use explicit service identity and narrow permissions.

### 3.2 Non-negotiable boundary rules

- Never trust client-supplied role, ownership, price, amount, commission, payment status, stock reservation, delivery assignment or approval status.
- Never expose database credentials or provider secrets to Flutter or React bundles.
- Never connect mobile/web clients directly to PostgreSQL for business operations.
- Never treat hidden UI controls as authorization.
- Never accept a client callback as proof of payment.
- Never trust model-generated assistant tool calls without server-side validation.
- Never expose private licence documents through permanent public URLs.
- Never expose Agent GPS data to Customers.
- Never return more Customer information to Vendors than the PRD permits.
- Never let a Vendor or Agent modify another account's resources by changing an ID in the request.

---

## 4. Identity and authentication

### 4.1 Supported authentication

PRD-confirmed authentication methods:
- Email and password.
- Google sign-in.
- Email verification for new email/password accounts.
- Email-based password reset.

Phone number is not an authentication identifier. Do not build phone OTP login unless the product owner explicitly changes the PRD.

### 4.2 Password storage

- Hash passwords using a modern password-hashing algorithm designed for passwords, preferably Argon2id.
- Use a unique random salt per password.
- Use a maintained library; do not implement password hashing manually.
- Store only the password hash and algorithm parameters.
- Never store plaintext passwords, reversible encrypted passwords or passwords in logs.
- Never return password hashes in API responses.
- Rehash on successful login when parameters become outdated.
- Apply password length and complexity policy consistently.
- Reject known compromised/common passwords where a suitable maintained mechanism is available.
- Do not silently truncate passwords.

Exact Argon2id parameters should be benchmarked on the deployment runtime and recorded in configuration/documentation.

### 4.3 Login protection

- Return generic invalid-credentials messages; do not disclose whether an email exists.
- Apply rate limiting by IP and normalized account identifier.
- Use progressive delay or temporary throttling for repeated failures.
- Do not permanently lock accounts solely because an attacker repeatedly attempts login.
- Record security-relevant authentication events without recording passwords or tokens.
- Require email verification before normal account access where required by the registration flow.
- Ensure suspended accounts cannot use an otherwise valid token to access protected resources.

### 4.4 Google OAuth

The backend must validate the Google ID token:
- Signature and signing key.
- Issuer.
- Audience/client ID.
- Expiration.
- Issued-at time where relevant.
- Nonce where used by the client flow.
- Verified email claim.

Account-linking rules:
1. Resolve the identity by stable Google subject/issuer, not by display name.
2. Require verified email for email-based account matching.
3. If a verified email matches an existing account, link only through the approved safe account-linking flow.
4. Never trust an email string supplied separately by the client.
5. Prevent duplicate accounts for the same verified identity.
6. Do not accept a Google password; Google authentication happens through Google's identity flow.
7. Do not log raw ID tokens.

### 4.5 Access and refresh sessions

**Implementation recommendation:** Use short-lived access tokens and rotating refresh tokens.

Access token validation must check:
- Signature.
- Allowed algorithm.
- Issuer.
- Audience.
- Expiration and not-before.
- Subject.
- Session/account status as required by the chosen architecture.

Refresh token requirements:
- Generate cryptographically secure random values.
- Store only a hash or keyed digest of the refresh token.
- Rotate refresh tokens on use.
- Detect reuse of an already-rotated token and revoke the affected token family/session.
- Revoke on logout, password reset and relevant account-security events.
- Use a bounded lifetime and idle expiry.
- Never place refresh tokens in URLs or logs.

Web session storage:
- Prefer secure, HttpOnly, SameSite cookies for browser refresh/session material where compatible with the authentication architecture.
- Protect cookie-authenticated state-changing endpoints against CSRF.
- Do not store long-lived secrets in `localStorage`.
- Access token handling must be consistent with the selected browser security model.

Mobile session storage:
- Use Android Keystore-backed secure storage through a maintained Flutter package.
- Do not store refresh tokens in ordinary preferences, SQLite or unencrypted files.
- Clear local credentials on logout and account revocation.
- Do not print tokens in debug logs.

Exact token lifetime, cookie domain, SameSite mode and refresh policy are deployment/security configuration decisions and must be documented before production.

### 4.6 Email verification and password reset

- Verification and reset tokens must be cryptographically random.
- Store only token hashes.
- Tokens must expire and be one-time use.
- Resending verification should invalidate or safely supersede old tokens.
- Password reset response must not reveal whether an account exists.
- Rate-limit reset and resend endpoints.
- On successful password reset, revoke existing sessions or apply the explicitly documented session policy.
- Never include tokens in application logs, analytics or error reports.
- Email provider is TBD; keep it behind a backend adapter.

### 4.7 Account linking and role separation

- One canonical user identity may have the roles permitted by the product model.
- Customer, Vendor and Agent profile records must be related to the canonical user, not treated as separate authentication identities without an approved reason.
- Do not allow public registration to create Super Admin.
- Do not allow a request body to set `role`, `is_admin`, `approved`, `suspended` or equivalent fields.
- Vendor/Agent applications remain Pending until Super Admin approval.
- The shared Vendor & Delivery Agent app presents separate role-based interfaces, navigation, dashboards and permissions for the Vendor and Delivery Agent roles; the server remains authoritative.
- Role changes and privileged grants require an audited Admin operation or controlled bootstrap process.

---

## 5. Authorization and access control

### 5.1 Authorization layers

Every protected request must pass all relevant layers:

1. Authentication: who is making the request?
2. Account status: is the account active and not suspended?
3. Role permission: may this role perform this action?
4. Profile eligibility: is Vendor/Agent approved and operationally eligible?
5. Resource ownership: does the resource belong to this actor or an authorized scope?
6. State precondition: is the action valid in the current business state?
7. Data minimization: does the response contain only permitted fields?

A role check alone is insufficient.

### 5.2 Role model

The four product roles are:
- Customer
- Vendor
- Delivery Agent
- Super Admin

The exact internal role-code spelling should be consistent across database, Go API and clients. Do not rely on display labels.

### 5.3 Server-side ownership checks

For every object endpoint:
- Load the resource within the actor's authorized scope.
- Compare the authenticated subject/profile with the resource owner.
- Return a safe `404 NOT_FOUND` where concealing existence is appropriate.
- Do not accept a `user_id`, `vendor_id` or `agent_id` from the client as proof of ownership.
- For nested resources, verify ownership through the full parent-child relationship.
- Ensure list queries are scoped in SQL, not filtered after returning rows to the client.

Examples:
- Vendor can update only products belonging to that Vendor.
- Vendor can operate only on orders assigned to that Vendor.
- Agent can update only deliveries assigned to that Agent.
- Customer can view only their own address and orders.
- Customer cannot read another Customer's Udhaar information.
- Admin routes require Super Admin authorization.

### 5.4 Vendor eligibility

Vendor operational endpoints must check:
- Account active.
- Vendor application approved.
- Vendor not suspended.
- Vendor owns the requested resource.
- Vendor is Online for new order acceptance.
- Fulfilment mode enabled for the order.
- Order response deadline not expired.
- Order state allows the requested transition.

Offline Vendors remain discoverable but cannot accept new orders. Do not implement Offline as a hidden/removed Vendor state.

### 5.5 Agent eligibility

Agent dispatch/acceptance endpoints must check:
- Account active.
- Agent application approved.
- Agent not suspended.
- Agent is Available.
- Agent is below configured active-delivery cap.
- Delivery request is open and not expired.
- Agent does not already own the assignment.
- Atomic first-acceptance-wins condition succeeds.

An Agent cannot change another Agent's assignment or location.

### 5.6 Super Admin security

- Super Admin is never created through public registration.
- Bootstrap the first Super Admin through a controlled deployment/administrative process.
- Require strong authentication and secure session handling.
- Apply rate limiting and audit logging to privileged routes.
- Re-authentication or additional confirmation for high-impact financial/security actions is recommended.
- Admin UI route protection is only a usability feature; API authorization is mandatory.
- Do not create a hidden shared Admin password.
- Avoid shared Admin accounts; each administrator should have an attributable identity if multiple administrators are introduced.

### 5.7 Authorization test matrix

| Attempt | Expected result |
|---|---|
| Customer calls Admin endpoint | `403 FORBIDDEN` |
| Vendor calls another Vendor's product update | `404` or `403` according to concealment policy |
| Agent reads another Agent's delivery | Denied |
| Customer reads another Customer's order | Denied |
| Customer reads Udhaar ledger | Denied; only current balance summary is exposed |
| Vendor reads Customer email/address/order history from customer list | Fields absent and inaccessible |
| Customer reads Agent GPS | Denied |
| Pending Vendor accepts order | Denied |
| Offline Vendor accepts new order | Denied |
| Pending Agent accepts delivery | Denied |
| Suspended account uses a previously issued token | Denied |
| User submits `role=super_admin` during registration | Ignored/rejected; no privilege granted |
| Assistant requests another user's resource | Denied by normal authorization layer |

---

## 6. Personal data classification and privacy

### 6.1 Data categories

| Data category | Examples | Protection |
|---|---|---|
| Authentication secrets | Password hash, refresh token hash, reset token hash | Strict access; never log |
| Identity/profile | Name, email, phone | Authenticated access and minimization |
| Address | House, street, locality, city, PIN | Private; expose only to operational parties when necessary |
| Business data | Vendor profile, catalogue, stock | Owner-scoped access |
| Financial data | Payments, Udhaar, commissions, earnings, payouts | Strict role and ownership checks; audit |
| Location | Agent latest GPS | Private, time-limited operational use |
| Identity documents | Agent licence | Private storage; signed access only |
| Assistant data | Recognized text, intent, tool arguments | Minimize, authorize, redact |
| Operational logs | Request IDs, error codes, audit events | Access-controlled; no secrets |

### 6.2 Customer data visible to Vendors

The Vendor customer list is restricted to:
- Customer display name.
- Phone number.
- Current Udhaar balance for that Vendor relationship.

Do not return:
- Customer email.
- Saved address.
- Full order history.
- Password/account security data.
- Full Udhaar ledger.

A Vendor may need delivery/order-specific information to fulfil a particular order. Such access must be limited to that order and the minimum required fields; it does not authorize broad access to the Customer profile or address book.

### 6.3 Customer Udhaar privacy

Customer-facing Udhaar view exposes current outstanding balance only. Do not expose a detailed ledger/history through the Customer endpoint unless the PRD is explicitly revised.

Vendor-side customer credit views expose the current balance and approved relationship information required to operate credit. Do not expose unrelated Customer records.

### 6.4 Agent location privacy

PRD-confirmed:
- GPS updates occur every 30 seconds during active delivery.
- Only the latest location is retained.
- No location history is retained.
- No Customer-facing live map or ETA is provided.

Implementation requirements:
- Do not request background location outside active delivery.
- Stop updates when no active delivery remains.
- Store only the latest coordinate and necessary metadata.
- Do not retain a route trail or historical point table.
- Restrict read access to operational needs.
- Do not expose Agent coordinates to Customers.
- Clear or invalidate latest location when delivery ends according to a documented retention policy. Exact cleanup timing is TBD.
- Do not use GPS data for unrelated analytics or profiling.

### 6.5 Data minimization and retention

- Collect only fields required by the PRD.
- Avoid duplicating sensitive fields across tables.
- Use order snapshots only where needed for historical correctness.
- Do not log full request bodies by default.
- Define retention for sessions, assistant text, audit records, provider events and deleted accounts before production.
- Legal retention requirements and deletion exceptions require owner/legal review; do not invent a legal retention period.
- Deletion must preserve financial/order integrity where records are required for reconciliation, while removing or anonymizing unnecessary personal data according to approved policy.

---

## 7. API and application security

### 7.1 Input validation

- Validate all request bodies, path parameters, query parameters and headers.
- Use strict JSON decoding; reject malformed and unexpected types.
- Enforce maximum request-body sizes.
- Bound string lengths and collection sizes.
- Validate enum values against server allowlists.
- Validate UUIDs.
- Validate numeric ranges and decimal precision.
- Treat PIN codes as strings to preserve leading zeros.
- Validate latitude/longitude ranges.
- Normalize email consistently.
- Avoid trusting client-provided timestamps for business deadlines.
- Reject unknown fields on sensitive mutation requests where practical.

### 7.2 SQL injection

- Use parameterized SQL or safe query-builder APIs.
- Never concatenate client input into SQL.
- Allowlist sort columns and dynamic filters.
- Use explicit transaction boundaries.
- Review raw SQL and migration scripts.
- Run tests with SQL-special-character input.
- Do not expose SQL errors to clients.

### 7.3 Cross-site scripting

For the Admin web app and landing page:
- Escape user-generated content on output.
- Avoid unsafe HTML injection.
- Sanitize rich text only if rich text is actually supported.
- Use a restrictive Content Security Policy compatible with required scripts.
- Avoid inline script allowances where possible.
- Do not render untrusted Vendor product descriptions as raw HTML.
- Validate URLs before linking to them.

### 7.4 Cross-site request forgery

If browser authentication uses cookies:
- Use `SameSite` cookie policy appropriate to the OAuth/session flow.
- Use CSRF tokens or equivalent origin-bound protection for state-changing requests.
- Validate `Origin`/`Referer` where appropriate.
- Do not treat CORS as CSRF protection.

### 7.5 CORS

- Allow only configured production client origins.
- Use explicit origin allowlists.
- Do not combine credentialed requests with wildcard origins.
- Keep development origins separate from production.
- CORS is not authorization; every API route still validates identity and permissions.

### 7.6 Security headers

For web surfaces and API responses, configure appropriate headers, including:
- `Strict-Transport-Security` in HTTPS production.
- `X-Content-Type-Options: nosniff`.
- `Referrer-Policy`.
- `Content-Security-Policy` for browser surfaces.
- `frame-ancestors`/clickjacking protection.
- A restrictive permissions policy where compatible.

Do not add headers blindly if they break required OAuth or payment checkout; test the real flows.

### 7.7 Rate limiting and abuse protection

Rate-limit at least:
- Registration.
- Login.
- Google token exchange.
- Email verification resend.
- Password reset.
- Upload authorization/completion.
- Order creation.
- Payment initiation and verification.
- Delivery request acceptance.
- Agent GPS updates.
- Assistant messages and confirmations.
- Admin mutations.

Use per-IP and per-account controls where suitable. Return a stable `429 RATE_LIMITED` response. Rate limiting must not replace idempotency or transaction-level concurrency protection.

### 7.8 Request size and timeouts

- Set request body size limits by endpoint.
- Set read, write and idle timeouts.
- Use bounded provider timeouts.
- Do not let a client hold a server connection indefinitely.
- Set stricter limits for file uploads and assistant input.
- Ensure worker jobs have explicit deadlines and retry limits.

---

## 8. Financial and transaction security

### 8.1 Server-authoritative pricing

The client may display a quote but is never authoritative for:
- Product price.
- Variant price.
- Quantity eligibility.
- Subtotal.
- Delivery fee.
- Pickup fee.
- Tax (not in current scope).
- Commission.
- Payment amount.
- Agent earning.
- Refund amount.
- Udhaar balance or credit availability.

The server recalculates from current authorized records and immutable order snapshots.

### 8.2 Stock reservation

PRD-confirmed:
- Stock is reserved when Vendor accepts an order.
- Reservation must be released on eligible cancellation/rejection.
- Stock is consumed on completed Pickup/Delivered fulfilment.
- Failed delivery returned to Vendor restores reserved stock.

Security/integrity controls:
- Perform stock checks and reservation in one PostgreSQL transaction.
- Lock relevant inventory rows or use an equivalent concurrency-safe update.
- Ensure stock cannot become negative.
- Enforce one reservation effect per order item.
- Use idempotency for reserve/release/consume/restore.
- Prevent Vendor stock edits from undercutting reserved quantity.
- Never trust client stock values.

### 8.3 Payment security

Razorpay Test Mode only in the current PRD.

Requirements:
- Secret key stays server-side.
- Server creates provider payment/order after Vendor acceptance.
- UPI payment window is 10 minutes from Vendor acceptance.
- Client success callback is not proof.
- Verify provider signature and payment/order relationship server-side.
- Verify amount and currency against server order snapshot.
- Validate provider order ID and payment ID.
- Verify webhook signature using the configured secret.
- Store provider event identifiers for idempotency.
- Handle duplicate/out-of-order webhook events safely.
- Do not allow a payment for one order to mark another order paid.
- Do not mark payment successful solely because a client says it succeeded.
- Do not reactivate timed-out orders silently if a late payment arrives.
- Reconcile late or conflicting provider events through an explicit state and Admin workflow.
- Redact provider payloads before logging.

### 8.4 Udhaar security

- Credit approval belongs to the Vendor.
- Credit limit and available balance are computed server-side.
- Concurrent order placement must not exceed available credit.
- Ledger is append-only.
- Corrections use reversal/adjustment entries rather than editing history.
- Credit and repayment writes are transactional.
- Repayment amount must be positive and within outstanding amount unless an explicit overpayment policy is approved.
- Every write is idempotent.
- Customer sees current outstanding balance only.
- Vendor sees only its own Customer relationships.
- Admin finance access is restricted and audited.

### 8.5 Delivery fee, Agent earnings and commission

- Use OSRM road distance, not straight-line distance.
- Never fabricate distance if OSRM fails.
- Customer delivery fee is calculated using configured Customer per-kilometre rate.
- Agent earning is `max(minimum_agent_pay, OSRM_distance × configured_agent_per_km_rate)`.
- Commission basis/rate is snapshotted per order.
- Admin changes affect future orders only.
- Use decimal-safe arithmetic.
- Store calculation inputs and snapshots required for reconciliation.
- If route distance is unavailable, do not silently substitute a guessed value. Apply the documented retry/manual operational path and surface unresolved financial calculation as an explicit error or pending state.

### 8.6 Cash handover

- Agent records cash collection/handover.
- Related Vendor confirms receipt.
- Only the assigned Agent and related Vendor may perform their respective actions.
- Duplicate requests cannot create duplicate handovers.
- Discrepancies remain visible for reconciliation.
- Do not silently change payment state based on a client-side button.

### 8.7 Refunds and payouts

- Refund amount cannot exceed the refundable amount.
- Refund action is authorized and audited.
- Provider refund status must be reconciled with provider evidence.
- Weekly Agent payout batches are records for manual processing; automated bank payouts are out of scope.
- Batch items must reconcile to Agent earning entries.
- Approval and recorded-paid states must be distinct.
- Prevent duplicate payout records for the same earning entry.
- Never expose payout details to unrelated roles.

---

## 9. File upload and storage security

### 9.1 File categories

- Product images: catalogue assets; public read access may be appropriate.
- Agent licence documents: private identity documents.
- Other upload categories must not be added without product approval.

### 9.2 Upload controls

For every upload:
1. Authenticate the actor.
2. Authorize the upload purpose and owning entity.
3. Enforce allowed MIME types.
4. Inspect file signature/magic bytes; do not trust extension alone.
5. Enforce file-size limits.
6. Generate object keys server-side.
7. Normalize or discard client filenames.
8. Prevent path traversal and arbitrary bucket/path selection.
9. Scan files where a suitable scanning service is available; do not claim scanning if not implemented.
10. Store metadata and object key, not file bytes, in PostgreSQL.
11. Verify upload completion before marking the application/product asset as available.

### 9.3 Supabase Storage access

- Keep service-role keys server-side only.
- Use least-privilege bucket policies.
- Product image bucket may allow public reads if the product design requires it; writes remain authorized.
- Licence bucket must be private.
- Use short-lived signed URLs for authorized licence viewing.
- Do not put private document URLs in logs, analytics or public API responses.
- Revoke/expire signed URLs by using short lifetimes.
- Ensure one Vendor cannot overwrite another Vendor's product object.
- Ensure one Agent cannot replace another Agent's licence document.

### 9.4 Existing project image assets

The project owner will place supplied images in the root `product_images/` directory.

OpenCode must:
- Inventory the directory before implementation.
- Record file name, dimensions, format and intended use in an asset mapping document.
- Preserve the supplied official logo without redesigning it.
- Use appropriate assets for products, banners and UI content.
- Avoid exposing local filesystem paths in production API responses.
- Upload approved assets to the correct Supabase Storage bucket.
- Persist storage object keys/references in PostgreSQL.
- Optimize image size without visibly degrading quality.
- Avoid duplicate, unrelated or placeholder imagery when a supplied asset exists.
- Never place service-role keys or signed private URLs in the Flutter/React source.

---

## 10. Agent location security

### 10.1 Collection boundaries

- Collect location only while an Agent has an active delivery.
- Expected update interval: every 30 seconds.
- Store only the latest location.
- Do not create a historical route table.
- Do not collect in background when no active delivery exists.
- Stop client updates immediately after delivery completion/failure/cancellation.

### 10.2 Write authorization

For every GPS update:
- Authenticate Agent.
- Confirm approved, active account.
- Confirm the supplied delivery belongs to the Agent.
- Confirm delivery is active.
- Validate coordinate ranges.
- Reject or ignore stale updates according to documented policy.
- Set server `updated_at`.
- Overwrite the current location record atomically.

### 10.3 Read authorization

- Customer cannot read Agent GPS.
- Vendor may only access location if an explicitly authorized operational need is defined; the PRD does not grant broad GPS access.
- Agent may read own latest location if required.
- Admin access is restricted, logged and limited to operational need.
- Do not display Customer live tracking/ETA.

### 10.4 Retention

Only the latest location is retained during active operation. The exact cleanup time after delivery ends is TBD and must be decided before production. Do not retain location history as a convenience for analytics.

---

## 11. AI Voice Assistant security

The assistant is an interface to existing VendorSaathi capabilities, not a privileged bypass.

### 11.1 Provider boundary

- Groq is the only hosted LLM provider.
- Groq API key is server-side.
- Only benchmarked and account-eligible models are allowlisted.
- Automatic fallback is only among approved Groq models.
- Do not add another hosted provider as fallback.
- Do not expose raw provider credentials or internal quota data.

### 11.2 Untrusted model output

Treat all model output as untrusted input:
- Tool names must match an explicit allowlist.
- Tool arguments must pass strict schemas.
- Reject unknown keys and invalid enum values.
- Enforce maximum argument sizes.
- Do not execute arbitrary code, SQL, shell commands or URLs.
- Do not allow the model to select another user's resource.
- Do not trust a model-generated role, identity or permission claim.
- Do not permit model output to change a server authorization decision.

### 11.3 Tool authorization

Every assistant tool call must pass the same authorization checks as its corresponding REST endpoint:
1. Authenticated user.
2. Account status.
3. Role.
4. Resource ownership.
5. Current business state.
6. Confirmation requirement.
7. Idempotency for state changes.

### 11.4 Sensitive actions

- Require explicit user confirmation for sensitive or irreversible actions.
- Bind pending confirmation to the authenticated user, session, action, arguments and expiry.
- Revalidate permission and state at confirmation time.
- Execute once only.
- Reject expired, replayed or altered confirmation requests.
- Do not treat the model's statement “the user confirmed” as confirmation.
- Provide a typed alternative to voice interaction.

### 11.5 Audio and transcript privacy

- Raw audio is not uploaded or retained by default.
- Speech-to-text runs through the selected device/native speech capability as specified in `VOICE_ASSISTANT.md`.
- Do not persist microphone recordings.
- Recognized text should be retained only as required by the approved assistant conversation policy.
- Redact sensitive values from operational logs.
- Do not speak or automatically expose sensitive data without an explicit user action.
- Assistant must not start always-on/background listening.

### 11.6 Tap-to-Read separation

Tap-to-Read is a distinct accessibility feature, not the AI Voice Assistant.

- Off by default.
- User can enable/disable it.
- Tapping supported UI elements speaks their accessible label/content in the selected UI language.
- It must not execute actions.
- It must not interfere with TalkBack.
- It must not automatically speak sensitive information such as full addresses, phone numbers, payment credentials or private financial details.
- Provide stop/speech-rate controls as specified by the PRD.
- Keep Tap-to-Read preference and assistant session state separate.

---

## 12. External provider security

### 12.1 Razorpay

- Use Test Mode only until owner explicitly authorizes production.
- Keep key secret server-side.
- Validate callback and webhook signatures.
- Verify amount, currency, provider order and payment identifiers.
- Enforce idempotency.
- Redact logs.
- Do not implement marketplace split settlement or automated Vendor payouts without a revised requirement.

### 12.2 Google OAuth

- Validate tokens server-side.
- Restrict accepted audience/client IDs.
- Use stable provider subject identifiers.
- Avoid unsafe account linking.
- Do not log tokens.

### 12.3 OSRM and OpenStreetMap

- Treat route response as external untrusted data.
- Validate response shape, coordinates, distance and duration.
- Use bounded timeouts/retries.
- Never fabricate route distance.
- Do not expose provider credentials if any are used.
- Avoid sending unnecessary personal data to routing services.

### 12.4 OpenWeather

- API key remains server-side.
- Validate provider response and timestamps.
- Apply timeout and caching.
- Expose unavailable/stale state rather than inventing forecast data.
- Weather is informational only.

### 12.5 Groq

- API key remains server-side.
- Set request timeout, token/input limits and rate limits.
- Restrict model IDs to configured allowlist.
- Redact prompts/results from logs where sensitive.
- Do not send unnecessary PII to the model.
- Do not interpret provider output as trusted instructions.
- Fallback only to approved Groq models; otherwise deterministic local fallback or unavailable response.

---

## 13. Secrets and environment configuration

### 13.1 Secret inventory

Potential secrets include:
- PostgreSQL connection string/password.
- Supabase service-role key.
- Supabase JWT/signing configuration if used.
- Razorpay key secret and webhook secret.
- Google OAuth client secret where applicable.
- Groq API key.
- Email provider credentials.
- Token signing keys.
- Encryption keys.
- CI/CD deployment credentials.

### 13.2 Storage rules

- Production secrets live in Render/Supabase or approved secret manager configuration.
- Local secrets live in ignored `.env` files or a secure local secret store.
- Never commit `.env`, private keys, service-role keys, provider secrets or real credentials.
- Commit `.env.example` with variable names and safe placeholders only.
- Never embed secrets in Flutter assets, Android resources, React `VITE_*` variables or source maps.
- Any variable exposed to a browser bundle must be treated as public.
- Do not place secrets in screenshots, logs, demo seed files or documentation examples.

### 13.3 Secret rotation

- Document how to rotate each provider key.
- Support deployment without logging secret values.
- Rotate immediately after suspected exposure.
- Revoke old keys after successful rollout.
- Rotate token signing keys with a planned key-ID/overlap strategy where required.
- Review Git history if a secret was committed; deleting it from the latest file is not sufficient.
- Treat any exposed credential as compromised until revoked.

### 13.4 Configuration validation

At startup:
- Validate required variables exist.
- Validate URL formats and allowed schemes.
- Validate environment mode.
- Fail closed when a critical secret is missing.
- Never print secret values.
- Do not silently use production credentials in local/demo mode or vice versa.

---

## 14. Database security

### 14.1 Connection security

- Use TLS for database connections.
- Keep database connection strings server-side.
- Use separate credentials/environments for development, test, demo and production.
- Restrict database network access where supported.
- Do not expose the Supabase service-role key to clients.

### 14.2 Least privilege

- Application database role should have only required schema/table/sequence permissions.
- Migration role should be separate from runtime role where practical.
- Seed/reset role must be restricted to non-production.
- Reporting queries should not gain unrestricted write privileges.
- Avoid using a Supabase service-role credential for every operation if a narrower database role is feasible.

### 14.3 Row-level security

If clients access any Supabase table directly, RLS must be enabled and tested for every exposed table. Preferred architecture is that business data is accessed through the Go API; do not expose direct table access merely for convenience.

If Supabase Auth/RLS policies coexist with Go API access:
- Document which identity claims are trusted.
- Ensure policies cannot be bypassed through client-controlled metadata.
- Test anonymous, authenticated and service-role access separately.
- Never assume RLS is active because it is available in Supabase.

### 14.4 Integrity constraints

Use PostgreSQL constraints in addition to application validation:
- Foreign keys.
- Unique constraints.
- Check constraints for valid ranges.
- Non-negative stock/amount constraints where appropriate.
- Unique provider event IDs.
- Unique idempotency scope/key.
- Unique active assignment constraints where feasible.
- Unique ledger references for one-time financial effects.

### 14.5 Transactions and locking

Use transactions for:
- Order creation and snapshots.
- Stock reservation/release/consume/restore.
- Payment state transitions.
- Udhaar credit and repayment.
- Delivery request assignment.
- Agent active count changes.
- Cash handover confirmation.
- Commission/earning generation.
- Refund and payout reconciliation.

Test concurrent operations against real PostgreSQL. An in-memory mutex is not sufficient for multiple API instances.

---

## 15. Logging, audit and monitoring

### 15.1 Operational logs

Log:
- Request ID.
- Route template.
- HTTP method/status.
- Duration.
- Actor ID where available.
- Role context.
- Stable error code.
- Provider name/status/duration where applicable.

Do not log:
- Passwords.
- Access or refresh tokens.
- Reset/verification tokens.
- Google ID tokens.
- Razorpay secrets/signatures.
- Groq key or prompt content containing sensitive data.
- Licence document contents.
- Full private signed URLs.
- Full address unless operationally required and redacted.
- Raw audio.
- Complete payment instrument data.

### 15.2 Audit events

Audit at least:
- Super Admin login/security events where appropriate.
- Vendor/Agent approval, rejection, suspension and reactivation.
- Role and account status changes.
- Category/service PIN modifications.
- Pricing and commission changes.
- Refund operations.
- Payout batch creation/review/approval/recording/cancellation.
- Review moderation.
- Cash handover intervention.
- Order/delivery Admin intervention.
- Sensitive assistant actions.
- Changes to security settings.

Audit record should include:
- Actor ID.
- Action code.
- Target entity type and ID.
- Timestamp.
- Request ID.
- Outcome.
- Reason where required.
- Minimal before/after diff for authorized fields.

Never include secrets or full private documents in audit metadata. Audit records should be append-only to normal application roles; corrections should be separate events.

### 15.3 Monitoring and alerts

Monitor:
- Authentication failure spikes.
- Unusual password reset/verification traffic.
- Authorization-denied spikes.
- Repeated idempotency conflicts.
- Payment verification failures.
- Webhook signature failures.
- Stock invariant failures.
- Udhaar limit race/conflict events.
- Duplicate delivery acceptance attempts.
- Unexpected Agent GPS activity outside active delivery.
- Assistant tool validation/authorization failures.
- Provider outages and latency.
- Database connection saturation.
- Background job failures and overdue timers.

Do not alert on or store raw sensitive payloads.

---

## 16. Background jobs and deadline integrity

VendorSaathi has server-enforced deadlines:
- 10-minute Vendor response timeout.
- 10-minute UPI payment window after Vendor acceptance.
- 10-minute delivery request acceptance window.

Security/integrity requirements:
- Deadlines are calculated and persisted by the server.
- Client timers are visual only.
- Jobs must be safe to execute more than once.
- Job workers use least-privilege service identities.
- Jobs re-read current state before acting.
- A stale job must not cancel an order that has already transitioned legitimately.
- Timer processing must be transactionally safe against simultaneous user action.
- Job execution and outcome should be observable.
- Multiple backend instances must not process the same business effect twice.

**Implementation recommendation:** Use a PostgreSQL-backed job/outbox or equivalent durable scheduling mechanism if the repository does not already provide reliable scheduling. Do not rely solely on an in-memory timer in one Go process.

---

## 17. Demo and seed-data security

The demo dataset is database-backed and must use safe fictional data.

Requirements:
- Separate development, test, demo and production environments.
- Demo seed runner is idempotent.
- Demo reset is guarded by environment checks and explicit confirmation.
- Production must reject demo reset/seed destructive operations.
- Use fictional names, addresses, phone numbers, licence numbers and emails.
- Never use real customer or student data.
- Do not commit plaintext demo credentials.
- Store local demo credentials in ignored files or generate them during setup.
- Demo Super Admin must be isolated from production.
- Do not disable authentication/authorization for judging.
- Demo requests must use normal APIs and business rules.
- Do not fake Razorpay payment success.
- Do not fabricate OSRM distance or weather data.
- Keep provider credentials environment-specific.
- Prevent demo storage objects from overwriting production assets.

Refer to `DEMO_DATA.md` for the complete demo personas, seed matrix and walkthroughs.

---

## 18. Mobile application security

For both Flutter Android clients (the Customer app and the shared Vendor & Delivery Agent app):
- Use HTTPS only in production.
- Do not disable certificate validation.
- Keep secrets out of the app bundle.
- Store session secrets in Android Keystore-backed secure storage.
- Do not log personal data, tokens or payment payloads.
- Use platform permission prompts only when the feature needs them.
- Request location only for the Agent active-delivery workflow.
- Do not request background location when the Agent is not actively delivering.
- Handle app background/foreground transitions without extending location collection beyond active delivery.
- Protect private screens from accidental exposure where appropriate.
- Clear local sensitive caches on logout.
- Do not treat local role flags as authorization.
- In the shared app, select the Vendor or Delivery Agent experience from server-authenticated role; keep Vendor and Agent permissions separate and backend-enforced.
- Validate deep links and redirect targets.
- Use a maintained dependency set and review package permissions.

### 18.1 Tap-to-Read

- Disabled by default.
- Must remain separate from AI assistant.
- Must not execute the tapped control.
- Must not interfere with TalkBack.
- Do not automatically speak sensitive values.
- Provide user control to stop speech and adjust rate.
- Use the selected UI language.
- Ensure screen changes and repeated taps do not cause unbounded overlapping speech.

### 18.2 Payment checkout

- Use provider-approved checkout integration.
- Do not store card/UPI credentials.
- Do not log checkout tokens or provider payloads.
- Treat app-return/deep-link callbacks as hints only; backend verification is authoritative.

---

## 19. Admin web security

- Protect Admin routes with authenticated sessions.
- Enforce Super Admin permission on every Admin API.
- Do not put secrets in `VITE_*` variables.
- Use secure cookies/CSRF controls if cookie authentication is used.
- Apply restrictive CSP and security headers.
- Avoid unsafe HTML rendering.
- Validate all form inputs client-side for UX and server-side for security.
- Confirm high-impact actions such as suspension, refunds and payout approval.
- Display server-returned authorization/state errors.
- Do not infer success from optimistic UI alone.
- Do not expose private licence URLs in DOM attributes or analytics.
- Keep public landing page content and protected Admin pages separate.
- Preserve existing landing page code/design while integrating authentication; security work must not require a destructive rebuild.

---

## 20. Dependency and supply-chain security

- Pin or constrain production dependency versions.
- Keep Go modules and Flutter/Node dependencies maintained.
- Review new packages before adding them.
- Prefer official/maintained provider SDKs where appropriate.
- Run dependency vulnerability scans in CI.
- Commit lockfiles for Flutter/Node projects where applicable.
- Avoid unmaintained authentication, cryptography and upload packages.
- Do not copy opaque authentication/cryptographic code from untrusted snippets.
- Review build scripts and post-install scripts.
- Protect GitHub repository secrets and CI permissions.
- Use least-privilege CI tokens.
- Never run untrusted pull-request code with production secrets.

---

## 21. Security testing plan

### 21.1 Authentication tests

- Invalid password does not reveal account existence.
- Unverified account is restricted as specified.
- Expired access token is rejected.
- Invalid issuer/audience/signature token is rejected.
- Refresh token rotates.
- Reused refresh token is detected.
- Logout revokes session.
- Password reset token expires and cannot be reused.
- Password reset revokes prior sessions according to policy.
- Google token with wrong audience/issuer is rejected.
- Google unverified email cannot link accounts.
- Duplicate verified identity does not create a duplicate account.

### 21.2 Authorization tests

- Every role is denied all unrelated role-only endpoints.
- Cross-Customer IDOR attempts fail.
- Cross-Vendor product/order access fails.
- Cross-Agent delivery/location access fails.
- Pending/suspended Vendor cannot accept orders.
- Pending/suspended Agent cannot accept delivery.
- Offline Vendor cannot accept a new order.
- Agent at active cap cannot accept a new request.
- Customer cannot read private Udhaar ledger.
- Customer cannot read Agent GPS.
- Vendor customer list omits email/address/order history.
- Admin APIs reject non-Super Admin identities.

### 21.3 Financial and concurrency tests

- Client-supplied total cannot alter order amount.
- Last-stock concurrent reservations do not oversell.
- Duplicate order request does not create two orders.
- Duplicate payment verification does not double-transition.
- Forged Razorpay signature is rejected.
- Webhook replay is idempotent.
- Wrong amount/currency/provider order is rejected.
- Late payment is reconciled without silently reactivating order.
- Concurrent Udhaar charges cannot exceed limit.
- Duplicate repayment does not double-credit.
- Duplicate delivery accept has exactly one winner.
- Agent active cap remains correct under concurrent assignment.
- Duplicate cash handover/confirmation does not double-record.
- Duplicate earning generation does not create duplicate earnings.
- Payout batch cannot pay the same earning twice.

### 21.4 File and storage tests

- Unsupported MIME type rejected.
- Spoofed file extension rejected.
- Oversized upload rejected.
- Path traversal object key rejected.
- Vendor cannot overwrite another Vendor's image.
- Agent cannot overwrite another Agent's licence.
- Anonymous user cannot read private licence.
- Expired signed URL no longer works.
- Service-role key absent from Flutter/React bundles and source maps.

### 21.5 Assistant security tests

- Model cannot select a tool outside allowlist.
- Model cannot execute SQL/shell/arbitrary URL.
- Tool arguments reject unknown fields.
- Tool cannot access another user's data.
- Sensitive action requires explicit confirmation.
- Confirmation is user/session/action-bound.
- Confirmation replay cannot execute twice.
- Permission is rechecked at confirmation.
- Groq failure does not route to another hosted provider.
- Assistant does not speak private data automatically.
- Raw audio is not persisted by default.
- Tap-to-Read does not trigger underlying actions.

### 21.6 Web/mobile tests

- CSRF test for cookie-authenticated mutations.
- CORS rejects unapproved origins.
- CSP blocks unauthorized script execution.
- XSS payloads render as text.
- Deep links reject unsafe redirect targets.
- Logout clears local sensitive state.
- Location updates stop after active delivery ends.
- Production build contains no secret keys.

---

## 22. Security incident response

### 22.1 Suspected credential exposure

1. Treat the credential as compromised.
2. Identify affected provider/service and scope.
3. Revoke or rotate the credential immediately.
4. Update deployment secret configuration.
5. Redeploy/restart affected services.
6. Inspect logs and Git history for exposure.
7. Determine whether unauthorized access occurred.
8. Record the incident and remediation.
9. Do not paste the exposed secret into issue trackers or chat.

### 22.2 Suspected account compromise

1. Revoke active sessions/refresh-token family.
2. Require password reset or identity recovery.
3. Review recent privileged actions.
4. Review changes to email, role, profile and payout-related data.
5. Preserve relevant audit evidence.
6. Notify affected parties according to approved policy.
7. Restore account access only after identity verification.

### 22.3 Payment integrity incident

1. Disable unsafe payment state transitions if necessary.
2. Preserve provider event IDs and redacted evidence.
3. Reconcile provider records against internal orders.
4. Prevent duplicate refunds/charges.
5. Keep affected orders in an explicit pending/review state.
6. Record Admin intervention in audit logs.
7. Never manually mark payment successful without authoritative evidence.

### 22.4 Data exposure incident

1. Restrict affected endpoint/bucket immediately.
2. Revoke exposed signed URLs/keys where possible.
3. Determine affected records and roles.
4. Preserve minimal evidence.
5. Remove public access or fix policy.
6. Rotate exposed credentials.
7. Follow the approved notification/legal process.
8. Add regression tests for the vulnerability.

---

## 23. Production security release gate

Do not release production until all required checks pass.

### Identity and access
- [ ] Passwords securely hashed.
- [ ] Google tokens verified server-side.
- [ ] Email verification/reset tokens are one-time and hashed at rest.
- [ ] Access/refresh token lifecycle documented and tested.
- [ ] Super Admin cannot be created through public registration.
- [ ] Role and ownership checks exist on every protected route, including Vendor/Agent separation in the shared app.
- [ ] Suspended accounts are denied.

### Data privacy
- [ ] Vendor customer list returns only permitted fields.
- [ ] Customer Udhaar endpoint exposes balance only.
- [ ] Agent GPS is private and latest-only.
- [ ] Licence documents are private.
- [ ] Sensitive logs are redacted.
- [ ] Retention policies are documented.

### Financial integrity
- [ ] Server calculates all money values.
- [ ] Stock reservation is transactional.
- [ ] UPI begins only after Vendor acceptance.
- [ ] Razorpay signature/payment verification is server-side.
- [ ] Webhooks are idempotent.
- [ ] Udhaar is transactional and append-only.
- [ ] Delivery assignment is atomic.
- [ ] Earnings and commission reconcile.
- [ ] Cash handover is idempotent.

### Application and infrastructure
- [ ] HTTPS enforced.
- [ ] CORS allowlist configured.
- [ ] CSRF protection configured where required.
- [ ] Security headers configured.
- [ ] Rate limits active.
- [ ] Secrets are not in source or client bundles.
- [ ] Database least privilege configured.
- [ ] Storage policies tested.
- [ ] CI dependency checks active.
- [ ] Backups and restore process tested.
- [ ] Incident contacts and credential rotation steps documented.

### Assistant
- [ ] Groq-only provider policy enforced.
- [ ] Model/tool allowlists enforced.
- [ ] Assistant tools reuse normal authorization.
- [ ] Sensitive actions require explicit confirmation.
- [ ] No raw audio retained by default.
- [ ] No private data spoken automatically.
- [ ] Tap-to-Read is separate and non-actioning.

---

## 24. OpenCode implementation instructions

OpenCode must:

1. Read `PRD.md`, `ARCHITECTURE.md`, `DATABASE.md`, `API_SPECIFICATION.md` and `INTEGRATIONS.md` before implementing security controls.
2. Inspect the existing repository's auth flow, route middleware, database roles, Supabase policies, storage buckets and client token storage.
3. Create a security gap assessment before rewriting any existing implementation.
4. Preserve working authentication and existing project structure unless a demonstrated security defect requires change.
5. Implement shared authentication and authorization middleware before protected feature endpoints.
6. Use centralized ownership checks or domain-specific authorization services; avoid duplicated inconsistent checks.
7. Use explicit DTOs and response allowlists.
8. Implement idempotency and transaction safety for critical state changes.
9. Keep all provider secrets on the backend.
10. Verify Razorpay server-side and validate webhooks.
11. Keep Agent licence documents private.
12. Enforce latest-only Agent GPS storage.
13. Keep the assistant tool registry allowlisted and role-aware.
14. Add security tests alongside every protected endpoint.
15. Run tests against real PostgreSQL for concurrency-sensitive logic.
16. Add automated secret scanning and dependency checks to CI.
17. Document all unresolved security decisions; do not silently guess.
18. Do not disable security checks to make demo flows easier.
19. Do not use production credentials in demo/test environments.
20. Update this document when a security-relevant architecture or contract changes.

---

## 25. Deferred security decisions

The following must be resolved before production or before the relevant feature is enabled:

- Exact access-token lifetime and refresh-token lifetime.
- Browser session/cookie strategy and CSRF implementation.
- Email provider and verification/reset delivery configuration.
- Exact password policy and Argon2id parameters.
- Exact Agent GPS cleanup time after an active delivery ends.
- Exact retention duration for assistant text and session metadata.
- Exact retention duration for audit and provider event records.
- Whether Tap-to-Read preference syncs across devices or stays local.
- File size limits and any malware-scanning service availability.
- Admin step-up authentication requirements.
- Legal retention/deletion requirements for financial and identity records.
- Database network restrictions and production backup/restore configuration.

A deferred decision is not permission to skip the security control. Use a conservative fail-closed behaviour until the owner approves the final setting.

---

## 26. Related documents

- `PRD.md` — product scope and acceptance criteria.
- `IMPLEMENTATION_PLAN.md` — build phases and release gates.
- `ARCHITECTURE.md` — system boundaries and component responsibilities.
- `DATABASE.md` — schema, constraints and transaction model.
- `API_SPECIFICATION.md` — endpoint-level authorization and request/response contracts.
- `UI_UX_GUIDELINES.md` — safe client behaviour and accessibility.
- `INTEGRATIONS.md` — provider-specific security and adapter behaviour.
- `VOICE_ASSISTANT.md` — voice, Groq model routing and tool execution.
- `TESTING.md` — security and concurrency test plan.
- `DEPLOYMENT.md` — environment, secrets and production deployment.
- `DOCKER.md` — local container and service configuration.
- `IMAGE.md` — supplied asset inventory and storage workflow.
- `DEMO_DATA.md` — fictional seed data and demo isolation.
- `AGENTS.md` — OpenCode operating rules.

**Final rule:** Security is enforced by the backend and database, not by client visibility or model instructions. Every sensitive operation must be authenticated, authorized, ownership-checked, state-validated, transaction-safe where necessary, idempotent where retryable, and auditable.
