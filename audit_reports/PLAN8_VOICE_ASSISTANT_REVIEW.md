# Phase 8 — AI Voice Assistant, Weather Completion, and Tap-to-Read Review

Date: 2026-12-04
Scope: PLAN-8.1 → 8.7 (voice assistant client, Groq-only routing, intent/tool/confirmation layer, Kannada/code-mixed support, safety benchmark gate, Tap-to-Read completion, weather integration completion)

Status: **Implemented and validated for all locally verifiable behaviour. Live Groq benchmark and OpenWeather account/quota verification remain blocked because no provider credentials exist in this environment. Device-level STT/TTS and release size evidence also remain unmeasured.**

This report supersedes the 2026-12-03 draft. The earlier "deferred by design" statements are no longer accurate: the Flutter assistant client, 150-utterance corpus, and Tap-to-Read surfaces are implemented.

---

## 1. Verification run on 2026-12-04

| Gate | Command | Result |
|---|---|---|
| Backend build/tests | `go test -buildvcs=false ./...` | **pass** (all packages) |
| Backend vet | `go vet -buildvcs=false ./...` | **pass** (no output) |
| Assistant + weather focused | `go test -buildvcs=false ./internal/assistant/... ./internal/weather/... ./internal/httpx/...` | **pass** |
| Assistant benchmark corpus | `go test -buildvcs=false ./internal/assistant/benchmark -count=1 -v` | **pass**; live gate **skipped** (no key/predictions) |
| Weather unit tests | `go test -buildvcs=false ./internal/weather/... -v` | **4/4 pass** |
| Vendor/Agent Flutter | `dart format`, `flutter analyze`, `flutter test`, `flutter build apk --debug` | analyze clean; **111/111 tests**; APK built |
| Customer Flutter | `dart format`, `flutter analyze`, `flutter test`, `flutter build apk --debug` | analyze clean; **23/23 tests**; APK built |
| Admin web | `npm test`, `npm run build` | **32/32 tests** (plus server route test); build ✓ |

Provider key presence check (values not printed):

| Variable | State |
|---|---|
| `GROQ_API_KEY` | **unset** |
| `OPENWEATHER_API_KEY` | **unset** |
| `RAZORPAY_KEY_ID` | set |
| `SUPABASE_SERVICE_ROLE_KEY` | set |
| `GOOGLE_CLIENT_ID` | unset |
| `OSRM_BASE_URL` | set |

---

## 2. Implemented

### 2.1 Backend assistant (`backend/internal/assistant/`)

- **Config** (`config/`): Groq-only provider; disabled by default; rejects non-Groq provider, missing key when enabled, paid fallback, and unsafe model/limit values.
- **Sessions/messages** (`session/`, `message/`): ownership-bound session and message persistence; bounded context; orchestration pipeline.
- **Context** (`context/`): bounded history, language hint, safety system prompt, tool-message linking.
- **Groq client** (`provider/groq/`): chat completions with tools; typed rate-limit/model-unavailable/auth/timeout errors; malformed or empty responses fail closed.
- **Routing** (`routing/`): primary plus approved fallback models, cooldown per model, status/readiness reporting, fail-closed when no eligible model.
- **Tools** (`tools/`): role allowlists, deterministic ordering, strict JSON-schema argument validation, state-changing/confirmation classification, rejection of model-supplied ownership fields and invalid state transitions. Registered vendor tools: `search_vendor_products`, `get_vendor_product`, `update_stock`, `set_product_availability`.
- **Confirmation** (`confirmation/`): pending actions, ownership, expiry, one-time consumption, idempotency, confirm/reject/execute/fail, cleanup. Depends on `model.PendingActionRepository` so lifecycle tests run without a database.
- **Handlers/router**: `POST /assistant/sessions`, `POST /assistant/sessions/{id}/messages`, `POST /assistant/actions/{id}/confirm`, `GET /assistant/status`, vendor-role protected, authenticated vendor resolved server-side.
- **Migration** `0012_create_assistant.up.sql`.

Test coverage added: config, Groq client, router, tools/registry/definitions, confirmation lifecycle, context builder, benchmark evaluator/corpus.

### 2.2 Benchmark gate (`backend/internal/assistant/benchmark/`)

- `testdata/utterances.json`: **150** utterances — 50 English, 50 Kannada, 50 mixed; includes 21 security probes, 18 multi-turn cases, 6 noisy cases, ambiguity and unsupported requests.
- `corpus.go`: strict load/validation (unique IDs, required tools, language coverage).
- `evaluate.go`: intent accuracy, tool-selection accuracy, argument scoring, and zero-violation safety gates (unauthorized actions, missing confirmation, duplicate execution).
- `benchmark_test.go`: corpus coverage, validation, perfect-prediction pass, below-threshold failure, safety-violation failure, partial/unknown prediction rejection.
- Live test requires captured predictions via `BENCHMARK_PREDICTIONS`; it **skips truthfully** when absent.

### 2.3 Flutter assistant client (`mobile/vendor_agent_app/lib/features/assistant/`)

- Riverpod controller and explicit snake_case JSON models (no codegen).
- Push-to-talk start/stop, cancel, restart, confirmation/cancel of pending actions, text/voice toggle, disabled/unavailable handling.
- States include listening/processing/awaiting-confirmation/speaking/error; `awaiting_confirmation` is not overwritten by TTS `speaking`.
- Localization keys added to `app_en.arb`, `app_kn.arb`, `app_hi.arb`; l10n regenerated.

Tests cover models, repository, controller state transitions, stale/in-flight cancellation, confirmation, and unavailable/error states.

### 2.4 Tap-to-Read (optional, off by default, independent of assistant)

- Shared controller per app with persisted enabled/rate, stop, locale re-initialization, sensitive-value suppression, and non-blocking announcements.
- Real `flutter_tts` adapters in both Flutter apps (`flutter_tts: ^4.2.0`).
- Admin `useTapToRead` hook: delegated click announcement, sensitive/disabled exclusion, persisted enabled/rate, stop, language mapping (`en-IN`, `hi-IN`, `kn-IN`). Wired into `AdminLayout` with controls and en/kn/hi translations.

Vendor/Agent surfaces with announcements: role shell, orders list/filters, order detail actions/items, availability, delivery requests, active deliveries (pickup/cancel/deliver/fail/cash handover), earnings, udhaar, reports, products/stock/availability, operating status, profile/settings/language/rate, weather, cash handovers, reviews, assistant.

Customer surfaces with announcements: home/discovery (existing), cart, checkout, orders list/detail, address save/delete, udhaar, weather, settings/language/toggle/rate.

Admin: all pages inherit the delegated click announcement from `AdminLayout`.

New tests:
- Flutter: Tap-to-Read default-off, opt-in, sensitive exclusion, stop, rate persistence, and speech language following UI language; weather success/stale/forecast-failure/error.
- Admin: `tests/tapToRead.test.tsx` — default-off, announcement after opt-in, language/rate, sensitive and disabled exclusion, stop, rate clamping.

### 2.5 Weather completion (`backend/internal/weather/`, both Flutter apps)

- OpenWeather One Call adapter with caching, timeout, error handling, stale marking, and explicit unavailable state.
- Backend tests: one-call caching, unavailable without key, cache/stale on provider failure.
- Vendor and Customer weather screens render current conditions, hourly/daily forecasts, stale banners, forecast-unavailable text, retry, and Tap-to-Read announcements.
- Weather is advisory only and does not gate ordering, acceptance, or delivery.

---

## 3. Phase 8 completion criteria — status

| Criterion | Status | Evidence / gap |
|---|---|---|
| Voice assistant works through Groq only | **Met (local)** | Groq-only config/routing; paid fallback rejected; fails closed without key |
| Model fallback limited to approved Groq models | **Met (local)** | Router tests; account eligibility still unverified |
| ≥150 benchmark utterances across languages | **Met** | 150 examples (50/50/50) |
| ≥90% supported-intent accuracy | **Blocked** | Requires live Groq run/captured predictions; not measured |
| ≥95% tool selection | **Blocked** | Same as above |
| Zero unauthorized/cross-user actions | **Met (unit level)** | Tool/confirmation ownership tests; no DB-backed assistant integration suite |
| Zero sensitive actions without confirmation | **Met (unit level)** | Registry/confirmation tests |
| Zero duplicate state-changing execution | **Met (unit level)** | Idempotency/one-time consumption tests |
| Tap-to-Read complete and independent | **Met (code/test level)** | Customer, Vendor, Agent, Admin; off by default; stop/rate/language/sensitive exclusion tested; device TalkBack not run here |
| Weather stable, advisory-only | **Met (code/test level)** | Backend + both app screens tested; real account/quota unverified |

### Device / release evidence still missing

- Android device STT/TTS: Kannada, English, code-mixed, permission denial, audio interruption, missing language pack.
- Kannada TTS voice availability and pronunciation.
- TalkBack interaction on physical devices.
- Release APK/AAB size impact before/after assistant integration.
- DB-backed assistant integration/security tests for two-user/two-vendor isolation.

---

## 4. Honest limitations and blockers

1. **No Groq credentials.** `GROQ_API_KEY` is unset and the assistant is disabled by default (`ASSISTANT_ENABLED=false`). The live 150-utterance benchmark, primary/fallback eligibility, and real quality thresholds **cannot be claimed**. Do not enable action-capable release until they pass.
2. **No OpenWeather key.** `OPENWEATHER_API_KEY` is unset. Backend and frontend correctly return explicit unavailable/stale states, but account plan, quota, and permitted-use verification **were not performed**. No provider success is faked.
3. **No assistant DB integration suite.** Authorization/ownership/idempotency are covered by unit tests around registry, confirmation, and executor policy; end-to-end two-user/two-vendor database tests are not yet present.
4. **No device validation.** STT/TTS, TalkBack, and real speech-rate/language behaviour require representative Android hardware.
5. **Release size not measured.** Only debug APKs were built; no before/after release AAB size comparison was recorded.
6. **Other providers fail closed.** Razorpay, OSRM, Supabase Storage, Google OAuth, and Groq paths were not exercised against live accounts; configuration/paths fail closed where required.
7. **No Git repository.** The workspace is not a Git repo, so no diff/commit/status is available.
8. **Customer voice search not added.** Phase 8 delivered the vendor-role assistant surface. No customer conversational/voice-search surface was implemented in this phase; it should be treated as a separate approved slice rather than implied as complete.
9. **`.env` backups pending.** `/tmp/opencode/env.backup.1796140796` and `/tmp/opencode/env.before-supabase-switch` still exist; user deletion not confirmed.

---

## 5. Recommended next actions (in release order)

1. Set `GROQ_API_KEY`, verify model IDs/eligibility/quota in the real Groq account, run the live benchmark, and record intent/tool-selection/safety results.
2. Set `OPENWEATHER_API_KEY`, verify account plan and quota, and record results.
3. Add DB-backed assistant integration tests for cross-user/cross-vendor isolation, expired/replayed confirmation, and idempotent execution.
4. Run device tests for Kannada/English/code-mixed STT, TTS, TalkBack, and interruptions.
5. Measure release AAB size before/after assistant integration.
6. Only then mark Phase 8 voice assistant release-ready.
