# VendorSaathi — Database Design and PostgreSQL Specification

**File:** `DATABASE.md`  
**Source baseline:** VendorSaathi Full PRD v2.1 — 29 November 2026  
**Database:** PostgreSQL on Supabase  
**Backend owner:** Go API hosted on Render  
**Status:** Detailed implementation specification  
**Audience:** OpenCode, Go backend engineers, database engineers, QA and project owner

---

## 1. Purpose

This document specifies the database architecture for VendorSaathi. It defines the logical data model, entity responsibilities, recommended PostgreSQL tables and columns, data types, keys, relationships, constraints, indexes, transactional invariants, migration approach, seed-data boundaries and database verification requirements.

The PRD defines the product entities and required invariants. It does not prescribe every SQL column name, enum representation, index name or normalization choice. Therefore:

- **PRD requirement** means the behaviour or entity is explicitly required by the product source.
- **Recommended schema** means a concrete engineering proposal to implement that requirement safely.
- **TBD** means an owner/provider/implementation detail remains unresolved and must not be silently invented.
- A recommended field may be renamed to match the existing repository, but its business meaning and integrity requirement must remain intact.

`DATABASE.md` is the detailed schema reference. The Go API remains the only normal application writer for business data. Flutter and React clients must not connect directly to PostgreSQL or write business tables.

---

## 2. Source authority and non-negotiable data rules

### 2.1 Source precedence

1. Owner-confirmed decisions.
2. VendorSaathi PRD v2.1.
3. This schema design for implementation details.
4. Existing repository migrations and deployed database state, after they have been inspected.
5. New engineering recommendations, clearly recorded as such.

If the existing database contains useful tables or data, inspect and map them before proposing destructive changes. Never drop or recreate a working database merely to match this document.

### 2.2 Confirmed product data rules

The database must support these rules:

1. One customer address record per customer in the initial version.
2. One order belongs to exactly one vendor.
3. Product variants have individual prices but share parent product stock.
4. Inventory reservation references are keyed to order items.
5. Stock is reserved atomically at Vendor acceptance.
6. Stock is released/restored on eligible rejection, cancellation or failed delivery.
7. Successful pickup/delivery consumes reserved stock exactly once.
8. One delivery request has at most one winning Agent assignment.
9. Agent active-delivery count cannot exceed the configured cap.
10. Delivery request is created only after Vendor marks the accepted order Ready.
11. Delivery request expires after 10 minutes if no Agent accepts.
12. UPI payment begins only after Vendor acceptance and has a 10-minute payment window.
13. Payment is Paid only after server-side Razorpay verification.
14. Customer Udhaar limit cannot be exceeded.
15. Udhaar credit, repayment and reversal postings must be consistent and idempotent.
16. Customer and Vendor UI see current Udhaar balance only, not the detailed ledger.
17. Vendor customer list exposes customer name, phone and current Udhaar balance only.
18. Only the latest Agent location is stored; no route history is retained.
19. Agent GPS updates occur every 30 seconds during active deliveries only.
20. Financial records must reconcile to their source transactions.
21. Money uses fixed-precision decimal values, never floating-point.
22. Timestamps are stored in UTC.
23. State-changing operations and provider webhooks use idempotency protection.
24. Historical orders preserve product, variant, price, commission and fee snapshots.
25. Admin pricing/refund/payout/approval operations are auditable.

### 2.3 Explicitly excluded database scope

Do not add tables/features for:

- Loyalty points, coupons or promotional wallets.
- GST calculations or tax filing.
- Split tender.
- Automated marketplace split settlement.
- Automated Agent bank payouts.
- Customer live tracking history or route history.
- Customer-facing ETA history.
- Vendor-created categories.
- Per-variant stock.
- Multiple product images per product.
- Predictive analytics or recommendation models.
- Push/SMS/general order email notifications.
- Offline-first order synchronization.
- Customer detailed Udhaar ledger access.
- PDF/Excel report export jobs.

A table for weekly Agent payout records is required; this is a record/settlement workflow, not automated bank payout.

---

## 3. Database design principles

### 3.1 PostgreSQL as source of truth

PostgreSQL on Supabase stores authoritative application state, including identity references, account lifecycle, catalogue, stock, orders, payments, Udhaar, delivery, finance, reviews, audit and assistant records.

This is one shared database for both the Customer App and the Vendor & Delivery Agent App. User identity, roles and profile records remain canonical in `users` and the tables below; do not create per-app user accounts or duplicate identity/profile tables because there are two Android apps.

The backend must:
- Validate caller identity and permissions.
- Apply domain rules.
- Use transactions for multi-record operations.
- Enforce idempotency.
- Return normalized results.
- Avoid direct table access from mobile/web clients.

### 3.2 Naming conventions

**Recommended:**
- Table names: `snake_case`, plural nouns.
- Column names: `snake_case`.
- Primary key: `id`.
- Foreign keys: `<referenced_entity>_id`.
- Timestamps: `created_at`, `updated_at`, plus domain-specific timestamps.
- Soft deletion: `deleted_at` or a domain-specific timestamp such as `soft_deleted_at`.
- Boolean fields: `is_...`, `has_...`, or clear state names.
- Constraints: `ck_<table>_<rule>`.
- Foreign keys: `fk_<table>_<column>`.
- Unique constraints/indexes: `uq_<table>_<columns>`.
- Ordinary indexes: `ix_<table>_<columns>`.

Keep names consistent with existing migrations if the repository already has a convention.

### 3.3 Primary keys

**ENGINEERING RECOMMENDATION:** Use UUID primary keys for externally referenced domain records. PostgreSQL `uuid` is suitable for distributed clients and API resource identifiers.

- Generate UUIDs in Go or PostgreSQL consistently.
- Do not expose sequential internal IDs for private resources.
- Use natural keys only where the PRD requires uniqueness, such as PIN code, email identity, provider reference or idempotency key.

### 3.4 Time handling

- Use `timestamptz` for timestamps.
- Store all instants in UTC.
- Convert to the configured display timezone in clients.
- Use database time for authoritative expiry comparisons where possible.
- Keep both `created_at` and `updated_at` on mutable records.
- Preserve immutable event timestamps for payment verification, acceptance, pickup, delivery, failure, refund and audit.

### 3.5 Monetary values

**Recommended PostgreSQL type:** `numeric(12,2)` for INR amounts, unless the project selects a documented larger precision.

Rules:
- Never use `real`, `double precision` or Go `float32`/`float64` for money.
- Use a decimal library or integer minor-unit representation in Go consistently.
- Define rounding once in the pricing/payment service.
- Store calculated snapshots in order/payment/earning records.
- Store currency code explicitly where provider/payment integration needs it; default product currency is expected to be INR, but make the assumption explicit in configuration/schema.

### 3.6 Enumerated values

Use either:
- PostgreSQL enum types for stable, tightly controlled state sets; or
- `text` plus `CHECK` constraints for easier forward-compatible migrations.

**Recommendation:** Prefer `text` plus named `CHECK` constraints for business states that may evolve during implementation. Use constants in Go to avoid string drift.

### 3.7 JSONB usage

Use JSONB only for bounded, genuinely variable provider payload metadata, structured audit snapshots, or assistant tool arguments/results after redaction. Do not use JSONB as a substitute for relational columns for users, orders, money, inventory, payments, credit or assignments.

Never store secrets, full payment credentials, raw licence image bytes or raw audio in JSONB.

---

## 4. Entity relationship overview

```mermaid
erDiagram
    users ||--o| customer_profiles : has
    users ||--o| vendors : owns
    users ||--o| delivery_agents : operates
    users ||--o{ user_roles : assigned
    roles ||--o{ user_roles : grants

    customers ||--o| customer_addresses : has
    vendors ||--o{ products : owns
    categories ||--o{ products : classifies
    products ||--o{ product_variants : offers

    customers ||--o{ orders : places
    vendors ||--o{ orders : receives
    orders ||--|{ order_items : contains
    order_items ||--o{ stock_reservations : reserves

    orders ||--o{ payments : has
    payments ||--o{ refunds : may_have
    orders ||--o| delivery_requests : may_create
    delivery_requests ||--o| delivery_assignments : wins
    delivery_agents ||--o{ delivery_assignments : accepts

    vendors ||--o{ vendor_customer_credit : grants
    customers ||--o{ vendor_customer_credit : receives
    vendor_customer_credit ||--o{ credit_transactions : records

    orders ||--o{ agent_earning_entries : generates
    delivery_agents ||--o{ agent_earning_entries : earns
    delivery_agents ||--o{ agent_payout_items : included
    agent_payout_batches ||--o{ agent_payout_items : contains

    orders ||--o| reviews : may_receive
    users ||--o{ audit_logs : acts
    users ||--o{ assistant_sessions : owns
    assistant_sessions ||--o{ assistant_messages : contains
    assistant_sessions ||--o{ assistant_tool_logs : records
    assistant_sessions ||--o{ assistant_pending_actions : may_have
```

This diagram is conceptual. The exact foreign-key paths must be implemented consistently with the selected identity model.

---

## 5. Identity and access tables

## 5.1 `users`

**Purpose:** Canonical VendorSaathi user identity. A user can be a Customer, Vendor owner, Delivery Agent or Super Admin according to assigned roles and associated profile records.

| Column | Type | Null? | Rules / purpose |
|---|---|---:|---|
| `id` | `uuid` | No | Primary key |
| `name` | `varchar(160)` | No | Display name |
| `email` | `citext` or normalized `varchar(320)` | No | Unique verified/login email |
| `phone` | `varchar(20)` | Yes | Contact number; not an authentication identifier |
| `password_hash` | `text` | Yes | Null for accounts without password credential |
| `email_verified_at` | `timestamptz` | Yes | Required before email/password account becomes verified |
| `status` | `text` | No | `active`, `suspended`, or controlled lifecycle state |
| `preferred_language` | `text` | No | `en`, `kn`, `hi`; default `en` |
| `created_at` | `timestamptz` | No | UTC creation time |
| `updated_at` | `timestamptz` | No | UTC update time |
| `suspended_at` | `timestamptz` | Yes | Admin suspension timestamp |
| `suspension_reason` | `text` | Yes | Restricted Admin-only reason |

Constraints:
- Primary key on `id`.
- Unique normalized email.
- Email must be non-empty and normalized consistently.
- `preferred_language` limited to `en`, `kn`, `hi`.
- `status` limited to supported states.
- `password_hash` is never returned by API.
- A suspended Customer cannot create new activity, but transaction history remains.

**Implementation note:** PostgreSQL `citext` is optional. If extension management is not desired, store a normalized lowercase email column and enforce a unique index on it.

## 5.2 `roles`

**Purpose:** Role catalogue.

Suggested rows:
- `customer`
- `vendor`
- `delivery_agent`
- `super_admin`

| Column | Type | Null? | Rules |
|---|---|---:|---|
| `id` | `uuid` | No | Primary key |
| `code` | `varchar(50)` | No | Unique role key |
| `display_name` | `varchar(100)` | No | Internal/admin label |
| `created_at` | `timestamptz` | No | Creation time |

Roles are seeded as system data. Do not allow ordinary users to create or grant roles.

## 5.3 `user_roles`

**Purpose:** Assign one or more roles to a user while keeping the authorization model extensible.

| Column | Type | Null? | Rules |
|---|---|---:|---|
| `user_id` | `uuid` | No | FK to `users` |
| `role_id` | `uuid` | No | FK to `roles` |
| `assigned_by` | `uuid` | Yes | FK to Admin/user actor |
| `assigned_at` | `timestamptz` | No | UTC |
| `revoked_at` | `timestamptz` | Yes | Nullable revocation |

Constraints:
- Composite primary key or unique active assignment.
- Ensure one active assignment per user/role.
- Role grant/revocation is audited.
- Only authorized Admin workflow can grant privileged roles.

## 5.4 `auth_identities`

**Purpose:** Link email/password and Google OAuth identity to one canonical user.

| Column | Type | Null? | Rules |
|---|---|---:|---|
| `id` | `uuid` | No | Primary key |
| `user_id` | `uuid` | No | FK to `users` |
| `provider` | `text` | No | `password` or `google` |
| `provider_subject` | `varchar(255)` | Yes | Stable Google subject; null for password |
| `provider_email` | `varchar(320)` | Yes | Verified provider email |
| `created_at` | `timestamptz` | No | UTC |
| `last_used_at` | `timestamptz` | Yes | UTC |

Constraints:
- Unique `(provider, provider_subject)` where subject is not null.
- Prevent duplicate password identity for one user.
- Google identity linking must verify provider claims and matching verified email.
- Never store a Google password.
- Do not blindly merge accounts based on an unverified email.

## 5.5 `user_sessions` (recommended)

**Purpose:** Persist refresh/session revocation metadata if the selected token design requires it.

| Column | Type | Null? | Rules |
|---|---|---:|---|
| `id` | `uuid` | No | Primary key |
| `user_id` | `uuid` | No | FK to users |
| `token_hash` | `text` | No | Hash only; never store raw refresh token |
| `device_label` | `varchar(120)` | Yes | Optional descriptive label |
| `created_at` | `timestamptz` | No | UTC |
| `expires_at` | `timestamptz` | No | UTC |
| `revoked_at` | `timestamptz` | Yes | UTC |

If access tokens are stateless, this table may be limited to refresh-token families or removed after a documented session design decision.

## 5.6 `email_action_tokens` (recommended)

**Purpose:** Verification and password-reset token lifecycle.

| Column | Type | Null? | Rules |
|---|---|---:|---|
| `id` | `uuid` | No | Primary key |
| `user_id` | `uuid` | No | FK to users |
| `purpose` | `text` | No | `verify_email`, `reset_password` |
| `token_hash` | `text` | No | Hash of one-time token |
| `expires_at` | `timestamptz` | No | Expiry |
| `consumed_at` | `timestamptz` | Yes | Single-use enforcement |
| `created_at` | `timestamptz` | No | UTC |

Do not store raw action tokens. Verification/reset delivery is through a transactional email provider, which remains TBD.

---

## 6. Customer tables

## 6.1 `customer_profiles`

**Purpose:** Customer-specific profile information beyond canonical identity.

| Column | Type | Null? | Rules |
|---|---|---:|---|
| `id` | `uuid` | No | Primary key |
| `user_id` | `uuid` | No | Unique FK to users |
| `created_at` | `timestamptz` | No | UTC |
| `updated_at` | `timestamptz` | No | UTC |

The PRD requires name/email at account creation and phone/address later when needed. Keep name/email on `users` unless a clear existing schema requires a different mapping. Avoid duplicate mutable copies of name/email.

## 6.2 `customer_addresses`

**Purpose:** One saved Customer address in the initial version. The address provides the PIN-code location used for serviceability and vendor discovery.

| Column | Type | Null? | Rules |
|---|---|---:|---|
| `id` | `uuid` | No | Primary key |
| `customer_user_id` | `uuid` | No | Unique FK to `users` |
| `house_building` | `varchar(200)` | No | Address component |
| `street` | `varchar(200)` | No | Address component |
| `locality` | `varchar(160)` | No | Address component |
| `city` | `varchar(120)` | No | City |
| `state` | `varchar(120)` | No | State |
| `pincode` | `varchar(10)` | No | Preserve leading zeros |
| `latitude` | `numeric(10,7)` | Yes | Only if a validated PIN centroid/location is available |
| `longitude` | `numeric(10,7)` | Yes | Only if a validated PIN centroid/location is available |
| `created_at` | `timestamptz` | No | UTC |
| `updated_at` | `timestamptz` | No | UTC |

Constraints:
- Unique `customer_user_id` enforces one address.
- Pincode format validation must match the supported country configuration; the initial target is India.
- Do not invent precise coordinates from a PIN code. If a validated location source is not available, distance lookup must return an unavailable state rather than fabricate a coordinate.
- Address is private customer data and is not exposed to Vendor customer-management screens.

---

## 7. Vendor tables

## 7.1 `vendors`

**Purpose:** Vendor business profile and operating settings.

| Column | Type | Null? | Rules |
|---|---|---:|---|
| `id` | `uuid` | No | Primary key |
| `owner_user_id` | `uuid` | No | FK to users; unique for one initial Vendor profile per owner unless owner approves multi-shop |
| `business_name` | `varchar(180)` | No | Business name |
| `owner_name` | `varchar(160)` | No | Owner name |
| `phone` | `varchar(20)` | No | Contact |
| `email` | `varchar(320)` | No | Business/application email |
| `business_address` | `text` | No | Address |
| `latitude` | `numeric(10,7)` | Yes | Exact shop pin selected on map |
| `longitude` | `numeric(10,7)` | Yes | Exact shop pin selected on map |
| `approval_status` | `text` | No | `pending_review`, `approved`, `rejected`, `suspended` |
| `online_status` | `text` | No | `online`, `offline`; manual toggle |
| `delivery_enabled` | `boolean` | No | Independent toggle |
| `pickup_enabled` | `boolean` | No | Independent toggle |
| `approved_by` | `uuid` | Yes | FK to Admin user |
| `approved_at` | `timestamptz` | Yes | UTC |
| `rejected_at` | `timestamptz` | Yes | UTC |
| `rejection_reason` | `text` | Yes | Admin-only |
| `suspended_at` | `timestamptz` | Yes | UTC |
| `created_at` | `timestamptz` | No | UTC |
| `updated_at` | `timestamptz` | No | UTC |

Constraints:
- Coordinates must be both null or both non-null.
- Latitude between -90 and 90; longitude between -180 and 180.
- Only approved Vendors can operate/publish active catalogue/accept orders.
- `delivery_enabled` and `pickup_enabled` are independent.
- Offline Vendors remain discoverable but cannot accept new orders.
- No Aadhaar/PAN/business licence/shop photograph fields are required by the initial Vendor application.

## 7.2 `vendor_application_events` (recommended)

**Purpose:** Preserve approval/rejection history without overwriting the current state.

| Column | Type | Null? | Rules |
|---|---|---:|---|
| `id` | `uuid` | No | Primary key |
| `vendor_id` | `uuid` | No | FK to vendors |
| `from_status` | `text` | Yes | Previous state |
| `to_status` | `text` | No | New state |
| `actor_user_id` | `uuid` | No | Admin actor |
| `reason` | `text` | Yes | Optional reason |
| `created_at` | `timestamptz` | No | UTC |

This table supplements, not replaces, `audit_logs`.

---

## 8. Delivery Agent tables

## 8.1 `delivery_agents`

**Purpose:** Agent profile, approval, availability and latest location.

| Column | Type | Null? | Rules |
|---|---|---:|---|
| `id` | `uuid` | No | Primary key |
| `user_id` | `uuid` | No | Unique FK to users |
| `phone` | `varchar(20)` | No | Contact |
| `address` | `text` | No | Agent address |
| `licence_number` | `varchar(100)` | No | Driving licence number |
| `licence_document_key` | `text` | No | Private Supabase Storage object key |
| `approval_status` | `text` | No | `pending_review`, `approved`, `rejected`, `suspended` |
| `availability_status` | `text` | No | `unavailable`, `available` |
| `active_delivery_count` | `integer` | No | Current count, transactionally maintained or derived |
| `latest_latitude` | `numeric(10,7)` | Yes | Latest active-delivery coordinate |
| `latest_longitude` | `numeric(10,7)` | Yes | Latest active-delivery coordinate |
| `latest_location_at` | `timestamptz` | Yes | UTC |
| `approved_by` | `uuid` | Yes | Admin actor |
| `approved_at` | `timestamptz` | Yes | UTC |
| `rejected_at` | `timestamptz` | Yes | UTC |
| `rejection_reason` | `text` | Yes | Admin-only |
| `suspended_at` | `timestamptz` | Yes | UTC |
| `created_at` | `timestamptz` | No | UTC |
| `updated_at` | `timestamptz` | No | UTC |

Constraints:
- Licence document key is mandatory before application submission.
- Licence document is stored in a private bucket.
- Only approved Agents can set Available or accept delivery requests.
- Suspended Agents cannot accept new requests.
- Coordinates must be both null or both non-null.
- Active count must not be negative.
- Active count must not exceed the configured maximum after assignment.
- GPS writes only occur during active deliveries.
- Clear latest location after delivery completion/when no active delivery remains according to the retention policy. The PRD requires only latest location and no route history; exact clearing timing should be implemented and documented.

## 8.2 `agent_application_events` (recommended)

Same event-history pattern as Vendor applications:
- `id`
- `agent_id`
- `from_status`
- `to_status`
- `actor_user_id`
- `reason`
- `created_at`

## 8.3 `document_uploads` (implementation detail)

**Purpose:** Track server-issued object keys until the owning upload consumes them. Supports the controlled upload flow required by `API_SPECIFICATION.md` §5.5 and §5.6; the client never supplies a key that is not recorded here. PLAN-2.4 extends this table from agent licences to product images.

| Column | Type | Null? | Rules |
|---|---|---|---|
| `id` | `uuid` | No | Primary key |
| `owner_user_id` | `uuid` | No | FK to users; uploader only |
| `purpose` | `text` | No | `agent_licence` or `product_image` |
| `object_key` | `text` | No | Unique server-generated private bucket key |
| `content_type` | `text` | No | Validated MIME type |
| `byte_size` | `integer` | No | Greater than zero; bounded by API limit |
| `created_at` | `timestamptz` | No | UTC |
| `consumed_at` | `timestamptz` | Yes | Set atomically when the application or product is submitted |
| `delivery_agent_id` | `uuid` | Yes | FK to the consuming Agent profile |
| `product_id` | `uuid` | Yes | FK to the consuming product (PLAN-2.4) |

Constraints:
- A key is valid only while unconsumed and owned by the submitting user.
- Consumed keys cannot be reused by another account.
- Object keys are generated server-side; client filenames are never trusted.
- Agent licence keys and product image keys are bound to their uploader and purpose; product keys use the separate `product-images` bucket and start with `products/`.

## 8.4 `storage_assets` (implementation detail, PLAN-2.6)

**Purpose:** Persist object keys and validated metadata for owner-supplied, approved assets published by the controlled asset sync pipeline. This is distinct from `document_uploads`, which tracks user-uploaded, consumed-once keys.

| Column | Type | Null? | Rules |
|---|---|---|---|
| `id` | `uuid` | No | Primary key |
| `asset_class` | `text` | No | `hero`, `category`, `product`, `vendor` or `illustration` |
| `source_filename` | `text` | No | Exact manifest filename; never a client path |
| `object_key` | `text` | No | Unique, server-owned key under `supplied/<class>/` |
| `bucket` | `text` | No | Configured public product bucket |
| `storage_class` | `text` | No | Always `public` |
| `content_type` | `text` | No | Always `image/webp` for supplied assets |
| `byte_size` | `integer` | No | Greater than zero |
| `width`, `height` | `integer` | No | Validated pixel dimensions |
| `sha256` | `text` | No | 64 lowercase hex characters |
| `purpose`, `mapping` | `text` | Yes / No | Human-readable intent and usage |
| `uploaded_at`, `created_at`, `updated_at` | `timestamptz` | No | UTC |

Only the offline `assetsync` command writes this table, using manifest-validated keys. No HTTP route accepts an arbitrary key here. Agent licence documents are never recorded as public `storage_assets`.

---

## 9. Service area and Admin-managed category tables

## 9.1 `service_pincodes`

**Purpose:** Super Admin-managed list of supported PIN codes.

| Column | Type | Null? | Rules |
|---|---|---:|---|
| `id` | `uuid` | No | Primary key |
| `pincode` | `varchar(10)` | No | Unique PIN code |
| `active` | `boolean` | No | Serviceability switch |
| `created_by` | `uuid` | No | Admin actor |
| `updated_by` | `uuid` | Yes | Admin actor |
| `created_at` | `timestamptz` | No | UTC |
| `updated_at` | `timestamptz` | No | UTC |

Constraints:
- Unique normalized pincode.
- Inactive PIN code cannot pass delivery checkout.
- Pincode stored as text to preserve formatting.

## 9.2 `categories`

**Purpose:** Global categories managed by Super Admin. Vendors select from these categories; Vendors do not create categories.

| Column | Type | Null? | Rules |
|---|---|---:|---|
| `id` | `uuid` | No | Primary key |
| `name` | `varchar(120)` | No | Display name |
| `slug` | `varchar(140)` | No | Unique stable slug |
| `description` | `text` | Yes | Optional |
| `active` | `boolean` | No | Visibility/selection |
| `sort_order` | `integer` | No | Ordering |
| `created_by` | `uuid` | No | Admin actor |
| `updated_by` | `uuid` | Yes | Admin actor |
| `created_at` | `timestamptz` | No | UTC |
| `updated_at` | `timestamptz` | No | UTC |

If category names require translation, use the localization strategy defined in the UI/UX/API documents. Do not hard-code translated strings in SQL state values.

Implementation note (PLAN-2.4): `0003_catalogue.up.sql` creates this table. Deactivation is a non-destructive `active=FALSE` update; no DELETE endpoint is exposed. The slug is unique and validated as lowercase alphanumeric with single hyphens. The default demo categories are inserted by an explicit idempotent helper, never by API startup.

---

## 10. Catalogue and inventory tables

## 10.1 `products`

**Purpose:** Vendor-owned product catalogue. One product has one image reference and one shared stock quantity across variants.

| Column | Type | Null? | Rules |
|---|---|---:|---|
| `id` | `uuid` | No | Primary key |
| `vendor_id` | `uuid` | No | FK to vendors |
| `category_id` | `uuid` | No | FK to categories |
| `name` | `varchar(180)` | No | Product name |
| `description` | `text` | Yes | Description |
| `base_price` | `numeric(12,2)` | No | Product/base price where applicable |
| `stock_quantity` | `integer` | No | Shared parent stock |
| `reserved_quantity` | `integer` | No | Reserved units; default 0 |
| `manual_availability` | `boolean` | No | Independent manual switch |
| `image_key` | `text` | Yes | Supabase Storage object key |
| `soft_deleted_at` | `timestamptz` | Yes | Soft deletion |
| `created_at` | `timestamptz` | No | UTC |
| `updated_at` | `timestamptz` | No | UTC |

Constraints:
- `stock_quantity >= 0`.
- `reserved_quantity >= 0`.
- `reserved_quantity <= stock_quantity` if using a reservation-count model that holds reserved units inside total stock.
- Price cannot be negative.
- Product belongs to one Vendor.
- Vendor must be approved to publish/activate product.
- Category must be active when creating/updating a product, subject to historical reference policy.
- Soft-deleted product cannot be newly ordered.
- One image key per product in the initial scope.

**Availability derivation:** A product is orderable only if:
- Vendor is approved and online.
- Its category is active.
- Product is not soft-deleted.
- Manual availability is true.
- Available stock is greater than zero.
- The selected variant, if any, belongs to the product and is active.

Do not persist a second conflicting `is_available` value unless it is a carefully maintained derived/cache field. PLAN-2.4 computes `orderable` from joins in the repository and returns it to clients; checkout must recheck it from current server state rather than trusting a cached client value.

Implementation note (PLAN-2.4): `0003_catalogue.up.sql` creates this table with one nullable `image_key`, a shared `stock_quantity`, and a database check that keeps `reserved_quantity <= stock_quantity`. The Vendor's own list includes soft-deleted products with `soft_deleted_at` populated; public reads and mutations exclude them. Historical `order_items` rows reference the product with `ON DELETE RESTRICT`, so no catalogue deletion rewrites purchase history.

## 10.2 `product_variants`

**Purpose:** Optional product variants with individual prices but shared parent stock.

| Column | Type | Null? | Rules |
|---|---|---:|---|
| `id` | `uuid` | No | Primary key |
| `product_id` | `uuid` | No | FK to products |
| `label` | `varchar(120)` | No | Variant label |
| `price` | `numeric(12,2)` | No | Variant price |
| `active` | `boolean` | No | Selectability |
| `sort_order` | `integer` | No | Display order |
| `created_at` | `timestamptz` | No | UTC |
| `updated_at` | `timestamptz` | No | UTC |

Constraints:
- Price >= 0.
- Variant label unique per product where appropriate.
- Variant has no stock column.
- Stock is read/reserved on parent `products`.
- Soft-deleting or disabling a variant must not destroy historical order snapshots.

Implementation note (PLAN-2.4): variants are optional rows only. `0003_catalogue.up.sql` intentionally has no stock column on this table. `DELETE /vendor/products/{id}/variants/{variant_id}` disables the variant (`active=FALSE`) instead of removing the row, preserving its historical references and unique label.

## 10.3 `stock_reservations`

**Purpose:** Track stock reserved for a particular order item and ensure reserve/release/consume happens once.

| Column | Type | Null? | Rules |
|---|---|---:|---|
| `id` | `uuid` | No | Primary key |
| `order_item_id` | `uuid` | No | FK to order_items |
| `product_id` | `uuid` | No | FK to products |
| `quantity` | `integer` | No | Positive quantity |
| `status` | `text` | No | `reserved`, `released`, `consumed` |
| `reserved_at` | `timestamptz` | No | UTC |
| `released_at` | `timestamptz` | Yes | UTC |
| `consumed_at` | `timestamptz` | Yes | UTC |
| `release_reason` | `text` | Yes | Rejection/cancellation/failed delivery |
| `idempotency_key` | `varchar(160)` | No | Unique operation key |

Constraints:
- Quantity > 0.
- Unique reservation per order item for the active reservation lifecycle, or use an explicit reservation sequence if retries/re-reservations are needed.
- A reservation can transition only once from `reserved` to `released` or `consumed`.
- A released reservation cannot later be consumed.
- A consumed reservation cannot later be released.
- Product stock and reservation state must be updated in the same transaction.

**Important modelling note:** Decide whether `stock_quantity` means physical on-hand units and `reserved_quantity` is a subset, or whether `stock_quantity` means available units. The recommended interpretation is physical on-hand units with `reserved_quantity` a subset, so available quantity is `stock_quantity - reserved_quantity`. Keep this interpretation consistent in API, UI and tests.

## 10.4 Optional `inventory_events` (internal audit only)

The PRD excludes a Vendor-facing stock-adjustment history screen; it does not prohibit internal audit/reconciliation records. If implemented, keep this internal and avoid presenting it as a new Vendor feature.

Possible fields:
- `id`
- `product_id`
- `order_id` nullable
- `order_item_id` nullable
- `event_type` (`initial_stock`, `reservation`, `release`, `consumption`, `manual_adjustment`, `correction`)
- `quantity_delta`
- `actor_user_id`
- `idempotency_key`
- `created_at`
- `metadata` (strictly limited and redacted)

Do not add this table if it duplicates `stock_reservations` without a clear audit/reconciliation purpose.

Implementation note (PLAN-2.5): `0004_inventory.up.sql` creates both tables. `stock_quantity` is physical on-hand stock and `reserved_quantity` is a subset of it; `available_quantity` is derived as `stock_quantity - reserved_quantity`. There is exactly one `stock_reservations` row per `order_item`, keyed by a unique server-side idempotency key. A reservation moves only `reserved → released` or `reserved → consumed`; a released reservation can never be consumed and a consumed reservation can never be released. Product and reservation rows are changed in one transaction, and retries with the same key return the existing state without a second stock effect. `inventory_events.quantity_delta` records the change in **available** quantity; its `metadata` records physical/reserved before-and-after values. The table is internal reconciliation only and is not exposed as a Vendor stock-history screen. The order slice must call the inventory service from inside its own state-transition transaction.

---

## 11. Order tables

## 11.1 `orders`

**Purpose:** One customer order for exactly one Vendor and one fulfilment method.

| Column | Type | Null? | Rules |
|---|---|---:|---|
| `id` | `uuid` | No | Primary key |
| `order_number` | `varchar(40)` | No | Unique human-readable reference |
| `customer_user_id` | `uuid` | No | FK to users |
| `vendor_id` | `uuid` | No | FK to vendors |
| `fulfilment_type` | `text` | No | `delivery` or `pickup` |
| `order_status` | `text` | No | State machine value |
| `payment_method` | `text` | No | `upi`, `cash`, `udhaar` |
| `payment_status` | `text` | No | Payment lifecycle value |
| `subtotal` | `numeric(12,2)` | No | Item subtotal snapshot |
| `delivery_fee` | `numeric(12,2)` | No | Customer delivery charge; zero for Pickup |
| `pickup_fee` | `numeric(12,2)` | No | Must be zero |
| `commission_basis_snapshot` | `text` | No | Basis used at order time |
| `commission_rate_snapshot` | `numeric(7,4)` | No | Configured percentage/rate at order time |
| `commission_amount` | `numeric(12,2)` | No | Calculated snapshot |
| `total` | `numeric(12,2)` | No | Customer total |
| `currency` | `char(3)` | No | Expected INR (`INR`) |
| `vendor_response_expires_at` | `timestamptz` | Yes | 10-minute response deadline |
| `payment_expires_at` | `timestamptz` | Yes | 10-minute UPI deadline after acceptance |
| `accepted_at` | `timestamptz` | Yes | Vendor acceptance |
| `rejected_at` | `timestamptz` | Yes | Vendor rejection |
| `ready_at` | `timestamptz` | Yes | Vendor marked Ready |
| `completed_at` | `timestamptz` | Yes | Pickup/delivery completion |
| `cancelled_at` | `timestamptz` | Yes | Cancellation |
| `failed_at` | `timestamptz` | Yes | Failed delivery |
| `cancellation_reason` | `text` | Yes | Reason |
| `created_at` | `timestamptz` | No | UTC |
| `updated_at` | `timestamptz` | No | UTC |

Constraints:
- One order belongs to exactly one Vendor.
- `subtotal >= 0`, fees >= 0, commission >= 0, total >= 0.
- Pickup fee must equal zero.
- Pickup delivery fee must equal zero.
- Delivery orders require delivery fee calculation or an explicitly documented unresolved-distance handling state; never use fabricated distance.
- `fulfilment_type` limited to `delivery`, `pickup`.
- `payment_method` limited to `upi`, `cash`, `udhaar`.
- UPI payment cannot be marked paid without server-side verification.
- Vendor response deadline is 10 minutes from placement.
- UPI payment deadline is 10 minutes after Vendor acceptance.
- Historical price/fee/commission values are immutable snapshots.

### 11.1.1 Order state model

Use the exact PRD state terminology when finalizing the Go enum and schema constraints. At a minimum, the model must represent:
- Placed / awaiting Vendor response.
- Accepted.
- Rejected.
- Vendor response timed out.
- Payment pending.
- Payment paid.
- Payment timed out/failed.
- Preparing.
- Ready.
- Delivery request pending.
- Assigned / active delivery.
- Picked Up.
- Delivered.
- Failed.
- Cancelled.

The exact combined order/payment state representation is an implementation decision. Prefer keeping order lifecycle and payment lifecycle separate (`order_status` and `payment_status`) so payment state does not overload fulfilment state. Ensure transitions remain centrally controlled.

## 11.2 `order_items`

**Purpose:** Immutable line-item snapshot of the purchased product/variant and price.

| Column | Type | Null? | Rules |
|---|---|---:|---|
| `id` | `uuid` | No | Primary key |
| `order_id` | `uuid` | No | FK to orders |
| `product_id` | `uuid` | No | FK to products, historical reference |
| `variant_id` | `uuid` | Yes | FK to product_variants, nullable |
| `product_name_snapshot` | `varchar(180)` | No | Name at purchase |
| `variant_label_snapshot` | `varchar(120)` | Yes | Variant label at purchase |
| `unit_price_snapshot` | `numeric(12,2)` | No | Unit price at purchase |
| `quantity` | `integer` | No | Positive |
| `line_total` | `numeric(12,2)` | No | Unit price × quantity after rounding policy |
| `created_at` | `timestamptz` | No | UTC |

Constraints:
- Quantity > 0.
- Unit price and line total >= 0.
- Product and selected variant must belong to the same Vendor/product relationship.
- Item snapshots must remain readable if the product is later soft-deleted or renamed.
- Product foreign key should normally restrict hard deletion; use soft delete.

Implementation note (PLAN-2.4): `0003_catalogue.up.sql` creates `order_items` with all immutable snapshot columns now, but deliberately does **not** add the `order_id → orders(id)` foreign key because the orders table is a later slice. The order slice must add that foreign key in its migration. Snapshot writes are exposed to the catalogue integration test only; no public order endpoint exists yet.

## 11.3 `order_status_events` (recommended)

**Purpose:** Timeline of order state changes.

Fields:
- `id`
- `order_id`
- `from_status`
- `to_status`
- `actor_user_id` nullable for system worker
- `actor_type` (`customer`, `vendor`, `agent`, `admin`, `system`)
- `reason` nullable
- `created_at`

This supports operational traceability. It is not a substitute for the authoritative `orders.order_status` current state.

---

## 12. Payment and refund tables

## 12.1 `payments`

**Purpose:** Payment attempt/record linked to an order.

| Column | Type | Null? | Rules |
|---|---|---:|---|
| `id` | `uuid` | No | Primary key |
| `order_id` | `uuid` | No | FK to orders |
| `method` | `text` | No | `upi`, `cash`, `udhaar` |
| `provider` | `text` | Yes | `razorpay` for UPI; null/internal for cash/Udhaar |
| `provider_order_reference` | `varchar(160)` | Yes | Razorpay order reference |
| `provider_payment_reference` | `varchar(160)` | Yes | Razorpay payment reference |
| `provider_signature_verified` | `boolean` | No | Default false |
| `amount` | `numeric(12,2)` | No | Expected amount |
| `currency` | `char(3)` | No | `INR` |
| `status` | `text` | No | `created`, `pending`, `paid`, `failed`, `expired`, `refunded`, `partially_refunded` |
| `verified_at` | `timestamptz` | Yes | Set only after server-side verification |
| `expires_at` | `timestamptz` | Yes | UPI deadline |
| `created_at` | `timestamptz` | No | UTC |
| `updated_at` | `timestamptz` | No | UTC |

Constraints:
- Amount >= 0.
- Unique provider references when non-null.
- Payment `paid` requires verified provider evidence for UPI.
- Cash and Udhaar do not wait for online payment.
- Never treat a client callback alone as proof of payment.
- A payment attempt must be associated with exactly one order.

The exact number of payment attempts per order must follow the retry/timeout implementation policy. If multiple attempts are allowed, retain each attempt and designate the effective attempt explicitly.

## 12.2 `payment_webhook_events`

**Purpose:** Idempotent storage of Razorpay webhook processing metadata.

| Column | Type | Null? | Rules |
|---|---|---:|---|
| `id` | `uuid` | No | Primary key |
| `provider` | `text` | No | `razorpay` |
| `provider_event_id` | `varchar(180)` | No | Unique provider event id |
| `event_type` | `varchar(120)` | No | Provider event name |
| `signature_valid` | `boolean` | No | Signature verification result |
| `processing_status` | `text` | No | `received`, `processed`, `ignored`, `failed` |
| `payment_id` | `uuid` | Yes | Linked payment if resolved |
| `received_at` | `timestamptz` | No | UTC |
| `processed_at` | `timestamptz` | Yes | UTC |
| `failure_code` | `varchar(100)` | Yes | Normalized code |
| `payload_redacted` | `jsonb` | Yes | Only if necessary and redacted |

Do not store secrets or unnecessary personal/payment data in the payload. Unique provider event ID prevents duplicate processing.

## 12.3 `refunds`

**Purpose:** Admin-managed refund records.

| Column | Type | Null? | Rules |
|---|---|---:|---|
| `id` | `uuid` | No | Primary key |
| `payment_id` | `uuid` | No | FK to payments |
| `order_id` | `uuid` | No | FK to orders |
| `amount` | `numeric(12,2)` | No | Positive refund amount |
| `status` | `text` | No | `requested`, `processing`, `completed`, `failed`, `cancelled` |
| `reason` | `text` | Yes | Admin reason |
| `provider_refund_reference` | `varchar(160)` | Yes | Razorpay reference if applicable |
| `admin_actor_user_id` | `uuid` | No | Admin who initiated/approved |
| `created_at` | `timestamptz` | No | UTC |
| `updated_at` | `timestamptz` | No | UTC |
| `completed_at` | `timestamptz` | Yes | UTC |

Constraints:
- Amount > 0.
- Total completed refunds cannot exceed paid amount.
- Every Admin refund action is audited.
- Test Mode refund semantics must be tested.
- Do not imply live Vendor marketplace settlement.

---

## 13. Udhaar credit and ledger tables

## 13.1 `vendor_customer_credit`

**Purpose:** Credit relationship between one Vendor and one Customer.

| Column | Type | Null? | Rules |
|---|---|---:|---|
| `id` | `uuid` | No | Primary key |
| `vendor_id` | `uuid` | No | FK to vendors |
| `customer_user_id` | `uuid` | No | FK to users |
| `credit_limit` | `numeric(12,2)` | No | Vendor-approved maximum |
| `outstanding_balance` | `numeric(12,2)` | No | Current outstanding |
| `approved` | `boolean` | No | Vendor approval |
| `approved_by` | `uuid` | Yes | Vendor actor |
| `approved_at` | `timestamptz` | Yes | UTC |
| `created_at` | `timestamptz` | No | UTC |
| `updated_at` | `timestamptz` | No | UTC |

Constraints:
- Unique `(vendor_id, customer_user_id)`.
- Credit limit >= 0.
- Outstanding balance >= 0.
- Outstanding balance cannot exceed credit limit for new credit issuance.
- Udhaar order blocked if relationship is not approved or limit would be exceeded.
- Only the relevant Vendor may approve/update its credit relationship, subject to backend authorization.

## 13.2 `credit_transactions`

**Purpose:** Append-only ledger for credit, repayment and reversal.

| Column | Type | Null? | Rules |
|---|---|---:|---|
| `id` | `uuid` | No | Primary key |
| `credit_account_id` | `uuid` | No | FK to vendor_customer_credit |
| `order_id` | `uuid` | Yes | Related order |
| `transaction_type` | `text` | No | `credit`, `repayment`, `reversal` |
| `amount` | `numeric(12,2)` | No | Positive amount |
| `balance_after` | `numeric(12,2)` | No | Balance after posting |
| `actor_user_id` | `uuid` | No | Customer/Vendor/Admin/system actor |
| `reference_type` | `varchar(60)` | Yes | Reference kind |
| `reference_id` | `uuid` | Yes | Reference record |
| `idempotency_key` | `varchar(160)` | No | Unique posting key |
| `note` | `text` | Yes | Optional internal note |
| `created_at` | `timestamptz` | No | UTC |

Constraints:
- Amount > 0.
- Unique idempotency key in the relevant scope.
- Ledger entries are immutable; corrections use reversal entries.
- Credit increases outstanding balance.
- Repayment decreases outstanding balance.
- Reversal offsets a prior valid transaction and must reference it.
- Update `outstanding_balance` and insert ledger row in one transaction.
- Do not expose this ledger to Customer or Vendor UI; only current balance is exposed.
- Admin may access it for platform finance/dispute handling.

### 13.3 Ledger balance integrity

Recommended transaction:
1. Lock credit account row.
2. Validate account is approved.
3. Compute current outstanding.
4. For credit, ensure `outstanding + amount <= credit_limit`.
5. Insert ledger entry with idempotency key.
6. Update outstanding balance.
7. Commit.

For repayment:
1. Lock account.
2. Validate amount does not exceed outstanding unless explicit overpayment handling is approved.
3. Insert repayment ledger entry.
4. Update outstanding.
5. Commit.

Never edit/delete a posted ledger row to fix a mistake. Use a reversal and a new correct entry.

---

## 14. Delivery and Agent location tables

## 14.1 `delivery_requests`

**Purpose:** Dispatch request created only after an accepted order is marked Ready.

| Column | Type | Null? | Rules |
|---|---|---:|---|
| `id` | `uuid` | No | Primary key |
| `order_id` | `uuid` | No | Unique FK to orders for one dispatch lifecycle |
| `status` | `text` | No | `open`, `assigned`, `expired`, `cancelled`, `escalated` |
| `created_at` | `timestamptz` | No | UTC |
| `expires_at` | `timestamptz` | No | Created + 10 minutes |
| `assigned_at` | `timestamptz` | Yes | UTC |
| `expired_at` | `timestamptz` | Yes | UTC |
| `escalated_at` | `timestamptz` | Yes | UTC |
| `updated_at` | `timestamptz` | No | UTC |

Constraints:
- One request per order per dispatch attempt; if rebroadcast requires a new attempt, use a separate attempt model or explicit generation number.
- Request can be assigned only once per attempt.
- Expiry is 10 minutes after creation.
- Request created only for delivery fulfilment and only after Vendor Ready state.
- Expired requests enter Super Admin escalation/reassignment handling.
- A cancelled Agent assignment may return the request to the eligible pool immediately according to the PRD.

## 14.2 `delivery_assignments`

**Purpose:** Winning Agent assignment for a delivery request.

| Column | Type | Null? | Rules |
|---|---|---:|---|
| `id` | `uuid` | No | Primary key |
| `delivery_request_id` | `uuid` | No | FK to delivery_requests |
| `order_id` | `uuid` | No | FK to orders |
| `agent_id` | `uuid` | No | FK to delivery_agents |
| `status` | `text` | No | `assigned`, `picked_up`, `delivered`, `failed`, `cancelled` |
| `accepted_at` | `timestamptz` | No | UTC |
| `pickup_at` | `timestamptz` | Yes | UTC |
| `delivered_at` | `timestamptz` | Yes | UTC |
| `failed_at` | `timestamptz` | Yes | UTC |
| `cancelled_at` | `timestamptz` | Yes | UTC |
| `failure_reason` | `text` | Yes | Required for failed state if specified |
| `created_at` | `timestamptz` | No | UTC |
| `updated_at` | `timestamptz` | No | UTC |

Constraints:
- At most one active/winning assignment per delivery request.
- An Agent cannot accept if not approved/available or already at active-delivery cap.
- The assignment is created with an atomic transaction/conditional update.
- Agent may manually sequence multiple active deliveries; no automatic route optimization.
- Cancellation returns the request to the pool and decrements active count exactly once.
- Delivery completion/failure decrements active count exactly once.

**Important:** If the product supports multiple assignment attempts after cancellation/expiry, preserve historical attempts rather than overwriting the prior Agent. Use a partial unique index for one active assignment per request, or a request-attempt table with one winner per attempt.

## 14.3 `agent_latest_locations` (recommended separate table)

The PRD describes latest Agent location only. It may be stored directly on `delivery_agents` or in a separate one-row-per-agent table.

If separate:

| Column | Type | Null? | Rules |
|---|---|---:|---|
| `agent_id` | `uuid` | No | PK and FK to delivery_agents |
| `latitude` | `numeric(10,7)` | No | Latest latitude |
| `longitude` | `numeric(10,7)` | No | Latest longitude |
| `accuracy_meters` | `numeric(8,2)` | Yes | Optional accuracy |
| `recorded_at` | `timestamptz` | No | UTC |
| `delivery_assignment_id` | `uuid` | No | Current active assignment |

Rules:
- Upsert the one latest record; do not append a trail.
- Accept updates only during active delivery.
- Expected update cadence: every 30 seconds.
- Do not collect in background when no active delivery exists.
- Clear or invalidate the record after the active delivery lifecycle ends according to the privacy policy.
- No customer-facing tracking map or ETA.

Do not create a `agent_location_history` table.

## 14.4 `delivery_request_events` (recommended)

For dispatch diagnostics and escalation:
- `id`
- `delivery_request_id`
- `event_type`
- `agent_id` nullable
- `actor_user_id` nullable
- `details_redacted` JSONB nullable
- `created_at`

Do not store GPS history or unnecessary personal data in event details.

---

## 15. Cash handover, commission, Agent earnings and payout tables

## 15.1 `cash_handover_records`

**Purpose:** Track cash collected by Agent and Vendor confirmation of immediate handover.

| Column | Type | Null? | Rules |
|---|---|---:|---|
| `id` | `uuid` | No | Primary key |
| `order_id` | `uuid` | No | FK to orders; unique for one cash handover |
| `agent_id` | `uuid` | No | FK to delivery_agents |
| `vendor_id` | `uuid` | No | FK to vendors |
| `amount` | `numeric(12,2)` | No | Cash expected/collected |
| `status` | `text` | No | `awaiting_handover`, `handed_over`, `confirmed`, `disputed` |
| `collected_at` | `timestamptz` | Yes | UTC |
| `handed_over_at` | `timestamptz` | Yes | UTC |
| `confirmed_by_vendor_user_id` | `uuid` | Yes | Vendor actor |
| `confirmed_at` | `timestamptz` | Yes | UTC |
| `dispute_note` | `text` | Yes | Restricted operational note |
| `idempotency_key` | `varchar(160)` | No | Unique key |
| `created_at` | `timestamptz` | No | UTC |
| `updated_at` | `timestamptz` | No | UTC |

Rules:
- Applies to relevant Cash delivery workflow.
- Agent collects cash and hands it to Vendor immediately.
- Vendor confirms receipt.
- Confirmation is idempotent.
- Any mismatch remains visible for reconciliation; never silently auto-adjust.

## 15.2 `commission_configs`

**Purpose:** Super Admin-configured global commission basis and percentage/rate.

| Column | Type | Null? | Rules |
|---|---|---:|---|
| `id` | `uuid` | No | Primary key |
| `basis` | `text` | No | Product subtotal or total order amount including delivery fee |
| `rate_percent` | `numeric(7,4)` | No | Configured commission percentage |
| `active_from` | `timestamptz` | No | Effective time |
| `active_until` | `timestamptz` | Yes | End time |
| `created_by` | `uuid` | No | Admin actor |
| `created_at` | `timestamptz` | No | UTC |

Rules:
- Only authorized Super Admin changes configuration.
- New orders snapshot the applicable basis/rate/amount.
- Historical orders never recalculate when configuration changes.
- Avoid overlapping active configuration periods unless precedence is defined.
- Commission basis options follow PRD glossary: product subtotal or total order amount including delivery fee.

## 15.3 `delivery_pricing_configs`

Phase 3 migration `0007_phase3_routing` adds `service_pincodes.latitude`/`longitude` as a nullable paired coordinate reference and creates the append-only `delivery_pricing_configs` table. The latest row by `created_at, id` supplies `customer_delivery_rate_paise_per_km` (`BIGINT`, nonnegative). No default rate or PIN coordinates are seeded. Rate changes and their audit event commit in one transaction.

**Purpose:** Store the configurable customer delivery per-kilometre rate and related delivery fee settings.

Suggested fields:
- `id`
- `customer_delivery_per_km_rate numeric(12,2)`
- `currency char(3)`
- `active_from`
- `active_until`
- `created_by`
- `created_at`

The exact pricing formula/rounding and any minimum fee must follow the PRD/owner decision. Do not invent a minimum fee if not specified. Pickup fee remains zero.

## 15.4 `agent_earning_configs`

**Purpose:** Super Admin-configured minimum Agent pay and Agent per-kilometre rate.

Suggested fields:
- `id`
- `minimum_agent_pay numeric(12,2)`
- `agent_per_km_rate numeric(12,2)`
- `active_from`
- `active_until`
- `created_by`
- `created_at`

## 15.5 `agent_earning_entries`

**Purpose:** Immutable Agent earning calculation for completed eligible deliveries.

| Column | Type | Null? | Rules |
|---|---|---:|---|
| `id` | `uuid` | No | Primary key |
| `agent_id` | `uuid` | No | FK to delivery_agents |
| `order_id` | `uuid` | No | FK to orders |
| `delivery_assignment_id` | `uuid` | No | FK to delivery_assignments |
| `osrm_distance_km` | `numeric(10,3)` | No | Valid OSRM road distance snapshot |
| `minimum_pay_snapshot` | `numeric(12,2)` | No | Rate snapshot |
| `per_km_rate_snapshot` | `numeric(12,2)` | No | Rate snapshot |
| `calculated_amount` | `numeric(12,2)` | No | `max(minimum, distance × rate)` |
| `currency` | `char(3)` | No | INR |
| `status` | `text` | No | `pending`, `payable`, `included_in_payout`, `adjusted`, `voided` |
| `created_at` | `timestamptz` | No | UTC |

Constraints:
- Unique earning per eligible completed delivery/assignment.
- Distance >= 0.
- All amounts >= 0.
- No fabricated OSRM distance.
- If OSRM fails and no valid road distance exists, mark earning unresolved/pending according to the approved manual process; do not calculate from straight-line distance.
- Formula: `max(minimum_agent_pay, OSRM_road_distance × agent_per_km_rate)`.

## 15.6 `agent_payout_batches`

**Purpose:** Weekly payable Agent earning records grouped for manual payout processing.

Suggested fields:
- `id`
- `period_start date`
- `period_end date`
- `status` (`draft`, `reviewed`, `approved`, `recorded`, `cancelled`)
- `created_by`
- `approved_by` nullable
- `total_amount numeric(12,2)`
- `currency`
- `created_at`
- `updated_at`

## 15.7 `agent_payout_items`

**Purpose:** Link earning entries to a weekly payout batch.

Suggested fields:
- `id`
- `payout_batch_id`
- `earning_entry_id`
- `agent_id`
- `amount`
- `status`
- `created_at`

Constraints:
- One earning entry may be included in at most one non-cancelled payout batch.
- Batch total equals sum of included item amounts.
- No bank transfer or automated payout API is implied.
- Payout records are auditable.

---

## 16. Reviews table

## 16.1 `reviews`

**Purpose:** Customer review of a Vendor and optionally a Product after an eligible completed order.

| Column | Type | Null? | Rules |
|---|---|---:|---|
| `id` | `uuid` | No | Primary key |
| `customer_user_id` | `uuid` | No | FK to users |
| `vendor_id` | `uuid` | No | FK to vendors |
| `product_id` | `uuid` | Yes | FK to products |
| `order_id` | `uuid` | No | FK to orders |
| `rating` | `smallint` | No | Allowed rating range defined in UI/API spec |
| `review_text` | `text` | Yes | Optional text |
| `status` | `text` | No | `published`, `removed` |
| `created_at` | `timestamptz` | No | UTC |
| `moderated_by` | `uuid` | Yes | Admin actor |
| `moderated_at` | `timestamptz` | Yes | UTC |
| `moderation_reason` | `text` | Yes | Admin-only |

Rules:
- Only delivered or picked-up completed orders are eligible.
- Review is published immediately.
- Admin can remove a review.
- Prevent duplicate reviews per customer/order according to the agreed one-review policy.
- Exact rating range and whether multiple product reviews per order are allowed must match the PRD/UI/API implementation; do not infer beyond the source.

---

## 17. Admin settings and audit tables

## 17.1 `admin_settings`

**Purpose:** Store operational configuration that is managed by Super Admin and not better represented by a typed configuration table.

Suggested fields:
- `id`
- `setting_key` unique
- `setting_value` JSONB
- `description`
- `updated_by`
- `created_at`
- `updated_at`

Use typed tables for money/rates where possible. Do not put all pricing data into opaque JSONB.

Examples of suitable settings:
- Agent maximum active deliveries.
- Other non-financial feature/operational settings explicitly supported by the PRD.

Every change to consequential settings must be audited.

## 17.2 `audit_logs`

**Purpose:** Record sensitive Admin and operational actions.

| Column | Type | Null? | Rules |
|---|---|---:|---|
| `id` | `uuid` | No | Primary key |
| `actor_user_id` | `uuid` | Yes | Null for system actor if needed |
| `actor_type` | `text` | No | `customer`, `vendor`, `agent`, `admin`, `system` |
| `action` | `varchar(120)` | No | Stable action code |
| `entity_type` | `varchar(100)` | No | Target type |
| `entity_id` | `uuid` | Yes | Target ID |
| `before_data` | `jsonb` | Yes | Redacted before snapshot |
| `after_data` | `jsonb` | Yes | Redacted after snapshot |
| `reason` | `text` | Yes | Reason/note |
| `request_id` | `varchar(100)` | Yes | Correlation ID |
| `created_at` | `timestamptz` | No | UTC |

At minimum audit:
- Vendor/Agent approval and rejection.
- Suspension/reactivation.
- Pricing changes.
- Commission changes.
- Refunds.
- Agent payout approval/record changes.
- Service PIN-code changes.
- Review moderation.
- Sensitive account/role operations.
- Administrative order/delivery interventions.

Never include passwords, bearer tokens, API keys, signed URLs, full payment credentials or raw licence contents in audit JSON.

---

## 18. Assistant persistence tables

The PRD requires assistant sessions, messages, summaries, tool logs and pending actions. The voice subsystem document must define exact retention and payload policy.

## 18.1 `assistant_sessions`

Suggested fields:
- `id uuid`
- `user_id uuid`
- `client_app text` — `customer` (Customer app) or `vendor_agent` (shared Vendor & Delivery Agent app); no separate Vendor or Agent app value
- `role_snapshot text`
- `status text` — active/closed/expired
- `language text` — en/kn/mixed where applicable
- `created_at`
- `updated_at`
- `closed_at` nullable

Rules:
- Session belongs to one authenticated user.
- Role snapshot is informational; current authorization must be rechecked for every tool call.
- No raw audio stored.

## 18.2 `assistant_messages`

Suggested fields:
- `id uuid`
- `session_id uuid`
- `speaker text` — user/assistant/tool
- `content text`
- `language text`
- `created_at`
- `redaction_status text` or equivalent if needed

Rules:
- Recognized text may be stored according to retention policy.
- Bound conversation context.
- Do not store raw audio by default.
- Provide conversation deletion according to configured retention policy.
- Avoid storing unnecessary sensitive values.

## 18.3 `assistant_summaries`

Suggested fields:
- `id uuid`
- `session_id uuid`
- `summary text`
- `covers_through_message_id uuid`
- `created_at`
- `expires_at` nullable

Summaries must not grant authority or replace database state.

## 18.4 `assistant_tool_logs`

Suggested fields:
- `id uuid`
- `session_id uuid`
- `message_id uuid`
- `tool_name text`
- `arguments_redacted jsonb`
- `result_redacted jsonb`
- `authorization_outcome text`
- `execution_status text`
- `idempotency_key text`
- `created_at`
- `completed_at`

Rules:
- Tool logs are audit/diagnostic data, not an alternate source of business truth.
- Redact sensitive arguments and results.
- Do not trust stored arguments on replay without reauthorization.
- State-changing calls must be idempotent.

## 18.5 `assistant_pending_actions`

Suggested fields:
- `id uuid`
- `session_id uuid`
- `user_id uuid`
- `tool_name text`
- `validated_arguments jsonb`
- `confirmation_prompt_code text`
- `status text` — pending/confirmed/rejected/expired/executed
- `expires_at timestamptz`
- `confirmed_at timestamptz`
- `executed_at timestamptz`
- `idempotency_key text`
- `created_at`

Rules:
- Sensitive action requires explicit confirmation.
- Confirmation expires.
- User identity and authorization are revalidated at confirmation and execution.
- One pending action can execute at most once.
- A confirmation for one user cannot be reused by another.

---

## 19. Integration and worker tables

## 19.1 `idempotency_records` (recommended)

**Purpose:** Prevent duplicate processing of retryable state-changing requests.

Suggested fields:
- `id uuid`
- `scope text`
- `idempotency_key varchar(160)`
- `actor_user_id uuid` nullable
- `request_hash text`
- `response_status integer` nullable
- `response_body jsonb` nullable and sanitized
- `resource_type text` nullable
- `resource_id uuid` nullable
- `status text` — processing/completed/failed
- `created_at`
- `expires_at` nullable

Constraints:
- Unique `(scope, idempotency_key)`.
- Reusing same key with different request hash must return conflict.
- Store only safe response data.
- Retention period must be defined.

## 19.2 `background_jobs` (recommended)

**Purpose:** Durable processing of vendor response timeout, UPI timeout, delivery request expiry and other required scheduled work.

Suggested fields:
- `id uuid`
- `job_type text`
- `aggregate_type text`
- `aggregate_id uuid`
- `run_at timestamptz`
- `status text` — pending/processing/completed/failed/cancelled
- `attempt_count integer`
- `max_attempts integer`
- `locked_at timestamptz` nullable
- `locked_by text` nullable
- `last_error_code text` nullable
- `last_error_redacted text` nullable
- `created_at`
- `updated_at`
- `completed_at` nullable

Constraints:
- Due-work index on `(status, run_at)`.
- Claim jobs using row locks/leases or equivalent.
- Duplicate execution must be safe.
- Business state must be checked at execution time; stale jobs are no-ops.
- Job execution and state transitions must be idempotent.

A PostgreSQL-backed job table is an engineering recommendation, not a product-selected queue provider. Do not add Redis only to implement three 10-minute deadlines.

## 19.3 `integration_events` (recommended)

Use only where provider callback/event traceability is needed. Keep provider payload redacted and avoid duplicate copies of payment webhook data.

Possible fields:
- `id`
- `provider`
- `event_key`
- `event_type`
- `processing_status`
- `received_at`
- `processed_at`
- `redacted_metadata`

---

## 20. Weather cache

The PRD permits a weather cache if needed. It is optional.

If implemented:
- Store location key or supported area reference.
- Store provider response fields required by the UI.
- Store `fetched_at`, `expires_at`, provider status and normalized data.
- Do not store unnecessary raw provider payload.
- Display freshness and unavailable/error states.
- Weather data must not drive recommendations, demand predictions, routing or pricing.

Do not create a weather cache until the OpenWeather endpoint/plan/quotas are verified.

---

## 21. Relationships and delete policies

Recommended delete policy:

| Relationship | Delete behaviour | Reason |
|---|---|---|
| User → orders | Restrict hard delete | Preserve transaction history |
| Vendor → products | Restrict hard delete; soft-delete/disable | Preserve order history |
| Product → order_items | Restrict hard delete | Historical snapshot and FK |
| Product → variants | Restrict or soft-delete | Preserve selected variant history |
| Order → order_items | Restrict hard delete | Financial/order evidence |
| Order → payments | Restrict hard delete | Payment reconciliation |
| Payment → refunds | Restrict hard delete | Financial audit |
| Credit account → ledger | Restrict hard delete | Ledger integrity |
| Agent → assignments | Restrict hard delete | Delivery history |
| Agent → licence object | Delete/revoke only under retention policy | Sensitive document |
| User → audit logs | Preserve actor reference or anonymized reference | Audit history |
| Assistant session → messages | Cascade only when user deletion/retention policy explicitly requires it | Conversation lifecycle |

Do not hard-delete financial or operational history through ordinary CRUD endpoints.

---

## 22. Required indexes and uniqueness constraints

The following are minimum logical indexes. Confirm actual query plans after implementation and add indexes only for measured query patterns.

### 22.1 Identity

- Unique normalized `users.email`.
- Unique `auth_identities(provider, provider_subject)` where subject exists.
- `user_roles(user_id, role_id)` unique.
- `user_sessions(user_id, expires_at)` if sessions are persisted.
- `email_action_tokens(token_hash)` unique.

### 22.2 Customer and Vendor

- Unique `customer_addresses.customer_user_id`.
- Unique `vendors.owner_user_id` if one Vendor profile per owner.
- `vendors(approval_status, online_status)`.
- `vendors(latitude, longitude)` only if useful to current query; OSRM discovery generally requires a filtered candidate set before route requests.
- Unique `service_pincodes.pincode`.
- `service_pincodes(active, pincode)`.
- Unique `categories.slug`.
- `categories(active, sort_order)`.

### 22.3 Catalogue

- `products(vendor_id, soft_deleted_at)`.
- `products(category_id, vendor_id)`.
- `products(vendor_id, manual_availability)`.
- `product_variants(product_id, active, sort_order)`.
- `stock_reservations(order_item_id)`.
- Unique reservation idempotency key.
- `stock_reservations(product_id, status)`.

### 22.4 Orders and payments

- Unique `orders.order_number`.
- `orders(customer_user_id, created_at DESC)`.
- `orders(vendor_id, order_status, created_at DESC)`.
- `orders(order_status, vendor_response_expires_at)`.
- `orders(payment_status, payment_expires_at)`.
- `order_items(order_id)`.
- Unique provider order/payment references where non-null.
- `payments(order_id, created_at DESC)`.
- Unique `payment_webhook_events(provider, provider_event_id)`.
- `refunds(payment_id, status)`.

### 22.5 Udhaar

- Unique `vendor_customer_credit(vendor_id, customer_user_id)`.
- `credit_transactions(credit_account_id, created_at DESC)`.
- Unique `credit_transactions(idempotency_key)` or scoped unique key.
- `credit_transactions(order_id)` where not null.

### 22.6 Delivery

- Unique `delivery_requests(order_id)` if one request lifecycle per order.
- `delivery_requests(status, expires_at)`.
- Partial unique index for one active assignment per request.
- `delivery_assignments(agent_id, status, accepted_at)`.
- `delivery_assignments(order_id)`.
- `delivery_agents(approval_status, availability_status, active_delivery_count)`.
- `agent_latest_locations(recorded_at)` only if required by Admin operational views.

### 22.7 Finance and audit

- Unique `cash_handover_records(order_id)`.
- Unique cash handover idempotency key.
- `agent_earning_entries(agent_id, created_at DESC)`.
- Unique earning entry per delivery assignment.
- `agent_payout_items(payout_batch_id)`.
- Unique `agent_payout_items(earning_entry_id)` for non-cancelled allocation policy.
- `audit_logs(entity_type, entity_id, created_at DESC)`.
- `audit_logs(actor_user_id, created_at DESC)`.

### 22.8 Assistant and jobs

- `assistant_sessions(user_id, created_at DESC)`.
- `assistant_messages(session_id, created_at)`.
- `assistant_tool_logs(session_id, created_at)`.
- `assistant_pending_actions(user_id, status, expires_at)`.
- Unique assistant action idempotency key.
- `background_jobs(status, run_at)`.
- Unique idempotency key on `idempotency_records(scope, idempotency_key)`.

---

## 23. Critical transaction specifications

All operations below must be implemented in Go application/domain services and executed with database transactions. Do not rely on the client to sequence these writes.

## 23.1 Vendor acceptance and stock reservation

1. Begin transaction.
2. Lock the order row or use a conditional state update.
3. Confirm order is still awaiting Vendor response and not expired.
4. Confirm Vendor identity owns the order.
5. Confirm Vendor is approved and online.
6. Confirm all product rows belong to that Vendor and remain orderable.
7. Lock product stock rows in deterministic product-ID order to reduce deadlocks.
8. For every order item, verify available quantity (`stock_quantity - reserved_quantity`) is sufficient.
9. Increase `reserved_quantity` by item quantity.
10. Insert reservation record for each order item with a unique idempotency key.
11. Update order to Accepted and set `accepted_at`.
12. For UPI, set `payment_expires_at` to the 10-minute deadline and create/schedule payment initiation.
13. For Cash/Udhaar, continue without online payment wait; validate Udhaar before finalizing the Udhaar path.
14. Insert order status event and audit event as appropriate.
15. Commit.

If any item lacks stock, roll back the entire operation. Never partially reserve an order.

## 23.2 Reservation release

1. Begin transaction.
2. Lock reservation and product row.
3. Verify reservation is still `reserved`.
4. Decrease `reserved_quantity`.
5. Mark reservation `released` with reason and timestamp.
6. Record event/audit where appropriate.
7. Commit.

A repeated release call must be a no-op or return the already-released result. It must not decrease reserved stock twice.

## 23.3 Reservation consumption

1. Begin transaction.
2. Lock reservation/product.
3. Verify reservation is still `reserved`.
4. Decrease `reserved_quantity`.
5. Decrease physical `stock_quantity` by reserved quantity.
6. Mark reservation `consumed`.
7. Commit.

Successful Pickup or Delivered completion consumes reserved stock exactly once. Failed delivery returned to Vendor restores stock according to the PRD.

## 23.4 UPI payment verification

1. Receive client callback or provider webhook.
2. Verify Razorpay signature/provider evidence server-side.
3. Resolve the payment by provider reference.
4. Begin transaction.
5. Lock payment and order rows.
6. Check amount, currency, provider reference and order association.
7. Check idempotency/event uniqueness.
8. If the order is still eligible and payment deadline has not invalidated the attempt, mark payment Paid and record `verified_at`.
9. Update payment/order state consistently.
10. Insert webhook event/payment audit record.
11. Commit.

A duplicate webhook must not duplicate payment state changes or ledger postings. A client callback without server verification never marks payment Paid.

## 23.5 UPI timeout

1. Worker claims due payment timeout job.
2. Begin transaction and lock order/payment.
3. Confirm payment remains pending and deadline has passed.
4. Confirm no verified successful payment exists.
5. Transition order/payment to the defined expired/cancelled states.
6. Release stock reservation if the order has not reached fulfilment and PRD requires release.
7. Record status event.
8. Commit.

If payment verification and timeout race, only one valid terminal transition may win. Reconcile late provider success explicitly; do not silently revive a cancelled order.

## 23.6 Atomic Agent assignment

1. Begin transaction.
2. Lock delivery request row or claim via conditional update.
3. Verify request is open and not expired.
4. Verify Agent is approved and Available.
5. Lock Agent row.
6. Verify active count is below configured cap.
7. Create winning assignment.
8. Mark request assigned.
9. Increment Agent active count.
10. Commit.

Two Agents accepting simultaneously must result in exactly one winner. The loser receives a conflict/current-state response and no active-count change.

## 23.7 Agent cancellation/rebroadcast

1. Begin transaction.
2. Lock assignment/request/Agent rows.
3. Verify assignment is cancellable.
4. Mark assignment cancelled.
5. Decrement active count exactly once.
6. Reopen/return request to pool if still eligible.
7. Commit.
8. Broadcast/re-query eligible Agents after commit.

## 23.8 Delivery completion and earnings

1. Verify authenticated Agent owns active assignment.
2. Verify state transition is valid.
3. Obtain valid OSRM distance if required for earning.
4. If OSRM fails after retry, preserve unresolved status; do not invent distance.
5. Begin transaction.
6. Lock assignment/order/Agent.
7. Mark delivered/failed as appropriate.
8. Update active count exactly once.
9. On successful delivery, consume stock reservation.
10. Generate one immutable earning entry if distance/rates are available.
11. Record cash handover state if Cash delivery.
12. Commit.

Failed delivery returned to Vendor restores stock and reconciles financial records.

## 23.9 Cash handover

1. Agent records collection/handover action against its assigned Cash order.
2. Backend validates assignment and amount.
3. Insert/update one idempotent handover record.
4. Vendor confirms receipt.
5. Backend validates Vendor/order relationship and current handover state.
6. Mark confirmed with Vendor actor/time.
7. Audit and commit.

## 23.10 Udhaar credit/repayment

Use the account-locking sequence in Section 13.3. Every ledger posting is append-only and idempotent.

---

## 24. State transition constraints

Database constraints can prevent invalid values, but complex state transition policy belongs in Go domain services. Use conditional updates/transactions to prevent illegal concurrent transitions.

Examples:
- `pending_review` Vendor cannot transition directly to online operation without Admin approval.
- `pending_review` Agent cannot become Available.
- Offline Vendor cannot accept a new order.
- Delivery request cannot exist before Ready state.
- Expired request cannot be accepted.
- A completed order cannot be cancelled through ordinary Customer flow.
- Customer cancellation after preparation begins is disabled.
- Customer cancellation after dispatch/active delivery is not supported through Customer app.
- A payment cannot become Paid from a client-provided boolean.
- A reservation cannot be both consumed and released.
- A credit ledger row cannot be edited/deleted to change balance.
- One delivery request cannot have two winners.
- Agent cannot exceed active delivery cap.
- A review cannot be created for an incomplete order.

---

## 25. Migrations and schema evolution

### 25.1 Migration tool

Use the migration runner already present in the Go repository if one exists. If no runner exists, choose one migration tool and document its conventions. Do not introduce multiple competing migration systems.

Migration files should be versioned and ordered, for example:

```text
migrations/
  000001_create_identity.up.sql
  000001_create_identity.down.sql
  000002_create_customer_vendor_profiles.up.sql
  000002_create_customer_vendor_profiles.down.sql
  000003_create_service_area_categories.up.sql
  000003_create_service_area_categories.down.sql
  000004_create_catalogue_inventory.up.sql
  000004_create_catalogue_inventory.down.sql
  000005_create_orders.up.sql
  000005_create_orders.down.sql
  000006_create_payments_refunds.up.sql
  000006_create_payments_refunds.down.sql
  000007_create_udhaar_ledger.up.sql
  000007_create_udhaar_ledger.down.sql
  000008_create_delivery_dispatch.up.sql
  000008_create_delivery_dispatch.down.sql
  000009_create_finance_reviews_audit.up.sql
  000009_create_finance_reviews_audit.down.sql
  000010_create_assistant_jobs_integrations.up.sql
  000010_create_assistant_jobs_integrations.down.sql
```

The exact grouping can change after inspecting the existing repository. The list above is a recommended logical sequence, not a requirement to create exactly ten files. The repository currently applies `0001_initial_foundation.up.sql`, `0002_onboarding.up.sql` and `0003_catalogue.up.sql` through its existing Go migration runner; the catalogue scope is intentionally grouped in `0003` rather than the example `000004`.

### 25.2 Migration rules

- Migrations are immutable once applied to a shared environment.
- Never edit an already-applied migration to change production/demo schema.
- Add a new migration for every subsequent schema change.
- Every migration must be deterministic and reviewed.
- Use transactions where PostgreSQL supports transactional DDL.
- Avoid long table locks on populated data.
- Add indexes concurrently where required and supported by the migration runner's transaction strategy.
- Back up important data before destructive migration.
- Down migrations are best-effort rollback tools; do not assume all data transformations are reversible.
- Seed/reference data changes must be versioned and idempotent.

### 25.3 Migration runner requirements

The migration runner must:
- Create/maintain a migration version table.
- Apply pending migrations in deterministic order.
- Refuse unexpected checksum/version drift where checksums are supported.
- Record applied version and timestamp.
- Fail fast with useful logs.
- Avoid running two migration processes concurrently.
- Support status/list command.
- Run in CI against an empty PostgreSQL database.
- Be safe to run at deployment according to the release procedure.

### 25.4 Existing database inspection

Before writing schema migrations, OpenCode must:
1. Inspect current migration files.
2. Inspect actual PostgreSQL tables, constraints and indexes in the target development database.
3. Compare existing schema with this document.
4. Identify duplicate, obsolete or conflicting tables.
5. Prepare a non-destructive migration plan.
6. Preserve existing data unless the owner explicitly approves reset.
7. Never use `DROP SCHEMA public CASCADE` as a routine development shortcut against shared/demo/production data.

---

## 26. Demo seed data boundaries

Demo data must be stored in PostgreSQL and inserted through backend seed scripts/migrations designed for demo use.

Requirements:
- Separate development/test/demo/production configuration.
- Seed is idempotent.
- Demo reset is explicit and protected.
- Production guard prevents demo reset/seed.
- Use stable IDs or stable unique keys.
- Track demo-owned records so reset does not delete real records.
- No hardcoded product/order/user/dashboard datasets in Flutter or React.
- Use normal API/business logic for demo workflows.
- Do not fabricate successful Razorpay transactions, OSRM distances or OpenWeather responses.
- Store demo credentials outside version control or generate them securely.
- Product images use Supabase Storage object keys from the supplied `product_images/` assets where appropriate.
- Agent licence documents are synthetic/private demo assets.

The exact personas, record counts, walkthroughs and reset commands are specified in `DEMO_DATA.md`.

---

## 27. Data privacy, retention and deletion

### 27.1 Sensitive data categories

- Email and phone.
- Customer saved address.
- Agent address and driving licence number/document.
- Agent latest GPS location.
- Payment provider references.
- Udhaar balances and ledger.
- Assistant recognized text, messages and tool logs.
- Admin audit details.

### 27.2 Retention rules

Confirmed:
- Agent route history is not retained.
- Only latest Agent location is stored.
- Raw assistant audio is not uploaded/retained by default.
- Financial/order history must remain available for reconciliation and Admin operations.

To be finalized in retention policy:
- Exact retention duration for user records after account suspension/deletion.
- Exact retention duration for assistant messages/summaries/tool logs.
- Exact retention duration for webhook metadata.
- Exact retention duration for audit logs.
- Licence document retention after Agent rejection/suspension.
- Whether and when latest GPS coordinate is cleared after active delivery.

Do not invent retention periods. Until a policy is finalized, minimize collection, restrict access and avoid storing unnecessary copies.

### 27.3 Deletion approach

- Soft-delete catalogue products.
- Preserve order/payment/credit/earning/audit history.
- Do not hard-delete a User with financial/operational references through ordinary account APIs.
- Handle privacy deletion/anonymization through an explicit reviewed policy.
- Revoke private storage access when a document is no longer required.
- Conversation deletion must follow the configured assistant retention policy.

---

## 28. Database environment configuration

Maintain separate database credentials and Supabase projects/configuration where possible for:
- Development.
- Automated test.
- Demonstration.
- Production, if later approved.

Required backend configuration categories:
- Database URL/credentials.
- Migration execution configuration.
- Connection pool settings.
- Storage endpoint/bucket configuration.
- Payment provider environment and secrets.
- Email provider configuration.
- Background worker settings.

Never commit database credentials. Never put Supabase service-role credentials in Flutter or React. Use TLS and least-privilege access.

---

## 29. Performance and connection management

Recommended baseline:
- Use a bounded Go PostgreSQL connection pool.
- Set connection max lifetime and idle timeout.
- Set statement and request timeouts.
- Avoid N+1 queries in catalogue/order/report screens.
- Paginate order, user, audit and report queries.
- Index actual filter/sort columns.
- Use explicit selected columns rather than `SELECT *` in security-sensitive repository methods.
- Keep transactions short.
- Do not call slow external APIs while holding database row locks.
- For OSRM, call provider before transaction when safe, then revalidate state inside transaction.
- Use deterministic row-lock order for multi-product stock reservation.
- Monitor Supabase connection limits and Render instance concurrency.

Do not add read replicas, partitioning, Redis or a separate data warehouse without measured need.

---

## 30. Reporting and reconciliation queries

Reports must be derived from persisted business transactions, not frontend hardcoded data.

Required source domains include:
- Orders and order items.
- Payments and refunds.
- Vendor sales/commission snapshots.
- Udhaar balances and ledger entries.
- Delivery assignments.
- Agent earning entries and payout batches.
- Cash handover records.
- Reviews.
- Audit records.

Reconciliation checks should include:
- Order total equals item subtotal + applicable fee(s), under the documented rounding policy.
- Pickup fee is zero.
- Pickup delivery fee is zero.
- Payment amount matches expected order amount.
- Paid UPI payment has server verification timestamp.
- Refund total does not exceed paid amount.
- Product reserved quantity equals sum of active reservations, if that is the selected representation.
- No reservation is both released and consumed.
- Udhaar outstanding equals opening/posted credits less repayments and reversals.
- Agent active count matches active assignments.
- Each eligible completed delivery has at most one earning entry.
- Payout batch total equals payout item sum.
- Cash handover amount matches the order's expected cash amount.

Any mismatch must be surfaced for investigation; do not silently rewrite ledger history.

---

## 31. Required database tests

### 31.1 Schema/migration tests

- Fresh database migration succeeds.
- Migration re-run is a no-op.
- Invalid migration fails safely.
- Constraints reject invalid states.
- Foreign keys prevent orphaned records.
- Unique constraints prevent duplicate identity/provider references/idempotency keys.
- Down migrations are tested where safe.
- Demo seed runs idempotently.

### 31.2 Domain persistence tests

- One Customer cannot create a second address.
- One order cannot contain products from multiple Vendors.
- Variant stock is not independently stored.
- Soft-deleted product cannot be ordered.
- Reservation cannot be duplicated.
- Reservation release/consumption cannot occur twice.
- UPI payment cannot become Paid without verified server evidence.
- Duplicate webhook does not duplicate posting.
- Credit limit is enforced under concurrent requests.
- Ledger rows cannot be modified by normal repository methods.
- One request cannot have two winning Agent assignments.
- Agent active cap is enforced under concurrent acceptance.
- Agent location update overwrites latest location rather than appending history.
- Duplicate cash confirmation is idempotent.
- Earning entry cannot duplicate for one assignment.
- Payout item cannot be included in multiple active payout batches.
- Review requires completed order.
- Audit record exists for sensitive Admin action.

### 31.3 Concurrency tests

Use real PostgreSQL integration tests, not only mocks, for:
- Two customers attempting to reserve the last available stock.
- Vendor acceptance racing the response timeout.
- Payment success racing payment timeout.
- Duplicate webhook delivery.
- Two Agents accepting one request simultaneously.
- Agent capacity reached by concurrent requests.
- Concurrent Udhaar credits near the limit.
- Duplicate repayment request.
- Cash handover confirmation retried.
- Worker retry after process interruption.

### 31.4 Privacy tests

- Vendor cannot query Customer email or address through customer-list repository/API.
- Customer cannot query credit ledger.
- Agent licence object cannot be accessed publicly.
- Agent cannot query another Agent's current location unless an explicitly authorized operational endpoint allows it.
- Customer cannot query Agent GPS.
- Assistant tool logs redact protected data.
- Audit logs never contain secrets.

---

## 32. Database implementation checklist

### Foundation
- [ ] Inspect existing schema and migrations before changing anything.
- [ ] Establish naming/type/UUID/time/money conventions.
- [ ] Create migration runner and migration history.
- [ ] Separate development/test/demo credentials.
- [ ] Create roles and canonical user identity.

### Identity and profiles
- [ ] Users and roles.
- [ ] Email/password identity.
- [ ] Google OAuth identity linking.
- [ ] Email verification/reset token metadata.
- [ ] Customer profile.
- [ ] One-address constraint.
- [ ] Vendor application/profile.
- [ ] Agent application/profile and private document key.

### Commerce
- [ ] Service PIN codes.
- [ ] Global categories.
- [ ] Products and one image key.
- [ ] Product variants with shared stock.
- [ ] Stock reservation lifecycle.
- [ ] Orders and immutable order-item snapshots.
- [ ] Order state events.

### Payments and finance
- [ ] Payment records.
- [ ] Razorpay webhook idempotency.
- [ ] Refund records.
- [ ] Udhaar credit relationship.
- [ ] Append-only credit ledger.
- [ ] Commission configuration and order snapshots.
- [ ] Customer delivery pricing configuration.
- [ ] Agent earning configuration and entries.
- [ ] Weekly payout batches/items.
- [ ] Cash handover confirmation.

### Delivery
- [ ] Delivery request and expiry.
- [ ] Atomic winning assignment.
- [ ] Agent active count/cap.
- [ ] Latest location only.
- [ ] No route-history table.
- [ ] Failed delivery and stock restoration.

### Platform and assistant
- [ ] Reviews and moderation.
- [ ] Admin settings.
- [ ] Audit logs.
- [ ] Assistant sessions/messages/summaries/tool logs/pending actions.
- [ ] Idempotency records.
- [ ] Durable background jobs.
- [ ] Optional weather cache only if needed.

### Validation
- [ ] Foreign keys, check constraints and unique indexes.
- [ ] Query indexes based on actual access patterns.
- [ ] Fresh database migration tests.
- [ ] PostgreSQL concurrency tests.
- [ ] Data reconciliation queries.
- [ ] Demo seed/reset safety tests.
- [ ] Privacy and retention checks.

---

## 33. OpenCode instructions

OpenCode must follow these instructions when implementing the database:

1. Read `PRD.md`, `ARCHITECTURE.md`, `DATABASE.md`, `API_SPECIFICATION.md` and `SECURITY.md` before implementing schema-dependent features.
2. Inspect the current repository, migration runner and actual database schema.
3. Do not assume the recommended table list is already implemented.
4. Produce a schema gap report before creating migrations.
5. Preserve existing data and working migrations.
6. Implement one domain migration group at a time.
7. Add constraints and indexes alongside each domain's tables.
8. Implement repository methods with explicit authorization-aware query scopes.
9. Implement transactions for stock, payments, Udhaar, delivery assignment, cash handover and earnings.
10. Add real PostgreSQL integration tests for concurrency-sensitive logic.
11. Do not expose raw database models directly as API response objects.
12. Do not allow Flutter or React clients to connect directly to PostgreSQL.
13. Do not hardcode demo business data in frontend source.
14. Keep private licence documents private.
15. Do not add route-history storage.
16. Do not use floating-point money.
17. Do not invent OSRM distances or payment success.
18. Mark every unresolved provider or retention choice as TBD.
19. Update this document when an owner-approved schema decision changes.
20. Never perform destructive production/demo database operations without explicit approval and verified backup.

---

## 34. Related specifications

- `PRD.md` — product scope and business rules.
- `IMPLEMENTATION_PLAN.md` — execution phases and completion gates.
- `ARCHITECTURE.md` — service boundaries and data ownership.
- `API_SPECIFICATION.md` — request/response and API validation.
- `SECURITY.md` — privacy, authorization and secrets.
- `INTEGRATIONS.md` — provider adapter behaviour.
- `VOICE_ASSISTANT.md` — assistant persistence and retention details.
- `TESTING.md` — database, integration and concurrency test matrix.
- `DEPLOYMENT.md` — Supabase and migration deployment.
- `DEMO_DATA.md` — seed personas, fixtures and safe demo reset.
- `DOCKER.md` — local PostgreSQL and development containers.
- `AGENTS.md` — OpenCode implementation instructions.

**Final rule:** This document is a detailed schema proposal grounded in the PRD's conceptual entities and invariants. Before applying it, OpenCode must inspect the actual repository and database. Where this document marks a field or table as recommended, keep the intent but adapt to the existing codebase and record the final decision. Do not treat engineering recommendations as new product-owner decisions.
