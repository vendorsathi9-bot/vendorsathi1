# VendorSaathi — Security Audit

**Date:** 2026-12-10
**Method:** Source review of the Go backend, both Flutter apps, and the React admin, plus live RBAC probes against a seeded throwaway API. No penetration test or load test was performed.
**Reference:** `docs/SECURITY.md`, `docs/API_SPECIFICATION.md`.

---

## 1. Summary

The security posture is sound for a development/demo build:

- Passwords are hashed with **argon2id** (production-equivalent flow also used by the seed).
- JWTs require a **≥32-character** signing secret (startup fails closed).
- Authentication endpoints are **rate-limited**.
- Authorization is enforced **server-side** by role; live probes returned `403` for cross-role access.
- Uploads are validated by **size, magic bytes, dimensions, and pixel count** before storage.
- Payment webhooks **fail closed** when the webhook secret is unset.
- Mobile tokens are stored in **platform secure storage**.
- Cleartext HTTP is permitted **only** for emulator/loopback hosts, not globally.

No application-level authorization bypass was found. The remaining items are configuration/secrets hygiene and deployment hardening.

---

## 2. Verified controls

### 2.1 Authentication
- `HashPassword` / `VerifyPassword` use argon2id (`m=65536,t=3,p=2`) with random salt and constant-time comparison (`backend/internal/identity/service/password.go`).
- Login returns a generic error to avoid account enumeration (covered by `sign_in_test.dart`: "failed sign-in shows a generic error and allows retry").
- JWT secret must be ≥32 chars or config load fails (`backend/internal/config/config.go`).
- Access/refresh tokens issued; logout endpoint present.

### 2.2 Authorization (RBAC)
Server-side role wrapping in `backend/internal/httpx/router/router.go`:
- `adminOnly` → `super_admin`
- `vendorOnly` → `vendor`
- `agentOnly` → `delivery_agent`
- `customerOnly` → `customer`

Live probes (temporary API, seeded DB):

| Request | Role | Result |
|---|---|---|
| `GET /api/v1/agent/earnings` | agent | 200 |
| `GET /api/v1/agent/delivery-requests` | agent | 200 |
| `GET /api/v1/admin/overview` | agent | **403** |
| `GET /api/v1/vendor/reports/overview` | vendor | 200 |
| `GET /api/v1/admin/overview` | vendor | **403** |

`/api/v1/admin/overview` is correctly wrapped in `wrapAuthRole(..., RoleSuperAdmin, ...)`.

### 2.3 Rate limiting
`rateLimited(...)` applies an in-memory per-client (`RemoteAddr`) limiter to `register`, `login`, `refresh`, `email/verify`, `email/resend-verification`, `password/forgot`, `password/reset`.

### 2.4 Input & upload validation
`UploadProductImage` (`backend/internal/catalogue/service/service.go`):
- Rejects empty or >5 MiB bodies.
- Validates declared type against **file magic bytes** (JPEG/PNG/WebP), not just the header.
- Rejects unreadable headers and decompression-bomb canvases (dimension and pixel caps).
- Requires an approved, non-suspended vendor.

Data access uses parameterized SQL throughout (sampled repositories); no string-concatenated query was found in the reviewed paths.

### 2.5 Transport
- Both apps use scoped `network_security_config.xml` allowing cleartext only for `10.0.2.2`, `127.0.0.1`, `localhost`.
- No global `usesCleartextTraffic=true`.

### 2.6 Secrets & payments
- `.env` is git-ignored (`.env`, `.env.*`); it is **not** committed.
- Payment webhooks reject requests when `RAZORPAY_WEBHOOK_SECRET` is empty (fail closed), and signatures are HMAC-SHA256 verified otherwise.
- Provider integrations (Razorpay/OSRM/Supabase/OpenWeather/Groq/OAuth) fail closed when credentials are absent — no fabricated success paths.
- Mobile access/refresh tokens use `FlutterSecureStorage` (`SecureTokenStore`).

### 2.7 CORS
Default allowed origins are `http://localhost:5173` and `http://localhost:3000`; production must set `CORS_ALLOWED_ORIGINS` explicitly. No wildcard default.

---

## 3. Findings

| ID | Severity | Finding | Recommendation |
|---|---|---|---|
| S-1 | Medium | Root `.env` contains live-looking Supabase/Razorpay/Groq keys in the working tree. Git-ignored but present on disk. | Keep out of any archive/screenshot; rotate keys if the directory was shared. |
| S-2 | Medium | `.env` `DATABASE_URL` points at an unreachable/malformed Supabase pooler; the running API uses a local override. | Replace with a valid, per-environment DSN before deployment; document the override. |
| S-3 | Medium | `RAZORPAY_WEBHOOK_SECRET` is empty, so webhook-driven payment confirmation is rejected. `GOOGLE_OAUTH_CLIENT_ID/SECRET` are empty. | Populate for any environment that accepts live/test webhooks or Google login; otherwise keep those features disabled. |
| S-4 | Low | Rate limiter keys on `r.RemoteAddr`; behind a reverse proxy all clients may share one bucket. | Honor a trusted `X-Forwarded-For` / configure `TrustedProxies`. |
| S-5 | Low | Generated demo password file (`demo_credentials.local`) contains plaintext by design. | It is `0600` and git-ignored; delete after demo; never copy into docs. |
| S-6 | Low | No git history exists, so historical secret leakage cannot be assessed. | Initialize a repo with a proper `.gitignore` before any publication; run a secret scanner. |
| S-7 | Info | Voice-assistant benchmark is below target, but all safety gates are clean (`unauthorized=0`, `sensitive_without_confirmation=0`, `duplicate_executions=0`). | Fix benchmark corpus/runner, do not relax confirmation/ownership/schema gates. |

---

## 4. Areas reviewed with no issue found

- Cross-role access to admin, vendor, and agent endpoints (server-enforced).
- Password storage and comparison.
- Upload content-type spoofing and decompression bombs.
- Global cleartext traffic.
- Fake success responses for unconfigured providers.
- Admin route stubs (none — all destinations implemented).

---

## 5. Conclusion

No critical or high-severity application vulnerability was identified. The actionable items are configuration and secrets hygiene (S-1 to S-3) plus deployment hardening (S-4, S-6). The assistant’s accuracy gap is a benchmark/measurement issue, explicitly **not** a reason to weaken authorization or confirmation controls.
