# VendorSaathi — REST API Specification

**File:** `API_SPECIFICATION.md`  
**Product source:** VendorSaathi Full PRD v2.1, dated 29 November 2026  
**API style:** Versioned REST over HTTPS  
**Base path:** `/api/v1`  
**Backend:** Go API on Render  
**Database:** PostgreSQL on Supabase  
**Status:** Detailed implementation contract  
**Audience:** OpenCode, Go backend engineers, Flutter/React engineers, QA and integration engineers

---

## 1. Purpose and authority

This document defines the HTTP API contract required by VendorSaathi: API conventions, authentication, authorization, request/response envelopes, domain endpoints, validation, state transitions, errors, pagination, idempotency, integrations, and verification.

### 1.1 Source labels

- **PRD-confirmed:** Explicitly required by the VendorSaathi PRD.
- **Contract proposal:** A concrete endpoint, field name or response shape proposed to make the PRD implementable. It is not a new product feature.
- **Implementation choice:** A technical decision that may be adjusted to fit the existing repository without changing product behaviour.
- **TBD:** A provider or operational detail not finalized in the PRD.

The PRD remains the source of truth. If a proposed request or response field conflicts with the PRD, follow the PRD and update this specification.

### 1.2 Product clients

The API serves:
1. The Customer App — an independent Flutter Android project with a dedicated Customer interface and navigation.
2. The Vendor & Delivery Agent App — a second independent Flutter Android project with separate role-based interfaces, navigation, dashboards and permissions for Vendors and Delivery Agents.
3. A React + Vite public landing page and protected Admin web dashboard.

The Customer App is not combined with the Vendor & Delivery Agent App, and there is no separate Vendor app or Agent app. Both Android apps consume these shared API contracts; after authentication, the shared app presents the experience authorized for the user's role, and permissions remain enforced by the backend. The Admin dashboard is a separate protected surface from the public landing page; the preserved landing build is served at `/` by the React + Vite Admin deployment, with protected routes under `/admin`.

### 1.3 Backend ownership

The Go backend is authoritative for:
- Authentication integration and account lifecycle.
- Role and resource authorization.
- Vendor/Agent approval and operational eligibility.
- Catalogue and inventory.
- Cart validation and pricing.
- Order lifecycle and timeouts.
- Payment creation and server-side verification.
- Udhaar credit and ledger.
- Delivery dispatch and atomic assignment.
- Agent GPS acceptance and retention.
- Cash handover.
- Commission, earnings and payout records.
- Reviews and moderation.
- Reports and Admin settings.
- Assistant tool authorization and execution.
- Integration secrets and provider calls.

Clients must never write directly to PostgreSQL business tables.

---

## 2. API conventions

### 2.1 Base URL and versioning

Production base URL is supplied through environment configuration:

```text
https://<configured-api-host>/api/v1
```

Do not hardcode the Render hostname in source code. Local, test, demo and production environments must have independent API base URLs.

All endpoints in this document are relative to `/api/v1`.

### 2.2 Transport

- HTTPS required outside local development.
- UTF-8 JSON request and response bodies.
- `Content-Type: application/json` for JSON bodies.
- `Accept: application/json`.
- Multipart upload only for documented file-upload endpoints.
- No client-to-database connections.
- No secrets in query parameters.

### 2.3 HTTP methods

| Method | Meaning |
|---|---|
| `GET` | Read resource; must not mutate business state |
| `POST` | Create resource or execute explicit action |
| `PUT` | Replace a resource representation where full replacement is intended |
| `PATCH` | Partial update |
| `DELETE` | Delete/disable resource only where product rules permit; soft deletion preferred |

Use action endpoints for meaningful state transitions instead of allowing clients to PATCH arbitrary status fields.

### 2.4 Standard success envelope

**Contract proposal:**

```json
{
  "data": {
    "id": "uuid",
    "status": "example"
  },
  "meta": {
    "request_id": "req_...",
    "served_at": "2026-11-29T10:30:00Z"
  }
}
```

For a collection:

```json
{
  "data": [],
  "meta": {
    "request_id": "req_...",
    "served_at": "2026-11-29T10:30:00Z",
    "pagination": {
      "limit": 20,
      "next_cursor": null,
      "has_more": false
    }
  }
}
```

Rules:
- `data` contains the resource/result.
- `meta.request_id` correlates logs and client error reports.
- `served_at` is UTC.
- Pagination metadata is present for paginated collection responses.
- Do not return internal database rows wholesale.
- Do not include password hashes, provider secrets, private storage service credentials or internal stack traces.

### 2.5 Standard error envelope

```json
{
  "error": {
    "code": "ORDER_STATE_CONFLICT",
    "message": "This order can no longer be accepted.",
    "field_errors": [],
    "retryable": false
  },
  "meta": {
    "request_id": "req_...",
    "served_at": "2026-11-29T10:30:00Z"
  }
}
```

`message` is safe for client display but must not be the only machine-readable signal. Clients branch on stable `code`.

`field_errors` example:

```json
[
  {
    "field": "pincode",
    "code": "INVALID_FORMAT",
    "message": "Enter a valid supported PIN code."
  }
]
```

Never expose SQL, stack traces, secrets, raw provider payloads or sensitive existence details.

### 2.6 Request and correlation identifiers

- Accept `X-Request-ID` if valid and within a configured length.
- Otherwise generate a server-side request ID.
- Return it in `meta.request_id` and `X-Request-ID`.
- Propagate correlation IDs to structured backend logs and provider adapter logs.
- Do not trust a client request ID for authorization or idempotency.

### 2.7 Idempotency

Required for state-changing operations that may be retried:
- Order creation.
- Vendor accept/reject/ready/picked-up.
- Payment creation and verification.
- Razorpay webhook processing.
- Stock reserve/release/consume operations.
- Agent acceptance/cancellation/pickup/delivery/failure.
- Cash handover and confirmation.
- Udhaar credit/repayment/reversal.
- Refund creation/recording.
- Payout recording.
- Assistant sensitive-action execution.

Header:

```http
Idempotency-Key: <client-generated-unique-key>
```

Rules:
1. Key is scoped to authenticated actor and operation.
2. Backend stores a request hash and final outcome.
3. Same key + same request returns the original outcome.
4. Same key + different request body returns `409 IDEMPOTENCY_KEY_REUSED`.
5. Concurrent duplicate requests must not execute twice.
6. Do not rely on in-memory idempotency state.
7. Expiry/retention duration is an implementation configuration and must be documented.

### 2.8 Money and numeric values

- JSON money fields are decimal strings, e.g. `"125.50"`.
- Do not serialize money as binary floating-point.
- Currency is explicit where useful; initial currency is expected to be INR.
- Server recalculates all prices, fees, commission, payment amounts and earnings.
- Client-supplied totals are informational only and must never be trusted.

### 2.9 Timestamps

- ISO 8601/RFC 3339 UTC timestamps ending in `Z`.
- Server uses authoritative time for deadlines.
- Client clocks are not trusted for expiry.
- Dates used for weekly reporting must have a documented business timezone.

### 2.10 Localization

- Accept `Accept-Language: en`, `kn`, or `hi` where localized messages are supported.
- User preference is persisted on the account.
- API validation/error codes remain stable across languages.
- Human-readable messages may be localized.
- Data values such as order state codes remain language-neutral; clients translate labels.
- AI Voice Assistant language behaviour is separately specified in `VOICE_ASSISTANT.md`.

---

## 3. Authentication and authorization

### 3.1 Authentication methods

PRD-confirmed:
- Email + password.
- Google sign-in.
- Email verification link for new email/password accounts.
- Email password reset.
- Phone number is not an authentication identifier.
- Matching verified email identities must resolve to one account without duplicate accounts.

### 3.2 Access token contract

**Implementation choice:** Use short-lived bearer access tokens and rotating refresh tokens. Exact token format and lifetime must be set in `SECURITY.md`/deployment configuration.

Protected request:

```http
Authorization: Bearer <access_token>
```

Refresh token must be stored using platform-appropriate secure storage in mobile clients and secure cookie/session handling for web where appropriate. Never store raw refresh tokens in PostgreSQL; persist only token hashes/family metadata.

### 3.3 Role claims

A token may carry:
- `sub`: canonical user UUID.
- `roles`: role codes.
- `session_id`: session identifier.
- `iat`, `exp`, `iss`, `aud`.

Important:
- Role claims are not the only authorization check.
- Backend rechecks account status and resource ownership.
- Vendor and Agent profile approval status is checked for operational endpoints.
- A shared Vendor/Agent app must not gain both modes simply because it is installed; the authenticated account's roles and profile state determine available modes.
- Admin routes require `super_admin`.
- Do not accept role, user ID or vendor ID from the request body as proof of authority.

### 3.4 Authorization matrix

| Domain/action | Customer | Vendor | Delivery Agent | Super Admin |
|---|---:|---:|---:|---:|
| Own profile | Read/update allowed fields | Read/update own profile | Read/update own profile | Operational access |
| Vendor application | No | Submit/own status | No | Review/manage |
| Agent application | No | No | Submit/own status | Review/manage |
| Catalogue | Browse | Own products CRUD | No | Global category administration |
| Customer address | Own only | No | No | Only when required for authorized operations |
| Orders | Own orders | Orders for own Vendor | Assigned/eligible delivery orders | Platform-wide operational access |
| Payment | Own payment status/action | Relevant Vendor payment/order status | No payment credentials | Refund/finance operations |
| Udhaar | Own current balance | Own Vendor relationships and current balances | No | Dispute/finance access |
| Delivery requests | Status only through own order | Relevant order state | Eligible open requests/own assignments | Platform-wide dispatch/escalation |
| GPS | No | No | Own current active-delivery update | Restricted operational view |
| Cash handover | Own order status where appropriate | Confirm own Vendor handover | Record own handover | Reconciliation |
| Reviews | Own eligible review | Read reviews for own Vendor | No | Moderate/remove |
| Reports | Own order summaries only where specified | Own Vendor reports | Own earnings | Platform reports |
| Settings/pricing | No | No | No | Super Admin only |
| Audit logs | No | No | No | Super Admin only |
| Assistant tools | Customer read-only/status allowlist | Vendor scoped allowlist | Agent read-only/status allowlist | Admin read-only/status allowlist |

### 3.5 Privacy constraints

- Vendor customer list returns customer name, phone and current Udhaar balance only.
- Vendor customer list must not return customer email, saved address or order history.
- Customer Udhaar endpoint returns current outstanding balance only; not ledger transactions.
- Agent location is not exposed to Customer.
- Licence documents are private.
- Admin access is audited.
- Assistant tools obey the same role and ownership boundaries as direct API calls.

---

## 4. Shared resource and validation conventions

### 4.1 UUID path parameters

All `{id}` parameters are UUIDs unless explicitly documented otherwise. Invalid UUID returns `400 INVALID_ID`.

### 4.2 Filtering

- Only documented filters are accepted.
- Reject unknown or malformed filter values where they could change query meaning.
- Apply authorization filters before pagination.
- Never fetch a broad dataset and filter sensitive rows in the client.

### 4.3 Sorting

- Allowlist sort fields.
- Default sort must be stable, usually `created_at DESC, id DESC`.
- Do not interpolate client sort values directly into SQL.

### 4.4 Pagination

**Contract proposal:** Cursor pagination for growing collections.

Query:
- `limit`: default 20, maximum 100.
- `cursor`: opaque cursor from previous response.
- Optional documented filters such as `status`, `from`, `to`, `vendor_id` only where caller is authorized.

Do not accept arbitrary SQL offsets or client-defined order expressions.

### 4.5 Validation

- Validate syntactic format at HTTP boundary.
- Validate business rules in domain services.
- Enforce integrity again in PostgreSQL.
- Return field errors for correctable input.
- Return conflict errors for state/ownership races.
- Trim and normalize text according to field rules.
- Preserve PIN code as text.
- Validate latitude/longitude bounds.
- Validate upload MIME type, size and file signature; filename extension alone is not sufficient.

---

## 5. API endpoint catalogue

The following endpoint paths are the proposed canonical API surface. The exact path naming can be adapted to the existing codebase, but every PRD operation must remain covered.

### 5.1 Auth and account endpoints

| Method | Endpoint | Auth | Purpose |
|---|---|---|---|
| `POST` | `/auth/register` | Public | Email/password registration |
| `POST` | `/auth/login` | Public | Email/password login |
| `POST` | `/auth/google` | Public | Exchange Google identity token |
| `POST` | `/auth/refresh` | Refresh token | Rotate/refresh session |
| `POST` | `/auth/logout` | Auth | Revoke current session |
| `POST` | `/auth/email/verify` | Public token | Verify email |
| `POST` | `/auth/email/resend-verification` | Auth or limited public flow | Resend verification |
| `POST` | `/auth/password/forgot` | Public | Request reset email |
| `POST` | `/auth/password/reset` | Public token | Set new password |
| `GET` | `/auth/me` | Auth | Current user and roles |
| `GET` | `/auth/sessions` | Auth | List current user's sessions if supported |
| `DELETE` | `/auth/sessions/{id}` | Auth | Revoke own session |

#### Register request

```json
{
  "name": "Example User",
  "email": "user@example.test",
  "password": "strong-password"
}
```

Validation:
- Name required and bounded.
- Email normalized and valid.
- Password follows security policy in `SECURITY.md`.
- Do not accept `role`, `status`, `is_admin`, `email_verified` or approval flags from the client.
- Customer registration creates Customer role by default unless the authenticated flow is explicitly for Vendor/Agent application.

Response: `201 Created`, account summary and verification-required state. Do not issue a fully privileged session before required email verification unless the authentication design explicitly permits a restricted verification session.

#### Login request

```json
{
  "email": "user@example.test",
  "password": "strong-password"
}
```

Response: access token/session information or secure session cookie according to client type. Do not reveal whether an email exists when login fails.

#### Google exchange request

```json
{
  "id_token": "<google-identity-token>"
}
```

Backend:
1. Validate signature, issuer, audience, expiry and nonce where applicable.
2. Require verified email claim.
3. Resolve existing Google identity or safely link to one account with matching verified email.
4. Avoid duplicate account creation.
5. Return canonical VendorSaathi user and session.
6. Never accept client-supplied Google email as proof.

#### Email verification request

```json
{
  "token": "<one-time-verification-token>"
}
```

One-time, expiring token. Return verified status without exposing token hash.

#### Forgot password request

```json
{
  "email": "user@example.test"
}
```

Return a generic success response regardless of whether the email is registered. Do not disclose account existence.

#### Password reset request

```json
{
  "token": "<one-time-reset-token>",
  "new_password": "new-strong-password"
}
```

Token must be one-time and expiry-limited. Revoke relevant sessions after successful reset.

### 5.2 Profile and language endpoints

| Method | Endpoint | Auth | Purpose |
|---|---|---|---|
| `GET` | `/profile` | Auth | Read own profile |
| `PATCH` | `/profile` | Auth | Update allowed profile fields |
| `PATCH` | `/profile/language` | Auth | Persist `en`, `kn` or `hi` |
| `GET` | `/profile/preferences` | Auth | Read persisted preferences |
| `PATCH` | `/profile/preferences` | Auth | Update supported preferences |

Language request:

```json
{
  "language": "kn"
}
```

Validation:
- Only `en`, `kn`, `hi`.
- English default.
- Selection can change without logout.
- Do not mix Tap-to-Read preference with AI Voice Assistant configuration unless the client preferences contract explicitly separates them.

Tap-to-Read may be stored locally or in profile preferences depending on the cross-device requirement. PRD requires user control and persistence behaviour; exact cross-device sync is an implementation choice. If stored server-side, use a separate preference field such as `tap_to_read_enabled` and default false. The API must not speak content or execute actions.

### 5.3 Customer address and serviceability endpoints

| Method | Endpoint | Auth | Purpose |
|---|---|---|---|
| `GET` | `/customer/address` | Customer | Get the one saved address |
| `PUT` | `/customer/address` | Customer | Create/replace one saved address |
| `DELETE` | `/customer/address` | Customer | Remove address if allowed by active-order constraints |
| `PUT` | `/customer/profile` | Customer | Update authenticated customer's name; validates 1–160 characters and records an audit event |
| `GET` | `/serviceability/pincodes/{pincode}` | Auth or public discovery policy | Check PIN support |

Address request:

```json
{
  "house_building": "12, Example Building",
  "street": "Main Road",
  "locality": "Example Locality",
  "city": "Mysuru",
  "state": "Karnataka",
  "pincode": "570001"
}
```

Rules:
- Only one address per Customer.
- Required address components must be validated.
- Pincode must be active in `service_pincodes` for delivery serviceability.
- Do not invent precise coordinates from a PIN code.
- The Customer's saved PIN is the location reference for vendor discovery.
- Vendor APIs must never receive this address through the Vendor customer list.
- If an order must be fulfilled, the address snapshot required for delivery should be stored under the privacy policy; the exact snapshot model is a database decision and must not leak through Vendor customer management.

### 5.4 Vendor application and profile endpoints

| Method | Endpoint | Auth | Purpose |
|---|---|---|---|
| `POST` | `/vendor/applications` | Auth user | Submit Vendor application |
| `GET` | `/vendor/application` | Vendor applicant | Read own application status |
| `GET` | `/vendor/profile` | Vendor | Read own Vendor profile |
| `PATCH` | `/vendor/profile` | Vendor | Update allowed profile fields |
| `PATCH` | `/vendor/availability` | Approved Vendor | Set Online/Offline |
| `PATCH` | `/vendor/fulfilment` | Approved Vendor | Independently set Delivery/Pickup toggles |
| `GET` | `/vendor/customers` | Vendor | Customer list with restricted fields |
| `GET` | `/vendor/customers/{customer_id}/udhaar-balance` | Vendor | Current balance only |

Vendor application request:

```json
{
  "business_name": "Example Stores",
  "owner_name": "Example Owner",
  "phone": "+91XXXXXXXXXX",
  "email": "store@example.test",
  "business_address": "Example full address",
  "latitude": 12.3000000,
  "longitude": 76.6000000
}
```

Validation:
- Required fields are present.
- Coordinates are both present or both absent during draft; final submission requires selected shop location per PRD.
- Coordinates are within geographic bounds.
- Do not request shop photo, Aadhaar, PAN or business registration document in initial Vendor application.
- Duplicate application/owner handling must be deterministic.
- Application enters Pending Review.
- Vendor cannot publish active catalogue or accept orders until approved.

Vendor availability request:

```json
{
  "status": "offline"
}
```

Allowed values: `online`, `offline`.

Rules:
- Only approved, non-suspended Vendor.
- Offline Vendor remains discoverable but cannot accept new orders.
- Do not automatically hide Offline Vendors.

Fulfilment request:

```json
{
  "delivery_enabled": true,
  "pickup_enabled": false
}
```

Rules:
- Toggles are independent.
- At least one mode may be required to accept new orders; enforce according to checkout eligibility.
- Pickup fee is always zero.

`GET /vendor/profile` and all three `PATCH` responses include the server-derived boolean `can_accept_new_orders`. It is `true` only when approval status is `approved`, `online_status` is `online`, and at least one of `delivery_enabled` / `pickup_enabled` is `true` (implementation decision D-015). Clients must display this value rather than computing their own eligibility. The flag governs **new** orders only; existing accepted orders continue through their lifecycle when a vendor switches Offline (PRD §7.2). A pending, rejected or suspended vendor receives `403 FORBIDDEN` from all three `PATCH` endpoints.

Vendor customer list response must include only:
- Customer display name.
- Phone number.
- Current Udhaar balance for that Vendor relationship.

It must not include email, address, order history or full credit ledger.

### 5.5 Delivery Agent application and profile endpoints

| Method | Endpoint | Auth | Purpose |
|---|---|---|---|
| `POST` | `/agent/applications` | Auth user | Submit Agent application |
| `POST` | `/agent/application/licence-upload` | Auth user | Upload licence image/PDF |
| `GET` | `/agent/application` | Agent applicant | Read own status |
| `GET` | `/agent/profile` | Agent | Read own profile |
| `PATCH` | `/agent/profile` | Agent | Update allowed fields |
| `PATCH` | `/agent/availability` | Approved Agent | Available/Unavailable toggle |
| `GET` | `/agent/availability` | Agent | Own approval, availability, active count and capacity |
| `GET` | `/admin/settings/agent-capacity` | Super Admin | Read maximum active deliveries per Agent |
| `PUT` | `/admin/settings/agent-capacity` | Super Admin | Configure maximum active deliveries per Agent (1–20) |
| `GET` | `/admin/settings/agent-earnings` | Super Admin | Read minimum pay and per-km pay in paise |
| `PUT` | `/admin/settings/agent-earnings` | Super Admin | Set minimum pay and per-km pay in paise |
| `GET` | `/agent/earnings` | Agent | Own earnings |
| `GET` | `/agent/earnings/summary` | Agent | Own earnings summary |

Agent application request:

```json
{
  "name": "Example Agent",
  "phone": "+91XXXXXXXXXX",
  "address": "Example address",
  "licence_number": "DL-EXAMPLE"
}
```

The licence document must be uploaded to private Supabase Storage through a controlled backend flow. The application submission must reference the server-issued object key; never accept an arbitrary public URL as proof of upload.

Rules:
- Name/email/password or Google identity, phone, address, licence number and licence document are required.
- Licence file accepts image or PDF under configured size/type limits.
- Only approved Agent may set Available.
- Pending, rejected or suspended Agent cannot receive/accept delivery requests.
- No automated licence-verification provider.

Availability request:

```json
{
  "status": "available"
}
```

Server checks approval and active-delivery cap. If the Agent is at cap, the API may allow the availability preference to remain Available only if dispatch eligibility separately excludes the Agent; choose one consistent model and document it. The PRD says agents at cap do not receive new requests.

The implemented model rejects an attempt to switch Available while at capacity.
An already Available Agent who later reaches capacity remains Available as a
preference, but `eligible_for_requests` becomes false and dispatch must exclude
the Agent. Until Super Admin sets the capacity, switching Available returns
`503 CAPACITY_NOT_CONFIGURED`. Pending, rejected and suspended Agents cannot
change availability. The configured cap has no invented default.

### 5.6 Catalogue and category endpoints

| Method | Endpoint | Auth | Purpose |
|---|---|---|---|
| `GET` | `/categories` | Public/auth | List active global categories |
| `GET` | `/vendors/{vendor_id}/products` | Public/auth | Browse Vendor products |
| `GET` | `/products/{product_id}` | Public/auth | Product detail |
| `GET` | `/vendor/products` | Vendor | Own product list |
| `POST` | `/vendor/products` | Vendor | Create product |
| `GET` | `/vendor/products/{id}` | Vendor | Own product detail |
| `PATCH` | `/vendor/products/{id}` | Vendor | Update product |
| `DELETE` | `/vendor/products/{id}` | Vendor | Soft-delete product |
| `PATCH` | `/vendor/products/{id}/availability` | Vendor | Manual availability toggle |
| `PATCH` | `/vendor/products/{id}/stock` | Vendor | Update stock quantity |
| `POST` | `/vendor/products/{id}/variants` | Vendor | Add variant |
| `PATCH` | `/vendor/products/{id}/variants/{variant_id}` | Vendor | Update variant |
| `DELETE` | `/vendor/products/{id}/variants/{variant_id}` | Vendor | Disable/soft-delete variant |
| `POST` | `/vendor/products/image-upload` | Vendor | Upload one image to the controlled product bucket |

All catalogue responses use the standard `{ "data": …, "meta": … }` envelope. List responses are `{ "categories": … }` or `{ "products": … }`; single-record responses are `{ "category": … }`, `{ "product": … }` or `{ "variant": …, "product": … }`. Variant mutations return the refreshed parent product as well because variants have no independent stock. The image-upload response is `{ "image": { "object_key": "products/…", "content_type": "…", "byte_size": 123 } }`.

Product create request:

```json
{
  "category_id": "uuid",
  "name": "Example Product",
  "description": "Product description",
  "base_price": "120.00",
  "stock_quantity": 25,
  "manual_availability": true,
  "image_key": "products/vendor-id/object-key"
}
```

Validation:
- Vendor is approved and owns the product namespace.
- Category exists and is active.
- Price >= 0.
- Stock >= 0.
- Product has one image reference in the initial scope.
- Image object key must be issued by the controlled storage upload process.
- Product is not orderable if manually unavailable, out of stock, soft-deleted, or Vendor is Offline/unapproved.
- No multiple product images.
- No Vendor-created categories.
- `image_key` must be a server-issued, unconsumed key owned by the authenticated Vendor; arbitrary URLs, client filenames and another Vendor's keys are rejected with 400 `VALIDATION_ERROR`.
- Every vendor catalogue **mutation** rechecks approval status server-side; a pending, rejected or suspended Vendor receives 403 `FORBIDDEN`. Vendor-owned reads (`GET /vendor/products`, `GET /vendor/products/{id}`) remain available to any authenticated account so a non-approved Vendor can inspect its own catalogue; they never expose another Vendor's records. Cross-vendor reads and mutations return 404 `NOT_FOUND`.
- Duplicate category slugs and duplicate active variant labels per product return 409 `RESOURCE_CONFLICT`. Strict JSON decoding rejects unknown fields: variants are created through their own endpoint (not embedded in product create) and `sort_order` is assigned by the server, not accepted from the client.
- A soft-deleted product remains in the Vendor's own list with `soft_deleted_at` set, is hidden from public reads, and cannot be mutated again. Historical `order_items` snapshots stay readable.
- `PATCH /vendor/products/{id}/stock` cannot set physical stock below `reserved_quantity`; the server returns 400 `VALIDATION_ERROR`.
- Image upload is multipart with field name `image`, accepts JPEG, PNG or WebP content detected from the bytes, and is capped at 5 MiB. Image headers must decode to a readable canvas no larger than 4096×4096 pixels and 16 megapixels; invalid dimensions return 400 `VALIDATION_ERROR`. If Supabase Storage is not configured with a dedicated product bucket, the endpoint returns 503 `SERVICE_UNAVAILABLE` instead of inventing a key.

Implementation note (PLAN-2.6): every product response also includes `image_url`, a runtime public delivery URL derived from `image_key` by the server-side resolver. It is `null` when storage is unconfigured, the key is absent, or the key is not a recognised public product object. The resolver never builds a public URL for private document keys (for example `agent-licences/...`), parent segments, absolute paths or client filenames. Supplied, owner-approved assets use keys under `supplied/<class>/` in the same public bucket; private licence documents remain in the separate private bucket and are never exposed through `image_url`.

Manual availability request:

```json
{
  "available": false
}
```

`PATCH /vendor/products/{id}/availability` accepts only the `available` boolean and maps it to the product's `manual_availability`. It returns 200 with `{ "product": … }`.

Variant create request:

```json
{
  "label": "500 g",
  "price": "75.00",
  "active": true
}
```

`POST /vendor/products/{id}/variants` returns 201 with both `{ "variant": … }` and the refreshed `{ "product": … }`; variant `PATCH` and `DELETE` return 200 with the same pair.

Rules:
- Variant has its own price.
- Variant does not have its own stock.
- Stock is shared by all variants of the parent product.
- A selected variant must belong to the product in the same Vendor catalogue.

Stock update request:

```json
{
  "stock_quantity": 40
}
```

Server must protect reserved stock. Do not allow a stock change that makes physical stock lower than currently reserved quantity. The PRD does not require a Vendor-facing stock-adjustment history screen or low-stock alerts.

Product JSON (returned by all product endpoints):

```json
{
  "id": "uuid",
  "vendor_id": "uuid",
  "category_id": "uuid",
  "name": "Example Product",
  "description": "Product description",
  "base_price": "120.00",
  "stock_quantity": 25,
  "reserved_quantity": 0,
  "available_quantity": 25,
  "manual_availability": true,
  "image_key": "products/vendor-id/object-key",
  "image_url": "https://<supabase-project>/storage/v1/object/public/product-images/products/vendor-id/object-key",
  "soft_deleted_at": null,
  "orderable": true,
  "created_at": "2026-11-30T00:00:00Z",
  "updated_at": "2026-11-30T00:00:00Z",
  "variants": []
}
```

`orderable` is derived on the server from approval status, Online/Offline status, active category, manual availability, positive available stock and non-deleted state. It describes eligibility for **new** orders only; existing accepted orders are unaffected by later Offline or catalogue changes.

Category JSON:

```json
{
  "id": "uuid",
  "name": "Vegetables",
  "slug": "vegetables",
  "description": null,
  "active": true,
  "sort_order": 10,
  "created_at": "2026-11-30T00:00:00Z",
  "updated_at": "2026-11-30T00:00:00Z"
}
```

Super Admin category management uses `/admin/categories` (see §10). `DELETE /admin/categories/{id}` sets `active=false`; it never removes category rows referenced by products. The default demo categories are seeded explicitly by an idempotent backend helper, never automatically at API boot.

### 5.7 Customer discovery and cart endpoints

| Method | Endpoint | Auth | Purpose |
|---|---|---|---|
| `GET` | `/discovery/vendors` | Customer | Search vendors by name/location and serviceability |
| `GET` | `/discovery/products` | Customer | Search products |
| `GET` | `/discovery/vendors/{id}/products` | Customer | Browse Vendor catalogue |
| `POST` | `/cart/validate` | Customer | Validate client cart against live catalogue |
| `POST` | `/cart/quote` | Customer | Obtain server-calculated quote from `items` and `fulfilment_type`; delivery uses the authenticated customer's saved address, not a client PIN |

The PRD requires vendor-name and product-name search. Vendors are sorted nearest-first using OSRM road distance from the Customer's saved PIN-code location. Do not substitute straight-line distance or fabricated road distance.

Discovery query parameters:
- `q`: vendor or product search text, depending on endpoint.
- `category_id`: optional active category.
- `fulfilment_type`: `delivery` or `pickup` where relevant.
- `limit`, `cursor`.

Discovery rules:
- Only show serviceable results according to the configured service PIN logic.
- Offline Vendor remains visible but cannot accept new orders.
- Delivery/Pickup availability must be reflected.
- Use OSRM for road-distance ordering.
- If OSRM fails after retry, expose unavailable distance/sort state; never fabricate.
- Do not show customer live tracking/ETA.

Cart validation request:

```json
{
  "items": [
    {
      "product_id": "uuid",
      "variant_id": "uuid",
      "quantity": 2
    }
  ]
}
```

Rules:
- Cart may contain one Vendor only.
- Reject mixed-Vendor items.
- Revalidate current price, product state, selected variant and stock.
- Client prices are ignored.
- Quantity must be a positive bounded integer.
- Do not reserve stock merely because a cart was validated.
- Cart may be local to client; no server cart persistence is required unless existing implementation needs it.

Quote request:

```json
{
  "items": [
    {
      "product_id": "uuid",
      "variant_id": "uuid",
      "quantity": 2
    }
  ],
  "fulfilment_type": "delivery"
}
```

Response includes server-derived item snapshots, subtotal, delivery fee (if delivery), zero pickup fee, commission snapshot only if needed internally, total, currency and quote expiry. Do not expose internal commission data to Customer unless required by product UI.

### 5.8 Order creation and Customer order endpoints

| Method | Endpoint | Auth | Purpose |
|---|---|---|---|
| `POST` | `/orders` | Customer | Place single-Vendor order |
| `GET` | `/orders` | Customer | List own orders |
| `GET` | `/orders/{id}` | Customer/authorized Vendor/Agent/Admin | Read authorized order view |
| `POST` | `/orders/{id}/cancel` | Customer | Cancel/request cancellation under stage rules |
| `GET` | `/orders/{id}/status` | Customer | Current status summary |

Order create request:

```json
{
  "items": [
    {
      "product_id": "uuid",
      "variant_id": "uuid",
      "quantity": 2
    }
  ],
  "fulfilment_type": "delivery",
  "payment_method": "upi"
}
```

Server must:
1. Authenticate Customer.
2. Resolve one Vendor from all item ownership.
3. Reject a mixed-Vendor cart.
4. Validate Vendor approval and fulfilment settings.
5. Validate Customer service PIN for Delivery.
6. Validate product/variant active state and stock.
7. Recalculate prices and fees.
8. Snapshot product name, variant, price, quantity, Vendor, commission basis/rate and fee calculations.
9. Create order in Placed/Awaiting Vendor state.
10. Set 10-minute Vendor response deadline.
11. Do not reserve stock until Vendor acceptance.
12. Do not initiate UPI payment before Vendor acceptance.
13. For Udhaar, verify approved Vendor-Customer relationship and available credit at the appropriate transactional point.
14. Return order status and deadline.

Order list:
- Customer sees own orders only.
- Vendor sees only orders belonging to own Vendor.
- Agent sees only assigned/eligible operational delivery information.
- Admin can access platform-wide views according to permissions.
- Pagination required.

Cancellation:
- Before Vendor acceptance: Customer may cancel automatically.
- After acceptance but before preparation starts: Customer may request cancellation; Vendor approval required.
- After preparation starts: Customer cancellation disabled.
- After dispatch/active delivery: Customer app does not support cancellation; operational exception handled through Vendor/Admin workflow.
- Return conflict with current status when cancellation is not allowed.
- Stock and payment/Udhaar state must reconcile.

### 5.9 Vendor order operations

| Method | Endpoint | Auth | Purpose |
|---|---|---|---|
| `GET` | `/vendor/orders` | Vendor | List own orders |
| `GET` | `/vendor/orders/{id}` | Vendor | Read own order detail |
| `POST` | `/vendor/orders/{id}/accept` | Vendor | Accept order and reserve stock |
| `POST` | `/vendor/orders/{id}/reject` | Vendor | Reject with reason |
| `POST` | `/vendor/orders/{id}/start-preparation` | Vendor | Mark Preparing |
| `POST` | `/vendor/orders/{id}/ready` | Vendor | Mark Ready |
| `POST` | `/vendor/orders/{id}/picked-up` | Vendor | Complete Customer Pickup |
| `POST` | `/vendor/orders/{id}/approve-cancellation` | Vendor | Approve eligible cancellation request |
| `POST` | `/vendor/orders/{id}/reject-cancellation` | Vendor | Reject eligible cancellation request |

Accept request may be empty. Server:
- Confirms Vendor owns order.
- Confirms Vendor is approved and Online.
- Confirms response deadline has not expired.
- Atomically reserves all item stock.
- Starts UPI 10-minute payment window only for UPI.
- Validates Udhaar before credit is posted.
- Returns current order/payment state.

Reject request:

```json
{
  "reason": "Item unavailable"
}
```

Reject requires a reason. Release any reservation only if one exists and is still reserved. Do not create a UPI payment.

Start preparation:
- Only valid after required payment condition is satisfied for UPI.
- Customer cancellation becomes disabled once preparation starts.

Ready:
- Manual Vendor action.
- Pickup orders await Customer collection.
- Delivery orders create a delivery request only after Ready.
- Delivery request is not created earlier.

Picked-up:
- Only for Pickup fulfilment.
- Vendor manually confirms Customer collection.
- Consume reserved stock exactly once.
- Mark order complete.

### 5.10 Payment endpoints

| Method | Endpoint | Auth | Purpose |
|---|---|---|---|
| `POST` | `/orders/{id}/payments/razorpay` | Customer | Create Razorpay Test Mode payment after Vendor acceptance |
| `POST` | `/payments/{id}/verify` | Customer session or provider evidence | Server-side verification |
| `POST` | `/webhooks/razorpay` | Provider signature | Receive webhook |
| `GET` | `/orders/{id}/payment` | Authorized order party | Read payment status |
| `POST` | `/orders/{id}/cash/record` | Authorized operational actor | Record Cash state where needed |
| `GET` | `/payments/{id}` | Authorized party/Admin | Read safe payment record |

Razorpay create request must not include a client-authoritative amount. Server derives amount from order snapshot.

Possible response:

```json
{
  "data": {
    "payment_id": "uuid",
    "provider": "razorpay",
    "provider_order_id": "provider-order-reference",
    "amount": "250.00",
    "currency": "INR",
    "status": "pending",
    "expires_at": "2026-11-29T10:40:00Z",
    "checkout": {
      "key_id": "public-checkout-key"
    }
  }
}
```

Only public checkout information may be returned. Never return secret key.

Payment rules:
- Razorpay Test Mode only.
- UPI initiation only after Vendor acceptance.
- Customer has 10 minutes after acceptance.
- Server-side verification required.
- Validate provider order ID, payment ID, amount, currency, signature and order relationship.
- Webhook signature verified using backend secret.
- Webhook event idempotent.
- Client success callback is not proof of payment.
- Cash and Udhaar do not wait for online payment.
- Late success after timeout/cancellation must enter explicit reconciliation handling; do not silently reactivate order.

### 5.11 Udhaar endpoints

| Method | Endpoint | Auth | Purpose |
|---|---|---|---|
| `GET` | `/customer/udhaar` | Customer | Current outstanding balances only |
| `GET` | `/vendor/udhaar/customers` | Vendor | Own customer balances and approval state |
| `POST` | `/vendor/udhaar/customers/{customer_id}/approve` | Vendor | Approve Customer and set credit limit |
| `PATCH` | `/vendor/udhaar/customers/{customer_id}/limit` | Vendor | Change credit limit |
| `POST` | `/orders/{id}/udhaar/charge` | Internal/order workflow | Post order credit |
| `POST` | `/vendor/udhaar/customers/{customer_id}/repayments` | Vendor | Record Cash/UPI repayment |
| `GET` | `/vendor/udhaar/summary` | Vendor | Aggregate current balances/report |

Approval request:

```json
{
  "credit_limit": "2000.00"
}
```

Repayment request:

```json
{
  "amount": "250.00",
  "method": "cash",
  "reference": "optional-reference"
}
```

Rules:
- Vendor approves Customer and sets limit.
- Order exceeding available credit is blocked.
- Ledger is append-only.
- Credit/repayment/reversal uses database transaction and idempotency.
- Cash or UPI repayment is supported.
- Customer UI sees current outstanding only.
- Vendor customer UI sees name, phone and current balance only.
- Do not expose full credit/repayment ledger to Customer or Vendor customer-list screens.
- Admin access for dispute/finance is restricted and audited.

### 5.12 Delivery dispatch endpoints

| Method | Endpoint | Auth | Purpose |
|---|---|---|---|
| `GET` | `/agent/delivery-requests` | Approved Available Agent | List eligible open requests |
| `POST` | `/agent/delivery-requests/{id}/accept` | Approved Available Agent | Atomic accept |
| `POST` | `/agent/delivery-requests/{id}/decline` | Approved Agent | Decline/hide from own list if supported |
| `GET` | `/agent/deliveries` | Agent | Own active and historical assignments |
| `GET` | `/agent/deliveries/{id}` | Assigned Agent | Delivery detail |
| `POST` | `/agent/deliveries/{id}/cancel` | Assigned Agent | Cancel assignment and return request to pool |
| `POST` | `/agent/deliveries/{id}/picked-up` | Assigned Agent | Mark pickup |
| `POST` | `/agent/deliveries/{id}/delivered` | Assigned Agent | Mark delivered |
| `POST` | `/agent/deliveries/{id}/failed` | Assigned Agent | Mark failed and return to Vendor |
| `GET` | `/agent/earnings` | Agent | Own completed-delivery earnings and payable balance |
| `GET` | `/admin/delivery-requests/escalated` | Super Admin | Expired requests awaiting reassignment |
| `POST` | `/admin/delivery-requests/{id}/reoffer` | Super Admin | Reopen an expired Ready request for 10 minutes |

Acceptance request:

```json
{
  "accepted": true
}
```

The body may be empty if endpoint semantics already mean accept. Use one consistent contract.

Server must:
- Confirm request is open and unexpired.
- Confirm Agent approved and Available.
- Confirm active count below configured cap.
- Atomically claim request.
- Ensure first successful acceptance wins.
- Increment active count once.
- Return `409 DELIVERY_REQUEST_ALREADY_ASSIGNED` to losing Agent.
- Not create two active assignments.

The implementation records the customer's saved address and the OSRM road
distance when the order is created. On Ready it snapshots the current Agent
minimum pay and per-km rate, computes the estimate in paise, and creates one
10-minute request in the same transaction as the order transition. If earning
rates are not configured, Ready returns an explicit service-unavailable error
without advancing the order. A delivery order created before address/distance
snapshot support returns `DELIVERY_SNAPSHOT_UNAVAILABLE` for manual resolution.

Delivery request:
- Created only after Vendor marks order Ready.
- Broadcast to all eligible approved Available Agents below active cap.
- Expires after 10 minutes.
- Expiry escalates to Super Admin handling.
- Agent cancellation returns request to pool immediately if still eligible.
- Agent manually chooses sequence when holding multiple active deliveries; no automatic route optimization.

Pickup/delivered/failed:
- Agent manually marks Picked Up at Vendor.
- Agent manually marks Delivered at Customer.
- Failed requires reason and return-to-Vendor workflow.
- Failed delivery restores reserved stock and reconciles financial records.
- Completion decrements active count once.
- Earning entry is generated once for eligible completed delivery.
- Agent cancellation is allowed before pickup and reopens the request for 10 minutes. The cancelling Agent is excluded from that request until an Admin reoffers it.
- Failed delivery requires a reason. Reserved inventory is released, and an existing Udhaar order debit is reversed in the same database transaction. If the remaining credit balance cannot cover reversal, the transition fails for manual reconciliation rather than posting a negative balance.
- Delivered cash orders remain unpaid until the Agent records the handover and the owning Vendor confirms receipt. The older Vendor cash endpoint serves pickup orders only.

### 5.13 Agent GPS endpoint

| Method | Endpoint | Auth | Purpose |
|---|---|---|---|
| `PUT` | `/agent/location` | Approved Agent with active delivery | Update latest location |

Request:

```json
{
  "latitude": 12.3000000,
  "longitude": 76.6000000,
  "accuracy_meters": 15.0,
  "recorded_at": "2026-11-29T10:30:00Z",
  "delivery_id": "uuid"
}
```

Rules:
- Accept only during active delivery.
- Validate Agent owns the active assignment.
- Expected update cadence is every 30 seconds.
- Store only latest location; overwrite previous value.
- No route history table.
- Do not collect background location while Agent is not actively delivering.
- Customer cannot read this endpoint/data.
- Ignore or reject stale/out-of-order timestamps according to server policy.
- Device timestamp is informational; server timestamp is authoritative.
- Clear/invalidate location when active delivery ends according to privacy policy.

### 5.14 Cash handover endpoints

| Method | Endpoint | Auth | Purpose |
|---|---|---|---|
| `POST` | `/agent/deliveries/{id}/cash-handover` | Assigned Agent | Record collected/handed-over cash |
| `POST` | `/vendor/cash-handovers/{id}/confirm` | Related Vendor | Confirm receipt |
| `GET` | `/vendor/cash-handovers` | Vendor | View own handover records |
| `GET` | `/admin/cash-handovers` | Super Admin | Reconciliation view |

Rules:
- Only relevant Cash orders.
- Agent records collection/handover.
- Vendor confirms receipt.
- Idempotency required.
- Discrepancies remain visible; no silent balance adjustment.
- No unrelated settlement feature is implied.

### 5.15 Admin endpoints

#### Account and application management

| Method | Endpoint | Purpose |
|---|---|---|
| `GET` | `/admin/vendors` | List/search/filter Vendors |
| `GET` | `/admin/vendors/{id}` | Vendor detail |
| `POST` | `/admin/vendors/{id}/approve` | Approve Vendor |
| `POST` | `/admin/vendors/{id}/reject` | Reject Vendor with reason |
| `POST` | `/admin/vendors/{id}/suspend` | Suspend Vendor |
| `POST` | `/admin/vendors/{id}/reactivate` | Reactivate Vendor if permitted |
| `GET` | `/admin/agents` | List/search/filter Agents |
| `GET` | `/admin/agents/{id}` | Agent detail |
| `POST` | `/admin/agents/{id}/approve` | Approve Agent |
| `POST` | `/admin/agents/{id}/reject` | Reject Agent with reason |
| `POST` | `/admin/agents/{id}/suspend` | Suspend Agent |
| `POST` | `/admin/agents/{id}/reactivate` | Reactivate Agent if permitted |
| `GET` | `/admin/users` | Search/manage accounts |
| `POST` | `/admin/users/{id}/suspend` | Suspend Customer/account |
| `POST` | `/admin/users/{id}/reactivate` | Reactivate if allowed |

Admin decisions must be audited. Licence document access must be through short-lived authorized access, not public object URLs.

#### Categories and service areas

| Method | Endpoint | Purpose |
|---|---|---|
| `GET` | `/admin/categories` | List all categories (implemented in PLAN-2.4) |
| `POST` | `/admin/categories` | Create global category (implemented in PLAN-2.4) |
| `PATCH` | `/admin/categories/{id}` | Update category (implemented in PLAN-2.4) |
| `DELETE` | `/admin/categories/{id}` | Deactivate category; preserve references (implemented in PLAN-2.4) |
| `GET` | `/admin/service-pincodes` | List supported PIN codes |
| `POST` | `/admin/service-pincodes` | Add PIN code |
| `PATCH` | `/admin/service-pincodes/{id}` | Activate/deactivate/update |
| `DELETE` | `/admin/service-pincodes/{id}` | Deactivate rather than destructive delete |
| `GET` | `/admin/delivery-rate` | Read the configured customer delivery rate in paise per km, or `null` |
| `PUT` | `/admin/delivery-rate` | Set `customer_delivery_rate_paise_per_km`; audited atomically |

Service PIN creation and update accept an optional `latitude`/`longitude` pair as the PIN location reference. Both coordinates must be supplied together and within valid ranges. Delivery quotes require an active PIN with coordinates, vendor coordinates, an Admin rate and a successful OSRM route. The fee rounds the route distance in metres to the nearest metre, then rounds `metres × rate_paise_per_km / 1000` to the nearest paise. Pickup fee is zero. When route or configuration is unavailable, the API returns an invalid quote with a clear reason and no fabricated amount.

Vendor-created categories are not allowed. Category creation, update and deactivation are Super Admin-only; deactivation preserves all product references and makes the category unavailable for new products and new orders. Service-PIN endpoints listed above remain planned and are not implemented by PLAN-2.4.

#### Orders, deliveries and operational escalations

| Method | Endpoint | Purpose |
|---|---|---|
| `GET` | `/admin/orders` | Platform-wide order list |
| `GET` | `/admin/orders/{id}` | Order detail |
| `GET` | `/admin/delivery-requests` | Open/expired/escalated requests |
| `GET` | `/admin/deliveries` | Delivery assignments |
| `POST` | `/admin/delivery-requests/{id}/reopen` | Reopen eligible expired/cancelled request |
| `POST` | `/admin/deliveries/{id}/intervene` | Authorized operational exception |
| `GET` | `/admin/cash-handovers` | Cash reconciliation |

Exact escalation/reassignment UI is deferred in the PRD. The API must support Admin visibility and a controlled intervention; do not invent automatic reassignment policy.

#### Pricing, commission, refunds and payout records

| Method | Endpoint | Purpose |
|---|---|---|
| `GET` | `/admin/settings/pricing` | Read current pricing settings |
| `PATCH` | `/admin/settings/pricing` | Update customer delivery rate and Agent pay settings |
| `GET` | `/admin/settings/commission` | Read commission config |
| `PATCH` | `/admin/settings/commission` | Update commission basis/rate |
| `GET` | `/admin/refunds` | List refunds |
| `POST` | `/admin/refunds` | Create refund record/action |
| `GET` | `/admin/payout-batches` | List weekly Agent payout batches |
| `POST` | `/admin/payout-batches` | Create weekly payout batch |
| `GET` | `/admin/payout-batches/{id}` | Read batch and items |
| `POST` | `/admin/payout-batches/{id}/review` | Review batch |
| `POST` | `/admin/payout-batches/{id}/approve` | Approve batch |
| `POST` | `/admin/payout-batches/{id}/record` | Record payout as manually processed |
| `POST` | `/admin/payout-batches/{id}/cancel` | Cancel eligible batch |

Rules:
- Commission basis can be product subtotal or total order amount including delivery fee.
- Existing orders retain commission snapshots.
- Customer delivery fee uses OSRM road distance × configured Customer per-km rate.
- Agent earning uses `max(minimum_agent_pay, OSRM_distance × configured_agent_per_km_rate)`.
- No fabricated road distance.
- Weekly payout records do not imply automated bank payout.
- Refund amount cannot exceed refundable paid amount.
- Admin changes are audited.

#### Reviews, reports, settings and audit

| Method | Endpoint | Purpose |
|---|---|---|
| `GET` | `/admin/reviews` | List/moderate reviews |
| `POST` | `/admin/reviews/{id}/remove` | Remove review |
| `GET` | `/admin/reports/overview` | Platform overview |
| `GET` | `/admin/reports/orders` | Order reports |
| `GET` | `/admin/reports/finance` | Financial summaries |
| `GET` | `/admin/reports/vendors` | Vendor reports |
| `GET` | `/admin/reports/agents` | Agent reports |
| `GET` | `/admin/audit-logs` | Search audit logs |
| `GET` | `/admin/settings` | Read operational settings |
| `PATCH` | `/admin/settings` | Update allowed settings |

Reports are API data for dashboards. PDF/Excel export is excluded. Do not add export endpoints.

### 5.16 Vendor reports endpoints

| Method | Endpoint | Purpose |
|---|---|---|
| `GET` | `/vendor/reports/overview` | Vendor performance overview |
| `GET` | `/vendor/reports/orders` | Vendor order counts/statuses |
| `GET` | `/vendor/reports/sales` | Sales totals |
| `GET` | `/vendor/reports/products` | Product performance where supported |
| `GET` | `/vendor/reports/udhaar` | Current balances and repayment summary |
| `GET` | `/vendor/reports/reviews` | Vendor reviews |

All queries scoped to authenticated Vendor. Do not expose another Vendor's records. No PDF/Excel export.

### 5.17 Weather endpoints

| Method | Endpoint | Auth | Purpose |
|---|---|---|---|
| `GET` | `/weather/current` | Auth | Current conditions |
| `GET` | `/weather/hourly` | Auth | Hourly forecast if provider plan supports |
| `GET` | `/weather/daily` | Auth | 7-day forecast if provider plan supports |
| `GET` | `/customer/weather/current` | Customer | Current conditions for saved address/service pincode |
| `GET` | `/customer/weather/hourly` | Customer | Hourly forecast for saved address/service pincode |
| `GET` | `/customer/weather/daily` | Customer | 7-day forecast for saved address/service pincode |

Rules:
- OpenWeather only.
- API key remains backend-side.
- Cache where appropriate.
- Include provider observation/fetch timestamp and freshness.
- If plan does not support a requested forecast, return explicit unavailable capability.
- Weather is informational only; no product, route, demand or pricing recommendations.

Current vendor weather uses the authenticated vendor's saved shop coordinates. The
backend calls OpenWeather Current Weather (`/data/2.5/weather`) and returns
`weather.temperature_c`, `humidity_percent`, `wind_metres_per_second`, optional
`rain_mm_last_hour`, `description`, `observed_at`, `fetched_at`, `stale`, and
`source`. Missing shop coordinates return `422 WEATHER_LOCATION_UNAVAILABLE`;
missing provider configuration or uncached provider failure returns
`503 WEATHER_UNAVAILABLE`. Stale cache responses are explicitly marked.
Hourly and daily routes return `503 WEATHER_CAPABILITY_UNAVAILABLE` until the
account's forecast entitlement is confirmed.

### Online Udhaar repayment endpoints

| Method | Endpoint | Auth | Purpose |
|---|---|---|---|
| `POST` | `/customer/udhaar/accounts/{account_id}/repayments/razorpay` | Customer | Create Test Mode Razorpay repayment order for own approved account |
| `POST` | `/customer/udhaar/repayments/razorpay/verify` | Customer | Verify checkout signature and captured provider payment, then post ledger credit |
| `POST` | `/webhooks/razorpay/udhaar` | Razorpay signature | Process captured repayment idempotently |

The existing `/webhooks/razorpay` endpoint also dispatches captured Udhaar
repayments, so an existing Razorpay webhook configuration can process both
order payments and Udhaar repayments.

The manual vendor repayment route accepts cash only. A captured online payment
that exceeds the current balance enters `needs_reconciliation` and does not
change the ledger automatically.

### 5.18 Assistant endpoints

PRD-confirmed:

All paths below are relative to `/api/v1`.

| Method | Endpoint | Purpose |
|---|---|---|
| `POST` | `/assistant/sessions` | Create session |
| `POST` | `/assistant/sessions/{id}/messages` | Submit recognized/typed text |
| `POST` | `/assistant/actions/{id}/confirm` | Confirm/reject sensitive action |
| `GET` | `/assistant/status` | Provider/model readiness without secrets |

Session create response includes session ID, allowed interaction modes and selected language if applicable.

Message request:

```json
{
  "text": "Show my latest order",
  "language": "en",
  "client_context": {
    "screen": "orders"
  }
}
```

Only allow bounded, non-sensitive client context. Do not accept client-supplied role as authority.

Message response may contain:
- Assistant text.
- Detected language.
- Intent category.
- Tool proposal/status.
- Pending confirmation identifier if sensitive action needs confirmation.
- Safe fallback/unavailable indicator.

Tool execution rules:
- Backend selects eligible Groq model.
- Groq is the only hosted LLM provider.
- Model-generated tool name/arguments are untrusted.
- Tool registry allowlists actions.
- Validate strict JSON schema.
- Check role, resource ownership and current state.
- Require explicit confirmation for sensitive actions.
- Use idempotency for state changes.
- Never permit cross-user access.
- If Groq unavailable, use only the narrow deterministic local fallback for explicitly supported commands; otherwise return unavailable.
- Never silently use another hosted provider.
- Raw audio is not uploaded/retained by default; client sends recognized text.
- Typed alternative exists.
- No always-on/background listening.

Confirmation request:

```json
{
  "decision": "confirm"
}
```

Allowed decisions: `confirm`, `reject`. Pending action is user-bound, expires and can execute once only. Revalidate authorization at confirmation and execution.

Status response must not expose API key, account secret, raw quota credentials or provider internals. It may expose safe state such as `available`, `degraded`, `unavailable`, selected public model label and fallback readiness.

---

## 6. State transition API rules

Clients cannot directly set arbitrary state strings. Use dedicated action endpoints.

### 6.1 Order lifecycle

| Current state | Action | Actor | Result / guard |
|---|---|---|---|
| Placed/Awaiting Vendor | Accept | Owning approved Online Vendor | Atomic stock reservation; UPI timer begins if UPI |
| Placed/Awaiting Vendor | Reject | Owning Vendor | Requires reason; terminal rejection |
| Placed/Awaiting Vendor | Timeout | System | Cancel/timed out after 10 minutes |
| Accepted | Start preparation | Vendor | Only after payment condition for UPI is satisfied |
| Accepted/Preparing | Ready | Vendor | Manual Ready transition |
| Ready Pickup | Picked Up | Vendor | Customer pickup completed; consume stock |
| Ready Delivery | Create delivery request | System | Only after Ready |
| Delivery Requested | Assign | Agent | Atomic first acceptance wins |
| Assigned | Picked Up | Assigned Agent | Manual pickup confirmation |
| Picked Up/Dispatched | Delivered | Assigned Agent | Complete delivery; consume stock |
| Active Delivery | Failed | Assigned Agent | Return to Vendor; restore stock/reconcile |
| Eligible early stage | Cancel | Customer | Automatic before acceptance; later request/approval rule |
| Accepted before preparation | Approve cancellation | Vendor | Release reservation and reconcile payment/credit |
| Any eligible state | Admin intervention | Super Admin | Audited exception path |

### 6.2 Payment lifecycle

- UPI payment cannot be created before Vendor acceptance.
- UPI expires after 10 minutes from acceptance.
- `paid` only after server-side Razorpay verification.
- Cash and Udhaar do not wait for online payment.
- Duplicate webhook is idempotent.
- Late success after expiry is a reconciliation exception.
- Refund does not rewrite original payment; it creates a refund record.

### 6.3 Stock lifecycle

- Reserve at Vendor acceptance.
- Release on eligible cancellation/rejection.
- Consume on successful Pickup/Delivered completion.
- Restore on failed delivery returned to Vendor.
- Every transition idempotent.
- All affected order/product/reservation rows updated transactionally.

Implementation note (PLAN-2.5): reservation, release and consumption are provided by the internal Go inventory service (`internal/inventory`) and are not exposed as standalone HTTP endpoints. The later order slice must invoke them from `/vendor/orders/{id}/accept`, rejection/cancellation paths and successful/failed fulfilment paths. Idempotency keys are operation-scoped: an acceptance key reserves every order line; cancellation/failure and fulfilment use their own keys for release/consumption. Repeating an operation with the same key returns the existing reservation and does not change stock twice. Manual `PATCH /vendor/products/{id}/stock` remains a physical-stock adjustment, writes one internal `manual_adjustment` event per request, and cannot set physical stock below `reserved_quantity`.

### 6.4 Delivery lifecycle

- Request after Ready only.
- 10-minute acceptance window.
- First Agent acceptance wins.
- Agent must be approved, Available and below active cap.
- Agent cancellation returns request to pool.
- Agent manually sequences multiple active deliveries.
- No automatic route optimization.
- No Customer live map/ETA.

---

## 7. Standard error catalogue

Use stable error codes. The following is the minimum proposed catalogue; add codes without changing existing meanings.

| HTTP | Code | Meaning |
|---:|---|---|
| 400 | `VALIDATION_ERROR` | Request syntax/field validation failed |
| 400 | `INVALID_ID` | Invalid path identifier |
| 400 | `INVALID_ENUM_VALUE` | Unsupported enum |
| 401 | `UNAUTHENTICATED` | Missing/invalid/expired authentication |
| 401 | `INVALID_CREDENTIALS` | Login failed |
| 403 | `FORBIDDEN` | Role/account not allowed |
| 403 | `ACCOUNT_SUSPENDED` | Account suspended |
| 403 | `EMAIL_NOT_VERIFIED` | Verification required |
| 403 | `PROFILE_NOT_APPROVED` | Vendor/Agent approval required |
| 404 | `NOT_FOUND` | Resource absent or intentionally concealed |
| 409 | `RESOURCE_CONFLICT` | Unique/state conflict |
| 409 | `ORDER_STATE_CONFLICT` | Order cannot transition |
| 409 | `ORDER_RESPONSE_EXPIRED` | Vendor response deadline passed |
| 409 | `PAYMENT_WINDOW_EXPIRED` | UPI deadline passed |
| 409 | `INSUFFICIENT_STOCK` | Stock insufficient |
| 409 | `MIXED_VENDOR_CART` | Cart contains multiple Vendors |
| 409 | `UDHAAR_NOT_APPROVED` | Credit relationship not approved |
| 409 | `UDHAAR_LIMIT_EXCEEDED` | Credit limit would be exceeded |
| 409 | `DELIVERY_REQUEST_EXPIRED` | Dispatch request expired |
| 409 | `DELIVERY_REQUEST_ALREADY_ASSIGNED` | Another Agent won |
| 409 | `AGENT_ACTIVE_LIMIT_REACHED` | Agent at configured cap |
| 409 | `IDEMPOTENCY_KEY_REUSED` | Key reused with different request |
| 422 | `UNSERVICEABLE_PINCODE` | PIN code not serviceable |
| 422 | `FULFILMENT_NOT_ENABLED` | Vendor does not support selected mode |
| 422 | `PAYMENT_NOT_VERIFIED` | Provider verification failed/not complete |
| 422 | `INVALID_STATE_TRANSITION` | Transition is not permitted |
| 429 | `RATE_LIMITED` | Request rate exceeded |
| 502 | `PROVIDER_UNAVAILABLE` | External provider unavailable |
| 503 | `SERVICE_UNAVAILABLE` | Internal dependency unavailable |
| 504 | `PROVIDER_TIMEOUT` | External provider timed out |

Do not use HTTP 200 for failed business operations.

---

## 8. External integration API boundaries

### 8.1 Razorpay

- Backend creates Razorpay Test Mode order after Vendor acceptance.
- Backend verifies signature/payment details.
- Backend receives webhook and validates signature.
- Webhook events are idempotent.
- Secret key never reaches clients.
- Provider event/raw payload storage is minimized and redacted.
- Exact Vendor payment routing is deferred; do not claim marketplace split settlement.

### 8.2 Supabase Storage

Recommended controlled upload flow:
1. Authenticated client requests upload authorization for a known purpose.
2. Backend validates role, entity and allowed file type/size.
3. Backend issues a short-lived upload permission or accepts a streamed upload.
4. Client uploads to private/public bucket according to asset category.
5. Backend validates completion and records object key.
6. Read access is served through public product image URL or short-lived signed URL for private documents.

Product images may be public/readable as required by catalogue. Agent licence documents must be private. Do not store raw file bytes in PostgreSQL.

### 8.3 OpenStreetMap and OSRM

- Use OSM for map display/data.
- Use OSRM for road distance/routing.
- Backend adapter owns routing calls.
- Retry according to bounded policy.
- Do not fabricate road distance.
- Discovery sorting and fee/earning calculations depend on valid OSRM distance.
- If route fails after retry, expose unavailable/error and allow delivery to continue manually as PRD states; financial calculation remains unresolved and must not use a guessed value.

### 8.4 OpenWeather

- Backend-only API key.
- Current conditions, hourly and 7-day forecast where selected plan/API supports.
- Include freshness and provider-unavailable state.
- No recommendation or pricing logic.

### 8.5 Google OAuth

- Validate ID token server-side.
- Check issuer, audience, signature, expiry and verified email.
- Resolve/link canonical user safely.
- Never accept client-provided email as proof.
- Do not request Google password.

### 8.6 Groq

- Only hosted LLM provider.
- API key server-side.
- Model allowlist contains only models benchmarked and verified eligible for the project's account.
- Automatic fallback only among pre-approved eligible Groq models.
- No other hosted provider fallback.
- Expose safe readiness status only.

---

## 9. Rate limiting and abuse controls

Rate-limit by user, IP and endpoint class as appropriate:
- Login and password reset.
- Registration and verification resend.
- Google token exchange.
- Upload authorization.
- Order creation.
- Payment initiation/verification.
- Agent accept requests.
- GPS updates.
- Assistant message submission.
- Admin mutation endpoints.

Rules:
- Use stricter limits for authentication and assistant endpoints.
- Return `429 RATE_LIMITED` with safe retry metadata.
- Do not make GPS cadence impossible; normal active delivery cadence is every 30 seconds.
- Rate limits must not replace business idempotency.
- Admin actions require audit records.
- Do not reveal whether an account exists through rate-limit responses.

---

## 10. Observability and audit requirements

Every request should have:
- Request ID.
- Authenticated actor ID when available.
- Role context.
- Route template (not raw sensitive URL data).
- HTTP status.
- Duration.
- Safe error code.
- Provider timing/status when applicable.

Do not log:
- Passwords.
- Access/refresh tokens.
- Google ID tokens.
- Razorpay secret/signatures or sensitive credentials.
- Full licence document contents.
- Signed private file URLs.
- Full customer addresses unless operationally necessary and redacted.
- Raw audio.
- Sensitive assistant tool arguments/results.

Audit sensitive domain mutations:
- Vendor/Agent approval, rejection, suspension.
- Category and service PIN changes.
- Pricing/commission changes.
- Refund creation and status.
- Payout batch actions.
- Review removal.
- Cash dispute/intervention.
- Admin order/delivery exception.
- Account role/status changes.

---

## 11. API implementation structure in Go

**Recommended package layout; adapt to the existing repository rather than replacing it blindly:**

```text
internal/
  transport/
    http/
      router.go
      middleware/
      response/
      validation/
      handlers/
  modules/
    auth/
      handler/
      service/
      repository/
      model/
    profile/
    customer/
    vendor/
    agent/
    catalogue/
    discovery/
    cart/
    order/
    inventory/
    payment/
    udhaar/
    delivery/
    location/
    cash/
    finance/
    review/
    admin/
    reports/
    weather/
    assistant/
  platform/
    database/
    storage/
    integrations/
      razorpay/
      google/
      osrm/
      openweather/
      groq/
    idempotency/
    jobs/
    audit/
    clock/
    logger/
```

Rules:
- Handler parses/authenticates/validates transport shape.
- Service/domain layer enforces business rules.
- Repository layer owns SQL and transaction primitives.
- Integration adapters isolate provider SDK/HTTP calls.
- Do not put business rules in handlers.
- Do not let handlers execute arbitrary SQL.
- Keep DTOs separate from database entities.
- Avoid circular module dependencies.
- Shared transaction helpers must not hide transaction boundaries.

---

## 12. API security checklist

- [ ] HTTPS enforced.
- [ ] Access token validation checks signature, issuer, audience and expiry.
- [ ] Refresh tokens rotate and are stored hashed.
- [ ] Email verification enforced where required.
- [ ] Google identity token verified server-side.
- [ ] Role authorization applied.
- [ ] Resource ownership verified on every object endpoint.
- [ ] Account suspension enforced.
- [ ] Vendor approval/Online state enforced for order acceptance.
- [ ] Agent approval/availability/cap enforced for delivery acceptance.
- [ ] Client-supplied price/total/commission/earning ignored.
- [ ] Idempotency on all critical mutations.
- [ ] Razorpay server verification and webhook signature validation.
- [ ] Upload MIME/signature/size checks.
- [ ] Licence documents private.
- [ ] Vendor cannot read Customer address/order history/email.
- [ ] Customer cannot read Udhaar ledger.
- [ ] Customer cannot read Agent GPS.
- [ ] Assistant tool allowlist and confirmation enforced.
- [ ] Logs redact secrets and personal data.
- [ ] Admin mutations audited.
- [ ] Rate limiting active.

---

## 13. API testing requirements

### 13.1 Contract tests

For every endpoint:
- Correct method/path.
- Authentication requirement.
- Role requirement.
- Request schema.
- Response schema.
- Validation errors.
- Not-found behaviour.
- Ownership isolation.
- State conflict behaviour.
- Idempotency behaviour where applicable.

### 13.2 Critical workflow tests

1. Customer registration → email verification → login.
2. Google sign-in → safe identity linking.
3. Vendor application → Admin approval → Vendor Online.
4. Agent application/licence upload → Admin approval → Available.
5. Product create/update/soft delete with variants and shared stock.
6. Customer discovery using saved PIN and OSRM road distance.
7. Single-Vendor cart validation.
8. Order placement → Vendor accepts within 10 minutes.
9. Vendor timeout automatically cancels.
10. Stock reservation is atomic.
11. UPI payment starts only after acceptance.
12. Razorpay server verification marks Paid.
13. UPI timeout cancels and releases stock as required.
14. Cash and Udhaar do not wait for online payment.
15. Udhaar limit enforcement under concurrent requests.
16. Vendor Ready → delivery request broadcast.
17. Two Agents accept simultaneously; exactly one wins.
18. Agent active cap enforced.
19. Agent GPS updates latest coordinate only.
20. Agent pickup/delivery/failed workflows.
21. Failed delivery restores stock and reconciles finance.
22. Cash handover and Vendor confirmation are idempotent.
23. Agent earning formula uses OSRM distance and configured minimum.
24. Weekly payout records reconcile.
25. Review eligibility and Admin removal.
26. Admin pricing and commission changes preserve order snapshots.
27. Assistant tool authorization/confirmation and Groq-only fallback.
28. Localization preference changes without logout.
29. Tap-to-Read remains separate from assistant and causes no business action.

### 13.3 Concurrency tests

Use real PostgreSQL:
- Two requests reserve last stock.
- Vendor accept races timeout.
- Payment success races payment timeout.
- Duplicate webhook delivery.
- Two Agents accept one request.
- Concurrent Agent assignments reach cap.
- Concurrent Udhaar orders approach limit.
- Duplicate cash confirmation.
- Duplicate assistant sensitive action confirmation.

### 13.4 Privacy tests

- Customer A cannot access Customer B order/address.
- Vendor A cannot access Vendor B catalogue-management/order records.
- Vendor cannot access Customer email/address/order history from customer list.
- Customer cannot access detailed Udhaar ledger.
- Agent cannot access another Agent's delivery.
- Customer cannot access Agent GPS.
- Private licence URL cannot be accessed without authorized short-lived access.
- Admin endpoints reject non-Admin tokens.
- Assistant cannot bypass the same resource authorization.

---

## 14. OpenAPI documentation requirements

Generate and maintain an OpenAPI 3.x document from the implemented contract.

The OpenAPI file should:
- Define server environments through configuration.
- Define bearer authentication.
- Define common success/error envelopes.
- Define request and response schemas.
- Define path/query parameters.
- Define enum values.
- Define idempotency header where required.
- Define pagination.
- Define endpoint tags by domain.
- Document role and state preconditions.
- Avoid exposing internal-only fields.
- Include examples that use fictional data.
- Be validated in CI.
- Stay synchronized with Go handlers and contract tests.

Do not generate a misleading OpenAPI file containing endpoints that are not implemented. Mark planned endpoints as planned in implementation tracking, not as live production capability.

---

## 15. OpenCode implementation instructions

OpenCode must:

1. Read `PRD.md`, `ARCHITECTURE.md`, `DATABASE.md`, `SECURITY.md` and `INTEGRATIONS.md` before implementation.
2. Inspect existing Go routes, handlers, DTOs, middleware, service layer, SQL repositories and migrations.
3. Produce an endpoint gap matrix against this document before creating duplicate routes.
4. Preserve existing working endpoints and route names unless a documented migration is needed.
5. Implement shared response/error middleware first.
6. Implement authentication and authorization before protected business routes.
7. Implement domain endpoints in dependency order: identity → profiles/onboarding → catalogue → discovery/cart → orders/inventory → payments/Udhaar → delivery → finance/Admin → assistant.
8. Implement database transactions before exposing high-risk mutation endpoints.
9. Add idempotency for every critical mutation listed above.
10. Use explicit DTOs; never serialize database rows directly.
11. Add ownership and privacy tests for every resource endpoint.
12. Add real PostgreSQL concurrency tests for stock, payments, Udhaar and delivery assignment.
13. Keep Razorpay Test Mode only.
14. Keep Groq as the only hosted LLM provider.
15. Never invent OSRM distance or payment success.
16. Do not add push/SMS/general notification APIs.
17. Do not add report export APIs.
18. Do not add Customer live tracking/ETA endpoints.
19. Do not add vendor settlement/split-payout APIs.
20. Update OpenAPI and tests whenever an endpoint contract changes.

---

## 16. Decisions that remain deferred

Do not silently resolve these through API implementation:

- Exact Razorpay Vendor routing/platform payment arrangement.
- Exact email delivery provider for verification/reset.
- Admin frontend hosting.
- Exact OpenWeather plan/quotas and supported forecast endpoints.
- Groq model eligibility and rate limits for the account.
- Final OSRM distance-failure financial adjustment/retry workflow.
- Exact Admin UI/action sequence for expired delivery request escalation.
- Exact assistant conversation retention duration.
- Exact policy for cross-device Tap-to-Read preference persistence.
- Exact retention/clearing time for latest Agent GPS after delivery.

Use explicit configuration or an unavailable/error state where appropriate. Obtain owner approval if a deferred detail changes a confirmed user-facing rule.

---

## 17. Related documents

- `PRD.md` — product requirements and acceptance criteria.
- `IMPLEMENTATION_PLAN.md` — phases, task dependencies and completion gates.
- `ARCHITECTURE.md` — system and service boundaries.
- `DATABASE.md` — PostgreSQL schema and transactional invariants.
- `SECURITY.md` — authentication, authorization, privacy and secrets.
- `UI_UX_GUIDELINES.md` — client behaviour and UI state handling.
- `INTEGRATIONS.md` — external provider adapters.
- `VOICE_ASSISTANT.md` — assistant architecture, model routing and tool policy.
- `TESTING.md` — unit, integration, API and end-to-end tests.
- `DEPLOYMENT.md` — environment and deployment configuration.
- `DEMO_DATA.md` — demo personas, seed data and reset safety.
- `AGENTS.md` — OpenCode operating instructions.

**Final rule:** This API specification translates the PRD's domain API groups and business rules into a concrete proposed REST contract. Endpoint paths and payload field names are implementation proposals; the product behaviour, privacy boundaries, timers, authorization rules, financial invariants and exclusions are not optional. Inspect the existing repository before adding or renaming routes.

### Phase 7 implemented admin routes (2026-12-02)

`GET /admin/vendors` and `GET /admin/agents` also accept `q` for name/phone search while preserving status filters and cursor pagination. `GET /admin/agents/{id}/summary` returns current availability, active/completed counts, earned/unbatched amounts and the latest location only.

All routes below require a live Super Admin session. List endpoints use a maximum page size of 100 and return `has_more` where applicable.

| Method | Endpoint | Behaviour |
|---|---|---|
| `GET` | `/admin/customers?q=&status=&limit=&offset=` | Customer account list |
| `PATCH` | `/admin/customers/{id}/status` | Set `active` or `suspended` with a reason; revoke sessions and audit |
| `GET` | `/admin/products?q=&limit=&offset=` | Catalogue inspection |
| `POST` | `/admin/products/{id}/remove` | Soft remove with a reason and audit; historical order lines remain |
| `GET` | `/admin/orders?status=&q=&limit=&offset=` | Platform order list |
| `GET` | `/admin/orders/{id}` | Line snapshots, payment rows and status events |
| `POST` | `/admin/orders/{id}/cancel` | Cancel a **placed** order with a reason; reverse posted Udhaar credit atomically |
| `GET` | `/admin/reports/overview?period=daily\|weekly\|monthly` | Asia/Kolkata period metrics and current Udhaar balance |
| `GET` | `/admin/settings/commission` | Current basis and rate in basis points |
| `PATCH` | `/admin/settings/commission` | Change basis/rate for future orders; audit old and new values |
| `GET` | `/admin/refundable-payments` | Verified paid UPI payment records and reserved refund amount |
| `GET`, `POST` | `/admin/refunds` | List or record a refund request; POST requires `Idempotency-Key` and is **not** a provider refund |
| `GET` | `/admin/finance/reconciliation` | Counts of Udhaar, UPI, commission, payout and cash mismatches |
| `GET` | `/admin/audit-logs?action=&entity_type=&limit=&offset=` | Admin action audit history, including before/after metadata |

Refund requests remain `requested` until a separately verified Razorpay Test Mode refund workflow is implemented. Admin order cancellation is intentionally limited to `placed` because later states can hold stock, provider payments, or live deliveries. The existing PRD route table above includes planned operations that remain unavailable.
