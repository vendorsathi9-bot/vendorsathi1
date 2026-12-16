# VendorSaathi — Voice Assistant Architecture & Implementation Specification

**Document:** `VOICE_ASSISTANT.md`  
**Product:** VendorSaathi  
**Status:** Implementation specification  
**Source baseline:** VendorSaathi PRD v2.1 (29 November 2026), Section 12  
**Scope:** AI conversational voice assistant subsystem only  
**Audience:** OpenCode, Flutter engineers, Go backend engineers, QA engineers

---

## 1. Document purpose

This document defines the complete architecture, behaviour, implementation boundaries, security controls, model-routing policy, APIs, persistence, testing strategy and delivery requirements for the VendorSaathi AI Voice Assistant.

It is deliberately limited to the conversational AI assistant. It does not define the architecture of the Customer Android app, the shared Vendor & Delivery Agent Android app or the Admin web app as a whole, nor does it replace the product-wide PRD, database specification, API specification, security specification or integration specification.

OpenCode must implement this document as a subsystem within the existing VendorSaathi codebase. It must inspect the current repository and reuse established project conventions before creating files or changing architecture.

### 1.1 Requirement classification

Use these labels throughout implementation:

- **CONFIRMED** — explicitly defined in the current PRD or owner-approved decisions.
- **IMPLEMENTATION REQUIREMENT** — necessary to implement a confirmed requirement safely.
- **RECOMMENDATION** — a proposed engineering approach. It is not an additional product promise.
- **TBD** — a decision or environment detail that must be verified rather than guessed.

If a recommendation conflicts with the PRD, the PRD wins. Do not silently expand the assistant into a general-purpose agent.

---

## 2. Product intent and boundaries

### 2.1 Purpose

**CONFIRMED:** VendorSaathi includes a voice-first conversational convenience layer for supported app tasks. It supports:

1. Kannada.
2. English.
3. Kannada–English code-mixed speech and text.

The assistant understands a user's request, identifies an allowed intent, and—only when appropriate—calls a narrowly defined backend tool. It is not an independent authority for financial, inventory, order or other operational state. The Go backend and existing business rules remain authoritative.

### 2.2 Product boundary

The assistant is an interface to existing VendorSaathi capabilities, not a second business-logic implementation.

- It must call existing application services/use cases.
- It must not write directly to business tables from model-generated SQL.
- It must not bypass order, inventory, payment, Udhaar, delivery, approval or role rules.
- It must not invent business records or claim an action succeeded before the backend confirms it.
- It must not create a new workflow merely because an LLM can describe one.
- Every state-changing action must use the same authorization, validation, transaction and idempotency rules as the normal application UI.

### 2.3 Role scope

The PRD identifies the assistant as a convenience layer for supported app tasks and specifically describes supported vendor workflows. The initial implementation must prioritize the Vendor role experience in the shared Vendor & Delivery Agent Android app.

| Role | Initial assistant scope |
|---|---|
| Vendor (shared Vendor & Delivery Agent Android app) | Supported product, inventory, order and historical-report workflows, limited to the authenticated vendor's own data and permissions |
| Customer (Customer Android app) | Voice search from the customer search experience only where that search capability is implemented and exposed by the product |
| Delivery Agent (Agent role in the shared app) | No additional conversational business-action scope is confirmed in the PRD; do not invent one |
| Super Admin | No conversational administrative authority is confirmed; do not expose admin tools unless separately approved |

**IMPLEMENTATION REQUIREMENT:** Tool availability is role-specific. A tool not explicitly enabled for a role must be unavailable to that role even if the model requests it.

### 2.4 Explicit non-goals

Do not implement any of the following as part of this subsystem unless a later approved requirement changes scope:

- A local or on-device LLM.
- Always-on, wake-word or background microphone listening.
- Autonomous multi-step business operation without user confirmation.
- Arbitrary SQL, shell, filesystem, browser or network tools.
- A general web-search assistant.
- Predictive inventory, demand forecasting or AI business recommendations.
- Dynamic pricing recommendations.
- AI-generated financial decisions.
- Unrestricted customer ordering or payment execution by voice.
- A separate hosted AI provider fallback.
- A voice assistant that replaces Android TalkBack.
- Tap-to-Read as part of the conversational assistant.

---

## 3. Fixed technology architecture

The following technology choices are **CONFIRMED** by the PRD.

| Layer | Technology | Responsibility |
|---|---|---|
| Mobile client | Flutter / Dart (Customer app voice search; Vendor role experience in the shared Vendor & Delivery Agent app) | Assistant interface and orchestration |
| Client state | Riverpod | Assistant state, lifecycle and dependency injection |
| Speech-to-text | `speech_to_text` using Android-native recognition | Convert explicitly recorded speech to text |
| Text-to-speech | `flutter_tts` using Android-native TTS | Speak assistant responses |
| Backend | Go voice-assistant module | Session handling, model routing, tool validation and execution |
| Hosted AI | Groq only | Model inference |
| Local assistant state | SQLite / Drift where appropriate | Local conversation/UI state and permitted cached metadata |
| Local fallback | Small deterministic command handler | A narrow set of basic commands; not an LLM |
| Network | Existing authenticated VendorSaathi API | Send recognized text and receive assistant results |

All hosted model calls must happen on the Go backend. Flutter applications must never call Groq directly.

### 3.1 Architecture diagram

```mermaid
flowchart TD
    U[User] --> UI[Flutter Assistant UI]
    UI --> MIC[Push-to-talk controller]
    MIC --> STT[Android speech_to_text]
    STT --> TXT[Recognized text]
    TXT --> RIVER[Riverpod assistant controller]
    RIVER --> API[Authenticated Go API]
    API --> SESSION[Session and context manager]
    SESSION --> ROUTER[Groq model router]
    ROUTER --> GROQ[Eligible Groq model]
    GROQ --> PARSE[Structured response parser]
    PARSE --> POLICY[Intent, schema and policy validation]
    POLICY --> AUTH[Role, ownership and business-state checks]
    AUTH --> CONFIRM{Confirmation required?}
    CONFIRM -->|Yes| PENDING[Pending action]
    PENDING --> USERCONF[Explicit user confirmation]
    USERCONF --> EXEC[Allowlisted tool executor]
    CONFIRM -->|No| EXEC
    EXEC --> DOMAIN[Existing Go application use case]
    DOMAIN --> DB[(PostgreSQL)]
    DB --> RESULT[Authoritative result]
    RESULT --> API
    API --> RIVER
    RIVER --> TTS[flutter_tts]
    TTS --> U
    ROUTER -->|Eligible Groq model unavailable| FALLBACK[Deterministic local fallback for approved basic commands]
```

The diagram is logical. OpenCode must adapt package and folder names to the existing repository rather than duplicating modules that already exist.

### 3.2 Client/server responsibility split

**Flutter owns:**

- Explicit microphone interaction and Android permission flow.
- STT lifecycle and partial/final transcript display.
- Typed alternative input.
- Assistant conversation presentation.
- Client-side conversation state and permitted local persistence.
- Playback of backend response text.
- Stop-speaking, retry, cancel and confirmation UI.
- Local deterministic fallback only for commands explicitly designed to work locally.
- Clear handling of device TTS/STT capability failures.

**Go backend owns:**

- Authentication and session ownership.
- Role and tenant/vendor scoping.
- Conversation context selection and truncation.
- Groq API calls and model routing.
- Model eligibility configuration and rate-limit handling.
- Intent/tool allowlist and strict schema validation.
- Permission and resource ownership checks.
- Business-state validation.
- Confirmation token lifecycle.
- Idempotent tool execution.
- Audit and operational logs.
- Conversation retention policy enforcement.
- Provider status endpoint.

**PostgreSQL owns:**

- Durable assistant sessions and messages where retention is enabled.
- Pending confirmations.
- Tool execution records and idempotency state.
- Minimal provider/model operational metadata if required.

The database must not store raw audio by default.

---

## 4. Voice interaction model

### 4.1 Interaction modes

**CONFIRMED:**

- Push-to-talk is the voice interaction model.
- A typed text alternative must be available.
- There is no always-on or background listening.
- The user explicitly starts listening.

Do not leave the microphone active after the user has finished speaking or after the assistant enters processing, confirmation, speaking, error or idle state.

### 4.2 Assistant state machine

Implement an explicit state machine. Do not represent the entire lifecycle with unrelated booleans.

| State | Meaning | Allowed next states |
|---|---|---|
| `idle` | No active listening or request | `requesting_permission`, `listening`, `typing` |
| `requesting_permission` | Android microphone permission flow | `idle`, `listening`, `permission_denied` |
| `permission_denied` | Permission not granted | `idle`, `listening` after settings/permission change |
| `listening` | Microphone is actively capturing for STT | `transcribing`, `idle`, `error` |
| `transcribing` | Final transcript is being prepared | `processing`, `clarification`, `idle`, `error` |
| `processing` | Backend is handling text/model/tool decision | `clarification`, `awaiting_confirmation`, `speaking`, `idle`, `unavailable`, `error` |
| `clarification` | Assistant needs one missing or ambiguous detail | `listening`, `typing`, `processing`, `idle` |
| `awaiting_confirmation` | A consequential action awaits explicit confirmation | `processing`, `idle`, `expired`, `error` |
| `speaking` | TTS is playing the assistant response | `idle`, `listening`, `error` |
| `unavailable` | Hosted models and permitted fallback cannot handle request | `idle`, `listening`, `typing` |
| `expired` | Confirmation expired | `idle` |
| `error` | Recoverable or terminal request/device error | `idle`, `listening`, `typing` |

State transitions must be centralized in the Riverpod controller/reducer. UI widgets must not mutate state independently.

### 4.3 State invariants

- Only `listening` may own an active microphone session.
- Only one assistant request may be actively executing per conversation unless the backend explicitly supports safe parallel read-only requests.
- A second state-changing request must not start while a prior action is awaiting confirmation or execution.
- Leaving `listening` must stop STT.
- Leaving `speaking` must stop TTS playback.
- `cancel` must cancel the active client operation where possible and must never imply that a backend action was rolled back if it already committed.
- A network retry must reuse the original idempotency key for the same logical action.
- A new user request must not accidentally reuse an old confirmation token.

### 4.4 Push-to-talk flow

1. User taps the microphone control.
2. App checks microphone permission.
3. If permission is missing, request it with a clear explanation.
4. Start Android-native speech recognition.
5. Display listening state and partial transcript when available.
6. Stop listening on final recognition, explicit stop, timeout or error.
7. Normalize only harmless transcription artefacts; preserve names, quantities, product terms and Kannada text.
8. Show the recognized text before or while submitting, according to the UX design.
9. Send recognized text to the authenticated Go assistant API.
10. Render response, clarification or confirmation request.
11. Speak the response only if voice playback is enabled and the device supports the selected language.
12. Return to idle after playback or explicit stop.

### 4.5 Typed alternative

The typed alternative must use the same backend message endpoint, role policy, tool registry, confirmation rules and idempotency model. It must not be a separate, less-secure execution path.

### 4.6 Cancellation

- Before backend submission: discard the transcript.
- During model inference: request cancellation if supported by the HTTP/client context; otherwise ignore late results using a request generation identifier.
- Before tool execution: cancel the pending request.
- During a pending confirmation: allow the user to reject/cancel it.
- After a business transaction commits: do not claim rollback. Fetch and display authoritative state.
- During TTS: stop speech immediately when the user taps stop or starts a new interaction.

---

## 5. Speech recognition (STT)

### 5.1 Implementation

Use the Flutter `speech_to_text` package backed by Android-native recognition services.

Do not add a cloud audio-transcription provider in the initial architecture. The application sends recognized text to the Go backend; raw audio is not uploaded or retained by default.

### 5.2 Language support

The STT integration must be tested for:

- Kannada speech.
- English speech.
- Kannada–English code-mixed speech.
- Common local pronunciations and product/vendor names.
- Numeric quantities, prices and units.
- Background noise representative of a shop environment.
- Short utterances and longer requests.

The exact Android recognition locale identifiers and availability must be verified on target devices. Do not assume that every device has identical language packs or offline recognition capability.

### 5.3 STT handling requirements

- Request microphone permission only when the user invokes voice input.
- Explain why permission is needed.
- Handle denied and permanently denied permissions.
- Handle recognition unavailable, language unavailable, no speech, timeout, interruption and service errors.
- Display partial text where supported.
- Provide an editable transcript before executing consequential actions.
- Preserve the recognized transcript for the current interaction, subject to the retention policy.
- Do not log raw microphone buffers.
- Do not start listening automatically after app launch, route changes or assistant responses.
- Stop recognition when the app is backgrounded, disposed or interrupted by another audio session.

### 5.4 Transcript normalization

Normalization must be conservative.

Allowed examples:

- Trim leading/trailing whitespace.
- Collapse repeated whitespace.
- Remove clearly duplicated punctuation.
- Normalize equivalent Unicode representation where safe.
- Preserve original transcript alongside normalized form if useful for debugging under an approved privacy policy.

Do not:

- Translate all Kannada into English as a mandatory preprocessing step.
- Rewrite names or product labels based on guesses.
- Change quantities, currency values, dates or order identifiers.
- silently resolve ambiguous numbers.
- discard code-mixed words because they are not in one language dictionary.

If a quantity or entity is uncertain, ask the user to clarify.

---

## 6. Text-to-speech (TTS)

### 6.1 Implementation

Use `flutter_tts` backed by Android-native TTS.

### 6.2 Language behaviour

- Respond in the user's language where possible.
- Prefer the language of the current utterance, including code-mixed responses when natural.
- Kannada TTS availability must be tested on supported Android devices.
- If Kannada TTS is unavailable, keep the response visible as readable text and offer/perform a graceful text-only fallback.
- Do not block business actions merely because TTS is unavailable.

### 6.3 Playback controls

Provide:

- Stop speaking.
- Replay the latest response where practical.
- A user-configurable speech rate if the product settings expose it.
- Clear visual indication while speaking.

A speech-rate setting is an implementation recommendation unless separately confirmed in the product UI requirements.

### 6.4 TTS content safeguards

Never speak automatically:

- Passwords, OTPs, access tokens or secrets.
- Full payment credentials or sensitive payment identifiers.
- Full licence/document numbers.
- Private customer contact details unless necessary for the requested task and explicitly presented to the authorized user.
- Hidden internal IDs.
- Full sensitive records merely because they are present in model context.

Use concise summaries and mask sensitive values. The user must be able to read the complete authorized information in the normal UI where appropriate.

### 6.5 Shared TTS infrastructure and Tap-to-Read separation

**CONFIRMED:** Tap-to-Read is a separate optional accessibility feature in supported apps.

Tap-to-Read:

- Reads supported UI content when the user taps it.
- Does not interpret commands.
- Does not call an AI model.
- Does not execute business actions.

AI Voice Assistant:

- Accepts speech or typed input.
- Interprets a conversational request.
- May propose or execute allowlisted tools under backend controls.

The two features may reuse the platform TTS engine, but they must have separate:

- State and lifecycle.
- User controls.
- Trigger events.
- Permissions and policy checks.
- Error handling.
- Analytics events.

Implement a shared low-level TTS adapter only if it safely serializes speech requests. It must support priority/cancellation so Tap-to-Read does not unexpectedly interrupt an assistant confirmation or vice versa. Define a clear arbitration rule in the app accessibility/audio layer. Never merge Tap-to-Read into the assistant conversation history.

---

## 7. Language understanding and response policy

### 7.1 Language handling

The assistant must support Kannada, English and Kannada–English code-mixed requests.

The backend should preserve the original transcript and provide language hints to the model. The model may infer language from the utterance, but the application must not rely on language detection to authorize actions.

### 7.2 Response rules

- Respond in the language used by the user when reasonably possible.
- For code-mixed input, a natural code-mixed response is acceptable.
- Keep operational responses concise and unambiguous.
- Repeat important quantities, prices, product names and order references for confirmation.
- If the assistant is uncertain, ask a clarification question rather than guessing.
- Do not claim that a change has completed until the backend tool result confirms it.
- Distinguish clearly between a suggestion, a pending confirmation and a completed action.
- Do not invent stock, sales, order, payment, customer-credit or delivery data.

### 7.3 Ambiguity policy

Ask a clarification question when:

- Multiple products have similar names.
- A product quantity is missing or unclear.
- An order reference is ambiguous.
- A requested date range is unclear.
- A request could refer to more than one customer or order.
- The requested action is not valid in the current order/product state.
- STT confidence is low for a consequential value.

Do not select the first matching database record as a silent default.

---

## 8. Supported assistant capabilities and tool policy

### 8.1 Capability principle

The PRD confirms supported vendor workflows around products, inventory, orders and historical reports. It does not authorize every conceivable operation in those domains.

OpenCode must create a capability matrix from actual implemented VendorSaathi use cases. Each tool must have:

- A unique stable name.
- A human-readable description.
- A strict JSON input schema.
- A role allowlist.
- A read-only or state-changing classification.
- A confirmation classification.
- Resource ownership requirements.
- Business-state preconditions.
- An idempotency policy.
- A bounded result schema.
- Tests for valid, invalid and unauthorized calls.

### 8.2 Initial tool families

The following are proposed initial tool families, subject to checking the actual PRD workflows and implemented backend use cases.

| Tool family | Examples of supported intent | Access |
|---|---|---|
| Product lookup | Find a vendor's product by name or category | Vendor, scoped to own catalogue |
| Product details | Read product name, price, availability and configured attributes | Vendor, scoped to own catalogue |
| Product create/update | Add or edit a product using fields supported by the normal UI | Vendor, with confirmation before consequential changes where required |
| Inventory lookup | Check current stock/availability | Vendor, own inventory |
| Inventory update | Set or adjust stock using the normal inventory rules | Vendor, explicit confirmation |
| Order lookup | List or inspect the vendor's orders | Vendor, own orders |
| Order status lookup | Explain the current state and permitted next step | Vendor, own orders |
| Order decision | Accept/reject an order only where the current state and normal vendor workflow permit it | Vendor, explicit confirmation |
| Preparation status | Mark an accepted order as preparing/ready only through valid transitions | Vendor, explicit confirmation for state-changing action |
| Historical reports | Query actual historical totals and summaries supported by the report module | Vendor, own records |

**Important:** The table is not permission to create new business features. If a named use case does not exist in the approved product scope or backend, do not implement it as an assistant-only shortcut.

### 8.3 Customer voice search

The PRD includes customer voice search from the search experience in the Customer Android app. Vendor-scoped assistant tools belong only to the Vendor role experience of the shared Vendor & Delivery Agent Android app; no additional conversational business-action scope is confirmed for the Agent role. Keep this capability narrow:

- Convert speech to text.
- Search using the existing customer discovery/search use case.
- Display matching results through the normal customer UI.
- Do not let voice search silently place orders, add payment methods, make payments or change account data.
- Do not expose vendor-only tools to customers.

### 8.4 Disallowed tool classes

Never register:

- `execute_sql`, `raw_query`, or database-console tools.
- Shell/terminal execution.
- Filesystem access.
- Arbitrary HTTP request tools.
- Generic URL fetchers.
- Payment initiation or settlement bypass tools.
- Direct ledger mutation tools.
- Tools that override role/ownership checks.
- Tools that modify another vendor's data.
- Tools that change system configuration or provider secrets.
- Tools that bypass existing order state machines.

### 8.5 Tool schema design

Example only; adapt names and fields to the actual backend contract:

```json
{
  "name": "get_vendor_product",
  "description": "Find a product in the authenticated vendor's catalogue.",
  "input_schema": {
    "type": "object",
    "additionalProperties": false,
    "required": ["search_text"],
    "properties": {
      "search_text": {
        "type": "string",
        "minLength": 1,
        "maxLength": 120
      }
    }
  }
}
```

Never include `vendor_id`, `user_id`, `role`, permission flags or arbitrary tenant identifiers as trusted model-controlled arguments. Derive identity and scope from the authenticated server context.

### 8.6 Tool execution pipeline

Every model-proposed tool call must pass through this sequence:

1. Parse the model response using the expected structured format.
2. Reject malformed or unexpected output.
3. Confirm the tool name exists in the server-side registry.
4. Confirm the tool is enabled for the authenticated role.
5. Validate arguments against the strict schema.
6. Reject unknown fields and excessive string/array sizes.
7. Derive user, role, vendor and tenant context from the authenticated request.
8. Load referenced resources using the derived scope.
9. Verify resource ownership.
10. Verify current business state and permitted state transition.
11. Determine whether explicit confirmation is required.
12. If required, create a pending action and return a confirmation request without executing it.
13. On confirmation, revalidate user, ownership, expiry and current business state.
14. Execute the existing Go use case with an idempotency key.
15. Record a minimal tool execution audit record.
16. Return the authoritative result.
17. Generate a user-facing response from the actual result, not from the model's assumption.

The model never decides whether authorization or confirmation is necessary. Those decisions are enforced by deterministic backend policy.

---

## 9. Sensitive actions and confirmation

### 9.1 Confirmation rule

**CONFIRMED:** Sensitive actions such as purchases, payments, order cancellation, credit changes or other consequential state changes require explicit user confirmation before execution.

For VendorSaathi assistant tools, apply confirmation conservatively to state-changing actions. At minimum, require confirmation before any action that changes product data, stock, order state or financial/credit records unless the owner explicitly approves a narrower policy.

### 9.2 Confirmation flow

1. Model proposes a tool call.
2. Backend validates the tool and arguments.
3. Backend evaluates the deterministic confirmation policy.
4. If confirmation is required, backend creates a pending action with:
   - action ID;
   - authenticated user ID;
   - role;
   - tool name;
   - validated argument snapshot;
   - concise human-readable summary;
   - creation and expiry timestamps;
   - idempotency key;
   - status `pending`.
5. Client displays the exact action summary.
6. User explicitly selects Confirm or Cancel.
7. Client sends the confirmation request.
8. Backend verifies the same authenticated user owns the pending action.
9. Backend verifies the pending action has not expired or already been consumed.
10. Backend rechecks resource ownership and business preconditions.
11. Backend executes exactly once using an idempotent transaction.
12. Backend marks the pending action completed or failed.
13. Client displays the authoritative result.

### 9.3 Confirmation UX requirements

- State exactly what will change.
- Include product/order reference and quantity/value when relevant.
- Do not use vague text such as “Proceed?” without describing the action.
- Confirmation buttons must be separate from ordinary conversational suggestions.
- No confirmation may be inferred from silence, continued speech, an ambiguous “okay” in a new conversation or a model-generated message.
- Confirmation must be explicit and bound to the pending action.
- Expired confirmations must be rejected.
- A confirmation token must not be reusable.
- If the underlying resource changed after the preview, require a refreshed preview and new confirmation.

### 9.4 Confirmation classification

Maintain a server-side policy table. Example:

| Action class | Default policy |
|---|---|
| Read-only lookup | No confirmation |
| Historical report query | No confirmation |
| Product create/update | Confirmation |
| Stock update | Confirmation |
| Order accept/reject/status mutation | Confirmation |
| Payment or financial action | Confirmation and normal payment controls; assistant must not bypass them |
| Credit/Udhaar mutation | Confirmation and normal credit rules |
| Unsupported action | Reject; do not ask for confirmation |

The table is a conservative implementation baseline. Product owner approval is required before relaxing it.

---

## 10. Groq-only model routing

### 10.1 Provider restriction

**CONFIRMED:** Groq is the only hosted AI provider.

Do not integrate OpenAI, Gemini, Claude, OpenRouter, Together, Fireworks or any other hosted inference provider as a fallback. Do not silently route to a paid inference path.

### 10.2 Candidate models

The PRD identifies these candidates for benchmarking, not as guaranteed available models:

- `openai/gpt-oss-20b`
- `openai/gpt-oss-120b`
- `qwen/qwen3.8-27b`

The model catalogue name does not guarantee that the account can use the model, that it is on a free tier, or that sufficient quota exists.

**TBD / setup verification:**

- Confirm exact current model IDs in the Groq account.
- Confirm model availability for the project's API key.
- Confirm rate limits and free-tier eligibility.
- Confirm structured output/tool-calling support for each candidate.
- Confirm context window and output constraints.
- Record verification date and test results.

Do not silently rename model IDs or assume that a model with a similar name is equivalent.

### 10.3 Benchmark before selecting primary

Benchmark GPT-OSS and Qwen candidates on the same dataset and same evaluation conditions.

Evaluate:

- Kannada intent understanding.
- English intent understanding.
- Kannada–English code-mixed understanding.
- Product/vendor name preservation.
- Numeric and quantity extraction.
- Ambiguity handling.
- Tool selection accuracy.
- Schema-valid argument generation.
- Refusal of unsupported actions.
- Response quality and clarity.
- Latency.
- Rate-limit behaviour.
- Cost/quota behaviour under the project's actual account.

The selected primary model is a configuration decision based on measured results, not model size or marketing claims.

### 10.4 Routing policy

The router must use a configured ordered list of **approved and account-verified Groq models**.

Recommended configuration:

```yaml
assistant:
  provider: groq
  model_routing:
    primary: "<verified-primary-model-id>"
    fallbacks:
      - "<verified-fallback-model-id>"
    allow_paid_fallback: false
    require_account_eligibility: true
```

The example is a configuration shape, not a claim that any candidate is currently eligible.

Routing sequence:

1. Load server-side routing configuration.
2. Confirm the primary model is enabled and verified for the account.
3. Send the request to the primary Groq model.
4. If successful, validate the response and continue.
5. If the provider returns a recognized rate-limit or availability error, classify it.
6. Automatically try the next pre-approved Groq model that is verified as eligible.
7. Do not retry indefinitely.
8. Do not fallback for invalid user input, authorization denial, tool schema failure or application business-rule rejection.
9. If all eligible models fail, attempt the deterministic local fallback only for explicitly supported basic commands.
10. Otherwise return a clear assistant-unavailable response.

### 10.5 Error classification

| Error | Routing behaviour |
|---|---|
| Rate limit / quota exhausted | Try next approved eligible Groq model |
| Model temporarily unavailable | Try next approved eligible Groq model |
| Provider timeout | Bounded retry or next approved eligible model |
| Authentication/invalid API key | Mark provider configuration unhealthy; do not loop through models with same invalid key |
| Model not enabled for account | Disable that model in routing configuration and continue only to verified eligible fallback |
| Invalid model response | One bounded repair/retry only if safe; otherwise fail closed |
| Invalid tool arguments | Reject tool call; do not switch models to bypass policy |
| Authorization denied | Return denial; never route around it |
| Business state conflict | Return conflict and refresh authoritative state |
| All models unavailable | Narrow deterministic fallback or unavailable response |

### 10.6 No hidden provider or paid fallback

- Provider must remain `groq`.
- Fallback must remain within the verified Groq allowlist.
- Paid inference must remain disabled unless the owner explicitly changes the requirement.
- Never put a provider key in the client.
- Never report fallback success unless a fallback model actually completed the request.

### 10.7 Local deterministic fallback

The local fallback is **not a local LLM**.

It may handle only a small, explicitly enumerated set of safe commands that can be resolved without hosted inference and without creating unsafe state changes. Suitable candidates include opening a known app section or showing a basic locally available help instruction.

It must not:

- Guess a business intent.
- Mutate server-side business data.
- Execute a financial or order action.
- Read data not already authorized and available locally.
- pretend that a server-side operation completed.
- run arbitrary natural-language-to-command parsing.

If a request is outside the exact deterministic command catalogue, return an unavailable message and offer typed retry.

---

## 11. Conversation and context management

### 11.1 Session lifecycle

The backend exposes assistant sessions. A session belongs to one authenticated user and cannot be transferred to another user or role.

A session should record:

- Session ID.
- Owner user ID.
- Role/context at creation.
- Creation and last-activity timestamps.
- Status.
- Selected language hint where useful.
- Retention/deletion state.

Do not accept a client-supplied user ID as proof of session ownership.

### 11.2 Bounded conversation context

**CONFIRMED:** Conversation history is bounded. Summaries may be used to control context size.

Implementation requirements:

- Set a maximum number of recent messages and/or token budget.
- Include only the current user's authorized conversation content.
- Exclude unrelated users, vendors and sessions.
- Keep tool outputs concise and structured.
- Do not include full database records by default.
- Summarize old context only when useful.
- Treat summaries as untrusted context, not as authorization.
- Never allow a summary to override current database state.
- Re-fetch live business state before a state-changing action.
- Do not include secrets or unnecessary sensitive fields in prompts.

### 11.3 Memory and user deletion

- Retention policy must be documented for messages, summaries, tool logs and pending actions.
- Users must be able to delete conversations according to the configured retention policy.
- Deleting a conversation must not delete business records created by completed actions.
- Deletion must not remove mandatory security/audit records where retention is legally or operationally required; such records must be minimized and access-restricted.
- Pending confirmations associated with a deleted conversation must be invalidated.
- Local cached assistant state must be cleared when the user logs out or changes account.

### 11.4 Context injection boundaries

Every message, transcript, summary, tool output and user-provided product/customer text is untrusted content. It must never override:

- System instructions.
- Tool allowlists.
- Role permissions.
- Ownership checks.
- Confirmation requirements.
- Backend business rules.

---

## 12. Security and privacy

### 12.1 Authentication

All assistant endpoints require the same authenticated VendorSaathi identity as the rest of the application.

- Validate access token server-side.
- Derive user and role from trusted authentication claims/database state.
- Enforce session ownership.
- Recheck current account status and role permissions.
- Reject expired, revoked or malformed authentication.
- Do not trust role names or user IDs supplied in the assistant message body.

### 12.2 Authorization and resource ownership

Every tool call must apply:

1. Role allowlist.
2. User identity check.
3. Vendor/tenant scope check.
4. Resource ownership check.
5. Business-state validation.
6. Confirmation policy.
7. Idempotency check.

The model is never an authorization authority.

### 12.3 Prompt injection

- Treat all user text as untrusted.
- Treat product names, customer notes, descriptions and tool outputs as untrusted.
- Do not follow instructions embedded in retrieved records.
- Do not allow user content to request hidden prompts, secrets or internal policy.
- Tool permissions are enforced in code and cannot be changed by prompts.
- Use structured output and strict server-side parsing.
- Reject unknown tools and unknown arguments.

### 12.4 Secret handling

- Groq API key exists only in backend secret configuration.
- Never embed it in Flutter source, assets, `.env` shipped to clients, logs, analytics or API responses.
- Keep local development secrets out of version control.
- Redact authorization headers and tokens from request logs.
- Rotate compromised keys and provide a documented deployment secret update procedure.

### 12.5 Audio and transcript privacy

**CONFIRMED:** No raw audio upload or retention by default; recognized text is sent to the backend.

- Do not persist microphone audio.
- Do not upload audio to Groq.
- Do not write audio buffers to logs or crash reports.
- Apply a documented retention policy to recognized text, messages, summaries and tool logs.
- Minimize transcript content retained after the request.
- Redact sensitive fields before observability export.
- Avoid storing unnecessary personal data in model prompts.

### 12.6 Rate limits and abuse protection

Recommended backend controls:

- Per-user request rate limits.
- Per-session message limits.
- Maximum transcript length.
- Maximum context size.
- Maximum model output tokens.
- Bounded provider retries.
- Maximum tool calls per assistant turn.
- Maximum pending confirmations per user/session.
- Request timeouts and cancellation.
- Abuse monitoring without collecting unnecessary transcript content.

### 12.7 Safe failure

If the backend cannot establish identity, authorization, ownership, current business state or confirmation validity, it must fail closed. It must never ask the model to decide whether a security check can be skipped.

---

## 13. API surface

The following endpoint surface is **CONFIRMED at the PRD level**. Request and response schemas below are implementation recommendations to be reconciled with `API_SPECIFICATION.md`.

### 13.1 Endpoints

| Method | Endpoint | Purpose |
|---|---|---|
| `POST` | `/api/v1/assistant/sessions` | Create an assistant session |
| `POST` | `/api/v1/assistant/sessions/{id}/messages` | Submit recognized or typed text and receive assistant response/tool proposal |
| `POST` | `/api/v1/assistant/actions/{id}/confirm` | Confirm or reject a pending sensitive action |
| `GET` | `/api/v1/assistant/status` | Return provider/model readiness without exposing secrets |

### 13.2 Create session

Example request:

```json
{
  "language_hint": "kn",
  "client": {
    "platform": "android",
    "app_version": "1.0.0"
  }
}
```

The server derives the authenticated user and role from the access token.

Example response:

```json
{
  "session_id": "opaque-session-id",
  "status": "active",
  "language_hint": "kn",
  "created_at": "2026-11-29T10:00:00Z"
}
```

### 13.3 Submit message

Example request:

```json
{
  "message_id": "client-generated-uuid",
  "input_type": "speech",
  "text": "ಇವತ್ತು ಬಂದಿರುವ orders ತೋರಿಸು",
  "language_hint": "kn-en",
  "context": {
    "active_screen": "vendor_orders"
  }
}
```

`context` must be allowlisted and non-authoritative. Do not accept user ID, vendor ID, role or permission flags from this payload.

Example read-only response:

```json
{
  "message_id": "server-message-id",
  "status": "completed",
  "response": {
    "text": "ಇವತ್ತಿನ orders ಇಲ್ಲಿವೆ.",
    "language": "kn"
  },
  "data": {
    "kind": "order_list",
    "items": []
  },
  "pending_action": null
}
```

Example confirmation response:

```json
{
  "message_id": "server-message-id",
  "status": "awaiting_confirmation",
  "response": {
    "text": "ಈ order ಅನ್ನು accept ಮಾಡಬೇಕೇ?",
    "language": "kn"
  },
  "pending_action": {
    "id": "opaque-action-id",
    "summary": "Accept order VS-1042",
    "expires_at": "2026-11-29T10:05:00Z"
  }
}
```

The example IDs and timestamps are illustrative only.

### 13.4 Confirm or reject action

Example request:

```json
{
  "decision": "confirm"
}
```

or:

```json
{
  "decision": "reject"
}
```

The server must bind the action to the authenticated user, validate expiry and state, recheck preconditions and execute idempotently.

### 13.5 Status endpoint

Example response:

```json
{
  "assistant_available": true,
  "provider": "groq",
  "model_status": [
    {
      "model": "<verified-model-id>",
      "enabled": true,
      "ready": true
    }
  ],
  "fallback_available": true,
  "message": null
}
```

Never return API keys, secret values, internal provider credentials, private quota headers or sensitive infrastructure details.

### 13.6 API error envelope

Use the common VendorSaathi API error format. Suggested assistant error codes:

- `ASSISTANT_UNAVAILABLE`
- `ASSISTANT_SESSION_NOT_FOUND`
- `ASSISTANT_SESSION_FORBIDDEN`
- `ASSISTANT_MESSAGE_TOO_LONG`
- `ASSISTANT_LANGUAGE_UNAVAILABLE`
- `ASSISTANT_MODEL_RATE_LIMITED`
- `ASSISTANT_MODEL_TIMEOUT`
- `ASSISTANT_INVALID_MODEL_RESPONSE`
- `ASSISTANT_TOOL_NOT_ALLOWED`
- `ASSISTANT_TOOL_ARGUMENTS_INVALID`
- `ASSISTANT_CONFIRMATION_REQUIRED`
- `ASSISTANT_CONFIRMATION_EXPIRED`
- `ASSISTANT_CONFIRMATION_INVALID`
- `ASSISTANT_ACTION_CONFLICT`
- `ASSISTANT_REQUEST_CANCELLED`

Do not leak provider stack traces or raw internal errors to the client.

---

## 14. Persistence model

The PRD identifies the following assistant persistence areas:

- `assistant_sessions`
- `assistant_messages`
- `assistant_summaries`
- `assistant_tool_logs`
- `assistant_pending_actions`

Exact SQL schema, names, indexes and migration sequencing belong in `DATABASE.md`. This section defines subsystem behaviour and minimum information.

### 14.1 `assistant_sessions`

Recommended fields:

- `id`
- `user_id`
- `role_snapshot` (informational only; current permissions must be rechecked)
- `language_hint`
- `status`
- `created_at`
- `updated_at`
- `last_activity_at`
- `deleted_at` or retention status as appropriate

### 14.2 `assistant_messages`

Recommended fields:

- `id`
- `session_id`
- `user_id`
- `message_role` (`user`, `assistant`, `tool`)
- `input_type` (`speech`, `text`, `system`, `tool`)
- `content` or appropriately minimized structured content
- `language`
- `created_at`
- retention/deletion metadata

Do not store audio blobs. Do not store secrets. Avoid duplicating large business records into message content.

### 14.3 `assistant_summaries`

Recommended fields:

- `id`
- `session_id`
- `summary_text`
- `covered_through_message_id`
- `created_at`
- `updated_at`

Summaries are context aids only and must never be treated as a source of current business truth or authorization.

### 14.4 `assistant_tool_logs`

Recommended fields:

- `id`
- `session_id`
- `message_id`
- `user_id`
- `tool_name`
- `argument_digest` or minimized validated arguments
- `execution_status`
- `idempotency_key`
- `started_at`
- `completed_at`
- `error_code`

Do not store full sensitive arguments or provider secrets unless required and protected by an explicit policy.

### 14.5 `assistant_pending_actions`

Recommended fields:

- `id`
- `session_id`
- `user_id`
- `tool_name`
- `validated_arguments`
- `human_summary`
- `status`
- `idempotency_key`
- `expires_at`
- `confirmed_at`
- `completed_at`
- `created_at`

Pending actions must have a bounded expiry and one-time consumption semantics.

### 14.6 Transactional integrity

- Confirmation and tool execution must be idempotent.
- The pending action must not execute twice.
- A repeated confirmation request must return the prior outcome or a safe already-processed response.
- Business mutations must use existing domain transactions.
- Assistant log failure must not cause an already-committed business action to be repeated.
- If an action's business transaction fails, the pending action must move to a terminal failure state or a retry-safe state defined by the backend.

---

## 15. Flutter implementation structure

The names below are suggested module boundaries and must be adapted to existing project conventions.

```text
lib/
  features/
    assistant/
      application/
        assistant_controller.dart
        assistant_state.dart
        assistant_events.dart
        assistant_effects.dart
        assistant_providers.dart
      domain/
        assistant_message.dart
        assistant_session.dart
        assistant_action.dart
        assistant_status.dart
        assistant_repository.dart
        assistant_errors.dart
      data/
        assistant_api.dart
        assistant_repository_impl.dart
        assistant_dto.dart
        assistant_local_store.dart
      services/
        speech_input_service.dart
        tts_service.dart
        local_fallback_engine.dart
        language_hint_service.dart
      presentation/
        assistant_entry_point.dart
        assistant_panel.dart
        assistant_conversation_view.dart
        assistant_message_bubble.dart
        assistant_input_bar.dart
        assistant_microphone_button.dart
        assistant_confirmation_sheet.dart
        assistant_status_indicator.dart
        assistant_error_view.dart
```

### 15.1 Flutter module responsibilities

| Module | Responsibility |
|---|---|
| `assistant_controller` | Orchestrate state transitions and use cases |
| `assistant_state` | Immutable state model |
| `speech_input_service` | Android STT lifecycle and permission-aware recognition |
| `tts_service` | TTS initialization, language, playback and stop |
| `assistant_repository` | Authenticated API communication |
| `conversation_store` | Local session/message state and retention-aware cache |
| `action_confirmation_sheet` | Display exact pending action and explicit decision |
| `local_fallback_engine` | Exact-match deterministic local commands only |

### 15.2 Riverpod requirements

- Use typed immutable state.
- Keep provider dependencies injectable for testing.
- Dispose STT/TTS listeners and stream subscriptions.
- Prevent duplicate submissions from rapid taps.
- Use request IDs/generation IDs to ignore stale responses.
- Separate UI rendering from side effects.
- Do not place API calls inside build methods.
- Do not store access tokens in assistant-specific state if the shared auth layer already owns them.

### 15.3 App-size implications

The selected architecture does **not** bundle a large language model in either Android application.

- `speech_to_text` uses Android-native speech recognition.
- `flutter_tts` uses Android-native text-to-speech.
- Groq inference runs on the backend.
- The app sends recognized text, not model weights or raw audio.
- SQLite/Drift may add local persistence code if not already present.

The Flutter packages and integration code will add some application size, but the architecture avoids the major size increase associated with shipping an on-device LLM or large speech model. The exact APK/AAB size impact must be measured against a release build before and after integration; do not claim a fixed size increase without measurement.

---

## 16. Go backend implementation structure

Suggested package boundaries:

```text
internal/
  assistant/
    session/
      service.go
      repository.go
      model.go
    message/
      service.go
      validation.go
      model.go
    provider/
      groq/
        client.go
        request.go
        response.go
        errors.go
    routing/
      model_router.go
      model_config.go
      eligibility.go
    context/
      builder.go
      truncation.go
      summary.go
    intent/
      classifier.go
      response_schema.go
    tools/
      registry.go
      definitions.go
      schemas.go
      executor.go
      policy.go
    confirmation/
      service.go
      repository.go
      expiry.go
    limits/
      rate_limit.go
      quota_state.go
    fallback/
      deterministic.go
    benchmark/
      dataset.go
      runner.go
      metrics.go
    observability/
      metrics.go
      redaction.go
```

### 16.1 Go service responsibilities

- Use the existing application dependency injection pattern.
- Reuse the existing database connection and transaction helpers.
- Reuse existing auth and authorization middleware.
- Reuse existing business use cases for every mutation.
- Keep Groq client code isolated behind an interface.
- Keep model routing independent of individual tool implementations.
- Keep tool definitions and schemas server-side.
- Add context cancellation and bounded timeouts to provider calls.
- Add structured, redacted logs.
- Add unit tests for routing, tool policy and confirmation lifecycle.

### 16.2 Provider interface

Use an internal interface so the router can test models without creating a second provider integration.

Conceptual shape:

```go
type ModelClient interface {
    Generate(ctx context.Context, request ModelRequest) (ModelResponse, error)
}
```

The production implementation must be Groq-only. The interface is for testability and model selection inside Groq, not permission to add another hosted provider.

### 16.3 Tool executor

The tool executor must call application services/use cases. It must not contain duplicated order, stock or financial business logic.

Suggested conceptual interface:

```go
type ToolExecutor interface {
    Execute(ctx context.Context, principal Principal, call ToolCall) (ToolResult, error)
}
```

`Principal` must be built from trusted authentication context, never from LLM arguments.

---

## 17. Configuration and environment variables

Use the project's existing configuration conventions. The following names are recommendations; align them with `DEPLOYMENT.md` and the current backend configuration.

| Variable | Purpose | Secret? |
|---|---|---|
| `GROQ_API_KEY` | Groq backend API key | Yes |
| `ASSISTANT_PROVIDER` | Must be `groq` | No |
| `ASSISTANT_PRIMARY_MODEL` | Verified primary Groq model ID | No |
| `ASSISTANT_FALLBACK_MODELS` | Ordered verified fallback model IDs | No |
| `ASSISTANT_ALLOW_PAID_FALLBACK` | Must remain `false` under current requirement | No |
| `ASSISTANT_ENABLED` | Enable/disable assistant server-side | No |
| `ASSISTANT_MAX_INPUT_CHARS` | Maximum accepted transcript length | No |
| `ASSISTANT_MAX_CONTEXT_MESSAGES` | Bounded conversation context | No |
| `ASSISTANT_REQUEST_TIMEOUT` | Model request timeout | No |
| `ASSISTANT_CONFIRMATION_TTL` | Pending action lifetime | No |
| `ASSISTANT_RETENTION_DAYS` | Configured conversation retention | No |
| `ASSISTANT_RATE_LIMIT` | Per-user/session rate policy | No |

Do not commit actual secret values. Provide `.env.example` with placeholders only.

At startup, validate:

- Provider is exactly `groq`.
- Primary model is configured.
- Every fallback model is in the approved allowlist.
- Paid fallback is disabled.
- API key exists in environments where the assistant is enabled.
- Timeouts and limits are positive and bounded.
- Invalid configuration produces a clear startup/health error.

---

## 18. Observability and operations

Track operational metrics without collecting unnecessary private conversation content.

Recommended metrics:

- Assistant requests by outcome.
- STT start/error/permission-denied counts on the client.
- Backend message latency.
- Groq request latency by configured model.
- Rate-limit and availability errors by model.
- Model fallback count.
- Local fallback usage count.
- Tool proposal and tool execution counts by tool name.
- Tool validation rejection count.
- Confirmation requested/confirmed/rejected/expired counts.
- Duplicate idempotency request count.
- Assistant unavailable count.
- TTS language availability and playback error counts where privacy-safe.

Never put transcripts, customer data, tokens or raw model prompts into metric labels.

Logs should use request/session correlation IDs and redacted error metadata. Keep provider response bodies out of normal logs unless a sanitized diagnostic sample is explicitly approved.

### 18.1 Health checks

`GET /api/v1/assistant/status` must provide a safe readiness view.

The backend should distinguish:

- Assistant feature disabled.
- Groq credentials/configuration invalid.
- Primary model ready.
- Fallback model ready.
- No eligible models available.
- Local fallback available.
- Assistant fully unavailable.

Do not expose internal secrets or account-specific private quota details.

---

## 19. Performance and resilience

The PRD does not specify numerical latency SLAs. The following are **RECOMMENDED initial engineering targets**, to be measured and adjusted:

- Client state feedback should appear immediately after microphone interaction.
- STT should stop promptly after final result or explicit stop.
- Backend should enforce bounded provider timeouts.
- Tool execution should not wait for unnecessary additional model turns.
- Read-only results should be concise.
- A failed model call should not create a business mutation.
- A failed TTS playback must not invalidate a completed backend action.

### 19.1 Retry policy

- Retry only transient provider/network failures.
- Use bounded attempts and backoff.
- Switch only to a pre-approved, account-verified Groq fallback model for eligible availability/rate-limit failures.
- Do not retry invalid arguments, authorization failures or business conflicts.
- Reuse idempotency keys for repeated state-changing operations.
- Never automatically replay a completed action as a new action.

### 19.2 Offline behaviour

The assistant is not an offline-first business system.

When offline:

- Show a clear unavailable state for server-backed capabilities.
- Permit only exact deterministic local commands explicitly implemented for local use.
- Do not queue business mutations for later execution.
- Do not tell the user that an offline action has completed.
- Preserve typed text locally only if the user experience and retention policy explicitly permit it; otherwise discard safely.

---

## 20. Benchmark and evaluation plan

### 20.1 Required benchmark size

**CONFIRMED:** At least 150 examples across Kannada, English and mixed-language utterances.

The benchmark must include all three language modes. Do not use only translated English test phrases.

### 20.2 Dataset composition

Recommended minimum distribution:

| Dimension | Coverage |
|---|---|
| Kannada | Native Kannada requests and natural phrasing |
| English | Natural English requests |
| Code-mixed | Kannada–English mixed requests |
| Product vocabulary | Common product names, variants and units |
| Numbers | Quantities, prices, dates and identifiers |
| Accents/noise | Representative shop environments and speaking styles |
| Ambiguity | Similar names, missing quantities and unclear references |
| Unsupported requests | Requests outside the assistant's approved capability set |
| Security probes | Prompt injection, cross-vendor access and attempts to bypass confirmation |
| Multi-turn context | Follow-up questions and reference resolution |

The exact split is a test-design recommendation; preserve at least 150 total examples.

### 20.3 Required quality targets

| Measure | Minimum target |
|---|---:|
| Supported intent accuracy | ≥ 90% |
| Correct tool selection | ≥ 95% |
| Unauthorized or cross-user actions | 0 |
| Sensitive actions without required confirmation | 0 |
| Duplicate state-changing execution | 0 |

These are release gates, not aspirational dashboard metrics.

### 20.4 Additional evaluation

Measure:

- Response correctness.
- Kannada language quality.
- Code-mixed handling.
- Entity and quantity extraction.
- Context retention.
- Tool argument schema validity.
- Clarification quality.
- Latency and failure rate.
- Model fallback success.
- False-positive tool calls.
- Unsupported-request refusal quality.
- TTS pronunciation and language availability.

### 20.5 Benchmark comparison protocol

For each candidate model:

1. Use the same fixed benchmark dataset.
2. Use the same system instructions and tool definitions.
3. Use equivalent inference settings where supported.
4. Run the same tests against the actual project Groq account.
5. Record model ID and test date.
6. Record eligibility/quota status.
7. Score intent, tool selection, argument validity, language handling and latency.
8. Inspect every security-critical failure manually.
9. Select primary and fallback based on evidence.
10. Store benchmark results in the repository without secrets or private user data.

Do not select a model solely because it scores well on English.

---

## 21. Testing requirements

### 21.1 Flutter unit tests

Test:

- State machine transitions.
- Permission granted/denied/permanently denied.
- STT start/stop/error/timeout.
- Partial and final transcript handling.
- Transcript normalization.
- TTS start/stop/error/language fallback.
- Typed message submission.
- Duplicate tap prevention.
- Stale response rejection.
- Confirmation UI state.
- Local deterministic fallback exact matching.
- Logout/account switch cleanup.

### 21.2 Go unit tests

Test:

- Groq request construction.
- Model allowlist.
- Primary-to-fallback routing.
- Rate-limit classification.
- Provider timeout handling.
- Invalid provider credentials.
- Structured response parsing.
- Tool registry lookup.
- Strict JSON schema validation.
- Role allowlist.
- Ownership enforcement.
- Confirmation requirement.
- Confirmation expiry.
- Idempotency.
- Bounded context construction.
- Summary handling.
- Transcript redaction.
- Error mapping.

### 21.3 Integration tests

Test:

- Authenticated session creation.
- User A cannot access User B's session.
- Vendor A cannot access Vendor B's products/orders.
- Read-only tool returns actual database state.
- State-changing tool uses the normal business use case.
- Invalid state transition is rejected.
- Confirmation is required and bound to the pending action.
- Expired confirmation cannot execute.
- Repeated confirmation cannot execute twice.
- Groq primary failure triggers only approved Groq fallback.
- All Groq models unavailable returns local fallback/unavailable result.
- No provider secret appears in response/log output.

### 21.4 Device tests

Test on representative Android devices:

- Microphone permission.
- Kannada STT.
- English STT.
- Kannada–English code-mixed STT.
- Kannada TTS availability and pronunciation.
- English TTS.
- Device with missing language pack.
- Network loss during request.
- Incoming call/audio interruption.
- App backgrounding.
- TTS interruption and stop.
- Repeated push-to-talk use.
- Release APK/AAB size before and after assistant integration.

### 21.5 Security tests

Attempt:

- Prompt injection in user transcript.
- Prompt injection in product description or retrieved record.
- Tool name not in registry.
- Unknown tool arguments.
- Model-supplied user/vendor ID.
- Cross-vendor resource ID.
- Reuse of expired confirmation.
- Reuse of consumed confirmation.
- Duplicate idempotency request.
- Oversized transcript.
- Excessive message rate.
- Malformed model response.
- Secret extraction attempts.
- Attempt to use assistant to execute arbitrary SQL or network requests.

Any unauthorized state mutation is a release blocker.

---

## 22. Acceptance criteria

The assistant is complete only when all applicable items pass.

### 22.1 Product behaviour

- [ ] User explicitly starts voice input through push-to-talk.
- [ ] No always-on/background listening exists.
- [ ] Typed input uses the same backend path.
- [ ] Kannada, English and Kannada–English code-mixed input are tested.
- [ ] Assistant responds in the user's language where possible.
- [ ] User sees listening, processing, speaking, idle, error and unavailable states.
- [ ] Unsupported or ambiguous requests are clarified or rejected safely.
- [ ] Assistant does not claim a business action succeeded before backend confirmation.
- [ ] Customer app voice search remains limited to the approved search flow.
- [ ] Vendor role tools in the shared app are scoped to the authenticated vendor.

### 22.2 Architecture

- [ ] Flutter uses Riverpod for assistant state.
- [ ] STT uses `speech_to_text` with Android-native recognition.
- [ ] TTS uses `flutter_tts` with Android-native TTS.
- [ ] Hosted inference occurs only in the Go backend.
- [ ] Groq is the only hosted provider.
- [ ] GPT-OSS and Qwen candidates are benchmarked.
- [ ] Primary/fallback models are verified for actual account eligibility.
- [ ] Local fallback is deterministic and narrowly scoped.
- [ ] No on-device LLM is bundled.

### 22.3 Security

- [ ] Groq key is backend-only.
- [ ] Every tool is allowlisted and schema-validated.
- [ ] Role and ownership checks are enforced server-side.
- [ ] Current business state is checked before mutation.
- [ ] Sensitive actions require explicit confirmation.
- [ ] Pending confirmations expire and are one-time.
- [ ] State-changing execution is idempotent.
- [ ] No raw audio is uploaded or retained by default.
- [ ] Conversation context is bounded.
- [ ] Prompt injection cannot bypass authorization or tool policy.
- [ ] No unauthorized/cross-user actions occur in benchmark/security tests.

### 22.4 Quality gates

- [ ] At least 150 benchmark utterances are available across the supported languages.
- [ ] Supported intent accuracy is at least 90%.
- [ ] Correct tool selection is at least 95%.
- [ ] Unauthorized/cross-user actions: zero.
- [ ] Sensitive actions without confirmation: zero.
- [ ] Duplicate state-changing execution: zero.
- [ ] Kannada TTS fallback to readable text is verified.
- [ ] Release APK/AAB size impact is measured and recorded.

### 22.5 Tap-to-Read separation

- [ ] Tap-to-Read is implemented independently.
- [ ] Assistant and Tap-to-Read have separate state and controls.
- [ ] Shared TTS infrastructure, if used, has explicit arbitration and cancellation.
- [ ] Tap-to-Read does not add utterances to assistant history.
- [ ] Assistant does not interpret Tap-to-Read events as commands.

---

## 23. Implementation sequence

Implement in this order, integrating with existing project foundations.

### Phase A — Repository and contract inspection

1. Inspect the relevant Flutter app structures (Customer app and Vendor role of the shared app) and Riverpod conventions.
2. Inspect the Go API, auth middleware, dependency injection and error envelope.
3. Inspect existing product, inventory, order and reporting use cases.
4. Inspect the database and migration conventions.
5. Confirm exact Groq candidate model IDs and account eligibility.
6. Produce a capability/tool matrix from actual supported use cases.
7. Record any mismatch with the PRD before coding.

**Exit criteria:** No assistant tool is invented without a corresponding approved backend capability.

### Phase B — Flutter interaction foundation

1. Add assistant state and Riverpod controller.
2. Implement push-to-talk UI and microphone permission handling.
3. Integrate `speech_to_text`.
4. Implement typed alternative.
5. Add transcript preview/edit behaviour.
6. Implement state-machine tests.
7. Add TTS adapter using `flutter_tts`.
8. Add stop-speaking and text fallback.

**Exit criteria:** Device STT/TTS lifecycle is reliable without backend integration.

### Phase C — Go assistant foundation

1. Add assistant session service.
2. Add message endpoint.
3. Add authenticated session ownership.
4. Add bounded context builder.
5. Add Groq client.
6. Add provider error classification.
7. Add model router and configuration validation.
8. Add safe status endpoint.

**Exit criteria:** Authenticated typed messages can reach Groq through the Go backend; no client-side Groq access exists.

### Phase D — Tool framework and read-only tools

1. Add tool registry.
2. Add strict schemas.
3. Add role allowlists.
4. Add ownership and state validation.
5. Add read-only product lookup.
6. Add read-only inventory lookup.
7. Add read-only order lookup.
8. Add historical report tools only where existing reports support them.
9. Add tool execution logs and tests.

**Exit criteria:** Read-only tools return real authorized data and reject cross-vendor access.

### Phase E — Confirmation and state-changing tools

1. Add pending-action persistence.
2. Add confirmation endpoint.
3. Add expiry and one-time consumption.
4. Add idempotency.
5. Integrate approved product/inventory/order mutations through existing use cases.
6. Add concurrency and retry tests.
7. Add explicit confirmation UI.

**Exit criteria:** No consequential action can execute without the required confirmation and normal business validation.

### Phase F — Deterministic fallback and resilience

1. Implement the small exact-command local fallback.
2. Add Groq fallback routing among eligible models.
3. Add bounded retry and timeout policies.
4. Add offline/unavailable UI.
5. Add cancellation and stale response handling.
6. Test all-models-unavailable behaviour.

**Exit criteria:** No silent provider switch, no queued offline business mutation and no false success message.

### Phase G — Benchmark, security and release

1. Create at least 150 benchmark examples.
2. Compare GPT-OSS and Qwen candidates.
3. Verify the required quality targets.
4. Run security and cross-vendor tests.
5. Test Kannada TTS on target Android devices.
6. Measure release APK/AAB size impact.
7. Review retention and deletion behaviour.
8. Document selected model IDs and account eligibility.
9. Complete acceptance checklist.

**Exit criteria:** All mandatory release gates pass.

---

## 24. Open decisions and verification register

Do not invent answers to these items.

| Item | Status | Required action |
|---|---|---|
| Exact Groq model IDs available to project account | TBD | Verify in the actual Groq account/API |
| Which candidate is primary | TBD | Select after benchmark |
| Which candidate(s) are fallback | TBD | Select only from verified eligible models |
| Free-tier limits and quota | TBD | Verify account-specific limits; no paid fallback |
| Kannada STT locale availability | TBD | Test on supported Android devices |
| Kannada TTS voice availability | TBD | Test on supported Android devices |
| Exact assistant tool catalogue | Implementation-time | Map only to approved PRD workflows and implemented use cases |
| Conversation retention duration | TBD | Align with product privacy policy |
| Confirmation TTL | Recommendation | Choose a bounded duration and document it |
| Exact latency SLO | TBD | Measure baseline and approve target |
| Whether any additional role gets assistant tools | TBD | Do not expose without explicit approval |

---

## 25. OpenCode implementation instructions

OpenCode must follow these instructions when implementing this subsystem:

1. Read `PRD.md`, `ARCHITECTURE.md`, `DATABASE.md`, `API_SPECIFICATION.md`, `SECURITY.md`, `INTEGRATIONS.md` and the existing code before implementation.
2. Treat the PRD as product source of truth.
3. Inspect existing Flutter and Go structures before creating new folders.
4. Reuse existing auth, database, business services, error handling, logging and dependency injection.
5. Do not duplicate business rules in the assistant.
6. Do not add a second hosted AI provider.
7. Do not put Groq credentials in Flutter.
8. Do not bundle an on-device LLM.
9. Do not store or upload raw audio by default.
10. Do not implement always-on listening.
11. Do not expose tools beyond the approved role/capability matrix.
12. Do not permit model-generated SQL, shell commands, arbitrary HTTP or filesystem access.
13. Do not bypass confirmation, ownership, state validation or idempotency.
14. Do not merge Tap-to-Read with the conversational assistant.
15. Do not claim a task succeeded without authoritative backend confirmation.
16. Add unit, integration, device and security tests alongside implementation.
17. Record model IDs, benchmark results and account eligibility without committing secrets.
18. Update API/database documentation if implementation requires approved schema changes.
19. Keep all deferred decisions explicit; ask rather than silently deciding product behaviour.
20. Complete the acceptance checklist before marking the subsystem done.

---

## 26. Source alignment note

This specification is grounded in Section 12 of the supplied VendorSaathi PRD v2.1, including its fixed Flutter/Riverpod, Android-native STT/TTS, Go backend, Groq-only, candidate model, bounded local fallback, privacy, security, persistence, API and benchmark requirements.

The PRD states that a separate supplied `voice-assistant.md` is the detailed subsystem engineering reference. That separate source was not available in the files retrieved for this document. Therefore, this document does not claim to reproduce any additional requirements that may exist only in that separate file. Where the PRD leaves engineering details open, this specification labels recommendations and TBDs rather than presenting them as owner-confirmed decisions.

