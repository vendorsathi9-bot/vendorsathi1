# VendorSaathi — Testing Strategy & Quality Assurance Specification

**Document:** `TESTING.md`  
**Product:** VendorSaathi  
**Status:** Implementation and release test specification  
**Source baseline:** VendorSaathi PRD v2.1 (29 November 2026)  
**Audience:** OpenCode, Flutter engineers, Go backend engineers, React engineers, QA and release reviewers

---

## 1. Purpose

This document defines the testing strategy for VendorSaathi across the two Flutter Android applications (the Customer App and the shared Vendor & Delivery Agent App), React/Vite Admin Dashboard, Go backend, PostgreSQL database, integrations, accessibility features, AI Voice Assistant and end-to-end business workflows.

The objective is to verify that the complete agreed product works correctly and safely—not merely that individual screens render or that code compiles.

Testing must prove:

- Business rules are implemented consistently.
- Role boundaries and resource ownership are enforced.
- Financial, stock, order, Udhaar and delivery records reconcile.
- Concurrent requests cannot create duplicate or conflicting outcomes.
- Integrations fail safely.
- The English, Kannada and Hindi interfaces are complete.
- Tap-to-Read works independently from the AI Voice Assistant.
- The Groq-only assistant follows its model-routing, confirmation and security rules.
- The complete product passes end-to-end acceptance before release.

This is a demonstration project, but the implementation must not teach unsafe payment, authorization, concurrency or data-handling practices.

## 2. Testing principles

### 2.1 Source-of-truth hierarchy

1. `PRD.md` and the owner-approved PRD v2.1 define product behaviour.
2. The detailed subsystem documents define implementation-level checks within their scope.
3. The implementation and test code must not silently redefine product rules.
4. Where a detail is deferred, test the confirmed invariant and record the unresolved implementation detail. Do not invent a product requirement.

### 2.2 Test pyramid

Use a layered strategy:

1. **Static checks:** formatting, linting, type checks, dependency checks and secret scanning.
2. **Unit tests:** isolated domain rules, validators, reducers, calculations and state machines.
3. **Component/widget tests:** Flutter widgets and React components.
4. **Integration tests:** Go services, PostgreSQL transactions, storage and external API adapters.
5. **Concurrency tests:** simultaneous requests and idempotency.
6. **Contract/API tests:** request/response schemas, authorization and error contracts.
7. **End-to-end tests:** complete customer/vendor/agent/admin workflows.
8. **Device and usability tests:** Android permission, STT/TTS, localization, accessibility and responsive behaviour.
9. **Security tests:** authorization bypass, data isolation, injection and secret exposure.
10. **Release validation:** migrations, deployment configuration, environment separation, recovery and final acceptance.

Do not rely on UI tests alone for financial or state-transition correctness. Critical business rules must be tested at the Go/domain and database layers.

### 2.3 Test environment isolation

Maintain separate environments for:

- Local development.
- Automated test/CI.
- Demonstration/judging.
- Production-like deployment validation, if used.

Never run destructive tests against the demonstration or production database. Test payment integrations in Razorpay Test Mode only. Use test credentials and synthetic personal data.

### 2.4 Deterministic tests

- Use fixed clocks or injectable clock abstractions for timer tests.
- Use deterministic IDs/fixtures where appropriate.
- Mock external providers in unit tests.
- Use controlled integration credentials for provider contract tests.
- Avoid depending on real provider availability for every CI run.
- Keep a smaller scheduled smoke suite that exercises live sandbox integrations.
- Reset test state safely between independent test cases.
- Make test failures reproducible from logs and correlation IDs.

---

## 3. Scope and exclusions

### 3.1 In-scope test surfaces

| Surface | Test responsibility |
|---|---|
| Customer Flutter app | Registration, discovery, cart, checkout, payment selection, order status, review and localization |
| Shared Vendor/Delivery Agent Flutter app | Role-specific navigation, vendor operations, agent operations, permissions and state handling |
| Admin React/Vite dashboard | Login, protected routes, approvals, operational controls, finance, audit and localization |
| Go backend | Business rules, API validation, authentication, authorization, transactions, timers and integrations |
| PostgreSQL/Supabase | Constraints, migrations, transactions, indexes, isolation and data reconciliation |
| Supabase Storage | Upload validation, object privacy, access and lifecycle |
| Razorpay Test Mode | Order creation, payment verification, webhook handling and failure paths |
| OSRM/OSM | Road-distance and routing behaviour, retries and failure handling |
| OpenWeather | Current/forecast data where supported, freshness and error state |
| Google OAuth | Authentication flow and account linkage |
| Groq | Model eligibility, routing, fallback, tool security and benchmark quality |
| Android STT/TTS | Permissions, Kannada/English/code-mixed recognition and TTS fallback |
| Tap-to-Read | UI speech, selected language, sensitive-content protection and compatibility |

### 3.2 Out-of-scope tests

Do not create tests that imply excluded product features are required. In particular, do not test for:

- AI demand forecasting or predictive recommendations.
- Dynamic pricing recommendations.
- Loyalty points, rewards or coupons.
- GST calculation or tax invoicing.
- Split tender.
- Customer-facing live delivery tracking or ETA.
- Automated delivery-agent bank payouts.
- Automated marketplace split settlement.
- Offline-first business mutations.
- Push, SMS or general email notifications.
- PDF/Excel report exports.
- Vendor-created categories.
- Multiple product images or per-variant stock.
- A separate Vendor app, a separate Delivery Agent app, or a third Android app.

Transactional email delivery for verification/reset links is a required integration concern, but it is not a general notification channel.

---

## 4. Requirements traceability

Every test must map to one or more requirement IDs, acceptance criteria, business rules or subsystem requirements.

Maintain a traceability file or test management index with:

| Field | Description |
|---|---|
| Requirement ID | PRD acceptance criterion or stable requirement reference |
| Test ID | Unique test identifier |
| Test level | Unit, integration, API, UI, E2E, security, device |
| Preconditions | Required users, records, state and configuration |
| Test data | Fixture/seed references |
| Steps | Reproducible execution steps |
| Expected result | Observable expected outcome |
| Actual result | Recorded result |
| Status | Pass, fail, blocked, not run |
| Evidence | Logs, screenshots, API output or report |
| Defect reference | Issue identifier if failed |

No major requirement may be marked complete without mapped verification.

---

## 5. Environments, tools and test data

### 5.1 Environment requirements

| Environment | Purpose | Data rules |
|---|---|---|
| Local | Developer feedback | Synthetic/local records |
| CI | Repeatable automated tests | Disposable database and mocked services |
| Demo | Judging walkthrough | Curated demo seed data; no destructive automated suite |
| Staging/pre-release | Deployment validation | Synthetic data and sandbox credentials |
| Production | Real operation if enabled later | No automated destructive test execution |

### 5.2 Test data

Use synthetic users and businesses. Test fixtures should include:

- Customer accounts in active and restricted states.
- Vendor applications pending, approved and rejected.
- Delivery-agent applications pending, approved and rejected.
- Vendors online and offline.
- Vendors with Delivery and Pickup enabled independently.
- Products available, out of stock, unavailable and soft-deleted.
- Products with supported variants.
- Customers with and without approved Udhaar relationships.
- Orders at each valid state and selected invalid transition states.
- Payments in pending, verified, failed, expired and refunded states as supported.
- Delivery requests pending, accepted, expired, failed and completed.
- Agent records at and below active-delivery limits.
- Service PIN codes enabled and disabled.
- Reviews eligible and ineligible for submission.
- Audit events for sensitive admin operations.

The full judging dataset is specified in `DEMO_DATA.md`. Automated tests should use smaller purpose-built fixtures rather than relying on the entire demo dataset.

### 5.3 Clock and timer testing

Inject a controllable clock into Go services that implement:

- Vendor response timeout: 10 minutes.
- UPI payment timeout: 10 minutes after vendor acceptance.
- Delivery-agent request acceptance timeout: 10 minutes.

Test before expiry, exactly at expiry and after expiry. Confirm that only one transition wins when a user action and timer event occur concurrently.

---

## 6. Static analysis and build gates

Run relevant checks on every pull request and before release.

### 6.1 Go backend

Minimum checks:

```bash
gofmt -w .
go vet ./...
go test ./...
go test -race ./...
go build ./...
```

If the repository has lint configuration, run the configured Go linter. Do not add a new linter without aligning with repository conventions.

Check:

- No ignored errors in critical paths.
- No unsafe global mutable state for request-specific data.
- Context cancellation is propagated.
- Database transactions are closed/committed/rolled back correctly.
- No SQL string concatenation with untrusted values.
- No secrets in source or test fixtures.

### 6.2 Flutter

Minimum checks:

```bash
dart format --output=none --set-exit-if-changed .
flutter analyze
flutter test
```

Also run Android release build validation in each Flutter project using its configured flavour/build mode.

Check:

- No analyzer errors.
- No accidental debug-only behaviour in release.
- Permission declarations are correct.
- Lifecycle listeners are disposed.
- No duplicate network submission from widget rebuilds.
- No hardcoded user-facing strings outside the localization system.

### 6.3 React/Vite Admin

Minimum checks:

```bash
npm run lint
npm run typecheck
npm test
npm run build
```

Only run scripts that actually exist in the repository; OpenCode must inspect `package.json` and configure missing scripts consistently rather than assuming these commands already exist.

Check:

- TypeScript errors.
- Protected-route enforcement.
- No secrets in browser bundles.
- No mock production data arrays.
- All visible text is localized.
- Existing landing-page functionality and design are preserved.

### 6.4 Dependency and secret checks

- Scan dependencies for known vulnerabilities using the project's selected tooling.
- Scan Git history/current changes for secrets.
- Check that `.env`, service-role keys, Groq keys, Razorpay secrets and OAuth client secrets are not committed.
- Verify generated build assets do not contain backend secrets.
- Review dependency licence/security notices as part of release review.

---

## 7. Unit testing

Unit tests should be fast, isolated and deterministic.

### 7.1 Go domain unit tests

Cover:

- Registration and account-state validation.
- Role and permission evaluation.
- Vendor approval rules.
- Delivery-agent approval rules.
- Vendor Online/Offline behaviour.
- Independent Delivery/Pickup toggles.
- Product validation.
- Variant validation.
- Product availability.
- Stock reservation/release/consumption.
- Single-vendor cart validation.
- Delivery and pickup fee rules.
- Commission calculation and configured basis.
- Agent earning calculation.
- Udhaar approval and limit enforcement.
- Udhaar ledger balance.
- Order state transitions.
- Payment state transitions.
- Cancellation eligibility.
- Vendor timeout.
- UPI payment timeout.
- Delivery request expiry.
- Agent active-delivery cap.
- Review eligibility.
- Report aggregation.
- Audit record creation.
- Assistant tool policy and confirmation.
- Date/time and currency rounding rules.

### 7.2 Calculation tests

All financial calculations must have explicit test vectors and documented rounding rules.

#### Customer delivery fee

PRD rule:

`customer delivery fee = OSRM road distance × configured customer per-km rate`

Test:

- Zero-distance or invalid distance handling.
- Positive route distance.
- Decimal route distance.
- Configured rate changes.
- OSRM unavailable.
- No straight-line or fabricated fallback distance.
- Correct rounding according to the financial specification.

#### Agent earnings

PRD rule:

`agent earning = max(configured minimum pay, OSRM road distance × configured agent per-km rate)`

Test:

- Distance component below minimum.
- Distance component equal to minimum.
- Distance component above minimum.
- Different configured rates.
- Invalid/unavailable route distance.
- No fabricated road distance.

#### Commission

Test:

- Correct configured commission basis.
- Correct percentage.
- Snapshot behaviour when configuration changes after an order.
- Rounding.
- Refund/reversal effects where supported.
- Report reconciliation.

Do not assume the commission basis is order subtotal, delivery fee or another amount unless the approved financial specification defines it.

#### Udhaar

Test:

- Initial balance.
- Credit limit.
- Approved customer.
- Unapproved customer.
- Order within limit.
- Order exactly at limit.
- Order exceeding limit.
- Cash repayment.
- UPI repayment.
- Duplicate repayment request.
- Reversal/correction where supported.
- Balance matches ledger sum.

### 7.3 Flutter unit tests

Cover:

- Riverpod state transitions.
- Authentication state changes.
- Role-specific route guards in the shared Vendor & Delivery Agent app.
- Cart state and single-vendor restriction.
- Checkout validation.
- Form validators.
- Loading/error/empty states.
- Language selection persistence.
- Language change without logout.
- Tap-to-Read enable/disable and speech lifecycle.
- Voice assistant state machine.
- STT/TTS service wrappers.
- Confirmation UI state.
- Request retry and duplicate prevention.

### 7.4 React unit tests

Cover:

- Protected route decisions.
- Admin session expiry handling.
- Form validation.
- Table filters/sorting/pagination.
- Approval/rejection action state.
- Confirmation dialogs.
- Audit detail presentation.
- Localization selection.
- Error/empty/loading states.
- Chart rendering from API-backed data.

---

## 8. Database and transaction integration tests

Use a real disposable PostgreSQL database for transaction and constraint tests. Mocking the database is not sufficient for concurrency-sensitive behaviour.

### 8.1 Migration tests

- Apply all migrations to an empty database.
- Apply migrations to a database with the previous supported schema version.
- Verify migration order and checksums according to the migration runner.
- Verify rollback strategy where rollback scripts are provided.
- Verify indexes, foreign keys, unique constraints and check constraints.
- Verify seed scripts are idempotent.
- Verify test reset scripts cannot target protected environments.

### 8.2 Transaction tests

Test:

- Stock reservation at vendor acceptance.
- Stock release on eligible rejection/cancellation.
- Stock consumption after successful fulfilment.
- Stock restoration after failed delivery returned to vendor.
- Udhaar ledger posting and balance consistency.
- Payment status updates and order status transitions.
- Agent assignment.
- Agent earnings creation.
- Cash handover confirmation.
- Commission snapshot.
- Refund/reversal records where supported.

### 8.3 Invariant checks

After each transaction test, assert:

- No negative stock unless explicitly allowed by a documented rule.
- No duplicate stock reservation/release/consumption.
- No order with multiple active delivery assignments.
- No duplicate payment capture/verification result.
- No duplicate ledger posting for the same logical event.
- No Udhaar balance that disagrees with ledger entries.
- No duplicate agent earning for the same completed delivery.
- No invalid order/payment state combination.
- No cross-vendor foreign-key relationship.
- No orphaned pending confirmation that can still execute after expiry/deletion.

### 8.4 Isolation and locking

Test concurrent updates under the selected PostgreSQL isolation/locking strategy. Verify that the result remains correct under simultaneous requests, not merely in sequential tests.

---

## 9. API and contract testing

### 9.1 General API checks

For every endpoint, test:

- Valid request.
- Missing required fields.
- Null values where prohibited.
- Wrong types.
- Invalid enum values.
- Excessive string/array sizes.
- Unknown fields where strict validation is required.
- Malformed JSON.
- Unauthenticated request.
- Expired token.
- Insufficient role.
- Resource not found.
- Resource owned by another user/vendor.
- Business-state conflict.
- Rate limit.
- Database/provider failure.
- Correct error envelope and HTTP status.

### 9.2 Authentication and identity

Test:

- Email/password registration.
- Email verification.
- Login.
- Password reset request and completion.
- Google sign-in.
- Invalid OAuth token.
- Account linking rules.
- Session expiry and refresh.
- Logout/revocation.
- Restricted, pending and rejected account behaviour.
- Super Admin protected login and dashboard routes.

Do not expose whether an arbitrary email address belongs to an account through overly specific public error messages.

### 9.3 Customer APIs

Test:

- Profile retrieval/update.
- Saved address handling.
- PIN-code validation.
- Unsupported PIN code cannot proceed to delivery checkout.
- Vendor discovery.
- Product/vendor search.
- OSRM nearest-first ordering.
- Single-vendor cart restriction.
- Product availability revalidation at checkout.
- Order placement.
- Payment selection.
- Order status retrieval.
- Review eligibility and submission.

### 9.4 Vendor APIs

Test:

- Vendor application submission.
- Approval/rejection state.
- Product CRUD.
- Single product image association.
- Variant handling.
- Stock update.
- Product availability.
- Online/Offline state.
- Delivery toggle.
- Pickup toggle.
- Order list and detail.
- Accept/reject valid order.
- Invalid order transition.
- Mark preparing/ready.
- Pickup completion.
- Udhaar customer approval and limit.
- Udhaar balance and repayment.
- Historical report retrieval.

### 9.5 Delivery-agent APIs

Test:

- Agent application submission.
- Licence upload and access controls.
- Approval/rejection.
- Available/Unavailable toggle.
- Eligible request visibility.
- Request acceptance.
- Atomic first-agent-wins.
- Active-delivery limit.
- Mark Picked Up.
- Mark Delivered.
- Mark Failed.
- Return-to-vendor/stock reconciliation path.
- Cash collection/handover state.
- Latest GPS update during active delivery.
- Rejection of unauthorized/background location updates.

### 9.6 Admin APIs

Test:

- Super Admin authentication and authorization.
- Vendor approval/rejection.
- Agent approval/rejection.
- Category management.
- Service PIN-code management.
- Pricing configuration.
- Commission configuration.
- Refund handling.
- Agent payout records.
- Review moderation.
- Reports.
- Audit records with actor/time/before/after values.

### 9.7 Assistant APIs

Test session creation, message submission, pending action confirmation/rejection and status endpoints according to `VOICE_ASSISTANT.md`.

---

## 10. Business workflow and state-machine testing

### 10.1 Vendor application lifecycle

Test:

1. New vendor submits application.
2. Application remains pending.
3. Pending vendor cannot perform approved vendor operations.
4. Super Admin approves.
5. Vendor gains permitted access.
6. Super Admin rejects.
7. Rejected vendor cannot perform approved vendor operations.
8. Audit record captures actor, time and decision.

### 10.2 Delivery-agent application lifecycle

Test:

1. Agent submits required profile and licence document.
2. Application remains pending.
3. Pending agent cannot accept delivery requests.
4. Super Admin reviews document and approves.
5. Agent becomes eligible subject to availability and active-delivery cap.
6. Rejection blocks delivery operations.
7. Private licence document remains inaccessible to unauthorized roles.

### 10.3 Vendor availability

Test:

- Online vendor can receive eligible new orders.
- Offline vendor remains discoverable.
- Offline vendor cannot accept new orders.
- Existing accepted orders remain manageable according to their state.
- Delivery and Pickup toggles are independent.
- Vendor can offer Delivery only.
- Vendor can offer Pickup only.
- Vendor can offer both.
- Vendor cannot offer neither if product rules disallow that configuration; confirm against the implemented product validation.

### 10.4 Single-vendor cart

Test:

- Add products from one vendor.
- Add another product from the same vendor.
- Attempt to add product from another vendor.
- Verify the cart follows the approved single-vendor rule and does not silently mix vendors.
- Verify checkout revalidates product availability and vendor fulfilment options.
- Verify cart totals and fee calculations.

### 10.5 Order lifecycle

Cover the valid states and transitions defined in the order state model.

Test at minimum:

- Order placed.
- Vendor accepts within 10 minutes.
- Vendor rejects.
- Vendor response timeout.
- UPI payment pending after acceptance.
- UPI payment success after server verification.
- UPI payment failure.
- UPI payment timeout after 10 minutes.
- Cash order.
- Udhaar order.
- Preparing.
- Ready.
- Pickup completed by vendor marking Picked Up.
- Delivery request created only after Ready.
- Agent accepts.
- Agent marks Picked Up.
- Agent marks Delivered.
- Agent marks Failed and returns order to vendor.
- Customer cancellation before vendor acceptance.
- Customer cancellation request after acceptance before preparation, requiring vendor approval.
- Customer cancellation disabled after preparation starts.
- Customer cannot cancel through customer app after dispatch/active delivery.

For every invalid transition, assert that the backend rejects it and leaves the database unchanged.

### 10.6 Payment lifecycle

Test:

- Razorpay order is created only at the correct point in the order lifecycle.
- UPI payment is not initiated before vendor acceptance.
- Customer receives 10-minute payment window after vendor acceptance.
- Payment is marked Paid only after server-side Razorpay verification.
- Client-side success callback alone cannot mark payment paid.
- Webhook signature verification.
- Duplicate webhook delivery.
- Out-of-order webhook events.
- Invalid signature.
- Payment amount mismatch.
- Currency mismatch.
- Payment tied to wrong order.
- Timeout and cancellation.
- Refund record and status where supported.
- Cash and Udhaar do not wait for online payment.

Do not use a successful client redirect as proof of payment.

### 10.7 Stock lifecycle

Test:

- Stock is reserved atomically at vendor acceptance.
- Rejected/cancelled order releases reservation under the valid rules.
- Successful pickup/delivery consumes reserved stock exactly once.
- Failed delivery returned to vendor restores stock.
- Duplicate events do not double-release or double-consume.
- Concurrent orders cannot oversell the same stock quantity.
- Out-of-stock product cannot be accepted for fulfilment.
- Product availability is rechecked at the correct transaction boundary.

### 10.8 Udhaar lifecycle

Test:

- Vendor approves customer.
- Vendor sets a credit limit.
- Customer cannot place Udhaar order before approval.
- Customer cannot exceed credit limit.
- Balance shown to customer/vendor follows the product's intended visibility.
- Ledger postings are append-only or corrected through explicit compensating entries according to the database design.
- Cash repayment updates ledger and balance.
- UPI repayment updates only after valid payment verification.
- Duplicate repayment cannot reduce outstanding balance twice.
- Admin/vendor reports reconcile to ledger.

### 10.9 Delivery lifecycle

Test:

- Delivery request created only after vendor marks order Ready.
- Only approved, Available agents under active-delivery limit receive eligible requests.
- Request expires after 10 minutes.
- First successful acceptance wins atomically.
- Other agents cannot accept after assignment.
- Agent cancellation returns request to pool immediately.
- Active-delivery limit is enforced under concurrency.
- Agent marks Picked Up.
- Agent marks Delivered.
- Agent marks Failed and returns order to vendor.
- Failed delivery restores stock and reconciles financial records.
- Customer-facing app shows status, not a live map/ETA.
- GPS is updated every 30 seconds during active delivery.
- Only latest location is retained; no route history after delivery.
- No background location collection outside active delivery.

### 10.10 Cash handover

Test:

- Cash collected from customer is represented in the correct state.
- Agent records handover.
- Vendor confirms receipt.
- Duplicate handover confirmation is idempotent.
- Agent cannot claim handover for another vendor/order.
- Pending/disputed handover remains visible to authorized operations.
- Financial reconciliation distinguishes customer cash collection from vendor receipt.

---

## 11. Concurrency and idempotency testing

Concurrency tests are mandatory for business-critical workflows.

### 11.1 Two agents accepting one delivery request

Test with two or more concurrent agents:

1. Create one eligible delivery request.
2. Submit acceptance requests simultaneously.
3. Verify exactly one assignment succeeds.
4. Verify all other attempts receive a conflict/already-assigned response.
5. Verify one active assignment exists in the database.
6. Verify only the winning agent's active-delivery count changes.

Repeat under race detector and database transaction tests.

### 11.2 Duplicate payment webhooks

- Submit the same valid webhook repeatedly.
- Submit duplicate events concurrently.
- Submit different event types for the same payment in varying order.
- Verify one logical payment outcome and no duplicate ledger/order side effects.
- Verify idempotency record is persisted.

### 11.3 Simultaneous stock/order updates

- Two customers attempt to order the final available quantity.
- Two vendor actions attempt to modify the same order.
- A timeout worker and vendor response arrive concurrently.
- A cancellation and preparation action arrive concurrently.
- Verify exactly one valid state transition commits.

Implementation status (PLAN-2.5): the fresh-database integration test in `backend/internal/integration` now races two reserve operations for the final unit, verifies exactly one winner, verifies a failed multi-line acceptance rolls back completely, and verifies idempotent release/consume retries. The test is repeated against a disposable database to catch ordering flakiness. Delivery assignment, payment webhook and timer races remain covered by their own later slices.

### 11.4 Timer races

Test:

- Vendor accepts just before 10-minute deadline.
- Vendor accepts at the deadline boundary.
- Vendor accepts after timeout transition.
- UPI payment completes just before deadline.
- UPI webhook arrives at/after timeout.
- Agent accepts just before request expiry.
- Agent accepts at/after expiry.

Define and test a single deterministic winner using database time/transaction ordering and conditional state transitions.

### 11.5 Idempotency matrix

| Operation | Required behaviour |
|---|---|
| Payment webhook | Duplicate event must not duplicate payment/financial side effects |
| Stock reserve | Same logical reservation cannot be applied twice |
| Stock release | Same logical release cannot be applied twice |
| Stock consume | Same logical consumption cannot be applied twice |
| Agent assignment | One request has at most one active winning assignment |
| Udhaar repayment | Duplicate request cannot post twice |
| Agent earning | One completed delivery creates one earning record |
| Assistant tool execution | Repeated action key cannot execute a mutation twice |
| Admin refund action | Duplicate request must not issue duplicate refund side effects |

---

## 12. Integration testing

### 12.1 Razorpay Test Mode

Use sandbox/test credentials.

Test:

- Test order creation.
- Correct amount/currency/order reference.
- Client checkout flow.
- Server-side payment verification.
- Webhook signature verification.
- Duplicate/out-of-order webhook handling.
- Failed/cancelled payment.
- Timeout.
- Refund flow where included.
- Provider timeout and unavailable state.
- No secret leakage.

Do not activate live payments as part of the demonstration test plan.

### 12.2 Supabase Database

Test:

- Connection and pool behaviour.
- Migration application.
- Transactions.
- Foreign-key constraints.
- Unique constraints.
- RLS policies if enabled.
- Service-role access remains backend-only.
- No browser/mobile client has privileged database credentials.
- Connection loss and recovery.

### 12.3 Supabase Storage

Test:

- Product image upload.
- Agent licence image/PDF upload.
- MIME-type validation.
- File-size validation.
- Invalid extension/content mismatch.
- Private licence access.
- Unauthorized object read/write.
- Signed URL expiry if used.
- Object key persistence in PostgreSQL.
- Delete/replacement lifecycle.
- No local filesystem path is used as a production image URL.

Implementation status (PLAN-2.6): Go unit tests cover WebP VP8/VP8L/VP8X and JPEG/PNG header dimension decoding; manifest validation for filename allowlist, class prefixes, dimensions, size, checksum and key safety; fail-closed and idempotent asset sync using in-memory adapters; Supabase path/upsert behaviour with a local test server; and refusal to build public URLs for private keys, parent segments, absolute paths and unconfigured resolvers. The fresh-database integration test verifies idempotent `storage_assets` metadata persistence and a public `image_url` derived from a server-issued key, plus rejection of a traversal `image_key`. Live bucket byte-content upload and signed licence download remain untested because no provider credentials are configured.

### 12.4 Google OAuth

Test:

- Successful sign-in.
- Invalid token.
- Wrong audience/issuer.
- Expired token.
- Email/account linkage.
- Existing password account conflict.
- User cancellation.
- Network failure.
- Redirect URI mismatch.

### 12.5 OSRM and OpenStreetMap

Test:

- Valid route and road distance.
- Multiple vendor sorting by OSRM road distance.
- Route unavailable.
- Timeout.
- Malformed response.
- Invalid coordinates.
- Retry behaviour.
- Failure state after retry exhaustion.
- Manual delivery continuation where permitted.
- Delivery fee/agent earning must not use fabricated distance.
- OSM map display failure does not corrupt order state.

### 12.6 OpenWeather

Test:

- Current conditions where supported by configured plan.
- Hourly/7-day forecast where supported by configured plan.
- API key invalid.
- Quota exceeded.
- Timeout.
- Stale data.
- Missing fields.
- Clear unavailable/error state.
- Data freshness display.
- No weather-based recommendations.

### 12.7 Groq

Test:

- Valid key.
- Invalid key.
- Primary model available.
- Primary model rate limited.
- Primary model unavailable.
- Approved fallback available.
- All approved models unavailable.
- Invalid model response.
- Invalid structured tool arguments.
- No fallback to another provider.
- No silent paid inference.
- API key never reaches client.
- Model catalogue presence is not treated as proof of account eligibility.

---

## 13. Flutter UI and device testing

### 13.1 General UI states

For every important screen, verify:

- Initial loading.
- Success.
- Empty.
- Error.
- Retry.
- Offline/unavailable.
- Form validation.
- Disabled state.
- Permission denied.
- Session expired.
- Role restricted.
- Long content and small screen layout.

### 13.2 Role navigation

Test the Customer app and the shared Vendor & Delivery Agent app separately, including role-based experience selection in the shared app:

- Customer cannot open vendor/agent/admin routes.
- Vendor cannot open customer-only account data or another vendor's data.
- Delivery Agent cannot open vendor management routes.
- Admin access is not exposed in the Customer App or the shared Vendor & Delivery Agent App unless explicitly included.
- Role change/session change resets the navigation and cached state.
- Back navigation does not bypass route guards.

### 13.3 Forms

Test:

- Required fields.
- Optional fields.
- Invalid email/phone.
- Password requirements.
- Numeric bounds.
- Currency/quantity formatting.
- Image/document validation.
- Duplicate submission.
- Keyboard overlap.
- Focus order.
- Error text localization.

### 13.4 Android device matrix

Test on a practical set of Android versions and device classes:

- A lower-memory device.
- A mid-range device.
- A recent Android device.
- Different screen sizes and densities.
- At least one device with Kannada language/TTS availability.
- At least one device where Kannada TTS is unavailable or not installed, if available for testing.

Record device model, Android version, app build and locale for each failure.

---

## 14. Localization testing

The complete interface must support:

- English.
- Kannada.
- Hindi.

### 14.1 Language selection

Test:

- English is preselected on first launch.
- User can select Kannada.
- User can select Hindi.
- Selection persists across app restart.
- User can change language in Settings/Profile without logout.
- Language change applies across the application.
- Admin dashboard localization works independently according to its session/preferences.
- Language selection does not corrupt data or change business values.

### 14.2 Translation completeness

Audit every release-critical user-facing string in:

- Customer experience.
- Vendor experience.
- Delivery Agent experience.
- Admin dashboard.
- Validation messages.
- Empty/error/loading states.
- Confirmation dialogs.
- Status labels.
- Accessibility labels.
- Tap-to-Read labels.
- Assistant UI controls and static error states.

No untranslated developer keys or accidental mixed-language labels may remain in release-critical screens.

### 14.3 Formatting

Test:

- Currency formatting.
- Dates and times.
- Numbers and quantities.
- Long Kannada/Hindi strings.
- Text expansion and wrapping.
- Product/vendor names remain unchanged where they are user-entered content.
- No clipped buttons or overlapping controls.
- Font rendering on supported Android devices and web browsers.

---

## 15. Accessibility and Tap-to-Read testing

Tap-to-Read is a separate accessibility feature, not the conversational AI assistant.

### 15.1 Functional tests

- Disabled by default.
- User can enable it.
- User can disable it at any time.
- Tapping supported interactive controls speaks the appropriate accessible label/content.
- Tapping supported content items speaks the appropriate content.
- Speech uses the selected UI language where the platform supports it.
- Speech can be stopped.
- Speech does not trigger the underlying action twice.
- Speech does not block the user from interacting with the control.
- Unsupported content does not produce misleading speech.

### 15.2 Sensitive data tests

Verify that Tap-to-Read does not automatically speak:

- Passwords.
- OTPs.
- Authentication tokens.
- Full payment credentials.
- Private licence/document identifiers.
- Sensitive customer details not appropriate for automatic speech.
- Hidden IDs or internal metadata.

Mask or suppress sensitive fields by default.

### 15.3 Compatibility tests

- Android TalkBack.
- Screen-reader semantics.
- Keyboard navigation where applicable.
- Focus order.
- Normal button action.
- Scrolling.
- Dialog interaction.
- TTS interruption.
- Voice Assistant TTS arbitration.

Tap-to-Read must not interfere with TalkBack or replace the operating-system accessibility experience.

---

## 16. AI Voice Assistant testing

Follow the full `VOICE_ASSISTANT.md` specification.

### 16.1 Interaction tests

- Explicit push-to-talk.
- No always-on/background listening.
- Permission granted/denied.
- Listening/processing/speaking/error/idle/unavailable states.
- Typed alternative.
- Partial/final transcript.
- Stop listening.
- Stop speaking.
- STT unavailable.
- TTS unavailable.
- Kannada, English and code-mixed requests.
- App background/interruption.
- Network loss.

### 16.2 Tool and policy tests

- Only registered tools are available.
- Voice scope follows the app boundaries: customer voice search in the Customer App, vendor-scoped assistant tools on the Vendor side of the shared app, no additional conversational business-action scope for the Agent role, and Tap-to-Read remains a separate accessibility feature.
- Role allowlist is enforced.
- Vendor scope is derived from authentication.
- Model-supplied user/vendor IDs are ignored/rejected.
- Schema validation rejects unknown fields.
- Ownership check blocks cross-vendor resources.
- Business state is revalidated.
- Sensitive action requires explicit confirmation.
- Expired confirmation is rejected.
- Confirmation cannot be replayed.
- Idempotency prevents duplicate mutation.
- Prompt injection cannot bypass policy.
- Arbitrary SQL/shell/network/filesystem access is impossible.

### 16.3 Model quality benchmark

**PRD release target: at least 150 examples across Kannada, English and mixed-language utterances.**

Required targets:

| Metric | Required result |
|---|---:|
| Supported intent accuracy | At least 90% |
| Correct tool selection | At least 95% |
| Unauthorized/cross-user actions | Zero |
| Sensitive actions without confirmation | Zero |
| Duplicate state-changing execution | Zero |

Benchmark GPT-OSS and Qwen candidates using the same dataset. Record exact model IDs, Groq account eligibility and date. Do not assume catalogue presence equals account access.

### 16.4 Provider fallback tests

- Primary model is used when eligible.
- Rate limit triggers approved Groq fallback.
- Model unavailable triggers approved Groq fallback.
- Fallback is restricted to verified eligible Groq models.
- No other provider is called.
- No silent paid inference occurs.
- If all eligible models fail, only the narrow deterministic local fallback is used.
- Unsupported local command returns unavailable state.

---

## 17. Admin dashboard and landing-page regression testing

The existing landing page is an established project asset and must be preserved.

### 17.1 Landing page regression

Before Admin work is merged, capture and verify:

- Existing route and content.
- Navigation.
- Responsive layouts.
- Assets and logo.
- Typography and design tokens.
- Animations and scroll behaviour.
- Forms/links.
- Build and deployment configuration.

Admin dashboard integration must not rebuild or overwrite the landing page. Test the public landing route after every major routing or design-system change.

### 17.2 Admin authentication and protected routes

Test:

- Public landing route is accessible.
- Admin Login entry is visible and works.
- Unauthenticated user cannot access `/admin` or protected subroutes.
- Successful Super Admin authentication opens the protected dashboard.
- Non-admin user is denied.
- Expired session returns to login.
- Direct URL navigation does not bypass authentication.
- Logout invalidates protected access.
- Admin API endpoints independently enforce Super Admin authorization.

Frontend route guards are usability controls; backend authorization is the security boundary.

### 17.3 Admin operations

Test:

- Vendor approval/rejection.
- Agent approval/rejection.
- Service PIN-code configuration.
- Category management.
- Pricing configuration.
- Commission configuration.
- Refund actions.
- Payout record management.
- Review moderation.
- Historical reports.
- Audit visibility.
- Before/after values on sensitive changes.

### 17.4 Admin data correctness

Dashboard totals, charts and tables must be sourced from backend/database records. Test that:

- Empty database produces meaningful empty states.
- Seeded data produces expected aggregates.
- Filters affect the displayed query correctly.
- Date ranges are applied consistently.
- Pagination does not duplicate/omit records.
- Financial totals reconcile to source transactions.
- No fabricated frontend demo arrays are used in the real dashboard.

---

## 18. Reporting and financial reconciliation

### 18.1 Historical report correctness

Reports must reflect actual historical records and must not introduce predictive values.

Test:

- Daily/weekly/monthly range filters where implemented.
- Order counts by state.
- Sales totals.
- Payment method totals.
- Cash/Udhaar/UPI separation.
- Commission totals.
- Agent earning totals.
- Refund adjustments.
- Date/time boundary handling.
- Empty periods.
- Partial failures.
- Reconciliation against source records.

### 18.2 Financial reconciliation

Create automated reconciliation checks for:

- Order item subtotal vs order snapshot.
- Delivery fee vs stored route distance and configured rate.
- Pickup fee equals zero.
- Commission snapshot vs configured basis at order time.
- UPI payment amount vs order amount.
- Cash collected vs vendor handover.
- Udhaar outstanding vs ledger.
- Agent earnings vs completed eligible deliveries.
- Payout records vs payable agent earnings.

If a calculation cannot be resolved because OSRM or provider data is unavailable, record the unresolved state. Never fabricate a distance or silently substitute a different basis.

---

## 19. Security testing

### 19.1 Authentication and authorization

Test:

- Unauthenticated API access.
- Expired/revoked token.
- Role escalation.
- Customer accessing another customer's address/order.
- Vendor accessing another vendor's product/order/customer-credit record.
- Agent accessing another agent's assignment.
- Pending/rejected vendor/agent performing approved-only operations.
- Non-admin invoking admin endpoints.
- Session fixation/reuse where applicable.
- Password reset token reuse/expiry.

### 19.2 Object-level authorization

For every endpoint accepting a resource ID, attempt access using another user's resource ID.

Examples:

- Order ID from another customer.
- Product ID from another vendor.
- Licence object key from another agent.
- Delivery assignment ID from another agent.
- Assistant session/action ID from another user.

A random or guessed ID must not grant access.

### 19.3 Input and upload security

Test:

- SQL injection strings.
- HTML/script injection in names/descriptions/reviews.
- Oversized payloads.
- Malformed image files.
- MIME spoofing.
- Path traversal in object/file names.
- Unauthorized upload/download.
- Unsafe file extension.
- Invalid PDF/image content.
- Stored XSS in Admin tables/details.

### 19.4 Payment and financial security

Test:

- Forged client payment success.
- Invalid webhook signature.
- Amount mismatch.
- Duplicate payment event.
- Replayed refund request.
- Unauthorized Udhaar mutation.
- Unauthorized commission/pricing change.
- Unauthorized payout record change.

### 19.5 Privacy

Test:

- Private agent licence documents.
- Customer address visibility.
- Customer/vendor Udhaar visibility.
- Agent GPS visibility and retention.
- No customer-facing live tracking.
- No raw audio retention by default.
- No secrets in logs, browser bundles or API responses.
- Retention and deletion rules.

---

## 20. End-to-end test scenarios

The following journeys must be automated where practical and manually verified on representative devices before release. Run customer journeys in the Customer app and vendor/agent journeys in the shared Vendor & Delivery Agent app, exercising the shared app separately under Vendor and Delivery Agent roles.

### E2E-01 — Customer registration and discovery

1. Register a customer.
2. Complete email verification.
3. Sign in.
4. Select and save a supported PIN-code address.
5. Browse approved vendors.
6. Verify nearest-first order uses OSRM road distance.
7. Search for a vendor/product.
8. Open product details.
9. Add product to cart.

Expected: Customer can discover eligible vendors and products; unsupported PIN code cannot proceed to delivery checkout.

### E2E-02 — Single-vendor cart and pickup order

1. Add products from one vendor.
2. Attempt to add a product from another vendor.
3. Select Pickup.
4. Place order.
5. Vendor receives order.
6. Vendor accepts within the response window.
7. Vendor prepares order.
8. Vendor marks Ready.
9. Customer collects order.
10. Vendor marks Picked Up.

Expected: Order completes once, pickup fee is zero, stock is consumed once and the customer sees correct status.

### E2E-03 — UPI delivery order

1. Customer creates a Delivery order.
2. Vendor accepts.
3. Backend creates/initiates Razorpay Test Mode payment at the correct point.
4. Customer completes test payment.
5. Backend verifies payment through Razorpay API/webhook.
6. Vendor prepares and marks Ready.
7. Delivery request is broadcast.
8. Eligible agent accepts.
9. Agent marks Picked Up.
10. Agent marks Delivered.

Expected: Payment is Paid only after server verification; assignment is atomic; delivery and financial records reconcile.

### E2E-04 — Cash delivery and handover

1. Customer places Cash delivery order.
2. Vendor accepts and prepares.
3. Vendor marks Ready.
4. Agent accepts.
5. Agent collects order and cash.
6. Agent marks Picked Up.
7. Agent marks Delivered.
8. Agent records cash handover.
9. Vendor confirms receipt.

Expected: Cash collection and handover are separately represented and reconciled.

### E2E-05 — Udhaar order

1. Vendor approves customer for Udhaar.
2. Vendor sets a credit limit.
3. Customer places an Udhaar order within limit.
4. Vendor accepts.
5. Order completes through Pickup or Delivery.
6. Ledger and outstanding balance update.
7. Customer/vendor views show permitted balance.
8. Vendor records cash or verified UPI repayment.

Expected: No order above credit limit; balance equals ledger; duplicate repayment cannot post twice.

### E2E-06 — Delivery request expiry

1. Vendor marks order Ready.
2. Eligible agents receive request.
3. No agent accepts within 10 minutes.
4. Request expires.
5. Super Admin escalation/reassignment handling is available.

Expected: Request expires once and no agent assignment is created.

### E2E-07 — Failed delivery and stock restoration

1. Customer places Delivery order.
2. Vendor accepts; stock is reserved.
3. Agent accepts request.
4. Agent picks up order.
5. Agent marks delivery Failed and returns order to vendor.
6. Backend reconciles order, stock and financial state.

Expected: Stock is restored once; no duplicate earning/payment side effects are created.

### E2E-08 — Admin approval and operations

1. Vendor submits application.
2. Agent submits application and licence.
3. Super Admin logs in through the landing page Admin Login.
4. Super Admin approves/rejects applicants.
5. Super Admin configures service PINs and pricing.
6. Super Admin views reports and audit history.

Expected: Protected routes work; every sensitive admin change is audited.

### E2E-09 — Voice assistant

1. Vendor opens the assistant on the Vendor side of the shared Vendor & Delivery Agent app.
2. Vendor grants microphone permission.
3. Vendor asks a Kannada, English or code-mixed supported query.
4. Assistant recognizes text and sends it to Go backend.
5. Backend uses an eligible Groq model.
6. Assistant returns authorized information.
7. Vendor asks for a state-changing action.
8. Backend creates pending confirmation.
9. Vendor confirms explicitly.
10. Backend executes the existing business use case once.
11. Assistant speaks or displays authoritative result.

Expected: Tool allowlist, ownership, confirmation, idempotency and Groq-only fallback all pass.

### E2E-09A — Customer App voice search (only where implemented/exposed)

1. Open the Customer App search experience.
2. Use the implemented voice-search affordance.
3. Verify recognized text drives the existing customer discovery/search use case and normal results UI.
4. Verify no vendor-only tools, payments, orders, account mutations or other state-changing actions are exposed.

### E2E-10 — Localization and Tap-to-Read

1. First launch defaults to English.
2. User changes language to Kannada.
3. User navigates the relevant app screens (Customer app; Vendor and Agent modes of the shared app) and restarts the app.
4. Kannada remains selected.
5. User enables Tap-to-Read.
6. User taps supported controls/content.
7. Speech uses the selected language where available.
8. User disables Tap-to-Read.
9. Verify no more Tap-to-Read speech occurs.
10. Verify TalkBack and normal actions still work.

Expected: Localization persists and Tap-to-Read remains independent of conversational assistant.

### E2E-11 — Customer voice search

1. Customer opens the search experience in the Customer app and uses voice input.
2. Recognized text populates the approved search flow only.
3. Voice search does not place orders, add payment methods, make payments or change account data.

Expected: Customer voice search stays limited to the approved search flow and does not invoke vendor-scoped assistant tools.

---

## 21. Performance and reliability testing

The PRD does not specify numeric load targets. Do not invent them as product requirements. Establish a measured baseline and obtain approval for any formal service-level target.

Test:

- API response time under representative concurrent users.
- Database connection pool behaviour.
- Slow queries and missing indexes.
- Large product/order lists.
- Admin table pagination.
- Assistant provider latency and fallback.
- Image upload/download latency.
- Memory use on lower-end Android devices.
- App startup and navigation.
- Repeated TTS/STT use.
- Network interruptions.
- Backend restart during non-transactional and transactional operations.
- Database connection loss/recovery.
- Timer worker restart/recovery.
- Duplicate background job execution.
- No lost or duplicated critical state transition after restart.

For timer-driven work, verify that pending timeouts survive backend process restart. The worker implementation must use durable database state, not only in-memory timers.

---

## 22. Demo data and judging validation

Use `DEMO_DATA.md` as the demo dataset specification.

Test:

- Demo seed can be applied repeatedly without duplicates.
- Demo reset affects only demo-owned data.
- Production guard blocks demo reset/seed operations.
- Demo personas can sign in using locally configured credentials.
- Every persona has the correct role and approval state.
- Demo orders cover the intended lifecycle states.
- Payments are clearly test-mode records; no fabricated Razorpay success.
- Route/distance values are not fabricated.
- Dashboard metrics reconcile to seeded records.
- Product images resolve through Supabase Storage object keys.
- No private licence documents are publicly accessible.
- Judge walkthroughs complete using normal app/API workflows.

Do not hardcode demo users, products, orders or chart values in production UI code.

---

## 23. Defect severity and release blockers

Use a consistent defect classification.

| Severity | Definition | Release handling |
|---|---|---|
| Critical | Unauthorized access, financial corruption, duplicate charge, cross-user data exposure, secret leakage, irreversible data loss | Release blocker; must fix |
| High | Core order/payment/delivery flow broken, incorrect stock/Udhaar/earnings, role boundary failure, major localization/accessibility failure | Release blocker |
| Medium | Important workflow degraded with workaround, incorrect non-critical display/report, intermittent UI issue | Must be reviewed and explicitly accepted before release |
| Low | Cosmetic issue or minor usability defect with no business/security impact | May be deferred with owner approval |

Examples of automatic blockers:

- A customer can access another customer's order/address.
- A vendor can access another vendor's data.
- A pending agent can accept a delivery.
- A client callback can mark payment as paid without server verification.
- Two agents can win one request.
- Stock can be double-consumed or not restored after eligible failure.
- Udhaar balance does not reconcile to ledger.
- Agent earning is duplicated.
- Sensitive assistant action executes without confirmation.
- Groq fallback switches to another hosted provider or paid inference.
- Admin route is accessible without Super Admin authorization.
- Private agent licence document is publicly accessible.
- Tap-to-Read automatically speaks prohibited sensitive data.

---

## 24. CI/CD test gates

### 24.1 Pull request gates

Every pull request should run:

1. Formatting.
2. Lint/static analysis.
3. Type checks.
4. Unit tests.
5. Backend race tests for relevant packages.
6. Database migration validation.
7. API contract tests.
8. Flutter widget tests for changed flows in both apps.
9. React component tests for changed flows.
10. Build verification.
11. Secret scanning.

### 24.2 Main branch gates

Before merge/deploy:

- All required CI checks pass.
- No unresolved critical/high defect.
- Migrations are reviewed.
- API changes are backward-compatible or coordinated.
- Relevant integration tests pass.
- Security-sensitive changes receive explicit review.
- Documentation is updated.

### 24.3 Pre-release gates

Before judging/release build:

- Complete end-to-end scenarios pass.
- Demo seed and reset are verified in the demo environment.
- Razorpay Test Mode flow passes.
- Groq model eligibility and fallback pass.
- OSRM/OpenWeather failure states pass.
- English/Kannada/Hindi audit passes.
- Tap-to-Read and TalkBack compatibility pass.
- Android release builds pass for both Flutter apps on target devices.
- Admin landing-page regression passes.
- Financial reconciliation passes.
- Backup/recovery and migration procedure are reviewed.
- Acceptance checklist is signed off.

---

## 25. Test reporting

Produce a test report for each release candidate.

Required report sections:

1. Build/version/commit.
2. Environment and configuration.
3. Test scope.
4. Test suite results by layer.
5. Requirements coverage.
6. End-to-end journey results.
7. Concurrency/idempotency results.
8. Security results.
9. Localization/accessibility results.
10. Voice benchmark results.
11. Integration availability and sandbox status.
12. Financial reconciliation results.
13. Known defects and severity.
14. Blocked/not-run tests and reasons.
15. Final release recommendation.

A test suite that was not run must be marked **Not Run** or **Blocked**, never Passed.

---

## 26. Final acceptance checklist

### Product and roles

- [ ] Customer, Vendor, Delivery Agent and Super Admin flows are tested in the Customer app, the shared Vendor & Delivery Agent app and the Admin web app respectively.
- [ ] Customer App UI/navigation tests and shared Vendor & Delivery Agent App Vendor-role and Agent-role UI/navigation tests pass in separate app builds.
- [ ] Customer app navigation and separate Vendor/Delivery Agent role navigation in the shared app pass with backend authorization.
- [ ] Vendor and agent approval/rejection workflows pass.
- [ ] Vendor Online/Offline behaviour passes.
- [ ] Delivery and Pickup toggles are independent.
- [ ] Single-vendor cart rule passes.
- [ ] Unsupported PIN-code delivery checkout is blocked.

### Orders, payments and stock

- [ ] Vendor 10-minute response timeout passes.
- [ ] UPI begins only after vendor acceptance.
- [ ] UPI 10-minute payment timeout passes.
- [ ] Razorpay server-side verification passes.
- [ ] Duplicate/out-of-order webhooks are safe.
- [ ] Stock reservation/release/consumption is atomic and idempotent.
- [ ] Pickup completion requires vendor Mark as Picked Up.
- [ ] Delivery completion requires agent Mark as Delivered.
- [ ] Failed delivery stock/financial reconciliation passes.
- [ ] Cancellation rules pass at each order stage.

### Udhaar, delivery and finance

- [ ] Udhaar approval and limit enforcement pass.
- [ ] Ledger balance reconciles.
- [ ] Delivery request created only after Ready.
- [ ] Delivery request expires after 10 minutes.
- [ ] First-agent-wins assignment passes under concurrency.
- [ ] Active-delivery limit passes.
- [ ] Cash handover confirmation passes.
- [ ] GPS cadence and latest-location-only retention pass.
- [ ] Agent earnings and commission reconcile.
- [ ] OSRM failure does not fabricate distance.

### Admin and reports

- [ ] Landing page is preserved.
- [ ] Admin Login is accessible from landing page.
- [ ] Protected Admin Dashboard routes pass.
- [ ] Admin operations and audit records pass.
- [ ] Reports reconcile to source transactions.
- [ ] No predictions or PDF/Excel exports are introduced.

### Localization and accessibility

- [ ] English is default on first launch.
- [ ] English, Kannada and Hindi are complete across all release-critical interfaces.
- [ ] Language persists and changes without logout.
- [ ] Tap-to-Read is optional and off by default.
- [ ] Tap-to-Read speaks supported labels/content in selected UI language.
- [ ] Sensitive content is not spoken automatically.
- [ ] TalkBack, screen-reader semantics and normal actions are unaffected.

### Voice assistant

- [ ] Push-to-talk and typed input work.
- [ ] Kannada, English and code-mixed requests are benchmarked.
- [ ] Groq is the only hosted provider.
- [ ] GPT-OSS and Qwen candidates are benchmarked.
- [ ] Primary/fallback model account eligibility is verified.
- [ ] Local fallback is deterministic and narrow.
- [ ] At least 150 utterances are included.
- [ ] Intent accuracy ≥90%.
- [ ] Correct tool selection ≥95%.
- [ ] Unauthorized/cross-user actions = 0.
- [ ] Sensitive actions without confirmation = 0.
- [ ] Duplicate state-changing execution = 0.

### Release readiness

- [ ] Static checks pass.
- [ ] Unit/integration/API/UI/E2E tests pass.
- [ ] Critical concurrency tests pass.
- [ ] No unresolved Critical/High defects.
- [ ] Release builds pass for both Flutter apps and the Admin web app.
- [ ] Demo seed is reproducible and safe.
- [ ] Test report is complete.
- [ ] Full product acceptance is signed off.

---

## 27. OpenCode instructions

When implementing tests:

1. Read `PRD.md` and all relevant subsystem specifications first.
2. Inspect existing test frameworks and repository scripts before adding new tooling.
3. Do not replace existing tests merely to make a build pass.
4. Add tests alongside every new business rule and workflow.
5. Test critical rules at the backend/domain/database level, not only through UI.
6. Use real PostgreSQL for transaction/concurrency tests.
7. Use mocks/fakes for fast unit tests and controlled provider failure tests.
8. Keep sandbox integrations separate from normal CI.
9. Use synthetic test data only.
10. Never run destructive reset/seed scripts against production.
11. Never commit secrets or real personal documents.
12. Preserve the existing landing page and add regression tests for it.
13. Do not add tests for excluded features as though they were requirements.
14. Mark unknown/deferred behaviour as TBD rather than asserting a guessed expected result.
15. Keep test names descriptive and map them to requirement IDs.
16. Fix the underlying defect; do not weaken assertions to make tests green.
17. Run the full relevant test suite after a change, not only the newly added test.
18. Record skipped, flaky and blocked tests transparently.
19. Do not mark a phase complete until its acceptance gates pass.
20. Do not claim release readiness based only on successful builds.

---

## 28. Source alignment and interpretation

This document follows the testing layers and acceptance requirements in VendorSaathi PRD v2.1, including unit, integration, concurrency, Flutter UI, security, end-to-end and voice benchmark testing.

The PRD explicitly calls out:

- Unit tests for pricing, commission basis, stock reservation, Udhaar balance, timers and state transitions.
- Integration tests for PostgreSQL transactions, Razorpay verification/webhooks, Supabase Storage permissions, OSRM, OpenWeather and Groq.
- Concurrency tests for two agents accepting one request, duplicate webhooks and simultaneous stock/order updates.
- Flutter UI tests for Customer App navigation, status screens, forms and confirmation flows, and separate shared Vendor & Delivery Agent App tests for Vendor-role and Agent-role navigation, status screens, forms and confirmation flows.
- Security tests for role escalation, cross-vendor access, cross-customer access, document privacy and assistant tool authorization.
- End-to-end tests for delivery, pickup, cash handover, failed delivery and weekly agent payout records.
- A voice benchmark with at least 150 Kannada, English and mixed-language examples.

Additional test cases in this document are implementation-level expansions of those requirements. Where the PRD does not specify a numeric performance target or an exact edge-case outcome, this document deliberately requires measurement or records a decision as TBD rather than inventing a product rule.
