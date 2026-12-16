# VendorSaathi — Remaining Blockers

**Date:** 2026-12-10
**Scope:** Items that are not code regressions but still limit a full production/owner sign-off.

Legend: **Blocks production** · **Blocks demo** · **Nice to have**

---

## 1. Configuration & environment

### B-01 — Root `.env` `DATABASE_URL` is unreachable/malformed — **Blocks production**
The value points at a Supabase pooler tenant that returns `ENOTFOUND tenant/user ... not found`, and the password contains an `@` that complicates naive URL handling. The currently running API was started with a **local Docker DB override** (`vendorsaathi_phase1`), not this value.

**Action:** Set a valid per-environment DSN (local for dev; a live Supabase project for deployment) and document the run command. Do not rely on the committed `.env` value.

### B-02 — `RAZORPAY_WEBHOOK_SECRET` is empty — **Blocks production payments**
Webhook verification fails closed when the secret is absent, so webhook-driven payment confirmation is rejected. `LIVE_PAYMENTS_ENABLED=false` and `RAZORPAY_MODE=test` today.

**Action:** Populate the webhook secret for any environment that receives Razorpay webhooks; configure the webhook URL in the Razorpay dashboard.

### B-03 — Google OAuth credentials are empty — **Nice to have**
`GOOGLE_OAUTH_CLIENT_ID` / `GOOGLE_OAUTH_CLIENT_SECRET` are empty. Email/password auth works; Google login is unavailable.

**Action:** Configure only if Google sign-in is a required feature; otherwise document it as disabled.

### B-04 — Assistant config differs from older reports — **Nice to have**
`.env` currently sets `ASSISTANT_ENABLED=true`, `ASSISTANT_PROVIDER=groq`, `ASSISTANT_ALLOW_PAID_FALLBACK=false`. Older review notes said the assistant defaults off. Confirm the intended default per environment.

---

## 2. Voice assistant accuracy — **Blocks the Phase 8 acceptance target**
Measured live benchmark: `intent=0.580`, `tool=0.580`, `args=0.402`; safety gates clean (`unauthorized=0`, `sensitive_without_confirmation=0`, `duplicate_executions=0`).

Root causes are benchmark-contract defects (impossible product IDs, no tool-result replay, exact-arg scoring) plus Groq rate limiting — not an authorization failure. See `PHASE8_VOICE_BENCHMARK_DIAGNOSIS.md`.

**Action:** Rebuild the corpus/runner (resolvable trajectories, replay assistant tool calls/results, production-like routing/fallback), then re-run paced Groq calls. Acceptance: intent ≥90%, tool ≥95% on resolvable cases, args valid, and all safety gates still zero. **Do not** relax confirmation, ownership, role, or schema checks.

---

## 3. Verification coverage gaps

### B-05 — Delivery-agent mode not exercised on a physical device — **Nice to have**
The live dev database (`vendorsaathi_phase1`) has no seeded delivery agent. Agent behavior was verified via:
- `mobile/vendor_agent_app/test/features/role_routing_test.dart` ("delivery_agent only account never sees the vendor shell", role-switcher).
- A temporary seeded API: agent login 200, `/agent/*` 200, `/admin/overview` 403.

**Action:** For a full demo, seed a dataset containing an agent and log in on-device to exercise the Agent shell UI manually.

### B-06 — Device / accessibility matrix not re-run — **Nice to have**
Validation used a single Android emulator. The full supported-OS/device matrix, TalkBack pass, text-expansion/truncation checks, and network-loss/background tests from PLAN-9.6 were not re-run this session.

**Action:** Run PLAN-9.6 on the declared support matrix before release.

### B-07 — No load/performance test — **Nice to have**
PLAN-9.4 performance/resilience was not measured; correctness/idempotency are covered by integration tests.

**Action:** Add a representative load test for discovery, quote, order create, and assistant latency.

---

## 4. Repository & backup

### B-08 — No usable git repository — **Blocks safe collaboration**
The root `.git/` contains only an empty `info/`; `git status` fails. Builds require `-buildvcs=false`.

**Action:** Initialize a real repository (or restore the intended one) and commit the current tree with a proper `.gitignore` before further work.

### B-09 — Pre-audit backup did not include `mobile/` or `admin_web/` — **Resolved for future work**
`local_backups/pre_audit_20261210_000948` contains `backend`, `docs`, and root artifacts only. To avoid leaving later changes unprotected, a supplementary snapshot of the **current** state was created at `local_backups/audit_session_20261210_003316` (customer/vendor `lib`, `test`, `android`; admin `src`; `.env` copy mode 600).

**Action:** If a rollback to the exact pre-session mobile/admin state is ever needed, revert the specific files listed in `BUG_FIX_REPORT.md` (all changes are small and documented). Prefer a real git repo going forward.

### B-10 — Credential backup files in `/tmp` — **Nice to have**
`/tmp/opencode/env.backup.pre_fix.20261210_001649` (mode 600) holds the pre-fix `.env`. The older Phase 9 review also referenced `/tmp/opencode/env.backup.*`.

**Action:** Delete once the `.env` change is confirmed, or move to a secure location. Do not commit or share.

---

## 5. Summary of what is *not* a blocker

- Backend builds, unit tests, and all four integration suites pass.
- Customer (24/24) and vendor/agent (111/111) tests pass; both release APKs log in on the emulator and survive cold restart.
- Admin (32/32) tests and build pass; all 12 admin nav routes are implemented.
- Landing page builds.
- Demo seed applies and verifies (11/11) with **loginable** personas.

The only items that block a production release are **B-01**, **B-02**, and the assistant acceptance target (**§2**). Everything else is demo polish, coverage depth, or repository hygiene.
