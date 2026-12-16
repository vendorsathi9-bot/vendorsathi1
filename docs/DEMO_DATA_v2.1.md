# VendorSaathi Demo Data & Database Seeding Specification

**Document:** `DEMO_DATA.md`\
**Product baseline:** VendorSaathi PRD v2.1 (29 November 2026)\
**Purpose:** Define a realistic, database-backed demonstration dataset
that allows the complete VendorSaathi system to be presented to judges
without embedding mock business data in Flutter, React, or Go
application source code.

------------------------------------------------------------------------

## 1. Objective

VendorSaathi must include a dedicated demonstration dataset that makes
its major customer, vendor, delivery-agent, and Super Admin workflows
visible during a live presentation.

The demo data must:

-   Be stored in PostgreSQL, using the same schema and business rules as
    normal application data.
-   Be loaded through backend/database seed scripts or a dedicated
    development-only seeding command.
-   Be retrieved by the apps through the normal Go REST API.
-   Never be hardcoded into Flutter widgets, React components, frontend
    JSON files, local constants, or production API handlers.
-   Be realistic, internally consistent, relationally valid, and
    repeatable.
-   Cover successful, pending, rejected, cancelled, failed, and
    exception workflows.
-   Support a predictable judge demonstration without depending on
    manually creating every record during the presentation.
-   Remain clearly identifiable as demonstration data.

The seed dataset is not a substitute for implementing the actual
features. Every screen must still use real API responses and database
queries.

## 2. Non-negotiable implementation rules

1.  **Database is the source of demo content.** Product names,
    descriptions, prices, stock, users, addresses, orders, statuses,
    balances, reviews, reports, and dashboard metrics must come from
    PostgreSQL.
2.  **No frontend mock arrays.** Do not use hardcoded sample products,
    orders, users, chart series, dashboard totals, vendor lists, or
    agent lists to make screens look populated.
3.  **No mock-only business logic.** Demo records must pass through the
    same authorization, validation, state transitions, calculations, and
    transaction rules as normal records.
4.  **Use the real API.** Demo mode must not create a separate
    frontend-only data path.
5.  **Seed scripts are allowed.** Static seed definitions belong in
    version-controlled seed files or fixtures executed by the
    backend/database tooling, not in application presentation code.
6.  **Use stable identifiers.** Seed records should use deterministic
    identifiers or stable unique natural keys where practical, so
    relationships and reset behaviour are predictable.
7.  **Make seeding idempotent.** Running the seed command more than once
    must not create duplicate users, products, orders, ledger entries,
    payments, assignments, or payouts.
8.  **Keep demo data separate.** Development, automated test, and
    demonstration environments must be distinguishable. Never run
    destructive demo reset commands against production.
9.  **Respect the PRD.** Do not add excluded features such as coupons,
    loyalty points, GST, split tender, customer live tracking,
    predictive analytics, automated payouts, or a separate
    separate Vendor or Delivery Agent app.
10. **Do not fake external provider success.** Razorpay payment success
    must have valid test-mode verification evidence. Weather must be
    identified as provider data or an explicit unavailable state. Maps
    and road distances must use OSM/OSRM adapters or clearly labelled
    test fixtures in automated tests only. Groq readiness and model
    routing must reflect actual backend provider configuration.

## 3. Demo environment and data lifecycle

### 3.1 Environment separation

Provide distinct configuration for:

-   `development`: developer-created data and local testing.
-   `test`: disposable automated test data and isolated test doubles.
-   `demo`: stable judge-facing demonstration data.
-   `production`: real user data; demo seed and reset commands disabled.

The exact environment variable names should follow `DEPLOYMENT.md`, but
the implementation must expose an unambiguous environment guard such as
`APP_ENV=demo`.

### 3.2 Recommended commands

Implement documented backend commands equivalent to:

``` bash
# Apply database migrations first
go run ./cmd/migrate up

# Load or reconcile the standard demo dataset
APP_ENV=demo go run ./cmd/seed demo

# Validate seeded relationships and expected scenario coverage
APP_ENV=demo go run ./cmd/seed verify

# Optional: reset only the demo-owned records, then reseed
APP_ENV=demo go run ./cmd/seed reset
APP_ENV=demo go run ./cmd/seed demo
```

These are target command conventions; adapt them to the repository's
actual command structure. Do not claim a command exists until
implemented.

The reset operation must: - Require an explicit demo environment. -
Refuse to run when connected to a production database. - Delete only
records owned by the demo seed namespace, or operate on a dedicated
disposable demo database. - Preserve schema migrations and non-demo
records. - Run in a controlled transaction where feasible. - Require an
explicit confirmation flag for destructive resets.

### 3.3 Demo record ownership

Use a consistent mechanism to identify seed-owned records. Preferred
options:

-   A `seed_batch` / `demo_dataset` metadata table linked to seeded
    records; or
-   A `demo_dataset_key` / `is_demo_record` field where appropriate; or
-   A dedicated demo database populated only by the seed process.

Choose the approach that fits the finalized `DATABASE.md`. Avoid adding
unnecessary demo-only columns to every business table if a seed registry
or dedicated database provides safer ownership.

### 3.4 Predictable time-based data

Seeded records should use deterministic relative timestamps or a
controlled demo clock so that: - Daily, weekly, and monthly reports show
useful data. - Order history is not accidentally all outside the
reporting range. - Expired timers do not unexpectedly alter the
presentation dataset. - The demo can be reset to a known state.

Do not disable real timer/state-machine logic in the application. For
seeded historical records, store valid timestamps and terminal states.
For live demo scenarios, create fresh orders through the normal API and
allow the real timers to operate.

## 4. Demo personas and accounts

Create a small, realistic set of accounts representing all PRD roles.

### 4.1 Required personas

  ---------------------------------------------------------------------------------------------------
  Persona           Suggested demo identity                    Required state    Purpose
  ----------------- ------------------------------------------ ----------------- --------------------
  Super Admin       `admin@demo.vendorsaathi.local`            Active            Approvals, users,
                                                                                 pricing, orders,
                                                                                 finance, payouts,
                                                                                 audit

  Customer 1        `customer1@demo.vendorsaathi.local`        Active            Main customer
                                                                                 walkthrough

  Customer 2        `customer2@demo.vendorsaathi.local`        Active            Udhaar eligibility,
                                                                                 repayment, reviews

  Customer 3        `customer3@demo.vendorsaathi.local`        Active            Alternate order and
                                                                                 history scenarios

  Vendor 1          `vendor1@demo.vendorsaathi.local`          Approved, Online  Main vendor workflow

  Vendor 2          `vendor2@demo.vendorsaathi.local`          Approved, Offline Offline visibility
                                                                                 and ordering
                                                                                 restriction

  Vendor applicant  `vendor.pending@demo.vendorsaathi.local`   Pending Review    Admin
                                                                                 approval/rejection

  Agent 1           `agent1@demo.vendorsaathi.local`           Approved,         Delivery request
                                                               Available         acceptance and
                                                                                 completion

  Agent 2           `agent2@demo.vendorsaathi.local`           Approved,         Competing acceptance
                                                               Available         and capacity
                                                                                 scenarios

  Agent applicant   `agent.pending@demo.vendorsaathi.local`    Pending Review    Licence review and
                                                                                 approval/rejection
  ---------------------------------------------------------------------------------------------------

The list is a minimum starting point, not a requirement to expose these
exact addresses in the UI. Use clearly fictional names and contact
details reserved for demonstrations.

### 4.2 Credentials

-   Do not commit plaintext passwords or production credentials.
-   Seed password hashes using a password supplied through a demo-only
    environment variable or generate credentials during setup and print
    them once to a protected local setup output.
-   Document demo credentials in a local, git-ignored file such as
    `.env.demo.local` or a secure operator handout.
-   Use the same production password hashing and authentication flow.
-   Do not bypass email verification or authorization in the
    application. If pre-verified seed accounts are needed, mark
    verification through the normal persisted account fields and
    document that this is demo provisioning.
-   Never create a public default Super Admin password in source
    control.

### 4.3 Role and privacy coverage

Ensure accounts have the correct role assignments and ownership
relationships. Test that: - Customers cannot access vendor, agent, or
admin data. - Vendors can only access their own business, catalogue,
orders, customer name/phone and current Udhaar balance. - Vendors cannot
see customer email, saved address, or customer order history through
customer-management screens. - Agents can only access eligible delivery
requests and their own delivery/earnings data. - Only the Super Admin
can access platform-wide management and audit data.

## 5. Geographic and service-area data

Use a coherent fictional or demonstration-safe local dataset with valid
Indian address formats and PIN codes.

Seed: - Multiple supported service PIN codes. - At least two vendor shop
locations with valid latitude/longitude. - Customer delivery addresses
in supported PIN codes. - Vendor shop addresses and map-selected
coordinates. - Agent latest locations for active operational scenarios
only.

Geographic requirements: - Coordinates must be valid and internally
consistent with the displayed address. - Use OSM/OSRM for real map
display and road-distance calculations in the demo environment when
network/provider access is available. - Do not invent road distances or
silently replace them with straight-line distance. - If OSRM is
unavailable, display the PRD-defined routing error/unavailable state.
For automated tests only, a deterministic routing adapter may return
labelled fixture values. - Do not seed route history after completed
deliveries. - Do not expose customer-facing live tracking, ETA, or
countdown.

## 6. Catalogue and product dataset

Seed global categories managed by the Super Admin and products owned by
approved vendors.

### 6.1 Categories

Include a useful selection of local-commerce categories, for example: -
Vegetables - Fruits - Groceries - Dairy - Bakery - Household Essentials

Categories are global/admin-managed. Vendors must not create categories.

### 6.2 Products

Seed enough products to make browsing, search, product details,
variants, stock, and image presentation credible. Aim for: - At least 2
approved vendors. - Approximately 5--8 categories. - Approximately 8--12
products per vendor. - A mix of products with and without variants. -
One image per product, referencing supplied files in `product_images/` or
uploaded Supabase Storage objects.

Each product should include: - Vendor association. - Global category. -
Name and description. - Base/current price using fixed-precision
currency. - Product-level stock quantity. - Manual availability
setting. - Optional variant labels and variant-specific prices. - One
image storage key. - Created/updated timestamps and soft-delete state.

Include deliberate cases: - Available product with stock. - Product with
zero stock, shown as Out of Stock. - Product manually marked Unavailable
while stock remains positive. - Product with multiple variants and
different prices but one shared stock quantity. - Soft-deleted product
referenced by historical order lines. - Product with a replenished
quantity that remains manually Unavailable.

Do not store local filesystem paths as production image URLs. Use the
application's Supabase Storage upload/key model. Seed assets through a
documented upload process, then store storage object keys in PostgreSQL.
Use local fixture paths only in seed tooling before upload.

## 7. Orders and fulfilment scenarios

Seed orders across the meaningful states in the PRD. The dataset must be
internally consistent with order items, vendor, customer, stock,
payment, delivery, and ledger records.

### 7.1 Required order scenarios

  --------------------------------------------------------------------------
  Scenario       Fulfilment     Payment        State          Demonstrates
  -------------- -------------- -------------- -------------- --------------
  New order      Delivery       Cash           Placed /       Vendor
  awaiting                                     Awaiting       incoming order
  vendor                                       Vendor         and response
                                                              timer

  Accepted UPI   Delivery       UPI            Payment        Payment begins
  order                                        Pending or     only after
                                               Paid           vendor
                                                              acceptance

  Preparing      Pickup         Cash           Preparing      Customer
  order                                                       cancellation
                                                              disabled after
                                                              preparation
                                                              starts

  Ready pickup   Pickup         Cash           Ready          Vendor marks
                                                              Picked Up
                                                              after handover

  Completed      Pickup         Udhaar or Cash Picked Up by   Pickup
  pickup                                       Customer       completion and
                                                              review
                                                              eligibility

  Active         Delivery       Cash           Assigned /     Agent workflow
  delivery                                     Picked Up /    and
                                               Dispatched     operational
                                                              location

  Completed      Delivery       UPI            Delivered      Completed
  delivery                                                    order,
                                                              reports,
                                                              earnings,
                                                              review
                                                              eligibility

  Rejected order Either         Cash           Rejected       Rejection
                                                              reason and
                                                              stock release

  Vendor timeout Either         Cash           Timed Out /    Ten-minute
                                               Cancelled      vendor
                                                              response
                                                              expiry

  UPI timeout    Either         UPI            Timed Out /    Ten-minute
                                               Cancelled      payment expiry

  Failed         Delivery       Cash or UPI    Failed         Return to
  delivery                                                    vendor, stock
                                                              restoration
                                                              and refund
                                                              decision

  Udhaar order   Either         Udhaar         Completed      Credit posting
                                                              and
                                                              outstanding
                                                              balance

  Cancelled      Either         Cash           Cancelled      Customer
  before                                                      cancellation
  acceptance                                                  before vendor
                                                              acceptance
  --------------------------------------------------------------------------

The seed data should include a representative selection of these
scenarios. Do not make every order active: historical terminal records
are needed for reports and a small number of live records are needed for
interactive demonstrations.

### 7.2 State consistency

-   Keep order, payment, and delivery state machines separate where the
    schema requires it.
-   Seed only valid state combinations.
-   A delivery request must only exist after a delivery order is
    accepted, prepared, and marked Ready.
-   A delivery assignment must have no more than one winning agent.
-   Delivered orders must have the required pickup/delivery timestamps
    and completed assignment.
-   Failed delivery records must have stock restoration and the required
    financial reversal/refund decision state.
-   Pickup orders must not have delivery requests or delivery fees.
-   UPI orders must not be marked Paid without verified test-provider
    evidence or an explicitly isolated test fixture that cannot be used
    in the demo environment.
-   Store order-time product, variant, unit-price, commission basis, and
    calculation snapshots so historical records remain stable.

## 8. Inventory and stock demonstrations

Create seed scenarios that make the inventory rules visible: - Products
with available stock. - Products with reserved stock due to accepted,
unfulfilled orders. - Products with consumed stock due to completed
orders. - Products whose reservation was released after
rejection/cancellation. - Products whose stock was restored after failed
delivery. - A product at zero stock. - A manually unavailable product
with positive stock.

The database must reconcile the current stock and reserved quantities
with the stock reservation/consumption records defined by `DATABASE.md`.

Do not seed contradictory stock values merely to make a screen look
populated. Use the same transactional inventory model as live orders.

## 9. Udhaar and repayment dataset

Seed vendor-specific customer credit relationships. Include: - One
approved customer with available credit. - One approved customer near
their credit limit. - One customer whose available credit is
insufficient for a sample order. - One customer not approved for
Udhaar. - At least one completed Udhaar debit. - A partial cash
repayment. - A full or remaining-balance repayment. - A verified UPI
repayment record only when backed by valid Razorpay Test Mode evidence
or a clearly isolated test fixture. - A reversal associated with an
unfulfilled/failed Udhaar order.

The internal credit ledger must be auditable and immutable. The
outstanding balance must reconcile to posted credits, repayments, and
reversals. Customer and vendor interfaces should show only the current
outstanding balance as specified in the PRD, not the full transaction
ledger.

## 10. Delivery-agent operations dataset

Seed: - At least two approved agents. - One pending agent application
with a private licence document. - One rejected agent application if
useful for the admin review flow. - Agent availability states. - A
configurable active-delivery limit. - A completed delivery with
calculated earnings. - An active delivery assigned to an agent. - An
expired/unaccepted delivery request for Super Admin escalation. - A
reassigned delivery after an agent cancellation. - A failed delivery
returned to vendor. - Weekly earnings and payout records in different
statuses.

Demonstrate: - Only approved, Available agents below the active-delivery
cap are eligible. - Multiple active deliveries are allowed only up to
the configured limit. - First successful acceptance wins atomically. -
No duplicate assignment can occur. - Agents manually sequence their
active deliveries. - GPS updates are stored only during active
deliveries and only the latest location is retained. - No automated
bank/UPI payout is implemented. - Super Admin manually reviews,
approves, and records weekly payouts.

Do not expose real licence data. Use fictional licence numbers and
synthetic image/PDF documents. Licence files must be uploaded to a
private Supabase Storage bucket and accessed only through authorized,
short-lived access.

## 11. Payments, cash collection, commission, and payouts

Seed representative financial records for: - Razorpay Test Mode UPI
payment attempts and verified test payments. - Cash pickup order
awaiting/recorded vendor cash confirmation. - Cash delivery collected by
agent and awaiting vendor handover confirmation. - Cash handover
confirmed by vendor. - Udhaar credit and repayment postings. - Refund
decision pending. - Refund recorded/processed only when the actual
supported test-mode refund flow confirms it. - Commission calculations
using the configured global basis. - Agent earning entries and weekly
payout batches.

Rules: - Use fixed-precision decimal values for all money. - Never use
floating-point currency values. - Snapshot commission basis and
percentage at order time. - Snapshot agent earning inputs and calculated
amount per completed delivery. - Do not seed live payment success or
imply production settlement. - Do not invent a vendor settlement or
marketplace split-payout flow. - Do not add GST or tax lines. - Do not
mark a cash handover complete until the vendor confirmation record
exists.

## 12. Super Admin dashboard dataset

The dashboard must be populated from database-backed API aggregates.
Seed data should make these modules meaningful:

-   Overview: customers, vendors, agents, orders, status counts, sales,
    commission, pending approvals, pending payouts, recent activity.
-   Customer management: active and suspended customer examples.
-   Vendor management: approved, pending, rejected, and suspended
    examples where appropriate.
-   Agent management: approved, pending, rejected, availability, active
    deliveries, earnings, payout history.
-   Product/category management: categories, active catalogue,
    unavailable/out-of-stock products, soft-deleted product history.
-   Order management: active, completed, rejected, cancelled, timed-out,
    and failed orders.
-   Delivery management: pending, expired, assigned, active, completed,
    and failed delivery cases.
-   Reviews: normal reviews and at least one inappropriate/flagged
    review for moderation.
-   Payments/refunds: UPI test, cash, Udhaar, pending refund decision
    and recorded refund cases.
-   Pricing/commissions: customer delivery per-km rate, agent minimum
    pay, agent per-km rate, commission basis and percentage.
-   Agent payouts: pending review, approved, and recorded payout
    examples.
-   Service areas: multiple active supported PIN codes and at least one
    inactive PIN code.
-   Platform settings: safe configuration examples.
-   Audit logs: approval, suspension, pricing change, refund decision,
    payout recording, and delivery intervention events.

All displayed counts, charts, totals, and tables must be computed from
persisted records or backend aggregate queries. Do not hardcode
dashboard metrics.

## 13. Reviews and ratings

Seed: - Reviews linked to successfully Delivered or Picked Up orders. -
Product-level reviews and vendor-level reviews where supported. -
Different rating values and short fictional review text. - One review
with a moderation/removal state for the admin workflow.

Do not seed reviews against orders that are not eligible under the PRD.
Do not add loyalty points or coupons.

## 14. Historical reporting dataset

Create a spread of valid historical orders across daily, weekly, and
monthly windows so vendor reports and admin reports show useful trends.

Include: - Sales totals. - Order counts and
completion/cancellation/failure summaries. - Product performance. -
Payment-method totals. - Commission totals based on order-time
snapshots. - Udhaar outstanding balances. - Agent completed deliveries
and earnings. - Weekly payout status. - Vendor revenue and profit only
where cost data is actually available.

Reports must be historical and descriptive. Do not add forecasts,
predictive inventory, demand heatmaps, AI business recommendations, or
unsupported profit figures.

Use a controlled demo clock or deterministic timestamps so the data
remains useful when the demo is repeated. Avoid seeding records that
expire immediately after deployment.

## 15. Weather, maps, and external integrations

These integrations should not be replaced with hardcoded UI mock
responses.

-   **OpenWeather:** Use the backend integration and show
    current/hourly/7-day data only where the configured plan supports
    it. Display freshness and provider-unavailable states. If using a
    test fixture in automated tests, label and isolate it from the
    judge-facing live demo.
-   **OSM/OSRM:** Use real map tiles/data and OSRM road distances. Do
    not fabricate route distance. Retry and show the specified error
    state if unavailable.
-   **Razorpay:** Use Test Mode. Persist payment attempts and provider
    references. Verify signatures, amount, currency, and order
    association server-side. Do not fake a verified payment record.
-   **Groq:** Use the configured eligible Groq model allowlist and
    actual readiness status. Do not fabricate provider availability or
    silently route to another provider.
-   **Supabase Storage:** Upload supplied product images and synthetic
    private agent licence documents using the actual storage
    integration. Persist object keys in the database.

## 16. Voice assistant demonstration coverage

Seed assistant history only as persisted assistant-session/message
records where appropriate. Do not hardcode conversation history into either
Flutter app.

Voice scope follows the app boundaries: customer voice search is in the
Customer App, vendor-scoped assistant tools are on the Vendor side of the
Vendor & Delivery Agent App, and the Agent role has no additional
conversational business actions. Tap-to-Read is a separate optional
accessibility feature.

Prepare a demo script and optional persisted sample conversation records
covering: - English product lookup. - Kannada product lookup. -
Kannada-English code-mixed inventory query. - Stock update proposal. -
Historical sales/report query. - Order status lookup. - A sensitive
action that produces a confirmation request and is not executed before
confirmation. - A case where the assistant is unavailable and the
deterministic local fallback handles only a supported basic command. - A
case where no eligible Groq model is available and the UI presents an
honest unavailable state.

Assistant messages and tool logs must follow the retention policy. Never
seed a pending sensitive action as already confirmed. Never bypass tool
allowlists, role checks, ownership checks, strict schemas, confirmation
expiry, or idempotency.

Voice assistant benchmark examples should be maintained as a separate
versioned evaluation dataset, with at least 150 Kannada, English, and
code-mixed utterances as required by the PRD. Benchmark data is not
application UI mock data.

## 17. Supplied image and asset handling

The project owner will provide visual assets in the project-level
`product_images/` directory, including product images, banners, and other
visuals.

OpenCode must: 1. Inspect the complete `product_images/` directory before
implementing image-dependent screens. 2. Inventory filenames, formats,
dimensions, and likely purpose. 3. Map each supplied asset to the
relevant product/category/banner or brand component. 4. Preserve the
official VendorSaathi logo without redesigning it. 5. Upload images to
the correct Supabase Storage bucket/path using the real storage
workflow. 6. Store storage object keys or references in PostgreSQL. 7.
Use database/API image references in Flutter and React. 8. Avoid
embedding image bytes or hardcoded local filesystem paths in application
source. 9. Avoid creating duplicate images or replacing supplied assets
with generated placeholders without approval. 10. Provide a clear asset
mapping document or manifest for maintainability.

The existing landing page in `development/landing/` must be inspected and
preserved. This demo-data specification does not authorize rebuilding
it.

## 18. Suggested minimum dataset size

The goal is credible coverage, not an unnecessarily huge database. Start
with a compact but sufficiently varied dataset:

  Entity                                       Suggested minimum
  ------------------------------------------ -------------------
  Super Admin                                                  1
  Customers                                                 3--5
  Approved vendors                                             2
  Pending/rejected vendor applications                      1--2
  Approved agents                                           2--3
  Pending/rejected agent applications                       1--2
  Global categories                                         5--8
  Products                                                16--24
  Product variants                                         6--12
  Supported service PIN codes                               3--5
  Historical and active orders                            15--25
  Delivery requests/assignments                            6--10
  Udhaar relationships                                      3--5
  Credit/repayment/reversal ledger entries                 6--12
  Reviews                                                   4--8
  Agent earning entries                                     3--6
  Weekly payout records                                     1--3
  Audit events                                            10--20
  Assistant sessions                                        3--5

These are starting targets. Adjust counts to the final normalized schema
and ensure each record has valid relationships. Do not inflate the
dataset with duplicate or meaningless records.

## 19. Judge demonstration scenarios

Provide a short, repeatable demonstration walkthrough using the seeded
records and normal application flows. Cover both Android applications: the
Customer App uses Customer personas, and the Vendor & Delivery Agent App
uses the same canonical personas with role-appropriate Vendor or Agent
experiences selected after authentication.

### Scenario A --- Customer discovery and ordering (Customer App)

1.  Sign in as an active customer.
2.  View nearby approved vendors sorted using OSRM road distance from
    the saved PIN-code location.
3.  Search products and vendors by name; if Customer App voice search is implemented/exposed, demonstrate one voice search from the Customer App search bar and show results through the normal customer search flow.
4.  Open a product with variants and compare prices.
5.  Add products from one vendor.
6.  Attempt to add another vendor's product and show the
    clear/replace-cart prompt.
7.  Select Delivery or Pickup based on vendor settings.
8.  View the correct subtotal, delivery fee, payment method, and total.
9.  Place an order and show the customer order status.

### Scenario B --- Vendor operations (Vendor & Delivery Agent App, Vendor role)

1.  Sign in as an approved vendor.
2.  View dashboard sales, orders, stock, and Udhaar summary.
3.  Create or edit a product and upload one image.
4.  Update stock and manual availability.
5.  Accept or reject an incoming order.
6.  Show the stock reservation.
7.  Progress an order through Preparing and Ready.
8.  Complete a pickup or inspect delivery request creation.
9.  Review historical sales, product performance, payment totals, and
    Udhaar balance.
10. Use supported vendor-scoped voice commands in English, Kannada, and
    code-mixed language.

### Scenario C --- Delivery-agent operations (Vendor & Delivery Agent App, Agent role)

1.  Sign in as an approved agent.
2.  Switch to Available.
3.  View an eligible delivery request with pickup/destination and road
    distance.
4.  Accept the request.
5.  Mark Picked Up and Delivered, or mark Failed and return the order.
6.  Show active-delivery capacity and earnings.
7.  Show that GPS updates are active only during delivery and
    latest-location-only storage is used.

### Scenario D --- Super Admin operations (Admin web dashboard)

1.  Open the public landing page.
2.  Navigate to Admin Login.
3.  Authenticate as the seeded Super Admin.
4.  Review overview metrics.
5.  Approve or reject a pending vendor application.
6.  Review an agent licence document privately and approve/reject the
    agent.
7.  Manage categories and supported PIN codes.
8.  Update delivery rates, minimum agent pay, per-km agent rate, and
    commission configuration.
9.  Inspect orders, delivery exceptions, payments, refunds, and agent
    payouts.
10. Moderate a review and inspect audit logs.

### Scenario E --- Financial correctness and exceptions

1.  Demonstrate UPI payment initiation only after vendor acceptance.
2.  Demonstrate server-side Razorpay Test Mode verification.
3.  Show a cash delivery collection and vendor handover confirmation.
4.  Show Udhaar approval, credit limit enforcement, debit, partial
    repayment, and balance reconciliation.
5.  Show failed delivery stock restoration and Udhaar reversal where
    applicable.
6.  Show pending refund decision without claiming an automatic refund if
    not implemented.

### Scenario F --- Assistant and integrations

1.  Demonstrate a supported vendor-scoped voice query in the Vendor role of the shared Vendor & Delivery Agent App; if Customer App voice search is implemented/exposed, demonstrate it separately from the Customer App search bar.
2.  Demonstrate a sensitive action requiring explicit confirmation.
3.  Demonstrate Groq-only fallback or honest unavailable state.
4.  Show weather freshness/unavailable handling.
5.  Show OSRM route failure handling without fabricated distance.

The walkthrough should use known seeded accounts and record references
documented in a private demo operator guide. Do not put passwords or
secrets in this file or in source control.

## 20. Seed validation and acceptance criteria

The seed process is complete only when all checks pass:

-   [ ] Migrations run successfully before seeding.
-   [ ] Re-running the seed command creates no duplicates.
-   [ ] Reset is blocked outside the demo environment.
-   [ ] All seeded foreign keys and ownership relationships are valid.
-   [ ] Seeded accounts have correct roles and lifecycle states.
-   [ ] Every major PRD module has at least one useful demo scenario.
-   [ ] Order/payment/delivery state combinations are valid.
-   [ ] Stock reservations, releases, consumption, and restoration
    reconcile.
-   [ ] Udhaar balances equal immutable ledger postings.
-   [ ] Commission and agent earnings reconcile to stored snapshots.
-   [ ] Cash handover states have the required confirmation records.
-   [ ] Delivery assignment is unique and active-delivery caps are
    respected.
-   [ ] Reviews are attached only to eligible completed orders.
-   [ ] Historical reports are derived from persisted transactions.
-   [ ] Dashboard metrics are returned by backend queries, not frontend
    constants.
-   [ ] Product images resolve through Supabase Storage references.
-   [ ] Licence documents remain private.
-   [ ] Razorpay records do not claim unverified success.
-   [ ] OSRM failures do not produce fabricated road distances.
-   [ ] Weather and Groq status reflect actual integration readiness.
-   [ ] No demo passwords, API keys, tokens, or secrets are committed.
-   [ ] Customer/vendor/agent/admin privacy boundaries are enforced.
-   [ ] The public landing page and Admin Login → Dashboard flow work
    with the seeded Super Admin.
-   [ ] The demo can be reset and restored to the documented known
    state.

## 21. Required deliverables from OpenCode

OpenCode must produce:

1.  This `DEMO_DATA.md` implemented as the governing demo-data
    specification.
2.  Version-controlled seed definitions and a deterministic seed runner.
3.  A safe demo-only reset mechanism.
4.  Demo asset inventory and Supabase Storage upload/mapping procedure.
5.  A seed verification command with relationship and business-invariant
    checks.
6.  A private/local demo account credential setup process.
7.  A judge-facing walkthrough with account labels and scenario
    references, excluding secrets.
8.  Automated tests for seed idempotency, environment safety, data
    integrity, and key scenario coverage.

## 22. Relationship to other project documents

This document complements, and does not replace:

-   `PRD.md`: Product behaviour and business requirements.
-   `IMPLEMENTATION_PLAN.md`: Phase sequencing and completion criteria.
-   `ARCHITECTURE.md`: Application boundaries and backend modules.
-   `DATABASE.md`: Authoritative schema, constraints, relationships, and
    migrations.
-   `API_SPECIFICATION.md`: API contracts used by all clients.
-   `SECURITY.md`: Authorization, privacy, secrets, and data protection.
-   `UI_UX_GUIDELINES.md`: Presentation and asset usage.
-   `INTEGRATIONS.md`: Razorpay, Supabase Storage, OSM/OSRM,
    OpenWeather, Google OAuth, and Groq.
-   `VOICE_ASSISTANT.md`: Voice subsystem and benchmark requirements.
-   `TESTING.md`: Automated and end-to-end test strategy.
-   `DEPLOYMENT.md`: Environment configuration and deployment safety.
-   `AGENTS.md`: OpenCode execution rules.

If a demo-data choice conflicts with a confirmed PRD rule, the PRD wins.
If the final schema differs from the conceptual model, update the seed
implementation to match `DATABASE.md` without weakening the business
invariants.

------------------------------------------------------------------------

**Core instruction to OpenCode:** Build a realistic, repeatable,
database-backed demonstration environment. Never hardcode mock business
data into the apps. The Customer App, the shared Vendor & Delivery Agent
App, and the Super Admin dashboard must all display data retrieved from
the Go API and PostgreSQL, using the same business rules and authorization
as the real system.

---

## 23. Detailed seed architecture

### 23.1 Separation of seed definitions and execution

Keep the seed system separate from production request handlers and UI code.

Recommended logical structure (adapt to the repository's actual Go layout):

```text
cmd/
  seed/
    main.go
internal/
  seed/
    config.go
    runner.go
    registry.go
    personas.go
    geography.go
    catalogue.go
    inventory.go
    orders.go
    payments.go
    delivery.go
    udhaar.go
    finance.go
    reviews.go
    audit.go
    assistant.go
    assets.go
    validate.go
    reset.go
```

This is a proposed organization, not a mandate to create duplicate packages. If the repository already has a seed runner, extend it rather than creating another one.

The seed runner should have explicit operations:

- `apply`: insert or reconcile the standard dataset.
- `verify`: inspect the current demo database and report invariant/scenario coverage.
- `manifest`: print the expected seed manifest without changing data.
- `reset`: remove only demo-owned records, with explicit confirmation.
- `status`: report seed version, batch identifier, last successful run, and dataset completeness.

The exact command syntax is implementation-dependent. Do not claim these commands exist until implemented.

### 23.2 Seed dependency graph

Seed in dependency order. A recommended order is:

1. Seed batch / dataset registry.
2. Global configuration required by the demo.
3. Supported service areas and PIN codes.
4. Roles and demo users.
5. Customer profiles and addresses.
6. Vendor applications and approved vendor profiles.
7. Delivery-agent applications and approved agent profiles.
8. Categories.
9. Products and variants.
10. Inventory/stock records.
11. Vendor operating settings.
12. Udhaar account/relationship configuration.
13. Historical order headers and line items.
14. Stock reservation/consumption records.
15. Payment records and provider references.
16. Delivery requests, assignments, and delivery events.
17. Udhaar ledger entries and balance snapshots, if snapshots are part of the schema.
18. Commission and agent earning records.
19. Payout records.
20. Reviews and moderation state.
21. Audit events.
22. Assistant sessions and safe, non-sensitive demonstration messages.
23. Asset references.
24. Final verification.

Respect actual foreign-key dependencies in `DATABASE.md`. If a table is not part of the final schema, do not invent it merely to follow this sequence.

### 23.3 Transaction boundaries

- Use transactions for tightly related record groups where practical.
- Do not wrap the entire large seed operation in one transaction if that creates long locks or makes recovery difficult.
- Track completed seed stages and their batch identifier.
- On failure, report the failed stage and preserve enough metadata to retry safely.
- Use upsert only where the conflict target and update semantics are understood.
- Do not overwrite operational changes made by a judge during a live demo unless the owner explicitly requests a reset.
- Make `apply` safe to re-run after partial failure.

### 23.4 Seed versioning

Maintain a seed dataset version independent of the database migration version.

For example:

```text
dataset_key: vendorsaathi_judge_demo
dataset_version: 2
seed_batch_id: stable-or-generated-batch-id
applied_at: UTC timestamp
application_commit: source commit
```

The exact registry columns must match `DATABASE.md`. The seed runner should detect whether the dataset is older, current, or newer than the implementation expects.

Do not silently downgrade a demo dataset. A seed version change that removes or changes records must be explicit and documented.

---

## 24. Demo data contract and provenance

### 24.1 Synthetic data only

All demo identities and personal details must be fictional.

- Do not copy real customer names, phone numbers, addresses, email addresses, identity documents, or payment details.
- Use reserved/example domains for email identifiers.
- Use clearly fictional phone numbers that cannot accidentally contact real people.
- Use synthetic agent licence documents with a visible demo watermark where appropriate.
- Do not use real Aadhaar, PAN, driving licence, bank account, or other government identity data.
- Do not use real payment credentials.
- Do not include real customer conversations or voice recordings.

### 24.2 Marking demo records

The dataset must be distinguishable operationally, not merely by a name containing the word "demo".

Use the final schema's approved ownership mechanism, such as a seed registry, dataset identifier, or isolated demo database. Where business records are created by normal API workflows during a live presentation, they must still be attributable to the demo environment and reset policy.

### 24.3 Provenance manifest

Create a machine-readable manifest alongside the seed definitions. It should describe:

- Dataset name and version.
- Supported application release/commit.
- Expected persona counts.
- Expected vendor/agent lifecycle states.
- Category and product counts.
- Required order scenarios.
- Expected payment methods and states.
- Required delivery scenarios.
- Udhaar relationships and ledger scenarios.
- Reviews and audit-event coverage.
- Asset keys required.
- External integration dependencies.
- Validation rules and expected totals.

The manifest must not contain passwords, API keys, or private document bytes.

### 24.4 Demo data must not impersonate provider events

Seeded payment rows may represent historical demonstration scenarios only when clearly marked as seeded/synthetic and consistent with the payment adapter's rules. They must not masquerade as verified Razorpay webhook events.

For a live payment walkthrough, use Razorpay Test Mode and the actual server-side verification path. If the provider is unavailable, show an explicit unavailable/test-environment message rather than inserting a fake success.

The same principle applies to OSRM, OpenWeather, and Groq: seed historical business facts where appropriate, but do not fabricate a live provider response.

---

## 25. Persona and account implementation details

### 25.1 Super Admin

Provide one active Super Admin persona.

The account must:
- Have the Super Admin role assigned through the normal role model.
- Be able to authenticate through the Admin Login flow.
- Have no client-side privilege bypass.
- Be able to access only the Admin capabilities allowed by the PRD.
- Generate audit events for sensitive administrative operations.
- Use a demo-only credential setup process.

Do not create multiple Super Admins merely to make the dashboard appear populated.

### 25.2 Customer personas

Provide 3–5 active customers with deliberately different states:

- Customer with ordinary completed order history.
- Customer with current/pending order activity.
- Customer with an eligible Udhaar relationship and ledger history.
- Customer with reviews and order history.
- Optional customer with no Udhaar eligibility or no prior orders.

Customer records should have fictional service-area addresses. Do not expose one customer's private order or Udhaar data to another customer.

### 25.3 Vendor personas

At minimum:

- Vendor A: approved and Online, supports Delivery and Pickup.
- Vendor B: approved and Offline, remains discoverable but cannot accept new orders.
- Pending vendor applicant: visible in Admin review.
- Optional rejected applicant: visible in application history.

Each approved vendor must have:
- A profile and service location.
- Valid operating settings.
- Catalogue categories/products.
- Inventory records.
- Delivery/Pickup configuration.
- Commission configuration snapshot behaviour.
- Order history.
- At least one operational dashboard metric.

The Offline vendor must not receive or accept new orders. Do not create a demo exception that bypasses this rule.

### 25.4 Delivery-agent personas

At minimum:

- Agent A: approved, available, no active delivery.
- Agent B: approved and available for assignment-race demonstrations.
- Optional approved agent with an active delivery, respecting the configured active-delivery cap.
- Pending agent applicant with a synthetic private licence document.
- Optional rejected applicant.

Each approved agent should have:
- A valid profile and service area.
- Approved verification status.
- Availability status.
- Historical delivery records.
- Earning records consistent with completed work.
- No fabricated bank payout or automatic payout behaviour.

### 25.5 Credential handoff

The seed runner may:
- Read password values from a local ignored secret file; or
- Generate one-time demo passwords and write them to a protected local output file.

It must not:
- Commit plaintext passwords.
- Print password hashes as credentials.
- Log secrets in CI.
- Use the same credentials in production.
- Create an authentication bypass for demo mode.

The private operator guide should identify accounts by persona label. It should be stored separately from public documentation if it contains credentials.

---

## 26. Geography and location fixture requirements

### 26.1 Realistic but fictional service geography

Use one coherent demonstration geography and a small number of nearby service areas. The exact city, PIN codes, coordinates, and service radius should be owner-confirmed or selected as synthetic demo fixtures.

Do not infer a real vendor's or agent's exact home address.

### 26.2 Coordinate integrity

Where coordinates are needed:

- Use valid latitude/longitude ranges.
- Ensure vendor/customer/agent coordinates correspond to the chosen demo service area.
- Avoid placing a vendor in one region and its associated service PIN code in a distant unrelated region.
- Keep fixture coordinates stable across seed runs.
- Clearly identify fixtures as synthetic if they are not intended to represent real locations.

### 26.3 Routing and delivery fees

The PRD uses OSRM road distance for distance-based delivery and agent earning calculations.

- Do not calculate production-style delivery charges from straight-line distance.
- Do not insert fake OSRM results as if they came from a live provider.
- For automated tests, deterministic route fixtures may be used through the test adapter.
- For a live demo, call the configured OSRM service and display the actual returned route distance or an explicit failure.
- Store any historical distance snapshot only when the final schema and business rules require it, and label the provenance correctly.
- Do not show a customer-facing live tracking map or ETA; those are outside the approved scope.

---

## 27. Product catalogue and image data quality

### 27.1 Catalogue diversity

Use realistic products across the approved global categories. Include a mix of:
- Products with one simple price.
- Products with variants.
- Products with differing stock levels.
- Available products.
- Out-of-stock products.
- Manually unavailable products.
- Soft-deleted or inactive products where the schema supports them.

Do not add vendor-created categories if the PRD excludes them.

### 27.2 Price and stock integrity

- Prices must be positive and use the database's defined precision.
- Do not introduce GST/tax line items.
- Variant pricing must match the final catalogue model.
- Stock quantities must be non-negative unless the schema explicitly models a controlled adjustment.
- Stock reservations must reconcile with pending accepted orders.
- Completed orders must have correct stock consumption.
- Rejected/cancelled/expired orders must release reservations according to the actual state machine.
- Failed delivery restoration must follow the PRD and inventory rules.

### 27.3 Images

Use supplied assets from root `product_images/` where available.

- Do not assume a filename maps to a particular product without inspecting it.
- Build an asset manifest mapping source file to product/banner/category/brand use.
- Upload to the appropriate Supabase Storage bucket.
- Persist object keys or approved references in PostgreSQL.
- Use public access only for assets approved for public display.
- Keep private verification documents in private storage.
- Do not seed a local path as the product image URL.
- Do not generate substitute images without owner approval if supplied assets exist.

If a product has no approved image, use the product UI's designed no-image state rather than an unrelated photo.

---

## 28. Order scenario matrix and lifecycle integrity

### 28.1 Required scenario coverage

The 15–25 suggested orders must cover the following scenarios where supported by the final PRD state machine:

| Scenario | Seeded/historical state | What the judge should be able to inspect |
|---|---|---|
| New/placed | Placed or awaiting vendor action | Customer order detail and vendor incoming queue |
| Vendor accepted | Accepted; payment pending where applicable | Acceptance and payment initiation rules |
| Preparing | Preparing | Vendor preparation workflow |
| Ready for pickup | Ready, pickup fulfilment | Pickup-ready status and zero pickup fee |
| Completed pickup | Terminal completed pickup | Order history and payment reconciliation |
| Ready for delivery | Ready; delivery request eligible | Delivery request creation at correct state |
| Active delivery | Accepted/assigned/in progress | Agent active delivery view |
| Delivered | Terminal delivered | Customer order history and agent earnings |
| Vendor rejected | Rejected | Rejection reason and reservation release |
| Vendor timeout | Timed out | Persisted 10-minute response deadline outcome |
| UPI timeout | Payment timed out | Payment failure/expiry without false success |
| Payment failure | Failed/abandoned | Order/payment consistency |
| Cancelled | Cancelled at an allowed transition | Cancellation audit and stock treatment |
| Failed delivery | Failed delivery | Return/stock/Udhaar handling as defined |
| Udhaar order | Approved credit transaction | Credit limit and ledger balance |
| Cash collection/handover | Cash flow in appropriate state | Agent-to-vendor confirmation |
| Offline vendor attempt | No accepted new order | Offline vendor remains discoverable but cannot accept |

Do not force every scenario into a state combination that the state machine disallows. If the schema distinguishes order state, payment state, fulfilment state, and delivery state, seed them independently but consistently.

### 28.2 State machine source of truth

The final order state machine in `PRD.md`, `DATABASE.md`, and `API_SPECIFICATION.md` governs valid combinations.

Seed code must not invent state transitions or directly bypass transition rules simply to make a scenario appear in a dashboard.

For a historical record that must be seeded in a terminal state, insert the consistent history/event records required by the schema and validator. For a live walkthrough, create the order through the normal API and progress it through real endpoints.

### 28.3 Deadline scenarios

Vendor response, UPI payment, and delivery acceptance windows are 10-minute rules in the approved scope.

- Seeded historical timed-out records should have a deadline and terminal event consistent with the final schema.
- Do not create a pending record whose deadline is already expired unless the demo scenario specifically intends to test expiry processing.
- For live walkthroughs, create fresh records with real server timestamps.
- Do not freeze or disable the timer worker to preserve a pending scenario.
- Do not rely on the local device clock.
- Verify pending deadlines survive API/worker restart.

### 28.4 Customer-visible order history

Customer history should show only records belonging to that customer. Do not seed a shared account or frontend shortcut that exposes every demo customer's orders to all users.

---

## 29. Inventory, payment, and financial reconciliation

### 29.1 Inventory ledger/reconciliation

For each seeded product/variant, verify the final stock model's invariant.

At minimum, reconcile:
- Opening/initial stock.
- Stock adjustments.
- Reserved stock.
- Consumed stock.
- Released reservations.
- Restored stock for valid failed/cancelled flows.

The exact equation depends on the schema's representation. Document the chosen invariant in the seed validator and test it against the real inventory service.

### 29.2 Payment scenarios

Use Razorpay Test Mode for live payment demonstrations.

Seeded historical payment records may demonstrate:
- Pending.
- Failed.
- Timed out.
- Verified test-mode success only when genuine provider verification evidence exists or the record is explicitly a synthetic historical fixture not represented as a real provider-confirmed transaction.

Never label a locally fabricated record as a real Razorpay-verified payment.

### 29.3 Payment idempotency

- Seed provider references only where their provenance is clear.
- Do not reuse a live provider payment identifier.
- Ensure each order/payment relationship obeys the schema's uniqueness constraints.
- Ensure duplicate webhook simulation happens in automated tests, not by seeding duplicate successful payment rows.
- Ensure payment state and order state agree.

### 29.4 Cash collection and handover

The dataset should include at least one completed cash collection/handover scenario and, if useful, one pending handover scenario.

Verify:
- Cash collection is linked to the correct order/delivery.
- Handover confirmation is attributable to the required party.
- No record is marked handed over without the required confirmation.
- Cash is not counted twice in vendor or agent totals.
- Audit events exist for sensitive confirmation steps.

### 29.5 Commission and agent earnings

- Use the commission/rate configuration defined by the project.
- Snapshot the applicable configuration at the point required by the business model.
- Calculate agent earnings according to the PRD's minimum-pay and per-kilometre rule.
- Use actual OSRM distance for live provider-backed calculations.
- Use deterministic route fixtures only in automated tests.
- Reconcile earning entries to completed eligible deliveries.
- Do not create automatic bank payouts or vendor marketplace settlement workflows excluded from scope.
- Payout records in demo data must represent the approved manual/recordkeeping state only; do not imply a payment transfer occurred if it did not.

### 29.6 Udhaar ledger

- Seed 3–5 customer/vendor credit relationships as supported by the final schema.
- Seed debit, repayment, partial repayment, and reversal examples.
- Ensure the running balance equals the immutable ledger postings.
- Ensure the credit limit is not exceeded by valid accepted transactions.
- Include at least one customer with no credit eligibility.
- Do not expose internal ledger details to customers/vendors if the PRD limits those views to the Udhaar balance.
- Do not create a demo-only path that edits balances directly without ledger entries.

---

## 30. Dashboard and historical reporting data

### 30.1 Database-backed metrics

Every Admin, Vendor, and Delivery Agent dashboard metric must be calculated from persisted records through backend queries/services.

Examples include:
- Total order count.
- Orders by status.
- Sales totals for the selected period.
- Product count and stock summary.
- Vendor approval counts.
- Delivery-agent availability and activity.
- Delivery completion/failure counts.
- Udhaar outstanding balance.
- Commission totals.
- Agent earning totals.
- Payout records/status.
- Review counts and moderation state.

Do not hardcode the displayed totals or chart series in React/Flutter.

### 30.2 Historical coverage

Use timestamps distributed across:
- Current day.
- Previous days.
- Current week.
- Previous week.
- Current month.
- Previous month.

Use the application timezone policy consistently. Store timestamps in UTC and render them in the appropriate local timezone.

### 30.3 Avoid misleading analytics

- Do not create impossible totals.
- Do not include cancelled orders as completed sales unless the metric definition explicitly says so.
- Do not count failed payments as revenue.
- Do not double-count refunds, cash handovers, or agent earnings.
- Make report date ranges explicit.
- Use the backend's agreed metric definitions.
- Do not add predictive analytics or AI forecasting; those are excluded.

### 30.4 Stable chart output

Seed data should make charts non-empty and understandable, but the chart values must come from actual database query results. The same dataset and same date filter should produce repeatable results unless live demo actions have changed the data.

---

## 31. Localization and accessibility demo coverage

### 31.1 UI languages

The PRD requires complete UI localization in:
- English.
- Kannada.
- Hindi.

English is the default. First launch must present language selection with English preselected. Users must be able to change language without logging out, and the selection must persist.

Seeded content should include language-neutral structured values where possible. Where translated product/category copy is supported, use reviewed translations rather than machine-generated placeholder text presented as final copy.

### 31.2 Tap-to-Read

The optional Tap-to-Read feature is separate from the AI Voice Assistant.

Demo coverage must show:
- Feature is off by default.
- User can enable and disable it.
- Tapping a supported UI element speaks its accessible label/content in the selected UI language.
- Speech can be stopped and speech rate controlled where supported.
- Normal UI action still works.
- Sensitive values are not spoken automatically.
- TalkBack remains independent and compatible.

Do not create seeded sensitive content that is spoken automatically during the walkthrough.

### 31.3 AI Voice Assistant

Seed 3–5 safe assistant sessions or use live queries through the real assistant API.

- Do not seed raw audio.
- Do not store sensitive personal conversation content.
- Use synthetic sample text only.
- Include English, Kannada, and code-mixed examples.
- Include one read-only query.
- Include one safe navigation/help query.
- Include one sensitive action that remains pending explicit confirmation.
- Include a provider unavailable/fallback state only when it reflects actual configured provider status or an explicitly labelled test fixture.

The actual assistant benchmark dataset is defined by `VOICE_ASSISTANT.md`; demo sessions are not a substitute for the 150+ utterance benchmark.

---

## 32. Seed verification and invariant engine

### 32.1 Verification categories

The verification command should produce pass/fail results for:

**Environment**
- Correct `APP_ENV`.
- Correct database identity.
- Correct storage project/bucket.
- Demo seed/reset enabled only where intended.

**Identity**
- Exactly one intended Super Admin.
- Required customer/vendor/agent personas exist.
- Role assignments are valid.
- No duplicate demo emails/unique identifiers.

**Catalogue**
- Expected category/product counts.
- Products belong to approved vendors.
- Variant references are valid.
- Prices and stock are valid.
- Image references resolve or are reported as missing.

**Orders**
- Every order has a valid customer/vendor relationship.
- Line items belong to the order and correct product/variant.
- State combinations are valid.
- Payment method/state is valid.
- Required event/history records exist.

**Inventory**
- Stock and reservation invariants reconcile.
- No unintended negative available stock.
- Cancelled/rejected/expired orders release reservations as specified.

**Payments**
- No fake provider-confirmed success.
- Provider identifiers are unique where required.
- Webhook/verification metadata is consistent.
- No duplicate payment side effects.

**Delivery**
- Delivery requests reference eligible orders.
- Assignment uniqueness is respected.
- Active-delivery cap is respected.
- GPS records follow retention policy.
- Earnings reconcile to eligible completed deliveries.

**Udhaar**
- Credit relationships are valid.
- Ledger entries reconcile to balances.
- Credit limits are respected.
- Repayments and reversals are correctly linked.

**Finance**
- Commission calculations match the applicable configuration snapshot.
- Cash handover has required confirmation.
- Payout records do not imply unsupported automatic transfer.

**Privacy**
- Private licence documents remain private.
- Cross-customer, cross-vendor, and cross-agent access tests pass.
- No raw audio or secrets are stored in seeded sessions.

**Presentation**
- Required judge scenarios have usable records.
- Admin overview metrics are non-empty.
- Vendor and agent dashboards have meaningful data.
- Landing page and Admin Login → Dashboard flow work.

### 32.2 Verification output

The verification report should include:
- Environment name.
- Database/project identifier in a sanitized form.
- Seed dataset version.
- Last applied seed batch.
- Expected and actual counts.
- Passed checks.
- Failed checks.
- Warnings.
- Missing asset keys.
- Missing scenario coverage.
- Suggested remediation.

Never print connection strings, passwords, service-role keys, private URLs, or document contents.

### 32.3 CI integration

Run verification against a disposable demo-like database in CI.

CI must fail when:
- Seed execution is not idempotent.
- Foreign keys are invalid.
- State invariants fail.
- Required scenario coverage is missing.
- Demo reset safety checks fail.
- Sensitive information is present in seed fixtures.
- Any frontend fixture is being used as the source of real dashboard/product/order data.

---

## 33. Reset, refresh, and live-judge session policy

### 33.1 Reset modes

Prefer distinct modes:

- **Verify only:** read-only checks.
- **Apply/reconcile:** insert/update expected records without deleting unrelated records.
- **Full demo reset:** destructive removal of demo-owned records followed by reseeding.
- **Refresh assets:** re-upload or reconcile approved asset objects without resetting business data.

Do not combine all operations into one ambiguous command.

### 33.2 Full reset requirements

Before full reset:
1. Confirm `APP_ENV=demo`.
2. Confirm the database project/host matches the registered demo environment.
3. Confirm the storage project/bucket matches the demo environment.
4. Require an explicit destructive confirmation argument.
5. Check for active judging/demo sessions if the system tracks them.
6. Create a reset audit record where appropriate.
7. Delete only records owned by the demo dataset in dependency-safe order.
8. Reapply the known dataset version.
9. Run the complete verification suite.
10. Print a sanitized summary.

### 33.3 Live demo mutation policy

During a judge presentation, judges may create or change records through the application. Do not automatically reseed on API startup or every deployment.

A reset must be an operator-controlled action. If the demo needs to be restored between sessions, use the documented reset runbook and verify the result before the next presentation.

### 33.4 External side effects

Resetting local/demo business data does not automatically reverse external provider events.

- Do not assume Razorpay test transactions can be erased.
- Do not reuse provider identifiers.
- Do not trigger refunds or external payment actions as a side effect of a database reset.
- Do not delete external storage objects unless the reset process can prove they are demo-owned and safe to remove.
- Keep a record of external test references needed for reconciliation.

---

## 34. Performance and dataset sizing

### 34.1 Dataset scale

Use the minimum counts in Section 18 as a starting target. The objective is credible functional coverage, not artificial scale testing.

### 34.2 Performance demonstration

The PRD's simple API read target is p95 under 500 ms under an agreed demonstration load, excluding external provider latency and complex reports. Seed data alone does not prove that target.

Performance verification must:
- Define the request mix.
- Define concurrent users.
- Separate database/API time from external provider latency.
- Record environment/instance size.
- Use repeatable test data.
- Avoid claiming production-scale capacity from a small judge dataset.

### 34.3 Avoid unnecessary data volume

Do not seed thousands of meaningless products/orders just to make charts look impressive. Keep the dataset inspectable and consistent with the demonstration purpose.

---

## 35. Operational ownership and maintenance

### 35.1 Dataset owner

Assign a maintainer responsible for:
- Dataset version changes.
- Synthetic persona consistency.
- Judge walkthrough updates.
- Seed verification.
- Asset manifest maintenance.
- Demo credential rotation.
- Demo reset readiness.

### 35.2 Updating the dataset

When schema or product behaviour changes:
1. Update `DATABASE.md` and migration implementation as appropriate.
2. Update seed definitions.
3. Update scenario coverage.
4. Update expected counts/manifest.
5. Update verification invariants.
6. Run clean seed and idempotency tests.
7. Run the judge walkthrough.
8. Update this document and the private operator guide.

### 35.3 No hidden demo-only product behaviour

A demo dataset may contain prepared records, but the application must use the same business rules as the real product. Do not add:
- Demo-only authorization bypasses.
- Fake successful payments.
- Fake stock transitions.
- Fake agent assignments.
- Hidden role switching.
- Mock dashboard totals.
- Fake provider health.
- A separate frontend-only demo data API.

---

## 36. Final OpenCode execution checklist

Before considering the demo-data work complete, OpenCode must provide evidence for each item:

- [ ] Existing seed implementation and database schema inspected.
- [ ] Demo dataset version/registry implemented or an equivalent ownership strategy documented.
- [ ] Synthetic personas created for all four roles.
- [ ] Required vendor and agent application states represented.
- [ ] Categories, products, variants, and inventory seeded.
- [ ] Orders cover all required valid lifecycle scenarios.
- [ ] Payment states and provider provenance are valid.
- [ ] Delivery requests and assignments are consistent.
- [ ] Udhaar ledger balances reconcile.
- [ ] Commission, earnings, cash handover, and payout records reconcile.
- [ ] Reviews and moderation states are valid.
- [ ] Audit events cover important administrative and financial actions.
- [ ] Assistant examples are safe and privacy-preserving.
- [ ] Supplied `product_images/` assets are inventoried and mapped.
- [ ] Storage object keys are persisted; local paths are not used in deployed records.
- [ ] Private verification documents are protected.
- [ ] Seed apply is idempotent.
- [ ] Seed reset is demo-only and requires explicit confirmation.
- [ ] Verification command checks business invariants and scenario coverage.
- [ ] CI tests seed idempotency and reset safety.
- [ ] Customer App, shared Vendor & Delivery Agent App Vendor-role and Agent-role, and Super Admin walkthroughs pass through real APIs.
- [ ] Landing page is preserved and Super Admin can enter the dashboard.
- [ ] No excluded PRD feature has been introduced to make the demo appear richer.

---

## 37. Final acceptance criteria

The VendorSaathi demo dataset is complete only when:

1. All demonstration business content is stored in PostgreSQL.
2. Flutter and React obtain demo content from the Go API.
3. Seed definitions are version-controlled and reproducible.
4. Re-running seed does not create duplicates or overwrite live judge activity unexpectedly.
5. Demo reset is restricted to the isolated demo environment and demo-owned records.
6. All four roles have useful, secure demo personas.
7. Vendor, catalogue, order, payment, inventory, delivery, Udhaar, finance, review, audit, localization, accessibility, and voice scenarios are represented.
8. Every seeded relationship satisfies the final database constraints.
9. Business state transitions and financial calculations remain valid.
10. External provider outcomes are never fabricated.
11. Supplied assets are used through Supabase Storage references.
12. Dashboard metrics and reports are calculated from persisted records.
13. The dataset can be restored to a known state using the documented procedure.
14. Judge walkthroughs can be completed using the documented personas and records.
15. Automated verification passes and produces a sanitized report.

**Core implementation instruction:** Build a realistic, repeatable, fully database-backed demonstration environment. Do not populate the UI with mock arrays or bypass the actual business logic. The same Go API, PostgreSQL schema, authorization rules, validations, transactions, state machines, and integration boundaries must power both demo and normal application workflows.
